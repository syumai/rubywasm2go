package p111

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p101"
	"math"
	"unsafe"
)

func Fn349(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, bn, bo, bp, bq, br, i, bs, bt, bu, bv, bw, bx, by, bz, n int32
	var p, o, r, q, v, au, av, bA, bB, bC, bD, bE, bF, bG, s, bH int32
	var bI, aw, J, j, bJ, K, bK, L, bL, ax, ay, bM, bN, ag, bO, ah int32
	var az, bP, w, aA, N, bQ, aB, aC, c, bR, O, aD, bS, d, aE, aF int32
	var aG, aH, bT, bU, ai, aj, bV, aI, bW, aJ, bX, bY, ak, P, bZ, b0 int32
	var Q, b1, b2, al, aK, aL, aM, aN, aO, b3, b4, b5, aP, b6, aQ, R int32
	var b7, aR, b8, b9, aS, am, g, ca, cb, aT, an, aU, aV, x, aW, ao int32
	var aX, cc, aY, cd, S, T, ce, aZ, cf, cg, U, ch, ci, a0, a1, cj int32
	var ck, a2, V, y, cl, cm, W, X, cn, co, cp, z, Y, t, ap, cq int32
	var cr, cs, h, a3, ct, e, a4, a5, a6, a7, cu, cv, aq, ar, cw, a8 int32
	var cx, a9, cy, cz, as, Z, cA, cB, aa, cC, cD, at, ba, bb, bc, bd int32
	var be, cE, cF, cG, bf, bg, bh, cH, ab, ac, cI, bi, ad, cJ, A, B int32
	var C, D, E, cK, cL, cM, cN, cO, cP, k, cQ, cR, cS int32
	var cT, cU, f, bj, F, cV, cW, cX, bk, u, G, bl, ae, bm, l, H float64
	var I float64
	af = 0
	bn = m.G1
	if bn == 2 {
		goto i
	}
	n = l0
	p = l1
	f = l2
	o = l3
	r = l4
	q = l5
	v = l6
	au = af
	av = af
	bj = float64(0)
j:
	bA = m.G1
	if bA == 2 {
		goto k
	}
	s = af
l:
	bH = m.G1
	if bH == 0 {
		goto m
	}
	J = au
	j = av
	F = bj
n:
	bJ = m.G1
	if bJ == 0 {
		goto o
	}
	K = J
p:
	bK = m.G1
	if bK == 0 {
		goto q
	}
	L = K
r:
	bL = m.G1
	ax = 0
	if base.B2i32(bL == ax)|base.B2i32(s == ax) != 0 {
		goto s
	}
	ag = L
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
	az = ag
v:
	bP = m.G1
	if bP == 0 {
		goto w
	}
	aA = az
	bk = F
x:
	N = aA
	u = bk
b:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	aC = N
z:
	c = aC
	G = u
A:
	bR = m.G1
	if bR == 0 {
		goto B
	}
	R = p
C:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(s == 1) != 0 {
		goto D
	}
E:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	am = R
	g = o
G:
	ca = m.G1
	if ca == 0 {
		goto H
	}
	S = am
	T = q
I:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(s == 2) != 0 {
		goto J
	}
	U = S
K:
	ch = m.G1
	if ch == 0 {
		goto L
	}
	a0 = U
	a1 = T
M:
	cj = m.G1
	if cj == 0 {
		goto N
	}
	a2 = a0
O:
	V = a2
	y = a1
c:
	cl = m.G1
	if cl == 0 {
		goto P
	}
	W = V
	ae = f
	X = g
Q:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(s == 3) != 0 {
		goto R
	}
S:
	cp = m.G1
	if cp == 0 {
		ad = X
		goto d
	}
	z = W
	bm = ae
	Y = X
	t = y
	ap = c
	l = G
T:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(s == 4) != 0 {
		goto U
	}
V:
	cs = m.G1
	if cs == 0 {
		goto W
	}
	bg = Y
	bh = ap
X:
	cH = m.G1
	if cH == 0 {
		goto Y
	}
	ab = bg
	ac = bh
e:
	cI = m.G1
	if cI == 0 {
		goto Z
	}
	bi = ab
aa:
	ad = bi
d:
	cJ = m.G1
	if cJ == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 48
	br = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	cT = *(*float64)(unsafe.Add(a, uint32(i)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+32))
	by = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cU = *(*float64)(unsafe.Add(a, uint32(i)+40))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = bs
	p = bz
	f = cT
	o = bt
	r = bu
	q = bv
	v = bw
	au = bx
	av = by
	bj = cU
	goto j
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = E
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = j
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = I
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 48
	m.StepsLeft = b
	return 0
k:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	s = bG
	goto l
m:
	bI = m.G0
	aw = bI - 32
	m.G0 = aw
	J = base.F64_eq(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000)))
	j = aw
	F = f
	goto n
o:
	if J != 0 {
		N = J
		u = F
		goto b
	}
	K = n & 1
	goto p
q:
	if K != 0 {
		az = K
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	L = j + 16
	goto r
s:
	ay = 1
	m.StepsLeft = b - 1
	bM = Fn8625(m, n, 60, ay, L)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == ay {
		A = p
		H = f
		B = o
		C = q
		D = L
		I = F
		E = 0
		goto a
	}
	ag = bM
	goto t
u:
	if ag != 0 {
		goto ac
	}
	ah = 18695088
ad:
	cV = *(*float64)(unsafe.Add(a, uint32(ah)))
	N = ah
	u = cV
	goto b
ac:
	ah = 18695080
	goto ad
w:
	w = n >> 1
	if w <= 1581 {
		goto ae
	}
	if uint32(w) < 1931 {
		c = w
		G = F
		goto A
	}
	cX = *(*float64)(unsafe.Add(a, _consts[0]))
	aA = w
	bk = cX
	goto x
ae:
	cW = *(*float64)(unsafe.Add(a, _consts[1]))
	N = w
	u = cW
	goto b
y:
	aB = base.F64_ne(u, float64(0))
	if aB != 0 {
		z = p
		bm = f
		Y = o
		t = q
		ap = aB
		l = u
		goto T
	}
	aC = n >> 1
	goto z
B:
	O = j + 28
	aD = 0
	bS = m.G0
	d = bS - 32
	m.G0 = d
	if p < aD {
		goto af
	}
	ak = p
ag:
	if base.F64_ne(f, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto ah
	}
	Q = c - 1
	if Q < 0 {
		goto ai
	}
	b2 = base.I32_div_u_s(Q, int32(100))
	al = b2
aj:
	aK = Q * 1461
	aL = 2
	if Q < 0 {
		goto ak
	}
	aM = int32(uint32(aK) >> (uint(aL) % 32))
al:
	aN = aM - al + al>>2 + 1721426
am:
	aO = aN + ak - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = aO
	*(*int32)(unsafe.Add(a, uint32(v))) = base.B2i32(base.F64_gt(f, base.F64_convert_i32_s(aO)) == 0)
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn389(m, b3, f, d+16, d+12)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aP = base.B2i32(b4 == c) & base.B2i32(b5 == ak)
an:
	m.G0 = d + 32
	if aP == 0 {
		bg = o
		bh = c
		goto X
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aQ = 1
	R = b6<<(uint(aQ)%32) | aQ
	goto C
f:
	aP = 0
	goto an
af:
	if base.F64_ne(f, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto ao
	}
	aE = c * 1461
	aF = 2
	if c < 0 {
		goto ap
	}
	aG = int32(uint32(aE) >> (uint(aF) % 32))
aq:
	if c < 0 {
		goto ar
	}
	bU = base.I32_div_u_s(c, int32(100))
	ai = bU
as:
	aJ = aG - ai + ai>>2 + 1721425
at:
	m.StepsLeft = b - 1
	Fn389(m, aJ+p+1, f, d+16, d+12)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bX != c {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = bY
	goto ag
ao:
	aj = aD
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bV = Fn388(m, c, 12, aj^31, f, d+28, d+24, d+20, d+8)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		goto av
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = bW
	goto at
ap:
	aG = aE >> (uint(aF) % 32)
	goto aq
ar:
	aH = -1
	bT = base.I32_div_u_s(c^aH, int32(100))
	ai = bT ^ aH
	goto as
av:
	aI = aj + 1
	if aI != 30 {
		aj = aI
		goto au
	}
	goto f
ah:
	P = 1
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bZ = Fn388(m, c, 1, P, f, d+28, d+24, O, d+20)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		goto ax
	}
ay:
	b0 = *(*int32)(unsafe.Add(a, uint32(O)))
	aN = b0
	goto am
ax:
	if P != 30 {
		P = P + 1
		goto aw
	}
	goto ay
ai:
	b1 = base.I32_div_u_s(0-c, int32(100))
	al = b1 ^ -1
	goto aj
ak:
	aM = aK >> (uint(aL) % 32)
	goto al
D:
	m.StepsLeft = b - 1
	Fn354(m, R, o, q)
	a = m.M
	b = m.StepsLeft
	aR = 1
	b8 = m.G1
	if b8 == aR {
		A = R
		H = f
		B = o
		C = q
		D = c
		I = G
		E = aR
		goto a
	}
	goto E
F:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	am = base.B2i32(aS == 0)
	g = aS
	goto G
H:
	if am != 0 {
		goto g
	}
	if g&3 != 0 {
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	x = q
	aW = cb & 31
az:
	ao = aW - 10
	switch ao {
	case 0:
		V = ao
		y = x
		goto c
	default:
		aY = x
	case 5:
		goto aA
	case 11:
		a0 = ao
		a1 = x
		goto M
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	cd = *(*int32)(unsafe.Add(a, _consts[2]))
	S = cd
	T = aY
	goto I
aA:
	aX = *(*int32)(unsafe.Add(a, uint32(g+12)))
	cc = base.B2i32(aX == 1)
	if aX == 1 {
		ab = g
		ac = c
		goto e
	}
	V = cc
	y = x
	goto c
g:
	aT = base.I32_rotl(g, int32(31))
	an = base.B2i32(5 < uint32(aT))
	aU = 1
	if aU<<(uint(aT)%32)&43 != 0 {
		goto aC
	}
	aV = aU
aD:
	if aV == 0 {
		aY = an
		goto aB
	}
	x = an
	aW = g&1 | 20
	goto az
aC:
	aV = an
	goto aD
J:
	aZ = 1
	m.StepsLeft = b - 1
	cf = Fn8625(m, g, S, aZ, j)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == aZ {
		A = S
		H = f
		B = g
		C = T
		D = c
		I = G
		E = 2
		goto a
	}
	U = cf
	goto K
L:
	ci = base.B2i32(U == 0)
	if U == 0 {
		V = ci
		y = T
		goto c
	}
	ab = g
	ac = c
	goto e
N:
	ck = base.B2i32(uint32(g) < 2)
	if uint32(g) < 2 {
		ab = g
		ac = c
		goto e
	}
	a2 = ck
	goto O
P:
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	if cm != 0 {
		goto aE
	}
	bl = float64(1)
aF:
	W = j + 24
	ae = bl
	X = 1
	goto Q
aE:
	bl = float64(-1)
	goto aF
R:
	m.StepsLeft = b - 1
	Fn350(m, n, ae, W, r)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		A = W
		H = ae
		B = X
		C = y
		D = c
		I = G
		E = 3
		goto a
	}
	goto S
U:
	m.StepsLeft = b - 1
	Fn350(m, n, l, Y, r)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		A = z
		H = bm
		B = Y
		C = t
		D = ap
		I = l
		E = 4
		goto a
	}
	goto V
W:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	a3 = 0
	ct = m.G0
	e = ct - 32
	m.G0 = e
	if z < a3 {
		goto aG
	}
	as = z
aH:
	if base.F64_ne(l, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto aI
	}
	aa = h - 1
	if aa < 0 {
		goto aJ
	}
	cD = base.I32_div_u_s(aa, int32(100))
	at = cD
aK:
	ba = aa * 1461
	bb = 2
	if aa < 0 {
		goto aL
	}
	bc = int32(uint32(ba) >> (uint(bb) % 32))
aM:
	bd = bc - at + at>>2 + 1721426
aN:
	be = bd + as - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	*(*int32)(unsafe.Add(a, uint32(v))) = base.B2i32(base.F64_gt(l, base.F64_convert_i32_s(be)) == 0)
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn389(m, cE, l, e+16, e+12)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bf = base.B2i32(cF == h) & base.B2i32(cG == as)
aO:
	m.G0 = e + 32
	ad = bf
	goto d
h:
	bf = 0
	goto aO
aG:
	if base.F64_ne(l, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto aP
	}
	a4 = h * 1461
	a5 = 2
	if h < 0 {
		goto aQ
	}
	a6 = int32(uint32(a4) >> (uint(a5) % 32))
aR:
	if h < 0 {
		goto aS
	}
	cv = base.I32_div_u_s(h, int32(100))
	aq = cv
aT:
	a9 = a6 - aq + aq>>2 + 1721425
aU:
	m.StepsLeft = b - 1
	Fn389(m, a9+z+1, l, e+16, e+12)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cy != h {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = cz
	goto aH
aP:
	ar = a3
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cw = Fn388(m, h, 12, ar^31, l, e+28, e+24, e+20, e+8)
	a = m.M
	b = m.StepsLeft
	if cw == 0 {
		goto aW
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a9 = cx
	goto aU
aQ:
	a6 = a4 >> (uint(a5) % 32)
	goto aR
aS:
	a7 = -1
	cu = base.I32_div_u_s(h^a7, int32(100))
	aq = cu ^ a7
	goto aT
aW:
	a8 = ar + 1
	if a8 != 30 {
		ar = a8
		goto aV
	}
	goto h
aI:
	Z = 1
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cA = Fn388(m, h, 1, Z, l, e+28, e+24, t, e+20)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		goto aY
	}
aZ:
	cB = *(*int32)(unsafe.Add(a, uint32(t)))
	bd = cB
	goto aN
aY:
	if Z != 30 {
		Z = Z + 1
		goto aX
	}
	goto aZ
aJ:
	cC = base.I32_div_u_s(0-h, int32(100))
	at = cC ^ -1
	goto aK
aL:
	bc = ba >> (uint(bb) % 32)
	goto aM
Y:
	ad = 0
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	bi = 1
	goto aa
ab:
	m.G0 = j + 32
	m.StepsLeft = b
	return ad
}
func Fn724(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aA, aB, aC, aD, aE, s, aF, aG, aH, aI, aJ, aK, c, e, x int32
	var ab, ac, y, aL, aM, aN, aO, aP, aQ, aR, g, aS, aT, ad, t, h int32
	var aU, aV, ae, af, L, z, f, aW, E, N, O, aX, ag, aY, aZ, ah int32
	var a0, ai, a1, P, F, i, j, a2, a3, a4, a5, a6, a7, aj, a8, a9 int32
	var d, Q, ba, bb, bc, bd, be, bf, bg, ak, bh, al, bi, am, an, bj int32
	var bk, bl, bm, bn, bo, bp, ao, bq, br, bs, bt, bu, bv, bw, ap, bx int32
	var by, u, R, bz, aq, bA, bB, bC, bD, bE, bF, bG, bH, ar, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, as, bQ, bR, bS, bT, bU, bV, at, bW, bX int32
	var bY, au, av, bZ, G, b0, H, b1, b2, b3, I, b4, A, B, C, D int32
	var b5, b6, b7, J, S, T, U, b8, b9, ca, V, W, X, Y, cb, cc int32
	var K, cd, ce, cf, aw, ax, Z, ay, az, cg, ch, ci, aa, cj, ck, cl int32
	var k, l, n, o, p, q, cm, cn, co, cp, cq, cr, v, cs, ct, cu int32
	var w int64
	_ = bA
	r = 0
	aA = m.G1
	if aA == 2 {
		goto d
	}
	c = l0
	e = l1
	x = r
	ab = r
	ac = r
	y = r
e:
	aL = m.G1
	if aL == 2 {
		goto f
	}
	g = r
g:
	aS = m.G1
	if aS == 0 {
		goto h
	}
	t = ab
	h = ac
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	L = x
	z = t
	f = y
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	O = L
m:
	aX = m.G1
	ag = 0
	if base.B2i32(aX == ag)|base.B2i32(g == ag) != 0 {
		goto n
	}
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	ah = O
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	F = e
	i = ah
	j = z
s:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	G = F
u:
	b0 = m.G1
	if b0 == 0 {
		goto v
	}
	H = G
w:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	I = H
y:
	b4 = m.G1
	if b4 == 0 {
		goto z
	}
	A = I
	B = i
	C = j
	D = f
b:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
B:
	b7 = m.G1
	if b7 == 0 {
		goto C
	}
	J = A
	S = B
	T = C
	U = D
D:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 4) != 0 {
		goto E
	}
F:
	ca = m.G1
	if ca == 0 {
		goto G
	}
	V = J
	W = S
	X = T
	Y = U
H:
	cb = m.G1
	if cb == 0 {
		goto I
	}
	K = c
J:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 5) != 0 {
		goto K
	}
L:
	cf = m.G1
	if cf == 0 {
		goto M
	}
	aw = K
	ax = V
	Z = W
	ay = X
	az = Y
N:
	cg = m.G1
	if cg == 0 {
		goto O
	}
	aa = aw
P:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 6) != 0 {
		goto Q
	}
R:
	cl = m.G1
	if cl == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 24
	aE = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aF
	e = aK
	x = aG
	ab = aH
	ac = aI
	y = aJ
	goto e
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = q
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 24
	m.StepsLeft = b
	return 0
f:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	g = aR
	goto g
h:
	aT = m.G0
	ad = aT + -64
	m.G0 = ad
	t = base.B2i32(c == 0)
	h = ad
	goto i
j:
	if t != 0 {
		A = e
		B = x
		C = t
		D = y
		goto b
	}
	if c&3 != 0 {
		A = e
		B = x
		C = t
		D = y
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 12 {
		A = e
		B = x
		C = t
		D = y
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = ae & -2
	L = af
	z = af
	f = ae
	goto k
l:
	E = L
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 17218296 {
		ah = E
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if N != 0 {
		E = N
		goto T
	}
	O = N
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, z, 17218296)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		k = c
		l = e
		n = O
		o = z
		p = f
		q = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ai = c + 20
	if f&1 == 0 {
		goto U
	}
	P = ai
V:
	if e&1 == 0 {
		J = e
		S = P
		T = z
		U = f
		goto D
	}
	F = e >> 1
	i = P
	j = h + 8
	goto s
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	P = a1
	goto V
t:
	a3 = m.G1
	if a3 == 2 {
		goto W
	}
	d = j
	Q = F
X:
	ba = m.G1
	if ba == 2 {
		goto Y
	}
	ak = r
Z:
	bh = m.G1
	if d != 0 {
		goto aa
	}
	al = 1
ab:
	if al != 0 {
		goto ac
	}
ad:
	bP = m.G1
	if bP == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	av = 1
	bZ = m.G1
	if bZ == av {
		k = c
		l = F
		n = i
		o = j
		p = f
		q = av
		goto a
	}
	G = au
	goto u
W:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 8
	a7 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	d = a8
	Q = a9
	goto X
af:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(at))) = d
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = Q
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
	au = 0
	goto c
Y:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ak = bg
	goto Z
aa:
	al = bh
	goto ab
ac:
	bi = m.G1
	am = 0
	if base.B2i32(bi == am)|base.B2i32(ak == am) != 0 {
		goto ag
	}
ah:
	bO = m.G1
	if bO == 0 {
		goto ai
	}
	goto ad
ag:
	an = 0
	bj = m.G1
	if bj == 2 {
		goto aj
	}
	ao = an
ak:
	bq = m.G1
	if bq == 2 {
		goto al
	}
	ap = an
am:
	bx = m.G1
	if bx == 0 {
		goto an
	}
	R = ao
ao:
	bz = m.G1
	aq = 0
	if base.B2i32(bz == aq)|base.B2i32(ap == aq) != 0 {
		goto ap
	}
aq:
	bC = m.G1
	if bC == 0 {
		goto ar
	}
as:
	bN = m.G1
	if bN == 1 {
		goto af
	}
	goto ah
aj:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ao = bp
	goto ak
at:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + ar
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = R
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + ar
	goto as
al:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ap = bw
	goto am
an:
	by = m.G0
	u = by - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 674
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 16864841
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 16908871
	*(*int32)(unsafe.Add(a, uint32(u))) = 16789877
	R = u
	goto ao
ap:
	m.StepsLeft = b - 1
	bA = Fn9809(m, 18694048, 17011899, R)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto at
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = w
	as = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	au = as
	goto c
v:
	if G == 0 {
		V = G
		W = i
		X = j
		Y = f
		goto H
	}
	H = h + 8
	goto w
x:
	m.StepsLeft = b - 1
	b2 = Fn587(m, i, H)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		k = c
		l = H
		n = i
		o = j
		p = f
		q = 2
		goto a
	}
	I = b2
	goto y
z:
	if I == 0 {
		aw = c
		ax = I
		Z = i
		ay = j
		az = f
		goto N
	}
	m.G0 = h - -64
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16826116)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		k = c
		l = A
		n = B
		o = C
		p = D
		q = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	Fn3996(m, J, 21)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		k = c
		l = J
		n = S
		o = T
		p = U
		q = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cc = *(*int32)(unsafe.Add(a, _consts[3]))
	K = cc
	goto J
K:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16789508, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		k = K
		l = V
		n = W
		o = X
		p = Y
		q = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ch = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = ch
	ci = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = ci
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3993(m, aa, 16819710, h)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		k = aa
		l = ax
		n = Z
		o = ay
		p = az
		q = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn890(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, bi, bj, bk, bl, bm, u, bn, bo, bp, bq, br, bs, h, T, aJ int32
	var aK, aq, ar, bt, bu, bv, bw, bx, by, bz, F, bA, aL, as, U, bB int32
	var aM, e, d, aN, aO, aP, bC, aQ, aR, g, b, f, bD, aS, q, bE int32
	var bF, bG, aT, at, v, G, au, V, H, W, X, bH, aU, bI, bJ, av int32
	var Y, aV, aw, bK, r, w, aW, aX, bL, aY, x, bM, bN, ax, I, Z int32
	var aa, bO, aZ, bP, bQ, ay, ab, a0, az, bR, ac, l, a1, aA, bS, bT int32
	var aB, bU, a2, y, ad, bV, aC, ae, aD, aE, aF, bW, bX, af, s, J int32
	var K, bY, bZ, a3, aG, a4, a5, a6, b0, a7, a8, a9, n, o, i, k int32
	var p, b1, ag, b2, ba, bb, z, t, A, B, C, b3, bc, L, N, O int32
	var P, Q, R, b4, S, ah, aH, bd, be, bf, b5, b6, aI, b7, b8, b9 int32
	var j, ca, cb, bg, ai, cc, aj, ak, al, am, an, ao, ap, cd, ce, cf int32
	var cg, ch, ci, D, cj, ck, cl int32
	var bh, cm, cn int64
	E = 0
	bi = m.G1
	if bi == 2 {
		goto h
	}
	h = l0
	T = l1
	aJ = E
	aK = E
	aq = E
	ar = E
i:
	bt = m.G1
	if bt == 2 {
		goto j
	}
	F = E
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	as = aJ
	U = aK
m:
	bB = m.G1
	if U != 0 {
		goto n
	}
	aM = 1
o:
	if aM != 0 {
		goto p
	}
	S = h
	ah = T
	aH = as
	bd = U
	be = aq
	bf = ar
q:
	b5 = m.G1
	if b5 == 0 {
		goto r
	}
	aI = bd
s:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(F == 3) != 0 {
		goto t
	}
	j = aH
u:
	ca = m.G1
	if ca == 0 {
		goto v
	}
	ai = ah
e:
	cc = m.G1
	if cc == 0 {
		goto w
	}
x:
	m.StepsLeft = c
	return
h:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 24
	bm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	br = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+20))
	h = bn
	T = bo
	aJ = bp
	aK = bq
	aq = bs
	ar = br
	goto i
b:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ap
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aj
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = an
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 24
	m.StepsLeft = c
	return
j:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	F = bz
	goto k
l:
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	as = aL
	U = base.B2i32(aL == 0)
	goto m
n:
	aM = bB
	goto o
p:
	e = T
	d = as
	aN = U
	aO = aq
	aP = ar
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bC = m.G1
	if bC == 0 {
		goto z
	}
	g = aN
	b = aO
	f = aP
A:
	bD = m.G1
	if bD == 0 {
		goto B
	}
	V = e
	H = d
	W = g
	X = f
C:
	bH = m.G1
	aU = 0
	if base.B2i32(bH == aU)|base.B2i32(F == aU) != 0 {
		goto D
	}
E:
	bJ = m.G1
	if bJ == 0 {
		n = V
		o = H
		i = W
		k = b
		p = X
		goto a
	}
	av = V
	Y = H
	aV = W
	aw = X
F:
	bK = m.G1
	if bK == 0 {
		goto G
	}
	r = av
	w = Y
	aW = aV
	aX = aw
H:
	bL = m.G1
	if bL == 0 {
		goto I
	}
	I = w
	Z = aW
	aa = aX
J:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(F == 1) != 0 {
		goto K
	}
L:
	bQ = m.G1
	if bQ == 0 {
		n = r
		o = I
		i = Z
		k = b
		p = aa
		goto a
	}
	ay = r
	ab = I
	a0 = Z
	az = aa
M:
	bR = m.G1
	if bR == 0 {
		goto N
	}
	ac = ay
	l = ab
	a1 = a0
	aA = az
O:
	bS = m.G1
	if bS == 0 {
		goto P
	}
	aB = a1
Q:
	bU = m.G1
	if bU == 0 {
		goto R
	}
	ae = l
	aD = aB
	aE = b
	aF = aA
S:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(F == 2) != 0 {
		goto T
	}
U:
	af = ae
	s = aD
	J = aE
	K = aF
f:
	bY = m.G1
	if bY == 0 {
		goto V
	}
	a3 = ac
	aG = af
	a4 = s
	a5 = J
	a6 = K
W:
	b0 = m.G1
	if b0 == 0 {
		goto X
	}
	a8 = a3
	a9 = a4
Y:
	n = a8
	o = aG
	i = a9
	k = a5
	p = a6
a:
	b1 = m.G1
	if b1 == 0 {
		goto Z
	}
	ba = n
	bb = o
aa:
	z = ba
	t = bb
	A = i
	B = k
	C = p
c:
	b3 = m.G1
	if t != 0 {
		goto ab
	}
	bc = 1
ac:
	if bc == 0 {
		e = z
		d = t
		aN = A
		aO = B
		aP = C
		goto y
	}
	L = h
	N = z
	O = t
	P = A
	Q = B
	R = C
d:
	b4 = m.G1
	if b4 == 0 {
		goto ad
	}
	S = L
	ah = N
	aH = O
	bd = P
	be = Q
	bf = R
	goto q
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = int32(uint32(aQ)>>8) & 127
	g = aR
	b = aQ & 128
	f = aR - 1
	goto A
B:
	switch f {
	case 0:
		a3 = e
		aG = d
		a4 = g
		a5 = b
		a6 = f
		goto W
	case 1, 2:
		goto ae
	case 3:
		av = e
		Y = d
		aV = g
		aw = f
		goto F
	case 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 19:
		L = h
		N = e
		O = d
		P = g
		Q = b
		R = f
		goto d
	case 6:
		r = e
		w = d
		aW = g
		aX = f
		goto H
	case 17:
		goto af
	case 18:
		ac = e
		l = d
		a1 = g
		aA = f
		goto O
	case 20:
		ay = e
		ab = d
		a0 = g
		az = f
		goto M
	default:
	}
	aS = base.B2i32(g != 95)
	if g != 95 {
		L = aS
		N = e
		O = d
		P = g
		Q = b
		R = f
		goto d
	}
	if b != 0 {
		L = aS
		N = e
		O = d
		P = g
		Q = b
		R = f
		goto d
	}
	ai = e
	goto e
ae:
	at = d + 32
	v = *(*int32)(unsafe.Add(a, uint32(d)+32))
	G = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if G == 0 {
		goto ag
	}
	au = d + 28
	if v == 0 {
		goto ah
	}
	V = v
	H = au
	W = at
	X = G
	goto C
af:
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	bE = base.B2i32(b == 0)
	if b == 0 {
		z = e
		t = q
		A = bE
		B = b
		C = f
		goto c
	}
	bF = base.B2i32(q == 0)
	if q == 0 {
		z = e
		t = q
		A = bF
		B = b
		C = f
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	aT = bG | 128
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	z = e
	t = q
	A = aT
	B = b
	C = f
	goto c
ag:
	if v != 0 {
		n = v
		o = d
		i = at
		k = b
		p = G
		goto a
	}
	L = h
	N = v
	O = d
	P = at
	Q = b
	R = G
	goto d
ah:
	n = v
	o = au
	i = au
	k = b
	p = G
	goto a
D:
	m.StepsLeft = c - 1
	Fn890(m, h, H)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		aj = h
		ak = V
		al = H
		am = W
		an = b
		ao = X
		ap = 0
		goto b
	}
	goto E
G:
	n = av
	o = Y
	i = Y + 28
	k = b
	p = aw
	goto a
I:
	aY = w + 32
	x = *(*int32)(unsafe.Add(a, uint32(w)+32))
	bM = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if bM == 0 {
		goto ai
	}
	ax = w + 28
	if x == 0 {
		goto aj
	}
	I = ax
	Z = aY
	aa = x
	goto J
ai:
	bN = base.B2i32(x == 0)
	if x == 0 {
		ai = r
		goto e
	}
	n = r
	o = bN
	i = aY
	k = b
	p = x
	goto a
aj:
	n = r
	o = ax
	i = ax
	k = b
	p = x
	goto a
K:
	m.StepsLeft = c - 1
	Fn890(m, h, I)
	a = m.M
	c = m.StepsLeft
	aZ = 1
	bP = m.G1
	if bP == aZ {
		aj = h
		ak = r
		al = I
		am = Z
		an = b
		ao = aa
		ap = aZ
		goto b
	}
	goto L
N:
	n = ay
	o = ab
	i = ab + 24
	k = b
	p = az
	goto a
P:
	bT = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aB = base.B2i32(bT == 0)
	goto Q
R:
	if aB == 0 {
		goto ak
	}
	a2 = l + 28
	y = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if ad == 0 {
		goto al
	}
	aC = l + 24
	if y == 0 {
		goto am
	}
	ae = aC
	aD = a2
	aE = y
	aF = ad
	goto S
ak:
	af = l
	s = l + 28
	J = b
	K = aA
	goto f
al:
	bV = base.B2i32(y == 0)
	if y == 0 {
		ai = ac
		goto e
	}
	af = bV
	s = a2
	J = y
	K = ad
	goto f
am:
	af = aC
	s = aC
	J = y
	K = ad
	goto f
T:
	m.StepsLeft = c - 1
	Fn890(m, h, ae)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		aj = h
		ak = ac
		al = ae
		am = aD
		an = aE
		ao = aF
		ap = 2
		goto b
	}
	goto U
V:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	z = s
	t = bZ
	A = s
	B = J
	C = K
	goto c
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	a8 = a7
	a9 = a7 + 24
	goto Y
Z:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto g
	}
	if ag == 0 {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = b2 | 128
g:
	ba = i
	bb = ag
	goto aa
ab:
	bc = b3
	goto ac
ad:
	m.StepsLeft = c
	return
r:
	b6 = *(*int32)(unsafe.Add(a, uint32(S)+204))
	aI = b6
	goto s
t:
	m.StepsLeft = c - 1
	b8 = Fn5868(m, aI, 95, 24)
	a = m.M
	c = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aj = S
		ak = ah
		al = aH
		am = aI
		an = be
		ao = bf
		ap = 3
		goto b
	}
	j = b8
	goto u
v:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(j+4))) = bh
	*(*int64)(unsafe.Add(a, uint32(j+12))) = bh
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = 24320
	cm = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = cm
	cn = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = cn
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cb & 32767
	*(*int32)(unsafe.Add(a, uint32(ah))) = j
	bg = *(*int32)(unsafe.Add(a, uint32(S)+208))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bg
	*(*int32)(unsafe.Add(a, uint32(S)+208)) = bg + 1
	m.StepsLeft = c
	return
w:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	goto x
}
func Fn923(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, db, dc, dd, de, df, y, dg, dh, di, dj, dk, dl, f, c, e int32
	var br, bs, bt, dm, dn, do, dp, dq, dr, ds, l, dt, du, bu, dv, d int32
	var J, K, dw, v, aH, bv, dx, bw, L, bx, by, N, dy, bz, O, bA int32
	var bB, P, dz, aI, Q, bC, bD, R, dA, bE, bF, h, i, n, dB, al int32
	var aJ, dC, bG, bH, bI, bJ, aK, aL, am, z, A, an, bK, dD, bL, bM int32
	var aM, aN, aO, S, T, bN, bO, bP, bQ, aP, aQ, bR, ao, bS, dE, bT int32
	var U, bU, bV, V, dF, bW, W, bX, bY, X, dG, aR, Y, bZ, b0, Z int32
	var dH, b1, b2, j, k, o, dI, ap, aS, dJ, b3, b4, b5, b6, aT, aU int32
	var aq, B, C, ar, b7, dK, b8, b9, as, ca, cb, cc, aV, aW, at, dL int32
	var cd, dM, dN, aa, dO, ce, cf, aX, aY, cg, dP, ch, ab, ci, dQ, cj int32
	var ck, dR, dS, D, dT, cl, cm, dU, cn, dV, E, w, x, g, dW, au int32
	var dX, av, dY, dZ, d0, d1, d2, ac, d3, d4, d5, d6, d7, aZ, aw, co int32
	var a0, cp, d8, d9, ea, eb, ec, ed, ee, a1, ef, cq, a2, a3, a4, eg int32
	var cr, eh, ei, F, ej, cs, ek, el, ct, a5, em, cu, en, eo, cv, cw int32
	var cx, ep, eq, er, es, et, eu, ad, ev, ew, ex, cy, cz, ey, a6, ez int32
	var cA, a7, eA, a8, eB, eC, eD, eE, eF, cB, eG, eH, cC, cD, eI, eJ int32
	var eK, eL, eM, eN, eO, a9, eP, eQ, ba, cE, ax, bb, eR, cF, ae, eS int32
	var eT, ay, eU, eV, cG, eW, cH, eX, cI, cJ, eY, eZ, e0, e1, e2, e3 int32
	var cK, e4, e5, e6, cL, e7, G, e8, cM, cN, bc, af, e9, az, fa, fb int32
	var fc, fd, fe, ag, ff, fg, fh, fi, fj, bd, aA, cO, be, cP, fk, fl int32
	var fm, fn, fo, fp, fq, bf, fr, cQ, bg, bh, bi, fs, cR, ft, fu, H int32
	var fv, cS, fw, fx, cT, bj, fy, cU, fz, fA, cV, cW, cX, fB, fC, fD int32
	var fE, fF, fG, ah, fH, fI, fJ, cY, fK, ai, fL, cZ, fM, fN, fO, fP int32
	var fQ, bk, fR, fS, fT, bl, bm, c0, fU, fV, fW, fX, fY, fZ, f0, c1 int32
	var f1, f2, aB, aC, bn, f3, c2, c3, f4, f5, c4, f6, f7, f8, f9, ga int32
	var gb, gc, bo, gd, ge, gf, c5, gg, c6, gh, aD, gi, gj, gk, aj, gl int32
	var bp, gm, c7, gn, gp, aE, aF, aG, gq, gr, gs, c8, gt, gu, gv, gw int32
	var gx, gy, gz, gA, bq, gB, gC, gD, gE, gF, gG, gH, gI, c9, gJ, gK int32
	var gL, gM, gN, gO, gP, da, gQ, gR, gS, gT, gU, gV, gW, p, q, r int32
	var s, t, u, gX, gY, gZ, g0, g1, g2, I, g3, g4, g5 int32
	ak = 0
	db = m.G1
	if db == 2 {
		goto v
	}
	f = l0
	c = l1
	e = l2
	br = ak
	bs = ak
	bt = ak
w:
	dm = m.G1
	if dm == 2 {
		goto x
	}
	l = ak
y:
	dt = m.G1
	if dt == 0 {
		goto z
	}
	d = br
	J = bs
	K = bt
A:
	dw = m.G1
	if dw == 0 {
		goto B
	}
	aV = e
	aW = J
	at = K
C:
	dL = m.G1
	cd = 0
	if base.B2i32(dL == cd)|base.B2i32(l == cd) != 0 {
		goto D
	}
	aa = aW
E:
	dO = m.G1
	if dO == 0 {
		goto F
	}
	cf = aV
G:
	aX = cf
	aY = aa
	cg = at
H:
	dP = m.G1
	if dP == 0 {
		goto I
	}
	ch = aX
	ab = aY
	ci = cg
J:
	dQ = m.G1
	if dQ == 0 {
		goto K
	}
	E = c
	w = ch
	x = ab
	g = ci
f:
	dW = m.G1
	if dW == 0 {
		goto L
	}
	au = E
M:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(l == 1) != 0 {
		goto N
	}
	a6 = au
O:
	ez = m.G1
	if ez == 0 {
		goto P
	}
	a7 = a6
Q:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(l == 2) != 0 {
		goto R
	}
	G = a7
S:
	e8 = m.G1
	if e8 == 0 {
		goto T
	}
	bc = w
	af = x
U:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(l == 3) != 0 {
		goto V
	}
	ai = bc
W:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(l == 4) != 0 {
		goto X
	}
	c6 = G
Y:
	gh = m.G1
	if gh != 0 {
		goto Z
	}
	aD = d + 36
aa:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(l == 5) != 0 {
		goto ab
	}
	aj = aD
ac:
	gl = m.G1
	if gl == 0 {
		goto ad
	}
	aE = ai
	aF = d
	aG = af
ae:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(l == 6) != 0 {
		goto af
	}
ag:
	gs = m.G1
	if gs == 0 {
		goto ah
	}
ai:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(l == 7) != 0 {
		goto aj
	}
ak:
	gW = m.G1
	if gW == 0 {
		goto al
	}
	m.StepsLeft = b
	return
v:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 24
	df = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(y)))
	dh = *(*int32)(unsafe.Add(a, uint32(y)+8))
	di = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f = dg
	c = dl
	e = dh
	br = di
	bs = dj
	bt = dk
	goto w
a:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = u
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = t
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 24
	m.StepsLeft = b
	return
x:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	l = ds
	goto y
z:
	du = m.G0
	bu = du - 48
	m.G0 = bu
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d = bu
	J = 16851590
	K = dv - 69
	goto A
B:
	switch K {
	case 0, 32:
		v = J
		goto g
	case 1, 33:
		goto am
	default:
	case 4, 36:
		goto an
	case 7, 39:
		goto ao
	}
	bS = 0
	if c&3 == bS {
		goto h
	}
	if e == 0 {
		goto h
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dE == 0 {
		goto ap
	}
	bT = 1
	U = e - bT
	bU = 0
	bV = base.B2i32(U != bU)
	V = c + bT
	if V&3 == bU {
		j = V
		k = U
		o = bV
		goto b
	}
	if U == 0 {
		j = V
		k = U
		o = bV
		goto b
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if dF == 0 {
		B = V
		C = U
		goto d
	}
	bW = 2
	W = e - bW
	bX = 0
	bY = base.B2i32(W != bX)
	X = c + bW
	if X&3 == bX {
		j = X
		k = W
		o = bY
		goto b
	}
	if W == 0 {
		j = X
		k = W
		o = bY
		goto b
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if dG == 0 {
		B = X
		C = W
		goto d
	}
	aR = 3
	Y = e - aR
	bZ = 0
	b0 = base.B2i32(Y != bZ)
	Z = c + aR
	if Z&aR == bZ {
		j = Z
		k = Y
		o = b0
		goto b
	}
	if Y == 0 {
		j = Z
		k = Y
		o = b0
		goto b
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if dH == 0 {
		B = Z
		C = Y
		goto d
	}
	b1 = 4
	b2 = e - b1
	j = c + b1
	k = b2
	o = base.B2i32(b2 != 0)
b:
	if o == 0 {
		goto i
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if dI == 0 {
		aU = j
		aq = k
		goto j
	}
	if uint32(k) < 4 {
		aU = j
		aq = k
		goto j
	}
	ap = j
	aS = k
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	b3 = dJ ^ 0
	b4 = -2139062144
	if (16843008-b3|b3)&b4 != b4 {
		B = ap
		C = aS
		goto d
	}
	b5 = 4
	b6 = ap + b5
	aT = aS - b5
	if 3 < uint32(aT) {
		ap = b6
		aS = aT
		goto aq
	}
	aU = b6
	aq = aT
j:
	if aq == 0 {
		goto i
	}
	B = aU
	C = aq
d:
	ar = B
	b7 = C
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if 0 == dK {
		goto as
	}
	b8 = 1
	b9 = b7 - b8
	if b9 != 0 {
		ar = ar + b8
		b7 = b9
		goto ar
	}
i:
	as = 0
at:
	if as != 0 {
		aX = as
		aY = J
		cg = K
		goto H
	}
	ca = as
	cb = J
	cc = K
au:
	aV = ca
	aW = cb
	at = cc
	goto C
g:
	aH = 16817496
	bv = 0
	if c&3 == bv {
		goto k
	}
	if e == 0 {
		goto k
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dx == 0 {
		goto av
	}
	bw = 1
	L = e - bw
	bx = 0
	by = base.B2i32(L != bx)
	N = c + bw
	if N&3 == bx {
		h = N
		i = L
		n = by
		goto c
	}
	if L == 0 {
		h = N
		i = L
		n = by
		goto c
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if dy == 0 {
		z = N
		A = L
		goto e
	}
	bz = 2
	O = e - bz
	bA = 0
	bB = base.B2i32(O != bA)
	P = c + bz
	if P&3 == bA {
		h = P
		i = O
		n = bB
		goto c
	}
	if O == 0 {
		h = P
		i = O
		n = bB
		goto c
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dz == 0 {
		z = P
		A = O
		goto e
	}
	aI = 3
	Q = e - aI
	bC = 0
	bD = base.B2i32(Q != bC)
	R = c + aI
	if R&aI == bC {
		h = R
		i = Q
		n = bD
		goto c
	}
	if Q == 0 {
		h = R
		i = Q
		n = bD
		goto c
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if dA == 0 {
		z = R
		A = Q
		goto e
	}
	bE = 4
	bF = e - bE
	h = c + bE
	i = bF
	n = base.B2i32(bF != 0)
c:
	if n == 0 {
		goto l
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dB == 0 {
		aL = h
		am = i
		goto m
	}
	if uint32(i) < 4 {
		aL = h
		am = i
		goto m
	}
	al = h
	aJ = i
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(al)))
	bG = dC ^ 0
	bH = -2139062144
	if (16843008-bG|bG)&bH != bH {
		z = al
		A = aJ
		goto e
	}
	bI = 4
	bJ = al + bI
	aK = aJ - bI
	if 3 < uint32(aK) {
		al = bJ
		aJ = aK
		goto aw
	}
	aL = bJ
	am = aK
m:
	if am == 0 {
		goto l
	}
	z = aL
	A = am
e:
	an = z
	bK = A
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if 0 == dD {
		goto ay
	}
	bL = 1
	bM = bK - bL
	if bM != 0 {
		an = an + bL
		bK = bM
		goto ax
	}
l:
	aM = 0
az:
	if aM != 0 {
		E = c
		w = aM
		x = v
		g = aH
		goto f
	}
	aN = c
	aO = v
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if T != 0 {
		goto aB
	}
	bN = 0
aC:
	if bN == 0 {
		goto aD
	}
	bQ = 1
	if uint32((S-65)&255) < 26 {
		goto aE
	}
	aP = S
aF:
	if uint32((T-65)&255) < 26 {
		goto aG
	}
	aQ = T
aH:
	if aP == aQ&255 {
		aN = aN + bQ
		aO = aO + bQ
		goto aA
	}
	if base.I32_extend8_s(aQ) < base.I32_extend8_s(aP) {
		goto aI
	}
	bR = -1
aJ:
	ao = bR
aK:
	if ao != 0 {
		ca = ao
		cb = v
		cc = aH
		goto au
	}
	E = c
	w = ao
	x = v
	g = aH
	goto f
ao:
	v = 16883043
	goto g
am:
	v = 16848064
	goto g
an:
	v = 16851766
	goto g
k:
	h = c
	i = e
	n = base.B2i32(e != bv)
	goto c
av:
	z = c
	A = e
	goto e
ay:
	aM = an
	goto az
aB:
	bN = S
	goto aC
aD:
	if T&255 != 0 {
		goto aL
	}
	bO = 0
aM:
	if S != 0 {
		goto aN
	}
	bP = bO
aO:
	ao = bP
	goto aK
aL:
	bO = -1
	goto aM
aN:
	bP = 1
	goto aO
aE:
	aP = S | 32
	goto aF
aG:
	aQ = T | 32
	goto aH
aI:
	bR = 1
	goto aJ
h:
	j = c
	k = e
	o = base.B2i32(e != bS)
	goto b
ap:
	B = c
	C = e
	goto d
as:
	as = ar
	goto at
D:
	m.StepsLeft = b - 1
	dM = Fn3569(m, c)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		p = c
		q = aV
		r = d
		s = aW
		t = at
		u = 0
		goto a
	}
	aa = dM
	goto E
F:
	ce = base.B2i32(0 <= aa)
	if 0 <= aa {
		ch = ce
		ab = aa
		ci = at
		goto J
	}
	cf = ce
	goto G
I:
	E = c
	w = aX
	x = aY
	g = 16817496
	goto f
K:
	cj = 0
	if ab < cj {
		D = cj
		goto n
	}
	ck = ab & 16777215
	dR = *(*int32)(unsafe.Add(a, _consts[6]))
	if dR <= ck {
		D = 0
		goto n
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ck<<4)+uint32(_consts[7])))
	D = dS
n:
	dT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cl = base.B2i32(dT != 1)
	if cl == 0 {
		goto aP
	}
	cn = cl
aQ:
	dV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = dV
	w = cn
	x = ab
	g = 16880126
	goto f
aR:
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = D
	m.G0 = d + 48
	m.StepsLeft = b
	return
aP:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(D+71))))
	dU = base.B2i32(cm&1 == 0)
	if cm&1 == 0 {
		goto aR
	}
	cn = dU
	goto aQ
L:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	au = d + 16
	goto M
N:
	av = 0
	dY = m.G1
	if dY == 2 {
		goto aS
	}
	aZ = g
	aw = au
	co = av
	a0 = av
	cp = av
aT:
	d8 = m.G1
	if d8 == 2 {
		goto aU
	}
	a1 = av
aV:
	ef = m.G1
	if ef == 0 {
		goto aW
	}
	a3 = co
	a4 = cp
aX:
	eg = m.G1
	cr = 0
	if base.B2i32(eg == cr)|base.B2i32(a1 == cr) != 0 {
		goto aY
	}
	F = a3
aZ:
	ej = m.G1
	if ej == 0 {
		goto a0
	}
	a5 = a0
a1:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(a1 == 1) != 0 {
		goto a2
	}
a3:
	eo = m.G1
	if eo == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cz = 1
	ey = m.G1
	if ey == cz {
		p = au
		q = w
		r = d
		s = x
		t = g
		u = cz
		goto a
	}
	a6 = cy
	goto O
aS:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 20
	d2 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	d4 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aZ = d3
	aw = d7
	co = d4
	a0 = d5
	cp = d6
	goto aT
p:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = cx
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aZ
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = a4
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 20
	cy = 0
	goto o
aU:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	a1 = ee
	goto aV
aW:
	cq = m.G0
	a2 = cq - 16
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = aw
	a3 = cq
	a4 = a2
	goto aX
aY:
	m.StepsLeft = b - 1
	eh = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		cv = a3
		cw = a0
		cx = 0
		goto p
	}
	F = eh
	goto aZ
a0:
	cs = F + 16
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if ek&32 != 0 {
		goto a5
	}
	ct = cs
a6:
	a5 = ct
	goto a1
a5:
	el = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = el
	goto a6
a2:
	m.StepsLeft = b - 1
	Fn7445(m, F, a5, aZ, aw)
	a = m.M
	b = m.StepsLeft
	cu = 1
	en = m.G1
	if en == cu {
		cv = F
		cw = a5
		cx = cu
		goto p
	}
	goto a3
a4:
	m.G0 = a4 + 16
	cy = F
	goto o
P:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = a6
	cA = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cA
	a7 = cA
	goto Q
R:
	a8 = 0
	eB = m.G1
	if eB == 2 {
		goto a7
	}
	cC = a8
	cD = a8
a8:
	eI = m.G1
	if eI == 2 {
		goto a9
	}
	a9 = a8
ba:
	eP = m.G1
	if eP == 0 {
		goto bb
	}
	ax = cC
	bb = cD
bc:
	eR = m.G1
	cF = 0
	if base.B2i32(eR == cF)|base.B2i32(a9 == cF) != 0 {
		goto bd
	}
	ay = ax
be:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(a9 == 1) != 0 {
		goto bf
	}
	cH = ay
bg:
	eX = m.G1
	if eX == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	e7 = m.G1
	if e7 == 1 {
		p = a7
		q = w
		r = d
		s = x
		t = g
		u = 2
		goto a
	}
	G = cL
	goto S
a7:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 8
	eF = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(cB)))
	eH = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	cC = eG
	cD = eH
	goto a8
r:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = cJ
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cI
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = bb
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 8
	cL = 0
	goto q
a9:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	a9 = eO
	goto ba
bb:
	eQ = m.G0
	ba = eQ - 16
	m.G0 = ba
	cE = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = cE
	ax = cE
	bb = ba
	goto bc
bd:
	ae = 0
	m.StepsLeft = b - 1
	eS = Fn9052(m, ax, ae, -1, ae, ae, ae)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		cI = ax
		cJ = ae
		goto r
	}
	ay = eS
	goto be
bf:
	m.StepsLeft = b - 1
	eV = Fn9053(m, ay)
	a = m.M
	b = m.StepsLeft
	cG = 1
	eW = m.G1
	if eW == cG {
		cI = ay
		cJ = cG
		goto r
	}
	cH = eV
	goto bg
bh:
	m.G0 = bb + 16
	cL = cH
	goto q
T:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = G
	cM = *(*int32)(unsafe.Add(a, uint32(f)+144))
	cN = *(*int32)(unsafe.Add(a, uint32(f)+152))
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cM
	bc = cN
	af = cM
	goto U
V:
	az = 0
	fa = m.G1
	if fa == 2 {
		goto bi
	}
	bd = 16904762
	aA = d
	cO = az
	be = az
	cP = az
bj:
	fk = m.G1
	if fk == 2 {
		goto bk
	}
	bf = az
bl:
	fr = m.G1
	if fr == 0 {
		goto bm
	}
	bh = cO
	bi = cP
bn:
	fs = m.G1
	cR = 0
	if base.B2i32(fs == cR)|base.B2i32(bf == cR) != 0 {
		goto bo
	}
	H = bh
bp:
	fv = m.G1
	if fv == 0 {
		goto bq
	}
	bj = be
br:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(bf == 1) != 0 {
		goto bs
	}
bt:
	fA = m.G1
	if fA == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fK = m.G1
	if fK == 1 {
		p = G
		q = bc
		r = d
		s = af
		t = g
		u = 3
		goto a
	}
	ai = cY
	goto W
bi:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 20
	fe = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(ag)))
	fg = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bd = ff
	aA = fj
	cO = fg
	be = fh
	cP = fi
	goto bj
t:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = cX
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bd
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = bi
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 20
	cY = 0
	goto s
bk:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bf = fq
	goto bl
bm:
	cQ = m.G0
	bg = cQ - 16
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = aA
	bh = cQ
	bi = bg
	goto bn
bo:
	m.StepsLeft = b - 1
	ft = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		cV = bh
		cW = be
		cX = 0
		goto t
	}
	H = ft
	goto bp
bq:
	cS = H + 16
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if fw&32 != 0 {
		goto bv
	}
	cT = cS
bw:
	bj = cT
	goto br
bv:
	fx = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = fx
	goto bw
bs:
	m.StepsLeft = b - 1
	Fn7445(m, H, bj, bd, aA)
	a = m.M
	b = m.StepsLeft
	cU = 1
	fz = m.G1
	if fz == cU {
		cV = H
		cW = bj
		cX = cU
		goto t
	}
	goto bt
bu:
	m.G0 = bi + 16
	cY = H
	goto s
X:
	cZ = 0
	fM = m.G1
	if fM == 2 {
		goto bx
	}
	bl = G
	bm = ai
	c0 = cZ
by:
	fU = m.G1
	if fU == 2 {
		goto bz
	}
	c1 = cZ
bA:
	f1 = m.G1
	if f1 == 0 {
		goto bB
	}
	aC = bm
	bn = c0
bC:
	f3 = m.G1
	c2 = 0
	if base.B2i32(f3 == c2)|base.B2i32(c1 == c2) != 0 {
		goto bD
	}
	c4 = aC
bE:
	f6 = m.G1
	if f6 == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gg = m.G1
	if gg == 1 {
		p = G
		q = ai
		r = d
		s = af
		t = g
		u = 4
		goto a
	}
	c6 = c5
	goto Y
bx:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 12
	fQ = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(bk)))
	fS = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	bl = fR
	bm = fS
	c0 = fT
	goto by
bG:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = 0
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bl
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = bn
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 12
	c5 = 0
	goto u
bz:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	c1 = f0
	goto bA
bB:
	f2 = m.G0
	aB = f2 - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bm
	aC = aB + 12
	bn = aB
	goto bC
bD:
	c3 = 1
	m.StepsLeft = b - 1
	f4 = Fn3084(m, c3, aC, bl)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == c3 {
		goto bG
	}
	c4 = f4
	goto bE
bF:
	m.G0 = bn + 16
	c5 = c4
	goto u
Z:
	aD = c6
	goto aa
ab:
	m.StepsLeft = b - 1
	gj = Fn4138(m, 3, aD)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		p = aD
		q = ai
		r = d
		s = af
		t = g
		u = 5
		goto a
	}
	aj = gj
	goto ac
ad:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bp
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bp
	gm = *(*int32)(unsafe.Add(a, uint32(f)+48))
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = gm - c7
	gn = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = gn - c7
	gp = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aE = d + 20
	aF = gp
	aG = bp
	goto ae
af:
	m.StepsLeft = b - 1
	Fn6334(m, f, aj, aE, aG, aF)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		p = aj
		q = aE
		r = aF
		s = aG
		t = g
		u = 6
		goto a
	}
	goto ag
ah:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+204))
	m.StepsLeft = b - 1
	Fn5873(m, c8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4541(m, c8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+204)) = 0
	goto ai
aj:
	gu = m.G1
	if gu == 2 {
		goto bH
	}
	bq = aj
bI:
	gB = m.G1
	gC = m.G1
	if gC == 2 {
		goto bJ
	}
	c9 = 0
bK:
	if base.B2i32(gB == 0)|base.B2i32(c9 == 0) != 0 {
		goto bL
	}
bM:
	gK = m.G1
	if gK == 0 {
		goto bN
	}
bO:
	gV = m.G1
	if gV == 1 {
		p = aj
		q = aE
		r = aF
		s = aG
		t = g
		u = 7
		goto a
	}
	goto ak
bH:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	bq = gA
	goto bI
bP:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	da = 4
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + da
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = bq
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + da
	goto bO
bJ:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	c9 = gI
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn4134(m, bq, 6, 10)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		goto bP
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1000(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, V, W, X, Y, Z, aa, ab, ac, k, ad, a8, a9, ba, bb, bc int64
	var bd, be, bf, ae, aq, bg, ar, G, as, bh, at, v, au, H, av, I int64
	var aw, w, ax, l, bi, bj, bk, bl, bm, bn, bo, bp, b9, bq, br, bs int64
	var af, ay, J, az, bt, aA, x, aB, K, aC, y, aD, L, aE, bu, aF int64
	var ca, cb, aG, aH, bv, cc, bw, bx, by, cd, ce, ag, ah, bz, bA, bB int64
	var bC, bD, bE, bF, bG, ai, aI, bH, aJ, N, aK, bI, aL, z, aM, O int64
	var aN, P, aO, A, aP, n, bJ, bK, bL, bM, bN, bO, bP, bQ, cf, bR int64
	var bS, bT, aj, aQ, Q, aR, bU, aS, B, aT, R, aU, C, aV, S, aW int64
	var bV, aX, cg, ch, aY, aZ, bW, ci, bX, bY, bZ, o, c, d, e, f int64
	var g, h, i, p, q, r, s, t int64
	var u, D, cj, b0, b1, b2, ak, T, a0, b3, a1, a2, E, a3, al, am int32
	var b4, b5, ck, an, U, a4, b6, a5, a6, F, a7, ao, ap, b7, b8 int32
	if l1 != 0 {
		j = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		V = 56
		W = 65280
		X = 40
		Y = 16711680
		Z = 24
		aa = 4278190080
		ab = 8
		ac = j<<(uint(V)%64) | j&W<<(uint(X)%64) | (j&Y<<(uint(Z)%64) | j&aa<<(uint(ab)%64)) | (int64(uint64(j)>>(uint(ab)%64))&aa | int64(uint64(j)>>(uint(Z)%64))&Y | (int64(uint64(j)>>(uint(X)%64))&W | int64(uint64(j)>>(uint(V)%64))))
		*(*int64)(unsafe.Add(a, uint32(l0)+64)) = ac
		k = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		ad = k<<(uint(V)%64) | k&W<<(uint(X)%64) | (k&Y<<(uint(Z)%64) | k&aa<<(uint(ab)%64)) | (int64(uint64(k)>>(uint(ab)%64))&aa | int64(uint64(k)>>(uint(Z)%64))&Y | (int64(uint64(k)>>(uint(X)%64))&W | int64(uint64(k)>>(uint(V)%64))))
		*(*int64)(unsafe.Add(a, uint32(l0)+72)) = ad
		u = l0 + 80
		D = int32(uint32(base.I32_wrap_i64(j))>>3) & 127
		if D != 0 {
			cj = 128
			*(*uint8)(unsafe.Add(a, uint32(D+u))) = uint8(cj)
			b0 = D + 1
			if uint32(D) <= 111 {
				b1 = 111 - D
				if b1 == 0 {
					ag = ad
					ah = ac
				} else {
					base.MemoryFill(m, u+b0, int32(0), b1)
					ag = ad
					ah = ac
				}
			} else {
				if D == 127 {
				} else {
					b2 = D ^ 127
					if b2 == 0 {
					} else {
						base.MemoryFill(m, u+b0, int32(0), b2)
					}
				}
				ak = l0 + 80
				a8 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
				a9 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
				ba = *(*int64)(unsafe.Add(a, uint32(l0)+40))
				bb = *(*int64)(unsafe.Add(a, uint32(l0)+48))
				bc = *(*int64)(unsafe.Add(a, uint32(l0)+56))
				bd = *(*int64)(unsafe.Add(a, uint32(l0)+16))
				be = *(*int64)(unsafe.Add(a, uint32(l0)+8))
				bf = *(*int64)(unsafe.Add(a, uint32(l0)))
				aq = ba
				ar = bc
				as = be
				at = a8
				au = a9
				av = bb
				aw = bd
				ax = bf
				a0 = 0
				ae = aq
				bg = ar
				G = as
				bh = at
				v = au
				H = av
				I = aw
				w = ax
				T = a0
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					l = *(*int64)(unsafe.Add(a, uint32(u+T)))
					bi = 56
					bj = 65280
					bk = 40
					bl = 16711680
					bm = 24
					bn = 4278190080
					bo = 8
					bp = l<<(uint(bi)%64) | l&bj<<(uint(bk)%64) | (l&bl<<(uint(bm)%64) | l&bn<<(uint(bo)%64)) | (int64(uint64(l)>>(uint(bo)%64))&bn | int64(uint64(l)>>(uint(bm)%64))&bl | (int64(uint64(l)>>(uint(bk)%64))&bj | int64(uint64(l)>>(uint(bi)%64))))
					*(*int64)(unsafe.Add(a, uint32(l0+T+80))) = bp
					b9 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[10])))
					bq = b9 + (bp + (bg + (base.I64_rotl(v, int64(50)) ^ base.I64_rotl(v, int64(46)) ^ base.I64_rotl(v, int64(23))) + (H ^ (H^ae)&v)))
					br = bq + (base.I64_rotl(w, int64(36)) ^ base.I64_rotl(w, int64(30)) ^ base.I64_rotl(w, int64(25)) + (w&(G^I) ^ G&I))
					bs = bh + bq
					b3 = T + 8
					if b3 != 128 {
						aq = v
						ar = H
						as = w
						at = I
						au = bs
						av = ae
						aw = G
						ax = br
						a0 = b3
						ae = aq
						bg = ar
						G = as
						bh = at
						v = au
						H = av
						I = aw
						w = ax
						T = a0
						continue
					}
					break
					break
				}
				a2 = 17313616
				ay = v
				az = w
				aA = H
				aB = bs
				aC = ae
				aD = br
				aE = G
				aF = I
				a3 = 30
				a1 = a2
				af = ay
				J = az
				bt = aA
				x = aB
				K = aC
				y = aD
				L = aE
				bu = aF
				E = a3
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					al = 15
					am = 3
					b4 = ak + (E-14)&al<<(uint(am)%32)
					ca = *(*int64)(unsafe.Add(a, uint32(b4)))
					cb = *(*int64)(unsafe.Add(a, uint32(ak+(E-5)&al<<(uint(am)%32))))
					aG = *(*int64)(unsafe.Add(a, uint32(ak+(E-13)&al<<(uint(am)%32))))
					aH = *(*int64)(unsafe.Add(a, uint32(ak+E&al<<(uint(am)%32))))
					bv = ca + (cb + (base.I64_rotl(aG, int64(63)) ^ base.I64_rotl(aG, int64(56)) ^ int64(uint64(aG)>>7)) + (base.I64_rotl(aH, int64(45)) ^ base.I64_rotl(aH, int64(3)) ^ int64(uint64(aH)>>6)))
					*(*int64)(unsafe.Add(a, uint32(b4))) = bv
					cc = *(*int64)(unsafe.Add(a, uint32(a1)))
					bw = bv + (cc + (bt + (base.I64_rotl(x, int64(50)) ^ base.I64_rotl(x, int64(46)) ^ base.I64_rotl(x, int64(23))) + (K ^ (K^af)&x)))
					bx = base.I64_rotl(y, int64(36)) ^ base.I64_rotl(y, int64(30)) ^ base.I64_rotl(y, int64(25)) + (y&(J^L) ^ J&L) + bw
					by = bw + bu
					b5 = E + 1
					if b5 != 94 {
						a2 = a1 + 8
						ay = x
						az = y
						aA = K
						aB = by
						aC = af
						aD = bx
						aE = J
						aF = L
						a3 = b5
						a1 = a2
						af = ay
						J = az
						bt = aA
						x = aB
						K = aC
						y = aD
						L = aE
						bu = aF
						E = a3
						continue
					}
					break
					break
				}
				*(*int64)(unsafe.Add(a, uint32(l0)+56)) = K + bc
				*(*int64)(unsafe.Add(a, uint32(l0)+48)) = af + bb
				*(*int64)(unsafe.Add(a, uint32(l0)+40)) = x + ba
				*(*int64)(unsafe.Add(a, uint32(l0)+32)) = by + a9
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L + a8
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J + bd
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y + be
				*(*int64)(unsafe.Add(a, uint32(l0))) = bx + bf
				base.MemoryFill(m, u, int32(0), int32(112))
				cd = *(*int64)(unsafe.Add(a, uint32(l0)+64))
				ce = *(*int64)(unsafe.Add(a, uint32(l0)+72))
				ag = ce
				ah = cd
			}
		} else {
			base.MemoryFill(m, u, int32(0), int32(112))
			ck = 128
			*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ck)
			ag = ad
			ah = ac
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+200)) = ah
		*(*int64)(unsafe.Add(a, uint32(l0)+192)) = ag
		an = l0 + 80
		bz = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		bA = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		bB = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		bC = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		bD = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		bE = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		bF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		bG = *(*int64)(unsafe.Add(a, uint32(l0)))
		aI = bB
		aJ = bD
		aK = bF
		aL = bz
		aM = bA
		aN = bC
		aO = bE
		aP = bG
		a4 = 0
		ai = aI
		bH = aJ
		N = aK
		bI = aL
		z = aM
		O = aN
		P = aO
		A = aP
		U = a4
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			n = *(*int64)(unsafe.Add(a, uint32(u+U)))
			bJ = 56
			bK = 65280
			bL = 40
			bM = 16711680
			bN = 24
			bO = 4278190080
			bP = 8
			bQ = n<<(uint(bJ)%64) | n&bK<<(uint(bL)%64) | (n&bM<<(uint(bN)%64) | n&bO<<(uint(bP)%64)) | (int64(uint64(n)>>(uint(bP)%64))&bO | int64(uint64(n)>>(uint(bN)%64))&bM | (int64(uint64(n)>>(uint(bL)%64))&bK | int64(uint64(n)>>(uint(bJ)%64))))
			*(*int64)(unsafe.Add(a, uint32(l0+U+80))) = bQ
			cf = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[10])))
			bR = cf + (bQ + (bH + (base.I64_rotl(z, int64(50)) ^ base.I64_rotl(z, int64(46)) ^ base.I64_rotl(z, int64(23))) + (O ^ (O^ai)&z)))
			bS = bR + (base.I64_rotl(A, int64(36)) ^ base.I64_rotl(A, int64(30)) ^ base.I64_rotl(A, int64(25)) + (A&(N^P) ^ N&P))
			bT = bI + bR
			b6 = U + 8
			if b6 != 128 {
				aI = z
				aJ = O
				aK = A
				aL = P
				aM = bT
				aN = ai
				aO = N
				aP = bS
				a4 = b6
				ai = aI
				bH = aJ
				N = aK
				bI = aL
				z = aM
				O = aN
				P = aO
				A = aP
				U = a4
				continue
			}
			break
			break
		}
		a6 = 17313616
		aQ = z
		aR = A
		aS = O
		aT = bT
		aU = ai
		aV = bS
		aW = N
		aX = P
		a7 = 30
		a5 = a6
		aj = aQ
		Q = aR
		bU = aS
		B = aT
		R = aU
		C = aV
		S = aW
		bV = aX
		F = a7
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			ao = 15
			ap = 3
			b7 = an + (F-14)&ao<<(uint(ap)%32)
			cg = *(*int64)(unsafe.Add(a, uint32(b7)))
			ch = *(*int64)(unsafe.Add(a, uint32(an+(F-5)&ao<<(uint(ap)%32))))
			aY = *(*int64)(unsafe.Add(a, uint32(an+(F-13)&ao<<(uint(ap)%32))))
			aZ = *(*int64)(unsafe.Add(a, uint32(an+F&ao<<(uint(ap)%32))))
			bW = cg + (ch + (base.I64_rotl(aY, int64(63)) ^ base.I64_rotl(aY, int64(56)) ^ int64(uint64(aY)>>7)) + (base.I64_rotl(aZ, int64(45)) ^ base.I64_rotl(aZ, int64(3)) ^ int64(uint64(aZ)>>6)))
			*(*int64)(unsafe.Add(a, uint32(b7))) = bW
			ci = *(*int64)(unsafe.Add(a, uint32(a5)))
			bX = bW + (ci + (bU + (base.I64_rotl(B, int64(50)) ^ base.I64_rotl(B, int64(46)) ^ base.I64_rotl(B, int64(23))) + (R ^ (R^aj)&B)))
			bY = base.I64_rotl(C, int64(36)) ^ base.I64_rotl(C, int64(30)) ^ base.I64_rotl(C, int64(25)) + (C&(Q^S) ^ Q&S) + bX
			bZ = bX + bV
			b8 = F + 1
			if b8 != 94 {
				a6 = a5 + 8
				aQ = B
				aR = C
				aS = R
				aT = bZ
				aU = aj
				aV = bY
				aW = Q
				aX = S
				a7 = b8
				a5 = a6
				aj = aQ
				Q = aR
				bU = aS
				B = aT
				R = aU
				C = aV
				S = aW
				bV = aX
				F = a7
				continue
			}
			break
			break
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = R + bD
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aj + bC
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = B + bB
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bZ + bA
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = S + bz
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Q + bE
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C + bF
		*(*int64)(unsafe.Add(a, uint32(l0))) = bY + bG
		o = *(*int64)(unsafe.Add(a, uint32(l0)))
		c = 56
		d = 65280
		e = 40
		f = 16711680
		g = 24
		h = 4278190080
		i = 8
		*(*int64)(unsafe.Add(a, uint32(l1))) = o<<(uint(c)%64) | o&d<<(uint(e)%64) | (o&f<<(uint(g)%64) | o&h<<(uint(i)%64)) | (int64(uint64(o)>>(uint(i)%64))&h | int64(uint64(o)>>(uint(g)%64))&f | (int64(uint64(o)>>(uint(e)%64))&d | int64(uint64(o)>>(uint(c)%64))))
		p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))
		q = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(l1)+16)) = q<<(uint(c)%64) | q&d<<(uint(e)%64) | (q&f<<(uint(g)%64) | q&h<<(uint(i)%64)) | (int64(uint64(q)>>(uint(i)%64))&h | int64(uint64(q)>>(uint(g)%64))&f | (int64(uint64(q)>>(uint(e)%64))&d | int64(uint64(q)>>(uint(c)%64))))
		r = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(l1)+24)) = r<<(uint(c)%64) | r&d<<(uint(e)%64) | (r&f<<(uint(g)%64) | r&h<<(uint(i)%64)) | (int64(uint64(r)>>(uint(i)%64))&h | int64(uint64(r)>>(uint(g)%64))&f | (int64(uint64(r)>>(uint(e)%64))&d | int64(uint64(r)>>(uint(c)%64))))
		s = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(l1)+32)) = s<<(uint(c)%64) | s&d<<(uint(e)%64) | (s&f<<(uint(g)%64) | s&h<<(uint(i)%64)) | (int64(uint64(s)>>(uint(i)%64))&h | int64(uint64(s)>>(uint(g)%64))&f | (int64(uint64(s)>>(uint(e)%64))&d | int64(uint64(s)>>(uint(c)%64))))
		t = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		*(*int64)(unsafe.Add(a, uint32(l1)+40)) = t<<(uint(c)%64) | t&d<<(uint(e)%64) | (t&f<<(uint(g)%64) | t&h<<(uint(i)%64)) | (int64(uint64(t)>>(uint(i)%64))&h | int64(uint64(t)>>(uint(g)%64))&f | (int64(uint64(t)>>(uint(e)%64))&d | int64(uint64(t)>>(uint(c)%64))))
	} else {
	}
	base.MemoryFill(m, l0, int32(0), int32(208))
	m.StepsLeft = b
	return 1
}
func Fn1261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, f3, f4, f5, f6, f7, N, f8, f9, ga, gb, gc, j, t, bY, bZ int32
	var ag, gd, ge, gf, gg, gh, gi, gj, n, gk, gl, b0, g, ah, gm, ai int32
	var gn, b1, aj, i, gp, ak, O, b2, aP, b3, al, aQ, aR, gq, b4, gr int32
	var gs, gt, gu, gv, gw, gx, am, gy, gz, gA, gB, gC, gD, gE, gF, b5 int32
	var b6, gG, gH, b7, gI, gJ, gK, gL, gM, gN, b8, gO, gP, gQ, gR, gS int32
	var b9, gT, ca, cb, an, ao, gU, cc, cd, aS, aT, aU, gV, P, ap, aq int32
	var ar, gW, ce, gX, gY, as, Q, R, S, gZ, u, aV, T, h, g0, g1 int32
	var at, g2, g3, g4, aW, g5, au, g6, g7, av, U, g8, cf, g9, ha, V int32
	var hb, cg, ch, W, ci, aX, hc, aw, hd, aY, he, hf, hg, hh, hi, cj int32
	var hj, hk, ax, ck, hl, hm, hn, ho, hp, hq, hr, cl, hs, cm, v, cn int32
	var ht, hu, hv, co, hw, hx, aZ, hy, cp, hz, hA, hB, hC, hD, hE, hF int32
	var cq, hG, hH, hI, cr, hJ, cs, hK, a0, a1, hL, hM, w, k, y, z int32
	var ct, hN, a2, a3, cu, cv, cw, a4, cx, cy, cz, cA, cB, a5, e, hO int32
	var cC, hP, cD, hQ, cE, hR, cF, hS, cG, hT, cH, hU, cI, hV, cJ, hW int32
	var cK, hX, cL, hY, cM, hZ, cN, h0, cO, h1, cP, h2, cQ, h3, a6, cR int32
	var cS, cT, ay, az, cU, a7, A, cV, cW, cX, cY, c, cZ, c0, c1, h4 int32
	var c2, h5, c3, h6, c4, h7, c5, h8, c6, h9, c7, ia, c8, ib, c9, ic int32
	var da, id, db, ie, dc, ig, dd, ih, de, ii, df, ij, dg, dh, ik, aA int32
	var a8, di, dj, aB, a9, X, ba, bb, dk, dl, dm, bc, dn, do, dp, bd int32
	var dq, dr, il, be, ds, dt, du, dv, bf, bg, dw, B, dx, dy, im, dz int32
	var in, dA, io, dB, ip, bh, dC, dD, dE, Y, bi, dF, iq, dG, dH, bj int32
	var dI, dJ, dK, bk, dL, dM, ir, bl, dN, dO, dP, dQ, bm, bn, dR, C int32
	var dS, dT, is, dU, it, dV, iu, dW, iv, bo, dX, dY, dZ, bp, bq, d0 int32
	var iw, ix, d1, d2, d3, br, iy, Z, aC, aa, iz, d4, iA, iB, ab, iC int32
	var d5, bs, iD, ac, d6, bt, iE, aD, iF, bu, iG, iH, iI, iJ, iK, d7 int32
	var iL, iM, aE, d8, iN, iO, iP, iQ, iR, iS, iT, d9, iU, ea, D, eb int32
	var iV, iW, iX, ec, iY, iZ, ed, i0, i1, i2, i3, i4, i5, i6, i7, ee int32
	var i8, i9, ja, jb, jc, aF, bv, jd, je, x, l, E, F, ef, jf, bw int32
	var bx, eg, eh, ei, by, ej, ek, el, em, en, bz, f, jg, eo, jh, ep int32
	var ji, eq, jj, er, jk, es, jl, et, jm, eu, jn, ev, jo, ew, jp, ex int32
	var jq, ey, jr, ez, js, eA, jt, eB, ju, eC, jv, bA, eD, eE, eF, aG int32
	var aH, eG, bB, G, eH, eI, eJ, eK, d, eL, eM, eN, jw, eO, jx, eP int32
	var jy, eQ, jz, eR, jA, eS, jB, eT, jC, eU, jD, eV, jE, eW, jF, eX int32
	var jG, eY, jH, eZ, jI, e0, jJ, e1, jK, e2, e3, jL, aI, bC, e4, e5 int32
	var aJ, bD, ad, bE, bF, e6, e7, e8, bG, e9, fa, fb, bH, fc, fd, jM int32
	var bI, fe, ff, fg, fh, bJ, bK, fi, H, fj, fk, jN, fl, jO, fm, jP int32
	var fn, jQ, bL, fo, fp, fq, ae, bM, fr, jR, fs, ft, bN, fu, fv, fw int32
	var bO, fx, fy, jS, bP, fz, fA, fB, fC, bQ, bR, fD, I, fE, fF, jT int32
	var fG, jU, fH, jV, fI, jW, bS, fJ, fK, fL, bT, bU, fM, jX, jY, fN int32
	var fO, fP, bV, fQ, fR, fS, J, aK, aL, aM, jZ, fT, j0, j1, j2, j3 int32
	var j4, fU, j5, j6, K, fV, j7, j8, j9, ka, kb, kc, kd, fW, ke, fX int32
	var kf, aN, kg, fY, bW, kh, ki, L, kj, fZ, kk, f0, kl, km, kn, ko int32
	var kp, kq, f1, kr, ks, kt, bX, ku, f2, kv, o, p, q, r, s, kw int32
	var kx, ky, kz, kA, kB, af, kC, kD, kE int32
	aO = 0
	f3 = m.G1
	if f3 == 2 {
		goto x
	}
	j = l0
	t = l1
	bY = l2
	bZ = aO
	ag = aO
y:
	gd = m.G1
	if gd == 2 {
		goto z
	}
	n = aO
A:
	gk = m.G1
	if gk == 0 {
		goto B
	}
	g = bY
	ah = bZ
C:
	gm = m.G1
	if gm == 0 {
		goto D
	}
	ai = ah
E:
	gn = m.G1
	if gn == 0 {
		goto F
	}
	aj = ai
	i = ag
G:
	gp = m.G1
	if gp == 0 {
		goto H
	}
	al = j
	aQ = t
	aR = aj
I:
	gq = m.G1
	b4 = 0
	if base.B2i32(gq == b4)|base.B2i32(n == b4) != 0 {
		goto J
	}
	ca = al
K:
	cb = aQ
	an = aR
	ao = ca
L:
	gU = m.G1
	if gU == 0 {
		goto M
	}
	cd = ao
	aS = cb
	aT = an
	aU = i
N:
	gV = m.G1
	if gV == 0 {
		goto O
	}
	P = cd
	ap = aS
	aq = aT
	ar = aU
g:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(n == 1) != 0 {
		goto P
	}
Q:
	gY = m.G1
	if gY == 0 {
		goto R
	}
	as = P
	Q = ap
	R = aq
	S = ar
b:
	gZ = m.G1
	if gZ == 0 {
		goto S
	}
	u = as
	aV = Q
	T = R
	h = S
h:
	g0 = m.G1
	if g0 == 0 {
		goto T
	}
	at = aV
U:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(n == 2) != 0 {
		goto V
	}
	aW = at
W:
	g5 = m.G1
	if g5 != 0 {
		goto X
	}
	au = base.B2i32(aW == 0)
Y:
	g6 = m.G1
	if g6 == 0 {
		goto Z
	}
	av = au
	U = T
aa:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(n == 3) != 0 {
		goto ab
	}
	V = av
ac:
	hb = m.G1
	if hb == 0 {
		goto ad
	}
	ch = V
ae:
	W = u
	ci = ch
	aX = U
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = m.G1
	if hc != 0 {
		goto ag
	}
	aw = g + 24
ah:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(n == 4) != 0 {
		goto ai
	}
	cs = aw
aj:
	hK = m.G1
	if hK == 0 {
		goto ak
	}
	Z = W
	aC = cs
	aa = aX
al:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(n == 5) != 0 {
		goto am
	}
	ab = aC
an:
	iC = m.G1
	if iC == 0 {
		goto ao
	}
	bs = ab
ap:
	iD = m.G1
	if iD == 0 {
		J = Z
		aK = bs
		aL = aa
		aM = h
		goto c
	}
	ac = Z
	d6 = bs
	bt = aa
aq:
	iE = m.G1
	if iE != 0 {
		goto ar
	}
	aD = g + 28
as:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(n == 6) != 0 {
		goto at
	}
au:
	jc = m.G1
	if jc == 0 {
		goto av
	}
	fQ = ac
	fR = aD
	fS = bt
aw:
	J = fQ
	aK = fR
	aL = fS
	aM = h
c:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(n == 7) != 0 {
		goto ax
	}
	f2 = J
ay:
	kv = m.G1
	if kv == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 20
	f7 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(N)))
	f9 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(N)+16))
	gc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	j = f8
	t = gc
	bY = f9
	bZ = ga
	ag = gb
	goto y
a:
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = s
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 4
	kB = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(af))) = o
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = r
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 20
	m.StepsLeft = b
	return 0
z:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	n = gj
	goto A
B:
	gl = m.G0
	b0 = gl - 32
	m.G0 = b0
	g = b0
	ah = base.B2i32(j < 0)
	goto C
D:
	if ah != 0 {
		P = j
		ap = t
		aq = ah
		ar = ag
		goto g
	}
	ai = base.B2i32(j == 0)
	goto E
F:
	if ai != 0 {
		cd = j
		aS = t
		aT = ai
		aU = ag
		goto N
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = b1
	aj = base.B2i32(j == 1)
	i = b1
	goto G
H:
	if aj != 0 {
		aP = aj
		goto i
	}
	ak = base.B2i32(j != 2)
	if j != 2 {
		P = j
		ap = t
		aq = ak
		ar = i
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if O == 2 {
		aP = ak
		goto i
	}
	b2 = base.B2i32(O&1 == 0)
	if O&1 != 0 {
		cb = b2
		an = ak
		ao = O >> 1
		goto L
	}
	al = O
	aQ = b2
	aR = ak
	goto I
i:
	b3 = base.B2i32(i == 2)
	if i == 2 {
		as = 0
		Q = b3
		R = aP
		S = i
		goto b
	}
	u = 1
	aV = b3
	T = aP
	h = i
	goto h
J:
	gr = m.G1
	if gr == 2 {
		goto aA
	}
	am = al
aB:
	gy = m.G1
	gz = m.G1
	if gz == 2 {
		goto aC
	}
	b5 = 0
aD:
	if base.B2i32(gy == 0)|base.B2i32(b5 == 0) != 0 {
		goto aE
	}
	b7 = am
aF:
	gI = m.G1
	if gI == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gT = m.G1
	if gT == 1 {
		o = al
		p = aQ
		q = aR
		r = i
		s = 0
		goto a
	}
	ca = b9
	goto K
aA:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	am = gx
	goto aB
aH:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = b6
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	b8 = 4
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + b8
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = am
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + b8
	b9 = 0
	goto j
aC:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	b5 = gF
	goto aD
aE:
	b6 = 0
	m.StepsLeft = b - 1
	gG = Fn5926(m, am, b6)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		goto aH
	}
	b7 = gG
	goto aF
aG:
	b9 = b7
	goto j
M:
	cc = base.B2i32(i != 2)
	if i != 2 {
		u = ao
		aV = cc
		T = an
		h = i
		goto h
	}
	as = ao
	Q = cc
	R = an
	S = i
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 2
	as = 0
	Q = aS
	R = aT
	S = aU
	goto b
P:
	m.StepsLeft = b - 1
	Fn8601(m, P, 0, 2)
	a = m.M
	b = m.StepsLeft
	ce = 1
	gX = m.G1
	if gX == ce {
		o = P
		p = ap
		q = aq
		r = ar
		s = ce
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	J = 1
	aK = Q
	aL = R
	aM = S
	goto c
T:
	g1 = *(*int32)(unsafe.Add(a, _consts[11]))
	at = g1
	goto U
V:
	m.StepsLeft = b - 1
	g3 = Fn6075(m, h, at)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		o = u
		p = at
		q = T
		r = h
		s = 2
		goto a
	}
	aW = g3
	goto W
X:
	au = aW
	goto Y
Z:
	if au != 0 {
		ac = u
		d6 = au
		bt = T
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 16385
	g7 = *(*int32)(unsafe.Add(a, _consts[12]))
	av = g7
	U = g + 16
	goto aa
ab:
	cf = 1
	m.StepsLeft = b - 1
	g9 = Fn8625(m, h, av, cf, U)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == cf {
		o = u
		p = av
		q = U
		r = h
		s = 3
		goto a
	}
	V = g9
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = V
	cg = base.B2i32(V == 2)
	if V == 2 {
		J = u
		aK = cg
		aL = U
		aM = h
		goto c
	}
	ch = cg
	goto ae
ag:
	aw = ci
	goto ah
ai:
	aY = 0
	he = m.G1
	if he == 2 {
		goto aI
	}
	ax = aw
	ck = aY
aJ:
	hl = m.G1
	if hl == 2 {
		goto aK
	}
	cl = aY
aL:
	hs = m.G1
	if hs == 0 {
		goto aM
	}
	v = ck
	cn = aY
aN:
	ht = m.G1
	if ht == 0 {
		goto aO
	}
aP:
	hv = m.G1
	co = 0
	if base.B2i32(hv == co)|base.B2i32(cl == co) != 0 {
		goto aQ
	}
	aZ = v
aR:
	hy = m.G1
	if hy == 0 {
		goto aS
	}
aT:
	cp = aZ
aU:
	hz = m.G1
	if hz == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hJ = m.G1
	if hJ == 1 {
		o = W
		p = aw
		q = aX
		r = h
		s = 4
		goto a
	}
	cs = cr
	goto aj
aI:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 8
	hi = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(cj)))
	hk = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ax = hj
	ck = hk
	goto aJ
aW:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = 0
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = ax
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = v
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 8
	cr = 0
	goto k
aK:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	cl = hr
	goto aL
aM:
	cm = *(*int32)(unsafe.Add(a, uint32(ax)))
	v = cm
	cn = base.B2i32(cm == 0)
	goto aN
aO:
	if cn != 0 {
		goto l
	}
	if v&3 != 0 {
		goto l
	}
	hu = *(*int32)(unsafe.Add(a, uint32(v)))
	if hu&31 == 5 {
		cp = v
		goto aU
	}
l:
	goto aP
aQ:
	m.StepsLeft = b - 1
	hw = Fn6094(m, v, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		goto aW
	}
	aZ = hw
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(ax))) = aZ
	goto aT
aV:
	cr = cp
	goto k
ak:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a1 = a0 + 16
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+1)))
	if hL&32 != 0 {
		goto aX
	}
	w = a1
aY:
	k = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	y = W & 65535
	z = int32(uint32(W) >> 16)
	ct = 1
	if k == ct {
		goto aZ
	}
	if w != 0 {
		goto a0
	}
	d3 = ct
a1:
	br = d3
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = 16385
	iy = *(*int32)(unsafe.Add(a, _consts[12]))
	Z = br
	aC = iy
	aa = a1
	goto al
aX:
	hM = *(*int32)(unsafe.Add(a, uint32(a1)))
	w = hM
	goto aY
aZ:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	a2 = y + hN
	if 65520 < uint32(a2) {
		goto a2
	}
	a3 = a2
a3:
	cu = a3 + z
	cv = cu << 16
	if 65520 < uint32(cu) {
		goto a4
	}
	cw = cv
a5:
	br = cw | a3
	goto m
a2:
	a3 = a2 - 65521
	goto a3
a4:
	cw = cv + 983040
	goto a5
a0:
	if 16 <= uint32(k) {
		goto a6
	}
	if k == 0 {
		Y = y
		bi = z
		goto n
	}
	dl = k & 3
	if dl == 0 {
		goto a7
	}
	dm = k
	bc = w
	dn = y
	do = z
	dp = dl
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = 1
	dq = bc + bd
	dr = dm - bd
	il = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	be = dn + il
	ds = be + do
	dt = dp - bd
	if dt != 0 {
		dm = dr
		bc = dq
		dn = be
		do = ds
		dp = dt
		goto a8
	}
	du = dr
	dv = dq
	bf = be
	bg = ds
a9:
	if uint32(k) < 4 {
		Y = bf
		bi = bg
		goto n
	}
	dw = du
	B = dv
	dx = bf
	dy = bg
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	dz = dx + im
	in = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	dA = dz + in
	io = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	dB = dA + io
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(B+3))))
	bh = dB + ip
	dC = bh + (dB + (dA + (dy + dz)))
	dD = 4
	dE = dw - dD
	if dE != 0 {
		dw = dE
		B = B + dD
		dx = bh
		dy = dC
		goto ba
	}
	Y = bh
	bi = dC
n:
	dF = 65521
	iq = base.I32_rem_u_s(bi, dF)
	if 65520 < uint32(Y) {
		goto bb
	}
	dG = Y
bc:
	br = iq<<16 | dG
	goto m
o:
	d3 = d2<<16 | d1
	goto a1
d:
	d0 = 65521
	iw = base.I32_rem_u_s(bq, d0)
	ix = base.I32_rem_u_s(bp, d0)
	d1 = ix
	d2 = iw
	goto o
p:
	if uint32(X) < 4 {
		bp = bm
		bq = bn
		goto d
	}
	dR = dP
	C = dQ
	dS = bm
	dT = bn
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	dU = dS + is
	it = int32(*(*uint8)(unsafe.Add(a, uint32(C+1))))
	dV = dU + it
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(C+2))))
	dW = dV + iu
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(C+3))))
	bo = dW + iv
	dX = bo + (dW + (dV + (dT + dU)))
	dY = 4
	dZ = dR - dY
	if dZ != 0 {
		dR = dZ
		C = C + dY
		dS = bo
		dT = dX
		goto bd
	}
	bp = bo
	bq = dX
	goto d
be:
	dH = X
	bj = a9
	dI = ba
	dJ = bb
	dK = dk
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 1
	dL = bj + bk
	dM = dH - bk
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	bl = dI + ir
	dN = bl + dJ
	dO = dK - bk
	if dO != 0 {
		dH = dM
		bj = dL
		dI = bl
		dJ = dN
		dK = dO
		goto bf
	}
	dP = dM
	dQ = dL
	bm = bl
	bn = dN
	goto p
a6:
	if 5552 <= uint32(k) {
		goto bg
	}
	cV = w
	cW = k
	cX = y
	cY = z
bh:
	c = cV
	cZ = cW
	c0 = cX
	c1 = cY
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	c2 = c0 + h4
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	c3 = c2 + h5
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	c4 = c3 + h6
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	c5 = c4 + h7
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	c6 = c5 + h8
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	c7 = c6 + h9
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	c8 = c7 + ia
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	c9 = c8 + ib
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	da = c9 + ic
	id = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	db = da + id
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	dc = db + ie
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	dd = dc + ig
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	de = dd + ih
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	df = de + ii
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	dg = df + ij
	dh = 15
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(c+dh))))
	aA = dg + ik
	a8 = c2 + c1 + c3 + c4 + c5 + c6 + c7 + c8 + c9 + da + db + dc + dd + de + df + dg + aA
	di = 16
	dj = c + di
	aB = cZ - di
	if uint32(dh) < uint32(aB) {
		c = dj
		cZ = aB
		c0 = aA
		c1 = a8
		goto bi
	}
	if aB == 0 {
		bp = aA
		bq = a8
		goto d
	}
	a9 = dj
	X = aB
	ba = aA
	bb = a8
bj:
	dk = X & 3
	if dk != 0 {
		goto be
	}
	dP = X
	dQ = a9
	bm = ba
	bn = bb
	goto p
bg:
	a4 = w
	cx = k
	cy = y
	cz = z
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = cy
	cB = cz
	a5 = 0
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = a4 + a5
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	cC = cA + hO
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	cD = cC + hP
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	cE = cD + hQ
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	cF = cE + hR
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	cG = cF + hS
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	cH = cG + hT
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	cI = cH + hU
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	cJ = cI + hV
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	cK = cJ + hW
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	cL = cK + hX
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(e+10))))
	cM = cL + hY
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	cN = cM + hZ
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	cO = cN + h0
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+13))))
	cP = cO + h1
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+14))))
	cQ = cP + h2
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(e+15))))
	a6 = cQ + h3
	cR = cC + cB + cD + cE + cF + cG + cH + cI + cJ + cK + cL + cM + cN + cO + cP + cQ + a6
	cS = a5 + 16
	if cS != 5552 {
		cA = a6
		cB = cR
		a5 = cS
		goto bl
	}
	cT = 65521
	ay = base.I32_rem_u_s(cR, cT)
	az = base.I32_rem_u_s(a6, cT)
	cU = 5552
	a7 = a4 + cU
	A = cx - cU
	if 5551 < uint32(A) {
		a4 = a7
		cx = A
		cy = az
		cz = ay
		goto bk
	}
	if A == 0 {
		d1 = az
		d2 = ay
		goto o
	}
	if uint32(A) < 16 {
		a9 = a7
		X = A
		ba = az
		bb = ay
		goto bj
	}
	cV = a7
	cW = A
	cX = az
	cY = ay
	goto bh
a7:
	du = k
	dv = w
	bf = y
	bg = z
	goto a9
bb:
	dG = Y - dF
	goto bc
am:
	d4 = 1
	m.StepsLeft = b - 1
	iA = Fn8625(m, h, aC, d4, g)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == d4 {
		o = Z
		p = aC
		q = aa
		r = h
		s = 5
		goto a
	}
	ab = iA
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ab
	d5 = base.B2i32(ab != 2)
	if ab != 2 {
		W = Z
		ci = d5
		aX = aa
		goto af
	}
	bs = d5
	goto ap
ar:
	aD = d6
	goto as
at:
	bu = 0
	iG = m.G1
	if iG == 2 {
		goto bm
	}
	aE = aD
	d8 = bu
bn:
	iN = m.G1
	if iN == 2 {
		goto bo
	}
	d9 = bu
bp:
	iU = m.G1
	if iU == 0 {
		goto bq
	}
	D = d8
	eb = bu
br:
	iV = m.G1
	if iV == 0 {
		goto bs
	}
bt:
	iX = m.G1
	ec = 0
	if base.B2i32(iX == ec)|base.B2i32(d9 == ec) != 0 {
		goto bu
	}
	ed = D
bv:
	i0 = m.G1
	if i0 == 0 {
		goto bw
	}
q:
	i1 = m.G1
	if i1 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jb = m.G1
	if jb == 1 {
		o = ac
		p = aD
		q = bt
		r = h
		s = 6
		goto a
	}
	goto au
bm:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 8
	iK = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = *(*int32)(unsafe.Add(a, uint32(d7)))
	iM = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	aE = iL
	d8 = iM
	goto bn
bx:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = 0
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = aE
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = D
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 8
	goto r
bo:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 4
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	d9 = iT
	goto bp
bq:
	ea = *(*int32)(unsafe.Add(a, uint32(aE)))
	D = ea
	eb = base.B2i32(ea == 0)
	goto br
bs:
	if eb != 0 {
		goto s
	}
	if D&3 != 0 {
		goto s
	}
	iW = *(*int32)(unsafe.Add(a, uint32(D)))
	if iW&31 == 5 {
		goto q
	}
s:
	goto bt
bu:
	m.StepsLeft = b - 1
	iY = Fn6094(m, D, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		goto bx
	}
	ed = iY
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(aE))) = ed
	goto q
av:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bv = aF + 16
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	if jd&32 != 0 {
		goto by
	}
	x = bv
bz:
	l = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	E = ac & 65535
	F = int32(uint32(ac) >> 16)
	ef = 1
	if l == ef {
		goto bA
	}
	if x != 0 {
		goto bB
	}
	fP = ef
bC:
	bV = fP
t:
	fQ = bV
	fR = aF
	fS = bv
	goto aw
by:
	je = *(*int32)(unsafe.Add(a, uint32(bv)))
	x = je
	goto bz
bA:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bw = E + jf
	if 65520 < uint32(bw) {
		goto bD
	}
	bx = bw
bE:
	eg = bx + F
	eh = eg << 16
	if 65520 < uint32(eg) {
		goto bF
	}
	ei = eh
bG:
	bV = ei | bx
	goto t
bD:
	bx = bw - 65521
	goto bE
bF:
	ei = eh + 983040
	goto bG
bB:
	if 16 <= uint32(l) {
		goto bH
	}
	if l == 0 {
		ae = E
		bM = F
		goto u
	}
	e7 = l & 3
	if e7 == 0 {
		goto bI
	}
	e8 = l
	bG = x
	e9 = E
	fa = F
	fb = e7
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = 1
	fc = bG + bH
	fd = e8 - bH
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	bI = e9 + jM
	fe = bI + fa
	ff = fb - bH
	if ff != 0 {
		e8 = fd
		bG = fc
		e9 = bI
		fa = fe
		fb = ff
		goto bJ
	}
	fg = fd
	fh = fc
	bJ = bI
	bK = fe
bK:
	if uint32(l) < 4 {
		ae = bJ
		bM = bK
		goto u
	}
	fi = fg
	H = fh
	fj = bJ
	fk = bK
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	fl = fj + jN
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	fm = fl + jO
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(H+2))))
	fn = fm + jP
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(H+3))))
	bL = fn + jQ
	fo = bL + (fn + (fm + (fk + fl)))
	fp = 4
	fq = fi - fp
	if fq != 0 {
		fi = fq
		H = H + fp
		fj = bL
		fk = fo
		goto bL
	}
	ae = bL
	bM = fo
u:
	fr = 65521
	jR = base.I32_rem_u_s(bM, fr)
	if 65520 < uint32(ae) {
		goto bM
	}
	fs = ae
bN:
	bV = jR<<16 | fs
	goto t
v:
	fP = fO<<16 | fN
	goto bC
e:
	fM = 65521
	jX = base.I32_rem_u_s(bU, fM)
	jY = base.I32_rem_u_s(bT, fM)
	fN = jY
	fO = jX
	goto v
w:
	if uint32(ad) < 4 {
		bT = bQ
		bU = bR
		goto e
	}
	fD = fB
	I = fC
	fE = bQ
	fF = bR
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	fG = fE + jT
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(I+1))))
	fH = fG + jU
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(I+2))))
	fI = fH + jV
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(I+3))))
	bS = fI + jW
	fJ = bS + (fI + (fH + (fF + fG)))
	fK = 4
	fL = fD - fK
	if fL != 0 {
		fD = fL
		I = I + fK
		fE = bS
		fF = fJ
		goto bO
	}
	bT = bS
	bU = fJ
	goto e
bP:
	ft = ad
	bN = bD
	fu = bE
	fv = bF
	fw = e6
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = 1
	fx = bN + bO
	fy = ft - bO
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	bP = fu + jS
	fz = bP + fv
	fA = fw - bO
	if fA != 0 {
		ft = fy
		bN = fx
		fu = bP
		fv = fz
		fw = fA
		goto bQ
	}
	fB = fy
	fC = fx
	bQ = bP
	bR = fz
	goto w
bH:
	if 5552 <= uint32(l) {
		goto bR
	}
	eH = x
	eI = l
	eJ = E
	eK = F
bS:
	d = eH
	eL = eI
	eM = eJ
	eN = eK
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	eO = eM + jw
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	eP = eO + jx
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	eQ = eP + jy
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	eR = eQ + jz
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	eS = eR + jA
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	eT = eS + jB
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	eU = eT + jC
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	eV = eU + jD
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	eW = eV + jE
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	eX = eW + jF
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	eY = eX + jG
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	eZ = eY + jH
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	e0 = eZ + jI
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	e1 = e0 + jJ
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	e2 = e1 + jK
	e3 = 15
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(d+e3))))
	aI = e2 + jL
	bC = eO + eN + eP + eQ + eR + eS + eT + eU + eV + eW + eX + eY + eZ + e0 + e1 + e2 + aI
	e4 = 16
	e5 = d + e4
	aJ = eL - e4
	if uint32(e3) < uint32(aJ) {
		d = e5
		eL = aJ
		eM = aI
		eN = bC
		goto bT
	}
	if aJ == 0 {
		bT = aI
		bU = bC
		goto e
	}
	bD = e5
	ad = aJ
	bE = aI
	bF = bC
bU:
	e6 = ad & 3
	if e6 != 0 {
		goto bP
	}
	fB = ad
	fC = bD
	bQ = bE
	bR = bF
	goto w
bR:
	by = x
	ej = l
	ek = E
	el = F
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = ek
	en = el
	bz = 0
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = by + bz
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	eo = em + jg
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	ep = eo + jh
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	eq = ep + ji
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	er = eq + jj
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	es = er + jk
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	et = es + jl
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	eu = et + jm
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	ev = eu + jn
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	ew = ev + jo
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	ex = ew + jp
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(f+10))))
	ey = ex + jq
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(f+11))))
	ez = ey + jr
	js = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	eA = ez + js
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(f+13))))
	eB = eA + jt
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(f+14))))
	eC = eB + ju
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(f+15))))
	bA = eC + jv
	eD = eo + en + ep + eq + er + es + et + eu + ev + ew + ex + ey + ez + eA + eB + eC + bA
	eE = bz + 16
	if eE != 5552 {
		em = bA
		en = eD
		bz = eE
		goto bW
	}
	eF = 65521
	aG = base.I32_rem_u_s(eD, eF)
	aH = base.I32_rem_u_s(bA, eF)
	eG = 5552
	bB = by + eG
	G = ej - eG
	if 5551 < uint32(G) {
		by = bB
		ej = G
		ek = aH
		el = aG
		goto bV
	}
	if G == 0 {
		fN = aH
		fO = aG
		goto v
	}
	if uint32(G) < 16 {
		bD = bB
		ad = G
		bE = aH
		bF = aG
		goto bU
	}
	eH = bB
	eI = G
	eJ = aH
	eK = aG
	goto bS
bI:
	fg = l
	fh = x
	bJ = E
	bK = F
	goto bK
bM:
	fs = ae - fr
	goto bN
ax:
	fT = 0
	j0 = m.G1
	if j0 == 2 {
		goto bX
	}
	K = J
	fV = fT
bY:
	j7 = m.G1
	if j7 == 2 {
		goto bZ
	}
	fW = fT
b0:
	ke = m.G1
	if ke == 0 {
		goto b1
	}
	aN = fV
b2:
	kg = m.G1
	fY = 0
	if base.B2i32(kg == fY)|base.B2i32(fW == fY) != 0 {
		goto b3
	}
	L = aN
b4:
	kj = m.G1
	if kj == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ku = m.G1
	if ku == 1 {
		o = J
		p = aK
		q = aL
		r = aM
		s = 7
		goto a
	}
	f2 = bX
	goto ay
bX:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 8
	j4 = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(j4)))
	j5 = *(*int32)(unsafe.Add(a, uint32(fU)))
	j6 = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	K = j5
	fV = j6
	goto bY
b6:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = 0
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + 4
	kq = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = K
	*(*int32)(unsafe.Add(a, uint32(f1)+4)) = aN
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 8
	bX = 0
	goto f
bZ:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 4
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	fW = kd
	goto b0
b1:
	if !(uint32(K) <= 1073741823) {
		kf = *(*int32)(unsafe.Add(a, _consts[13]))
		aN = kf
		goto b2
	}
	fX = 1
	bX = K<<(uint(fX)%32) | fX
	goto f
b3:
	bW = 1
	m.StepsLeft = b - 1
	kh = Fn3252(m, aN, bW, bW)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == bW {
		goto b6
	}
	L = kh
	goto b4
b5:
	fZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if fZ&16384 != 0 {
		goto b7
	}
	kk = *(*int32)(unsafe.Add(a, uint32(L+16)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = K
	f0 = 1
b8:
	*(*int32)(unsafe.Add(a, uint32(L+12))) = f0
	bX = L
	goto f
b7:
	*(*int32)(unsafe.Add(a, uint32(L))) = fZ&-16744449 | 32768
	f0 = K
	goto b8
az:
	m.G0 = g + 32
	m.StepsLeft = b
	return f2
}
func Fn1263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bm, e1, e2, e3, e4, e5, ah, e6, e7, e8, e9, fa, q, O, ca, cb int32
	var aE, fb, fc, fd, fe, ff, fg, fh, v, fi, fj, cc, i, aF, fk, aG int32
	var fl, cd, aH, p, fm, aI, ai, ce, bn, cf, aJ, bo, bp, fn, cg, fo int32
	var fp, fq, fr, fs, ft, fu, aK, fv, fw, fx, fy, fz, fA, fB, fC, ch int32
	var ci, fD, fE, cj, fF, fG, fH, fI, fJ, fK, ck, fL, fM, fN, fO, fP int32
	var cl, fQ, cm, cn, aL, aM, fR, co, cp, bq, br, bs, fS, aj, aN, aO int32
	var aP, fT, cq, fU, fV, aQ, ak, al, am, fW, P, bt, an, l, fX, fY int32
	var aR, fZ, f0, f1, bu, f2, aS, f3, f4, aT, ao, f5, cr, f6, f7, ap int32
	var f8, cs, ct, aU, cu, bv, f9, aV, ga, bw, gb, gc, gd, ge, gf, cv int32
	var gg, gh, aW, cw, gi, gj, gk, gl, gm, gn, gp, cx, gq, cy, Q, cz int32
	var gr, gs, gt, cA, gu, gv, bx, gw, cB, gx, gy, gz, gA, gB, gC, gD int32
	var cC, gE, gF, gG, cD, gH, cE, gI, by, bz, gJ, gK, n, R, w, aX int32
	var gL, gM, bA, cF, cG, cH, gN, bB, gO, bC, cI, cJ, gP, gQ, bD, cK int32
	var cL, cM, gR, gS, cN, Z, S, aa, bE, cO, cP, T, cQ, cR, cS, cT int32
	var cU, gT, aY, aq, j, gU, ar, gV, as, gW, at, au, gX, cV, gY, aZ int32
	var gZ, g0, g1, g2, cW, g3, a0, g4, g5, g6, g7, cX, g8, a1, g9, ha int32
	var hb, hc, cY, hd, a2, he, hf, hg, hh, cZ, c0, c1, c2, U, c3, c4 int32
	var c5, c6, hi, hj, hk, hl, hm, c7, c, d, e, hn, c8, ho, c9, hp int32
	var da, hq, db, hr, dc, hs, dd, ht, de, hu, df, hv, dg, hw, dh, hx int32
	var di, hy, dj, hz, dk, hA, dl, hB, dm, hC, dn, hD, do, hE, dp, hF int32
	var dq, hG, bF, bG, a3, bH, r, dr, hH, A, x, hI, s, ds, hJ, hK int32
	var dt, hL, hM, du, hN, hO, dv, hP, hQ, dw, hR, hS, dx, hT, hU, dy int32
	var dz, hV, hW, dA, dB, bI, a4, B, C, hX, hY, bJ, hZ, dC, h0, bK int32
	var h1, h2, bL, h3, h4, bM, h5, h6, bN, h7, h8, bO, h9, ia, D, dD int32
	var ib, av, a5, aw, ic, dE, id, ie, ax, ig, dF, bP, ih, a6, dG, bQ int32
	var ii, a7, ij, bR, ik, il, im, in, io, dH, ip, iq, a8, dI, ir, is int32
	var it, iu, iv, iw, ix, dJ, iy, dK, ab, dL, iz, iA, iB, dM, iC, iD int32
	var dN, iE, iF, iG, iH, iI, iJ, iK, iL, dO, iM, iN, iO, iP, iQ, a9 int32
	var bS, iR, iS, o, V, y, ba, iT, iU, bT, dP, dQ, dR, iV, bU, iW int32
	var bV, dS, dT, iX, iY, bW, dU, dV, dW, iZ, i0, dX, ac, W, ad, bX int32
	var dY, dZ, X, d0, d1, d2, d3, d4, i1, bb, ay, k, i2, az, i3, aA int32
	var i4, aB, aC, i5, d5, i6, bc, i7, i8, i9, ja, d6, jb, bd, jc, jd int32
	var je, jf, d7, jg, be, jh, ji, jj, jk, d8, jl, bf, jm, jn, jo, jp int32
	var d9, ea, eb, ec, Y, ed, ee, ef, eg, jq, jr, js, jt, ju, eh, f int32
	var g, h, jv, ei, jw, ej, jx, ek, jy, el, jz, em, jA, en, jB, eo int32
	var jC, ep, jD, eq, jE, er, jF, es, jG, et, jH, eu, jI, ev, jJ, ew int32
	var jK, ex, jL, ey, jM, ez, jN, eA, jO, bY, bZ, bg, b0, t, eB, jP int32
	var E, z, jQ, u, eC, jR, jS, eD, jT, jU, eE, jV, jW, eF, jX, jY int32
	var eG, jZ, j0, eH, j1, j2, eI, eJ, j3, j4, eK, eL, b1, bh, F, G int32
	var j5, j6, b2, j7, eM, j8, b3, j9, ka, b4, kb, kc, b5, kd, ke, b6 int32
	var kf, kg, b7, kh, ki, H, eN, eO, eP, eQ, ae, bi, bj, bk, kj, eR int32
	var kk, kl, km, kn, ko, eS, kp, kq, af, eT, kr, ks, kt, ku, kv, kw int32
	var kx, eU, ky, eV, kz, bl, kA, eW, b8, kB, kC, ag, kD, eX, kE, eY int32
	var kF, kG, kH, kI, kJ, kK, eZ, kL, kM, kN, b9, kO, e0, kP, I, J int32
	var K, L, N, kQ, kR, kS, kT, kU, kV, aD, kW, kX, kY int32
	bm = 0
	e1 = m.G1
	if e1 == 2 {
		goto x
	}
	q = l0
	O = l1
	ca = l2
	cb = bm
	aE = bm
y:
	fb = m.G1
	if fb == 2 {
		goto z
	}
	v = bm
A:
	fi = m.G1
	if fi == 0 {
		goto B
	}
	i = ca
	aF = cb
C:
	fk = m.G1
	if fk == 0 {
		goto D
	}
	aG = aF
E:
	fl = m.G1
	if fl == 0 {
		goto F
	}
	aH = aG
	p = aE
G:
	fm = m.G1
	if fm == 0 {
		goto H
	}
	aJ = q
	bo = O
	bp = aH
I:
	fn = m.G1
	cg = 0
	if base.B2i32(fn == cg)|base.B2i32(v == cg) != 0 {
		goto J
	}
	cm = aJ
K:
	cn = bo
	aL = bp
	aM = cm
L:
	fR = m.G1
	if fR == 0 {
		goto M
	}
	cp = aM
	bq = cn
	br = aL
	bs = p
N:
	fS = m.G1
	if fS == 0 {
		goto O
	}
	aj = cp
	aN = bq
	aO = br
	aP = bs
i:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(v == 1) != 0 {
		goto P
	}
Q:
	fV = m.G1
	if fV == 0 {
		goto R
	}
	aQ = aj
	ak = aN
	al = aO
	am = aP
f:
	fW = m.G1
	if fW == 0 {
		goto S
	}
	P = aQ
	bt = ak
	an = al
	l = am
j:
	fX = m.G1
	if fX == 0 {
		goto T
	}
	aR = bt
U:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(v == 2) != 0 {
		goto V
	}
	bu = aR
W:
	f2 = m.G1
	if f2 != 0 {
		goto X
	}
	aS = base.B2i32(bu == 0)
Y:
	f3 = m.G1
	if f3 == 0 {
		goto Z
	}
	aT = aS
	ao = an
aa:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(v == 3) != 0 {
		goto ab
	}
	ap = aT
ac:
	f8 = m.G1
	if f8 == 0 {
		goto ad
	}
	ct = ap
ae:
	aU = P
	cu = ct
	bv = ao
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = m.G1
	if f9 != 0 {
		goto ag
	}
	aV = i + 24
ah:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(v == 4) != 0 {
		goto ai
	}
	cE = aV
aj:
	gI = m.G1
	if gI == 0 {
		goto ak
	}
	av = aU
	a5 = cE
	aw = bv
al:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(v == 5) != 0 {
		goto am
	}
	ax = a5
an:
	ig = m.G1
	if ig == 0 {
		goto ao
	}
	bP = ax
ap:
	ih = m.G1
	if ih == 0 {
		ae = av
		bi = bP
		bj = aw
		bk = l
		goto g
	}
	a6 = av
	dG = bP
	bQ = aw
aq:
	ii = m.G1
	if ii != 0 {
		goto ar
	}
	a7 = i + 28
as:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(v == 6) != 0 {
		goto at
	}
au:
	iQ = m.G1
	if iQ == 0 {
		goto av
	}
	eO = a6
	eP = a7
	eQ = bQ
aw:
	ae = eO
	bi = eP
	bj = eQ
	bk = l
g:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(v == 7) != 0 {
		goto ax
	}
	e0 = ae
ay:
	kP = m.G1
	if kP == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 20
	e5 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	e7 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	q = e6
	O = fa
	ca = e7
	cb = e8
	aE = e9
	goto y
a:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = N
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	kV = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = I
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = L
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 20
	m.StepsLeft = b
	return 0
z:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	v = fh
	goto A
B:
	fj = m.G0
	cc = fj - 32
	m.G0 = cc
	i = cc
	aF = base.B2i32(q < 0)
	goto C
D:
	if aF != 0 {
		aj = q
		aN = O
		aO = aF
		aP = aE
		goto i
	}
	aG = base.B2i32(q == 0)
	goto E
F:
	if aG != 0 {
		cp = q
		bq = O
		br = aG
		bs = aE
		goto N
	}
	cd = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = cd
	aH = base.B2i32(q == 1)
	p = cd
	goto G
H:
	if aH != 0 {
		bn = aH
		goto k
	}
	aI = base.B2i32(q != 2)
	if q != 2 {
		aj = q
		aN = O
		aO = aI
		aP = p
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if ai == 2 {
		bn = aI
		goto k
	}
	ce = base.B2i32(ai&1 == 0)
	if ai&1 != 0 {
		cn = ce
		aL = aI
		aM = ai >> 1
		goto L
	}
	aJ = ai
	bo = ce
	bp = aI
	goto I
k:
	cf = base.B2i32(p == 2)
	if p == 2 {
		aQ = 0
		ak = cf
		al = bn
		am = p
		goto f
	}
	P = 0
	bt = cf
	an = bn
	l = p
	goto j
J:
	fo = m.G1
	if fo == 2 {
		goto aA
	}
	aK = aJ
aB:
	fv = m.G1
	fw = m.G1
	if fw == 2 {
		goto aC
	}
	ch = 0
aD:
	if base.B2i32(fv == 0)|base.B2i32(ch == 0) != 0 {
		goto aE
	}
	cj = aK
aF:
	fF = m.G1
	if fF == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fQ = m.G1
	if fQ == 1 {
		I = aJ
		J = bo
		K = bp
		L = p
		N = 0
		goto a
	}
	cm = cl
	goto K
aA:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	aK = fu
	goto aB
aH:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = ci
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	ck = 4
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + ck
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = aK
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + ck
	cl = 0
	goto l
aC:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	ch = fC
	goto aD
aE:
	ci = 0
	m.StepsLeft = b - 1
	fD = Fn5926(m, aK, ci)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto aH
	}
	cj = fD
	goto aF
aG:
	cl = cj
	goto l
M:
	co = base.B2i32(p != 2)
	if p != 2 {
		P = aM
		bt = co
		an = aL
		l = p
		goto j
	}
	aQ = aM
	ak = co
	al = aL
	am = p
	goto f
O:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 2
	aQ = 0
	ak = bq
	al = br
	am = bs
	goto f
P:
	m.StepsLeft = b - 1
	Fn8601(m, aj, 0, 2)
	a = m.M
	b = m.StepsLeft
	cq = 1
	fU = m.G1
	if fU == cq {
		I = aj
		J = aN
		K = aO
		L = aP
		N = cq
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ae = 0
	bi = ak
	bj = al
	bk = am
	goto g
T:
	fY = *(*int32)(unsafe.Add(a, _consts[11]))
	aR = fY
	goto U
V:
	m.StepsLeft = b - 1
	f0 = Fn6075(m, l, aR)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		I = P
		J = aR
		K = an
		L = l
		N = 2
		goto a
	}
	bu = f0
	goto W
X:
	aS = bu
	goto Y
Z:
	if aS != 0 {
		a6 = P
		dG = aS
		bQ = an
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 16385
	f4 = *(*int32)(unsafe.Add(a, _consts[12]))
	aT = f4
	ao = i + 16
	goto aa
ab:
	cr = 1
	m.StepsLeft = b - 1
	f6 = Fn8625(m, l, aT, cr, ao)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == cr {
		I = P
		J = aT
		K = ao
		L = l
		N = 3
		goto a
	}
	ap = f6
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ap
	cs = base.B2i32(ap == 2)
	if ap == 2 {
		ae = P
		bi = cs
		bj = ao
		bk = l
		goto g
	}
	ct = cs
	goto ae
ag:
	aV = cu
	goto ah
ai:
	bw = 0
	gb = m.G1
	if gb == 2 {
		goto aI
	}
	aW = aV
	cw = bw
aJ:
	gi = m.G1
	if gi == 2 {
		goto aK
	}
	cx = bw
aL:
	gq = m.G1
	if gq == 0 {
		goto aM
	}
	Q = cw
	cz = bw
aN:
	gr = m.G1
	if gr == 0 {
		goto aO
	}
aP:
	gt = m.G1
	cA = 0
	if base.B2i32(gt == cA)|base.B2i32(cx == cA) != 0 {
		goto aQ
	}
	bx = Q
aR:
	gw = m.G1
	if gw == 0 {
		goto aS
	}
aT:
	cB = bx
aU:
	gx = m.G1
	if gx == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gH = m.G1
	if gH == 1 {
		I = aU
		J = aV
		K = bv
		L = l
		N = 4
		goto a
	}
	cE = cD
	goto aj
aI:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 8
	gf = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(cv)))
	gh = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	aW = gg
	cw = gh
	goto aJ
aW:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aW
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = Q
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 8
	cD = 0
	goto m
aK:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	cx = gp
	goto aL
aM:
	cy = *(*int32)(unsafe.Add(a, uint32(aW)))
	Q = cy
	cz = base.B2i32(cy == 0)
	goto aN
aO:
	if cz != 0 {
		goto n
	}
	if Q&3 != 0 {
		goto n
	}
	gs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if gs&31 == 5 {
		cB = Q
		goto aU
	}
n:
	goto aP
aQ:
	m.StepsLeft = b - 1
	gu = Fn6094(m, Q, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		goto aW
	}
	bx = gu
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(aW))) = bx
	goto aT
aV:
	cD = cB
	goto m
ak:
	by = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bz = by + 16
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(by)+1)))
	if gJ&32 != 0 {
		goto aX
	}
	n = bz
aY:
	R = *(*int32)(unsafe.Add(a, uint32(by)+12))
	w = 0
	if n == w {
		goto aZ
	}
	aX = aU ^ -1
	if 23 <= uint32(R) {
		goto a0
	}
	bF = aX
	bG = n
	a3 = R
a1:
	if 8 <= uint32(a3) {
		goto a2
	}
	a4 = bF
	B = bG
	C = a3
a3:
	if C == 0 {
		D = a4
		goto b
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	hY = *(*int32)(unsafe.Add(a, uint32((hX^a4)&255<<2)+uint32(_consts[14])))
	bJ = hY ^ int32(uint32(a4)>>8)
	if C == 1 {
		D = bJ
		goto b
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	dC = 2
	h0 = *(*int32)(unsafe.Add(a, uint32((hZ^bJ)&255<<(uint(dC)%32))+uint32(_consts[14])))
	bK = h0 ^ int32(uint32(bJ)>>8)
	if C == dC {
		D = bK
		goto b
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	h2 = *(*int32)(unsafe.Add(a, uint32((h1^bK)&255<<2)+uint32(_consts[14])))
	bL = h2 ^ int32(uint32(bK)>>8)
	if C == 3 {
		D = bL
		goto b
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+3)))
	h4 = *(*int32)(unsafe.Add(a, uint32((h3^bL)&255<<2)+uint32(_consts[14])))
	bM = h4 ^ int32(uint32(bL)>>8)
	if C == 4 {
		D = bM
		goto b
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	h6 = *(*int32)(unsafe.Add(a, uint32((h5^bM)&255<<2)+uint32(_consts[14])))
	bN = h6 ^ int32(uint32(bM)>>8)
	if C == 5 {
		D = bN
		goto b
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	h8 = *(*int32)(unsafe.Add(a, uint32((h7^bN)&255<<2)+uint32(_consts[14])))
	bO = h8 ^ int32(uint32(bN)>>8)
	if C == 6 {
		D = bO
		goto b
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+6)))
	ia = *(*int32)(unsafe.Add(a, uint32((h9^bO)&255<<2)+uint32(_consts[14])))
	D = ia ^ int32(uint32(bO)>>8)
b:
	dD = D ^ -1
a4:
	*(*int32)(unsafe.Add(a, uint32(i))) = 16385
	ib = *(*int32)(unsafe.Add(a, _consts[12]))
	av = dD
	a5 = ib
	aw = bz
	goto al
aX:
	gK = *(*int32)(unsafe.Add(a, uint32(bz)))
	n = gK
	goto aY
aZ:
	dD = 0
	goto a4
a0:
	if n&3 == 0 {
		Z = aX
		S = n
		aa = R
		goto d
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	gM = *(*int32)(unsafe.Add(a, uint32((gL^aX)&255<<2)+uint32(_consts[14])))
	bA = gM ^ int32(uint32(aX)>>8)
	cF = 1
	cG = n + cF
	cH = R - cF
	if cH == 0 {
		goto o
	}
	if cG&3 == 0 {
		goto o
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	bB = 2
	gO = *(*int32)(unsafe.Add(a, uint32((gN^bA)&255<<(uint(bB)%32))+uint32(_consts[14])))
	bC = gO ^ int32(uint32(bA)>>8)
	cI = n + bB
	cJ = R - bB
	if cJ == 0 {
		goto p
	}
	if cI&3 == 0 {
		goto p
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	gQ = *(*int32)(unsafe.Add(a, uint32((gP^bC)&255<<2)+uint32(_consts[14])))
	bD = gQ ^ int32(uint32(bC)>>8)
	cK = 3
	cL = n + cK
	cM = R - cK
	if cM == 0 {
		goto q
	}
	if cL&3 == 0 {
		goto q
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	gS = *(*int32)(unsafe.Add(a, uint32((gR^bD)&255<<2)+uint32(_consts[14])))
	cN = 4
	Z = gS ^ int32(uint32(bD)>>8)
	S = n + cN
	aa = R - cN
d:
	bE = base.I32_div_u_s(aa, int32(20))
	cO = bE - 1
	if cO == 0 {
		goto a5
	}
	cP = Z
	T = S
	cQ = w
	cR = w
	cS = w
	cT = w
	cU = cO
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = *(*int32)(unsafe.Add(a, uint32(T)))
	aY = gT ^ cP
	aq = 22
	j = 1020
	gU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(aq)%32))&j)+uint32(_consts[15])))
	ar = 14
	gV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(ar)%32))&j)+uint32(_consts[16])))
	as = 6
	gW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(as)%32))&j)+uint32(_consts[17])))
	at = 255
	au = 2
	gX = *(*int32)(unsafe.Add(a, uint32(aY&at<<(uint(au)%32))+uint32(_consts[18])))
	cV = gU ^ (gV ^ (gW ^ gX))
	gY = *(*int32)(unsafe.Add(a, uint32(T+16)))
	aZ = gY ^ cT
	gZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(aq)%32))&j)+uint32(_consts[15])))
	g0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(ar)%32))&j)+uint32(_consts[16])))
	g1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(as)%32))&j)+uint32(_consts[17])))
	g2 = *(*int32)(unsafe.Add(a, uint32(aZ&at<<(uint(au)%32))+uint32(_consts[18])))
	cW = gZ ^ (g0 ^ (g1 ^ g2))
	g3 = *(*int32)(unsafe.Add(a, uint32(T+12)))
	a0 = g3 ^ cS
	g4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(aq)%32))&j)+uint32(_consts[15])))
	g5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(ar)%32))&j)+uint32(_consts[16])))
	g6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(as)%32))&j)+uint32(_consts[17])))
	g7 = *(*int32)(unsafe.Add(a, uint32(a0&at<<(uint(au)%32))+uint32(_consts[18])))
	cX = g4 ^ (g5 ^ (g6 ^ g7))
	g8 = *(*int32)(unsafe.Add(a, uint32(T+8)))
	a1 = g8 ^ cQ
	g9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(aq)%32))&j)+uint32(_consts[15])))
	ha = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(ar)%32))&j)+uint32(_consts[16])))
	hb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(as)%32))&j)+uint32(_consts[17])))
	hc = *(*int32)(unsafe.Add(a, uint32(a1&at<<(uint(au)%32))+uint32(_consts[18])))
	cY = g9 ^ (ha ^ (hb ^ hc))
	hd = *(*int32)(unsafe.Add(a, uint32(T+4)))
	a2 = hd ^ cR
	he = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(aq)%32))&j)+uint32(_consts[15])))
	hf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(ar)%32))&j)+uint32(_consts[16])))
	hg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(as)%32))&j)+uint32(_consts[17])))
	hh = *(*int32)(unsafe.Add(a, uint32(a2&at<<(uint(au)%32))+uint32(_consts[18])))
	cZ = he ^ (hf ^ (hg ^ hh))
	c0 = cU - 1
	if c0 != 0 {
		cP = cV
		T = T + 20
		cQ = cY
		cR = cZ
		cS = cX
		cT = cW
		cU = c0
		goto a6
	}
	c1 = 20
	c2 = cV
	U = S + bE*c1 - c1
	c3 = cY
	c4 = cZ
	c5 = cX
	c6 = cW
a7:
	hi = *(*int32)(unsafe.Add(a, uint32(U)+16))
	hj = *(*int32)(unsafe.Add(a, uint32(U)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(U)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(U)))
	c7 = hm ^ c2
	c = 8
	d = 255
	e = 2
	hn = *(*int32)(unsafe.Add(a, uint32(c7&d<<(uint(e)%32))+uint32(_consts[14])))
	c8 = int32(uint32(c7)>>(uint(c)%32)) ^ hn
	ho = *(*int32)(unsafe.Add(a, uint32(c8&d<<(uint(e)%32))+uint32(_consts[14])))
	c9 = int32(uint32(c8)>>(uint(c)%32)) ^ ho
	hp = *(*int32)(unsafe.Add(a, uint32(c9&d<<(uint(e)%32))+uint32(_consts[14])))
	da = int32(uint32(c9)>>(uint(c)%32)) ^ hp
	hq = *(*int32)(unsafe.Add(a, uint32(da&d<<(uint(e)%32))+uint32(_consts[14])))
	db = hl ^ (hq ^ c4) ^ int32(uint32(da)>>(uint(c)%32))
	hr = *(*int32)(unsafe.Add(a, uint32(db&d<<(uint(e)%32))+uint32(_consts[14])))
	dc = int32(uint32(db)>>(uint(c)%32)) ^ hr
	hs = *(*int32)(unsafe.Add(a, uint32(dc&d<<(uint(e)%32))+uint32(_consts[14])))
	dd = int32(uint32(dc)>>(uint(c)%32)) ^ hs
	ht = *(*int32)(unsafe.Add(a, uint32(dd&d<<(uint(e)%32))+uint32(_consts[14])))
	de = int32(uint32(dd)>>(uint(c)%32)) ^ ht
	hu = *(*int32)(unsafe.Add(a, uint32(de&d<<(uint(e)%32))+uint32(_consts[14])))
	df = hk ^ (hu ^ c3) ^ int32(uint32(de)>>(uint(c)%32))
	hv = *(*int32)(unsafe.Add(a, uint32(df&d<<(uint(e)%32))+uint32(_consts[14])))
	dg = int32(uint32(df)>>(uint(c)%32)) ^ hv
	hw = *(*int32)(unsafe.Add(a, uint32(dg&d<<(uint(e)%32))+uint32(_consts[14])))
	dh = int32(uint32(dg)>>(uint(c)%32)) ^ hw
	hx = *(*int32)(unsafe.Add(a, uint32(dh&d<<(uint(e)%32))+uint32(_consts[14])))
	di = int32(uint32(dh)>>(uint(c)%32)) ^ hx
	hy = *(*int32)(unsafe.Add(a, uint32(di&d<<(uint(e)%32))+uint32(_consts[14])))
	dj = hj ^ (hy ^ c5) ^ int32(uint32(di)>>(uint(c)%32))
	hz = *(*int32)(unsafe.Add(a, uint32(dj&d<<(uint(e)%32))+uint32(_consts[14])))
	dk = int32(uint32(dj)>>(uint(c)%32)) ^ hz
	hA = *(*int32)(unsafe.Add(a, uint32(dk&d<<(uint(e)%32))+uint32(_consts[14])))
	dl = int32(uint32(dk)>>(uint(c)%32)) ^ hA
	hB = *(*int32)(unsafe.Add(a, uint32(dl&d<<(uint(e)%32))+uint32(_consts[14])))
	dm = int32(uint32(dl)>>(uint(c)%32)) ^ hB
	hC = *(*int32)(unsafe.Add(a, uint32(dm&d<<(uint(e)%32))+uint32(_consts[14])))
	dn = hi ^ (hC ^ c6) ^ int32(uint32(dm)>>(uint(c)%32))
	hD = *(*int32)(unsafe.Add(a, uint32(dn&d<<(uint(e)%32))+uint32(_consts[14])))
	do = int32(uint32(dn)>>(uint(c)%32)) ^ hD
	hE = *(*int32)(unsafe.Add(a, uint32(do&d<<(uint(e)%32))+uint32(_consts[14])))
	dp = int32(uint32(do)>>(uint(c)%32)) ^ hE
	hF = *(*int32)(unsafe.Add(a, uint32(dp&d<<(uint(e)%32))+uint32(_consts[14])))
	dq = int32(uint32(dp)>>(uint(c)%32)) ^ hF
	hG = *(*int32)(unsafe.Add(a, uint32(dq&d<<(uint(e)%32))+uint32(_consts[14])))
	bF = int32(uint32(dq)>>(uint(c)%32)) ^ hG
	bG = U + 20
	a3 = aa + bE*-20
	goto a1
o:
	Z = bA
	S = cG
	aa = cH
	goto d
p:
	Z = bC
	S = cI
	aa = cJ
	goto d
q:
	Z = bD
	S = cL
	aa = cM
	goto d
a5:
	c2 = Z
	U = S
	c3 = w
	c4 = w
	c5 = w
	c6 = w
	goto a7
a2:
	bH = bF
	r = bG
	dr = a3
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	A = 255
	x = 2
	hI = *(*int32)(unsafe.Add(a, uint32((hH^bH)&A<<(uint(x)%32))+uint32(_consts[14])))
	s = 8
	ds = hI ^ int32(uint32(bH)>>(uint(s)%32))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	hK = *(*int32)(unsafe.Add(a, uint32((hJ^ds)&A<<(uint(x)%32))+uint32(_consts[14])))
	dt = int32(uint32(ds)>>(uint(s)%32)) ^ hK
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(r+x))))
	hM = *(*int32)(unsafe.Add(a, uint32((hL^dt)&A<<(uint(x)%32))+uint32(_consts[14])))
	du = int32(uint32(dt)>>(uint(s)%32)) ^ hM
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	hO = *(*int32)(unsafe.Add(a, uint32((hN^du)&A<<(uint(x)%32))+uint32(_consts[14])))
	dv = int32(uint32(du)>>(uint(s)%32)) ^ hO
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(r+4))))
	hQ = *(*int32)(unsafe.Add(a, uint32((hP^dv)&A<<(uint(x)%32))+uint32(_consts[14])))
	dw = int32(uint32(dv)>>(uint(s)%32)) ^ hQ
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(r+5))))
	hS = *(*int32)(unsafe.Add(a, uint32((hR^dw)&A<<(uint(x)%32))+uint32(_consts[14])))
	dx = int32(uint32(dw)>>(uint(s)%32)) ^ hS
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(r+6))))
	hU = *(*int32)(unsafe.Add(a, uint32((hT^dx)&A<<(uint(x)%32))+uint32(_consts[14])))
	dy = int32(uint32(dx)>>(uint(s)%32)) ^ hU
	dz = 7
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(r+dz))))
	hW = *(*int32)(unsafe.Add(a, uint32((hV^dy)&A<<(uint(x)%32))+uint32(_consts[14])))
	dA = int32(uint32(dy)>>(uint(s)%32)) ^ hW
	dB = r + s
	bI = dr - s
	if uint32(dz) < uint32(bI) {
		bH = dA
		r = dB
		dr = bI
		goto a8
	}
	a4 = dA
	B = dB
	C = bI
	goto a3
am:
	dE = 1
	m.StepsLeft = b - 1
	id = Fn8625(m, l, a5, dE, i)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == dE {
		I = av
		J = a5
		K = aw
		L = l
		N = 5
		goto a
	}
	ax = id
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ax
	dF = base.B2i32(ax != 2)
	if ax != 2 {
		aU = av
		cu = dF
		bv = aw
		goto af
	}
	bP = dF
	goto ap
ar:
	a7 = dG
	goto as
at:
	bR = 0
	ik = m.G1
	if ik == 2 {
		goto a9
	}
	a8 = a7
	dI = bR
ba:
	ir = m.G1
	if ir == 2 {
		goto bb
	}
	dJ = bR
bc:
	iy = m.G1
	if iy == 0 {
		goto bd
	}
	ab = dI
	dL = bR
be:
	iz = m.G1
	if iz == 0 {
		goto bf
	}
bg:
	iB = m.G1
	dM = 0
	if base.B2i32(iB == dM)|base.B2i32(dJ == dM) != 0 {
		goto bh
	}
	dN = ab
bi:
	iE = m.G1
	if iE == 0 {
		goto bj
	}
r:
	iF = m.G1
	if iF == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iP = m.G1
	if iP == 1 {
		I = a6
		J = a7
		K = bQ
		L = l
		N = 6
		goto a
	}
	goto au
a9:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 8
	io = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(dH)))
	iq = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	a8 = ip
	dI = iq
	goto ba
bk:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = 0
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = a8
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = ab
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 8
	goto s
bb:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 4
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	dJ = ix
	goto bc
bd:
	dK = *(*int32)(unsafe.Add(a, uint32(a8)))
	ab = dK
	dL = base.B2i32(dK == 0)
	goto be
bf:
	if dL != 0 {
		goto t
	}
	if ab&3 != 0 {
		goto t
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if iA&31 == 5 {
		goto r
	}
t:
	goto bg
bh:
	m.StepsLeft = b - 1
	iC = Fn6094(m, ab, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		goto bk
	}
	dN = iC
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(a8))) = dN
	goto r
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bS = a9 + 16
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1)))
	if iR&32 != 0 {
		goto bl
	}
	o = bS
bm:
	V = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	y = 0
	if o == y {
		goto bn
	}
	ba = a6 ^ -1
	if 23 <= uint32(V) {
		goto bo
	}
	bY = ba
	bZ = o
	bg = V
bp:
	if 8 <= uint32(bg) {
		goto bq
	}
	bh = bY
	F = bZ
	G = bg
br:
	if G == 0 {
		H = bh
		goto c
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	j6 = *(*int32)(unsafe.Add(a, uint32((j5^bh)&255<<2)+uint32(_consts[14])))
	b2 = j6 ^ int32(uint32(bh)>>8)
	if G == 1 {
		H = b2
		goto c
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	eM = 2
	j8 = *(*int32)(unsafe.Add(a, uint32((j7^b2)&255<<(uint(eM)%32))+uint32(_consts[14])))
	b3 = j8 ^ int32(uint32(b2)>>8)
	if G == eM {
		H = b3
		goto c
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	ka = *(*int32)(unsafe.Add(a, uint32((j9^b3)&255<<2)+uint32(_consts[14])))
	b4 = ka ^ int32(uint32(b3)>>8)
	if G == 3 {
		H = b4
		goto c
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(F)+3)))
	kc = *(*int32)(unsafe.Add(a, uint32((kb^b4)&255<<2)+uint32(_consts[14])))
	b5 = kc ^ int32(uint32(b4)>>8)
	if G == 4 {
		H = b5
		goto c
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	ke = *(*int32)(unsafe.Add(a, uint32((kd^b5)&255<<2)+uint32(_consts[14])))
	b6 = ke ^ int32(uint32(b5)>>8)
	if G == 5 {
		H = b6
		goto c
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(F)+5)))
	kg = *(*int32)(unsafe.Add(a, uint32((kf^b6)&255<<2)+uint32(_consts[14])))
	b7 = kg ^ int32(uint32(b6)>>8)
	if G == 6 {
		H = b7
		goto c
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(F)+6)))
	ki = *(*int32)(unsafe.Add(a, uint32((kh^b7)&255<<2)+uint32(_consts[14])))
	H = ki ^ int32(uint32(b7)>>8)
c:
	eN = H ^ -1
bs:
	eO = eN
	eP = a9
	eQ = bS
	goto aw
bl:
	iS = *(*int32)(unsafe.Add(a, uint32(bS)))
	o = iS
	goto bm
bn:
	eN = 0
	goto bs
bo:
	if o&3 == 0 {
		ac = ba
		W = o
		ad = V
		goto e
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	iU = *(*int32)(unsafe.Add(a, uint32((iT^ba)&255<<2)+uint32(_consts[14])))
	bT = iU ^ int32(uint32(ba)>>8)
	dP = 1
	dQ = o + dP
	dR = V - dP
	if dR == 0 {
		goto u
	}
	if dQ&3 == 0 {
		goto u
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	bU = 2
	iW = *(*int32)(unsafe.Add(a, uint32((iV^bT)&255<<(uint(bU)%32))+uint32(_consts[14])))
	bV = iW ^ int32(uint32(bT)>>8)
	dS = o + bU
	dT = V - bU
	if dT == 0 {
		goto v
	}
	if dS&3 == 0 {
		goto v
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	iY = *(*int32)(unsafe.Add(a, uint32((iX^bV)&255<<2)+uint32(_consts[14])))
	bW = iY ^ int32(uint32(bV)>>8)
	dU = 3
	dV = o + dU
	dW = V - dU
	if dW == 0 {
		goto w
	}
	if dV&3 == 0 {
		goto w
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	i0 = *(*int32)(unsafe.Add(a, uint32((iZ^bW)&255<<2)+uint32(_consts[14])))
	dX = 4
	ac = i0 ^ int32(uint32(bW)>>8)
	W = o + dX
	ad = V - dX
e:
	bX = base.I32_div_u_s(ad, int32(20))
	dY = bX - 1
	if dY == 0 {
		goto bt
	}
	dZ = ac
	X = W
	d0 = y
	d1 = y
	d2 = y
	d3 = y
	d4 = dY
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(X)))
	bb = i1 ^ dZ
	ay = 22
	k = 1020
	i2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(ay)%32))&k)+uint32(_consts[15])))
	az = 14
	i3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(az)%32))&k)+uint32(_consts[16])))
	aA = 6
	i4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(aA)%32))&k)+uint32(_consts[17])))
	aB = 255
	aC = 2
	i5 = *(*int32)(unsafe.Add(a, uint32(bb&aB<<(uint(aC)%32))+uint32(_consts[18])))
	d5 = i2 ^ (i3 ^ (i4 ^ i5))
	i6 = *(*int32)(unsafe.Add(a, uint32(X+16)))
	bc = i6 ^ d3
	i7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(ay)%32))&k)+uint32(_consts[15])))
	i8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(az)%32))&k)+uint32(_consts[16])))
	i9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(aA)%32))&k)+uint32(_consts[17])))
	ja = *(*int32)(unsafe.Add(a, uint32(bc&aB<<(uint(aC)%32))+uint32(_consts[18])))
	d6 = i7 ^ (i8 ^ (i9 ^ ja))
	jb = *(*int32)(unsafe.Add(a, uint32(X+12)))
	bd = jb ^ d2
	jc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(ay)%32))&k)+uint32(_consts[15])))
	jd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(az)%32))&k)+uint32(_consts[16])))
	je = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(aA)%32))&k)+uint32(_consts[17])))
	jf = *(*int32)(unsafe.Add(a, uint32(bd&aB<<(uint(aC)%32))+uint32(_consts[18])))
	d7 = jc ^ (jd ^ (je ^ jf))
	jg = *(*int32)(unsafe.Add(a, uint32(X+8)))
	be = jg ^ d0
	jh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(ay)%32))&k)+uint32(_consts[15])))
	ji = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(az)%32))&k)+uint32(_consts[16])))
	jj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(aA)%32))&k)+uint32(_consts[17])))
	jk = *(*int32)(unsafe.Add(a, uint32(be&aB<<(uint(aC)%32))+uint32(_consts[18])))
	d8 = jh ^ (ji ^ (jj ^ jk))
	jl = *(*int32)(unsafe.Add(a, uint32(X+4)))
	bf = jl ^ d1
	jm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(ay)%32))&k)+uint32(_consts[15])))
	jn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(az)%32))&k)+uint32(_consts[16])))
	jo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(aA)%32))&k)+uint32(_consts[17])))
	jp = *(*int32)(unsafe.Add(a, uint32(bf&aB<<(uint(aC)%32))+uint32(_consts[18])))
	d9 = jm ^ (jn ^ (jo ^ jp))
	ea = d4 - 1
	if ea != 0 {
		dZ = d5
		X = X + 20
		d0 = d8
		d1 = d9
		d2 = d7
		d3 = d6
		d4 = ea
		goto bu
	}
	eb = 20
	ec = d5
	Y = W + bX*eb - eb
	ed = d8
	ee = d9
	ef = d7
	eg = d6
bv:
	jq = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	jr = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	js = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(Y)))
	eh = ju ^ ec
	f = 8
	g = 255
	h = 2
	jv = *(*int32)(unsafe.Add(a, uint32(eh&g<<(uint(h)%32))+uint32(_consts[14])))
	ei = int32(uint32(eh)>>(uint(f)%32)) ^ jv
	jw = *(*int32)(unsafe.Add(a, uint32(ei&g<<(uint(h)%32))+uint32(_consts[14])))
	ej = int32(uint32(ei)>>(uint(f)%32)) ^ jw
	jx = *(*int32)(unsafe.Add(a, uint32(ej&g<<(uint(h)%32))+uint32(_consts[14])))
	ek = int32(uint32(ej)>>(uint(f)%32)) ^ jx
	jy = *(*int32)(unsafe.Add(a, uint32(ek&g<<(uint(h)%32))+uint32(_consts[14])))
	el = jt ^ (jy ^ ee) ^ int32(uint32(ek)>>(uint(f)%32))
	jz = *(*int32)(unsafe.Add(a, uint32(el&g<<(uint(h)%32))+uint32(_consts[14])))
	em = int32(uint32(el)>>(uint(f)%32)) ^ jz
	jA = *(*int32)(unsafe.Add(a, uint32(em&g<<(uint(h)%32))+uint32(_consts[14])))
	en = int32(uint32(em)>>(uint(f)%32)) ^ jA
	jB = *(*int32)(unsafe.Add(a, uint32(en&g<<(uint(h)%32))+uint32(_consts[14])))
	eo = int32(uint32(en)>>(uint(f)%32)) ^ jB
	jC = *(*int32)(unsafe.Add(a, uint32(eo&g<<(uint(h)%32))+uint32(_consts[14])))
	ep = js ^ (jC ^ ed) ^ int32(uint32(eo)>>(uint(f)%32))
	jD = *(*int32)(unsafe.Add(a, uint32(ep&g<<(uint(h)%32))+uint32(_consts[14])))
	eq = int32(uint32(ep)>>(uint(f)%32)) ^ jD
	jE = *(*int32)(unsafe.Add(a, uint32(eq&g<<(uint(h)%32))+uint32(_consts[14])))
	er = int32(uint32(eq)>>(uint(f)%32)) ^ jE
	jF = *(*int32)(unsafe.Add(a, uint32(er&g<<(uint(h)%32))+uint32(_consts[14])))
	es = int32(uint32(er)>>(uint(f)%32)) ^ jF
	jG = *(*int32)(unsafe.Add(a, uint32(es&g<<(uint(h)%32))+uint32(_consts[14])))
	et = jr ^ (jG ^ ef) ^ int32(uint32(es)>>(uint(f)%32))
	jH = *(*int32)(unsafe.Add(a, uint32(et&g<<(uint(h)%32))+uint32(_consts[14])))
	eu = int32(uint32(et)>>(uint(f)%32)) ^ jH
	jI = *(*int32)(unsafe.Add(a, uint32(eu&g<<(uint(h)%32))+uint32(_consts[14])))
	ev = int32(uint32(eu)>>(uint(f)%32)) ^ jI
	jJ = *(*int32)(unsafe.Add(a, uint32(ev&g<<(uint(h)%32))+uint32(_consts[14])))
	ew = int32(uint32(ev)>>(uint(f)%32)) ^ jJ
	jK = *(*int32)(unsafe.Add(a, uint32(ew&g<<(uint(h)%32))+uint32(_consts[14])))
	ex = jq ^ (jK ^ eg) ^ int32(uint32(ew)>>(uint(f)%32))
	jL = *(*int32)(unsafe.Add(a, uint32(ex&g<<(uint(h)%32))+uint32(_consts[14])))
	ey = int32(uint32(ex)>>(uint(f)%32)) ^ jL
	jM = *(*int32)(unsafe.Add(a, uint32(ey&g<<(uint(h)%32))+uint32(_consts[14])))
	ez = int32(uint32(ey)>>(uint(f)%32)) ^ jM
	jN = *(*int32)(unsafe.Add(a, uint32(ez&g<<(uint(h)%32))+uint32(_consts[14])))
	eA = int32(uint32(ez)>>(uint(f)%32)) ^ jN
	jO = *(*int32)(unsafe.Add(a, uint32(eA&g<<(uint(h)%32))+uint32(_consts[14])))
	bY = int32(uint32(eA)>>(uint(f)%32)) ^ jO
	bZ = Y + 20
	bg = ad + bX*-20
	goto bp
u:
	ac = bT
	W = dQ
	ad = dR
	goto e
v:
	ac = bV
	W = dS
	ad = dT
	goto e
w:
	ac = bW
	W = dV
	ad = dW
	goto e
bt:
	ec = ac
	Y = W
	ed = y
	ee = y
	ef = y
	eg = y
	goto bv
bq:
	b0 = bY
	t = bZ
	eB = bg
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	E = 255
	z = 2
	jQ = *(*int32)(unsafe.Add(a, uint32((jP^b0)&E<<(uint(z)%32))+uint32(_consts[14])))
	u = 8
	eC = jQ ^ int32(uint32(b0)>>(uint(u)%32))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	jS = *(*int32)(unsafe.Add(a, uint32((jR^eC)&E<<(uint(z)%32))+uint32(_consts[14])))
	eD = int32(uint32(eC)>>(uint(u)%32)) ^ jS
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(t+z))))
	jU = *(*int32)(unsafe.Add(a, uint32((jT^eD)&E<<(uint(z)%32))+uint32(_consts[14])))
	eE = int32(uint32(eD)>>(uint(u)%32)) ^ jU
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(t+3))))
	jW = *(*int32)(unsafe.Add(a, uint32((jV^eE)&E<<(uint(z)%32))+uint32(_consts[14])))
	eF = int32(uint32(eE)>>(uint(u)%32)) ^ jW
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	jY = *(*int32)(unsafe.Add(a, uint32((jX^eF)&E<<(uint(z)%32))+uint32(_consts[14])))
	eG = int32(uint32(eF)>>(uint(u)%32)) ^ jY
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	j0 = *(*int32)(unsafe.Add(a, uint32((jZ^eG)&E<<(uint(z)%32))+uint32(_consts[14])))
	eH = int32(uint32(eG)>>(uint(u)%32)) ^ j0
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	j2 = *(*int32)(unsafe.Add(a, uint32((j1^eH)&E<<(uint(z)%32))+uint32(_consts[14])))
	eI = int32(uint32(eH)>>(uint(u)%32)) ^ j2
	eJ = 7
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(t+eJ))))
	j4 = *(*int32)(unsafe.Add(a, uint32((j3^eI)&E<<(uint(z)%32))+uint32(_consts[14])))
	eK = int32(uint32(eI)>>(uint(u)%32)) ^ j4
	eL = t + u
	b1 = eB - u
	if uint32(eJ) < uint32(b1) {
		b0 = eK
		t = eL
		eB = b1
		goto bw
	}
	bh = eK
	F = eL
	G = b1
	goto br
ax:
	eR = 0
	kk = m.G1
	if kk == 2 {
		goto bx
	}
	af = ae
	eT = eR
by:
	kr = m.G1
	if kr == 2 {
		goto bz
	}
	eU = eR
bA:
	ky = m.G1
	if ky == 0 {
		goto bB
	}
	bl = eT
bC:
	kA = m.G1
	eW = 0
	if base.B2i32(kA == eW)|base.B2i32(eU == eW) != 0 {
		goto bD
	}
	ag = bl
bE:
	kD = m.G1
	if kD == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	kO = m.G1
	if kO == 1 {
		I = ae
		J = bi
		K = bj
		L = bk
		N = 7
		goto a
	}
	e0 = b9
	goto ay
bx:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 8
	ko = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(ko)))
	kp = *(*int32)(unsafe.Add(a, uint32(eS)))
	kq = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	af = kp
	eT = kq
	goto by
bG:
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = 0
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ + 4
	kK = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = af
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = bl
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 8
	b9 = 0
	goto h
bz:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 4
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	eU = kx
	goto bA
bB:
	if !(uint32(af) <= 1073741823) {
		kz = *(*int32)(unsafe.Add(a, _consts[13]))
		bl = kz
		goto bC
	}
	eV = 1
	b9 = af<<(uint(eV)%32) | eV
	goto h
bD:
	b8 = 1
	m.StepsLeft = b - 1
	kB = Fn3252(m, bl, b8, b8)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == b8 {
		goto bG
	}
	ag = kB
	goto bE
bF:
	eX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if eX&16384 != 0 {
		goto bH
	}
	kE = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = af
	eY = 1
bI:
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = eY
	b9 = ag
	goto h
bH:
	*(*int32)(unsafe.Add(a, uint32(ag))) = eX&-16744449 | 32768
	eY = af
	goto bI
az:
	m.G0 = i + 32
	m.StepsLeft = b
	return e0
}
func Fn1436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bj, bk, bl, bm, bn, l, bo, bp, bq, br, bs, bt, bu, bv, G int32
	var f, h, aC, aD, aE, i, j, bw, bx, by, bz, bA, bB, bC, k, bD int32
	var bE, aF, aG, S, H, x, bF, I, g, ai, aH, aI, B, bG, aJ, aK int32
	var aL, aj, bH, ak, J, T, K, bI, aM, U, bJ, bK, bL, bM, bN, V int32
	var bO, bP, bQ, bR, y, aN, aO, aP, bS, bT, bU, bV, bW, bX, bY, aQ int32
	var bZ, b0, al, aR, L, b1, b2, am, W, an, ao, b3, aS, b4, b5, X int32
	var b6, aT, b7, b8, ap, b9, ca, cb, cc, cd, ce, Y, cf, cg, ch, aU int32
	var ci, aq, cj, Z, ck, aV, cl, cm, ar, as, at, au, cn, co, aa, cp int32
	var cq, cr, N, aW, aX, aY, aZ, cs, ct, ab, cu, a0, a1, a2, a3, a4 int32
	var C, z, c, d, e, cv, cw, ac, cx, cy, cz, cA, cB, cC, a5, cD int32
	var cE, ad, av, cF, cG, cH, cI, cJ, cK, cL, cM, a6, cN, cO, a7, cP int32
	var cQ, cR, cS, cT, cU, cV, a8, cW, cX, cY, a9, cZ, aw, c0, ba, n int32
	var D, c1, c2, bb, bc, ax, E, F, c3, ae, ay, az, c4, c5, c6, af int32
	var c7, bd, aA, be, ag, c8, c9, da, O, P, Q, R, db, dc, ah, dd int32
	var de, df, bf, bg, bh, bi, dg, dh, aB, di, dj, dk, o, p, q, r int32
	var s, t, u, v, dl, dm, dn, do, dp, dq, w, dr, ds, dt int32
	_ = cu
	A = 0
	bj = m.G1
	if bj == 2 {
		goto j
	}
	G = l0
	f = l1
	h = l2
	aC = A
	aD = A
	aE = A
	i = A
	j = A
k:
	bw = m.G1
	if bw == 2 {
		goto l
	}
	k = A
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	S = aC
	H = aD
	x = aE
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
	ak = G
	J = h
	T = S
	K = H
q:
	bI = m.G1
	aM = 0
	if base.B2i32(bI == aM)|base.B2i32(k == aM) != 0 {
		goto r
	}
	aq = ak
s:
	cj = m.G1
	if cj == 0 {
		goto t
	}
	Z = aq
u:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
w:
	cm = m.G1
	if cm == 0 {
		goto x
	}
	ar = Z
	as = J
	at = T
	au = K
y:
	cn = m.G1
	if cn == 0 {
		goto z
	}
	aa = ar
A:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
C:
	cr = m.G1
	if cr == 0 {
		goto D
	}
	N = aa
	aW = f
	aX = as
	aY = at
	aZ = au
E:
	cs = m.G1
	if cs == 0 {
		goto F
	}
	a2 = aW
	a3 = aY
	a4 = aZ
G:
	C = N
	z = a2
	c = aX
	d = a3
	e = a4
b:
	cv = m.G1
	if cv == 0 {
		goto H
	}
	ac = C
I:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(k == 3) != 0 {
		goto J
	}
	aw = ac
K:
	c0 = m.G1
	if c0 == 0 {
		goto L
	}
	n = aw
	D = z
M:
	c1 = m.G1
	if c1 == 0 {
		goto N
	}
	ax = D
	E = i
	F = j
O:
	c3 = m.G1
	if c3 == 0 {
		goto P
	}
	az = ax
Q:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(k == 4) != 0 {
		goto R
	}
S:
	c6 = m.G1
	if c6 == 0 {
		goto T
	}
	af = az
U:
	c7 = m.G1
	if c7 == 0 {
		goto V
	}
	ag = n
W:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(k == 5) != 0 {
		goto X
	}
Y:
	da = m.G1
	if da == 0 {
		goto Z
	}
	O = ag
	P = af
	Q = E
	R = F
d:
	db = m.G1
	if db == 0 {
		goto aa
	}
	ah = O
ab:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(k == 6) != 0 {
		goto ac
	}
ad:
	df = m.G1
	if df == 0 {
		goto ae
	}
	bf = ah
	bg = P
	bh = Q
	bi = R
af:
	dg = m.G1
	if dg == 0 {
		goto ag
	}
	aB = bf
ah:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(k == 7) != 0 {
		goto ai
	}
aj:
	dk = m.G1
	if dk == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 32
	bn = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	br = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	G = bo
	f = bv
	h = bp
	aC = bq
	aD = br
	aE = bs
	i = bt
	j = bu
	goto k
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = v
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = u
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 32
	m.StepsLeft = b
	return 0
l:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	k = bC
	goto m
n:
	bE = m.G0
	aF = bE - 32
	m.G0 = aF
	aG = 2
	S = aG
	H = aG
	x = aF
	goto o
p:
	switch G {
	case 0:
		C = G
		z = f
		c = h
		d = S
		e = H
		goto b
	case 1:
		goto al
	case 2:
	default:
		ar = G
		as = h
		at = S
		au = H
		goto y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bG = base.B2i32(B == 0)
	if B == 0 {
		aj = bG
		goto e
	}
	aJ = B & 3
	if aJ != 0 {
		aj = aJ
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	aL = base.B2i32(aK&31 == 8)
	if aK&31 == 8 {
		C = aL
		z = f
		c = h
		d = B
		e = aI
		goto b
	}
	aj = aL
e:
	bH = *(*int32)(unsafe.Add(a, _consts[8]))
	ak = aj
	J = bH
	T = B
	K = aI
	goto q
al:
	I = 2
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = base.B2i32(g != I)
	if ai == 0 {
		goto am
	}
	if g == 0 {
		goto an
	}
	aH = base.B2i32(g&3 == 0)
	if g&3 == 0 {
		N = g
		aW = aH
		aX = h
		aY = I
		aZ = H
		goto E
	}
	C = g
	z = aH
	c = h
	d = I
	e = g
	goto b
am:
	C = g
	z = ai
	c = h
	d = I
	e = 2
	goto b
an:
	C = g
	z = ai
	c = h
	d = I
	e = g
	goto b
r:
	U = 0
	bJ = m.G1
	if bJ == 2 {
		goto ao
	}
	y = K
	aN = U
	aO = U
	aP = U
ap:
	bS = m.G1
	if bS == 2 {
		goto aq
	}
	aQ = U
ar:
	bZ = m.G1
	if bZ == 0 {
		goto as
	}
	am = y
	W = aN
	an = aO
	ao = aP
at:
	b3 = m.G1
	aS = 0
	if base.B2i32(b3 == aS)|base.B2i32(aQ == aS) != 0 {
		goto au
	}
	X = W
av:
	b6 = m.G1
	if b6 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ci = m.G1
	if ci == 1 {
		o = ak
		p = f
		q = J
		r = T
		s = K
		t = i
		u = j
		v = 0
		goto a
	}
	aq = aU
	goto s
ao:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 16
	bN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(V)))
	bP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = bO
	aN = bP
	aO = bR
	aP = bQ
	goto ap
ax:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = am
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = an
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
	aU = 0
	goto f
aq:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aQ = bY
	goto ar
as:
	b0 = m.G0
	al = b0 - 16
	m.G0 = al
	if y == 0 {
		goto g
	}
	if y&3 != 0 {
		goto g
	}
	L = y + 4
c:
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	b2 = Fn6056(m, b1)
	a = m.M
	b = m.StepsLeft
	am = 0
	W = b2
	an = al + 15
	ao = al
	goto at
g:
	switch y {
	case 0:
		L = 18725124
		goto c
	default:
	case 2:
		goto ay
	case 6:
		goto az
	}
	if y&1 != 0 {
		goto aA
	}
	aR = 18726620
aB:
	L = aR
	goto c
az:
	L = 18725120
	goto c
ay:
	L = 18725116
	goto c
aA:
	aR = 18725052
	goto aB
au:
	m.StepsLeft = b - 1
	b4 = Fn8430(m, W, an, 4644)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ax
	}
	X = b4
	goto av
aw:
	if X == 2 {
		ap = am
		goto h
	}
	aT = X + 16
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if b7&32 == 0 {
		ap = aT
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	ap = b8
h:
	m.G0 = ao + 16
	aU = ap
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aq
	Z = x + 16
	goto u
v:
	m.StepsLeft = b - 1
	Fn3993(m, J, 16954441, Z)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cl = m.G1
	if cl == aV {
		o = Z
		p = f
		q = J
		r = T
		s = K
		t = i
		u = j
		v = aV
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	co = *(*int32)(unsafe.Add(a, _consts[8]))
	aa = co
	goto A
B:
	m.StepsLeft = b - 1
	Fn3993(m, aa, 16972105, x)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		o = aa
		p = f
		q = as
		r = at
		s = au
		t = i
		u = j
		v = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	ab = ct & 31
	cu = base.B2i32(ab == 8)
	if ab == 8 {
		goto aC
	}
	a0 = N
aD:
	if ab == 8 {
		goto aE
	}
	a1 = 2
aF:
	a2 = ab
	a3 = a1
	a4 = a0
	goto G
aC:
	a0 = 2
	goto aD
aE:
	a1 = N
	goto aF
H:
	cw = *(*int32)(unsafe.Add(a, _consts[19]))
	ac = cw
	goto I
J:
	cy = m.G1
	if cy == 2 {
		goto aG
	}
	ad = c
	av = ac
aH:
	cF = m.G1
	cG = m.G1
	if cG == 2 {
		goto aI
	}
	a6 = 0
aJ:
	if base.B2i32(cF == 0)|base.B2i32(a6 == 0) != 0 {
		goto aK
	}
	a7 = ad
aL:
	cP = m.G1
	if cP == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cZ = m.G1
	if cZ == 1 {
		o = ac
		p = z
		q = c
		r = d
		s = e
		t = i
		u = j
		v = 3
		goto a
	}
	aw = a9
	goto K
aG:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 8
	cC = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(a5)))
	cE = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ad = cD
	av = cE
	goto aH
aN:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ad
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = av
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 8
	a9 = 0
	goto i
aI:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	a6 = cM
	goto aJ
aK:
	m.StepsLeft = b - 1
	cN = Fn8485(m, ad, av, 2)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto aN
	}
	a7 = cN
	goto aL
aM:
	a9 = a7
	goto i
L:
	if aw&-3 != 0 {
		goto aO
	}
	ba = 17924788
aP:
	n = ba
	D = base.B2i32(c == 0)
	goto M
aO:
	ba = 17924724
	goto aP
N:
	if D != 0 {
		O = n
		P = D
		Q = i
		R = j
		goto d
	}
	if c&3 != 0 {
		O = n
		P = D
		Q = i
		R = j
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c2&31 != 12 {
		O = n
		P = D
		Q = i
		R = j
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bc = bb & -2
	ax = bc
	E = bb
	F = bc
	goto O
P:
	ae = ax
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == ae {
		af = ae
		goto U
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ae)+52))
	if ay != 0 {
		ae = ay
		goto aQ
	}
	az = ay
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4019(m, F, n)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		o = n
		p = az
		q = c
		r = d
		s = e
		t = E
		u = F
		v = 4
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bd = c + 20
	if E&1 == 0 {
		goto aR
	}
	be = bd
aS:
	ag = be
	goto W
aR:
	aA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if aA == 0 {
		bf = aA
		bg = af
		bh = E
		bi = F
		goto af
	}
	be = aA
	goto aS
X:
	m.StepsLeft = b - 1
	Fn1433(m, ag, e, d)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		o = ag
		p = af
		q = c
		r = d
		s = e
		t = E
		u = F
		v = 5
		goto a
	}
	goto Y
Z:
	m.G0 = x + 32
	m.StepsLeft = b
	return c
aa:
	dc = *(*int32)(unsafe.Add(a, uint32(O)))
	ah = dc
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4020(m, c, ah)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		o = ah
		p = P
		q = c
		r = d
		s = e
		t = Q
		u = R
		v = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	dh = *(*int32)(unsafe.Add(a, _consts[8]))
	aB = dh
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3993(m, aB, 16797859, 0)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		o = aB
		p = bg
		q = c
		r = d
		s = e
		t = bh
		u = bi
		v = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1442(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bu, bv, bw, bx, by, v, bz, bA, bB, bC, bD, bE, bF, e, g int32
	var aA, af, aB, z, A, bG, bH, bI, bJ, bK, bL, bM, h, bN, bO, aC int32
	var bP, Q, d, bQ, aD, bR, bS, bT, bU, bV, aE, bW, bX, R, ag, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, aF, b6, b7, aG, b8, b9, ca, cb, cc int32
	var cd, ce, aH, cf, cg, ch, aI, ci, ah, cj, aJ, B, i, ck, cl, aK int32
	var aL, ai, S, j, cm, T, aj, ak, cn, aM, co, cp, aN, cq, aO, al int32
	var aP, U, aQ, aR, aS, aT, C, V, H, k, w, cr, cs, W, ct, aU int32
	var cu, aV, X, I, cv, cw, cx, am, cy, cz, f, aW, cA, cB, cC, aX int32
	var aY, J, n, aZ, a0, cD, cE, cF, an, cG, K, cH, ao, a1, ap, cI int32
	var a2, cJ, cK, cL, cM, cN, a3, cO, cP, c, a4, cQ, cR, cS, cT, cU int32
	var cV, cW, a5, cX, cY, a6, aq, cZ, a7, c0, c1, Y, ar, as, a8, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, a9, da, db, dc, at, dd, ba, Z, D int32
	var L, l, de, bb, bc, bd, au, df, be, dg, dh, di, dj, dk, bf, dl int32
	var dm, aa, bg, dn, do, dp, dq, dr, ds, dt, bh, du, dv, ab, dw, bi int32
	var av, dx, dy, E, dz, bj, dA, bk, dB, dC, dD, dE, dF, dG, bl, dH int32
	var dI, dJ, bm, dK, bn, aw, ax, ac, ay, dL, F, ad, N, G, O, P int32
	var dM, dN, ae, dO, dP, dQ, bo, bp, bq, br, bs, bt, dR, dS, az, dT int32
	var dU, dV, o, p, q, r, s, t, u, dW, dX, dY, dZ, d0, d1, x int32
	var d2, d3, d4 int32
	y = 0
	bu = m.G1
	if bu == 2 {
		goto h
	}
	e = l0
	g = l1
	aA = y
	af = y
	aB = y
	z = y
	A = y
i:
	bG = m.G1
	if bG == 2 {
		goto j
	}
	h = y
k:
	bN = m.G1
	if bN == 0 {
		goto l
	}
	Q = aA
	d = aB
m:
	bQ = m.G1
	aD = 0
	if base.B2i32(bQ == aD)|base.B2i32(h == aD) != 0 {
		goto n
	}
	ah = Q
o:
	cj = m.G1
	if cj == 0 {
		goto p
	}
	B = ah
	i = af
q:
	ck = m.G1
	if ck == 0 {
		goto r
	}
	ai = B
	S = z
	j = A
s:
	cm = m.G1
	if cm == 0 {
		goto t
	}
	ak = ai
u:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
w:
	cp = m.G1
	if cp == 0 {
		goto x
	}
	aN = ak
y:
	cq = m.G1
	if cq == 0 {
		goto z
	}
	C = e
	V = g
	H = aN
	k = i
	w = S
A:
	cr = m.G1
	if cr == 0 {
		goto B
	}
	W = V
C:
	ct = m.G1
	if ct == 0 {
		goto D
	}
	X = C
	I = W
E:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	am = X
G:
	cy = m.G1
	if cy == 0 {
		goto H
	}
	f = am
	aW = I
I:
	cA = m.G1
	cB = m.G1
	if cB != 0 {
		goto J
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	J = aY
	n = aX
	aZ = base.B2i32(uint32(k) <= uint32(aX-aY))
K:
	if aZ != 0 {
		goto L
	}
	a0 = 1
M:
	if a0 != 0 {
		goto N
	}
	K = k
O:
	cH = m.G1
	if cH == 0 {
		goto P
	}
	ap = J
Q:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
	ba = f
S:
	Z = ba
	D = ap
	L = n
	l = K
b:
	de = m.G1
	if de == 0 {
		goto T
	}
	au = Z
U:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(h == 5) != 0 {
		goto V
	}
	bn = L
W:
	aw = au
	ax = D
	ac = bn
	ay = l
e:
	dL = m.G1
	if dL == 0 {
		goto X
	}
	F = aw
	ad = ax
	N = ac
	G = ay
	O = w
	P = j
c:
	dM = m.G1
	if dM == 0 {
		goto Y
	}
	ae = ad
Z:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
ab:
	dQ = m.G1
	if dQ == 0 {
		goto ac
	}
	bo = F
	bp = ae
	bq = N
	br = G
	bs = O
	bt = P
ad:
	dR = m.G1
	if dR == 0 {
		goto ae
	}
	az = bo
af:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(h == 7) != 0 {
		goto ag
	}
ah:
	dV = m.G1
	if dV == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = bz
	g = bF
	aA = bA
	af = bC
	aB = bB
	z = bD
	A = bE
	goto i
a:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = u
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = t
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 28
	m.StepsLeft = b
	return 0
j:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	h = bM
	goto k
l:
	bO = m.G0
	aC = bO - 48
	m.G0 = aC
	bP = *(*int32)(unsafe.Add(a, _consts[19]))
	Q = bP
	d = aC
	goto m
n:
	bR = m.G1
	if bR == 2 {
		goto aj
	}
	R = e
	ag = Q
ak:
	bY = m.G1
	bZ = m.G1
	if bZ == 2 {
		goto al
	}
	aF = 0
am:
	if base.B2i32(bY == 0)|base.B2i32(aF == 0) != 0 {
		goto an
	}
	aG = R
ao:
	b8 = m.G1
	if b8 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ci = m.G1
	if ci == 1 {
		o = e
		p = g
		q = Q
		r = af
		s = z
		t = A
		u = 0
		goto a
	}
	ah = aI
	goto o
aj:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aE)))
	bX = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	R = bW
	ag = bX
	goto ak
aq:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = R
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = ag
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 8
	aI = 0
	goto f
al:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aF = b5
	goto am
an:
	m.StepsLeft = b - 1
	b6 = Fn8485(m, R, ag, 2)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto aq
	}
	aG = b6
	goto ao
ap:
	aI = aG
	goto f
p:
	if ah&-3 != 0 {
		goto ar
	}
	aJ = 17924788
as:
	B = base.B2i32(e == 0)
	i = aJ
	goto q
ar:
	aJ = 17924724
	goto as
r:
	if B != 0 {
		F = e
		ad = g
		N = B
		G = i
		O = z
		P = A
		goto c
	}
	if e&3 != 0 {
		F = e
		ad = g
		N = B
		G = i
		O = z
		P = A
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if cl&31 != 12 {
		F = e
		ad = g
		N = B
		G = i
		O = z
		P = A
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = aK & -2
	ai = aL
	S = aL
	j = aK
	goto s
t:
	T = ai
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == i {
		aN = T
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(T)+52))
	if aj != 0 {
		T = aj
		goto at
	}
	ak = aj
	goto u
v:
	m.StepsLeft = b - 1
	Fn4019(m, S, i)
	a = m.M
	b = m.StepsLeft
	aM = 1
	co = m.G1
	if co == aM {
		o = e
		p = g
		q = ak
		r = i
		s = S
		t = j
		u = aM
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aO = e + 20
	al = 1
	aP = j & al
	if aP == 0 {
		goto au
	}
	aR = aO
	aS = aP
av:
	aT = g >> 1
	C = aR
	V = base.B2i32(aT == 0)
	H = al
	k = aT
	w = aS
	goto A
au:
	U = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = base.B2i32(U == 0)
	if U == 0 {
		bo = U
		bp = g
		bq = al
		br = i
		bs = aQ
		bt = j
		goto ad
	}
	aR = U
	aS = aQ
	goto av
B:
	if V != 0 {
		aw = C
		ax = V
		ac = H
		ay = k
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C)+52))
	W = base.B2i32(cs == 2)
	goto C
D:
	if W != 0 {
		f = C
		aW = W
		goto I
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aU
	cu = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d + 44
	aV = d + 16
	X = aV
	I = aV
	goto E
F:
	m.StepsLeft = b - 1
	cw = Fn4146(m, 977, X, 978, I, d)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		o = X
		p = I
		q = H
		r = k
		s = w
		t = j
		u = 2
		goto a
	}
	am = cw
	goto G
H:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Z = am
	D = I
	L = H
	l = cz
	goto b
J:
	J = aW
	n = H
	aZ = w
	goto K
L:
	a0 = cA
	goto M
N:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(h == 3) != 0 {
		goto aw
	}
	an = k
ax:
	cG = m.G1
	if cG == 0 {
		Z = f
		D = J
		L = n
		l = an
		goto b
	}
	K = an
	goto O
aw:
	m.StepsLeft = b - 1
	cE = Fn1422(m, f, 0, k)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		o = f
		p = J
		q = n
		r = k
		s = w
		t = j
		u = 3
		goto a
	}
	an = cE
	goto ax
P:
	ao = J + K
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	a1 = base.B2i32(uint32(ao) < uint32(n))
	if uint32(ao) < uint32(n) {
		Z = f
		D = a1
		L = n
		l = K
		goto b
	}
	ap = a1
	goto Q
R:
	a2 = 0
	cJ = m.G1
	if cJ == 2 {
		goto ay
	}
	c = f
	a4 = a2
az:
	cQ = m.G1
	if cQ == 2 {
		goto aA
	}
	a5 = a2
aB:
	cX = m.G1
	if cX == 0 {
		goto aC
	}
	aq = a4
aD:
	cZ = m.G1
	a7 = 0
	if base.B2i32(cZ == a7)|base.B2i32(a5 == a7) != 0 {
		goto aE
	}
aF:
	c1 = m.G1
	if c1 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dd = m.G1
	if dd == 1 {
		o = f
		p = ap
		q = n
		r = K
		s = w
		t = j
		u = 4
		goto a
	}
	ba = at
	goto S
ay:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 8
	cN = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(a3)))
	cP = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	c = cO
	a4 = cP
	goto az
aH:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = c
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = aq
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 8
	at = 0
	goto d
aA:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a5 = cW
	goto aB
aC:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cY == a6+8 {
		goto aI
	}
aJ:
	aq = a6
	goto aD
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto aJ
aE:
	m.StepsLeft = b - 1
	Fn1416(m, aq)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aH
	}
	goto aF
aG:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ar = base.B2i32(Y != c+8)
	if ar != 0 {
		a8 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
		c2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
		*(*int32)(unsafe.Add(a, uint32(Y)+12)) = c2
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = Y
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = a8
		c3 = *(*int32)(unsafe.Add(a, uint32(a8)))
		*(*int32)(unsafe.Add(a, uint32(c))) = c3
		at = ar
		goto d
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	at = ar
	goto d
T:
	bb = base.B2i32(1073741823 < uint32(l))
	if bb != 0 {
		au = bb
		goto U
	}
	bc = 1
	bd = l << (uint(bc) % 32)
	aw = bd
	ax = D
	ac = bd | bc
	ay = l
	goto e
V:
	be = 0
	dg = m.G1
	if dg == 2 {
		goto aK
	}
	aa = l
	bg = be
aL:
	dn = m.G1
	if dn == 2 {
		goto aM
	}
	bh = be
aN:
	du = m.G1
	if du == 0 {
		goto aO
	}
	ab = bg
aP:
	dw = m.G1
	bi = 0
	if base.B2i32(dw == bi)|base.B2i32(bh == bi) != 0 {
		goto aQ
	}
	E = ab
aR:
	dz = m.G1
	if dz == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dK = m.G1
	if dK == 1 {
		o = au
		p = D
		q = L
		r = l
		s = w
		t = j
		u = 5
		goto a
	}
	bn = bm
	goto W
aK:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(bf)))
	dm = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	aa = dl
	bg = dm
	goto aL
aT:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = aa
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = ab
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 8
	bm = 0
	goto g
aM:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bh = dt
	goto aN
aO:
	dv = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = dv
	goto aP
aQ:
	av = 1
	m.StepsLeft = b - 1
	dx = Fn3252(m, ab, av, av)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == av {
		goto aT
	}
	E = dx
	goto aR
aS:
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if bj&16384 != 0 {
		goto aU
	}
	dA = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = aa
	bk = 1
aV:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = bk
	bm = E
	goto g
aU:
	*(*int32)(unsafe.Add(a, uint32(E))) = bj&-16744449 | 32768
	bk = aa
	goto aV
X:
	m.G0 = d + 48
	m.StepsLeft = b
	return ac
Y:
	dN = *(*int32)(unsafe.Add(a, uint32(G)))
	ae = dN
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4020(m, F, ae)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		o = F
		p = ae
		q = N
		r = G
		s = O
		t = P
		u = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dS = *(*int32)(unsafe.Add(a, _consts[8]))
	az = dS
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3993(m, az, 16797859, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		o = az
		p = bp
		q = bq
		r = br
		s = bs
		t = bt
		u = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1541(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aY, aZ, a0, a1, a2, A, a3, a4, a5, a6, e, l, ag, n, a7 int32
	var a8, a9, ba, bb, bc, bd, i, be, j, bf, bg, ah, ai, O, g, h int32
	var bh, B, P, Q, bi, aj, bj, bk, C, bl, ak, R, al, o, bm, bn int32
	var bo, bp, bq, br, D, bs, bt, bu, bv, am, d, an, ao, bw, bx, by int32
	var bz, bA, bB, bC, S, bD, ap, T, U, bE, aq, bF, ar, E, F, G int32
	var bG, bH, as, V, bI, at, bJ, bK, au, bL, av, bM, bN, aw, ax, ay int32
	var az, p, W, bO, bP, bQ, X, q, aA, aB, aC, bR, aD, bS, bT, bU int32
	var bV, bW, aE, bX, bY, c, aF, bZ, b0, b1, b2, b3, b4, b5, aG, b6 int32
	var b7, aH, Y, b8, aI, b9, ca, H, Z, aJ, cb, cc, cd, ce, cf, cg int32
	var ch, ci, aK, cj, ck, cl, aL, cm, cn, I, co, aM, aa, cp, aN, aO int32
	var cq, aP, aQ, aR, aS, cr, cs, ct, cu, cv, cw, J, cx, cy, cz, K int32
	var aT, cA, r, cB, aU, k, s, t, u, cC, cD, cE, aV, ab, ac, ad int32
	var cF, cG, L, cH, cI, cJ, ae, af, aW, aX, cK, cL, cM, v, w, x int32
	var y, z, cN, cO, cP, cQ, cR, cS, N, cT, cU, cV int32
	f = 0
	aY = m.G1
	if aY == 2 {
		goto f
	}
	e = l0
	l = f
	ag = f
	n = f
g:
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	i = f
i:
	be = m.G1
	if be != 0 {
		goto j
	}
	j = base.B2i32(e == 0)
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	O = l
	g = j
	h = n
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	Q = O
o:
	bi = m.G1
	aj = 0
	if base.B2i32(bi == aj)|base.B2i32(i == aj) != 0 {
		goto p
	}
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	C = Q
s:
	bl = m.G1
	if bl == 0 {
		goto t
	}
	o = e
u:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	r = C
w:
	cB = m.G1
	if cB == 0 {
		goto x
	}
	k = o
	s = r
	t = g
	u = h
c:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
z:
	cE = m.G1
	if cE == 0 {
		goto A
	}
	aV = k
	ab = s
	ac = t
	ad = u
B:
	cF = m.G1
	if cF == 0 {
		goto C
	}
	L = aV
D:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
F:
	cJ = m.G1
	if cJ == 0 {
		goto G
	}
	ae = L
	af = ab
	aW = ac
	aX = ad
H:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
J:
	cM = m.G1
	if cM == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = a3
	l = a6
	ag = a4
	n = a5
	goto g
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = z
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(N))) = v
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = y
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 16
	m.StepsLeft = b
	return 0
h:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	i = bd
	goto i
j:
	j = ag
	goto k
l:
	if j != 0 {
		k = e
		s = l
		t = j
		u = n
		goto c
	}
	if e&3 != 0 {
		k = e
		s = l
		t = j
		u = n
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if bg&31 != 12 {
		k = e
		s = l
		t = j
		u = n
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = ah & -2
	O = ai
	g = ai
	h = ah
	goto m
n:
	B = O
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 17924980 {
		C = B
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if P != 0 {
		B = P
		goto L
	}
	Q = P
	goto o
p:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17924980)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		v = e
		w = Q
		x = g
		y = h
		z = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ak = e + 20
	if h&1 == 0 {
		goto M
	}
	al = ak
N:
	o = al
	goto u
M:
	R = *(*int32)(unsafe.Add(a, uint32(ak)))
	if R == 0 {
		aV = R
		ab = C
		ac = g
		ad = h
		goto B
	}
	al = R
	goto N
v:
	bn = m.G1
	if bn == 2 {
		goto O
	}
	am = 0
	d = o
	an = f
	ao = f
P:
	bw = m.G1
	if bw == 2 {
		goto Q
	}
	S = f
R:
	bD = m.G1
	if bD == 0 {
		goto S
	}
	T = am
	U = an
T:
	bE = m.G1
	if bE == 0 {
		goto U
	}
	E = T
	F = U
	G = ao
V:
	bG = m.G1
	if bG == 0 {
		goto W
	}
	V = E
X:
	bI = m.G1
	at = 0
	if base.B2i32(bI == at)|base.B2i32(S == at) != 0 {
		goto Y
	}
	au = V
Z:
	bL = m.G1
	if bL == 0 {
		goto aa
	}
	aw = au
	ax = F
	ay = G
ab:
	az = aw
	p = ax
	W = ay
ac:
	bO = m.G1
	bP = m.G1
	if bP != 0 {
		goto ad
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	X = p + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	q = bQ
	aA = X
	aB = base.B2i32(uint32(X) < uint32(W))
ae:
	if aB != 0 {
		goto af
	}
	aC = 1
ag:
	if aC != 0 {
		goto ah
	}
ai:
	cn = m.G1
	if cn == 0 {
		goto aj
	}
	I = q
ak:
	co = m.G1
	aM = 0
	if base.B2i32(co == aM)&base.B2i32(I < aM) != 0 {
		aO = I
		goto al
	}
	aa = I
am:
	cp = m.G1
	if cp == 0 {
		goto an
	}
	aN = aa
ao:
	aO = aN
al:
	cq = m.G1
	if cq == 0 {
		K = aO
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aT = 1
	cA = m.G1
	if cA == aT {
		v = o
		w = C
		x = g
		y = h
		z = aT
		goto a
	}
	r = K
	goto w
O:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 16
	br = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	bt = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	am = bv
	d = bs
	an = bt
	ao = bu
	goto P
e:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aS
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aR
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	K = 0
	goto b
Q:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	S = bC
	goto R
S:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+380))
	T = ap
	U = base.B2i32(ap != 256)
	goto T
U:
	if U != 0 {
		I = T
		goto ak
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	E = base.B2i32(aq != ar)
	F = aq
	G = ar
	goto V
W:
	if E != 0 {
		az = E
		p = F
		W = G
		goto ac
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+52))
	as = base.B2i32(bH != 2)
	if as == 0 {
		K = -1
		goto b
	}
	V = as
	goto X
Y:
	m.StepsLeft = b - 1
	bJ = Fn1425(m, d)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		aP = V
		aQ = F
		aR = G
		aS = 0
		goto e
	}
	au = bJ
	goto Z
aa:
	av = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bM = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = av
	ax = bN
	ay = bM
	goto ab
ad:
	q = az
	aA = p
	aB = p
	goto ae
af:
	aC = bO
	goto ag
ah:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(S == 1) != 0 {
		goto ap
	}
aq:
	goto ai
ap:
	aD = 0
	bS = m.G1
	if bS == 2 {
		goto ar
	}
	c = d
	aF = aD
as:
	bZ = m.G1
	if bZ == 2 {
		goto at
	}
	aG = aD
au:
	b6 = m.G1
	if b6 == 0 {
		goto av
	}
	Y = aF
aw:
	b8 = m.G1
	aI = 0
	if base.B2i32(b8 == aI)|base.B2i32(aG == aI) != 0 {
		goto ax
	}
ay:
	ca = m.G1
	if ca == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aL = 1
	cm = m.G1
	if cm == aL {
		aP = q
		aQ = aA
		aR = W
		aS = aL
		goto e
	}
	goto aq
ar:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 8
	bW = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(aE)))
	bY = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	c = bX
	aF = bY
	goto as
aA:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = c
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = Y
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	goto d
at:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aG = b5
	goto au
av:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b7 == aH+8 {
		goto aB
	}
aC:
	Y = aH
	goto aw
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto aC
ax:
	m.StepsLeft = b - 1
	Fn1416(m, Y)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto aA
	}
	goto ay
az:
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(H != c+8) != 0 {
		aJ = *(*int32)(unsafe.Add(a, uint32(H)+12))
		cb = *(*int32)(unsafe.Add(a, uint32(c)+36))
		*(*int32)(unsafe.Add(a, uint32(H)+12)) = cb
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = H
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = aJ
		cc = *(*int32)(unsafe.Add(a, uint32(aJ)))
		*(*int32)(unsafe.Add(a, uint32(c))) = cc
		goto d
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	goto d
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+380)) = q
	aa = q
	goto am
an:
	if aa != 192 {
		K = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+380)) = 256
	aN = 1
	goto ao
x:
	if r < 0 {
		ae = o
		af = r
		aW = g
		aX = h
		goto H
	}
	if r != 0 {
		goto aD
	}
	aU = 0
aE:
	m.StepsLeft = b
	return aU
aD:
	aU = 6
	goto aE
y:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16828775)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		v = k
		w = s
		x = t
		y = u
		z = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cG = *(*int32)(unsafe.Add(a, _consts[8]))
	L = cG
	goto D
E:
	m.StepsLeft = b - 1
	Fn3993(m, L, 16797801, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		v = L
		w = ab
		x = ac
		y = ad
		z = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn1551(m, ae, af)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		v = ae
		w = af
		x = aW
		y = aX
		z = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1564(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bA, bB, bC, bD, bE, i, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var c, aD, Z, aE, B, A, j, k, l, bO, bP, bQ, bR, bS, bT, bU int32
	var e, bV, aF, aa, O, z, bW, aG, aH, bX, bY, bZ, b0, b1, ab, b2 int32
	var b3, b4, F, ac, ad, b5, b6, b7, b8, b9, ca, cb, aI, cc, cd, aJ int32
	var ce, ae, aK, aL, cf, aM, cg, ch, aN, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, af, cr, cs, ct, ag, cu, n, cv, cw, aO, cx, aP, cy, cz int32
	var cA, cB, cC, aQ, cD, cE, C, ah, cF, cG, cH, cI, cJ, cK, cL, ai int32
	var cM, cN, aR, cO, G, aS, aT, cP, aU, cQ, cR, cS, cT, cU, aj, cV int32
	var aV, cW, d, ak, cX, cY, cZ, c0, aW, c1, aX, al, c2, aY, c3, c4 int32
	var aZ, a0, H, c5, a1, a2, a3, a4, c6, c7, c8, c9, da, db, a5, dc int32
	var dd, de, a6, df, dg, dh, di, P, dj, Q, dk, dl, dm, a7, dn, am int32
	var a8, a9, ba, bb, an, ao, do, dp, dq, dr, ds, dt, ap, du, dv, R int32
	var aq, dw, dx, dy, dz, dA, dB, dC, bc, dD, dE, ar, dF, bd, be, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, as, dO, dP, dQ, dR, dS, dT, bf, bg int32
	var f, dU, dV, dW, dX, S, I, J, dY, dZ, d0, d1, d2, d3, bh, d4 int32
	var d5, T, at, d6, d7, d8, d9, ea, eb, ec, ed, bi, ee, ef, bj, eg int32
	var eh, ei, ej, ek, el, em, bk, en, eo, ep, bl, eq, o, er, es, D int32
	var et, eu, ev, ew, ex, ey, U, ez, bm, eA, eB, eC, eD, eE, au, eF int32
	var eG, eH, V, av, W, eI, eJ, eK, eL, eM, eN, eO, aw, eP, bn, eQ int32
	var eR, eS, bo, eT, eU, bp, eV, eW, eX, eY, eZ, e0, ax, e1, e2, e3 int32
	var bq, e4, br, e5, bs, bt, K, L, X, g, bu, E, e6, Y, e7, e8 int32
	var e9, bv, bw, fa, ay, N, fb, bx, fc, fd, fe, by, ff, az, fg, fh int32
	var fi, aA, aB, fj, fk, p, q, r, s, t, u, v, w, x, fl, fm int32
	var fn, fo, fp, fq, y, fr, fs, ft int32
	var fu, bz, aC int64
	_, _ = dG, eS
	h = 0
	bA = m.G1
	if bA == 2 {
		goto l
	}
	c = l0
	aD = h
	Z = h
	aE = h
	B = h
	A = h
	j = h
	k = h
	l = h
m:
	bO = m.G1
	if bO == 2 {
		goto n
	}
	e = h
o:
	bV = m.G1
	if bV == 0 {
		goto p
	}
	O = aD
	z = aE
q:
	bW = m.G1
	aG = 0
	if base.B2i32(bW == aG)|base.B2i32(e == aG) != 0 {
		goto r
	}
	n = Z
s:
	cv = m.G1
	if cv == 0 {
		goto t
	}
u:
	cw = m.G1
	if n != 0 {
		goto v
	}
	aO = 1
w:
	if aO != 0 {
		goto x
	}
y:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	P = O
A:
	dj = m.G1
	if dj == 0 {
		goto B
	}
	Q = P
C:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	a7 = Q
E:
	dn = m.G1
	if dn == 0 {
		goto F
	}
	ba = a7
	bb = B
G:
	an = ba
	ao = bb
H:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
J:
	dS = m.G1
	if dS == 0 {
		goto K
	}
	bf = ao
L:
	bg = an
	f = bf
M:
	dU = m.G1
	if dU == 0 {
		goto N
	}
	S = c
	I = bg
	J = n
O:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	o = A
Q:
	er = m.G1
	if er == 0 {
		goto R
	}
	D = S
S:
	et = m.G1
	if et == 0 {
		goto T
	}
U:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
W:
	ew = m.G1
	if ew == 0 {
		goto X
	}
Y:
	ex = m.G1
	if ex == 0 {
		goto Z
	}
	U = I
aa:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
	br = D
ac:
	e5 = m.G1
	if e5 == 0 {
		goto ad
	}
	bt = br
	K = j
	L = k
	X = l
ae:
	g = bt
	bu = U
	E = J
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = m.G1
	if e6 == 0 {
		goto ag
	}
	N = bu
ah:
	fb = m.G1
	if N != 0 {
		goto ai
	}
	bx = 1
aj:
	if bx != 0 {
		goto ak
	}
	az = g
al:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(e == 8) != 0 {
		goto am
	}
an:
	fi = m.G1
	if fi == 0 {
		goto ao
	}
	aA = az
	aB = N
e:
	fj = m.G1
	if fj == 0 {
		goto ap
	}
c:
	fk = m.G1
	if fk == 0 {
		goto aq
	}
ar:
	m.StepsLeft = b
	return
l:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 36
	bE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	bG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = bF
	aD = bN
	Z = bG
	aE = bH
	B = bI
	A = bJ
	j = bK
	k = bL
	l = bM
	goto m
a:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = x
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = w
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 36
	m.StepsLeft = b
	return
n:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	e = bU
	goto o
p:
	aF = m.G0
	aa = aF - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	O = aF
	z = aa
	goto q
r:
	aH = 0
	bX = m.G1
	if bX == 2 {
		goto as
	}
	F = c
	ac = aH
	ad = 8
at:
	b5 = m.G1
	if b5 == 2 {
		goto au
	}
	aI = aH
av:
	cc = m.G1
	cd = m.G1
	if cd != 0 {
		goto aw
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ce = int32(*(*int16)(unsafe.Add(a, uint32(aJ)+16)))
	ae = aJ
	aK = base.B2i32(ce < 0)
ax:
	if aK != 0 {
		goto ay
	}
	aL = 1
az:
	if aL != 0 {
		goto aA
	}
aB:
	cj = m.G1
	if cj == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cu = m.G1
	if cu == 1 {
		p = c
		q = O
		r = Z
		s = B
		t = A
		u = j
		v = k
		w = l
		x = 0
		goto a
	}
	n = ag
	goto s
as:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 12
	b1 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	F = b2
	ac = b4
	ad = b3
	goto at
aD:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(af))) = F
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ae
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 12
	ag = 0
	goto d
au:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aI = cb
	goto av
aw:
	ae = ac
	aK = ac
	goto ax
ay:
	aL = cc
	goto az
aA:
	cf = m.G1
	aM = 0
	if base.B2i32(cf == aM)|base.B2i32(aI == aM) != 0 {
		goto aE
	}
	aN = F
aF:
	ci = m.G1
	if ci == 0 {
		goto aG
	}
	goto aB
aE:
	m.StepsLeft = b - 1
	cg = Fn1820(m, F, ad)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto aD
	}
	aN = cg
	goto aF
aG:
	ag = aN
	goto d
aC:
	ck = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ag = ck
	goto d
t:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n
	goto u
v:
	aO = cw
	goto w
x:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 1) != 0 {
		goto aH
	}
aI:
	dg = m.G1
	if dg == 0 {
		goto c
	}
	goto y
aH:
	aP = 0
	cy = m.G1
	if cy == 2 {
		goto aJ
	}
	C = c
	ah = aP
aK:
	cF = m.G1
	if cF == 2 {
		goto aL
	}
	ai = aP
aM:
	cM = m.G1
	cN = m.G1
	if cN != 0 {
		goto aN
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+17)))
	G = aR
	aS = base.B2i32(cO&144 == 0)
aO:
	if aS != 0 {
		goto aP
	}
	aT = 1
aQ:
	if aT != 0 {
		goto aR
	}
aS:
	cT = m.G1
	if cT == 0 {
		goto aT
	}
aU:
	aj = G
aV:
	cV = m.G1
	if cV == 0 {
		goto aW
	}
	d = C
	ak = aj
aX:
	cX = m.G1
	if cX == 0 {
		goto aY
	}
	al = ak
aZ:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(ai == 1) != 0 {
		goto a0
	}
a1:
	c4 = m.G1
	if c4 == 0 {
		goto a2
	}
b:
	a6 = 1
	df = m.G1
	if df == a6 {
		p = c
		q = O
		r = n
		s = B
		t = A
		u = j
		v = k
		w = l
		x = a6
		goto a
	}
	goto aI
aJ:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 8
	cC = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cE = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	C = cD
	ah = cE
	goto aK
f:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = a4
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a2
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a3
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 8
	goto b
aL:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	ai = cL
	goto aM
aN:
	G = ah
	aS = ah
	goto aO
aP:
	aT = cM
	goto aQ
aR:
	cP = m.G1
	aU = 0
	if base.B2i32(cP == aU)|base.B2i32(ai == aU) != 0 {
		goto a3
	}
a4:
	cR = m.G1
	if cR == 0 {
		goto a5
	}
	goto aS
a3:
	m.StepsLeft = b - 1
	Fn1730(m, G)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		a2 = C
		a3 = G
		a4 = 0
		goto f
	}
	goto a4
a5:
	cS = *(*int32)(unsafe.Add(a, uint32(C)))
	aj = cS
	goto aV
aT:
	cU = 1
	*(*uint16)(unsafe.Add(a, uint32(G)+16)) = uint16(cU)
	goto aU
aW:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = 7
	aV = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+83)))
	d = aV
	ak = cW
	goto aX
aY:
	if ak != 0 {
		goto b
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if cY != 0 {
		goto b
	}
	cZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(cZ)
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < c0 {
		goto a6
	}
a7:
	aW = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(aW)
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = c1 + 1
	aX = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if aX == aW {
		goto b
	}
	al = aX
	goto aZ
a6:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto a7
a0:
	m.StepsLeft = b - 1
	Fn1725(m, al, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	aY = 1
	c3 = m.G1
	if c3 == aY {
		a2 = d
		a3 = al
		a4 = aY
		goto f
	}
	goto a1
a2:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = 7
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+164))
	if a0 == 0 {
		goto b
	}
	H = a0
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 7
	c5 = *(*int32)(unsafe.Add(a, uint32(H)+40))
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = c5 + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+164))
	if a1 != 0 {
		H = a1
		goto a8
	}
	goto b
z:
	di = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = di
	goto A
B:
	if P != 0 {
		an = P
		ao = B
		goto H
	}
	Q = n + 4
	goto C
D:
	m.StepsLeft = b - 1
	dl = Fn1560(m, 1060, z, Q)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		p = c
		q = Q
		r = n
		s = B
		t = A
		u = j
		v = k
		w = l
		x = 2
		goto a
	}
	a7 = dl
	goto E
F:
	am = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	a9 = base.B2i32(a8 == 0)
	if a8 == 0 {
		bg = a9
		f = am
		goto M
	}
	ba = a9
	bb = am
	goto G
I:
	dp = m.G1
	if dp == 2 {
		goto a9
	}
	R = c
	aq = 16898978
	bz = 0
ba:
	dw = m.G1
	if dw == 2 {
		goto bb
	}
	bc = 0
bc:
	dD = m.G1
	if dD == 0 {
		goto bd
	}
	ar = R
	aC = bz
be:
	dF = m.G1
	bd = 0
	if base.B2i32(dF == bd)|base.B2i32(bc == bd) != 0 {
		goto bf
	}
g:
	dR = m.G1
	if dR == 1 {
		p = c
		q = an
		r = n
		s = ao
		t = A
		u = j
		v = k
		w = l
		x = 3
		goto a
	}
	goto J
a9:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(ap)))
	fu = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	R = du
	aq = dv
	bz = fu
	goto ba
bg:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aq
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = aC
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
	goto g
bb:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	bc = dC
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = 1
	dE = *(*int32)(unsafe.Add(a, uint32(R)))
	ar = dE
	aC = -1
	goto be
bf:
	be = 1
	m.StepsLeft = b - 1
	dG = Fn1729(m, ar, aq, aC, be, -1)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == be {
		goto bg
	}
	goto g
K:
	dT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bf = dT
	goto L
N:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	dX = *(*int32)(unsafe.Add(a, _consts[21]))
	S = dW
	I = dX
	J = 0
	goto O
P:
	dZ = m.G1
	if dZ == 2 {
		goto bh
	}
	T = S
	at = I
bi:
	d6 = m.G1
	d7 = m.G1
	if d7 == 2 {
		goto bj
	}
	bi = 0
bk:
	if base.B2i32(d6 == 0)|base.B2i32(bi == 0) != 0 {
		goto bl
	}
	bj = T
bm:
	eg = m.G1
	if eg == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eq = m.G1
	if eq == 1 {
		p = S
		q = I
		r = J
		s = f
		t = A
		u = j
		v = k
		w = l
		x = 4
		goto a
	}
	o = bl
	goto Q
bh:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 8
	d3 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	T = d4
	at = d5
	goto bi
bo:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = T
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = at
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 8
	bl = 0
	goto h
bj:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bi = ed
	goto bk
bl:
	m.StepsLeft = b - 1
	ee = Fn8485(m, T, at, 2)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto bo
	}
	bj = ee
	goto bm
bn:
	bl = bj
	goto h
R:
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	D = es
	goto S
T:
	switch D {
	case 0:
		goto c
	default:
		goto Y
	case 2:
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn4091(m, 16890160, 0)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		p = D
		q = I
		r = J
		s = f
		t = o
		u = j
		v = k
		w = l
		x = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ey = *(*int32)(unsafe.Add(a, _consts[22]))
	U = ey
	goto aa
ab:
	bm = 2
	eA = m.G1
	if eA == bm {
		goto bp
	}
	V = D
	av = U
	W = bm
bq:
	eI = m.G1
	if eI == 2 {
		goto br
	}
	aw = 0
bs:
	eP = m.G1
	bn = 0
	if base.B2i32(eP == bn)|base.B2i32(aw == bn) != 0 {
		goto bt
	}
bu:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(aw == 1) != 0 {
		goto bv
	}
bw:
	eU = m.G1
	if eU == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e4 = m.G1
	if e4 == 1 {
		p = D
		q = U
		r = J
		s = f
		t = o
		u = j
		v = k
		w = l
		x = 6
		goto a
	}
	br = bq
	goto ac
bp:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 12
	eE = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(au)))
	eG = *(*int32)(unsafe.Add(a, uint32(au)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(au)+8))
	V = eF
	av = eG
	W = eH
	goto bq
j:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = bp
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = V
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = W
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 12
	bq = 0
	goto i
br:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	aw = eO
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn8498(m, V)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		bp = 0
		goto j
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	eS = Fn8501(m, V, av, W)
	a = m.M
	b = m.StepsLeft
	bo = 1
	eT = m.G1
	if eT == bo {
		bp = bo
		goto j
	}
	goto bw
bx:
	bq = W
	goto i
ad:
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	bt = 0
	K = o + 12
	L = int32(uint32(bs)>>15) & 127
	X = bs & 8192
	goto ae
ag:
	if X == 0 {
		goto by
	}
	if uint32(g) < uint32(L) {
		goto bz
	}
bA:
	ay = L
k:
	N = base.B2i32(g == ay)
	goto ah
by:
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if Y <= g {
		ay = Y
		goto k
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(E+e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if e8 == e9 {
		ay = Y
		goto k
	}
	aA = g
	aB = Y
	goto e
bz:
	bv = *(*int32)(unsafe.Add(a, uint32(E+K)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	fa = base.B2i32(bv != bw)
	if bv != bw {
		aA = g
		aB = fa
		goto e
	}
	goto bA
ai:
	bx = fb
	goto aj
ak:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(e == 7) != 0 {
		goto bB
	}
	by = g
bC:
	ff = m.G1
	if ff == 0 {
		goto bD
	}
	az = by
	goto al
bB:
	m.StepsLeft = b - 1
	fd = Fn3124(m, o, g)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		p = g
		q = N
		r = E
		s = f
		t = o
		u = K
		v = L
		w = X
		x = 7
		goto a
	}
	by = fd
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	goto c
am:
	m.StepsLeft = b - 1
	Fn4091(m, 16789130, 0)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		p = az
		q = N
		r = E
		s = f
		t = o
		u = K
		v = L
		w = X
		x = 8
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	g = aA + 1
	bu = aB
	E = E + 4
	goto af
aq:
	m.G0 = z + 16
	goto ar
}
func Fn1593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, b9, ca, cb, cc, cd, s, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var c, at, d, a6, E, F, a7, q, au, cn, co, cp, cq, cr, cs, ct int32
	var e, cu, a8, av, C, G, T, cv, cw, a9, ba, aw, U, D, cx, H int32
	var bb, ax, ay, az, cy, bc, cz, cA, bd, V, cB, be, cC, W, bf, bg int32
	var f, aA, cD, bh, cE, cF, cG, cH, cI, cJ, cK, bi, cL, cM, cN, cO int32
	var cP, cQ, cR, bj, cS, cT, X, cU, bk, bl, cV, cW, bm, cX, cY, cZ int32
	var c0, c1, c2, bn, c3, c4, c5, c6, c7, bo, bp, c8, g, c9, da, z int32
	var Y, db, aB, dc, dd, de, df, dg, aC, dh, di, dj, Z, bq, br, dk int32
	var dl, dm, dn, do, dp, dq, bs, dr, bt, aa, A, ds, bu, aD, aE, aF int32
	var dt, bv, du, dv, ab, dw, dx, bw, bx, by, dy, bz, dz, bA, dA, dB int32
	var dC, dD, dE, dF, aG, dG, dH, dI, bB, dJ, r, dK, aH, dL, dM, dN int32
	var dO, dP, aI, dQ, dR, dS, ac, bC, bD, dT, dU, dV, dW, dX, dY, dZ int32
	var bE, d0, d1, bF, aJ, bG, d2, d3, bH, ad, ae, af, d4, bI, d5, d6 int32
	var I, d7, bJ, d8, aK, d9, ea, eb, ec, ed, ee, aL, ef, eg, eh, bK int32
	var ei, t, ej, ek, bL, el, em, en, bM, ag, eo, ah, ep, eq, er, es int32
	var et, u, eu, ev, ew, ex, ey, ez, eA, eB, eC, J, aM, aN, aO, aP int32
	var aQ, aR, ai, bN, eD, aj, eE, eF, eG, eH, eI, eJ, eK, aS, eL, bO int32
	var ak, eM, eN, al, eO, eP, eQ, eR, bP, eS, bQ, bR, eT, bS, bT, eU int32
	var eV, eW, eX, eY, eZ, v, e0, e1, e2, bU, e3, K, e4, e5, B, e6 int32
	var e7, e8, aT, e9, fa, fb, fc, fd, am, fe, ff, fg, fh, an, L, bV int32
	var bW, fi, fj, fk, fl, fm, fn, fo, aU, fp, fq, fr, aV, aW, fs, bX int32
	var ft, fu, ao, fv, fw, fx, bY, fy, bZ, fz, b0, b1, fA, fB, fC, fD int32
	var fE, fF, ap, fG, fH, fI, aX, fJ, w, fK, fL, fM, fN, aq, fO, fP int32
	var fQ, fR, N, O, P, Q, R, S, fS, fT, fU, aY, aZ, a0, a1, a2 int32
	var a3, fV, fW, fX, fY, fZ, f0, f1, f2, ar, f3, f4, f5, f6, f7, f8 int32
	var f9, a4, ga, b2, gb, gc, as, gd, ge, b3, gf, b4, gg, b5, b6, gh int32
	var gi, gj, gk, gl, b7, gm, gn, gp, gq, gr, b8, gs, a5, gt, gu, gv int32
	var h, i, j, k, l, n, o, p, gw, gx, gy, gz, gA, gB, x, gC int32
	var gD, gE int32
	_ = fL
	y = 0
	b9 = m.G1
	if b9 == 2 {
		goto o
	}
	c = l0
	at = l1
	d = l2
	a6 = y
	E = y
	F = y
	a7 = y
	q = y
	au = y
p:
	cn = m.G1
	if cn == 2 {
		goto q
	}
	e = y
r:
	cu = m.G1
	if cu == 0 {
		goto s
	}
	C = at
	G = a6
	T = a7
t:
	cv = m.G1
	if cv == 0 {
		goto u
	}
	aw = C
	U = G
	D = E
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	ay = aw
	az = F
x:
	cy = m.G1
	bc = 0
	if base.B2i32(cy == bc)|base.B2i32(e == bc) != 0 {
		goto y
	}
z:
	cA = m.G1
	if cA == 0 {
		goto A
	}
	bd = ay
	V = az
B:
	cB = m.G1
	if cB == 0 {
		goto C
	}
	f = bd
	aA = U
D:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
	g = D
F:
	c9 = m.G1
	if c9 == 0 {
		goto G
	}
	z = aA
	Y = V
H:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	r = Y
J:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	t = q
L:
	ej = m.G1
	ek = m.G1
	if ek != 0 {
		goto M
	}
	bL = base.B2i32(d&1 == 0)
N:
	if ej|bL != 0 {
		goto O
	}
	ag = d >> 1
P:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
	K = ag
R:
	e4 = m.G1
	if e4 == 0 {
		goto S
	}
	B = z
T:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
V:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 7) != 0 {
		goto W
	}
	w = K
X:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(e == 8) != 0 {
		goto Y
	}
Z:
	fN = m.G1
	if fN == 0 {
		goto aa
	}
	aq = f
ab:
	fO = m.G1
	if fO == 0 {
		goto ac
	}
ad:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(e == 9) != 0 {
		goto ae
	}
b:
	fR = m.G1
	if fR == 0 {
		goto af
	}
	N = aq
	O = w
	P = B
	Q = g
	R = r
	S = t
c:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(e == 10) != 0 {
		goto ag
	}
ah:
	fU = m.G1
	if fU == 0 {
		goto ai
	}
	aY = N
	aZ = O
	a0 = P
	a1 = Q
	a2 = R
	a3 = S
aj:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 11) != 0 {
		goto ak
	}
	a5 = c
al:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(e == 12) != 0 {
		goto am
	}
an:
	gv = m.G1
	if gv == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 36
	cd = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	cf = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(s)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = ce
	at = cm
	d = cf
	a6 = cg
	E = ch
	F = ci
	a7 = cj
	q = ck
	au = cl
	goto p
a:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = p
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = au
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 36
	m.StepsLeft = b
	return 0
q:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	e = ct
	goto r
s:
	a8 = m.G0
	av = a8 - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = at
	C = base.B2i32(c == 0)
	G = a8
	T = av
	goto t
u:
	if C != 0 {
		N = C
		O = d
		P = G
		Q = E
		R = F
		S = q
		goto c
	}
	if c&3 != 0 {
		N = C
		O = d
		P = G
		Q = E
		R = F
		S = q
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if cw&31 != 12 {
		N = C
		O = d
		P = G
		Q = E
		R = F
		S = q
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ba = a9 & -2
	aw = ba
	U = ba
	D = a9
	goto v
w:
	H = aw
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = base.B2i32(H == 17925172)
	if H == 17925172 {
		bd = H
		V = bb
		goto B
	}
	ax = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if ax != 0 {
		H = ax
		goto ap
	}
	ay = ax
	az = bb
	goto x
y:
	m.StepsLeft = b - 1
	Fn4019(m, U, 17925172)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		h = c
		i = ay
		j = d
		k = U
		l = D
		n = az
		o = q
		p = 0
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	be = c + 20
	if D&1 == 0 {
		goto aq
	}
	W = be
ar:
	bf = *(*int32)(unsafe.Add(a, uint32(W)))
	bg = base.B2i32(bf == 0)
	if bf == 0 {
		aY = W
		aZ = d
		a0 = bg
		a1 = D
		a2 = V
		a3 = q
		goto aj
	}
	f = W
	aA = bg
	goto D
aq:
	cC = *(*int32)(unsafe.Add(a, uint32(be)))
	W = cC
	goto ar
E:
	bh = 0
	cE = m.G1
	if cE == 2 {
		goto as
	}
	bi = bh
at:
	cL = m.G1
	if cL == 2 {
		goto au
	}
	bj = bh
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	X = bi
ax:
	cU = m.G1
	bk = 0
	if base.B2i32(cU == bk)|base.B2i32(bj == bk) != 0 {
		goto ay
	}
	bm = X
az:
	cX = m.G1
	if cX == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bp = 1
	c8 = m.G1
	if c8 == bp {
		h = c
		i = f
		j = d
		k = aA
		l = D
		n = V
		o = q
		p = bp
		goto a
	}
	g = bo
	goto F
as:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	bi = cK
	goto at
aB:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bl
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + bn
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = X
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + bn
	bo = 0
	goto e
au:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	bj = cR
	goto av
aw:
	cT = *(*int32)(unsafe.Add(a, _consts[23]))
	X = cT
	goto ax
ay:
	bl = 0
	m.StepsLeft = b - 1
	cV = Fn6416(m, X, bl)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto aB
	}
	bm = cV
	goto az
aA:
	bo = bm
	goto e
G:
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	z = da
	Y = T + 12
	goto H
I:
	aB = 0
	dc = m.G1
	if dc == 2 {
		goto aC
	}
	Z = Y
	bq = aB
	br = aB
aD:
	dk = m.G1
	if dk == 2 {
		goto aE
	}
	bs = aB
aF:
	dr = m.G1
	if dr == 0 {
		goto aG
	}
	aa = bq
	A = br
aH:
	ds = m.G1
	if ds == 0 {
		goto aI
	}
	aF = aa
aJ:
	dt = m.G1
	bv = 0
	if base.B2i32(dt == bv)|base.B2i32(bs == bv) != 0 {
		goto aK
	}
	ab = A
aL:
	dw = m.G1
	if dw == 0 {
		goto aM
	}
	bw = aF
aN:
	bx = bw
	by = ab
aO:
	dy = m.G1
	if dy == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dJ = m.G1
	if dJ == 1 {
		h = c
		i = f
		j = d
		k = z
		l = g
		n = Y
		o = q
		p = 2
		goto a
	}
	r = bB
	goto J
aC:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(aC)))
	di = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	Z = dh
	bq = dj
	br = di
	goto aD
aQ:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = Z
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aF
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	bB = 0
	goto f
aE:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bs = dq
	goto aF
aG:
	bt = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = base.B2i32(bt == 0)
	A = bt
	goto aH
aI:
	if aa != 0 {
		aE = aa
		goto g
	}
	bu = A & 3
	if bu != 0 {
		aE = bu
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD&31 == 5 {
		bx = aD
		by = A
		goto aO
	}
	aE = aD
g:
	aF = aE
	goto aJ
aK:
	m.StepsLeft = b - 1
	du = Fn6094(m, A, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aQ
	}
	ab = du
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab
	dx = *(*int32)(unsafe.Add(a, uint32(ab)))
	bw = dx
	goto aN
aP:
	bz = by + 16
	if bx&8192 != 0 {
		goto aR
	}
	bA = bz
aS:
	bB = bA
	goto f
aR:
	dz = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = dz
	goto aS
K:
	aH = 0
	dL = m.G1
	if dL == 2 {
		goto aT
	}
	ac = g
	bC = aH
	bD = aH
aU:
	dT = m.G1
	if dT == 2 {
		goto aV
	}
	bE = aH
aW:
	d0 = m.G1
	if d0 == 0 {
		goto aX
	}
	ad = ac
	ae = bC
	af = bD
aY:
	d4 = m.G1
	bI = 0
	if base.B2i32(d4 == bI)|base.B2i32(bE == bI) != 0 {
		goto aZ
	}
	I = ad
a0:
	d7 = m.G1
	if d7 == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ei = m.G1
	if ei == 1 {
		h = c
		i = f
		j = d
		k = z
		l = g
		n = r
		o = q
		p = 3
		goto a
	}
	t = bK
	goto L
aT:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 12
	dP = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	dR = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	ac = dQ
	bC = dS
	bD = dR
	goto aU
a2:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ad
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = ae
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 12
	bK = 0
	goto h
aV:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bE = dZ
	goto aW
aX:
	d1 = m.G0
	bF = 16
	aJ = d1 - bF
	m.G0 = aJ
	bG = ac + 20
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+bF))))
	if d2&1 == 0 {
		goto a3
	}
	bH = bG
a4:
	ad = aJ + 12
	ae = aJ
	af = bH
	goto aY
a3:
	d3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = d3
	goto a4
aZ:
	m.StepsLeft = b - 1
	d5 = Fn6424(m, af, ad)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto a2
	}
	I = d5
	goto a0
a1:
	bJ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if d8&2 != 0 {
		goto a5
	}
	if bJ != -1 {
		aK = I
		goto i
	}
a6:
	aK = I ^ -1
i:
	m.G0 = ae + 16
	bK = aK
	goto h
a5:
	if I != bJ {
		goto a6
	}
	aK = I
	goto i
M:
	bL = au
	goto N
O:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 4) != 0 {
		goto a7
	}
	bM = d
a8:
	ag = bM
	goto P
a7:
	m.StepsLeft = b - 1
	em = Fn5901(m, d)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		h = c
		i = f
		j = d
		k = z
		l = g
		n = r
		o = t
		p = 4
		goto a
	}
	bM = em
	goto a8
Q:
	ah = 0
	ep = m.G1
	if ep == 2 {
		goto a9
	}
	J = z
	aM = r
	aN = t
	aO = ag
	aP = g
	aQ = 1103
	aR = ah
	ai = ah
	bN = ah
ba:
	eD = m.G1
	if eD != 0 {
		goto bb
	}
	aj = 0
bc:
	eE = m.G1
	if eE == 2 {
		goto bd
	}
	aS = ah
be:
	eL = m.G1
	bO = 0
	if base.B2i32(eL == bO)|base.B2i32(aS == bO) != 0 {
		goto bf
	}
	al = ai
bg:
	eO = m.G1
	if eO|al == 0 {
		goto bh
	}
bi:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(aS == 1) != 0 {
		goto bj
	}
	bQ = aj
bk:
	bR = bQ
bl:
	eT = m.G1
	if eT == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e3 = m.G1
	if e3 == 1 {
		h = c
		i = f
		j = ag
		k = z
		l = g
		n = r
		o = t
		p = 5
		goto a
	}
	K = bU
	goto R
a9:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 36
	et = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(u)))
	ev = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(u)+24))
	eA = *(*int32)(unsafe.Add(a, uint32(u)+28))
	eB = *(*int32)(unsafe.Add(a, uint32(u)+32))
	eC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	J = eu
	aM = eC
	aN = ev
	aO = ew
	aP = ex
	aQ = ey
	aR = ez
	ai = eA
	bN = eB
	goto ba
k:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = bT
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = bS
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = aj
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 36
	bU = 0
	goto j
bb:
	aj = bN
	goto bc
bd:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aS = eK
	goto be
bf:
	ak = 0
	m.StepsLeft = b - 1
	eM = Fn1894(m, J, aM, aN, aO, aP, aQ, aR, ai, ak, ak, ak)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		bS = ai
		bT = ak
		goto k
	}
	al = eM
	goto bg
bh:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(J)+83)))
	if eP == 0 {
		bR = aj
		goto bl
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	eR = Fn1724(m, J, al)
	a = m.M
	b = m.StepsLeft
	bP = 1
	eS = m.G1
	if eS == bP {
		bS = al
		bT = bP
		goto k
	}
	bQ = eR
	goto bk
bm:
	bU = bR
	goto j
S:
	e5 = *(*int32)(unsafe.Add(a, uint32(f)))
	B = e5
	goto T
U:
	m.StepsLeft = b - 1
	Fn1556(m, B, K)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		h = c
		i = f
		j = K
		k = B
		l = g
		n = r
		o = t
		p = 6
		goto a
	}
	goto V
W:
	aT = 0
	e9 = m.G1
	if e9 == 2 {
		goto bn
	}
	an = c
	L = 16805906
	bV = aT
	bW = aT
bo:
	fi = m.G1
	if fi == 2 {
		goto bp
	}
	aU = aT
bq:
	fp = m.G1
	if fp == 0 {
		goto br
	}
	aV = bV
	aW = bW
bs:
	fs = m.G1
	bX = 0
	if base.B2i32(fs == bX)|base.B2i32(aU == bX) != 0 {
		goto bt
	}
	ao = L
bu:
	fv = m.G1
	if fv|ao == 0 {
		goto bv
	}
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(aU == 1) != 0 {
		goto bw
	}
	bZ = an
bx:
	fz = m.G1
	if fz == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fJ = m.G1
	if fJ == 1 {
		h = c
		i = f
		j = K
		k = B
		l = g
		n = r
		o = t
		p = 7
		goto a
	}
	w = aX
	goto X
bn:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 16
	fd = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(am)))
	ff = *(*int32)(unsafe.Add(a, uint32(am)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(am)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = fe
	L = fh
	bV = ff
	bW = fg
	goto bo
l:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = b1
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aW
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 16
	aX = 0
	goto d
bp:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	aU = fo
	goto bq
br:
	m.StepsLeft = b - 1
	fq = Fn9840(m, L)
	a = m.M
	b = m.StepsLeft
	fr = *(*int32)(unsafe.Add(a, _consts[24]))
	aV = fr
	aW = fq
	goto bs
bt:
	m.StepsLeft = b - 1
	ft = Fn7960(m, L, aW, aV)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		b0 = L
		b1 = 0
		goto l
	}
	ao = ft
	goto bu
bv:
	aX = 2
	goto d
bw:
	m.StepsLeft = b - 1
	fx = Fn8485(m, an, ao, 2)
	a = m.M
	b = m.StepsLeft
	bY = 1
	fy = m.G1
	if fy == bY {
		b0 = ao
		b1 = bY
		goto l
	}
	bZ = fx
	goto bx
by:
	aX = bZ
	goto d
Y:
	m.StepsLeft = b - 1
	fL = Fn3077(m, w, g)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		h = c
		i = f
		j = w
		k = B
		l = g
		n = r
		o = t
		p = 8
		goto a
	}
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	aq = base.B2i32(w == 0)
	goto ab
ac:
	if aq != 0 {
		goto b
	}
	if w&3 != 0 {
		goto b
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4467(m, c, w)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		h = c
		i = aq
		j = w
		k = B
		l = g
		n = r
		o = t
		p = 9
		goto a
	}
	goto b
af:
	m.G0 = T + 16
	m.StepsLeft = b
	return c
ag:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16873807)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		h = c
		i = N
		j = O
		k = P
		l = Q
		n = R
		o = S
		p = 10
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	fW = m.G1
	if fW == 2 {
		goto bz
	}
	ar = 16839278
bA:
	f3 = m.G1
	if f3 == 2 {
		goto bB
	}
	a4 = 0
bC:
	ga = m.G1
	b2 = 0
	if base.B2i32(ga == b2)|base.B2i32(a4 == b2) != 0 {
		goto bD
	}
	as = ar
bE:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(a4 == 1) != 0 {
		goto bF
	}
	b4 = as
bG:
	gg = m.G1
	if gg == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gs = m.G1
	if gs == 1 {
		h = c
		i = aY
		j = aZ
		k = a0
		l = a1
		n = a2
		o = a3
		p = 11
		goto a
	}
	a5 = b8
	goto al
bz:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	ar = f2
	goto bA
n:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = b6
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	b7 = 4
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + b7
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = b5
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + b7
	b8 = 0
	goto m
bB:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	a4 = f9
	goto bC
bD:
	m.StepsLeft = b - 1
	gb = Fn7547(m, ar)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		b5 = ar
		b6 = 0
		goto n
	}
	as = gb
	goto bE
bF:
	m.StepsLeft = b - 1
	ge = Fn8435(m, as)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	gf = m.G1
	if gf == b3 {
		b5 = as
		b6 = b3
		goto n
	}
	b4 = ge
	goto bG
bH:
	b8 = b4
	goto m
am:
	m.StepsLeft = b - 1
	Fn3993(m, a5, 16873695, 0)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		h = a5
		i = aY
		j = aZ
		k = a0
		l = a1
		n = a2
		o = a3
		p = 12
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1624(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cx, cy, cz, cA, cB, f, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var c, a8, a9, av, ba, aw, z, ax, A, cL, cM, cN, cO, cP, cQ, cR int32
	var g, cS, cT, bb, bc, B, P, h, cU, bd, be, cV, bf, ay, cW, cX int32
	var cY, cZ, c0, az, c1, c2, c3, C, bg, bh, c4, c5, c6, c7, c8, c9 int32
	var da, bi, db, bj, dc, Q, R, dd, bk, aA, de, df, w, dg, aB, bl int32
	var dh, bm, bn, di, dj, dk, dl, dm, dn, aC, do, dp, dq, bo, dr, bp int32
	var bq, i, ds, br, bs, D, S, T, U, dt, bt, du, V, dv, dw, dx int32
	var dy, dz, W, dA, dB, dC, dD, X, aD, aE, aF, dE, dF, dG, dH, dI int32
	var dJ, dK, aG, dL, dM, Y, dN, bu, bv, dO, dP, E, dQ, dR, dS, dT int32
	var aH, aI, aJ, dU, dV, bw, dW, bx, dX, by, bz, bA, bB, bC, dY, dZ int32
	var d0, d1, d2, d3, Z, d4, d5, d6, bD, bE, d7, bF, k, d8, bG, aa int32
	var ab, d9, bH, ea, ac, eb, ec, ed, ee, ef, ad, eg, eh, ei, ej, ae int32
	var aK, aL, aM, ek, el, em, en, eo, ep, eq, aN, er, es, af, et, bI int32
	var bJ, eu, ev, F, ew, ex, ey, ez, aO, aP, aQ, eA, eB, bK, eC, bL int32
	var eD, bM, bN, bO, bP, bQ, eE, eF, eG, eH, eI, eJ, ag, eK, eL, eM int32
	var bR, eN, bS, x, eO, bT, bU, G, ah, ai, l, eP, bV, eQ, aj, eR int32
	var eS, eT, eU, eV, ak, eW, eX, eY, eZ, al, aR, aS, aT, e0, e1, e2 int32
	var e3, e4, e5, e6, aU, e7, e8, am, e9, bW, bX, fa, fb, H, fc, fd int32
	var fe, ff, aV, aW, aX, fg, fh, bY, fi, bZ, fj, b0, b1, b2, b3, b4 int32
	var fk, fl, fm, fn, fo, fp, an, fq, fr, fs, b5, ft, b6, y, fu, fv int32
	var b7, ao, b8, b9, fw, ap, fx, fy, fz, fA, fB, aq, fC, fD, fE, fF int32
	var ar, aY, aZ, a0, fG, fH, fI, fJ, fK, fL, fM, a1, fN, fO, as, fP int32
	var ca, cb, fQ, fR, I, fS, fT, fU, fV, a2, a3, a4, fW, fX, cc, fY int32
	var cd, fZ, ce, cf, cg, ch, ci, f0, f1, f2, f3, f4, f5, at, f6, f7 int32
	var f8, cj, f9, ck, J, ga, gb, gc, K, L, gd, cl, ge, gf, gg, a5 int32
	var gh, au, gi, gj, gk, gl, d, gm, N, gn, gp, a6, cm, cn, co, cp int32
	var cq, gq, gr, gs, gt, cr, a7, cs, gu, O, gv, ct, cu, cv, cw, gw int32
	var n, o, p, q, r, s, t, u, v, gx, gy, gz, gA, gB, gC, j int32
	var gD, gE, gF int32
	e = 0
	cx = m.G1
	if cx == 2 {
		goto m
	}
	c = l0
	a8 = e
	a9 = e
	av = e
	ba = e
	aw = e
	z = e
	ax = e
	A = e
n:
	cL = m.G1
	if cL == 2 {
		goto o
	}
	g = e
p:
	cS = m.G1
	if cS == 0 {
		goto q
	}
	B = a8
	P = a9
	h = ba
r:
	cU = m.G1
	if cU|P == 0 {
		goto s
	}
	cV = m.G1
	bf = 0
	if base.B2i32(cV == bf)|base.B2i32(g == bf) != 0 {
		goto t
	}
	bp = ax
u:
	bq = B
	i = bp
v:
	ds = m.G1
	if ds == 0 {
		goto w
	}
	D = bq
	S = P
	T = av
	U = aw
x:
	dt = m.G1
	if T != 0 {
		goto y
	}
	bt = 1
z:
	if bt != 0 {
		goto A
	}
	k = U
B:
	d8 = m.G1
	if d8 == 0 {
		goto C
	}
	aa = S
	ab = T
D:
	d9 = m.G1
	if ab != 0 {
		goto E
	}
	bH = 1
F:
	if bH != 0 {
		goto G
	}
	x = D
H:
	eO = m.G1
	if eO == 0 {
		goto I
	}
	G = aa
	ah = ab
	ai = z
	l = A
J:
	eP = m.G1
	bV = 0
	if l&base.B2i32(eP == bV) == bV {
		goto K
	}
	y = ai
L:
	fu = m.G1
	fv = m.G1
	if fv != 0 {
		goto M
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ao = b7
	b8 = base.B2i32(b7 == 0)
N:
	if b8 != 0 {
		goto O
	}
	b9 = 1
P:
	if b9 != 0 {
		goto Q
	}
	J = G
R:
	ga = m.G1
	if ga == 0 {
		goto S
	}
	K = c
	L = ao
T:
	gd = m.G1
	if K != 0 {
		goto U
	}
	cl = 1
V:
	if cl != 0 {
		goto W
	}
	au = K
X:
	gi = m.G1
	if gi == 0 {
		goto Y
	}
Z:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
	d = au
ab:
	gm = m.G1
	if gm != 0 {
		goto ac
	}
	N = base.B2i32(d == 0)
ad:
	gn = m.G1
	if gn != 0 {
		goto ae
	}
	if N != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	gp = *(*int32)(unsafe.Add(a, uint32(d)))
	cn = N
	co = gp & 31
af:
	if co != 21 {
		O = d
		goto c
	}
	cp = cn
	cq = base.B2i32(d&1 == 0)
ag:
	gq = m.G1
	if cq|gq != 0 {
		goto ah
	}
	a7 = d >> 1
ai:
	cs = 1
	gu = m.G1
	if gu == 0 {
		cw = a7<<(uint(cs)%32) | cs
		goto aj
	}
	O = a7
c:
	gv = m.G1
	if gv != 0 {
		goto ak
	}
	if O != 0 {
		goto al
	}
	ct = 3
am:
	if O == 6 {
		goto an
	}
	cu = ct
ao:
	cv = cu
ap:
	cw = cv
aj:
	gw = m.G1
	if gw == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 36
	cB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = cC
	a8 = cK
	a9 = cD
	av = cE
	ba = cF
	aw = cH
	z = cI
	ax = cG
	A = cJ
	goto n
a:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = v
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = u
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 36
	m.StepsLeft = b
	return 0
o:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	g = cR
	goto p
q:
	cT = m.G0
	bb = cT - 32
	m.G0 = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = bc
	P = base.B2i32(bc+1073741824 < 0)
	h = bb
	goto r
s:
	bd = 1
	be = B << (uint(bd) % 32)
	bq = be
	i = be | bd
	goto v
t:
	ay = 0
	cW = m.G1
	if cW == 2 {
		goto ar
	}
	C = B
	bg = ay
	bh = ay
as:
	c4 = m.G1
	if c4 == 2 {
		goto at
	}
	bi = ay
au:
	db = m.G1
	if db == 0 {
		goto av
	}
	Q = bg
	R = bh
aw:
	dd = m.G1
	bk = 0
	if base.B2i32(dd == bk)|base.B2i32(bi == bk) != 0 {
		goto ax
	}
	w = Q
ay:
	dg = m.G1
	if dg == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dr = m.G1
	if dr == 1 {
		n = c
		o = B
		p = P
		q = av
		r = aw
		s = z
		t = ax
		u = A
		v = 0
		goto a
	}
	bp = bo
	goto u
ar:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 12
	c0 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(az)))
	c2 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	C = c1
	bg = c2
	bh = c3
	goto as
aA:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = C
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = R
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	bo = 0
	goto d
at:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bi = da
	goto au
av:
	bj = C >> 31
	dc = *(*int32)(unsafe.Add(a, _consts[13]))
	Q = dc
	R = bj ^ C - bj
	goto aw
ax:
	aA = 1
	m.StepsLeft = b - 1
	de = Fn3252(m, Q, aA, aA)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == aA {
		goto aA
	}
	w = de
	goto ay
az:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if aB&16384 != 0 {
		goto aB
	}
	dh = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = R
	bm = aB
	bn = 1
aC:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = bn
	if C < 0 {
		goto aD
	}
aE:
	bo = w
	goto d
aB:
	bl = aB&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(w))) = bl
	bm = bl
	bn = R
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(w))) = bm & -8193
	goto aE
w:
	br = 2
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = br
	S = bs
	T = base.B2i32(bs == 0)
	U = br
	goto x
y:
	bt = dt
	goto z
A:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 1) != 0 {
		goto aF
	}
	bF = U
aG:
	k = bF
	goto B
aF:
	V = 0
	dv = m.G1
	if dv == 2 {
		goto aH
	}
	X = S
	aD = V
	aE = V
	aF = V
aI:
	dE = m.G1
	if dE == 2 {
		goto aJ
	}
	aG = V
aK:
	dL = m.G1
	if dL == 0 {
		goto aL
	}
	Y = X
aM:
	dN = m.G1
	bu = 0
	if base.B2i32(dN == bu)|base.B2i32(aG == bu) != 0 {
		goto aN
	}
aO:
	dP = m.G1
	if dP == 0 {
		goto aP
	}
	E = Y
aQ:
	dQ = m.G1
	if dQ == 0 {
		goto aR
	}
	aH = aD
	aI = aE
	aJ = aF
aS:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(aG == 1) != 0 {
		goto aT
	}
	bx = E
aU:
	dX = m.G1
	if dX == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bE = 1
	d7 = m.G1
	if d7 == bE {
		n = c
		o = D
		p = S
		q = T
		r = U
		s = z
		t = i
		u = A
		v = bE
		goto a
	}
	bF = bD
	goto aG
aH:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 16
	dz = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(W)))
	dB = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = dA
	aD = dD
	aE = dB
	aF = dC
	goto aI
f:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bC
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = by
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bz
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 16
	bD = 0
	goto e
aJ:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aG = dK
	goto aK
aL:
	if X != 0 {
		E = X
		goto aQ
	}
	dM = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = dM
	goto aM
aN:
	bv = 0
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16845420, bv)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		by = Y
		bz = aD
		bA = aE
		bB = aF
		bC = bv
		goto f
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	dR = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	dS = Fn9840(m, E)
	a = m.M
	b = m.StepsLeft
	dT = *(*int32)(unsafe.Add(a, _consts[26]))
	aH = dS
	aI = dT
	aJ = dR
	goto aS
aT:
	m.StepsLeft = b - 1
	dV = Fn7527(m, aJ, E, aH, aI)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dW = m.G1
	if dW == bw {
		by = E
		bz = aH
		bA = aI
		bB = aJ
		bC = bw
		goto f
	}
	bx = dV
	goto aU
aV:
	bD = bx
	goto e
C:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = bG
	ab = base.B2i32(bG == 0)
	goto D
E:
	bH = d9
	goto F
G:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(g == 2) != 0 {
		goto aW
	}
	bS = D
aX:
	x = bS
	goto H
aW:
	ac = 0
	eb = m.G1
	if eb == 2 {
		goto aY
	}
	ae = aa
	aK = ac
	aL = ac
	aM = ac
aZ:
	ek = m.G1
	if ek == 2 {
		goto a0
	}
	aN = ac
a1:
	er = m.G1
	if er == 0 {
		goto a2
	}
	af = ae
a3:
	et = m.G1
	bI = 0
	if base.B2i32(et == bI)|base.B2i32(aN == bI) != 0 {
		goto a4
	}
a5:
	ev = m.G1
	if ev == 0 {
		goto a6
	}
	F = af
a7:
	ew = m.G1
	if ew == 0 {
		goto a8
	}
	aO = aK
	aP = aL
	aQ = aM
a9:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aN == 1) != 0 {
		goto ba
	}
	bL = F
bb:
	eD = m.G1
	if eD == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eN = m.G1
	if eN == 1 {
		n = c
		o = D
		p = aa
		q = ab
		r = k
		s = z
		t = i
		u = A
		v = 2
		goto a
	}
	bS = bR
	goto aX
aY:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 16
	ef = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(ad)))
	eh = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = eg
	aK = ej
	aL = eh
	aM = ei
	goto aZ
h:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = bQ
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bM
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bN
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 16
	bR = 0
	goto g
a0:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	aN = eq
	goto a1
a2:
	if ae != 0 {
		F = ae
		goto a7
	}
	es = *(*int32)(unsafe.Add(a, _consts[8]))
	af = es
	goto a3
a4:
	bJ = 0
	m.StepsLeft = b - 1
	Fn3993(m, af, 16845420, bJ)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		bM = af
		bN = aK
		bO = aL
		bP = aM
		bQ = bJ
		goto h
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	ex = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	ey = Fn9840(m, F)
	a = m.M
	b = m.StepsLeft
	ez = *(*int32)(unsafe.Add(a, _consts[26]))
	aO = ey
	aP = ez
	aQ = ex
	goto a9
ba:
	m.StepsLeft = b - 1
	eB = Fn7527(m, aQ, F, aO, aP)
	a = m.M
	b = m.StepsLeft
	bK = 1
	eC = m.G1
	if eC == bK {
		bM = F
		bN = aO
		bO = aP
		bP = aQ
		bQ = bK
		goto h
	}
	bL = eB
	goto bb
bc:
	bR = bL
	goto g
I:
	bT = 2
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = bT
	ah = bU
	ai = bT
	l = base.B2i32(bU == 0)
	goto J
K:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(g == 3) != 0 {
		goto bd
	}
	b6 = ai
be:
	y = b6
	goto L
bd:
	aj = 0
	eR = m.G1
	if eR == 2 {
		goto bf
	}
	al = ah
	aR = aj
	aS = aj
	aT = aj
bg:
	e0 = m.G1
	if e0 == 2 {
		goto bh
	}
	aU = aj
bi:
	e7 = m.G1
	if e7 == 0 {
		goto bj
	}
	am = al
bk:
	e9 = m.G1
	bW = 0
	if base.B2i32(e9 == bW)|base.B2i32(aU == bW) != 0 {
		goto bl
	}
bm:
	fb = m.G1
	if fb == 0 {
		goto bn
	}
	H = am
bo:
	fc = m.G1
	if fc == 0 {
		goto bp
	}
	aV = aR
	aW = aS
	aX = aT
bq:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(aU == 1) != 0 {
		goto br
	}
	bZ = H
bs:
	fj = m.G1
	if fj == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ft = m.G1
	if ft == 1 {
		n = c
		o = x
		p = G
		q = ah
		r = k
		s = ai
		t = i
		u = l
		v = 3
		goto a
	}
	b6 = b5
	goto be
bf:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 16
	eV = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(ak)))
	eX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = eW
	aR = eZ
	aS = eX
	aT = eY
	goto bg
j:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = b4
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(an))) = b0
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = b1
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 16
	b5 = 0
	goto i
bh:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	aU = e6
	goto bi
bj:
	if al != 0 {
		H = al
		goto bo
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[8]))
	am = e8
	goto bk
bl:
	bX = 0
	m.StepsLeft = b - 1
	Fn3993(m, am, 16845420, bX)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		b0 = am
		b1 = aR
		b2 = aS
		b3 = aT
		b4 = bX
		goto j
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	fd = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	fe = Fn9840(m, H)
	a = m.M
	b = m.StepsLeft
	ff = *(*int32)(unsafe.Add(a, _consts[26]))
	aV = fe
	aW = ff
	aX = fd
	goto bq
br:
	m.StepsLeft = b - 1
	fh = Fn7527(m, aX, H, aV, aW)
	a = m.M
	b = m.StepsLeft
	bY = 1
	fi = m.G1
	if fi == bY {
		b0 = H
		b1 = aV
		b2 = aW
		b3 = aX
		b4 = bY
		goto j
	}
	bZ = fh
	goto bs
bt:
	b5 = bZ
	goto i
M:
	ao = ah
	b8 = l
	goto N
O:
	b9 = fu
	goto P
Q:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(g == 4) != 0 {
		goto bu
	}
	ck = G
bv:
	J = ck
	goto R
bu:
	ap = 0
	fx = m.G1
	if fx == 2 {
		goto bw
	}
	ar = ao
	aY = ap
	aZ = ap
	a0 = ap
bx:
	fG = m.G1
	if fG == 2 {
		goto by
	}
	a1 = ap
bz:
	fN = m.G1
	if fN == 0 {
		goto bA
	}
	as = ar
bB:
	fP = m.G1
	ca = 0
	if base.B2i32(fP == ca)|base.B2i32(a1 == ca) != 0 {
		goto bC
	}
bD:
	fR = m.G1
	if fR == 0 {
		goto bE
	}
	I = as
bF:
	fS = m.G1
	if fS == 0 {
		goto bG
	}
	a2 = aY
	a3 = aZ
	a4 = a0
bH:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(a1 == 1) != 0 {
		goto bI
	}
	cd = I
bJ:
	fZ = m.G1
	if fZ == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f9 = m.G1
	if f9 == 1 {
		n = c
		o = x
		p = G
		q = ao
		r = k
		s = y
		t = i
		u = l
		v = 4
		goto a
	}
	ck = cj
	goto bv
bw:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 16
	fB = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(aq)))
	fD = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = fC
	aY = fF
	aZ = fD
	a0 = fE
	goto bx
l:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = ci
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(at))) = ce
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cf
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 16
	cj = 0
	goto k
by:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	a1 = fM
	goto bz
bA:
	if ar != 0 {
		I = ar
		goto bF
	}
	fO = *(*int32)(unsafe.Add(a, _consts[8]))
	as = fO
	goto bB
bC:
	cb = 0
	m.StepsLeft = b - 1
	Fn3993(m, as, 16845420, cb)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		ce = as
		cf = aY
		cg = aZ
		ch = a0
		ci = cb
		goto l
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	fT = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	fU = Fn9840(m, I)
	a = m.M
	b = m.StepsLeft
	fV = *(*int32)(unsafe.Add(a, _consts[26]))
	a2 = fU
	a3 = fV
	a4 = fT
	goto bH
bI:
	m.StepsLeft = b - 1
	fX = Fn7527(m, a4, I, a2, a3)
	a = m.M
	b = m.StepsLeft
	cc = 1
	fY = m.G1
	if fY == cc {
		ce = I
		cf = a2
		cg = a3
		ch = a4
		ci = cc
		goto l
	}
	cd = fX
	goto bJ
bK:
	cj = cd
	goto k
S:
	gb = *(*int32)(unsafe.Add(a, uint32(c)))
	gc = *(*int32)(unsafe.Add(a, _consts[27]))
	K = gc
	L = gb
	goto T
U:
	cl = gd
	goto V
W:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(g == 5) != 0 {
		goto bL
	}
	a5 = K
bM:
	gh = m.G1
	if gh == 0 {
		goto bN
	}
bO:
	au = a5
	goto X
bL:
	m.StepsLeft = b - 1
	gf = Fn7939(m, 16849772, 4)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		n = K
		o = x
		p = J
		q = L
		r = k
		s = y
		t = i
		u = l
		v = 5
		goto a
	}
	a5 = gf
	goto bM
bN:
	*(*int32)(unsafe.Add(a, _consts[27])) = a5
	goto bO
Y:
	*(*int32)(unsafe.Add(a, uint32(h+16))) = J
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	goto Z
aa:
	m.StepsLeft = b - 1
	gk = Fn8625(m, L, au, 5, h)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		n = au
		o = x
		p = J
		q = L
		r = k
		s = y
		t = i
		u = l
		v = 6
		goto a
	}
	d = gk
	goto ab
ac:
	N = x
	goto ad
ae:
	cp = N
	cq = N
	goto ag
b:
	a6 = base.I32_rotl(d, int32(31))
	if int32(1)<<(uint(a6)%32)&43 != 0 {
		goto bP
	}
	cm = 0
bQ:
	if cm != 0 {
		O = d
		goto c
	}
	cn = a6
	co = d&1 | 20
	goto af
bP:
	cm = base.B2i32(uint32(a6) <= 5)
	goto bQ
ah:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(g == 7) != 0 {
		goto bR
	}
	cr = d
bS:
	a7 = cr
	goto ai
bR:
	m.StepsLeft = b - 1
	gs = Fn5901(m, d)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		n = d
		o = cp
		p = J
		q = L
		r = k
		s = y
		t = i
		u = l
		v = 7
		goto a
	}
	cr = gs
	goto bS
ak:
	cv = O
	goto ap
al:
	ct = 5
	goto am
an:
	cu = 1
	goto ao
aq:
	m.G0 = h + 32
	m.StepsLeft = b
	return cw
}
func Fn1672(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aq, ar, as, at, au, s, av, aw, ax, ay, az, x, P, t, p int32
	var u, aA, aB, aC, aD, aE, aF, aG, e, aH, Z, aI, aa, aJ, aK, Q int32
	var aL, c, aM, A, aN, aO, B, aP, aQ, C, aR, aS, ab, aT, R, aU int32
	var aV, ac, aW, aX, ad, ae, af, ag, S, aY, aZ, D, a0, a1, a2, ah int32
	var ai, a3, T, E, a4, a5, F, a6, a7, a8, f, a9, ba, q, G, bb int32
	var bc, bd, r, be, bf, H, bg, bh, aj, bi, I, y, bj, bk, bl, g int32
	var bm, bn, bo, J, U, bp, bq, br, V, bs, bt, bu, W, bv, X, ak int32
	var Y, al, bw, bx, K, by, bz, bA, am, L, bB, h, i, j, k, l int32
	var n, bC, bD, bE, bF, bG, bH, v, bI, bJ, bK int32
	var bL, d, an, bM, z, ao, N, O, ap, o int64
	_, _, _ = aV, aW, bt
	w = 0
	aq = m.G1
	if aq == 2 {
		goto d
	}
	x = l0
	d = l1
	P = w
	t = w
	p = w
	u = w
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	e = w
g:
	aH = m.G1
	if x != 0 {
		goto h
	}
	Z = 1
i:
	if Z != 0 {
		goto j
	}
	c = x
k:
	aM = m.G1
	if aM != 0 {
		goto l
	}
	A = base.B2i32(d != 0)
m:
	aN = m.G1
	if aN == 0 {
		goto n
	}
	B = A
o:
	aP = m.G1
	if aP == 0 {
		goto p
	}
	C = B
q:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	R = C
s:
	aU = m.G1
	if aU == 0 {
		goto t
	}
	ae = R
	af = t
u:
	ag = ae
	S = af
v:
	aY = m.G1
	if aY == 0 {
		goto w
	}
	D = ag
x:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	a2 = m.G1
	if a2 == 0 {
		goto A
	}
	ah = D
	ai = S
B:
	a3 = m.G1
	if a3 == 0 {
		goto C
	}
	T = ah
	E = ai
D:
	a4 = m.G1
	if a4 == 0 {
		goto E
	}
	F = T
F:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	f = u
H:
	a9 = m.G1
	if a9 == 0 {
		goto I
	}
	q = F
	G = E
J:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	r = G
L:
	be = m.G1
	if be == 0 {
		goto M
	}
	H = p
N:
	bg = m.G1
	if bg == 0 {
		goto O
	}
	O = d
	I = q
	y = H
P:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
	g = c
R:
	bm = m.G1
	if bm == 0 {
		goto S
	}
	J = I
	U = r
T:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
	V = J
V:
	bs = m.G1
	if bs == 0 {
		goto W
	}
	X = g
	ap = O
	ak = V
	Y = U
	al = y
X:
	bw = m.G1
	if bw == 0 {
		goto Y
	}
	K = ak
Z:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
	am = K
ab:
	L = am
b:
	bB = m.G1
	if bB == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 28
	au = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+20))
	az = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bL = *(*int64)(unsafe.Add(a, uint32(s)+4))
	x = av
	d = bL
	P = aw
	t = ax
	p = ay
	u = az
	goto e
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = n
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = l
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 28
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
	e = aG
	goto g
h:
	Z = aH
	goto i
j:
	aI = m.G1
	aa = 0
	if base.B2i32(aI == aa)|base.B2i32(e == aa) != 0 {
		goto ad
	}
	Q = x
ae:
	aL = m.G1
	if aL == 0 {
		goto af
	}
	c = Q
	goto k
ad:
	m.StepsLeft = b - 1
	aJ = Fn1669(m, d)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		h = x
		o = d
		i = P
		j = t
		k = p
		l = u
		n = 0
		goto a
	}
	Q = aJ
	goto ae
af:
	m.StepsLeft = b
	return Q
l:
	A = P
	goto m
n:
	if A != 0 {
		ah = A
		ai = t
		goto B
	}
	aO = *(*int32)(unsafe.Add(a, _consts[29]))
	B = base.B2i32(aO == 0)
	goto o
p:
	if B != 0 {
		ag = B
		S = t
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[28]))
	C = aQ
	goto q
r:
	m.StepsLeft = b - 1
	aS = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aT = m.G1
	if aT == ab {
		h = c
		o = d
		i = C
		j = t
		k = p
		l = u
		n = ab
		goto a
	}
	R = aS
	goto s
t:
	aV = 18699368
	ac = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = ac - R
	aW = 18699404
	aX = *(*int32)(unsafe.Add(a, _consts[31]))
	ad = aX - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = ad
	ae = ad
	af = ac
	goto u
w:
	aZ = *(*int32)(unsafe.Add(a, _consts[32]))
	D = aZ
	goto x
y:
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		h = c
		o = d
		i = D
		j = S
		k = p
		l = u
		n = 2
		goto a
	}
	goto z
A:
	m.StepsLeft = b
	return 0
C:
	T = 0
	E = base.B2i32(2147483391 < uint64(d))
	goto D
E:
	if E != 0 {
		L = T
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[28]))
	F = a5
	goto F
G:
	m.StepsLeft = b - 1
	a7 = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		h = c
		o = d
		i = F
		j = E
		k = p
		l = u
		n = 3
		goto a
	}
	f = a7
	goto H
I:
	ba = *(*int32)(unsafe.Add(a, _consts[33]))
	q = base.I32_wrap_i64(d)
	G = ba
	goto J
K:
	m.StepsLeft = b - 1
	bc = m.T0[G].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		h = c
		o = d
		i = q
		j = G
		k = p
		l = f
		n = 4
		goto a
	}
	r = bc
	goto L
M:
	if r != f {
		bf = *(*int32)(unsafe.Add(a, _consts[29]))
		H = base.B2i32(bf == 0)
		goto N
	}
	m.StepsLeft = b
	return c
O:
	if H != 0 {
		X = c
		ap = d
		ak = q
		Y = r
		al = H
		goto X
	}
	bh = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(bh) < uint32(q) {
		goto ag
	}
ah:
	aj = r - f
	if aj <= 0 {
		N = d
		goto c
	}
	an = int64(*(*uint32)(unsafe.Add(a, _consts[30])))
	bM = *(*int64)(unsafe.Add(a, _consts[35]))
	z = base.I64_extend_i32_u(aj)
	if an < bM-z {
		N = z
		goto c
	}
	ao = *(*int64)(unsafe.Add(a, _consts[36]))
	if ao <= 0 {
		N = z
		goto c
	}
	if ao-z <= an {
		L = 0
		goto b
	}
	N = z
c:
	bi = *(*int32)(unsafe.Add(a, _consts[37]))
	O = N
	I = 0
	y = bi
	goto P
ag:
	*(*int32)(unsafe.Add(a, _consts[34])) = q
	goto ah
Q:
	m.StepsLeft = b - 1
	bk = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		h = c
		o = O
		i = I
		j = r
		k = y
		l = f
		n = 5
		goto a
	}
	g = bk
	goto R
S:
	bn = base.B2i32(g == 0)
	if g == 0 {
		L = I
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, _consts[28]))
	J = bo
	U = bn
	goto T
U:
	m.StepsLeft = b - 1
	bq = m.T0[J].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		h = g
		o = O
		i = J
		j = U
		k = y
		l = f
		n = 6
		goto a
	}
	V = bq
	goto V
W:
	bt = 18699368
	bu = *(*int32)(unsafe.Add(a, _consts[30]))
	W = bu + (V - f)
	*(*int32)(unsafe.Add(a, _consts[30])) = W
	bv = *(*int32)(unsafe.Add(a, _consts[38]))
	if !(uint32(W) <= uint32(bv)) {
		*(*int32)(unsafe.Add(a, _consts[38])) = W
		m.StepsLeft = b
		return g
	}
	m.StepsLeft = b
	return g
Y:
	bx = *(*int32)(unsafe.Add(a, _consts[37]))
	K = bx
	goto Z
aa:
	m.StepsLeft = b - 1
	bz = m.T0[K].(func(*base.Module, int32, int32) int32)(m, X, Y)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		h = X
		o = ap
		i = K
		j = Y
		k = al
		l = f
		n = 7
		goto a
	}
	am = bz
	goto ab
ac:
	m.StepsLeft = b
	return L
}
func Fn1695(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bp, bq, br, bs, bt, f, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, U, E, aB, aC, aD, aE, y, aF, z, A, bE, bF, bG, bH, bI int32
	var bJ, bK, k, bL, bM, aG, aH, d, aI, l, aJ, i, F, bN, j, bO int32
	var bP, aK, G, bQ, bR, bS, bT, bU, bV, bW, o, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, aL, b5, b6, aM, aj, b7, ak, aN, al, am, b8, aO, b9 int32
	var aP, H, ca, cb, cc, cd, ce, aQ, cf, cg, ch, ci, cj, an, ck, ao int32
	var cl, ap, cm, I, cn, co, cp, cq, cr, cs, ct, p, cu, cv, cw, cx int32
	var cy, cz, cA, cB, aR, cC, cD, aS, aq, cE, ar, aT, as, at, cF, aU int32
	var cG, aV, J, cH, cI, cJ, cK, cL, aW, cM, cN, cO, cP, cQ, au, aX int32
	var cR, av, cS, aY, cT, aZ, cU, a0, cV, a1, cW, cX, a2, B, cY, a3 int32
	var a4, K, c, cZ, c0, V, n, c1, c2, c3, W, c4, a5, c5, c6, X int32
	var c7, a6, c8, c9, Y, da, a7, a8, L, Z, N, db, aa, a9, ba, bb int32
	var dc, bc, O, bd, be, dd, bf, C, P, bg, D, ab, ac, de, Q, df int32
	var dg, dh, bh, di, aw, dj, dk, dl, dm, dn, R, do, dp, dq, dr, ds int32
	var ad, S, ax, ae, bi, dt, du, dv, dw, dx, dy, dz, bj, dA, dB, bk int32
	var e, bl, dC, bm, ay, dD, bn, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, T, dP, dQ, dR, bo, dS, af, dT, dU, dV, ag, az, ah, dW int32
	var dX, dY, aA, dZ, d0, ai, d1, q, r, s, t, u, v, w, x, d2 int32
	var d3, d4, d5, d6, d7, g, d8, d9, ea int32
	var eb int64
	h = 0
	bp = m.G1
	if bp == 2 {
		goto l
	}
	U = l0
	E = l1
	aB = h
	aC = h
	aD = h
	aE = h
	y = h
	aF = h
	z = h
	A = h
m:
	bE = m.G1
	if bE == 2 {
		goto n
	}
	k = h
o:
	bL = m.G1
	if bL == 0 {
		goto p
	}
	d = aD
	aI = aE
q:
	l = aB
	aJ = aC
	i = aI
	F = aF
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = m.G1
	if bN != 0 {
		goto s
	}
	j = 16833660
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
v:
	bP = m.G1
	aK = 0
	if base.B2i32(bP == aK)|base.B2i32(k == aK) != 0 {
		goto w
	}
	ao = j
x:
	cl = m.G1
	if cl == 0 {
		B = ao
		goto i
	}
	ap = ao
y:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
	av = ap
A:
	cS = m.G1
	if cS == 0 {
		B = av
		goto i
	}
	aY = av
B:
	cT = m.G1
	if cT == 0 {
		goto C
	}
	aZ = aY
D:
	cU = m.G1
	if cU == 0 {
		goto E
	}
	a0 = aZ
F:
	cV = m.G1
	if cV == 0 {
		goto G
	}
	a1 = a0
H:
	cW = m.G1
	if cW == 0 {
		goto I
	}
	a2 = a1
J:
	B = a2
i:
	cY = m.G1
	if cY == 0 {
		goto K
	}
	a4 = l
L:
	K = a4
	c = B
b:
	cZ = m.G1
	if cZ == 0 {
		goto M
	}
	V = K
	n = F
N:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(k == 2) != 0 {
		goto O
	}
	W = V
P:
	c4 = m.G1
	if c4 == 0 {
		goto Q
	}
	X = W
R:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(k == 3) != 0 {
		goto S
	}
	Y = X
T:
	da = m.G1
	if da == 0 {
		goto U
	}
	a8 = Y
V:
	L = a8
	Z = c
	N = n
e:
	db = m.G1
	if db == 0 {
		goto W
	}
	ba = Z
	bb = i
X:
	dc = m.G1
	if dc == 0 {
		goto Y
	}
	bc = L
	O = ba
	bd = bb
	be = N
Z:
	dd = m.G1
	if dd == 0 {
		goto aa
	}
	bf = bd
	C = be
	P = z
ab:
	bg = bc
	D = bf
	ab = y
	ac = A
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de != 0 {
		goto ad
	}
	Q = d + 32
ae:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(k == 4) != 0 {
		goto af
	}
ag:
	dh = m.G1
	if dh == 0 {
		goto ah
	}
ai:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(k == 5) != 0 {
		goto aj
	}
	af = ab
ak:
	dT = m.G1
	if dT == 0 {
		goto al
	}
	ag = Q
	az = D
	ah = ac
am:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(k == 6) != 0 {
		goto an
	}
	aA = af
ao:
	dZ = m.G1
	if dZ == 0 {
		goto ap
	}
aq:
	ai = ag
f:
	d1 = m.G1
	if d1 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 40
	bt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	by = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = bu
	E = bD
	aB = bv
	aC = bw
	aD = bx
	aE = by
	y = bA
	aF = bz
	z = bB
	A = bC
	goto m
a:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = x
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = w
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 40
	m.StepsLeft = b
	return 0
n:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	k = bK
	goto o
p:
	bM = m.G0
	aG = bM - 176
	m.G0 = aG
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aH)
	d = aG
	aI = aH
	goto q
s:
	j = aJ
	goto t
u:
	switch i {
	case 0:
		a1 = j
		goto H
	case 1:
	case 2:
		ap = j
		goto y
	case 3:
		K = l
		c = j
		goto b
	case 4:
		aY = j
		goto B
	case 5:
		aZ = j
		goto D
	default:
		a0 = j
		goto F
	}
	goto v
w:
	G = 0
	bQ = m.G1
	if bQ == 2 {
		goto as
	}
	o = 16921124
at:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto au
	}
	aL = G
av:
	if base.B2i32(bX == 0)|base.B2i32(aL == 0) != 0 {
		goto aw
	}
ax:
	b6 = m.G1
	if b6 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ck = m.G1
	if ck == 1 {
		q = l
		r = j
		s = i
		t = y
		u = F
		v = z
		w = A
		x = 0
		goto a
	}
	ao = an
	goto x
as:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	o = bW
	goto at
az:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + aQ
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = o
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + aQ
	an = 0
	goto g
au:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aL = b4
	goto av
aw:
	m.StepsLeft = b - 1
	Fn9730(m)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto az
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	aM = Fn9834(m, o, 61)
	a = m.M
	b = m.StepsLeft
	if o == aM {
		goto aA
	}
	aj = aM - o
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+o))))
	if b7 != 0 {
		H = G
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, _consts[39]))
	if ak == 0 {
		H = G
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aN == 0 {
		H = G
		goto c
	}
	al = aN
	am = ak + 4
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	b8 = Fn9842(m, o, al, aj)
	a = m.M
	b = m.StepsLeft
	if b8 == 0 {
		goto aC
	}
aD:
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if aP != 0 {
		al = aP
		am = am + 4
		goto aB
	}
	H = G
c:
	an = H
	goto g
aA:
	an = 0
	goto g
aE:
	H = aO + 1
	goto c
aC:
	aO = al + aj
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if b9 == 61 {
		goto aE
	}
	goto aD
z:
	I = 0
	cn = m.G1
	if cn == 2 {
		goto aF
	}
	p = 16921131
aG:
	cu = m.G1
	cv = m.G1
	if cv == 2 {
		goto aH
	}
	aR = I
aI:
	if base.B2i32(cu == 0)|base.B2i32(aR == 0) != 0 {
		goto aJ
	}
aK:
	cD = m.G1
	if cD == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aX = 1
	cR = m.G1
	if cR == aX {
		q = l
		r = ap
		s = i
		t = y
		u = F
		v = z
		w = A
		x = aX
		goto a
	}
	av = au
	goto A
aF:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	p = ct
	goto aG
aM:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + aW
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = p
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + aW
	au = 0
	goto h
aH:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aR = cB
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn9730(m)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto aM
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	aS = Fn9834(m, p, 61)
	a = m.M
	b = m.StepsLeft
	if p == aS {
		goto aN
	}
	aq = aS - p
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aq+p))))
	if cE != 0 {
		J = I
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, _consts[39]))
	if ar == 0 {
		J = I
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if aT == 0 {
		J = I
		goto d
	}
	as = aT
	at = ar + 4
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cF = Fn9842(m, p, as, aq)
	a = m.M
	b = m.StepsLeft
	if cF == 0 {
		goto aP
	}
aQ:
	aV = *(*int32)(unsafe.Add(a, uint32(at)))
	if aV != 0 {
		as = aV
		at = at + 4
		goto aO
	}
	J = I
d:
	au = J
	goto h
aN:
	au = 0
	goto h
aR:
	J = aU + 1
	goto d
aP:
	aU = as + aq
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if cG == 61 {
		goto aR
	}
	goto aQ
C:
	K = l
	c = 16833651
	goto b
E:
	K = l
	c = 16833664
	goto b
G:
	K = l
	c = 16958561
	goto b
I:
	cX = *(*int32)(unsafe.Add(a, _consts[40]))
	a2 = cX
	goto J
K:
	a3 = base.B2i32(B == 0)
	if B == 0 {
		L = a3
		Z = B
		N = F
		goto e
	}
	a4 = a3
	goto L
M:
	c0 = *(*int32)(unsafe.Add(a, _consts[41]))
	V = d + 32
	n = c0
	goto N
O:
	m.StepsLeft = b - 1
	c2 = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		q = V
		r = c
		s = i
		t = y
		u = n
		v = z
		w = A
		x = 2
		goto a
	}
	W = c2
	goto P
Q:
	if W != 0 {
		L = W
		Z = c
		N = n
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	c5 = base.B2i32(a5&61440 != 16384)
	if a5&61440 != 16384 {
		L = c5
		Z = c
		N = n
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[42]))
	X = c6
	goto R
S:
	a6 = 3
	m.StepsLeft = b - 1
	c8 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		q = X
		r = c
		s = i
		t = y
		u = n
		v = z
		w = A
		x = a6
		goto a
	}
	Y = c8
	goto T
U:
	a7 = base.B2i32(Y == 0)
	if Y == 0 {
		bc = a7
		O = c
		bd = i
		be = n
		goto Z
	}
	a8 = a7
	goto V
W:
	aa = i + 1
	a9 = base.B2i32(aa != 7)
	if aa != 7 {
		l = L
		aJ = a9
		i = aa
		F = N
		goto r
	}
	ba = a9
	bb = aa
	goto X
Y:
	ai = 6410
	goto f
aa:
	bf = 0
	C = U + E - 2
	P = d + 16
	goto ab
ad:
	Q = bg
	goto ae
af:
	m.StepsLeft = b - 1
	Fn1691(m, 8, Q)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		q = Q
		r = O
		s = D
		t = ab
		u = C
		v = P
		w = ac
		x = 4
		goto a
	}
	goto ag
ah:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(P))) = bh
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	eb = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eb
	goto ai
aj:
	aw = 0
	dj = m.G1
	if dj == 2 {
		goto aS
	}
	ad = U
	S = E
	ax = 16908986
	ae = d
	bi = aw
aT:
	dt = m.G1
	if dt == 2 {
		goto aU
	}
	bj = aw
aV:
	dA = m.G1
	if dA == 0 {
		goto aW
	}
	e = bi
	bl = aw
aX:
	dC = m.G1
	if dC == 0 {
		goto aY
	}
	ay = ad
aZ:
	dD = m.G1
	bn = 0
	if base.B2i32(dD == bn)|base.B2i32(bj == bn) != 0 {
		goto a0
	}
a1:
	dF = m.G1
	if dF == 0 {
		goto a2
	}
j:
	dI = m.G1
	if dI == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dS = m.G1
	if dS == 1 {
		q = Q
		r = O
		s = D
		t = ab
		u = C
		v = P
		w = ac
		x = 5
		goto a
	}
	af = bo
	goto ak
aS:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 20
	dn = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(R)))
	dp = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ad = do
	S = dp
	ax = dq
	ae = dr
	bi = ds
	goto aT
a4:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ay
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = e
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 20
	bo = 0
	goto k
aU:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bj = dz
	goto aV
aW:
	dB = m.G0
	bk = dB - 32
	m.G0 = bk
	e = bk
	bl = base.B2i32(ad <= 0)
	goto aX
aY:
	if bl != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ad
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bm
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	ay = e + 8
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn1673(m, ay, ax, ae)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto a4
	}
	goto a1
a2:
	dG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(S+dG))) = uint8(dH)
	goto j
a3:
	m.G0 = e + 32
	bo = S
	goto k
al:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if dU != 0 {
		goto a5
	}
	if 10 < uint32(D) {
		goto a6
	}
	dV = *(*int32)(unsafe.Add(a, _consts[42]))
	ag = 0
	az = D + 1
	ah = dV
	goto am
a5:
	ai = 1
	goto f
a6:
	ai = 1
	goto f
an:
	m.StepsLeft = b - 1
	dX = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, af, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		q = ag
		r = O
		s = az
		t = af
		u = C
		v = P
		w = ah
		x = 6
		goto a
	}
	aA = dX
	goto ao
ap:
	d0 = base.B2i32(aA == 0)
	if aA == 0 {
		bg = ag
		D = az
		ab = d0
		ac = ah
		goto ac
	}
	goto aq
ar:
	m.G0 = d + 176
	m.StepsLeft = b
	return ai
}
func Fn1919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, an, ao, d, t, J, ap, aq, ar, as, at, au, av, aw, bH, ax int32
	var ay, az, aA, aB, u, K, bI, aC, aD, aE, L, q, N, aF, v, O int32
	var aG, aH, w, aI, aJ, aK, P, aL, e, c, f, j, k, aM, Q, aN int32
	var aO, aP, R, S, T, x, aQ, U, aR, bJ, bK, bL, aS, aT, aU, l int32
	var aV, y, bM, n, bN, aW, aX, bO, aY, aZ, a0, V, bP, a1, a2, z int32
	var A, bQ, B, a3, a4, a5, W, X, Y, a6, bR, a7, C, a8, bS, Z int32
	var a9, ba, bT, aa int32
	var g, ab, D, bb, bc, h, i, E, ac, ad, ae, bd, be, F, G, bf int64
	var af, bg, ag, bh, bi, r, bj, bU, bk, o, bl, bm, H, ah, bn, ai int64
	var bo, bp, aj, ak, bq, br, bs, bt, bu, bv, bw, I, bx, by, al, bz int64
	var bA, bB, bC, bD int64
	var bE, bF, s, am, bG float64
	p = 0
	g = 0
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	ao = an - 48
	if 10 <= uint32(ao) {
		goto j
	}
	aD = l0
	aE = ao
k:
	L = aD
	q = p
	N = aE
c:
	aF = 1
	v = L + aF
	ab = base.I64_extend_i32_u(N)
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = 0
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	aH = aG - 48
	if 9 < uint32(aH) {
		e = aG
		c = v
		f = aF
		j = O
		k = q
		h = ab
		i = g
		goto a
	}
	w = v + 1
	D = base.I64_extend_i32_u(aH) + ab*10
	if uint64(D) < 1844674407370955160 {
		v = w
		ab = D
		goto l
	}
	aI = 9
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if uint32((aJ-58)&255) < 246 {
		e = aJ
		c = w
		f = aI
		j = O
		k = q
		h = D
		i = g
		goto a
	}
	aK = w
	bb = g
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = bb + 1
	P = aK + 1
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if 246 <= uint32((aL-58)&255) {
		aK = P
		bb = bc
		goto m
	}
	e = aL
	c = P
	f = aI
	j = O
	k = q
	h = D
	i = bc
a:
	if e&255 == 46 {
		goto n
	}
	if j == 0 {
		goto o
	}
	x = 0
	aQ = e
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = aQ & 255
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[43]))))
	if U == aR {
		goto q
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(U)+uint32(_consts[44]))))
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(aR)+uint32(_consts[44]))))
	if bJ != bK {
		goto r
	}
s:
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(x+(c+1)))))
	x = x + 1
	aQ = bL
	goto p
j:
	d = l0
	t = an
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch t&255 - 43 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	aw = 1
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(t)+uint32(_consts[45]))))
	if bH&aw != 0 {
		goto w
	}
	ax = t
	ay = d
	az = aw
x:
	e = ax
	c = ay
	f = p
	j = az
	k = p
	h = g
	i = g
	goto a
y:
	aD = u
	aE = aC
	goto k
w:
	aA = d
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = 1
	u = aA + aB
	K = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(K)+uint32(_consts[45]))))
	if bI&aB != 0 {
		aA = u
		goto z
	}
	aC = K - 48
	if 9 < uint32(aC) {
		d = u
		t = K
		goto t
	}
	goto y
A:
	e = aq
	c = ap
	f = p
	j = 1
	k = J
	h = g
	i = g
	goto a
u:
	as = 1
	at = d + as
	au = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	av = au - 48
	if uint32(av) < 10 {
		goto B
	}
	ax = au
	ay = at
	az = as
	goto x
v:
	J = 1
	ap = d + J
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	ar = aq - 48
	if 10 <= uint32(ar) {
		goto A
	}
	L = ap
	q = J
	N = ar
	goto c
B:
	L = at
	q = p
	N = av
	goto c
d:
	if (aV|32)&255 != 101 {
		z = l
		A = y
		r = G
		goto e
	}
	bf = 1
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(l)+1)))
	switch bM - 43 {
	case 0:
		goto C
	default:
		n = l + 1
		af = bf
	case 2:
		goto D
	}
f:
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	aW = bN - 48
	if uint32(aW) <= 9 {
		goto E
	}
	z = n - 1
	A = y
	r = G
e:
	if F == 0 {
		goto F
	}
	bF = float64(0)
	bQ = m.G0
	B = bQ - 16
	m.G0 = B
	if r < -348 {
		s = bF
		goto b
	}
	if 347 < r {
		goto G
	}
	bj = base.I64_clz(F)
	a3 = base.I32_wrap_i64(bj)
	a4 = base.I32_wrap_i64(r)
	a5 = a4 * 108853 >> 15
	W = a3 - a5 - 11
	if 1075 <= W {
		goto H
	}
	X = W
I:
	m.StepsLeft = a - 1
	bU = Fn1681(m, a4, B+12)
	b = m.M
	a = m.StepsLeft
	Y = *(*int32)(unsafe.Add(b, uint32(B)+12))
	bk = bU + base.I64_extend_i32_u(base.B2i32(Y != 0))
	o = 32
	bl = int64(uint64(bk) >> (uint(o) % 64))
	bm = F << (uint(bj) % 64)
	H = 4294967295
	ah = bm & H
	bn = bl * ah
	ai = int64(uint64(bm) >> (uint(o) % 64))
	bo = bk & H
	bp = bo * ai
	aj = bn&H + int64(uint64(ah*bo)>>(uint(o)%64)) + bp&H
	ak = int64(uint64(bn)>>(uint(o)%64)) + bl*ai + int64(uint64(bp)>>(uint(o)%64)) + int64(uint64(aj)>>(uint(o)%64))
	bq = -1
	br = base.I64_extend_i32_u(a3 - (X + a5) - 3)
	if ak&(bq<<(uint(br)%64)^bq) != 0 {
		goto J
	}
	if Y != 0 {
		goto K
	}
	a6 = 0
L:
	bs = base.I64_extend_i32_u(a6)
	bt = 32
	bu = int64(uint64(int64(uint64(ah*bs)>>(uint(bt)%64))+bs*ai) >> (uint(bt) % 64))
	bv = ak - base.I64_extend_i32_u(base.B2i32(uint64(aj&4294967295) < uint64(bu)))
	bw = base.I64_extend_i32_u(base.B2i32(1 < uint32(base.I32_wrap_i64(aj)-base.I32_wrap_i64(bu))))
M:
	I = int64(uint64(bv) >> (uint(br) % 64))
	bR = base.B2i32(36028797018963965 < uint64(I))
	a7 = X - bR
	if a7 < -971 {
		s = math.Float64frombits(uint64(0x7ff0000000000000))
		goto b
	}
	bx = bw | I
	by = 1
	if 36028797018963965 < uint64(I) {
		goto N
	}
	al = bx
O:
	bz = 2
	bA = 1
	bB = al + int64(uint64(al)>>(uint(bz)%64))&bA + bA
	bC = int64(uint64(bB) >> (uint(bz) % 64))
	if bB&18014398509481984 != 0 {
		goto P
	}
	bD = bC
Q:
	s = base.F64_reinterpret_i64(bD)
b:
	m.G0 = B + 16
	C = A
	am = s
R:
	if k != 0 {
		goto S
	}
	bG = am
T:
	*(*float64)(unsafe.Add(b, uint32(l1))) = bG
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if a8 == 0 {
		aa = C
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(a8)+uint32(_consts[45]))))
	if bS&1 != 0 {
		goto U
	}
h:
	aa = C | -16
g:
	m.StepsLeft = a
	return aa
i:
	l = aS
	aV = aT
	y = aU | 2
	F = bd
	G = be
	goto d
n:
	aM = c + 1
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if 246 <= uint32((Q-58)&255) {
		goto V
	}
	if j == 0 {
		aS = aM
		aT = Q
		aU = f
		bd = h
		be = i
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(l1))) = 0
	m.StepsLeft = a
	return 0
V:
	aN = aM
	aO = Q
	aP = f | 1
	E = h
	ac = i
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 1844674407370955159 < uint64(E) {
		goto X
	}
	R = aP
	ad = E*10 + base.I64_extend_i32_u(aO)&255 - 48
	ae = ac - 1
Y:
	S = aN + 1
	T = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if 246 <= uint32((T-58)&255) {
		aN = S
		aO = T
		aP = R
		E = ad
		ac = ae
		goto W
	}
	aS = S
	aT = T
	aU = R
	bd = ad
	be = ae
	goto i
X:
	R = 11
	ad = E
	ae = ac
	goto Y
o:
	l = c
	aV = e
	y = f
	F = h
	G = i
	goto d
r:
	*(*int64)(unsafe.Add(b, uint32(l1))) = 0
	m.StepsLeft = a
	return 0
q:
	if U != 0 {
		goto s
	}
	if k != 0 {
		goto Z
	}
	bE = math.Float64frombits(uint64(0x7ff0000000000000))
aa:
	*(*float64)(unsafe.Add(b, uint32(l1))) = bE
	m.StepsLeft = a
	return 19
Z:
	bE = math.Float64frombits(uint64(0xfff0000000000000))
	goto aa
C:
	n = l + 2
	af = bf
	goto f
D:
	n = l + 2
	af = -1
	goto f
E:
	aX = n + 1
	bg = base.I64_extend_i32_u(aW)
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(n)+1)))
	aY = bO - 48
	if uint32(aY) <= 9 {
		goto ab
	}
	a2 = aX
	bi = bg
ac:
	z = a2
	A = y | 2
	r = bi&281474976710655*af + G
	goto e
ab:
	aZ = aX
	a0 = aY
	ag = bg
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = base.I64_extend_i32_u(a0) + (ag*10 + ag&1095216660480)
	V = aZ + 1
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	a1 = bP - 48
	if uint32(a1) < 10 {
		aZ = V
		a0 = a1
		ag = bh
		goto ad
	}
	a2 = V
	bi = bh
	goto ac
F:
	C = A | 4
	am = float64(0)
	goto R
G:
	s = math.Float64frombits(uint64(0x7ff0000000000000))
	goto b
H:
	if 1129 < uint32(W) {
		s = bF
		goto b
	}
	X = 1074
	goto I
J:
	bv = ak
	bw = 1
	goto M
K:
	a6 = Y ^ -1
	goto L
N:
	al = bx&by | int64(uint64(I)>>(uint(by)%64))
	goto O
P:
	bD = bC&4607182418800017407 | base.I64_extend_i32_u(1075-a7)<<52
	goto Q
S:
	bG = base.F64_neg(am)
	goto T
U:
	Z = z + 1
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	ba = 1
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(a9)+uint32(_consts[45]))))
	if bT&ba != 0 {
		Z = Z + ba
		goto ae
	}
	if a9 == 0 {
		aa = C
		goto g
	}
	goto h
	goto h
}
func Fn2125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bj, bk, bl, bm, bn, g, bo, bp, bq, br, bs, bt, bu, bv, Q int32
	var R, S, I, J, aB, aC, aD, bw, bx, by, bz, bA, bB, bC, h, bD int32
	var aE, aF, aG, e, aH, p, ae, bE, T, af, bF, aI, aJ, ag, bG, bH int32
	var U, B, f, q, c, bI, K, aK, bJ, aL, aM, V, W, bK, aN, bL int32
	var bM, ah, bN, ai, aj, ak, bO, al, aO, bP, C, L, X, bQ, aP, bR int32
	var bS, aQ, bT, am, bU, an, bV, bW, bX, aR, ao, ap, N, bY, aS, aT int32
	var aU, aV, bZ, aW, aX, O, i, j, r, D, aY, E, b0, Y, b1, Z int32
	var aa, b2, b3, b4, ab, b5, aZ, a0, a1, k, b6, a2, aq, ar, a3, b7 int32
	var b8, a4, as, a5, a6, at, b9, ca, l, F, ac, G, cb, a7, a8, au int32
	var a9, cc, av, aw, cd, ce, cf, ax, cg, n, ay, ch, ci, ba, bb, cj int32
	var ad, bc, bd, ck, cl, cm, az, cn, aA, co, cp, cq, be, P, cr, cs int32
	var bf, bg, bh, ct, bi, d, cu, s, t, u, v, w, x, y, z, A int32
	var cv, cw, cx, cy, cz, cA, o, cB, cC, cD int32
	H = 0
	bj = m.G1
	if bj == 2 {
		goto g
	}
	Q = l0
	R = l1
	S = l2
	I = l3
	J = l4
	aB = H
	aC = H
	aD = H
h:
	bw = m.G1
	if bw == 2 {
		goto i
	}
	h = H
j:
	bD = m.G1
	if bD == 0 {
		goto k
	}
	e = aB
	aH = H
	p = aC
	ae = aD
l:
	bE = m.G1
	if bE == 0 {
		goto m
	}
	U = Q
	B = R
	f = S
	q = J
	c = ae
n:
	bI = m.G1
	if bI == 0 {
		goto o
	}
	V = U
	W = I
p:
	bK = m.G1
	aN = 0
	if base.B2i32(bK == aN)|base.B2i32(h == aN) != 0 {
		goto q
	}
	ah = e
r:
	bN = m.G1
	if bN == 0 {
		ao = V
		ap = W
		N = ah
		goto c
	}
	ai = V
	aj = W
	ak = ah
d:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	C = ai
	L = aj
	X = ak
t:
	bQ = m.G1
	if C != 0 {
		goto u
	}
	aP = 1
v:
	if aP != 0 {
		goto w
	}
	an = X
x:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	aR = an
z:
	ao = C
	ap = L
	N = aR
c:
	bY = m.G1
	if N != 0 {
		goto A
	}
	aS = 1
B:
	if aS == 0 {
		d = N
		goto a
	}
	aT = ao
	aU = ap
	aV = N
C:
	bZ = m.G1
	if bZ == 0 {
		goto D
	}
	O = aT
	i = B
	j = f
	r = aU
	D = q
	aY = aV
	E = c
E:
	b0 = m.G1
	if b0 != 0 {
		goto F
	}
	Y = base.B2i32(E < D)
G:
	b1 = m.G1
	if b1 == 0 {
		goto H
	}
	Z = D
	aa = Y
I:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
	ab = aa
K:
	b5 = m.G1
	if ab != 0 {
		goto L
	}
	aZ = 1
M:
	if aZ == 0 {
		d = ab
		goto a
	}
	a0 = Z
	a1 = ab
	k = E
N:
	b6 = m.G1
	if b6 == 0 {
		goto O
	}
	l = O
	F = a0
	ac = a1
	G = p
P:
	cb = m.G1
	if cb == 0 {
		goto Q
	}
	av = F
	aw = ac
R:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
	ax = aw
T:
	cg = m.G1
	if cg == 0 {
		P = ax
		goto e
	}
	n = av
	ay = ax
f:
	ch = m.G1
	ci = m.G1
	if ci != 0 {
		goto U
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if ba != 0 {
		d = ba
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n)+156))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+168))
	ad = bb
	bc = base.B2i32(uint32(bb) <= uint32(cj))
V:
	if bc != 0 {
		goto W
	}
	bd = 1
X:
	if bd != 0 {
		goto Y
	}
	aA = ad
Z:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
	be = aA
ab:
	P = be
e:
	cr = m.G1
	if cr == 0 {
		goto ac
	}
	bf = G
ad:
	bg = P
	bh = bf
ae:
	ct = m.G1
	if ct == 0 {
		goto af
	}
	bi = bg
ag:
	d = bi
a:
	cu = m.G1
	if cu == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 32
	bn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	br = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+28))
	Q = bo
	R = bp
	S = bq
	I = br
	J = bs
	aB = bt
	aC = bv
	aD = bu
	goto h
b:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = A
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(o))) = s
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = y
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 32
	m.StepsLeft = b
	return 0
i:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	h = bC
	goto j
k:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(S)+28))
	aG = aF - I
	e = aE
	aH = base.B2i32(aE < aG)
	p = aF
	ae = aG
	goto l
m:
	if aH != 0 {
		O = Q
		i = R
		j = S
		r = I
		D = J
		aY = e
		E = ae
		goto E
	}
	if J <= 0 {
		d = e
		goto a
	}
	T = R
	af = J
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bF != 0 {
		goto aj
	}
	aI = 1
	aJ = af - aI
	if aJ != 0 {
		T = T + aI
		af = aJ
		goto ai
	}
	d = e
	goto a
aj:
	ag = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	bG = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+28)))
	U = base.B2i32(bH&4 == 0)
	B = T
	f = ag
	q = af
	c = bG
	goto n
o:
	if U != 0 {
		ai = U
		aj = I
		ak = e
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bJ = base.B2i32(uint32(aK) < uint32(K))
	if uint32(aK) < uint32(K) {
		ai = bJ
		aj = K
		ak = e
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aM = base.B2i32(aL == 0)
	if aL == 0 {
		aT = aM
		aU = K
		aV = e
		goto C
	}
	V = aM
	W = K
	goto p
q:
	m.StepsLeft = b - 1
	bL = Fn1753(m, f)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		s = V
		t = B
		u = f
		v = W
		w = q
		x = e
		y = p
		z = c
		A = 0
		goto b
	}
	ah = bL
	goto r
s:
	al = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if al != 0 {
		d = al
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+168))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+156))
	C = base.B2i32(uint32(bP) <= uint32(aO))
	L = aO
	X = al
	goto t
u:
	aP = bQ
	goto v
w:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(h == 1) != 0 {
		goto ak
	}
	am = X
al:
	bU = m.G1
	if bU == 0 {
		ao = C
		ap = L
		N = am
		goto c
	}
	an = am
	goto x
ak:
	m.StepsLeft = b - 1
	bS = Fn1754(m, f)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	bT = m.G1
	if bT == aQ {
		s = C
		t = B
		u = f
		v = L
		w = q
		x = X
		y = p
		z = c
		A = aQ
		goto b
	}
	am = bS
	goto al
y:
	m.StepsLeft = b - 1
	bW = Fn1755(m, f)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		s = C
		t = B
		u = f
		v = L
		w = q
		x = an
		y = p
		z = c
		A = 2
		goto b
	}
	aR = bW
	goto z
A:
	aS = bY
	goto B
D:
	aW = 0
	if q == aW {
		d = aW
		goto a
	}
	aX = 0
	base.MemoryFill(m, B, aX, q)
	m.StepsLeft = b
	return aX
F:
	Y = aY
	goto G
H:
	if Y != 0 {
		Z = D - E
		aa = i + E
		goto I
	}
	a0 = D
	a1 = Y
	k = D
	goto N
J:
	m.StepsLeft = b - 1
	b3 = Fn2125(m, O, aa, j, p, Z)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		s = O
		t = i
		u = j
		v = r
		w = Z
		x = aa
		y = p
		z = E
		A = 3
		goto b
	}
	ab = b3
	goto K
L:
	aZ = b5
	goto M
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if k != 0 {
		goto am
	}
an:
	a6 = 0
ao:
	if a6 == 0 {
		d = 0
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(O)+72))
	b9 = *(*int32)(unsafe.Add(a, uint32(at)+20))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(at)+28)))
	l = at
	F = b9
	ac = base.B2i32(ca&4 == 0)
	G = a2
	goto P
am:
	aq = i
	ar = a2 + r
	a3 = k
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	a4 = b7 - b8
	if a4 != 0 {
		a6 = a4
		goto ao
	}
	as = 1
	a5 = a3 - as
	if a5 != 0 {
		aq = aq + as
		ar = ar + as
		a3 = a5
		goto ap
	}
	goto an
Q:
	if ac != 0 {
		n = F
		ay = ac
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	au = base.B2i32(uint32(a7) < uint32(a8))
	if uint32(a7) < uint32(a8) {
		n = F
		ay = au
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+104))
	cc = base.B2i32(a9 == 0)
	if a9 == 0 {
		bg = au
		bh = G
		goto ae
	}
	av = cc
	aw = au
	goto R
S:
	m.StepsLeft = b - 1
	ce = Fn1753(m, l)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		s = l
		t = i
		u = j
		v = r
		w = av
		x = aw
		y = G
		z = k
		A = 4
		goto b
	}
	ax = ce
	goto T
U:
	ad = ay
	bc = n
	goto V
W:
	bd = ch
	goto X
Y:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(h == 5) != 0 {
		goto aq
	}
	az = ad
ar:
	cn = m.G1
	if cn == 0 {
		P = az
		goto e
	}
	aA = az
	goto Z
aq:
	m.StepsLeft = b - 1
	cl = Fn1754(m, l)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		s = l
		t = i
		u = j
		v = r
		w = n
		x = ad
		y = G
		z = k
		A = 5
		goto b
	}
	az = cl
	goto ar
aa:
	m.StepsLeft = b - 1
	cp = Fn1755(m, l)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		s = l
		t = i
		u = j
		v = r
		w = n
		x = aA
		y = G
		z = k
		A = 6
		goto b
	}
	be = cp
	goto ab
ac:
	if P != 0 {
		d = P
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bf = cs
	goto ad
af:
	if k != 0 {
		goto as
	}
at:
	bi = 0
	goto ag
as:
	base.MemoryCopy(m, i, r+bh, k)
	goto at
ah:
	m.StepsLeft = b
	return d
}
func Fn2131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, aV, aW, aX, aY, aZ, b, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, s, t, u, R, i int32
	var v, j, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, bk int32
	var bl, bm, bn, bo, bp, bq, G, br, bs, af, ag, H, g, w, bt, bu int32
	var bv, ah, I, ai, aj, bw, J, ak, al, bx, am, an, ao, ap, aq, ar int32
	var k, as, at, K, L, N, x, au, av, h, l, n, o, y, z, A int32
	var by, bz, bA, bB, O, f, bC, aw, bD, B, bE, ax, bF, bG, C, bH int32
	var ay, az, bI, bJ, aA, aB, aC, p, q, bK, bL, r, P, bM, aD, bN int32
	var aE, aF, aG, bO, D, E, F, bP, aH, aI, aJ, bQ, bR, aK, aL, aM int32
	var bS, aN, aO, aP, aQ, bT, Q, bU, aR, aS, aT, aU, bV, bW, bX, bY int32
	var bZ, b0, c, b1, b2, b3 int32
	e = 0
	aV = m.G1
	if aV == 2 {
		goto d
	}
	s = l0
	t = l1
	u = l2
	R = l3
	i = l4
	v = l5
	j = l6
	S = e
	T = e
	U = e
	V = e
	W = e
	X = e
	Y = e
	Z = e
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
e:
	bk = m.G1
	if bk == 2 {
		goto f
	}
	G = e
g:
	br = m.G1
	if br == 0 {
		goto h
	}
	H = S
	g = T
	w = aa
i:
	bt = m.G1
	if bt == 0 {
		goto j
	}
	am = i
	an = v
	ao = H
	ap = U
	aq = V
	ar = W
	k = X
	as = Y
	at = Z
	K = ac
	L = ad
	N = ae
k:
	x = R
	au = am
	av = an
	h = ao
	l = ap
	n = aq
	o = ar
	y = as
	z = at
	A = ab
l:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	by = m.G1
	if by == 0 {
		goto m
	}
	O = au
	f = av
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	B = O
p:
	bE = m.G1
	ax = 0
	if base.B2i32(bE == ax)|base.B2i32(G == ax) != 0 {
		goto q
	}
	C = B
r:
	bH = m.G1
	if C != 0 {
		goto s
	}
	ay = 1
t:
	if ay == 0 {
		p = C
		q = h
		goto u
	}
	az = C
v:
	bI = m.G1
	if bI == 0 {
		goto w
	}
	aB = az
	aC = h
x:
	p = aB
	q = aC
u:
	bK = m.G1
	if bK == 0 {
		goto y
	}
	P = A
z:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(G == 1) != 0 {
		goto A
	}
B:
	aE = p
	aF = q
	aG = P
C:
	bO = m.G1
	if bO == 0 {
		goto D
	}
	D = aE
	E = aF
	F = aG
a:
	bP = m.G1
	if bP == 0 {
		goto E
	}
F:
	bT = m.G1
	if bT == 0 {
		goto G
	}
H:
	Q = w
b:
	bU = m.G1
	if bU == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 80
	aZ = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	be = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = a0
	t = bj
	u = a1
	R = a2
	i = a3
	v = a4
	j = a5
	S = a6
	T = a7
	U = a8
	V = a9
	W = ba
	X = bb
	Y = bc
	Z = bd
	aa = be
	ab = bf
	ac = bg
	ad = bh
	ae = bi
	goto e
c:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aU
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = N
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 80
	m.StepsLeft = d
	return 0
f:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	G = bq
	goto g
h:
	bs = m.G0
	af = bs - 16
	m.G0 = af
	ag = 0
	H = base.B2i32(v <= ag)
	g = af
	w = ag
	goto i
j:
	if H != 0 {
		Q = w
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(s)+56))
	ah = j + 40
	I = ah
	ai = -1
J:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aj = ai + 1
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	J = I + 4
	if bw <= i {
		I = J
		ai = aj
		goto J
	}
	ak = 1
	al = J - 28
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	am = al
	an = J
	ao = bu
	ap = i + ak
	aq = aj
	ar = bx
	k = bv
	as = i << (uint(ak) % 32)
	at = i << 2
	K = i + v
	L = ah
	N = j + 16
	goto k
m:
	bz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(y+bz))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	O = bB
	f = bA
	goto n
o:
	if O == 0 {
		goto K
	}
L:
	B = g + 12
	goto p
K:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	bD = base.B2i32(aw == 0)
	if aw == 0 {
		az = bD
		goto v
	}
	goto L
q:
	m.StepsLeft = d - 1
	bF = Fn2101(m, s, f, B)
	a = m.M
	d = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		aR = B
		aS = h
		aT = A
		aU = 0
		goto c
	}
	C = bF
	goto r
s:
	ay = bH
	goto t
w:
	bJ = base.B2i32(h-t < f)
	if h-t < f {
		aE = bJ
		aF = h
		aG = A
		goto C
	}
	aA = h - f
	aB = aA
	aC = aA
	goto x
y:
	bL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	r = *(*int32)(unsafe.Add(a, uint32(z+bL)))
	if uint32(o) <= uint32(r) {
		D = p
		E = q
		F = r
		goto a
	}
	if uint32(f+r) <= uint32(o) {
		D = p
		E = q
		F = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 81955
	*(*int32)(unsafe.Add(a, uint32(g))) = 16838181
	P = r
	goto z
A:
	m.StepsLeft = d - 1
	Fn1658(m, 11, 16913046, g)
	a = m.M
	d = m.StepsLeft
	aD = 1
	bN = m.G1
	if bN == aD {
		aR = p
		aS = q
		aT = P
		aU = aD
		goto c
	}
	goto B
D:
	Q = 1
	goto b
E:
	if f != 0 {
		goto M
	}
N:
	aH = D - k
	aI = 8
	aJ = int32(uint32(aH&65280) >> (uint(aI) % 32))
	bQ = aH<<(uint(aI)%32) | aJ
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(bQ)
	if l < K {
		goto O
	}
	goto F
M:
	base.MemoryCopy(m, D, F, f)
	goto N
O:
	bR = *(*int32)(unsafe.Add(a, uint32(L+n<<2)))
	aK = base.B2i32(l < bR)
	if aK == 0 {
		goto P
	}
	aN = aK
	aO = n
	aP = o
Q:
	aQ = 2
	x = x + aQ
	au = aN
	av = aJ
	h = E
	l = l + 1
	n = aO
	o = aP
	y = y + aQ
	z = z + 4
	A = F
	goto l
P:
	aL = n + 1
	aM = N + aL<<2
	bS = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = aM
	aO = aL
	aP = bS
	goto Q
G:
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	goto H
I:
	m.G0 = g + 16
	m.StepsLeft = d
	return Q
}
func Fn2313(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a7, a8, a9, ba, bb, e, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, r, n, an, ao, x, y, ap, aq, L, z, bm, bn, bo, bp, bq int32
	var br, bs, N, bt, O, bu, bv, s, P, Q, ar, R, as, bw, S, bx int32
	var A, by, T, at, t, U, bz, V, W, au, B, C, D, u, X, bA int32
	var E, av, aw, ax, ay, F, az, aA, aB, v, i, bB, Y, Z, bC, G int32
	var bD, aC, bE, bF, d, aa, o, bG, aD, ab, bH, aE, bI, bJ, ac, bK int32
	var bL, c, bM, p, ad, aF, aG, ae, aH, aI, bN, H, bO, aJ, aK, aL int32
	var I, aM, aN, aO, q, af, bP, aP, aQ, bQ, J, w, aR, aS, ag, aT int32
	var aU, aV, j, l, k, f, bR, K, aW, aX, aY, ah, ai, aj, ak, al int32
	var am, bS, aZ, bT, bU, a0, a1, a2, a3, a4, a5, a6, bV, bW, bX, bY int32
	var bZ, b0, g, b1, b2, b3 int32
	h = 0
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	r = l0
	n = l1
	an = h
	ao = h
	x = h
	y = h
	ap = h
	aq = h
	L = h
	z = h
i:
	bm = m.G1
	if bm == 2 {
		goto j
	}
	N = h
k:
	bt = m.G1
	if bt == 0 {
		goto l
	}
	B = an
	C = ao
	D = x
	u = ap
	X = aq
m:
	bA = m.G1
	if bA == 0 {
		goto n
	}
	aw = C
	ax = y
	ay = L
	F = z
o:
	az = B
	aA = aw
	aB = D
	v = ax
	i = ay
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = m.G1
	if bB == 0 {
		goto q
	}
	d = az
	aa = aA
	o = aB
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	ab = aa
t:
	bH = m.G1
	aE = 0
	if base.B2i32(bH == aE)|base.B2i32(N == aE) != 0 {
		goto u
	}
	ac = ab
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	c = ac
x:
	bM = m.G1
	if bM == 0 {
		goto y
	}
	aT = d
	aU = c
	aV = o
z:
	j = aT
	l = aU
	k = aV
	f = i
a:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	aX = l
	aY = v
B:
	ah = j
	ai = aX
	aj = k
	ak = aY
	al = f
	am = F
d:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(N == 1) != 0 {
		goto C
	}
D:
	bU = m.G1
	if bU == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 40
	bb = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = bc
	n = bl
	an = bd
	ao = be
	x = bf
	y = bh
	ap = bg
	aq = bi
	L = bj
	z = bk
	goto i
e:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = a6
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = a3
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = a4
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = a5
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 40
	m.StepsLeft = b
	return 0
j:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	N = bs
	goto k
l:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	bu = *(*int32)(unsafe.Add(a, uint32(O)+40))
	if bu != 0 {
		goto F
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if bv&1056 != 0 {
		goto G
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if s == 0 {
		V = s
		W = x
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if P <= 0 {
		V = s
		W = x
		goto f
	}
	Q = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = s + 8 + Q<<4
	R = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = base.B2i32(R == 0)
	if R == 0 {
		t = as
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+9)))
	if bw&3 != 0 {
		t = as
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(O)+300))
	bx = base.B2i32(S == 0)
	if S == 0 {
		t = bx
		goto b
	}
	A = S
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	T = base.B2i32(R != by)
	if T == 0 {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if at != 0 {
		A = at
		goto I
	}
	t = T
b:
	U = Q + 1
	bz = base.B2i32(P != U)
	if P != U {
		Q = U
		goto H
	}
	V = bz
	W = t
f:
	au = *(*int32)(unsafe.Add(a, uint32(n)+24))
	B = V
	C = base.B2i32(au == 0)
	D = W
	u = au
	X = O
	goto m
F:
	m.StepsLeft = b
	return 2
G:
	m.StepsLeft = b
	return 1
J:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	t = T
	goto b
n:
	if C != 0 {
		ah = B
		ai = C
		aj = D
		ak = y
		al = L
		am = z
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	av = base.B2i32(E <= 0)
	if E <= 0 {
		ah = B
		ai = av
		aj = D
		ak = y
		al = E
		am = z
		goto d
	}
	aw = av
	ax = 0
	ay = E
	F = u + 8
	goto o
q:
	Y = F + v*48
	Z = *(*int32)(unsafe.Add(a, uint32(X)+300))
	if Z == 0 {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Y)))
	G = Z
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	if bD == bC {
		goto L
	}
	aC = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if aC != 0 {
		G = aC
		goto K
	}
g:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+14)))
	bF = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	d = bF
	aa = Z
	o = bE & 8
	goto r
L:
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	goto g
s:
	if o != 0 {
		c = aa
		goto x
	}
	aD = base.B2i32(d == 0)
	if d == 0 {
		j = d
		l = aD
		k = o
		f = i
		goto a
	}
	ab = aD
	goto t
u:
	m.StepsLeft = b - 1
	bI = Fn1844(m, r, d)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		a0 = d
		a1 = ab
		a2 = o
		a3 = v
		a4 = i
		a5 = F
		a6 = 0
		goto e
	}
	ac = bI
	goto v
w:
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	j = d
	l = ac
	k = o
	f = bL
	goto a
y:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = base.B2i32(p <= 0)
	if p <= 0 {
		j = d
		l = c
		k = ad
		f = i
		goto a
	}
	aF = d + 4
	aG = 0
	if p != 1 {
		goto M
	}
	aP = aG
	aQ = ad
N:
	bQ = base.B2i32(c == 0)
	if c == 0 {
		j = bQ
		l = c
		k = aQ
		f = i
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(aF+aP<<2)))
	w = c
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	aS = base.B2i32(aR == J)
	if aR == J {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ag != 0 {
		w = ag
		goto O
	}
	j = J
	l = ag
	k = aS
	f = i
	goto a
M:
	ae = aG
	aH = ad
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		q = aH
		goto c
	}
	aI = aF + ae<<2
	bN = *(*int32)(unsafe.Add(a, uint32(aI)))
	H = c
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	aJ = base.B2i32(bN != bO)
	if aJ == 0 {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if aK != 0 {
		H = aK
		goto R
	}
T:
	if c == 0 {
		q = aJ
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	I = c
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(I)))
	aN = base.B2i32(aL == aM)
	if aL == aM {
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if aO != 0 {
		I = aO
		goto U
	}
	q = aN
c:
	af = ae + 2
	if p&2147483646 != af {
		ae = af
		aH = q
		goto Q
	}
	bP = base.B2i32(p&1 == 0)
	if p&1 == 0 {
		j = bP
		l = c
		k = q
		f = i
		goto a
	}
	aP = af
	aQ = q
	goto N
S:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	q = aN
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	aT = J
	aU = w
	aV = aS
	goto z
A:
	K = v + 1
	aW = base.B2i32(K < f)
	if K < f {
		az = j
		aA = aW
		aB = k
		v = K
		i = f
		goto p
	}
	aX = aW
	aY = K
	goto B
C:
	m.StepsLeft = b - 1
	Fn2516(m, r, n)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	bT = m.G1
	if bT == aZ {
		a0 = ah
		a1 = ai
		a2 = aj
		a3 = ak
		a4 = al
		a5 = am
		a6 = aZ
		goto e
	}
	goto D
E:
	m.StepsLeft = b
	return 0
}
func Fn2402(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aV, aW, aX, aY, aZ, c, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var g, k, ak, al, am, V, an, ao, ap, a9, ba, bb, bc, bd, be, bf int32
	var p, bg, W, B, X, aq, ar, bh, Y, as, at, bi, au, Z, av, aw int32
	var ax, bj, ay, bk, az, q, aa, aA, ab, i, j, ac, bl, ad, aB, r int32
	var ae, bm, l, aC, bn, aD, bo, C, aE, aF, s, aG, t, n, aH, aI int32
	var bp, aJ, bq, D, h, br, bs, E, bt, aK, bu, bv, F, bw, bx, by int32
	var bz, bA, aL, bB, bC, bD, G, H, bE, af, bF, u, v, bG, ag, aM int32
	var bH, bI, aN, w, o, I, x, y, bJ, aO, bK, J, ah, bL, bM, bN int32
	var z, bO, aP, d, bP, bQ, bR, bS, aQ, bT, aR, ai, aj, bU, bV, bW int32
	var aS, aT, A, bX, aU, K, L, N, O, P, Q, R, bY, bZ, b0, b1 int32
	var b2, b3, e, b4, b5, b6 int32
	var b7, S, T, U int64
	f = 0
	aV = m.G1
	if aV == 2 {
		goto e
	}
	g = l0
	k = l1
	ak = f
	al = f
	am = f
	V = f
	an = f
	ao = f
	ap = f
	S = 0
f:
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	p = f
h:
	bg = m.G1
	if bg == 0 {
		goto i
	}
	az = ak
	q = al
	aa = f
	aA = am
	ab = V
	i = an
	j = ao
	ac = ap
j:
	bl = m.G1
	if bl == 0 {
		goto k
	}
	aF = az
	s = aA
	aG = ab
	t = j
l:
	n = aF
	aH = q
	aI = aG
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = m.G1
	if bp == 0 {
		goto n
	}
	D = aH
	h = aI
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	E = D
q:
	bt = m.G1
	aK = 0
	if base.B2i32(bt == aK)|base.B2i32(p == aK) != 0 {
		goto r
	}
	F = E
s:
	bw = m.G1
	if bw == 0 {
		goto t
	}
	G = F
	H = h
u:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
w:
	u = G
	v = H
c:
	bG = m.G1
	if bG == 0 {
		goto x
	}
	aM = n
y:
	bH = m.G1
	if bH == 0 {
		goto z
	}
	aN = u
A:
	w = aM
	o = aN
	I = s
	x = v
	y = t
d:
	bJ = m.G1
	if bJ == 0 {
		goto B
	}
	J = g
	ah = I
	T = S
C:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(p == 2) != 0 {
		goto D
	}
	z = w
E:
	bO = m.G1
	if bO == 0 {
		goto F
	}
	ai = z
	aj = ah
G:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(p == 3) != 0 {
		goto H
	}
I:
	bW = m.G1
	if bW == 0 {
		goto J
	}
a:
	m.StepsLeft = b
	return
e:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 44
	aZ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = a0
	k = a8
	ak = a1
	al = a2
	am = a3
	V = a4
	an = a5
	ao = a6
	ap = a7
	S = b7
	goto f
b:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = R
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = U
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 44
	m.StepsLeft = b
	return
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	p = bf
	goto h
i:
	W = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if W != 0 {
		goto K
	}
	B = g
L:
	X = *(*int32)(unsafe.Add(a, uint32(B)+244))
	aq = 0
	ar = base.B2i32(X <= aq)
	if ar == aq {
		goto M
	}
	av = W
	aw = ar
	ax = V
N:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+60))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	az = av
	q = X
	aa = bk
	aA = aw
	ab = ax
	i = B
	j = bj
	ac = ay
	goto j
K:
	B = W
	goto L
M:
	bh = *(*int32)(unsafe.Add(a, uint32(B)+292))
	Y = bh
	as = X
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	bi = base.B2i32(at == k)
	if at == k {
		goto a
	}
	au = Y + 4
	Z = as - 1
	if Z != 0 {
		Y = au
		as = Z
		goto O
	}
	av = au
	aw = Z
	ax = bi
	goto N
k:
	if j == 0 {
		goto P
	}
	ad = aa + 12
	aB = -1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = aB + 1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae != j {
		ad = ad + 16
		aB = r
		goto Q
	}
	bm = base.B2i32(r == 1)
	if r == 1 {
		w = bm
		o = q
		I = r
		x = ae
		y = j
		goto d
	}
	l = r
	aC = ae
R:
	bn = *(*int32)(unsafe.Add(a, uint32(aa+l<<4)+4))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+9)))
	bo = base.B2i32(aD == 0)
	if aD == 0 {
		w = bo
		o = q
		I = l
		x = aC
		y = j
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aE = base.B2i32(C == 0)
	if C == 0 {
		w = C
		o = q
		I = l
		x = aE
		y = j
		goto d
	}
	aF = C
	s = l
	aG = aE
	t = l << 4
	goto l
P:
	l = -32768
	aC = ab
	goto R
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+43)))
	D = bq
	h = aJ
	goto o
p:
	if D != 0 {
		u = D
		v = h
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	E = bs
	goto q
r:
	m.StepsLeft = b - 1
	bu = Fn2446(m, ac, k, E)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		K = g
		L = n
		N = E
		O = s
		P = h
		Q = t
		U = S
		R = 0
		goto b
	}
	F = bu
	goto s
t:
	bx = base.B2i32(F == 0)
	if F == 0 {
		u = bx
		v = h
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(t+bz)+4))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+9)))
	bB = base.B2i32(aL == 0)
	if aL == 0 {
		u = bB
		v = h
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	G = bC
	H = bD
	goto u
v:
	af = 1
	m.StepsLeft = b - 1
	Fn2458(m, g, s, G, af, H)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == af {
		K = g
		L = n
		N = G
		O = s
		P = H
		Q = t
		U = S
		R = af
		goto b
	}
	goto w
x:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if ag != 0 {
		n = ag
		aH = u
		aI = v
		goto m
	}
	aM = ag
	goto y
z:
	bI = *(*int32)(unsafe.Add(a, uint32(i)+244))
	aN = bI
	goto A
B:
	aO = o<<2 + 4
	bK = *(*int32)(unsafe.Add(a, uint32(i)+292))
	J = bK
	ah = aO
	T = base.I64_extend_i32_s(aO)
	goto C
D:
	m.StepsLeft = b - 1
	bM = Fn1672(m, J, T)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		K = J
		L = w
		N = o
		O = ah
		P = x
		Q = y
		U = T
		R = 2
		goto b
	}
	z = bM
	goto E
F:
	if z != 0 {
		goto S
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if bP != 0 {
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if bQ != 0 {
		goto a
	}
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < bS {
		goto T
	}
U:
	aQ = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(aQ)
	bT = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = bT + 1
	aR = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if aR == aQ {
		goto a
	}
	ai = d
	aj = aR
	goto G
S:
	*(*int32)(unsafe.Add(a, uint32(i)+292)) = z
	aP = *(*int32)(unsafe.Add(a, uint32(i)+244))
	*(*int32)(unsafe.Add(a, uint32(i)+244)) = aP + 1
	*(*int32)(unsafe.Add(a, uint32(z+aP<<2))) = k
	m.StepsLeft = b
	return
T:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto U
H:
	m.StepsLeft = b - 1
	Fn1725(m, aj, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		K = J
		L = ai
		N = o
		O = aj
		P = x
		Q = y
		U = T
		R = 3
		goto b
	}
	goto I
J:
	aS = *(*int32)(unsafe.Add(a, uint32(ai)+288))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = 7
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+164))
	if aT == 0 {
		goto a
	}
	A = aT
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 7
	bX = *(*int32)(unsafe.Add(a, uint32(A)+40))
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = bX + 1
	aU = *(*int32)(unsafe.Add(a, uint32(A)+164))
	if aU != 0 {
		A = aU
		goto V
	}
	goto a
	goto a
}
func Fn2727(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var r, a4, a5, a6, a7, a8, j, a9, ba, bb, bc, bd, be, c, u, X int32
	var Y, Z, aa, bf, bg, bh, bi, bj, bk, bl, G, bm, bn, g, bo, bp int32
	var v, H, bq, br, ab, bs, bt, h, w, x, ac, bu, bv, bw, ad, ae int32
	var bx, af, ag, by, ah, bz, bA, bB, bC, bD, ai, aj, bE, b, I, bF int32
	var bG, bH, bI, bJ, ak, bK, al, am, bL, an, J, ao, ap, aq, ar, as int32
	var bM, bN, bO, bP, bQ, K, bR, at, au, bS, bT, av, bU, aw, bV, bW int32
	var y, L, bX, bY, ax, bZ, b0, i, z, A, ay, b1, b2, b3, az, aA int32
	var b4, aB, aC, b5, aD, b6, b7, b8, b9, ca, aE, aF, cb, aG, aH, aI int32
	var cc, aJ, cd, N, s, O, ce, P, B, t, cf, aK, cg, ch, C, ci int32
	var D, aL, cj, aM, Q, R, ck, aN, cl, E, F, cm, S, cn, co, aO int32
	var cp, e, f, cq, cr, cs, ct, cu, cv, T, cw, cx, aP, U, cy, aQ int32
	var aR, aS, aT, cz, cA, cB, cC, cD, cE, k, cF, cG, cH int32
	var l, n, aU, aV, aW, V, o, cI, cJ, cK, cL, cM, cN, aX, p, aY int64
	var cO, cP, q, aZ, a0, cQ, cR, cS, a1, W, cT, cU, cV, cW, cX, a2 int64
	var a3, cY, cZ int64
	var c0, c1 float64
	r = 0
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	c = l0
	u = l1
	X = r
	Y = r
	Z = r
	aa = r
k:
	bf = m.G1
	if bf == 2 {
		goto l
	}
	G = r
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	b = X
	I = Y
	V = 0
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
	N = I
	s = Z
	O = aa
q:
	ce = m.G1
	if ce == 0 {
		goto r
	}
	B = N
	t = s
s:
	cf = m.G1
	aK = 0
	if base.B2i32(cf == aK)|base.B2i32(G == aK) != 0 {
		goto t
	}
	C = B
u:
	ci = m.G1
	if ci == 0 {
		goto v
	}
	D = C
	aL = t
w:
	cj = m.G1
	if D != 0 {
		goto x
	}
	aM = 1
y:
	if aM == 0 {
		e = c
		f = D
		goto e
	}
	Q = D
	R = aL
f:
	ck = m.G1
	if ck == 0 {
		goto z
	}
	E = c
	F = Q
A:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(G == 1) != 0 {
		goto B
	}
	aO = E
C:
	cp = m.G1
	if cp == 0 {
		U = F
		goto g
	}
	e = aO
	f = F
e:
	cq = m.G1
	if cq == 0 {
		goto D
	}
	aP = f
E:
	U = aP
g:
	cy = m.G1
	if cy == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 24
	a8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+20))
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = a9
	u = be
	X = ba
	Y = bb
	Z = bc
	aa = bd
	goto k
h:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aT
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = O
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	m.StepsLeft = d
	return 0
l:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	G = bl
	goto m
n:
	bn = m.G0
	g = bn - 96
	m.G0 = g
	l = 0
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = l
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if bo != 0 {
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if bp == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ab-10000) < 4294952583 {
		goto H
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = bs
	w = ab
	x = bt
c:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if ac&1 == 0 {
		goto I
	}
H:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = n
	bu = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(bu)
J:
	aW = *(*int64)(unsafe.Add(a, uint32(c)))
	b = g
	I = base.B2i32(uint64(aW) < 464269060800000)
	V = aW
	goto o
a:
	goto J
I:
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(bv)
	bw = base.B2i32(h < 3)
	if h < 3 {
		goto K
	}
	ad = h
L:
	ae = 306001
	bx = base.I32_div_s(ad*ae+ae, int32(10000))
	af = w - bw
	ag = 100
	by = base.I32_div_u_s(af*36525+172251900, ag)
	ah = (af + 4800) & 65535
	bz = base.I32_div_u_s(ah, ag)
	bA = base.I32_div_u_s(ah, int32(400))
	aU = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(x+bx+by-bz+bA+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aU
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if bB == 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c0 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	aV = base.I64_extend_i32_s(bC*60000+bD*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(c0, float64(1000)), float64(0.5))) + aU)
	*(*int64)(unsafe.Add(a, uint32(c))) = aV
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ai == 0 {
		goto a
	}
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+41)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aj
	bE = ac&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(c))) = aV - base.I64_extend_i32_s(ai*60000)
	goto a
G:
	v = 1
	H = 2000
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if bq == 0 {
		h = v
		w = H
		x = v
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if br != 24 {
		h = v
		w = H
		x = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	h = v
	w = H
	x = 2
	goto c
K:
	ad = h + 12
	goto L
p:
	if I == 0 {
		goto M
	}
	if uint64(V-213014145600001) <= 18446741926323951614 {
		goto N
	}
	cS = base.I64_div_u_s(V, int64(1000))
	aG = 1900
	a1 = cS
O:
	W = a1 - 210866760000
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	aH = 18890700
	if 18310926899920143615 <= uint64(W-67908586878892801) {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[46])) = 61
	aJ = 0
R:
	cd = *(*int32)(unsafe.Add(a, _consts[47]))
	N = aJ
	s = base.B2i32(cd == 0)
	O = aG
	goto q
M:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	bG = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(bG)
	U = 0
	goto g
N:
	cI = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cN
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if bH != 0 {
		goto i
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if bI == 0 {
		goto S
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)))
	if 464269060800000 <= uint64(aX) {
		goto T
	}
	aY = base.I64_div_u_s(aX+43200000, int64(86400000))
	ak = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(aY), float64(32044.75)), float64(36524.25)))
	bK = base.I32_div_s(ak+48, int32(-4))
	al = base.I32_wrap_i64(aY) + ak + bK + 1498
	am = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(al), float64(-122.1)), float64(365.25)))
	bL = base.I32_div_u_s(am&32767*36525, int32(100))
	an = al - bL
	J = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(an), float64(30.6001)))
	if J < 14 {
		goto U
	}
	ao = -13
V:
	ap = ao + J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(J), float64(30.6001)))
	if 2 < ap {
		goto W
	}
	aq = -4715
X:
	ar = aq + am
	as = 8
Y:
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(bM)
	*(*int32)(unsafe.Add(a, uint32(b+as))) = ar
i:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if bN == 0 {
		goto Z
	}
aa:
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bT)
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bU = base.I32_rem_s(av, int32(4))
	aw = bU + 2000
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if bV != 0 {
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if bW == 0 {
		goto ab
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(ax-10000) < 4294952583 {
		goto ac
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = bZ
	z = ax
	A = b0
d:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ay&1 == 0 {
		goto ad
	}
ac:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	b1 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(b1)
ae:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)))
	cR = base.I64_div_s(cQ, int64(1000))
	aG = av - aw + 1900
	a1 = cR
	goto O
S:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294969296
	ar = 1
	as = 16
	goto Y
T:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	bJ = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bJ)
	goto i
U:
	ao = -1
	goto V
W:
	aq = -4716
	goto X
Z:
	m.StepsLeft = d - 1
	Fn2713(m, b)
	a = m.M
	d = m.StepsLeft
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(bO)
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	bQ = bP & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bQ)
	cO = *(*int64)(unsafe.Add(a, uint32(b)))
	cP = base.I64_rem_s(cO+43200000, int64(86400000))
	K = base.I32_wrap_i64(cP)
	bR = base.I32_div_s(K, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR
	at = 60000
	au = base.I32_div_s(K, at)
	bS = base.I32_rem_s(base.I32_extend16_s(au), int32(60))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_div(base.F64_convert_i32_s(K-au*at), float64(1000))
	goto aa
b:
	goto ae
ad:
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(b2)
	b3 = base.B2i32(i < 3)
	if i < 3 {
		goto af
	}
	az = i
ag:
	aA = 306001
	b4 = base.I32_div_s(az*aA+aA, int32(10000))
	aB = z - b3
	aC = 100
	b5 = base.I32_div_u_s(aB*36525+172251900, aC)
	aD = (aB + 4800) & 65535
	b6 = base.I32_div_u_s(aD, aC)
	b7 = base.I32_div_u_s(aD, int32(400))
	aZ = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(A+b4+b5-b6+b7+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if b8 == 0 {
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+32))
	a0 = base.I64_extend_i32_s(b9*60000+ca*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(c1, float64(1000)), float64(0.5))) + aZ)
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aE == 0 {
		goto b
	}
	aF = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+41)) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aF
	cb = ay&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(cb)
	*(*int64)(unsafe.Add(a, uint32(b))) = a0 - base.I64_extend_i32_s(aE*60000)
	goto b
ab:
	y = 1
	L = 2000
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if bX == 0 {
		i = y
		z = L
		A = y
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bY != 24 {
		i = y
		z = L
		A = 1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	i = y
	z = L
	A = 2
	goto d
af:
	az = i + 12
	goto ag
P:
	aI = 0
	m.StepsLeft = d - 1
	Fn9760(m, 18890732, 18890736, aI, 18890740)
	a = m.M
	d = m.StepsLeft
	cT = int64(*(*int32)(unsafe.Add(a, _consts[48])))
	m.StepsLeft = d - 1
	cc = Fn9759(m, W+cT, aH)
	a = m.M
	d = m.StepsLeft
	if aI <= cc {
		aJ = aH
		goto R
	}
	goto Q
r:
	if s != 0 {
		D = N
		aL = s
		goto w
	}
	P = *(*int32)(unsafe.Add(a, _consts[49]))
	if P == 0 {
		Q = P
		R = s
		goto f
	}
	B = P
	t = b + 48
	goto s
t:
	m.StepsLeft = d - 1
	cg = m.T0[B].(func(*base.Module, int32, int32) int32)(m, b, t)
	a = m.M
	d = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		aQ = c
		aR = B
		aS = t
		aT = 0
		goto h
	}
	C = cg
	goto u
v:
	if C != 0 {
		Q = C
		R = t
		goto f
	}
	e = c
	f = b + 48
	goto e
x:
	aM = cj
	goto y
z:
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aN
	cl = *(*int32)(unsafe.Add(a, uint32(u)))
	E = cl
	F = aN
	goto A
B:
	S = 1
	m.StepsLeft = d - 1
	cn = Fn1729(m, E, 16881460, -1, S, -1)
	a = m.M
	d = m.StepsLeft
	co = m.G1
	if co == S {
		aQ = E
		aR = F
		aS = R
		aT = S
		goto h
	}
	aO = cn
	goto C
D:
	cU = *(*int64)(unsafe.Add(a, uint32(f)))
	cV = *(*int64)(unsafe.Add(a, uint32(f)+24))
	cW = *(*int64)(unsafe.Add(a, uint32(f)+32))
	cX = *(*int64)(unsafe.Add(a, uint32(f)+40))
	a2 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	a3 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*uint32)(unsafe.Add(a, uint32(e)+20)) = uint32(a3)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_wrap_i64(a2) + 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	cr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	cs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O + cs
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cU
	ct = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ct
	cY = *(*int64)(unsafe.Add(a, uint32(e)))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cv = 257
	*(*uint16)(unsafe.Add(a, uint32(e)+41)) = uint16(cv)
	cZ = base.I64_rem_s(cY, int64(1000))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_add(base.F64_mul(base.F64_convert_i64_s(cZ), float64(0.001)), base.F64_convert_i32_s(cu))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(T)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = T
	cx = cw & 252
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(cx)
	aP = T
	goto E
F:
	m.G0 = b + 96
	m.StepsLeft = d
	return U
}
func Fn2816(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aH, aI, aJ, aK, aL, o, aM, aN, aO, aP, aQ, d, W, O, P int32
	var p, aR, aS, aT, aU, aV, aW, aX, e, aY, aZ, t, a0, X, Y, q int32
	var u, Z, a1, a2, v, a3, aa, a4, a5, ab, w, ac, ad, ae, af, ag int32
	var ah, x, ai, a6, aj, y, c, a7, a8, z, a9, ak, al, r, A, am int32
	var ba, bb, B, bc, an, bd, be, ao, C, ap, aq, ar, as, at, au, av int32
	var k, bf, aw, l, D, bg, bh, E, bi, bj, F, bk, bl, bm, Q, bn int32
	var bo, bp, bq, br, ax, ay, az, bs, bt, G, bu, bv, H, bw, bx, I int32
	var by, bz, J, bA, bB, bC, R, bD, bE, bF, bG, bH, aA, aB, aC, bI int32
	var bJ, K, bK, bL, aD, S, T, bM, bN, L, bO, bP, N, bQ, bR, bS int32
	var U, bT, bU, bV, bW, bX, aE, aF, aG, bY, bZ, V, b0, b1, f, g int32
	var h, i, j, b2, b3, b4, b5, b6, b7, s, b8, b9, ca int32
	_, _, _, _, _, _ = bo, bq, bE, bG, bU, bW
	n = 0
	aH = m.G1
	if aH == 2 {
		goto c
	}
	d = l0
	W = n
	O = n
	P = n
	p = n
d:
	aR = m.G1
	if aR == 2 {
		goto e
	}
	e = n
f:
	aY = m.G1
	if aY == 0 {
		goto g
	}
	t = W
h:
	a0 = m.G1
	if a0 == 0 {
		goto i
	}
	X = t
	Y = O
j:
	q = X
	u = Y
	Z = P
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = m.G1
	if a1 == 0 {
		goto l
	}
	v = Z
m:
	a3 = m.G1
	aa = 0
	if base.B2i32(a3 == aa)|base.B2i32(e == aa) != 0 {
		goto n
	}
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	ae = q
	af = u
	ag = v
q:
	ah = ae
	x = af
	ai = ag
r:
	a6 = m.G1
	if a6 == 0 {
		goto s
	}
	y = ah
	c = ai
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	z = y
v:
	a9 = m.G1
	if a9 == 0 {
		goto w
	}
	ak = z
	al = x
x:
	r = ak
	A = al
	am = p
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = m.G1
	if ba == 0 {
		goto z
	}
	B = am
A:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	be = m.G1
	if be == 0 {
		goto D
	}
	ar = r
	as = A
	at = B
E:
	au = ar
	av = as
	k = at
F:
	bf = m.G1
	if bf == 0 {
		goto G
	}
	l = au
	D = av
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	E = D
J:
	bi = m.G1
	if bi == 0 {
		goto K
	}
	F = E
L:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 2) != 0 {
		goto M
	}
	Q = F
N:
	bn = m.G1
	if bn == 0 {
		goto O
	}
	ay = Q
P:
	az = ay
Q:
	bs = m.G1
	if bs == 0 {
		goto R
	}
	G = az
S:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(e == 3) != 0 {
		goto T
	}
U:
	H = G
V:
	bw = m.G1
	if bw == 0 {
		goto W
	}
	I = l
X:
	by = m.G1
	if by == 0 {
		goto Y
	}
	J = I
Z:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 4) != 0 {
		goto aa
	}
	R = J
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
	aB = R
ad:
	aC = aB
ae:
	bI = m.G1
	if bI == 0 {
		goto af
	}
	K = aC
ag:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 5) != 0 {
		goto ah
	}
ai:
	aD = K
	S = H
	T = k
aj:
	bM = m.G1
	if bM == 0 {
		goto ak
	}
	L = aD
al:
	bO = m.G1
	if bO == 0 {
		goto am
	}
	N = L
an:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 6) != 0 {
		goto ao
	}
	U = N
ap:
	bT = m.G1
	if bT == 0 {
		goto aq
	}
	aF = U
ar:
	aG = aF
as:
	bY = m.G1
	if bY == 0 {
		goto at
	}
	V = aG
au:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 7) != 0 {
		goto av
	}
b:
	m.StepsLeft = b
	return
c:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 20
	aL = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = aM
	W = aQ
	O = aN
	P = aO
	p = aP
	goto d
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = j
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = i
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 20
	m.StepsLeft = b
	return
e:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	e = aX
	goto f
g:
	if d == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	t = base.B2i32(aZ <= 0)
	goto h
i:
	if t != 0 {
		ah = t
		x = O
		ai = P
		goto r
	}
	X = d + 40
	Y = 0
	goto j
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	v = a2
	goto m
n:
	m.StepsLeft = b - 1
	Fn2816(m, v)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		f = q
		g = u
		h = v
		i = p
		j = 0
		goto a
	}
	goto o
p:
	ab = q + 4
	w = u + 1
	ac = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ad = base.B2i32(w < ac)
	if w < ac {
		q = ab
		u = w
		Z = ad
		goto k
	}
	ae = ab
	af = w
	ag = ad
	goto q
s:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+32))
	y = base.B2i32(aj == 0)
	c = aj
	goto t
u:
	if y != 0 {
		aD = y
		S = x
		T = p
		goto aj
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = base.B2i32(a8 <= 0)
	goto v
w:
	if z != 0 {
		au = z
		av = x
		k = p
		goto F
	}
	ak = c + 12
	al = 0
	goto x
z:
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	B = bb
	goto A
B:
	m.StepsLeft = b - 1
	Fn2875(m, B)
	a = m.M
	b = m.StepsLeft
	an = 1
	bd = m.G1
	if bd == an {
		f = r
		g = A
		h = c
		i = B
		j = an
		goto a
	}
	goto C
D:
	ao = r + 4
	C = A + 1
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = base.B2i32(C < ap)
	if C < ap {
		r = ao
		A = C
		am = aq
		goto y
	}
	ar = ao
	as = C
	at = aq
	goto E
G:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = aw
	D = base.B2i32(aw == 0)
	goto H
I:
	if D != 0 {
		H = D
		goto V
	}
	bh = *(*int32)(unsafe.Add(a, _consts[29]))
	E = base.B2i32(bh == 0)
	goto J
K:
	if E != 0 {
		az = E
		goto Q
	}
	bj = *(*int32)(unsafe.Add(a, _consts[28]))
	F = bj
	goto L
M:
	m.StepsLeft = b - 1
	bl = m.T0[F].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		f = l
		g = F
		h = c
		i = k
		j = 2
		goto a
	}
	Q = bl
	goto N
O:
	bo = 18699368
	bp = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = bp - Q
	bq = 18699404
	br = *(*int32)(unsafe.Add(a, _consts[31]))
	ax = br - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = ax
	ay = ax
	goto P
R:
	bt = *(*int32)(unsafe.Add(a, _consts[32]))
	G = bt
	goto S
T:
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		f = l
		g = G
		h = c
		i = k
		j = 3
		goto a
	}
	goto U
W:
	bx = *(*int32)(unsafe.Add(a, _consts[29]))
	I = base.B2i32(bx == 0)
	goto X
Y:
	if I != 0 {
		aC = I
		goto ae
	}
	bz = *(*int32)(unsafe.Add(a, _consts[28]))
	J = bz
	goto Z
aa:
	m.StepsLeft = b - 1
	bB = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		f = J
		g = H
		h = c
		i = k
		j = 4
		goto a
	}
	R = bB
	goto ab
ac:
	bE = 18699368
	bF = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = bF - R
	bG = 18699404
	bH = *(*int32)(unsafe.Add(a, _consts[31]))
	aA = bH - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = aA
	aB = aA
	goto ad
af:
	bJ = *(*int32)(unsafe.Add(a, _consts[32]))
	K = bJ
	goto ag
ah:
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		f = K
		g = H
		h = c
		i = k
		j = 5
		goto a
	}
	goto ai
ak:
	bN = *(*int32)(unsafe.Add(a, _consts[29]))
	L = base.B2i32(bN == 0)
	goto al
am:
	if L != 0 {
		aG = L
		goto as
	}
	bP = *(*int32)(unsafe.Add(a, _consts[28]))
	N = bP
	goto an
ao:
	m.StepsLeft = b - 1
	bR = m.T0[N].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		f = N
		g = S
		h = c
		i = T
		j = 6
		goto a
	}
	U = bR
	goto ap
aq:
	bU = 18699368
	bV = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = bV - U
	bW = 18699404
	bX = *(*int32)(unsafe.Add(a, _consts[31]))
	aE = bX - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = aE
	aF = aE
	goto ar
at:
	bZ = *(*int32)(unsafe.Add(a, _consts[32]))
	V = bZ
	goto au
av:
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		f = V
		g = S
		h = c
		i = T
		j = 7
		goto a
	}
	goto b
	goto b
}
func Fn2848(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aZ, a0, a1, a2, a3, p, a4, a5, a6, a7, a8, a9, e, q, h int32
	var am, an, r, ba, bb, bc, bd, be, bf, bg, f, bh, bi, V, bj, c int32
	var w, bk, ao, bl, ap, bm, bn, C, bo, aq, ar, bp, W, s, bq, as int32
	var br, bs, at, D, E, bt, bu, X, au, bv, bw, av, F, bx, Y, by int32
	var bz, bA, bB, bC, G, bD, bE, bF, d, aw, ax, bG, bH, bI, bJ, bK int32
	var bL, bM, H, bN, ay, x, I, bO, az, bP, aA, bQ, bR, Z, bS, aa int32
	var bT, bU, aB, bV, aC, g, bW, bX, bY, aD, bZ, b0, b1, b2, b3, aE int32
	var aF, b4, b5, b6, ab, ac, b7, b8, b9, ca, cb, cc, J, cd, ce, cf int32
	var ad, cg, ae, ch, K, ci, cj, aG, L, ck, af, aH, aI, aJ, cl, aK int32
	var aL, aM, aN, y, N, z, cm, aO, t, A, cn, co, O, cp, cq, P int32
	var cr, cs, ct, ag, cu, cv, cw, cx, cy, aP, aQ, aR, cz, cA, Q, cB int32
	var cC, cD, cE, aS, ah, cF, aT, u, R, ai, aj, cG, cH, S, cI, cJ int32
	var T, cK, cL, cM, ak, cN, cO, cP, cQ, cR, aU, aV, aW, aX, cS, cT int32
	var al, cU, cV, cW, i, j, k, l, n, o, cX, cY, cZ, c0, c1, c2 int32
	var v, c3, c4, c5 int32
	var c6, aY, c7, U int64
	_, _, _, _ = cv, cx, cO, cQ
	B = 0
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	e = l0
	q = l1
	h = l2
	am = B
	an = B
	r = B
g:
	ba = m.G1
	if ba == 2 {
		goto h
	}
	f = B
i:
	bh = m.G1
	if bh == 0 {
		goto j
	}
	c = am
	w = an
k:
	bk = m.G1
	if w != 0 {
		goto l
	}
	ao = 1
m:
	if ao != 0 {
		goto n
	}
	ar = w
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	s = ar
q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	D = q
	E = h
u:
	bt = m.G1
	if bt == 0 {
		goto v
	}
	F = D
w:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	ae = F
y:
	ch = m.G1
	if ch == 0 {
		L = ae
		goto z
	}
	K = ae
c:
	ci = m.G1
	if ci == 0 {
		goto A
	}
	aG = K
B:
	L = aG
z:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	aH = L
	aI = E
	aJ = s
D:
	cl = m.G1
	if cl == 0 {
		goto E
	}
	aL = aH
	aM = aI
	aN = aJ
F:
	y = aL
	N = aM
	z = aN
G:
	cm = m.G1
	if cm == 0 {
		goto H
	}
	t = e
	A = r
I:
	cn = m.G1
	if cn == 0 {
		goto J
	}
	O = N
K:
	cp = m.G1
	if cp == 0 {
		goto L
	}
	P = O
M:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
	ag = P
O:
	cu = m.G1
	if cu == 0 {
		goto P
	}
	aQ = ag
Q:
	aR = aQ
R:
	cz = m.G1
	if cz == 0 {
		goto S
	}
	Q = aR
T:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
V:
	cD = m.G1
	if cD == 0 {
		goto W
	}
	aS = Q
X:
	ah = aS
Y:
	cF = m.G1
	if cF == 0 {
		goto Z
	}
	aT = t
	u = y
	R = ah
	ai = z
	aj = A
aa:
	cG = m.G1
	if cG == 0 {
		goto ab
	}
	S = aT
ac:
	cI = m.G1
	if cI == 0 {
		goto ad
	}
	T = S
ae:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 5) != 0 {
		goto af
	}
	ak = R
ag:
	cN = m.G1
	if cN == 0 {
		goto ah
	}
	aV = T
ai:
	aW = aV
	aX = ak
aj:
	cS = m.G1
	if cS == 0 {
		goto ak
	}
	al = aW
al:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 6) != 0 {
		goto am
	}
b:
	cW = m.G1
	if cW == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
f:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = a4
	q = a9
	h = a5
	am = a6
	an = a7
	r = a8
	goto g
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = o
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 24
	m.StepsLeft = b
	return
h:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	f = bg
	goto i
j:
	bi = m.G0
	V = bi - 112
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = h
	bj = *(*int32)(unsafe.Add(a, _consts[50]))
	c = V
	w = bj
	goto k
l:
	ao = bk
	goto m
n:
	bl = m.G1
	ap = 0
	if base.B2i32(bl == ap)|base.B2i32(f == ap) != 0 {
		goto ap
	}
	C = w
aq:
	bo = m.G1
	if C != 0 {
		goto ar
	}
	aq = 1
as:
	if aq == 0 {
		aH = q
		aI = h
		aJ = C
		goto D
	}
	ar = C
	goto o
ap:
	m.StepsLeft = b - 1
	bm = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		i = e
		j = q
		k = h
		l = w
		n = r
		o = 0
		goto a
	}
	C = bm
	goto aq
ar:
	aq = bo
	goto as
p:
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	s = c + 8
	goto q
r:
	m.StepsLeft = b - 1
	Fn1673(m, s, q, h)
	a = m.M
	b = m.StepsLeft
	as = 1
	br = m.G1
	if br == as {
		i = e
		j = q
		k = h
		l = s
		n = r
		o = as
		goto a
	}
	goto s
t:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = base.B2i32(at == 0)
	E = at
	goto u
v:
	if D != 0 {
		K = D
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(E+bu))) = uint8(X)
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bv = base.B2i32(au == X)
	if au == X {
		K = bv
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	av = bw & 4
	if av != 0 {
		K = av
		goto c
	}
	F = c + 8
	goto w
x:
	Y = 0
	by = m.G1
	if by == 2 {
		goto at
	}
	d = F
	aw = Y
	ax = Y
	aY = 0
au:
	bG = m.G1
	if bG == 2 {
		goto av
	}
	H = Y
aw:
	bN = m.G1
	if bN == 0 {
		goto ax
	}
	x = aw
	I = ax
	U = aY
ay:
	bO = m.G1
	if I != 0 {
		goto az
	}
	az = 1
aA:
	if az != 0 {
		goto aB
	}
	aa = x
aC:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(H == 1) != 0 {
		goto aD
	}
	aC = aa
aE:
	g = aC
aF:
	bW = m.G1
	bX = m.G1
	if bX != 0 {
		goto aG
	}
	if g != 0 {
		goto aH
	}
	b2 = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(b2)
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = base.B2i32(b3 == 0)
aI:
	if aE != 0 {
		goto aJ
	}
	aF = 1
aK:
	if aF != 0 {
		goto aL
	}
aM:
	b6 = m.G1
	if b6 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cg = m.G1
	if cg == 1 {
		i = e
		j = F
		k = E
		l = s
		n = r
		o = 2
		goto a
	}
	ae = ad
	goto y
at:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c6 = *(*int64)(unsafe.Add(a, uint32(G)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d = bD
	aw = bF
	ax = bE
	aY = c6
	goto au
e:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ac
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(J)+12)) = U
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 20
	ad = 0
	goto d
av:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	H = bM
	goto aw
ax:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	c7 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	x = ay
	I = base.B2i32(ay == 0)
	U = c7 + 1
	goto ay
az:
	az = bO
	goto aA
aB:
	bP = m.G1
	aA = 0
	if base.B2i32(bP == aA)|base.B2i32(H == aA) != 0 {
		goto aO
	}
	Z = x
aP:
	bS = m.G1
	if bS == 0 {
		g = Z
		goto aF
	}
	aa = Z
	goto aC
aO:
	m.StepsLeft = b - 1
	bQ = Fn1684(m, x, U)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		ab = x
		ac = 0
		goto e
	}
	Z = bQ
	goto aP
aD:
	m.StepsLeft = b - 1
	bU = Fn1669(m, U)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bV = m.G1
	if bV == aB {
		ab = aa
		ac = aB
		goto e
	}
	aC = bU
	goto aE
aG:
	aE = I
	goto aI
aH:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = bY + 1
	if aD != 0 {
		goto aQ
	}
aR:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	b1 = b0 | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	ad = g
	goto d
aQ:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, g, bZ, aD)
	goto aR
aJ:
	aF = bW
	goto aK
aL:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(H == 2) != 0 {
		goto aS
	}
aT:
	goto aM
aS:
	m.StepsLeft = b - 1
	Fn1680(m, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		ab = g
		ac = 2
		goto e
	}
	goto aT
aN:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	ad = g
	goto d
A:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = cj
	goto B
C:
	af = *(*int32)(unsafe.Add(a, uint32(e)+164))
	if af == 0 {
		aT = e
		u = L
		R = af
		ai = s
		aj = r
		goto aa
	}
	y = L
	N = af
	z = e + 164
	goto G
E:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+164))
	if aK == 0 {
		goto b
	}
	aL = 0
	aM = aK
	aN = e + 164
	goto F
H:
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	t = aO
	A = base.B2i32(aO == 0)
	goto I
J:
	if A != 0 {
		ah = N
		goto Y
	}
	co = *(*int32)(unsafe.Add(a, _consts[29]))
	O = base.B2i32(co == 0)
	goto K
L:
	if O != 0 {
		aR = O
		goto R
	}
	cq = *(*int32)(unsafe.Add(a, _consts[28]))
	P = cq
	goto M
N:
	m.StepsLeft = b - 1
	cs = m.T0[P].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		i = t
		j = y
		k = P
		l = z
		n = A
		o = 3
		goto a
	}
	ag = cs
	goto O
P:
	cv = 18699368
	cw = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = cw - ag
	cx = 18699404
	cy = *(*int32)(unsafe.Add(a, _consts[31]))
	aP = cy - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = aP
	aQ = aP
	goto Q
S:
	cA = *(*int32)(unsafe.Add(a, _consts[32]))
	Q = cA
	goto T
U:
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		i = t
		j = y
		k = Q
		l = z
		n = A
		o = 4
		goto a
	}
	goto V
W:
	cE = *(*int32)(unsafe.Add(a, uint32(z)))
	aS = cE
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(ah))) = y
	goto b
ab:
	if u == 0 {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, _consts[29]))
	S = base.B2i32(cH == 0)
	goto ac
ad:
	if S != 0 {
		aW = S
		aX = R
		goto aj
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[28]))
	T = cJ
	goto ae
af:
	m.StepsLeft = b - 1
	cL = m.T0[T].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = T
		j = u
		k = R
		l = ai
		n = aj
		o = 5
		goto a
	}
	ak = cL
	goto ag
ah:
	cO = 18699368
	cP = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = cP - ak
	cQ = 18699404
	cR = *(*int32)(unsafe.Add(a, _consts[31]))
	aU = cR - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = aU
	aV = aU
	goto ai
ak:
	cT = *(*int32)(unsafe.Add(a, _consts[32]))
	al = cT
	goto al
am:
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		i = al
		j = u
		k = aX
		l = ai
		n = aj
		o = 6
		goto a
	}
	goto b
an:
	m.G0 = c + 112
	goto ao
}
func Fn2879(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aE, aF, aG, aH, aI, s, aJ, aK, aL, aM, N, j, k, l, aN int32
	var aO, aP, aQ, aR, aS, aT, d, aU, n, aV, aW, t, aX, W, aY, aZ int32
	var X, a0, Y, a1, o, u, a2, a3, v, a4, a5, Z, a6, O, a7, a8 int32
	var aa, a9, ba, ab, ac, ad, ae, P, bb, bc, w, bd, be, bf, af, x int32
	var ag, bg, Q, bh, y, c, bi, ah, ai, r, z, aj, bj, bk, A, bl int32
	var bm, bn, ak, B, al, am, an, ao, ap, aq, ar, p, bo, as, q, C int32
	var bp, bq, D, br, bs, E, bt, bu, bv, R, bw, bx, by, bz, bA, at int32
	var au, av, bB, bC, F, bD, bE, G, bF, bG, H, bH, bI, I, bJ, bK int32
	var bL, S, bM, bN, aw, bO, bP, ax, ay, az, aA, T, bQ, bR, J, bS int32
	var bT, bU, aB, U, aC, aD, bV, bW, V, bX, bY, e, f, g, h, i int32
	var bZ, b0, b1, b2, b3, b4, K, b5, b6, b7 int32
	_, _, _, _, _, _ = a8, a9, bx, bz, bN, bO
	L = 0
	aE = m.G1
	if aE == 2 {
		goto c
	}
	N = l0
	j = l1
	k = L
	l = L
d:
	aN = m.G1
	if aN == 2 {
		goto e
	}
	d = L
f:
	aU = m.G1
	if aU != 0 {
		goto g
	}
	n = N - 17
h:
	aV = m.G1
	if aV == 0 {
		goto i
	}
	t = n
j:
	aX = m.G1
	W = 0
	if base.B2i32(aX == W)|base.B2i32(d == W) != 0 {
		goto k
	}
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	X = t
n:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	o = X
	u = j
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	v = u
r:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
	O = v
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	ac = O
	ad = k
v:
	ae = ac
	P = ad
w:
	bb = m.G1
	if bb == 0 {
		goto x
	}
	w = ae
y:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
A:
	bf = m.G1
	if bf == 0 {
		goto B
	}
	af = o
	x = w
	ag = P
C:
	bg = m.G1
	if bg == 0 {
		goto D
	}
	y = af
	c = ag
E:
	bi = m.G1
	if bi == 0 {
		goto F
	}
	ah = y
	ai = x
G:
	r = ah
	z = ai
	aj = l
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = m.G1
	if bj == 0 {
		goto I
	}
	A = aj
J:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(d == 3) != 0 {
		goto K
	}
L:
	bn = m.G1
	if bn == 0 {
		goto M
	}
	an = r
	ao = z
	ap = A
N:
	aq = an
	ar = ao
	p = ap
O:
	bo = m.G1
	if bo == 0 {
		goto P
	}
	q = aq
	C = ar
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
	D = C
S:
	br = m.G1
	if br == 0 {
		goto T
	}
	E = D
U:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
	R = E
W:
	bw = m.G1
	if bw == 0 {
		goto X
	}
	au = R
Y:
	av = au
Z:
	bB = m.G1
	if bB == 0 {
		goto aa
	}
	F = av
ab:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(d == 5) != 0 {
		goto ac
	}
ad:
	G = F
ae:
	bF = m.G1
	if bF == 0 {
		goto af
	}
	H = q
ag:
	bH = m.G1
	if bH == 0 {
		goto ah
	}
	I = H
ai:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(d == 6) != 0 {
		goto aj
	}
	S = I
ak:
	bM = m.G1
	if bM == 0 {
		goto al
	}
	ay = S
	az = G
am:
	aA = ay
	T = az
an:
	bQ = m.G1
	if bQ == 0 {
		goto ao
	}
	J = aA
ap:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(d == 7) != 0 {
		goto aq
	}
ar:
	bU = m.G1
	if bU == 0 {
		goto as
	}
	aB = J
	U = T
	aC = c
	aD = p
at:
	bV = m.G1
	if bV == 0 {
		goto au
	}
	V = aB
av:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(d == 8) != 0 {
		goto aw
	}
b:
	m.StepsLeft = b
	return
c:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	N = aJ
	j = aM
	k = aK
	l = aL
	goto d
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = i
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = h
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	m.StepsLeft = b
	return
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	d = aT
	goto f
g:
	n = N
	goto h
i:
	switch n {
	case 0, 1, 2:
	case 3, 4:
		X = n
		goto n
	case 5, 6:
		af = n
		x = j
		ag = k
		goto C
	case 7:
		aB = n
		U = j
		aC = k
		aD = l
		goto at
	default:
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	t = aW
	goto j
k:
	m.StepsLeft = b - 1
	Fn2816(m, t)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		e = t
		f = j
		g = k
		h = l
		i = 0
		goto a
	}
	goto l
m:
	m.StepsLeft = b
	return
o:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if Y == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[29]))
	o = Y
	u = base.B2i32(a1 == 0)
	goto p
q:
	if u != 0 {
		ae = u
		P = k
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[28]))
	v = a3
	goto r
s:
	m.StepsLeft = b - 1
	a5 = m.T0[v].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	Z = 1
	a6 = m.G1
	if a6 == Z {
		e = o
		f = v
		g = k
		h = l
		i = Z
		goto a
	}
	O = a5
	goto t
u:
	a8 = 18699368
	aa = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = aa - O
	a9 = 18699404
	ba = *(*int32)(unsafe.Add(a, _consts[31]))
	ab = ba - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = ab
	ac = ab
	ad = aa
	goto v
x:
	bc = *(*int32)(unsafe.Add(a, _consts[32]))
	w = bc
	goto y
z:
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		e = o
		f = w
		g = P
		h = l
		i = 2
		goto a
	}
	goto A
B:
	m.StepsLeft = b
	return
D:
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	y = base.B2i32(bh <= 0)
	c = Q
	goto E
F:
	if y != 0 {
		aq = y
		ar = x
		p = l
		goto O
	}
	ah = c + 12
	ai = 0
	goto G
I:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	A = bk
	goto J
K:
	m.StepsLeft = b - 1
	Fn2875(m, A)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		e = r
		f = z
		g = c
		h = A
		i = 3
		goto a
	}
	goto L
M:
	ak = r + 4
	B = z + 1
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = base.B2i32(B < al)
	if B < al {
		r = ak
		z = B
		aj = am
		goto H
	}
	an = ak
	ao = B
	ap = am
	goto N
P:
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = as
	C = base.B2i32(as == 0)
	goto Q
R:
	if C != 0 {
		G = C
		goto ae
	}
	bq = *(*int32)(unsafe.Add(a, _consts[29]))
	D = base.B2i32(bq == 0)
	goto S
T:
	if D != 0 {
		av = D
		goto Z
	}
	bs = *(*int32)(unsafe.Add(a, _consts[28]))
	E = bs
	goto U
V:
	m.StepsLeft = b - 1
	bu = m.T0[E].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		e = q
		f = E
		g = c
		h = p
		i = 4
		goto a
	}
	R = bu
	goto W
X:
	bx = 18699368
	by = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = by - R
	bz = 18699404
	bA = *(*int32)(unsafe.Add(a, _consts[31]))
	at = bA - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = at
	au = at
	goto Y
aa:
	bC = *(*int32)(unsafe.Add(a, _consts[32]))
	F = bC
	goto ab
ac:
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		e = q
		f = F
		g = c
		h = p
		i = 5
		goto a
	}
	goto ad
af:
	bG = *(*int32)(unsafe.Add(a, _consts[29]))
	H = base.B2i32(bG == 0)
	goto ag
ah:
	if H != 0 {
		aA = H
		T = G
		goto an
	}
	bI = *(*int32)(unsafe.Add(a, _consts[28]))
	I = bI
	goto ai
aj:
	m.StepsLeft = b - 1
	bK = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		e = I
		f = G
		g = c
		h = p
		i = 6
		goto a
	}
	S = bK
	goto ak
al:
	bN = 18699368
	aw = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = aw - S
	bO = 18699404
	bP = *(*int32)(unsafe.Add(a, _consts[31]))
	ax = bP - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = ax
	ay = ax
	az = aw
	goto am
ao:
	bR = *(*int32)(unsafe.Add(a, _consts[32]))
	J = bR
	goto ap
aq:
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		e = J
		f = T
		g = c
		h = p
		i = 7
		goto a
	}
	goto ar
as:
	m.StepsLeft = b
	return
au:
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bW
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2875(m, V)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		e = V
		f = U
		g = aC
		h = aD
		i = 8
		goto a
	}
	goto b
	goto b
}
func Fn2999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ag, aL, aM, aN, aO, aP, e, aQ, aR, aS, aT, aU, aV, aW, b, N int32
	var ah, O, i, P, ai, aX, aY, aZ, a0, a1, a2, a3, j, a4, Q, s int32
	var a5, aj, t, R, a6, ak, al, k, am, an, ao, S, ap, aq, T, l int32
	var u, g, v, a7, a8, a9, ba, n, o, bb, ar, bc, as, bd, be, w int32
	var bf, bg, U, bh, V, at, W, x, bi, bj, au, bk, y, bl, bm, av int32
	var z, aw, X, ax, bn, ay, az, aA, A, Y, bo, aB, aC, Z, h, aa int32
	var bp, bq, br, bs, p, q, bt, aD, bu, bv, bw, B, bx, ab, by, ac int32
	var C, bz, bA, bB, D, bC, bD, aE, ad, aF, aG, bE, aH, aI, d, bF int32
	var bG, aJ, bH, E, F, G, H, I, J, bI, bJ, bK, bL, bM, bN, f int32
	var bO, bP, bQ int32
	var bR, r, K, aK, ae, af, L int64
	ag = 0
	aL = m.G1
	if aL == 2 {
		goto f
	}
	b = l0
	N = l1
	ah = l2
	O = l3
	i = l4
	P = l5
	ai = ag
	r = 0
g:
	aX = m.G1
	if aX == 2 {
		goto h
	}
	j = ag
i:
	a4 = m.G1
	if a4 == 0 {
		goto j
	}
	Q = N
	s = ah
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	t = Q
	R = ai
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	T = t
	l = s
	u = O
	g = i
	v = P
o:
	a7 = m.G1
	if a7 == 0 {
		goto p
	}
	n = T
	o = u
q:
	bb = m.G1
	if o != 0 {
		goto r
	}
	ar = 1
s:
	if ar == 0 {
		U = o
		goto c
	}
	bc = m.G1
	as = 0
	if base.B2i32(bc == as)|base.B2i32(j == as) != 0 {
		goto t
	}
	w = o
u:
	bf = m.G1
	if bf == 0 {
		goto v
	}
	U = w
c:
	bh = m.G1
	if bh == 0 {
		goto w
	}
	W = U
	x = v
	K = r
x:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	y = g
z:
	bl = m.G1
	if bl == 0 {
		goto A
	}
	av = n
B:
	z = av
	aw = W
	X = y
	ax = x
	aK = K
C:
	bn = m.G1
	if bn == 0 {
		goto D
	}
	ay = z
	az = l
	aA = aw
	A = X
	Y = ax
	ae = aK
E:
	bo = m.G1
	if bo == 0 {
		goto F
	}
	Z = ay
	h = az
	aa = aA
G:
	bp = m.G1
	if bp == 0 {
		goto H
	}
	p = Z
	q = aa
I:
	bt = m.G1
	if q != 0 {
		goto J
	}
	aD = 1
K:
	if aD == 0 {
		ab = q
		goto d
	}
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(j == 2) != 0 {
		goto L
	}
	B = q
M:
	bx = m.G1
	if bx == 0 {
		goto N
	}
	ab = B
d:
	by = m.G1
	if by == 0 {
		goto O
	}
	C = h
	af = ae
P:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(j == 3) != 0 {
		goto Q
	}
	D = A
R:
	bC = m.G1
	if bC == 0 {
		goto S
	}
	aE = p
T:
	ad = aE
	aF = C
	aG = D
U:
	bE = m.G1
	if bE == 0 {
		goto V
	}
	aI = aF
W:
	d = aI
a:
	bF = m.G1
	if bF == 0 {
		goto X
	}
Y:
	aJ = d
Z:
	bH = m.G1
	if bH == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 36
	aP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bR = *(*int64)(unsafe.Add(a, uint32(e)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = aQ
	N = aW
	ah = aR
	O = aS
	i = aT
	P = aU
	ai = aV
	r = bR
	goto g
b:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = J
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = R
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 36
	m.StepsLeft = c
	return 0
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	j = a3
	goto i
j:
	Q = N & 1
	s = 0
	goto k
l:
	if Q != 0 {
		aJ = s
		goto Z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	t = base.B2i32(aj <= 0)
	R = aj
	goto m
n:
	if t != 0 {
		ay = t
		az = s
		aA = O
		A = i
		Y = P
		ae = r
		goto E
	}
	if i <= 0 {
		goto ab
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = i - 1
	k = al
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k+ak))))
	an = am - 9
	if 23 < uint32(an) {
		goto e
	}
	if int32(1)<<(uint(an)%32)&8388627 == 0 {
		goto e
	}
	if 0 < k {
		k = k - 1
		goto ac
	}
	ao = -1
ad:
	S = 0
	if al == ao {
		d = S
		goto a
	}
	switch am - 46 {
	case 0, 12:
		goto ae
	default:
		d = S
		goto a
	}
ab:
	d = 0
	goto a
e:
	ao = k
	goto ad
ae:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = ap
	l = S
	u = base.B2i32(ap == aq)
	g = aq
	v = ak
	goto o
p:
	if u != 0 {
		a9 = *(*int32)(unsafe.Add(a, _consts[50]))
		ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
		n = ba
		o = a9
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = T
	aw = u
	X = a8
	ax = v
	aK = r
	goto C
r:
	ar = bb
	goto s
t:
	m.StepsLeft = c - 1
	bd = Fn1668(m)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == 1 {
		E = n
		F = l
		G = o
		H = g
		I = v
		L = r
		J = 0
		goto b
	}
	w = bd
	goto u
v:
	bg = base.B2i32(w == 0)
	if w == 0 {
		U = bg
		goto c
	}
	d = 7
	goto a
w:
	if g != 0 {
		goto af
	}
	V = 64
ag:
	at = V << 2
	W = at
	x = V
	K = base.I64_extend_i32_u(at)
	goto x
af:
	V = g << 1
	goto ag
y:
	m.StepsLeft = c - 1
	bj = Fn1672(m, n, K)
	a = m.M
	c = m.StepsLeft
	au = 1
	bk = m.G1
	if bk == au {
		E = n
		F = l
		G = W
		H = g
		I = x
		L = K
		J = au
		goto b
	}
	y = bj
	goto z
A:
	if y != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
		bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
		av = bm
		goto B
	}
	d = 7
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z + 1
	*(*int32)(unsafe.Add(a, uint32(X+z<<2))) = R
	d = l
	goto a
F:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = aB
	h = aC
	aa = base.B2i32(aB == aC)
	goto G
H:
	if aa != 0 {
		br = *(*int32)(unsafe.Add(a, _consts[50]))
		bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
		p = bs
		q = br
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = Z
	aF = h
	aG = bq
	goto U
J:
	aD = bt
	goto K
L:
	m.StepsLeft = c - 1
	bv = Fn1668(m)
	a = m.M
	c = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		E = p
		F = h
		G = q
		H = A
		I = Y
		L = ae
		J = 2
		goto b
	}
	B = bv
	goto M
N:
	if B == 0 {
		ab = B
		goto d
	}
	d = 7
	goto a
O:
	if h != 0 {
		goto ah
	}
	ac = 64
ai:
	C = ac
	af = base.I64_extend_i32_u(ac << 2)
	goto P
ah:
	ac = h << 1
	goto ai
Q:
	m.StepsLeft = c - 1
	bA = Fn1672(m, p, af)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		E = p
		F = C
		G = ab
		H = A
		I = Y
		L = af
		J = 3
		goto b
	}
	D = bA
	goto R
S:
	if D != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
		bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
		aE = bD
		goto T
	}
	d = 7
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad + 1
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(aG+ad<<2))) = aH
	aI = aH
	goto W
X:
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bG + 1
	goto Y
aa:
	m.StepsLeft = c
	return aJ
}
func Fn3212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bs, bt, bu, bv, bw, d, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var l, j, c, ah, aJ, ai, aK, aL, n, bG, bH, bI, bJ, bK, bL, bM int32
	var o, bN, bO, aM, aN, bP, aO, i, C, p, bQ, D, bR, bS, aP, aj int32
	var aQ, bT, bU, E, F, q, G, bV, H, bW, aR, ak, bX, aS, r, bY int32
	var bZ, b0, b1, b2, s, b3, b4, b5, b6, b7, t, k, aT, aU, al, b8 int32
	var b9, ca, cb, cc, cd, ce, I, cf, cg, aV, ch, ci, am, f, cj, J int32
	var ck, aW, cl, cm, K, cn, co, L, cp, cq, aX, cr, an, cs, ct, cu int32
	var ao, ap, aq, cv, aY, cw, cx, cy, ar, as, at, au, av, cz, cA, cB int32
	var cC, cD, cE, u, cF, cG, cH, cI, cJ, aZ, a0, a1, v, N, a2, O int32
	var w, a3, cK, a4, cL, cM, a5, cN, a6, aw, x, P, y, cO, ax, cP int32
	var cQ, Q, cR, a7, a8, cS, a9, ay, az, R, ba, aA, cT, cU, bb, bc int32
	var z, bd, be, S, bf, T, A, bg, cV, aB, cW, cX, bh, cY, U, B int32
	var V, W, cZ, c0, c1, X, c2, bi, bj, c3, aC, bk, aD, aE, bl, bm int32
	var bn, c4, bo, c5, c6, aF, aG, c7, c8, aH, bp, c9, aI, da, bq, Y int32
	var db, br, g, dc, Z, aa, ab, ac, ad, ae, af, ag, dd, de, df, dg int32
	var dh, di, e, dj, dk, dl int32
	_ = cw
	h = 0
	bs = m.G1
	if bs == 2 {
		goto i
	}
	l = l0
	j = l1
	c = l2
	ah = h
	aJ = h
	ai = h
	aK = h
	aL = h
	n = h
j:
	bG = m.G1
	if bG == 2 {
		goto k
	}
	o = h
l:
	bN = m.G1
	if bN == 0 {
		goto m
	}
	i = aJ
	C = aK
	p = aL
n:
	bQ = m.G1
	if bQ == 0 {
		goto o
	}
	E = l
	F = ah
	q = ai
	G = C
p:
	bV = m.G1
	if bV == 0 {
		goto q
	}
	H = E
r:
	bW = m.G1
	if H != 0 {
		goto s
	}
	aR = 1
t:
	ak = 0
	bX = m.G1
	if base.B2i32(bX == ak)|base.B2i32(o == ak) != 0 {
		goto u
	}
	aS = ak
v:
	if aS != 0 {
		goto w
	}
x:
	cJ = m.G1
	if cJ == 0 {
		goto y
	}
	a0 = F
	a1 = i
	v = G
	N = n
z:
	a2 = H
	O = a0
	w = a1
	a3 = q
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = m.G1
	if cK == 0 {
		goto B
	}
	aw = a2
	x = O
	P = w
	y = a3
C:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(o == 1) != 0 {
		goto D
	}
	Q = aw
E:
	cR = m.G1
	if cR == 0 {
		goto F
	}
	a8 = Q
G:
	cS = m.G1
	if cS == 0 {
		Y = x
		goto c
	}
	a9 = a8
	ay = x
	az = P
	R = y
	ba = v
	aA = N
H:
	cT = m.G1
	if cT == 0 {
		goto I
	}
	bc = a9
	z = j
	bd = ay
	be = az
	S = ba
J:
	bf = bc
	T = bd
	A = be
	bg = R
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = m.G1
	if cV == 0 {
		goto L
	}
	U = bf
	B = T
	V = A
	W = bg
M:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(o == 2) != 0 {
		goto N
	}
	X = U
O:
	c2 = m.G1
	if c2 == 0 {
		goto P
	}
	bj = X
Q:
	c3 = m.G1
	if c3 == 0 {
		Y = B
		goto c
	}
	aC = bj
	bk = z
	aD = B
	aE = V
	bl = W
	bm = S
	bn = aA
R:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(o == 3) != 0 {
		goto S
	}
T:
	c6 = m.G1
	if c6 == 0 {
		goto U
	}
	aF = aD
	aG = aE
V:
	c7 = m.G1
	if c7 == 0 {
		goto W
	}
	Y = aF
c:
	db = m.G1
	if db != 0 {
		goto X
	}
	br = 6
Y:
	g = br
a:
	dc = m.G1
	if dc == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 36
	bw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = bx
	j = bF
	c = by
	ah = bz
	aJ = bA
	ai = bB
	aK = bC
	aL = bD
	n = bE
	goto j
b:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = ag
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = af
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 36
	m.StepsLeft = b
	return 0
k:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	o = bM
	goto l
m:
	bO = m.G0
	aM = bO - 16
	m.G0 = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN&8192 != 0 {
		goto aa
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aO = bP
ab:
	i = aO
	C = base.B2i32(2 <= uint32(l))
	p = aM
	goto n
aa:
	aO = int32(uint32(aN)>>15) & 127
	goto ab
o:
	if C != 0 {
		aC = l
		bk = j
		aD = ah
		aE = i
		bl = ai
		bm = C
		bn = n
		goto R
	}
	D = 0
	bR = base.B2i32(i == D)
	if i == D {
		g = D
		goto a
	}
	bS = m.G0
	aP = 16
	aj = bS - aP
	m.G0 = aj
	aQ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aQ
	bT = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	bU = Fn8588(m, bT)
	a = m.M
	b = m.StepsLeft
	m.G0 = aj + aP
	E = base.B2i32(l == 0)
	F = D
	q = base.B2i32(bU != 0)
	G = bR
	goto p
q:
	if E != 0 {
		a9 = E
		ay = F
		az = i
		R = q
		ba = G
		aA = n
		goto H
	}
	H = base.B2i32(q == 0)
	goto r
s:
	aR = bW
	goto t
u:
	aS = aR
	goto v
w:
	r = 0
	bY = m.G1
	if bY == 2 {
		goto ac
	}
	t = 16898753
	k = r
	aT = r
	aU = r
	al = r
ad:
	b8 = m.G1
	if b8 == 2 {
		goto ae
	}
	I = r
af:
	cf = m.G1
	if cf == 0 {
		goto ag
	}
	am = aT
	f = aU
ah:
	cj = m.G1
	if cj == 0 {
		goto ai
	}
	J = am
aj:
	ck = m.G1
	aW = 0
	if base.B2i32(ck == aW)|base.B2i32(I == aW) != 0 {
		goto ak
	}
	K = J
al:
	cn = m.G1
	if cn == 0 {
		goto am
	}
	L = al
an:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(I == 1) != 0 {
		goto ao
	}
	an = k
ap:
	cs = m.G1
	if cs == 0 {
		goto aq
	}
	ao = t
	ap = an
	aq = K
ar:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(I == 2) != 0 {
		goto as
	}
e:
	cy = m.G1
	if cy == 0 {
		goto at
	}
f:
	cI = m.G1
	if cI == 1 {
		Z = H
		aa = j
		ab = F
		ac = i
		ad = q
		ae = G
		af = n
		ag = 0
		goto b
	}
	goto x
ac:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 20
	b2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(s)))
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = b3
	k = b7
	aT = b4
	aU = b5
	al = b6
	goto ad
d:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = av
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = au
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
	goto f
ae:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	I = ce
	goto af
ag:
	cg = m.G0
	aV = cg - 16
	m.G0 = aV
	m.StepsLeft = b - 1
	ch = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	am = base.B2i32(ci == 2)
	f = aV
	goto ah
ai:
	if am != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	J = f + 8
	goto aj
ak:
	m.StepsLeft = b - 1
	cl = Fn8830(m, J)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		ar = t
		as = k
		at = J
		au = al
		av = 0
		goto d
	}
	K = cl
	goto al
am:
	co = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = co
	goto an
ao:
	m.StepsLeft = b - 1
	cq = Fn4000(m, 0, K, L, t, k)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cr = m.G1
	if cr == aX {
		ar = t
		as = k
		at = K
		au = L
		av = aX
		goto d
	}
	an = cq
	goto ap
aq:
	ct = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = an
	cu = *(*int32)(unsafe.Add(a, _consts[52]))
	ao = ct
	ap = cu
	aq = f + 12
	goto ar
as:
	aY = 1
	m.StepsLeft = b - 1
	cw = Fn8712(m, ao, ap, aY, aq)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == aY {
		ar = ao
		as = ap
		at = aq
		au = L
		av = 2
		goto d
	}
	goto e
at:
	m.G0 = f + 16
	goto f
y:
	aZ = 0
	a0 = aZ
	a1 = aZ
	v = c + 12
	N = c + 20
	goto z
B:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4&8192 == 0 {
		goto au
	}
	if uint32(w) < uint32(int32(uint32(a4)>>15)&127) {
		a5 = v
		goto g
	}
	g = 0
	goto a
g:
	cN = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+O)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	aw = a6
	x = O + 4
	P = w + 1
	y = cN
	goto C
av:
	cM = *(*int32)(unsafe.Add(a, uint32(N)))
	a5 = cM
	goto g
au:
	cL = *(*int32)(unsafe.Add(a, uint32(v)))
	if w < cL {
		goto av
	}
	g = 0
	goto a
D:
	ax = 1
	m.StepsLeft = b - 1
	cP = Fn8625(m, y, 141, ax, p)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == ax {
		Z = aw
		aa = j
		ab = x
		ac = P
		ad = y
		ae = v
		af = N
		ag = ax
		goto b
	}
	Q = cP
	goto E
F:
	a7 = base.B2i32(Q&-3 == 0)
	if Q&-3 == 0 {
		a2 = a7
		O = x
		w = P
		a3 = y
		goto A
	}
	a8 = a7
	goto G
I:
	cU = base.B2i32(R == 0)
	if R == 0 {
		aF = ay
		aG = az
		goto V
	}
	bb = 0
	bc = cU
	z = c + 12
	bd = bb
	be = bb
	S = c + 20
	goto J
L:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&8192 == 0 {
		goto aw
	}
	if uint32(A) < uint32(int32(uint32(aB)>>15)&127) {
		bh = z
		goto h
	}
	g = 0
	goto a
h:
	cY = *(*int32)(unsafe.Add(a, uint32(bh+T)))
	U = cY
	B = T + 4
	V = A + 1
	W = aB
	goto M
ax:
	cX = *(*int32)(unsafe.Add(a, uint32(S)))
	bh = cX
	goto h
aw:
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	if A < cW {
		goto ax
	}
	g = 0
	goto a
N:
	m.StepsLeft = b - 1
	c0 = Fn8777(m, U)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		Z = U
		aa = z
		ab = B
		ac = V
		ad = W
		ae = S
		af = aA
		ag = 2
		goto b
	}
	X = c0
	goto O
P:
	bi = base.B2i32(X&-3 == 0)
	if X&-3 == 0 {
		bf = bi
		T = B
		A = V
		bg = W
		goto K
	}
	bj = bi
	goto Q
S:
	bo = 1
	m.StepsLeft = b - 1
	Fn8601(m, aC, 0, bo)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == bo {
		Z = aC
		aa = bk
		ab = aD
		ac = aE
		ad = bl
		ae = bm
		af = bn
		ag = 3
		goto b
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if aG <= 0 {
		g = aF
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = 0
	bp = aG
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c8&8192 == 0 {
		goto az
	}
	aI = c + 12
aA:
	da = *(*int32)(unsafe.Add(a, uint32(aH+aI)))
	if da&-3 != 0 {
		Y = aI
		goto c
	}
	bq = bp - 1
	if bq != 0 {
		aH = aH + 4
		bp = bq
		goto ay
	}
	g = 0
	goto a
az:
	c9 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aI = c9
	goto aA
X:
	br = Y
	goto Y
Z:
	m.G0 = p + 16
	m.StepsLeft = b
	return g
}
func Fn3275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, ap, aq, ar, as, at, q, au, av, aw, ax, ay, az, n, c, u int32
	var o, G, X, aA, aB, aC, aD, aE, aF, aG, e, aH, aI, Y, v, d int32
	var aJ, t, aK, Z, aL, w, H, aM, aa, ab, aN, aO, ac, I, aP, aQ int32
	var x, aR, ad, aS, aT, r, f, aU, aV, ae, g, af, ag, aW, aX, y int32
	var aY, aZ, a0, ah, a1, a2, z, a3, a4, a5, p, a6, ai, J, K, a7 int32
	var a8, A, a9, ba, bb, aj, L, N, bc, bd, B, be, bf, bg, ak, O int32
	var P, bh, bi, C, D, bj, bk, bl, al, am, Q, R, bm, bn, E, F int32
	var bo, bp, bq, S, T, an, ao, br, bs, U, V, bt, bu, bv, h, i int32
	var j, k, l, bw, bx, by, bz, bA, bB, s, bC, bD, bE int32
	W = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	n = l0
	c = l1
	u = l2
	o = l3
	G = l4
	X = W
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	e = W
g:
	aH = m.G1
	if aH == 0 {
		goto h
	}
	v = G
	d = X
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	t = v
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	w = n
	H = t
m:
	aM = m.G1
	aa = 0
	if base.B2i32(aM == aa)|base.B2i32(e == aa) != 0 {
		goto n
	}
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
	ac = w
	I = H
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	x = ac
s:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	r = x
	f = I
b:
	aU = m.G1
	aV = m.G1
	if aV != 0 {
		goto w
	}
	ae = int32(uint32(o)>>4) & 7
	g = ae
	af = base.B2i32(uint32(ae-1) < 2)
x:
	if af != 0 {
		goto y
	}
	ag = 1
z:
	if ag == 0 {
		p = r
		goto c
	}
	aW = m.G1
	if aW == 0 {
		goto A
	}
	y = r
B:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
D:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	ah = y
F:
	a1 = m.G1
	if a1 == 0 {
		goto G
	}
	z = ah
H:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
J:
	a5 = m.G1
	if a5 == 0 {
		goto K
	}
	p = z
c:
	a6 = m.G1
	if a6 == 0 {
		goto L
	}
	ai = p
	J = g
	K = f
M:
	a7 = m.G1
	if a7 == 0 {
		goto N
	}
	A = ai
O:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	bb = m.G1
	if bb == 0 {
		goto R
	}
	aj = A
	L = J
	N = K
S:
	bc = m.G1
	if bc == 0 {
		goto T
	}
	B = aj
U:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
W:
	bg = m.G1
	if bg == 0 {
		goto X
	}
	ak = B
	O = L
	P = N
Y:
	bh = m.G1
	if bh == 0 {
		goto Z
	}
	C = ak
	D = c
aa:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	bl = m.G1
	if bl == 0 {
		goto ad
	}
	al = C
	am = D
	Q = O
	R = P
ae:
	bm = m.G1
	if bm == 0 {
		goto af
	}
	E = al
	F = am
ag:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 7) != 0 {
		goto ah
	}
ai:
	bq = m.G1
	if bq == 0 {
		goto aj
	}
	S = E
	T = F
	an = Q
	ao = R
ak:
	br = m.G1
	if br == 0 {
		goto al
	}
	U = S
	V = T
am:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
ao:
	bv = m.G1
	if bv == 0 {
		goto ap
	}
	m.StepsLeft = b
	return
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	av = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+16))
	az = *(*int32)(unsafe.Add(a, uint32(q)+20))
	n = au
	c = av
	u = aw
	o = ax
	G = ay
	X = az
	goto e
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = l
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = d
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 24
	m.StepsLeft = b
	return
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	e = aG
	goto g
h:
	aI = m.G0
	Y = aI + -64
	m.G0 = Y
	v = (G ^ -1) & o
	d = Y
	goto i
j:
	if v != 0 {
		ai = n
		J = o
		K = v
		goto M
	}
	t = o & 3
	goto k
l:
	switch t {
	case 0:
	default:
		r = n
		f = t
		goto b
	case 3:
		ac = n
		I = t
		goto q
	}
	Z = base.B2i32(uint32(n) < 2)
	if uint32(n) < 2 {
		r = n
		f = Z
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, _consts[8]))
	w = aL
	H = Z
	goto m
n:
	ab = 0
	m.StepsLeft = b - 1
	Fn3993(m, w, 16901899, ab)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		h = w
		i = c
		j = o
		k = H
		l = ab
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aQ = *(*int32)(unsafe.Add(a, _consts[8]))
	x = aQ
	goto s
t:
	m.StepsLeft = b - 1
	Fn3993(m, x, 16830040, 0)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aS = m.G1
	if aS == ad {
		h = x
		i = c
		j = o
		k = I
		l = ad
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	g = o
	af = f
	goto x
y:
	ag = aU
	goto z
A:
	switch g {
	case 0:
	default:
		ah = r
		goto F
	case 4:
		p = r
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, _consts[8]))
	y = aX
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, y, 16901874, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		h = y
		i = c
		j = g
		k = f
		l = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	z = a2
	goto H
I:
	m.StepsLeft = b - 1
	Fn3993(m, z, 16830018, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		h = z
		i = c
		j = g
		k = f
		l = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if c == 0 {
		aj = p
		L = g
		N = f
		goto S
	}
	if c < 0 {
		ak = p
		O = g
		P = f
		goto Y
	}
	if uint32(c) <= uint32(int32(uint32(u)>>3)) {
		al = p
		am = c
		Q = g
		R = f
		goto ae
	}
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(c)*base.I64_extend_i32_u(p))>>32)) != 0 {
		S = p
		T = c
		an = g
		ao = f
		goto ak
	}
	m.G0 = d - -64
	m.StepsLeft = b
	return
N:
	a8 = *(*int32)(unsafe.Add(a, _consts[8]))
	A = a8
	goto O
P:
	m.StepsLeft = b - 1
	Fn3993(m, A, 16902028, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		h = A
		i = c
		j = J
		k = K
		l = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	bd = *(*int32)(unsafe.Add(a, _consts[8]))
	B = bd
	goto U
V:
	m.StepsLeft = b - 1
	Fn3993(m, B, 16784247, d)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		h = B
		i = c
		j = L
		k = N
		l = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	bi = *(*int32)(unsafe.Add(a, _consts[8]))
	C = bi
	D = d + 16
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3993(m, C, 16784225, D)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		h = C
		i = D
		j = O
		k = P
		l = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = u
	bn = *(*int32)(unsafe.Add(a, _consts[8]))
	E = bn
	F = d + 48
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3993(m, E, 16784206, F)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		h = E
		i = F
		j = Q
		k = R
		l = 7
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = T
	bs = *(*int32)(unsafe.Add(a, _consts[8]))
	U = bs
	V = d + 32
	goto am
an:
	m.StepsLeft = b - 1
	Fn3993(m, U, 16784269, V)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		h = U
		i = V
		j = an
		k = ao
		l = 8
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3311(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aT, aU, aV, aW, aX, c, aY, aZ, a0, a1, a2, a3, a4, a5, h int32
	var d, ac, ad, ae, C, q, D, a6, a7, a8, a9, ba, bb, bc, r, bd int32
	var be, E, F, bf, bg, af, ag, G, s, t, o, bh, ah, bi, u, v int32
	var bj, ai, H, bk, bl, i, bm, aj, bn, ak, p, e, bo, bp, al, w int32
	var x, j, bq, br, am, bs, k, bt, bu, bv, l, I, J, an, K, y int32
	var z, ao, L, N, bw, ap, aq, ar, O, as, at, au, av, P, aw, Q int32
	var ax, R, n, ay, az, aA, aB, aC, A, B, aD, aE, aF, aG, aH, bx int32
	var S, aI, aJ, aK, aL, by, bz, bA, aM, T, bB, U, V, W, X, Y int32
	var Z, aa, ab, bC, bD, bE, bF, bG, bH, f, bI, bJ, bK int32
	var aN, aO, bL, aP, aQ, aR, aS int64
	g = 0
	aT = m.G1
	if aT == 2 {
		goto g
	}
	h = l0
	d = l1
	ac = g
	ad = g
	ae = g
	C = g
	q = g
	D = g
h:
	a6 = m.G1
	if a6 == 2 {
		goto i
	}
	r = g
j:
	bd = m.G1
	if bd == 0 {
		goto k
	}
	G = h
	s = ac
	t = ad
	o = ae
l:
	bh = m.G1
	if bh == 0 {
		goto m
	}
	u = G
	v = s
n:
	bj = m.G1
	ai = 0
	if base.B2i32(bj == ai)|base.B2i32(r == ai) != 0 {
		goto o
	}
	i = u
p:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	p = i
	e = v
r:
	bo = m.G1
	if bo == 0 {
		goto s
	}
	w = t
	x = C
	j = D
t:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
	k = q
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	S = p
	aI = d
	aJ = e
	aK = w
	aL = x
x:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(r == 2) != 0 {
		goto y
	}
	aM = S
z:
	T = aM
b:
	bB = m.G1
	if bB == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 32
	aX = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aY
	d = a5
	ac = aZ
	ad = a0
	ae = a1
	C = a2
	q = a3
	D = a4
	goto h
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ab
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aa
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 32
	m.StepsLeft = b
	return 0
i:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	r = bc
	goto j
k:
	be = m.G0
	E = be - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = h
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if F&16384 == 0 {
		goto B
	}
	af = int32(uint32(F)>>15) & 511
	ag = h + 12
C:
	G = ag
	s = af
	t = F
	o = E
	goto l
B:
	bf = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(h+16)))
	af = bf
	ag = bg
	goto C
m:
	if s != 0 {
		p = G
		e = s
		goto r
	}
	if !(uint32(d) <= 1073741823) {
		bi = *(*int32)(unsafe.Add(a, _consts[13]))
		u = bi
		v = 1
		goto n
	}
	ah = 1
	T = d<<(uint(ah)%32) | ah
	goto b
o:
	H = 1
	m.StepsLeft = b - 1
	bk = Fn3252(m, u, H, H)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == H {
		U = u
		V = d
		W = v
		X = t
		Y = C
		Z = q
		aa = D
		ab = 0
		goto a
	}
	i = bk
	goto p
q:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if aj&16384 != 0 {
		goto D
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = d
	ak = v
E:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = ak
	T = i
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(i))) = aj&-16744449 | 32768
	ak = 1073741824
	goto E
s:
	bp = *(*int32)(unsafe.Add(a, _consts[13]))
	al = 1
	w = int32(uint32(t)>>13) & al
	x = bp
	j = e + al
	goto t
u:
	m.StepsLeft = b - 1
	br = Fn3252(m, x, j, w)
	a = m.M
	b = m.StepsLeft
	am = 1
	bs = m.G1
	if bs == am {
		U = p
		V = d
		W = e
		X = w
		Y = x
		Z = q
		aa = j
		ab = am
		goto a
	}
	k = br
	goto v
w:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if bu&64 != 0 {
		goto F
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k+16)))
	l = bv
G:
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	J = I + d
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	aN = base.I64_extend_i32_u(base.B2i32(uint32(J) < uint32(I)))
	if e < 2 {
		goto H
	}
	an = 4
	K = 1
	y = p + an
	z = l + an
	aO = aN
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 0 {
		goto J
	}
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	aP = bL + 1
	*(*uint32)(unsafe.Add(a, uint32(z))) = uint32(aP)
	as = 4
	at = y + as
	au = z + as
	aQ = int64(uint64(aP) >> 32)
	av = K + 1
	if e != av {
		K = av
		y = at
		z = au
		aO = aQ
		goto I
	}
	P = at
	aw = e
	Q = au
	aR = aQ
	ax = 0
K:
	R = ax
	n = aw
	aS = aR
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 0 {
		goto L
	}
	if aS == 0 {
		goto M
	}
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(l+n<<2))) = ay
	R = 0
	n = n + ay
	aS = 0
	goto c
F:
	l = k + 12
	goto G
d:
	aH = o + 12
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aH
	bx = *(*int32)(unsafe.Add(a, uint32(aH)))
	S = bx
	aI = aE
	aJ = aF
	aK = aG
	aL = l
	goto x
e:
	A = az
	B = aB
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B != 0 {
		goto N
	}
	if j <= A {
		aE = aA
		aF = B
		aG = aC
		goto d
	}
	B = 1
	goto f
H:
	P = J
	aw = 1
	Q = I
	aR = aN
	ax = 1
	goto K
J:
	ao = K
	L = y
	N = z
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bw
	ap = 4
	aq = L + ap
	ar = N + ap
	O = ao + 1
	if O < e {
		ao = O
		L = aq
		N = ar
		goto O
	}
	az = O
	aA = aq
	aB = 0
	aC = ar
	goto e
L:
	if j <= n {
		aE = P
		aF = n
		aG = Q
		goto d
	}
	R = 1
	goto c
M:
	az = n
	aA = P
	aB = 1
	aC = Q
	goto e
N:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(l+A<<2))) = aD
	A = A + 1
	B = aD
	goto f
y:
	m.StepsLeft = b - 1
	bz = Fn3267(m, k)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		U = S
		V = aI
		W = aJ
		X = aK
		Y = aL
		Z = k
		aa = j
		ab = 2
		goto a
	}
	aM = bz
	goto z
A:
	m.G0 = o + 16
	m.StepsLeft = b
	return T
}
func Fn3427(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dQ, dR, dS, dT, dU, A, dV, dW, dX, dY, dZ, d0, d, e, bQ int32
	var B, bR, I, d1, d2, d3, d4, d5, d6, d7, c, d8, bS, bT, aO, q int32
	var d9, bU, ac, ea, eb, ec, ed, ee, J, ef, eg, eh, ei, ej, t, K int32
	var bV, bW, bX, ek, el, em, en, eo, ep, eq, ad, er, es, bY, bZ, L int32
	var ae, N, et, b0, eu, b1, ev, ew, af, ex, ey, ez, ag, aP, eA, C int32
	var eB, eC, b2, eD, aQ, eE, b3, eF, eG, eH, b4, eI, aR, eJ, b5, ah int32
	var eK, aS, aT, aU, eL, eM, eN, eO, eP, eQ, O, eR, eS, eT, b6, eU int32
	var aV, eV, eW, P, b7, eX, eY, eZ, e0, e1, e2, b8, e3, e4, ai, aW int32
	var e5, e6, e7, e8, e9, fa, fb, fc, b9, ca, aX, fd, fe, cb, ff, fg int32
	var fh, fi, fj, fk, fl, cc, fm, fn, fo, cd, ce, fp, f, fq, cf, fr int32
	var cg, ch, ci, aj, fs, aY, Q, ft, aZ, cj, fu, fv, a0, ck, fw, fx int32
	var a1, cl, fy, fz, cm, ak, fA, a2, a3, cn, R, al, fB, co, a4, fC int32
	var cp, a5, am, a6, a7, a8, an, fD, fE, fF, p, g, cq, cr, cs, fG int32
	var fH, fI, a9, S, u, fJ, ao, fK, ba, fL, fM, fN, fO, fP, ct, fQ int32
	var fR, cu, cv, fS, fT, fU, fV, fW, fX, fY, cw, fZ, f0, cx, f1, ap int32
	var aq, f2, f3, cy, ar, f4, cz, f5, f6, cA, bb, f7, f8, f9, ga, gb int32
	var gc, gd, cB, ge, gf, gg, cC, gh, as, gi, cD, T, bc, gj, bd, gk int32
	var gl, gm, gn, gp, cE, gq, gr, cF, cG, gs, gt, gu, gv, gw, gx, gy int32
	var cH, gz, gA, cI, gB, at, au, gC, gD, cJ, av, gE, cK, gF, gG, cL int32
	var be, gH, gI, gJ, gK, gL, gM, gN, cM, gO, gP, gQ, cN, gR, bf, gS int32
	var bg, bh, gT, bi, gU, gV, gW, gX, gY, cO, gZ, g0, cP, cQ, g1, g2 int32
	var g3, g4, g5, g6, g7, cR, g8, g9, cS, ha, aw, ax, hb, hc, cT, ay int32
	var hd, cU, he, hf, cV, bj, hg, hh, hi, hj, hk, hl, hm, cW, hn, ho int32
	var hp, cX, hq, bk, hr, hs, cY, U, D, ht, az, hu, hv, hw, r, hx int32
	var E, hy, aA, hz, hA, hB, hC, hD, bl, hE, hF, hG, v, bm, bn, hH int32
	var hI, hJ, hK, hL, hM, hN, bo, hO, cZ, hP, hQ, w, hR, bp, hS, bq int32
	var c0, c1, c2, c3, c4, c5, c6, c7, aB, c8, hT, br, hU, hV, c9, hW int32
	var hX, da, db, dc, dd, hY, hZ, h0, h1, h2, h3, bs, h4, h5, h6, de int32
	var h7, V, h8, h9, df, ia, ib, ic, id, ie, aC, ig, ih, ii, ij, aD int32
	var x, aE, dg, ik, il, im, in, io, ip, iq, bt, ir, is, dh, W, it int32
	var di, iu, iv, iw, ix, bu, iy, iz, dj, bv, iA, iB, dk, iC, iD, dl int32
	var dm, dn, iE, iF, iG, iH, iI, iJ, aF, iK, iL, iM, iN, iO, aG, iP int32
	var bw, X, iQ, bx, do, iR, iS, by, dp, iT, iU, bz, dq, iV, iW, dr int32
	var aH, iX, bA, ds, aI, iY, iZ, bB, bC, h, bD, bE, i0, i1, i2, i3 int32
	var i4, i5, i6, i7, dt, i8, i9, F, du, ja, Y, dv, aJ, dw, dx, dy int32
	var jb, jc, s, aK, jd, je, dz, jf, bF, bG, jg, bH, dA, jh, dB, dC int32
	var ji, jj, jk, jl, jm, jn, jo, jp, jq, dD, Z, y, dE, bI, jr, aL int32
	var js, bJ, aa, jt, bK, dF, ju, jv, bL, dG, jw, jx, bM, dH, jy, jz int32
	var dI, aM, bN, bO, dJ, jA, jB, z, dK, ab, aN, jC, dL, bP, jD, dM int32
	var dN, dO, jE, jF, jG, i, j, k, l, n, o, jH, jI, jJ, jK, jL int32
	var jM, G, jN, jO, jP int32
	var dP int64
	_ = iB
	H = 0
	dQ = m.G1
	if dQ == 2 {
		goto H
	}
	d = l0
	e = l1
	bQ = H
	B = H
	bR = H
	I = H
I:
	d1 = m.G1
	if d1 == 2 {
		goto J
	}
	c = H
K:
	d8 = m.G1
	if d8 == 0 {
		goto L
	}
	aO = bQ
	q = bR
M:
	d9 = m.G1
	bU = 0
	if base.B2i32(d9 == bU)|base.B2i32(c == bU) != 0 {
		goto N
	}
	aV = aO
O:
	eV = m.G1
	eW = m.G1
	if eW != 0 {
		goto P
	}
	P = base.B2i32(aV == 0)
Q:
	if P != 0 {
		goto R
	}
	b7 = 1
S:
	if b7 != 0 {
		goto T
	}
	p = d
	g = e
	cq = P
	cr = B
	cs = I
U:
	fG = m.G1
	if fG == 0 {
		goto V
	}
	a9 = cq
	S = cr
	u = cs
W:
	fJ = m.G1
	if fJ == 0 {
		goto X
	}
	ao = a9
Y:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(c == 3) != 0 {
		goto Z
	}
	as = S
aa:
	gi = m.G1
	if gi == 0 {
		goto ab
	}
	T = ao
	bc = as
ac:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(c == 4) != 0 {
		goto ad
	}
	bf = bc
ae:
	gS = m.G1
	if gS == 0 {
		goto af
	}
	bh = bf
ag:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(c == 5) != 0 {
		goto ah
	}
	bk = T
ai:
	hr = m.G1
	if hr == 0 {
		goto aj
	}
	cY = bk
ak:
	U = cY
	D = bh
e:
	ht = m.G1
	if ht != 0 {
		goto al
	}
	az = U & 1
am:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(c == 6) != 0 {
		goto an
	}
	r = az
ao:
	hx = m.G1
	if hx != 0 {
		goto ap
	}
	E = r + 32
aq:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(c == 7) != 0 {
		goto ar
	}
	V = D
as:
	h8 = m.G1
	if h8 == 0 {
		goto at
	}
au:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(c == 8) != 0 {
		goto av
	}
aw:
	iO = m.G1
	if iO == 0 {
		goto ax
	}
	aI = g
ay:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(c == 9) != 0 {
		goto az
	}
aA:
	bB = p
	bC = aI
	h = r
	bD = V
	bE = E
aB:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(c == 10) != 0 {
		goto aC
	}
aD:
	jq = m.G1
	if jq == 0 {
		goto aE
	}
	dD = bB
	Z = bC
	y = h
	dE = bD
	bI = bE
aF:
	jr = m.G1
	if jr == 0 {
		goto aG
	}
	dO = dD
aH:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(c == 11) != 0 {
		goto aI
	}
aJ:
	jG = m.G1
	if jG == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 24
	dU = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(A)))
	dW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(A)+20))
	d0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = dV
	e = d0
	bQ = dW
	B = dX
	bR = dY
	I = dZ
	goto I
a:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = o
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 4
	jM = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = n
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 24
	m.StepsLeft = b
	return 0
J:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	c = d7
	goto K
L:
	bS = m.G0
	bT = bS - 32
	m.G0 = bT
	aO = bS
	q = bT
	goto M
N:
	ac = 0
	ea = m.G1
	if ea == 2 {
		goto aL
	}
	t = d
	K = e
	bV = ac
	bW = ac
	bX = ac
aM:
	ek = m.G1
	if ek == 2 {
		goto aN
	}
	ad = ac
aO:
	er = m.G1
	if er == 0 {
		goto aP
	}
	L = bV
	ae = bW
	N = bX
aQ:
	et = m.G1
	if ae != 0 {
		goto aR
	}
	b0 = 1
aS:
	if b0 == 0 {
		ah = L
		goto f
	}
	eu = m.G1
	b1 = 0
	if base.B2i32(eu == b1)|base.B2i32(ad == b1) != 0 {
		goto aT
	}
	af = ae
aU:
	ex = m.G1
	if ex == 0 {
		goto aV
	}
	ag = L
	aP = af
aW:
	eA = m.G1
	if eA == 0 {
		goto aX
	}
	C = ag
aY:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(ad == 1) != 0 {
		goto aZ
	}
	aQ = aP
a0:
	eE = m.G1
	if aQ != 0 {
		goto a1
	}
	b3 = 1
a2:
	if b3 == 0 {
		aR = C
		goto i
	}
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(ad == 2) != 0 {
		goto a3
	}
	b4 = t
a4:
	eI = m.G1
	if b4|eI == 0 {
		ah = C
		goto f
	}
	aR = C
i:
	eJ = m.G1
	if eJ != 0 {
		goto a5
	}
	b5 = 6
a6:
	ah = b5
f:
	eK = m.G1
	if eK == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eU = m.G1
	if eU == 1 {
		i = d
		j = e
		k = aO
		l = B
		n = I
		o = 0
		goto a
	}
	aV = b6
	goto O
aL:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 20
	ee = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(J)))
	eg = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(J)+4))
	t = ef
	K = ej
	bV = eg
	bW = eh
	bX = ei
	goto aM
g:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = aU
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(O))) = t
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = N
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 20
	b6 = 0
	goto j
aN:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	ad = eq
	goto aO
aP:
	es = m.G0
	bY = es - 16
	m.G0 = bY
	bZ = 0
	L = bZ
	ae = base.B2i32(t == bZ)
	N = bY
	goto aQ
aR:
	b0 = et
	goto aS
aT:
	m.StepsLeft = b - 1
	ev = Fn8548(m, t, K, N)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		aS = L
		aT = ae
		aU = 0
		goto g
	}
	af = ev
	goto aU
aV:
	ey = base.B2i32(af == 0)
	if af == 0 {
		ah = L
		goto f
	}
	ez = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ag = base.B2i32(ez != 10)
	aP = ey
	goto aW
aX:
	if ag != 0 {
		aR = ag
		goto i
	}
	C = 0
	goto aY
aZ:
	m.StepsLeft = b - 1
	eC = Fn8529(m, t, K, 0)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	eD = m.G1
	if eD == b2 {
		aS = C
		aT = aP
		aU = b2
		goto g
	}
	aQ = eC
	goto a0
a1:
	b3 = eE
	goto a2
a3:
	m.StepsLeft = b - 1
	eG = Fn8527(m, t, K)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		aS = C
		aT = aQ
		aU = 2
		goto g
	}
	b4 = eG
	goto a4
a5:
	b5 = aR
	goto a6
a7:
	m.G0 = N + 16
	b6 = ah
	goto j
P:
	P = aV
	goto Q
R:
	b7 = eV
	goto S
T:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(c == 1) != 0 {
		goto a8
	}
	f = P
a9:
	fq = m.G1
	if fq == 0 {
		goto ba
	}
	am = d
	a6 = e
	a7 = f
	a8 = B
	an = I
bb:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(c == 2) != 0 {
		goto bc
	}
bd:
	fF = m.G1
	if fF == 0 {
		goto be
	}
	p = am
	g = a6
	cq = a7
	cr = a8
	cs = an
	goto U
a8:
	eY = m.G1
	if eY == 2 {
		goto bf
	}
	ai = d
	aW = e
bg:
	e5 = m.G1
	e6 = m.G1
	if e6 == 2 {
		goto bh
	}
	b9 = 0
bi:
	if base.B2i32(e5 == 0)|base.B2i32(b9 == 0) != 0 {
		goto bj
	}
	cb = ai
bk:
	ff = m.G1
	if ff == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ce = 1
	fp = m.G1
	if fp == ce {
		i = d
		j = e
		k = P
		l = B
		n = I
		o = ce
		goto a
	}
	f = cd
	goto a9
bf:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 8
	e2 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(b8)))
	e4 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	ai = e3
	aW = e4
	goto bg
bm:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = aX
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ai
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = aW
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 8
	cd = 0
	goto k
bh:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	b9 = fc
	goto bi
bj:
	ca = 1
	aX = 0
	m.StepsLeft = b - 1
	fd = Fn8538(m, ai, aW, ca, aX, aX)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == ca {
		goto bm
	}
	cb = fd
	goto bk
bl:
	cd = cb
	goto k
ba:
	if f == 0 {
		goto l
	}
	if f&3 != 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	fr = base.B2i32(cf&31 == 3)
	if cf&31 == 3 {
		bB = d
		bC = e
		h = f
		bD = B
		bE = fr
		goto aB
	}
l:
	cg = *(*int32)(unsafe.Add(a, _consts[53]))
	ch = *(*int32)(unsafe.Add(a, _consts[54]))
	ci = base.B2i32(ch == d)
	if ch == d {
		dD = d
		Z = e
		y = f
		dE = ci
		bI = cg
		goto aF
	}
	aj = 0
	fs = m.G0
	aY = fs - 16
	if 174 < uint32(e) {
		goto bn
	}
	Q = e
bo:
	if Q == 0 {
		a2 = aj
		goto m
	}
	ft = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(ft) <= uint32(Q) {
		a2 = aj
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = aZ
	cj = aZ + 20
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+16))))
	if fu&1 == 0 {
		goto bp
	}
	a0 = cj
bq:
	ck = int32(uint32(Q) >> 9)
	fw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(fw) <= uint32(ck) {
		ak = aj
		goto n
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(fx+ck<<2)))
	if a1 == 0 {
		ak = aj
		goto n
	}
	cl = a1 + 20
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(a1+16))))
	if fy&1 != 0 {
		goto br
	}
	fz = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = fz
bs:
	ak = cm + Q&511<<3 + 8
n:
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aY + 12
	if ak == 0 {
		goto bt
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	a2 = fA
m:
	a3 = a2
bu:
	if f == 0 {
		goto o
	}
	if f&3 != 0 {
		goto o
	}
	R = f + 4
c:
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if al == 0 {
		goto bv
	}
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if fB&8220 != 0 {
		goto bw
	}
	cp = al
bx:
	a5 = cp
by:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = a5
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = a3
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d
	am = q + 16
	a6 = a3
	a7 = a5
	a8 = ci
	an = cg
	goto bb
bn:
	Q = int32(uint32(e) >> 4)
	goto bo
bp:
	fv = *(*int32)(unsafe.Add(a, uint32(cj)))
	a0 = fv
	goto bq
br:
	cm = cl
	goto bs
bt:
	a3 = 0
	goto bu
o:
	switch f {
	case 0:
		R = 18725124
		goto c
	default:
	case 2:
		goto bz
	case 6:
		goto bA
	}
	if f&1 != 0 {
		goto bB
	}
	cn = 18726620
bC:
	R = cn
	goto c
bA:
	R = 18725120
	goto c
bz:
	R = 18725116
	goto c
bB:
	cn = 18725052
	goto bC
bv:
	a5 = 0
	goto by
bw:
	co = al
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(co+20)))
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if fC&8220 != 0 {
		co = a4
		goto bD
	}
	cp = a4
	goto bx
bc:
	m.StepsLeft = b - 1
	Fn3993(m, an, 16976128, am)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		i = am
		j = a6
		k = a7
		l = a8
		n = an
		o = 2
		goto a
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	fH = *(*int32)(unsafe.Add(a, _consts[57]))
	fI = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	a9 = 0
	S = base.B2i32(fI != 1)
	u = fH
	goto W
X:
	if S != 0 {
		U = a9
		D = S
		goto e
	}
	ao = 0
	goto Y
Z:
	ba = 0
	fL = m.G1
	if fL == 2 {
		goto bE
	}
	cu = ba
	cv = ba
bF:
	fS = m.G1
	if fS == 2 {
		goto bG
	}
	cw = ba
bH:
	fZ = m.G1
	if fZ == 0 {
		goto bI
	}
	ap = cu
	aq = cv
bJ:
	f2 = m.G1
	if f2 == 0 {
		goto bK
	}
	ar = ap
bL:
	f4 = m.G1
	cz = 0
	if base.B2i32(f4 == cz)|base.B2i32(cw == cz) != 0 {
		goto bM
	}
	cA = ar
bN:
	bb = cA
p:
	f7 = m.G1
	if f7 == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gh = m.G1
	if gh == 1 {
		i = p
		j = g
		k = ao
		l = S
		n = u
		o = 3
		goto a
	}
	as = cC
	goto aa
bE:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 8
	fP = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(ct)))
	fR = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	cu = fQ
	cv = fR
	goto bF
bP:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = 0
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ar
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = aq
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 8
	cC = 0
	goto q
bG:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	cw = fY
	goto bH
bI:
	f0 = m.G0
	cx = f0 - 16
	m.G0 = cx
	f1 = *(*int32)(unsafe.Add(a, _consts[59]))
	ap = f1
	aq = cx
	goto bJ
bK:
	if ap == 0 {
		goto bQ
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[60]))
	if f3 == 0 {
		bb = ap
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cy
	ar = cy
	goto bL
bQ:
	bb = 18709248
	goto p
bM:
	m.StepsLeft = b - 1
	f5 = Fn8865(m, ar)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bP
	}
	cA = f5
	goto bN
bO:
	m.G0 = aq + 16
	cC = bb
	goto q
ab:
	cD = base.B2i32(as == 0)
	if as == 0 {
		U = ao
		D = cD
		goto e
	}
	T = 0
	bc = cD
	goto ac
ad:
	bd = 0
	gk = m.G1
	if gk == 2 {
		goto bR
	}
	cF = bd
	cG = bd
bS:
	gs = m.G1
	if gs == 2 {
		goto bT
	}
	cH = bd
bU:
	gz = m.G1
	if gz == 0 {
		goto bV
	}
	at = cF
	au = cG
bW:
	gC = m.G1
	if gC == 0 {
		goto bX
	}
	av = at
bY:
	gE = m.G1
	cK = 0
	if base.B2i32(gE == cK)|base.B2i32(cH == cK) != 0 {
		goto bZ
	}
	cL = av
b0:
	be = cL
r:
	gH = m.G1
	if gH == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gR = m.G1
	if gR == 1 {
		i = p
		j = g
		k = T
		l = bc
		n = u
		o = 4
		goto a
	}
	bf = cN
	goto ae
bR:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 8
	gp = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(cE)))
	gr = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	cF = gq
	cG = gr
	goto bS
b2:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = av
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = au
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 8
	cN = 0
	goto s
bT:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	cH = gy
	goto bU
bV:
	gA = m.G0
	cI = gA - 16
	m.G0 = cI
	gB = *(*int32)(unsafe.Add(a, _consts[59]))
	at = gB
	au = cI
	goto bW
bX:
	if at == 0 {
		goto b3
	}
	gD = *(*int32)(unsafe.Add(a, _consts[60]))
	if gD == 0 {
		be = at
		goto r
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = cJ
	av = cJ
	goto bY
b3:
	be = 18709248
	goto r
bZ:
	m.StepsLeft = b - 1
	gF = Fn8865(m, av)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto b2
	}
	cL = gF
	goto b0
b1:
	m.G0 = au + 16
	cN = be
	goto s
af:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+72))))
	if bg != 0 {
		U = T
		D = bg
		goto e
	}
	bh = bg
	goto ag
ah:
	bi = 0
	gU = m.G1
	if gU == 2 {
		goto b4
	}
	cP = bi
	cQ = bi
b5:
	g1 = m.G1
	if g1 == 2 {
		goto b6
	}
	cR = bi
b7:
	g8 = m.G1
	if g8 == 0 {
		goto b8
	}
	aw = cP
	ax = cQ
b9:
	hb = m.G1
	if hb == 0 {
		goto ca
	}
	ay = aw
cb:
	hd = m.G1
	cU = 0
	if base.B2i32(hd == cU)|base.B2i32(cR == cU) != 0 {
		goto cc
	}
	cV = ay
cd:
	bj = cV
t:
	hg = m.G1
	if hg == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hq = m.G1
	if hq == 1 {
		i = p
		j = g
		k = T
		l = bh
		n = u
		o = 5
		goto a
	}
	bk = cX
	goto ai
b4:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 8
	gY = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(cO)))
	g0 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	cP = gZ
	cQ = g0
	goto b5
cf:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = 0
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = ay
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = ax
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 8
	cX = 0
	goto u
b6:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	cR = g7
	goto b7
b8:
	g9 = m.G0
	cS = g9 - 16
	m.G0 = cS
	ha = *(*int32)(unsafe.Add(a, _consts[59]))
	aw = ha
	ax = cS
	goto b9
ca:
	if aw == 0 {
		goto cg
	}
	hc = *(*int32)(unsafe.Add(a, _consts[60]))
	if hc == 0 {
		bj = aw
		goto t
	}
	cT = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = cT
	ay = cT
	goto cb
cg:
	bj = 18709248
	goto t
cc:
	m.StepsLeft = b - 1
	he = Fn8865(m, ay)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		goto cf
	}
	cV = he
	goto cd
ce:
	m.G0 = ax + 16
	cX = bj
	goto u
aj:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(bk+73))))
	cY = hs ^ 1
	goto ak
al:
	az = U
	goto am
an:
	m.StepsLeft = b - 1
	hv = Fn3405(m, 3, u, az, 0)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		i = p
		j = g
		k = az
		l = D
		n = u
		o = 6
		goto a
	}
	r = hv
	goto ao
ap:
	E = u
	goto aq
ar:
	aA = 0
	hz = m.G1
	if hz == 2 {
		goto ch
	}
	v = aA
	bm = aA
	bn = aA
ci:
	hH = m.G1
	if hH == 2 {
		goto cj
	}
	bo = aA
ck:
	hO = m.G1
	cZ = 0
	if base.B2i32(hO == cZ)|base.B2i32(bo == cZ) != 0 {
		goto cl
	}
	w = bn
cm:
	hR = m.G1
	if hR == 0 {
		goto cn
	}
	bp = bm
co:
	hS = m.G1
	if hS == 0 {
		goto cp
	}
	aB = v
	c8 = bp
cq:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(bo == 1) != 0 {
		goto cr
	}
	c9 = aB
cs:
	hW = m.G1
	if hW == 0 {
		goto ct
	}
v:
	hX = m.G1
	if hX == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	h7 = m.G1
	if h7 == 1 {
		i = p
		j = g
		k = r
		l = D
		n = E
		o = 7
		goto a
	}
	V = de
	goto as
ch:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 12
	hD = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(bl)))
	hF = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	v = hE
	bm = hF
	bn = hG
	goto ci
x:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = dd
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = da
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = dc
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 12
	de = 0
	goto w
cj:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	bo = hN
	goto ck
cl:
	m.StepsLeft = b - 1
	hP = Fn4592(m, 16)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		da = v
		db = bm
		dc = bn
		dd = 0
		goto x
	}
	w = hP
	goto cm
cn:
	dP = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = dP
	*(*int64)(unsafe.Add(a, uint32(w))) = dP
	bp = base.B2i32(v <= 0)
	goto co
cp:
	if bp != 0 {
		goto v
	}
	bq = 2
	c0 = 3
	c1 = int32(uint32(v) >> (uint(c0) % 32))
	c2 = c1 | int32(uint32(int32(uint32(v)>>(uint(bq)%32))|v|c1)>>(uint(bq)%32))
	c3 = 4
	c4 = c2 | int32(uint32(c2)>>(uint(c3)%32))
	c5 = c4 | int32(uint32(c4)>>8)
	c6 = int32(uint32(c5) >> 16)
	c7 = (c5|c6)<<(uint(bq)%32) + c3
	*(*int32)(unsafe.Add(a, uint32(w))) = c7
	aB = c7 << (uint(c0) % 32)
	c8 = c6
	goto cq
cr:
	br = 1
	m.StepsLeft = b - 1
	hU = Fn4475(m, br, aB)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == br {
		da = aB
		db = c8
		dc = w
		dd = br
		goto x
	}
	c9 = hU
	goto cs
ct:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c9
	goto v
cu:
	de = w
	goto w
at:
	*(*int32)(unsafe.Add(a, uint32(E))) = V
	goto au
av:
	df = 0
	ia = m.G1
	if ia == 2 {
		goto cv
	}
	aD = p
	x = g
	aE = r
	dg = df
cw:
	ik = m.G1
	if ik == 2 {
		goto cx
	}
	bt = df
cy:
	ir = m.G1
	if ir == 0 {
		goto cz
	}
	W = dg
cA:
	it = m.G1
	di = 0
	if base.B2i32(it == di)|base.B2i32(bt == di) != 0 {
		goto cB
	}
cC:
	iv = m.G1
	if iv == 0 {
		goto cD
	}
	bu = aE
cE:
	iy = m.G1
	if iy == 0 {
		goto cF
	}
	bv = x
cG:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(bt == 1) != 0 {
		goto cH
	}
y:
	iD = m.G1
	if iD == 0 {
		goto cI
	}
z:
	iN = m.G1
	if iN == 1 {
		i = p
		j = g
		k = r
		l = V
		n = E
		o = 8
		goto a
	}
	goto aw
cv:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 16
	ie = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(aC)))
	ih = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = ig
	x = ih
	aE = ii
	dg = ij
	goto cw
A:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = dn
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = W
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 16
	goto z
cx:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	bt = iq
	goto cy
cz:
	is = m.G0
	dh = is - 16
	m.G0 = dh
	W = dh
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn8523(m, aD, x, aE)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		dl = x
		dm = aE
		dn = 0
		goto A
	}
	goto cC
cD:
	iw = *(*int32)(unsafe.Add(a, _consts[61]))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(iw+200))))
	bu = base.B2i32(ix&1 == 0)
	goto cE
cF:
	if bu != 0 {
		goto y
	}
	if x&1 != 0 {
		goto cJ
	}
	m.StepsLeft = b - 1
	iz = Fn7945(m, x)
	a = m.M
	b = m.StepsLeft
	dj = iz
cK:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = dj
	bv = W + 12
	goto cG
cJ:
	dj = x<<8 | 14
	goto cK
cH:
	m.StepsLeft = b - 1
	iB = Fn8686(m, aD, 2929, bv)
	a = m.M
	b = m.StepsLeft
	dk = 1
	iC = m.G1
	if iC == dk {
		dl = bv
		dm = bu
		dn = dk
		goto A
	}
	goto y
cI:
	m.G0 = W + 16
	goto z
ax:
	aG = 0
	iP = m.G0
	bw = iP - 16
	if 174 < uint32(g) {
		goto cL
	}
	X = g
cM:
	if X == 0 {
		bA = aG
		goto B
	}
	iQ = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(iQ) <= uint32(X) {
		bA = aG
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = bx
	do = bx + 20
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(bx+16))))
	if iR&1 == 0 {
		goto cN
	}
	by = do
cO:
	dp = int32(uint32(X) >> 9)
	iT = *(*int32)(unsafe.Add(a, uint32(by)))
	if uint32(iT) <= uint32(dp) {
		aH = aG
		goto C
	}
	iU = *(*int32)(unsafe.Add(a, uint32(by+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(iU+dp<<2)))
	if bz == 0 {
		aH = aG
		goto C
	}
	dq = bz + 20
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(bz+16))))
	if iV&1 != 0 {
		goto cP
	}
	iW = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = iW
cQ:
	aH = dr + X&511<<3 + 8
C:
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bw + 12
	if aH == 0 {
		goto cR
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	bA = iX
B:
	ds = bA
cS:
	aI = ds
	goto ay
cL:
	X = int32(uint32(g) >> 4)
	goto cM
cN:
	iS = *(*int32)(unsafe.Add(a, uint32(do)))
	by = iS
	goto cO
cP:
	dr = dq
	goto cQ
cR:
	ds = 0
	goto cS
az:
	m.StepsLeft = b - 1
	Fn8433(m, r, p, aI)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		i = p
		j = aI
		k = r
		l = V
		n = E
		o = 9
		goto a
	}
	goto aA
aC:
	i1 = m.G1
	if i1 == 2 {
		goto cT
	}
	dt = 0
cU:
	i8 = m.G1
	if i8 == 0 {
		goto cV
	}
cW:
	jh = m.G1
	dB = 0
	if base.B2i32(jh == dB)|base.B2i32(dt == dB) != 0 {
		goto cX
	}
cY:
	jj = m.G1
	if jj == 0 {
		goto cZ
	}
D:
	jp = m.G1
	if jp == 1 {
		i = bB
		j = bC
		k = h
		l = bD
		n = bE
		o = 10
		goto a
	}
	goto aD
c0:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = dC
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	goto D
cT:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	dt = i7
	goto cU
cV:
	i9 = m.G0
	F = i9 - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h
	if h == 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	if du&30 != 2 {
		goto E
	}
	if du&4096 != 0 {
		goto h
	}
	ja = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = ja
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = Y | 4096
	if dv == Y {
		goto E
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if Y == aJ {
		goto c2
	}
	dw = aJ
c3:
	*(*int32)(unsafe.Add(a, uint32(h))) = dw
	if Y != aJ {
		Y = aJ
		goto c1
	}
E:
	dx = *(*int32)(unsafe.Add(a, _consts[62]))
	if dx == 0 {
		goto c4
	}
	s = dx
c5:
	aK = *(*int32)(unsafe.Add(a, uint32(s+132)))
	jd = *(*int32)(unsafe.Add(a, uint32(s+136)))
	if aK != jd {
		goto c6
	}
	dz = s + 128
	jf = *(*int32)(unsafe.Add(a, uint32(dz)))
	if aK != 0 {
		goto c7
	}
	bF = 64
c8:
	m.StepsLeft = b - 1
	bG = Fn9851(m, jf, bF<<2)
	a = m.M
	b = m.StepsLeft
	if bG == 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(s+136))) = bF
	*(*int32)(unsafe.Add(a, uint32(dz))) = bG
	jg = *(*int32)(unsafe.Add(a, uint32(s+132)))
	bH = jg
	dA = bG
c9:
	*(*int32)(unsafe.Add(a, uint32(s+132))) = bH + 1
	*(*int32)(unsafe.Add(a, uint32(dA+bH<<2))) = h
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = F + 8
h:
	m.G0 = F + 16
	goto D
c2:
	dw = dv
	goto c3
c4:
	dy = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = dy
	jb = *(*int32)(unsafe.Add(a, uint32(dy+28)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb+12)))
	s = jc
	goto c5
c6:
	je = *(*int32)(unsafe.Add(a, uint32(s+128)))
	bH = aK
	dA = je
	goto c9
c7:
	bF = aK << 1
	goto c8
cX:
	dC = 0
	m.StepsLeft = b - 1
	Fn4013(m, 16778800, dC)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		goto c0
	}
	goto cY
cZ:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.G0 = q + 32
	m.StepsLeft = b
	return h
aG:
	aL = 0
	js = m.G0
	bJ = js - 16
	if 174 < uint32(Z) {
		goto da
	}
	aa = Z
db:
	if aa == 0 {
		z = aL
		goto b
	}
	jt = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(jt) <= uint32(aa) {
		z = aL
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = bK
	dF = bK + 20
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(bK+16))))
	if ju&1 == 0 {
		goto dc
	}
	bL = dF
dd:
	dG = int32(uint32(aa) >> 9)
	jw = *(*int32)(unsafe.Add(a, uint32(bL)))
	if uint32(jw) <= uint32(dG) {
		aM = aL
		goto F
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(jx+dG<<2)))
	if bM == 0 {
		aM = aL
		goto F
	}
	dH = bM + 20
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(bM+16))))
	if jy&1 != 0 {
		goto de
	}
	jz = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = jz
df:
	aM = dI + aa&511<<3 + 8
F:
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = bJ + 12
	bN = 0
	if aM == bN {
		z = bN
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	if bO == 0 {
		z = bN
		goto b
	}
	dJ = bO + 16
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+1)))
	if jA&32 == 0 {
		z = dJ
		goto b
	}
	jB = *(*int32)(unsafe.Add(a, uint32(dJ)))
	z = jB
b:
	if y == 0 {
		goto G
	}
	if y&3 != 0 {
		goto G
	}
	ab = y + 4
d:
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aN == 0 {
		goto dg
	}
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if jC&8220 != 0 {
		goto dh
	}
	dM = aN
di:
	dN = dM
dj:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	dO = z
	goto aH
da:
	aa = int32(uint32(Z) >> 4)
	goto db
dc:
	jv = *(*int32)(unsafe.Add(a, uint32(dF)))
	bL = jv
	goto dd
de:
	dI = dH
	goto df
G:
	switch y {
	case 0:
		ab = 18725124
		goto d
	default:
	case 2:
		goto dk
	case 6:
		goto dl
	}
	if y&1 != 0 {
		goto dm
	}
	dK = 18726620
dn:
	ab = dK
	goto d
dl:
	ab = 18725120
	goto d
dk:
	ab = 18725116
	goto d
dm:
	dK = 18725052
	goto dn
dg:
	dN = 0
	goto dj
dh:
	dL = aN
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(dL+20)))
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	if jD&8220 != 0 {
		dL = bP
		goto do
	}
	dM = bP
	goto di
aI:
	m.StepsLeft = b - 1
	Fn3993(m, bI, 16976102, q)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		i = dO
		j = Z
		k = y
		l = dE
		n = bI
		o = 11
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3584(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bj, bk, bl, bm, bn, t, bo, bp, bq, br, bs, c, av, A, aa int32
	var aw, bt, bu, bv, bw, bx, by, bz, g, bA, bB, ax, bC, B, d, bD int32
	var C, bE, ay, u, bF, bG, bH, bI, bJ, D, bK, bL, bM, bN, E, az int32
	var aA, aB, bO, bP, bQ, bR, bS, bT, bU, aC, bV, bW, ab, aD, aE, aF int32
	var aG, aH, bX, F, bY, aI, G, aJ, H, bZ, aK, b0, aL, aM, aN, aO int32
	var aP, b1, ac, ad, b2, aQ, b3, b4, b5, b6, b7, b8, b9, ca, I, cb int32
	var cc, cd, ce, aR, cf, cg, aS, J, f, ch, K, ci, L, i, cj, ck int32
	var aT, cl, N, cm, cn, aU, co, aV, ae, cp, O, v, cq, cr, P, cs int32
	var Q, ct, aW, R, cu, af, p, aX, aY, aZ, a0, ag, a1, a2, a3, ah int32
	var a4, a5, cv, w, a6, ai, a7, x, aj, S, cw, cx, cy, q, cz, cA int32
	var a8, cB, ak, cC, a9, ba, bb, e, h, r, cD, cE, T, cF, cG, al int32
	var cH, bc, cI, y, cJ, bd, U, V, cK, am, cL, cM, be, an, W, cN int32
	var cO, cP, ao, ap, cQ, cR, X, cS, cT, cU, aq, ar, as, cV, cW, Y int32
	var Z, cX, cY, cZ, bf, bg, bh, bi, c0, c1, at, au, c2, c3, c4, j int32
	var k, l, n, o, c5, c6, c7, c8, c9, da, z, db, dc, dd int32
	s = 0
	bj = m.G1
	if bj == 2 {
		goto j
	}
	c = l0
	av = s
	A = s
	aa = s
	aw = s
k:
	bt = m.G1
	if bt == 2 {
		goto l
	}
	g = s
m:
	bA = m.G1
	if bA == 0 {
		goto n
	}
	B = av
	d = aw
o:
	bD = m.G1
	if bD == 0 {
		goto p
	}
	C = B
q:
	bE = m.G1
	ay = 0
	if base.B2i32(bE == ay)|base.B2i32(g == ay) != 0 {
		goto r
	}
s:
	aR = C
t:
	cf = m.G1
	if cf == 0 {
		goto u
	}
	J = aR
	f = aa
v:
	ch = m.G1
	if ch == 0 {
		goto w
	}
	L = J
	i = A
x:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	N = L
z:
	cm = m.G1
	if cm == 0 {
		goto A
	}
	aV = N
	ae = i
B:
	cp = m.G1
	if cp == 0 {
		goto C
	}
	O = aV
	v = ae
e:
	cq = m.G1
	if cq == 0 {
		goto D
	}
	aj = O
	S = v
E:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	q = aj
G:
	cz = m.G1
	if cz == 0 {
		goto H
	}
	ba = S
	bb = f
I:
	e = q
	h = ba
	r = bb
b:
	cD = m.G1
	if cD == 0 {
		goto J
	}
	y = r
K:
	cJ = m.G1
	if cJ == 0 {
		goto L
	}
	U = h
	V = y
M:
	cK = m.G1
	if cK == 0 {
		goto N
	}
	an = U
	W = V
O:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 3) != 0 {
		goto P
	}
Q:
	cP = m.G1
	if cP == 0 {
		goto R
	}
	ao = an
	ap = W
S:
	cQ = m.G1
	if cQ == 0 {
		goto T
	}
	X = c
U:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
W:
	cU = m.G1
	if cU == 0 {
		goto X
	}
	aq = X
	ar = ao
	as = ap
Y:
	cV = m.G1
	if cV == 0 {
		goto Z
	}
	Y = aq
	Z = e
aa:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 5) != 0 {
		goto ab
	}
ac:
	cZ = m.G1
	if cZ == 0 {
		goto ad
	}
	bf = Y
	bg = Z
	bh = ar
	bi = as
ae:
	c0 = m.G1
	if c0 == 0 {
		goto af
	}
	at = bf
	au = bg
ag:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(g == 6) != 0 {
		goto ah
	}
ai:
	c4 = m.G1
	if c4 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 20
	bn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	br = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bo
	av = bs
	A = bp
	aa = bq
	aw = br
	goto k
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = o
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = d
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	m.StepsLeft = b
	return 0
l:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	g = bz
	goto m
n:
	bB = m.G0
	ax = bB - 48
	m.G0 = ax
	bC = *(*int32)(unsafe.Add(a, _consts[62]))
	B = bC
	d = ax
	goto o
p:
	if B != 0 {
		aR = B
		goto t
	}
	C = d + 40
	goto q
r:
	u = 0
	bF = m.G1
	if bF == 2 {
		goto ak
	}
	E = C
	az = u
	aA = u
	aB = u
al:
	bO = m.G1
	if bO == 2 {
		goto am
	}
	aC = u
an:
	bV = m.G1
	if bV == 0 {
		goto ao
	}
	aI = u
	G = az
	aJ = aA
	H = aB
ap:
	bZ = m.G1
	if bZ == 0 {
		goto aq
	}
	ad = aJ
ar:
	b2 = m.G1
	aQ = 0
	if base.B2i32(b2 == aQ)|base.B2i32(aC == aQ) != 0 {
		goto as
	}
f:
	b4 = m.G1
	if b4 == 0 {
		goto at
	}
g:
	ce = m.G1
	if ce == 1 {
		j = c
		k = C
		l = A
		n = aa
		o = 0
		goto a
	}
	goto s
ak:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	bL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bK
	az = bN
	aA = bL
	aB = bM
	goto al
au:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(I))) = E
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = G
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 16
	goto g
am:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aC = bU
	goto an
ao:
	bW = m.G0
	ab = bW - 16
	m.G0 = ab
	aD = *(*int32)(unsafe.Add(a, _consts[61]))
	aE = *(*int32)(unsafe.Add(a, _consts[62]))
	if aE != 0 {
		F = aE
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aF
	aG = 0
	aH = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	if aH == aG {
		F = aG
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	F = bX
h:
	bY = *(*int32)(unsafe.Add(a, uint32(aD+44)))
	aI = base.B2i32(F != bY)
	G = ab
	aJ = F
	H = aD
	goto ap
aq:
	if aI == 0 {
		goto av
	}
	aM = *(*int32)(unsafe.Add(a, _consts[62]))
	if aM != 0 {
		ac = aM
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aN
	aO = 0
	aP = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	if aP == aO {
		ac = aO
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	ac = b1
i:
	ad = ac
	goto ar
av:
	aK = H + 48
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	goto f
as:
	m.StepsLeft = b - 1
	Fn9086(m, ad, H, E)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto au
	}
	goto f
at:
	m.G0 = G + 16
	goto g
u:
	cg = *(*int32)(unsafe.Add(a, _consts[26]))
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aS
	J = base.B2i32(c == aS)
	f = cg
	goto v
w:
	if J != 0 {
		aV = J
		ae = A
		goto B
	}
	K = *(*int32)(unsafe.Add(a, _consts[64]))
	ci = base.B2i32(K == 0)
	if K == 0 {
		O = K
		v = ci
		goto e
	}
	L = K
	i = d + 44
	goto x
y:
	m.StepsLeft = b - 1
	ck = Fn7464(m, L, c, i)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cl = m.G1
	if cl == aT {
		j = c
		k = L
		l = i
		n = f
		o = aT
		goto a
	}
	N = ck
	goto z
A:
	cn = base.B2i32(N == 0)
	if N == 0 {
		O = cn
		v = i
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	co = base.B2i32(aU < 0)
	if aU < 0 {
		O = co
		v = i
		goto e
	}
	e = -3
	h = i
	r = f
	goto b
C:
	e = -1
	h = ae
	r = f
	goto b
D:
	if c&3 == 0 {
		p = c
		goto c
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cr == 0 {
		goto aw
	}
	P = c + 1
	if P&3 == 0 {
		p = P
		goto c
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cs == 0 {
		w = P
		goto d
	}
	Q = c + 2
	if Q&3 == 0 {
		p = Q
		goto c
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ct == 0 {
		w = Q
		goto d
	}
	aW = 3
	R = c + aW
	if R&aW == 0 {
		p = R
		goto c
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cu == 0 {
		w = R
		goto d
	}
	af = c + 4
	if af&3 != 0 {
		w = af
		goto d
	}
	p = af
c:
	aX = p - 5
	aY = p - 4
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 4
	a0 = aX + aZ
	ag = aY + aZ
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a2 = -2139062144
	if (16843008-a1|a1)&a2 == a2 {
		aX = a0
		aY = ag
		goto ax
	}
	a3 = a0
	ah = ag
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 1
	a5 = a3 + a4
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cv != 0 {
		a3 = a5
		ah = ah + a4
		goto ay
	}
	w = a5
d:
	a6 = w - c
az:
	if 63 < uint32(a6) {
		goto aA
	}
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	a7 = ai + 1
	if 256 < a7 {
		goto aB
	}
	x = a7
aC:
	if x < 0 {
		e = x
		h = ai
		r = f
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = x
	aj = x
	S = ai
	goto E
aw:
	a6 = 0
	goto az
aA:
	e = -1
	h = v
	r = f
	goto b
aB:
	x = -2
	goto aC
F:
	m.StepsLeft = b - 1
	cx = Fn3577(m, 18713532, S, c, f)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		j = c
		k = aj
		l = S
		n = f
		o = 2
		goto a
	}
	q = cx
	goto G
H:
	cA = base.B2i32(q < 0)
	if q < 0 {
		e = q
		h = cA
		r = f
		goto b
	}
	a8 = q << 4
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[65]))) = f
	cB = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[7])))
	ak = cB + 68
	cC = *(*int32)(unsafe.Add(a, uint32(ak)))
	a9 = cC | 16777216
	*(*int32)(unsafe.Add(a, uint32(ak))) = a9
	ba = a9
	bb = ak
	goto I
J:
	cE = *(*int32)(unsafe.Add(a, _consts[62]))
	if cE == 0 {
		goto aD
	}
aE:
	y = e + 3
	goto K
aD:
	T = *(*int32)(unsafe.Add(a, _consts[61]))
	cF = *(*int32)(unsafe.Add(a, uint32(T+184)))
	cG = *(*int32)(unsafe.Add(a, uint32(T+44)))
	if cF == cG {
	}
	al = T + 48
	cH = *(*int32)(unsafe.Add(a, uint32(al)))
	bc = cH - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = bc
	*(*int32)(unsafe.Add(a, uint32(d+40))) = bc
	cI = *(*int32)(unsafe.Add(a, uint32(al)))
	if cI == 0 {
		goto aF
	}
aG:
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(T+44))) = 0
	goto aG
L:
	switch y {
	case 0:
		aq = c
		ar = h
		as = y
		goto Y
	case 1:
		bf = c
		bg = e
		bh = h
		bi = y
		goto ae
	default:
	}
	bd = 0
	U = base.B2i32(e < bd)
	V = bd
	goto M
N:
	if U != 0 {
		ao = U
		ap = V
		goto S
	}
	am = e & 16777215
	cL = *(*int32)(unsafe.Add(a, _consts[6]))
	if am < cL {
		goto aH
	}
	be = V
aI:
	an = am
	W = be
	goto O
aH:
	cM = *(*int32)(unsafe.Add(a, uint32(am<<4)+uint32(_consts[7])))
	be = cM
	goto aI
P:
	m.StepsLeft = b - 1
	Fn3578(m, c, W)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		j = c
		k = e
		l = an
		n = W
		o = 3
		goto a
	}
	goto Q
R:
	m.G0 = d + 48
	m.StepsLeft = b
	return e
T:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	cR = *(*int32)(unsafe.Add(a, _consts[8]))
	X = cR
	goto U
V:
	m.StepsLeft = b - 1
	Fn3993(m, X, 16817522, d)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		j = X
		k = e
		l = ao
		n = ap
		o = 4
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aq
	cW = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = cW
	Z = d + 32
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16899670, Z)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		j = Y
		k = Z
		l = ar
		n = as
		o = 5
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 256
	c1 = *(*int32)(unsafe.Add(a, _consts[63]))
	at = c1
	au = d + 16
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3993(m, at, 16970147, au)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		j = at
		k = au
		l = bh
		n = bi
		o = 6
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3678(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cx, cy, cz, cA, cB, y, cC, cD, cE, cF, cG, cH, z, ba, at int32
	var au, bb, av, cI, cJ, cK, cL, cM, cN, cO, f, cP, bc, bd, aw, e int32
	var cQ, be, ax, cR, cS, cT, cU, cV, ay, cW, cX, cY, h, az, bf, cZ int32
	var c0, c1, c2, c3, c4, c5, bg, c6, c7, bh, A, c8, bi, bj, c9, da int32
	var q, db, dc, dd, aA, bk, aB, bl, bm, bn, bo, bp, B, bq, br, bs int32
	var bt, de, df, dg, dh, di, dj, aC, dk, dl, dm, bu, dn, g, do, bv int32
	var aD, dp, aE, bw, aF, bx, dq, U, dr, aG, ds, dt, by, du, bz, dv int32
	var V, bA, bB, bC, dw, bD, aH, bE, dx, dy, c, C, i, dz, bF, dA int32
	var W, dB, dC, dD, dE, dF, D, dG, dH, dI, dJ, dK, dL, aI, X, aJ int32
	var N, aK, bG, dM, dN, dO, dP, dQ, dR, dS, aL, dT, dU, t, aM, Y int32
	var aN, O, dV, bH, aO, dW, bI, bJ, dX, dY, aP, dZ, bK, aQ, aR, d0 int32
	var d1, bL, d2, bM, d3, bN, bO, bP, bQ, d4, d5, d6, d7, d8, d9, E int32
	var ea, eb, ec, bR, bS, ed, bT, ee, r, ef, bU, aS, bV, Z, d, aT int32
	var eg, bW, eh, ei, aa, ej, ek, ab, el, em, en, aU, eo, bX, bY, s int32
	var aV, ep, eq, er, ac, es, et, F, eu, ev, ew, P, ex, ad, ae, G int32
	var Q, ey, af, ez, eA, eB, eC, eD, H, eE, eF, eG, eH, eI, eJ, aW int32
	var ag, aX, R, aY, bZ, eK, eL, eM, eN, eO, eP, eQ, aZ, eR, eS, u int32
	var a0, ah, a1, S, eT, b0, a2, eU, b1, b2, eV, eW, a3, eX, b3, a4 int32
	var a5, eY, eZ, b4, e0, b5, e1, b6, b7, b8, b9, e2, e3, e4, e5, e6 int32
	var e7, I, e8, e9, fa, ca, fb, cb, fc, ai, cc, a6, T, fd, fe, J int32
	var K, v, w, ff, cd, aj, ak, fg, fh, al, fi, ce, fj, fk, fl, fm int32
	var fn, cf, fo, fp, am, cg, fq, fr, fs, ft, fu, fv, fw, ch, fx, fy int32
	var an, ao, fz, ci, fA, fB, cj, fC, fD, fE, fF, fG, fH, fI, ck, fJ int32
	var fK, fL, cl, fM, a7, fN, cm, a8, fO, a9, cn, fP, fQ, fR, fS, fT int32
	var co, fU, fV, ap, cp, fW, fX, fY, fZ, f0, f1, f2, cq, f3, f4, aq int32
	var ar, f5, cr, f6, f7, cs, f8, f9, ga, gb, gc, gd, ge, ct, gf, gg int32
	var gh, cu, gi, cv, cw, gj, j, k, l, n, o, p, gk, gl, gm, gn int32
	var gp, gq, L, gr, gs, gt int32
	var as int64
	x = 0
	cx = m.G1
	if cx == 2 {
		goto l
	}
	z = l0
	ba = x
	at = x
	au = x
	bb = x
	av = x
m:
	cI = m.G1
	if cI == 2 {
		goto n
	}
	f = x
o:
	cP = m.G1
	if cP == 0 {
		goto p
	}
	aw = ba
	e = bb
q:
	cQ = m.G1
	be = 0
	if base.B2i32(cQ == be)|base.B2i32(f == be) != 0 {
		goto r
	}
	g = aw
s:
	do = m.G1
	if do == 0 {
		goto t
	}
	c = at
	C = au
	i = av
u:
	dz = m.G1
	if i != 0 {
		goto v
	}
	bF = 1
w:
	if bF != 0 {
		goto x
	}
	ad = z
	ae = g
	G = C
	Q = i
y:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 6) != 0 {
		goto z
	}
	cb = ad
A:
	fc = m.G1
	if fc == 0 {
		goto B
	}
	a6 = cb
	T = ae
C:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(f == 7) != 0 {
		goto D
	}
E:
	J = a6
	K = T
	v = G
	w = Q
b:
	ff = m.G1
	if ff == 0 {
		goto F
	}
	aj = J
	ak = K
G:
	fg = m.G1
	if fg == 0 {
		goto H
	}
	al = aj
I:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(f == 8) != 0 {
		goto J
	}
	a7 = c
K:
	fN = m.G1
	if fN == 0 {
		cw = a7
		goto L
	}
	cm = al
	a8 = a7
M:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(f == 9) != 0 {
		goto N
	}
	cv = a8
O:
	cw = cv
L:
	gj = m.G1
	if gj == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 24
	cB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(y)))
	cD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(y)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = cC
	ba = cD
	at = cH
	au = cF
	bb = cE
	av = cG
	goto m
a:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = p
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(L))) = j
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = o
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 24
	m.StepsLeft = b
	return 0
n:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	f = cO
	goto o
p:
	bc = m.G0
	bd = bc - 32
	m.G0 = bd
	aw = bc
	e = bd
	goto q
r:
	ax = 0
	cR = m.G1
	if cR == 2 {
		goto Q
	}
	h = 3
	az = ax
	bf = ax
R:
	cZ = m.G1
	if cZ == 2 {
		goto S
	}
	bg = ax
T:
	c6 = m.G1
	if c6 == 0 {
		goto U
	}
	A = bf
V:
	c8 = m.G1
	bi = 0
	if base.B2i32(c8 == bi)|base.B2i32(bg == bi) != 0 {
		goto W
	}
	q = az
X:
	db = m.G1
	if db == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dn = m.G1
	if dn == 1 {
		j = z
		k = aw
		l = at
		n = au
		o = av
		p = 0
		goto a
	}
	g = bu
	goto s
Q:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(ay)))
	cX = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	h = cW
	az = cY
	bf = cX
	goto R
Z:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bj
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = h
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = A
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 12
	bu = 0
	goto c
S:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bg = c5
	goto T
U:
	c7 = m.G0
	bh = c7 - 16
	m.G0 = bh
	A = bh
	goto V
W:
	bj = 0
	m.StepsLeft = b - 1
	c9 = Fn3063(m, bj, h)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto Z
	}
	q = c9
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = q
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if dc&32 != 0 {
		goto aa
	}
	dd = *(*int32)(unsafe.Add(a, uint32(q+20)))
	aA = dd
ab:
	if h == 0 {
		goto d
	}
	bk = h & 7
	if bk == 0 {
		goto ac
	}
	aB = aA
	bl = bk
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = 2
	bm = aB + 4
	bn = bl - 1
	if bn != 0 {
		aB = bm
		bl = bn
		goto ad
	}
	bo = bm
	bp = h & -8
ae:
	if uint32(h) < 8 {
		goto d
	}
	B = bo
	bq = bp
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 8589934594
	*(*int64)(unsafe.Add(a, uint32(B))) = as
	*(*int64)(unsafe.Add(a, uint32(B+24))) = as
	*(*int64)(unsafe.Add(a, uint32(B+16))) = as
	br = 8
	*(*int64)(unsafe.Add(a, uint32(B+br))) = as
	bs = bq - br
	if bs != 0 {
		B = B + 32
		bq = bs
		goto af
	}
d:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = A + 12
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if bt&8192 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(q+12))) = h
ah:
	m.G0 = A + 16
	bu = q
	goto c
aa:
	aA = q + 12
	goto ab
ac:
	bo = aA
	bp = h
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(q))) = bt&-4161537 | h<<15
	goto ah
t:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if bv&2048 != 0 {
		goto ai
	}
	aD = 0
	dp = m.G0
	aE = dp - 16
	m.G0 = aE
	bw = *(*int32)(unsafe.Add(a, _consts[62]))
	if bw == aD {
		goto aj
	}
	U = bw
ak:
	if U != 0 {
		goto al
	}
am:
	aG = U
e:
	m.StepsLeft = b - 1
	ds = Fn4448(m, aG)
	a = m.M
	b = m.StepsLeft
	by = ds
an:
	m.StepsLeft = b - 1
	Fn4543(m, by, g)
	a = m.M
	b = m.StepsLeft
	m.G0 = aE + 16
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	bz = du
ao:
	if bz&8192 != 0 {
		goto ap
	}
	dv = *(*int32)(unsafe.Add(a, uint32(g+20)))
	V = dv
aq:
	bA = 10
	*(*int32)(unsafe.Add(a, uint32(V))) = bA
	bB = 8
	bC = V + bB
	*(*int32)(unsafe.Add(a, uint32(bC))) = bA
	dw = m.G0
	bD = 16
	aH = dw - bD
	m.G0 = aH
	bE = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bE
	dx = *(*int32)(unsafe.Add(a, uint32(bE+bB)))
	m.StepsLeft = b - 1
	dy = Fn8588(m, dx)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + bD
	c = V
	C = bC
	i = base.B2i32(base.B2i32(dy != 0) == 0)
	goto u
ai:
	bz = bv
	goto ao
ar:
	dt = *(*int32)(unsafe.Add(a, uint32(U+328)))
	by = dt
	goto an
aj:
	aF = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aF
	if aF == 0 {
		aG = aD
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	if bx == 0 {
		aG = aD
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	U = dq
	goto ak
al:
	dr = *(*int32)(unsafe.Add(a, _consts[66]))
	if dr == 0 {
		goto ar
	}
	goto am
ap:
	V = g + 12
	goto aq
v:
	bF = dz
	goto w
x:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 1) != 0 {
		goto as
	}
	bT = z
at:
	ee = m.G1
	if ee == 0 {
		goto au
	}
	Z = bT
	d = g
	aT = C
av:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(f == 2) != 0 {
		goto aw
	}
	aa = Z
ax:
	ej = m.G1
	if ej == 0 {
		goto ay
	}
	ab = aT
az:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 3) != 0 {
		goto aA
	}
	aU = aa
aB:
	eo = m.G1
	if eo == 0 {
		goto aC
	}
	s = aU
	aV = ab
aD:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(f == 4) != 0 {
		goto aE
	}
	ac = aV
aF:
	es = m.G1
	if es == 0 {
		goto aG
	}
	F = i
aH:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(f == 5) != 0 {
		goto aI
	}
	P = ac
aJ:
	ex = m.G1
	if ex == 0 {
		goto aK
	}
	ad = s
	ae = d
	G = P
	Q = F
	goto y
as:
	W = 0
	dB = m.G1
	if dB == 2 {
		goto aL
	}
	aI = z
	X = 3169
	aJ = W
	N = 2014
	aK = g
	bG = W
aM:
	dM = m.G1
	if dM == 2 {
		goto aN
	}
	aL = W
aO:
	dT = m.G1
	if dT == 0 {
		goto aP
	}
	Y = aI
	aN = aJ
	O = bG
aQ:
	dV = m.G1
	if Y != 0 {
		goto aR
	}
	bH = 1
aS:
	aO = 0
	dW = m.G1
	if base.B2i32(dW == aO)|base.B2i32(aL == aO) != 0 {
		goto aT
	}
	bI = aO
aU:
	if bI != 0 {
		goto aV
	}
	aP = aN
aW:
	dZ = m.G1
	if dZ == 0 {
		goto aX
	}
	aQ = Y
	aR = X
aY:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(aL == 1) != 0 {
		goto aZ
	}
	bM = N
a0:
	d3 = m.G1
	if d3 == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bS = 1
	ed = m.G1
	if ed == bS {
		j = z
		k = g
		l = c
		n = C
		o = i
		p = bS
		goto a
	}
	bT = bR
	goto at
aL:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 24
	dF = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(D)))
	dH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(D)+20))
	aI = dG
	X = dH
	aJ = dI
	N = dJ
	aK = dK
	bG = dL
	goto aM
g:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = bQ
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bN
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = O
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 24
	bR = 0
	goto f
aN:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aL = dS
	goto aO
aP:
	dU = m.G0
	t = dU - 32
	m.G0 = t
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aI
	Y = base.B2i32(N == aM)
	aN = aM
	O = t
	goto aQ
aR:
	bH = dV
	goto aS
aT:
	bI = bH
	goto aU
aV:
	bJ = 0
	m.StepsLeft = b - 1
	dX = Fn6413(m, N, aK, bJ, -1)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		bN = Y
		bO = X
		bP = aN
		bQ = bJ
		goto g
	}
	aP = dX
	goto aW
aX:
	bK = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = bK
	aQ = O + 8
	aR = bK
	goto aY
aZ:
	m.StepsLeft = b - 1
	d1 = Fn8784(m, 4743, aQ, aP, aR)
	a = m.M
	b = m.StepsLeft
	bL = 1
	d2 = m.G1
	if d2 == bL {
		bN = aQ
		bO = aR
		bP = aP
		bQ = bL
		goto g
	}
	bM = d1
	goto a0
a1:
	m.G0 = O + 32
	bR = bM
	goto f
au:
	r = *(*int32)(unsafe.Add(a, uint32(C)))
	ef = base.B2i32(r == 10)
	if r == 10 {
		J = ef
		K = r
		v = C
		w = i
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = base.B2i32(bU != 10)
	if aS != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = bU
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
		Z = e + 16
		d = r
		aT = aS
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	bV = c + 4
	*(*int32)(unsafe.Add(a, uint32(bV))) = r
	J = bV
	K = r
	v = aS
	w = i
	goto b
aw:
	bW = 2
	m.StepsLeft = b - 1
	eh = Fn8779(m, bW, Z)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		j = Z
		k = d
		l = c
		n = aT
		o = i
		p = bW
		goto a
	}
	aa = eh
	goto ax
ay:
	ek = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = ek
	goto az
aA:
	m.StepsLeft = b - 1
	em = Fn3263(m, aa, d, ab)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		j = aa
		k = d
		l = c
		n = ab
		o = i
		p = 3
		goto a
	}
	aU = em
	goto aB
aC:
	if aU < 0 {
		goto a2
	}
a3:
	bX = c + 4
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	s = bX
	aV = bY
	goto aD
a2:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto a3
aE:
	m.StepsLeft = b - 1
	eq = Fn8779(m, 2, e)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		j = s
		k = d
		l = c
		n = aV
		o = i
		p = 4
		goto a
	}
	ac = eq
	goto aF
aG:
	et = *(*int32)(unsafe.Add(a, uint32(s)))
	F = et
	goto aH
aI:
	m.StepsLeft = b - 1
	ev = Fn3263(m, ac, d, F)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		j = s
		k = d
		l = c
		n = ac
		o = F
		p = 5
		goto a
	}
	P = ev
	goto aJ
aK:
	if P <= 0 {
		J = s
		K = d
		v = P
		w = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	J = s
	K = d
	v = P
	w = F
	goto b
z:
	af = 0
	ez = m.G1
	if ez == 2 {
		goto a4
	}
	aW = ad
	ag = 3169
	aX = af
	R = 2015
	aY = ae
	bZ = af
a5:
	eK = m.G1
	if eK == 2 {
		goto a6
	}
	aZ = af
a7:
	eR = m.G1
	if eR == 0 {
		goto a8
	}
	ah = aW
	a1 = aX
	S = bZ
a9:
	eT = m.G1
	if ah != 0 {
		goto ba
	}
	b0 = 1
bb:
	a2 = 0
	eU = m.G1
	if base.B2i32(eU == a2)|base.B2i32(aZ == a2) != 0 {
		goto bc
	}
	b1 = a2
bd:
	if b1 != 0 {
		goto be
	}
	a3 = a1
bf:
	eX = m.G1
	if eX == 0 {
		goto bg
	}
	a4 = ah
	a5 = ag
bh:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(aZ == 1) != 0 {
		goto bi
	}
	b5 = R
bj:
	e1 = m.G1
	if e1 == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fb = m.G1
	if fb == 1 {
		j = ad
		k = ae
		l = c
		n = G
		o = Q
		p = 6
		goto a
	}
	cb = ca
	goto A
a4:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 24
	eD = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(H)))
	eF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(H)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(H)+20))
	aW = eE
	ag = eF
	aX = eG
	R = eH
	aY = eI
	bZ = eJ
	goto a5
i:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = b9
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(I))) = b6
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = S
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 24
	ca = 0
	goto h
a6:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	aZ = eQ
	goto a7
a8:
	eS = m.G0
	u = eS - 32
	m.G0 = u
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aW
	ah = base.B2i32(R == a0)
	a1 = a0
	S = u
	goto a9
ba:
	b0 = eT
	goto bb
bc:
	b1 = b0
	goto bd
be:
	b2 = 0
	m.StepsLeft = b - 1
	eV = Fn6413(m, R, aY, b2, -1)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		b6 = ah
		b7 = ag
		b8 = a1
		b9 = b2
		goto i
	}
	a3 = eV
	goto bf
bg:
	b3 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = b3
	a4 = S + 8
	a5 = b3
	goto bh
bi:
	m.StepsLeft = b - 1
	eZ = Fn8784(m, 4743, a4, a3, a5)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	e0 = m.G1
	if e0 == b4 {
		b6 = a4
		b7 = a5
		b8 = a3
		b9 = b4
		goto i
	}
	b5 = eZ
	goto bj
bk:
	m.G0 = S + 32
	ca = b5
	goto h
B:
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	cc = base.B2i32(ai == 10)
	if ai == 10 {
		J = cc
		K = ai
		v = G
		w = Q
		goto b
	}
	a6 = cc
	T = ai
	goto C
D:
	m.StepsLeft = b - 1
	Fn3748(m, T, T, c)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		j = a6
		k = T
		l = c
		n = G
		o = Q
		p = 7
		goto a
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 28
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = base.B2i32(cd == 10)
	ak = cd
	goto G
H:
	if aj != 0 {
		cm = aj
		a8 = c
		goto M
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	al = fh
	goto I
J:
	ce = 0
	fj = m.G1
	if fj == 2 {
		goto bl
	}
	am = al
	cg = ce
bm:
	fq = m.G1
	if fq == 2 {
		goto bn
	}
	ch = ce
bo:
	fx = m.G1
	if fx == 0 {
		goto bp
	}
	ao = cg
bq:
	fz = m.G1
	ci = 0
	if base.B2i32(fz == ci)|base.B2i32(ch == ci) != 0 {
		goto br
	}
	cj = am
bs:
	fC = m.G1
	if fC == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fM = m.G1
	if fM == 1 {
		j = al
		k = ak
		l = c
		n = v
		o = w
		p = 8
		goto a
	}
	a7 = cl
	goto K
bl:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 8
	fn = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(cf)))
	fp = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	am = fo
	cg = fp
	goto bm
bu:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = am
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = ao
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 8
	cl = 0
	goto j
bn:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	ch = fw
	goto bo
bp:
	fy = m.G0
	an = fy - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(an))) = ak
	ao = an
	goto bq
br:
	m.StepsLeft = b - 1
	fA = Fn3065(m, 2, ao)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		goto bu
	}
	cj = fA
	goto bs
bt:
	m.G0 = ao + 16
	cl = cj
	goto j
N:
	a9 = 2
	cn = 0
	fP = m.G1
	if fP == a9 {
		goto bv
	}
	ap = a9
	cp = cn
bw:
	fW = m.G1
	if fW == 2 {
		goto bx
	}
	cq = cn
by:
	f3 = m.G1
	if f3 == 0 {
		goto bz
	}
	ar = cp
bA:
	f5 = m.G1
	cr = 0
	if base.B2i32(f5 == cr)|base.B2i32(cq == cr) != 0 {
		goto bB
	}
	cs = ap
bC:
	f8 = m.G1
	if f8 == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gi = m.G1
	if gi == 1 {
		j = cm
		k = ak
		l = a8
		n = v
		o = w
		p = 9
		goto a
	}
	cv = cu
	goto O
bv:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 8
	fT = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(co)))
	fV = *(*int32)(unsafe.Add(a, uint32(co)+4))
	ap = fU
	cp = fV
	goto bw
bE:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = ap
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = ar
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 8
	cu = 0
	goto k
bx:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	cq = f2
	goto by
bz:
	f4 = m.G0
	aq = f4 - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(aq))) = a9
	ar = aq
	goto bA
bB:
	m.StepsLeft = b - 1
	f6 = Fn3065(m, 2, ar)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		goto bE
	}
	cs = f6
	goto bC
bD:
	m.G0 = ar + 16
	cu = cs
	goto k
P:
	m.G0 = e + 32
	m.StepsLeft = b
	return cw
}
func Fn3747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, bo, bp, bq, br, bs, q, bt, bu, bv, bw, bx, by, aH, j, y int32
	var z, aI, aJ, bz, bA, bB, bC, bD, bE, bF, k, bG, bH, aK, aL, ac int32
	var bI, ad, aM, ae, aN, bJ, C, bK, af, bL, bM, aO, bN, ag, bO, aP int32
	var bP, aQ, aR, ah, D, i, E, bQ, bR, bS, aS, ai, bT, bU, bV, bW int32
	var bX, F, bY, bZ, b0, b1, l, G, aT, aj, b2, b3, b4, b5, b6, b7 int32
	var b8, ak, b9, ca, H, cb, aU, cc, cd, h, ce, al, cf, cg, aV, ch int32
	var ci, aW, cj, aX, aY, aZ, ck, cl, cm, cn, co, cp, I, cq, cr, cs int32
	var am, ct, a0, c, cu, a1, a2, d, J, n, cv, an, cw, cx, a3, a4 int32
	var K, cy, a5, cz, A, cA, o, cB, cC, a6, cD, cE, ao, L, cF, cG int32
	var a7, cH, ap, cI, g, a8, cJ, cK, a9, ba, cL, cM, aq, N, cN, ar int32
	var cO, cP, cQ, cR, cS, O, cT, cU, cV, cW, B, P, as, at, cX, cY int32
	var cZ, c0, c1, c2, c3, Q, c4, bb, c5, c6, p, c7, R, c8, bc, bd int32
	var au, c9, da, be, db, av, dc, aw, dd, de, df, ax, ay, az, aA, dg int32
	var dh, di, dj, dk, dl, S, dm, dn, do, aB, dp, aC, dq, f, e, dr int32
	var T, ds, dt, du, dv, dw, dx, U, dy, dz, dA, dB, V, aD, aE, aF int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, bf, bg, dK, dL, bh, dM, dN, dO int32
	var dP, dQ, dR, dS, W, dT, dU, dV, bi, dW, X, dX, dY, Y, dZ, d0 int32
	var d1, bj, r, Z, d2, bk, bl, bm, bn, aa, ab, d3, d4, d5, s, t int32
	var u, v, w, d6, d7, d8, d9, ea, eb, x, ec, ed, ee int32
	aG = 0
	bo = m.G1
	if bo == 2 {
		goto p
	}
	aH = l0
	j = l1
	y = l2
	z = l3
	aI = l4
	aJ = aG
q:
	bz = m.G1
	if bz == 2 {
		goto r
	}
	k = aG
s:
	bG = m.G1
	if bG == 0 {
		goto t
	}
	ah = aH
	D = j
	i = aI
	E = aJ
u:
	bQ = m.G1
	if bQ == 0 {
		goto v
	}
w:
	bS = m.G1
	aS = 0
	if base.B2i32(bS == aS)|base.B2i32(k == aS) != 0 {
		goto x
	}
	a0 = D
y:
	c = a0
i:
	cu = m.G1
	if cu == 0 {
		goto z
	}
	d = ah
	J = y
	n = z
A:
	cv = m.G1
	if cv == 0 {
		goto B
	}
	an = J
C:
	cw = m.G1
	if cw == 0 {
		goto D
	}
	K = an
E:
	cy = m.G1
	if cy == 0 {
		goto F
	}
	A = K
G:
	cA = m.G1
	if cA == 0 {
		goto H
	}
	L = A
I:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 1) != 0 {
		goto J
	}
	ap = c
K:
	cI = m.G1
	if cI == 0 {
		r = ap
		Z = L
		goto c
	}
	g = ap
	a8 = L
L:
	cJ = m.G1
	if cJ == 0 {
		goto M
	}
	N = a8
N:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(k == 2) != 0 {
		goto O
	}
	aC = g
P:
	dq = m.G1
	if dq == 0 {
		r = aC
		Z = N
		goto c
	}
	f = aC
	e = N
a:
	dr = m.G1
	if dr != 0 {
		goto Q
	}
	T = i + 12
R:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(k == 3) != 0 {
		goto S
	}
	X = T
T:
	dX = m.G1
	if dX == 0 {
		goto U
	}
	Y = e
V:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(k == 4) != 0 {
		goto W
	}
	bj = X
X:
	r = bj
	Z = Y
c:
	d2 = m.G1
	if d2 == 0 {
		goto Y
	}
	bm = r
	bn = Z
Z:
	aa = bm
	ab = bn
j:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(k == 5) != 0 {
		goto aa
	}
k:
	d5 = m.G1
	if d5 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 24
	bs = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+20))
	by = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aH = bt
	j = by
	y = bu
	z = bv
	aI = bw
	aJ = bx
	goto q
b:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = w
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(x))) = s
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = E
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 24
	m.StepsLeft = b
	return 0
r:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	k = bF
	goto s
t:
	bH = m.G0
	aK = bH - 16
	m.G0 = aK
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if aL&2048 != 0 {
		goto ac
	}
	ac = 0
	bI = m.G0
	ad = bI - 16
	m.G0 = ad
	aM = *(*int32)(unsafe.Add(a, _consts[62]))
	if aM == ac {
		goto ad
	}
	C = aM
ae:
	if C != 0 {
		goto af
	}
ag:
	af = C
l:
	m.StepsLeft = b - 1
	bL = Fn4448(m, af)
	a = m.M
	b = m.StepsLeft
	aO = bL
ah:
	m.StepsLeft = b - 1
	Fn4543(m, aO, j)
	a = m.M
	b = m.StepsLeft
	m.G0 = ad + 16
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = bN
ai:
	bO = base.B2i32(ag&8192 == 0)
	if ag&8192 == 0 {
		goto aj
	}
	aQ = bO
	aR = j + 12
ak:
	ah = aQ
	D = 2
	i = aK
	E = aR
	goto u
ac:
	ag = aL
	goto ai
al:
	bM = *(*int32)(unsafe.Add(a, uint32(C+328)))
	aO = bM
	goto ah
ad:
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ae
	if ae == 0 {
		af = ac
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	if aN == 0 {
		af = ac
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	C = bJ
	goto ae
af:
	bK = *(*int32)(unsafe.Add(a, _consts[66]))
	if bK == 0 {
		goto al
	}
	goto ag
aj:
	aP = j + 20
	bP = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = aP
	aR = bP
	goto ak
v:
	switch y {
	case 0:
		c = D
		goto i
	case 1:
		goto am
	default:
	}
	goto w
am:
	bR = *(*int32)(unsafe.Add(a, uint32(z)))
	c = bR
	goto i
x:
	ai = 0
	bT = m.G1
	if bT == 2 {
		goto an
	}
	l = y
	G = z
	aT = ai
	aj = ai
ao:
	b2 = m.G1
	if b2 == 2 {
		goto ap
	}
	ak = ai
aq:
	b9 = m.G1
	if b9 == 0 {
		goto ar
	}
	H = aT
as:
	cb = m.G1
	aU = 0
	if base.B2i32(cb == aU)|base.B2i32(ak == aU) != 0 {
		goto at
	}
	h = H
au:
	ce = m.G1
	if ce != 0 {
		goto av
	}
	al = base.B2i32(l <= 0)
aw:
	cf = m.G1
	if cf == 0 {
		goto ax
	}
ay:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(ak == 1) != 0 {
		goto az
	}
aA:
	ci = m.G1
	if ci == 0 {
		goto aB
	}
d:
	cj = m.G1
	if cj == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ct = m.G1
	if ct == 1 {
		s = ah
		t = D
		u = y
		v = z
		w = 0
		goto b
	}
	a0 = am
	goto y
an:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	bZ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	l = bY
	G = b1
	aT = bZ
	aj = b0
	goto ao
m:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aZ
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(I))) = l
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aY
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	am = 0
	goto e
ap:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	ak = b8
	goto aq
ar:
	ca = *(*int32)(unsafe.Add(a, _consts[67]))
	H = ca
	goto as
at:
	m.StepsLeft = b - 1
	cc = Fn3063(m, H, l)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		aX = H
		aY = aj
		aZ = 0
		goto m
	}
	h = cc
	goto au
av:
	al = aj
	goto aw
ax:
	if al != 0 {
		goto d
	}
	if G == 0 {
		goto d
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn3067(m, h, 0, l, G, h)
	a = m.M
	b = m.StepsLeft
	aV = 1
	ch = m.G1
	if ch == aV {
		aX = h
		aY = al
		aZ = aV
		goto m
	}
	goto aA
aB:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if aW&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(h+12))) = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aW&-4161537 | l<<15
	am = h
	goto e
aC:
	am = h
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	a1 = E + 8
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	d = a2
	J = a1
	n = base.B2i32(a2 != 10)
	goto A
B:
	if n != 0 {
		*(*int32)(unsafe.Add(a, uint32(J))) = 10
		an = base.B2i32(d&1 == 0)
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	goto k
D:
	if an != 0 {
		goto f
	}
	if c&1 == 0 {
		goto f
	}
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if cx&1 != 0 {
		goto f
	}
	a3 = base.B2i32(d <= c)
	if a3 == 0 {
		goto aD
	}
	if d < c {
		goto aE
	}
	a4 = 0
aF:
	r = a4
	Z = a3
	goto c
f:
	K = base.B2i32(d == 0)
	goto E
aD:
	aa = c
	ab = d
	goto j
aE:
	a4 = -1
	goto aF
F:
	if K != 0 {
		f = c
		e = K
		goto a
	}
	a5 = d & 3
	if a5 != 0 {
		f = c
		e = a5
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	A = cz&31 - 4
	goto G
H:
	switch A {
	case 0:
		g = c
		a8 = A
		goto L
	case 1:
	default:
		f = c
		e = A
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cB = *(*int32)(unsafe.Add(a, _consts[25]))
	if o != cB {
		f = c
		e = o
		goto a
	}
	if c == 0 {
		f = c
		e = o
		goto a
	}
	if c&3 != 0 {
		f = c
		e = o
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if cC&31 != 5 {
		f = c
		e = o
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cD = base.B2i32(a6 != o)
	if a6 != o {
		f = c
		e = cD
		goto a
	}
	cE = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	ao = cE & 4
	if ao != 0 {
		f = c
		e = ao
		goto a
	}
	L = ao
	goto I
J:
	m.StepsLeft = b - 1
	cG = Fn7640(m, d, c)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cH = m.G1
	if cH == a7 {
		s = d
		t = c
		u = L
		v = n
		w = a7
		goto b
	}
	ap = cG
	goto K
M:
	cK = base.B2i32(g == 0)
	if g == 0 {
		f = g
		e = cK
		goto a
	}
	a9 = g & 3
	if a9 != 0 {
		f = g
		e = a9
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	cL = base.B2i32(ba&31 != 4)
	if ba&31 != 4 {
		f = g
		e = cL
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	aq = cM & 2
	if aq != 0 {
		f = g
		e = aq
		goto a
	}
	N = aq
	goto N
O:
	ar = 0
	cO = m.G1
	if cO == 2 {
		goto aG
	}
	B = d
	P = g
	as = ar
	at = ar
aH:
	cX = m.G1
	if cX == 2 {
		goto aI
	}
	Q = ar
aJ:
	c4 = m.G1
	bb = 0
	if base.B2i32(c4 == bb)|base.B2i32(Q == bb) != 0 {
		goto aK
	}
	p = as
aL:
	c7 = m.G1
	if c7 != 0 {
		goto aM
	}
	R = base.B2i32(p == 2)
aN:
	c8 = m.G1
	if c8 == 0 {
		goto aO
	}
	au = B
aP:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(Q == 1) != 0 {
		goto aQ
	}
	av = au
aR:
	dc = m.G1
	if dc == 0 {
		goto aS
	}
	aw = av
aT:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(Q == 2) != 0 {
		goto aU
	}
aV:
	df = m.G1
	if df == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dp = m.G1
	if dp == 1 {
		s = d
		t = g
		u = N
		v = n
		w = 2
		goto b
	}
	aC = aB
	goto P
aG:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 16
	cS = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(O)))
	cU = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(O)+4))
	B = cT
	P = cW
	as = cU
	at = cV
	goto aH
h:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = aA
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(S))) = ax
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = az
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 16
	aB = 0
	goto g
aI:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	Q = c3
	goto aJ
aK:
	m.StepsLeft = b - 1
	c5 = Fn5900(m, B, P)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		ax = B
		ay = as
		az = at
		aA = 0
		goto h
	}
	p = c5
	goto aL
aM:
	R = at
	goto aN
aO:
	if R != 0 {
		aw = B
		goto aT
	}
	bc = 0
	bd = base.B2i32(p&1 == bc)
	if bd != bc {
		au = bd
		goto aP
	}
	aB = p >> 1
	goto g
aQ:
	m.StepsLeft = b - 1
	da = Fn5901(m, p)
	a = m.M
	b = m.StepsLeft
	be = 1
	db = m.G1
	if db == be {
		ax = au
		ay = p
		az = R
		aA = be
		goto h
	}
	av = da
	goto aR
aS:
	aB = av
	goto g
aU:
	m.StepsLeft = b - 1
	Fn3479(m, aw, P, 16850235)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		ax = aw
		ay = p
		az = R
		aA = 2
		goto h
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	T = f
	goto R
S:
	dt = m.G1
	if dt == 2 {
		goto aX
	}
	V = d
	aD = 135
	aE = 1
	aF = T
aY:
	dC = m.G1
	dD = m.G1
	if dD == 2 {
		goto aZ
	}
	bf = 0
a0:
	if base.B2i32(dC == 0)|base.B2i32(bf == 0) != 0 {
		goto a1
	}
	bh = V
a2:
	dM = m.G1
	if dM == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dW = m.G1
	if dW == 1 {
		s = d
		t = T
		u = e
		v = n
		w = 3
		goto b
	}
	X = bi
	goto T
aX:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 16
	dx = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(U)))
	dz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = dy
	aD = dz
	aE = dA
	aF = dB
	goto aY
a4:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aF
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 16
	bi = 0
	goto n
aZ:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bf = dJ
	goto a0
a1:
	bg = 1
	m.StepsLeft = b - 1
	dK = Fn8649(m, V, aD, aE, aF, bg)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == bg {
		goto a4
	}
	bh = dK
	goto a2
a3:
	bi = bh
	goto n
U:
	dY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Y = dY
	goto V
W:
	m.StepsLeft = b - 1
	d0 = Fn3263(m, X, d, Y)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		s = d
		t = X
		u = Y
		v = n
		w = 4
		goto b
	}
	bj = d0
	goto X
Y:
	if r == 0 {
		bl = d
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if r < 0 {
		bl = bk
		goto o
	}
	aa = bk
	ab = d
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	bm = d
	bn = bl
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3748(m, aa, ab, E)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		s = d
		t = aa
		u = ab
		v = n
		w = 5
		goto b
	}
	goto k
ab:
	m.G0 = i + 16
	m.StepsLeft = b
	return 2
}
func Fn4026(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bD, bE, bF, bG, bH, n, bI, bJ, bK, bL, bM, bN, bO, e, aW int32
	var aX, L, aY, N, O, bP, bQ, bR, bS, bT, bU, bV, j, bW, bX, aZ int32
	var bY, a0, x, bZ, P, c, k, b0, a1, a2, b1, b2, b3, b4, b5, as int32
	var b6, b7, b8, y, at, a3, b9, ca, cb, cc, cd, ce, cf, a4, cg, z int32
	var ch, a5, a6, ci, cj, Q, ck, a7, cl, cm, R, cn, co, cp, cq, cr int32
	var cs, au, ct, cu, cv, av, cw, aw, cx, S, cy, cz, ax, a8, cA, a9 int32
	var cB, T, U, f, g, cC, cD, V, W, cE, ba, cF, ay, az, cG, cH int32
	var cI, cJ, cK, cL, bb, cM, cN, X, aA, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, bc, cW, cX, bd, cY, cZ, c0, c1, c2, c3, c4, be, c5, c6, c7 int32
	var bf, c8, h, c9, da, db, aB, bg, bh, Y, dc, bi, dd, Z, de, df int32
	var dg, dh, di, aa, dj, dk, dl, dm, d, A, bj, B, dn, do, dp, dq int32
	var dr, ds, dt, C, du, v, dv, dw, bk, bl, aC, ab, ac, dx, ad, aD int32
	var aE, dy, bm, dz, dA, bn, dB, bo, dC, aF, bp, dD, D, E, F, dE int32
	var bq, dF, dG, br, dH, i, dI, dJ, dK, dL, bs, dM, bt, bu, ae, G int32
	var dN, H, af, ag, ah, dO, dP, dQ, ai, aj, ak, al, am, dR, dS, dT int32
	var dU, dV, dW, an, dX, dY, dZ, bv, d0, bw, w, d1, d2, aG, d3, d4 int32
	var I, J, d5, d6, d7, ao, aH, aI, aJ, aK, d8, aL, d9, ea, eb, ec int32
	var ed, ap, ee, ef, eg, eh, aq, aM, aN, aO, ei, ej, ek, el, em, en int32
	var eo, ep, bx, by, eq, er, bz, es, et, eu, ev, ew, ex, ey, ar, ez int32
	var eA, eB, bA, eC, bB, aP, aQ, K, aR, aS, eD, aT, aU, eE, eF, eG int32
	var bC, aV, eH, o, p, q, r, s, t, eI, eJ, eK, eL, eM, eN, u int32
	var eO, eP, eQ int32
	l = 0
	bD = m.G1
	if bD == 2 {
		goto o
	}
	e = l0
	aW = l
	aX = l
	L = l
	aY = l
	N = l
	O = l
p:
	bP = m.G1
	if bP == 2 {
		goto q
	}
	j = l
r:
	bW = m.G1
	if bW == 0 {
		goto s
	}
	P = aW
	c = aX
	k = aY
t:
	b0 = m.G1
	a1 = 0
	if base.B2i32(b0 == a1)|base.B2i32(j == a1) != 0 {
		goto u
	}
	aw = P
v:
	cx = m.G1
	if cx != 0 {
		goto w
	}
	S = base.B2i32(aw == 0)
x:
	cy = m.G1
	if cy == 0 {
		goto y
	}
	T = S
	U = L
	f = N
	g = O
z:
	cC = m.G1
	if cC == 0 {
		goto A
	}
	V = T
	W = U
B:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
D:
	ay = V
	az = W
E:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(j == 2) != 0 {
		goto F
	}
	h = az
G:
	c9 = m.G1
	if c9 == 0 {
		goto H
	}
	Y = ay
I:
	dc = m.G1
	if Y != 0 {
		goto J
	}
	bi = 1
K:
	if bi != 0 {
		goto L
	}
	w = h
M:
	d1 = m.G1
	if d1 == 0 {
		goto N
	}
	I = e
	J = Y
O:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(j == 4) != 0 {
		goto P
	}
Q:
	d7 = m.G1
	if d7 == 0 {
		aP = I
		aQ = J
		K = w
		aR = f
		aS = g
		goto i
	}
	ao = I
	aH = J
	aI = w
	aJ = f
	aK = g
R:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(j == 5) != 0 {
		goto S
	}
	bB = aI
T:
	aP = ao
	aQ = aH
	K = bB
	aR = aJ
	aS = aK
i:
	eD = m.G1
	if eD == 0 {
		goto U
	}
	aU = aQ
V:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(j == 6) != 0 {
		goto W
	}
	bC = aU
X:
	aV = bC
j:
	eH = m.G1
	if eH == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 28
	bH = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e = bI
	aW = bJ
	aX = bK
	L = bO
	aY = bL
	N = bM
	O = bN
	goto p
a:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = t
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = s
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 28
	m.StepsLeft = b
	return 0
q:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	j = bV
	goto r
s:
	bX = m.G0
	aZ = bX - 48
	m.G0 = aZ
	bY = *(*int32)(unsafe.Add(a, _consts[69]))
	if e == 0 {
		goto k
	}
	if e&3 != 0 {
		goto k
	}
	x = e + 4
b:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)))
	P = bZ
	c = aZ
	k = bY
	goto t
k:
	switch e {
	case 0:
		x = 18725124
		goto b
	default:
	case 2:
		goto Z
	case 6:
		goto aa
	}
	if e&1 != 0 {
		goto ab
	}
	a0 = 18726620
ac:
	x = a0
	goto b
aa:
	x = 18725120
	goto b
Z:
	x = 18725116
	goto b
ab:
	a0 = 18725052
	goto ac
u:
	a2 = 0
	b1 = m.G1
	if b1 == 2 {
		goto ad
	}
	y = P
	at = k
	a3 = a2
ae:
	b9 = m.G1
	if b9 == 2 {
		goto af
	}
	a4 = a2
ag:
	cg = m.G1
	if cg == 0 {
		goto ah
	}
	z = a3
ai:
	ch = m.G1
	a5 = 0
	if base.B2i32(ch == a5)|base.B2i32(a4 == a5) != 0 {
		goto aj
	}
	Q = y
ak:
	ck = m.G1
	if ck == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cw = m.G1
	if cw == 1 {
		o = e
		p = P
		q = L
		r = N
		s = O
		t = 0
		goto a
	}
	aw = av
	goto v
ad:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 12
	b5 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(as)))
	b7 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	y = b6
	at = b7
	a3 = b8
	goto ae
am:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = a6
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(au))) = y
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = z
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 12
	av = 0
	goto d
af:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	a4 = cf
	goto ag
ah:
	if y != 0 {
		z = 0
		goto ai
	}
	av = 1
	goto d
aj:
	a6 = 0
	m.StepsLeft = b - 1
	ci = Fn8618(m, y, at, a6)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto am
	}
	Q = ci
	goto ak
al:
	if Q == 0 {
		R = z
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if a7 == 0 {
		R = z
		goto e
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if cl&15 == 7 {
		R = z
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = int32(uint32(cm)>>20) & 1
e:
	av = R
	goto d
w:
	S = aw
	goto x
y:
	if S != 0 {
		ao = e
		aH = S
		aI = L
		aJ = N
		aK = O
		goto R
	}
	cz = *(*int32)(unsafe.Add(a, _consts[70]))
	ax = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax
	a8 = 2
	if e == a8 {
		aV = a8
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	a9 = *(*int32)(unsafe.Add(a, uint32(cA+12)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(a9+20))))
	T = a9
	U = base.B2i32(cB&32 == 0)
	f = ax
	g = cz
	goto z
A:
	if U != 0 {
		ay = T
		az = U
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	cD = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cD
	V = T + 16
	W = c + 4
	goto B
C:
	m.StepsLeft = b - 1
	Fn9101(m, W, V, 0)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cF = m.G1
	if cF == ba {
		o = e
		p = V
		q = W
		r = f
		s = g
		t = ba
		goto a
	}
	goto D
F:
	cH = m.G1
	if cH == 2 {
		goto an
	}
	X = e
	aA = 3537
ao:
	cO = m.G1
	cP = m.G1
	if cP == 2 {
		goto ap
	}
	bc = 0
aq:
	if base.B2i32(cO == 0)|base.B2i32(bc == 0) != 0 {
		goto ar
	}
	bd = X
as:
	cY = m.G1
	if cY == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c8 = m.G1
	if c8 == 1 {
		o = e
		p = ay
		q = az
		r = f
		s = g
		t = 2
		goto a
	}
	h = bf
	goto G
an:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 8
	cL = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(bb)))
	cN = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	X = cM
	aA = cN
	goto ao
au:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(be))) = X
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = aA
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 8
	bf = 0
	goto l
ap:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	bc = cV
	goto aq
ar:
	m.StepsLeft = b - 1
	cW = Fn8485(m, X, aA, 2)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto au
	}
	bd = cW
	goto as
at:
	bf = bd
	goto l
H:
	if h == 0 {
		goto f
	}
	if h&3 != 0 {
		goto f
	}
	da = *(*int32)(unsafe.Add(a, uint32(h)))
	if da&31 != 12 {
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aB = db & -2
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB == 18091032 {
		bh = 1
		goto aw
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aB+52)))
	if bg != 0 {
		aB = bg
		goto av
	}
f:
	bh = 0
aw:
	Y = base.B2i32(bh == 0)
	goto I
J:
	bi = dc
	goto K
L:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(j == 3) != 0 {
		goto ax
	}
	bw = h
ay:
	w = bw
	goto M
ax:
	Z = 0
	de = m.G1
	if de == 2 {
		goto az
	}
	d = h
	A = Z
	bj = Z
	B = Z
aA:
	dn = m.G1
	if dn == 2 {
		goto aB
	}
	C = Z
aC:
	du = m.G1
	if du != 0 {
		goto aD
	}
	v = base.B2i32(d == 0)
aE:
	dv = m.G1
	if dv == 0 {
		goto aF
	}
	aC = A
	ab = v
	ac = B
aG:
	dx = m.G1
	if dx == 0 {
		goto aH
	}
	aE = aC
aI:
	dy = m.G1
	bm = 0
	if base.B2i32(dy == bm)|base.B2i32(C == bm) != 0 {
		goto aJ
	}
aK:
	dA = m.G1
	if dA == 0 {
		goto aL
	}
	bn = aE
aM:
	dB = m.G1
	if dB == 0 {
		goto aN
	}
	D = bn
	E = ab
	F = ac
aO:
	dE = m.G1
	if D != 0 {
		goto aP
	}
	bq = 1
aQ:
	if bq == 0 {
		ae = d
		G = D
		goto g
	}
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(C == 1) != 0 {
		goto aR
	}
	i = D
aS:
	dI = m.G1
	if dI == 0 {
		goto aT
	}
aU:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(C == 2) != 0 {
		goto aV
	}
aW:
	dL = m.G1
	if dL == 0 {
		goto aX
	}
	bt = d
	bu = i
aY:
	ae = bt
	G = bu
g:
	dN = m.G1
	if dN == 0 {
		goto aZ
	}
	H = ae
	af = G
	ag = E
	ah = F
h:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(C == 3) != 0 {
		goto a0
	}
a1:
	dQ = m.G1
	if dQ == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d0 = m.G1
	if d0 == 1 {
		o = e
		p = Y
		q = h
		r = f
		s = g
		t = 3
		goto a
	}
	bw = bv
	goto ay
az:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 16
	di = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(aa)))
	dk = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	d = dj
	A = dm
	bj = dk
	B = dl
	goto aA
c:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = am
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ai
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = al
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	bv = 0
	goto m
aB:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	C = dt
	goto aC
aD:
	v = bj
	goto aE
aF:
	if v != 0 {
		H = d
		af = A
		ag = v
		ah = B
		goto h
	}
	if d&3 != 0 {
		H = d
		af = A
		ag = v
		ah = B
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	if dw&31 != 12 {
		H = d
		af = A
		ag = v
		ah = B
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bl = bk & -2
	aC = bl
	ab = bl
	ac = bk
	goto aG
aH:
	ad = aC
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 18091032 {
		bn = ad
		goto aM
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if aD != 0 {
		ad = aD
		goto a3
	}
	aE = aD
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4019(m, ab, 18091032)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		ai = d
		aj = aE
		ak = ab
		al = ac
		am = 0
		goto c
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bo = d + 20
	if ac&1 == 0 {
		goto a4
	}
	aF = bo
a5:
	bp = aF + 4
	dD = *(*int32)(unsafe.Add(a, uint32(bp)))
	D = dD
	E = aF
	F = bp
	goto aO
a4:
	dC = *(*int32)(unsafe.Add(a, uint32(bo)))
	aF = dC
	goto a5
aP:
	bq = dE
	goto aQ
aR:
	m.StepsLeft = b - 1
	dG = Fn9054(m, d)
	a = m.M
	b = m.StepsLeft
	br = 1
	dH = m.G1
	if dH == br {
		ai = d
		aj = D
		ak = E
		al = F
		am = br
		goto c
	}
	i = dG
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	if i == 0 {
		ae = d
		G = i
		goto g
	}
	if i&3 != 0 {
		ae = d
		G = i
		goto g
	}
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn4467(m, d, i)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		ai = d
		aj = i
		ak = E
		al = F
		am = 2
		goto c
	}
	goto aW
aX:
	bs = E + 4
	dM = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = bs
	bu = dM
	goto aY
aZ:
	bv = G
	goto m
a0:
	m.StepsLeft = b - 1
	Fn4020(m, H, 16890617)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		ai = H
		aj = af
		ak = ag
		al = ah
		am = 3
		goto c
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	d2 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aG = *(*int32)(unsafe.Add(a, uint32(d2+12)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(aG+20))))
	if d3&64 == 0 {
		aP = e
		aQ = aG
		K = w
		aR = f
		aS = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	d4 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d4
	I = c + 4
	J = aG + 16
	goto O
P:
	m.StepsLeft = b - 1
	Fn9101(m, I, J, 0)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		o = I
		p = J
		q = w
		r = f
		s = g
		t = 4
		goto a
	}
	goto Q
S:
	aL = 0
	d9 = m.G1
	if d9 == 2 {
		goto a6
	}
	aq = ao
	aM = k
	aN = aL
	aO = aL
a7:
	ei = m.G1
	ej = m.G1
	if ej == 2 {
		goto a8
	}
	bx = aL
a9:
	if base.B2i32(ei == 0)|base.B2i32(bx == 0) != 0 {
		goto ba
	}
	bz = aq
bb:
	es = m.G1
	if es == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eC = m.G1
	if eC == 1 {
		o = ao
		p = aH
		q = aI
		r = aJ
		s = aK
		t = 5
		goto a
	}
	bB = bA
	goto T
a6:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 16
	ed = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(ap)))
	ef = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = ee
	aM = ef
	aN = eg
	aO = eh
	goto a7
bd:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aO
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 16
	bA = 0
	goto n
a8:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bx = ep
	goto a9
ba:
	by = 1
	m.StepsLeft = b - 1
	eq = Fn8649(m, aq, aM, aN, aO, by)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == by {
		goto bd
	}
	bz = eq
	goto bb
bc:
	bA = bz
	goto n
U:
	aT = 2
	if K == aT {
		aV = aT
		goto j
	}
	aU = aT
	goto V
W:
	m.StepsLeft = b - 1
	eF = Fn4027(m, K)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		o = aP
		p = aU
		q = K
		r = aR
		s = aS
		t = 6
		goto a
	}
	bC = eF
	goto X
Y:
	m.G0 = c + 48
	m.StepsLeft = b
	return aV
}
func Fn4250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, bJ, bK, bL, bM, bN, x, bO, bP, bQ, bR, bS, bT, bU, aO, aP int32
	var O, s, r, ag, y, bV, bW, bX, bY, bZ, b0, b1, e, b2, b3, ah int32
	var c, P, b4, aQ, b5, b6, t, b7, ai, Q, b8, aR, aS, aj, b9, ca int32
	var cb, cc, cd, ce, cf, cg, R, ch, ci, cj, ck, cl, cm, cn, co, aT int32
	var aU, cp, cq, aV, cr, cs, ct, cu, cv, cw, aW, cx, cy, cz, cA, cB int32
	var aX, aY, cC, aZ, f, cD, a0, E, g, cE, a1, cF, a2, cG, cH, cI int32
	var cJ, cK, a3, cL, cM, F, a4, cN, cO, cP, cQ, cR, cS, cT, a5, cU int32
	var cV, ak, cW, a6, cX, cY, a7, cZ, c0, c1, c2, c3, c4, c5, a8, c6 int32
	var c7, c8, a9, c9, al, da, d, db, dc, dd, G, de, ba, df, dg, dh int32
	var di, dj, bb, dk, dl, S, bc, dm, am, dn, do, dp, dq, dr, ds, dt int32
	var du, bd, dv, dw, an, dx, be, dy, dz, ao, dA, dB, dC, dD, dE, dF int32
	var bf, dG, dH, dI, bg, dJ, u, dK, dL, dM, bh, dN, H, h, dO, ap int32
	var dP, dQ, dR, dS, dT, T, dU, dV, dW, dX, B, U, bi, bj, dY, dZ int32
	var d0, d1, d2, d3, d4, aq, d5, d6, bk, I, z, d7, d8, bl, d9, ea int32
	var bm, V, eb, bn, ec, ed, ar, as, ee, bo, ef, eg, bp, bq, br, bs int32
	var eh, ei, ej, ek, el, em, W, en, eo, ep, bt, eq, at, er, C, es int32
	var X, et, au, eu, ev, ew, ex, ey, J, ez, eA, eB, eC, eD, D, v int32
	var Y, bu, bv, eE, eF, eG, eH, eI, eJ, eK, bw, eL, eM, av, eN, aw int32
	var ax, ay, eO, az, w, bx, eP, eQ, aA, eR, Z, eS, by, aB, eT, aa int32
	var eU, eV, eW, bz, eX, bA, K, eY, eZ, aC, e0, e1, e2, e3, e4, e5 int32
	var e6, L, e7, e8, e9, bB, fa, ab, fb, N, fc, fd, fe, aD, ff, aE int32
	var aF, fg, ac, fh, fi, fj, bC, bD, aG, fk, aH, fl, fm, ad, fn, fo int32
	var fp, fq, fr, fs, aI, ft, fu, fv, ae, aJ, aK, fw, fx, fy, fz, fA int32
	var fB, fC, aL, fD, bE, fE, fF, aM, fG, bF, fH, fI, bG, bH, fJ, fK int32
	var fL, fM, fN, fO, aN, fP, fQ, fR, fS, fT, bI, fU, i, j, k, l int32
	var n, o, p, q, fV, fW, fX, fY, fZ, f0, A, f1, f2, f3 int32
	af = 0
	bJ = m.G1
	if bJ == 2 {
		goto n
	}
	aO = l0
	aP = l1
	O = l2
	s = l3
	r = l4
	ag = af
	y = af
o:
	bV = m.G1
	if bV == 2 {
		goto p
	}
	e = af
q:
	b2 = m.G1
	if b2 == 0 {
		goto r
	}
	c = aO
	P = aP
s:
	b4 = m.G1
	aQ = 0
	if base.B2i32(b4 == aQ)|base.B2i32(e == aQ) != 0 {
		goto t
	}
	t = O
u:
	b7 = m.G1
	if b7 == 0 {
		goto v
	}
	ai = P
	Q = ag
w:
	b8 = m.G1
	if b8 == 0 {
		goto x
	}
	aj = ai
y:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	aZ = aj
A:
	f = aZ
b:
	cD = m.G1
	if cD == 0 {
		goto B
	}
	E = s
	g = Q
C:
	cE = m.G1
	if E != 0 {
		goto D
	}
	a1 = 1
E:
	if a1 != 0 {
		goto F
	}
	d = t
G:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
I:
	dd = m.G1
	if dd == 0 {
		goto J
	}
	G = E
K:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	u = y
M:
	dK = m.G1
	if dK == 0 {
		goto N
	}
	H = d
	h = G
O:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
	at = r
Q:
	er = m.G1
	if er != 0 {
		goto R
	}
	C = base.B2i32(at&-3 == 0)
S:
	es = m.G1
	if es == 0 {
		goto T
	}
	X = H
U:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
	ab = X
W:
	fb = m.G1
	if fb == 0 {
		goto X
	}
	N = f
Y:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(e == 7) != 0 {
		goto Z
	}
	aD = ab
aa:
	ff = m.G1
	if ff == 0 {
		bD = N
		aG = aD
		goto ab
	}
	aE = N
	aF = aD
ac:
	fg = m.G1
	if fg == 0 {
		goto ad
	}
	ac = aE
ae:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(e == 8) != 0 {
		goto af
	}
	bC = aF
ag:
	bD = ac
	aG = bC
ab:
	fk = m.G1
	if fk == 0 {
		goto ah
	}
	aH = bD
ai:
	fl = m.G1
	if fl == 0 {
		goto aj
	}
	ad = c
ak:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(e == 9) != 0 {
		goto al
	}
am:
	fT = m.G1
	if fT == 0 {
		goto an
	}
	bI = ad
ao:
	fU = m.G1
	if fU == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 28
	bN = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(x)))
	bP = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(x)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aO = bO
	aP = bU
	O = bP
	s = bQ
	r = bR
	ag = bS
	y = bT
	goto o
a:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = q
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = p
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 28
	m.StepsLeft = b
	return 0
p:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	e = b1
	goto q
r:
	b3 = m.G0
	ah = b3 - 32
	m.G0 = ah
	c = ah
	P = ah + 24
	goto s
t:
	m.StepsLeft = b - 1
	b5 = Fn4251(m, O, P)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		i = c
		j = P
		k = O
		l = s
		n = r
		o = ag
		p = y
		q = 0
		goto a
	}
	t = b5
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	ai = 511
	Q = base.B2i32(s == 2)
	goto w
x:
	if Q != 0 {
		f = ai
		goto b
	}
	aR = 0
	aS = base.B2i32(s&1 == aR)
	if aS != aR {
		aj = aS
		goto y
	}
	f = s >> 1
	goto b
z:
	ca = m.G1
	if ca == 2 {
		goto aq
	}
	R = s
ar:
	ch = m.G1
	ci = m.G1
	if ci == 2 {
		goto as
	}
	aT = 0
at:
	if base.B2i32(ch == 0)|base.B2i32(aT == 0) != 0 {
		goto au
	}
	aV = R
av:
	cr = m.G1
	if cr == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aY = 1
	cC = m.G1
	if cC == aY {
		i = c
		j = aj
		k = t
		l = s
		n = r
		o = Q
		p = y
		q = aY
		goto a
	}
	aZ = aX
	goto A
aq:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	R = cg
	goto ar
ax:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aU
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + aW
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = R
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + aW
	aX = 0
	goto c
as:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aT = co
	goto at
au:
	aU = 0
	m.StepsLeft = b - 1
	cp = Fn5926(m, R, aU)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto ax
	}
	aV = cp
	goto av
aw:
	aX = aV
	goto c
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	E = base.B2i32(a0 != t)
	g = a0
	goto C
D:
	a1 = cE
	goto E
F:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(e == 2) != 0 {
		goto ay
	}
	al = t
az:
	da = m.G1
	if da == 0 {
		goto aA
	}
aB:
	d = al
	goto G
ay:
	a2 = 0
	cG = m.G1
	if cG == 2 {
		goto aC
	}
	F = t
	a4 = a2
aD:
	cN = m.G1
	if cN == 2 {
		goto aE
	}
	a5 = a2
aF:
	cU = m.G1
	if cU == 0 {
		goto aG
	}
	ak = a4
aH:
	cW = m.G1
	a6 = 0
	if base.B2i32(cW == a6)|base.B2i32(a5 == a6) != 0 {
		goto aI
	}
	a7 = F
aJ:
	cZ = m.G1
	if cZ == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c9 = m.G1
	if c9 == 1 {
		i = c
		j = f
		k = t
		l = E
		n = r
		o = g
		p = y
		q = 2
		goto a
	}
	al = a9
	goto az
aC:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 8
	cK = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(a3)))
	cM = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	F = cL
	a4 = cM
	goto aD
aL:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = F
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = ak
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 8
	a9 = 0
	goto d
aE:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	a5 = cT
	goto aF
aG:
	m.StepsLeft = b - 1
	cV = Fn6057(m, F)
	a = m.M
	b = m.StepsLeft
	ak = cV
	goto aH
aI:
	m.StepsLeft = b - 1
	cX = Fn7557(m, ak, F)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto aL
	}
	a7 = cX
	goto aJ
aK:
	a9 = a7
	goto d
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = al
	goto aB
H:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		i = c
		j = f
		k = d
		l = E
		n = r
		o = g
		p = y
		q = 3
		goto a
	}
	goto I
J:
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 0
e:
	G = d + 16
	goto K
L:
	ba = 0
	df = m.G1
	if df == 2 {
		goto aM
	}
	S = d
	bc = ba
aN:
	dm = m.G1
	if dm != 0 {
		goto aO
	}
	am = 0
aP:
	dn = m.G1
	do = m.G1
	if do == 2 {
		goto aQ
	}
	bd = ba
aR:
	if base.B2i32(dn == 0)|base.B2i32(bd == 0) != 0 {
		goto aS
	}
	an = S
aT:
	dx = m.G1
	if dx == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dJ = m.G1
	if dJ == 1 {
		i = c
		j = f
		k = d
		l = G
		n = r
		o = g
		p = y
		q = 4
		goto a
	}
	u = bg
	goto M
aV:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = S
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = am
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 8
	bg = 0
	goto f
aM:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 8
	dj = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(bb)))
	dl = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	S = dk
	bc = dl
	goto aN
aO:
	am = bc
	goto aP
aQ:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bd = du
	goto aR
aS:
	m.StepsLeft = b - 1
	dv = Fn3568(m, S)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto aV
	}
	an = dv
	goto aT
aU:
	if an < 0 {
		ao = am
		goto g
	}
	be = an & 16777215
	dy = *(*int32)(unsafe.Add(a, _consts[6]))
	if dy <= be {
		ao = 0
		goto g
	}
	dz = *(*int32)(unsafe.Add(a, uint32(be<<4)+uint32(_consts[7])))
	ao = dz
g:
	bg = ao
	goto f
N:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dL&32 != 0 {
		goto aW
	}
	bh = G
aX:
	dN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	H = dN
	h = bh
	goto O
aW:
	dM = *(*int32)(unsafe.Add(a, uint32(G)))
	bh = dM
	goto aX
P:
	ap = 0
	dP = m.G1
	if dP == 2 {
		goto aY
	}
	B = r
	U = 16800619
	bi = ap
	bj = ap
aZ:
	dY = m.G1
	if dY == 2 {
		goto a0
	}
	aq = ap
a1:
	d5 = m.G1
	if d5 == 0 {
		goto a2
	}
	I = bi
	z = bj
a3:
	d7 = m.G1
	if d7 == 0 {
		goto a4
	}
	d8 = m.G1
	bl = 0
	if base.B2i32(d8 == bl)|base.B2i32(aq == bl) != 0 {
		goto a5
	}
a6:
	ea = m.G1
	if ea != 0 {
		goto a7
	}
	bm = base.B2i32(B != 2)
a8:
	V = bm
h:
	eb = m.G1
	if eb == 0 {
		goto a9
	}
	bn = V
ba:
	ec = m.G1
	if ec == 0 {
		goto bb
	}
	ar = B
	as = U
bc:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(aq == 1) != 0 {
		goto bd
	}
be:
	eg = m.G1
	if eg == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eq = m.G1
	if eq == 1 {
		i = c
		j = f
		k = H
		l = h
		n = r
		o = g
		p = u
		q = 5
		goto a
	}
	at = bt
	goto Q
aY:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 16
	dT = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(T)))
	dV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(T)+12))
	B = dU
	U = dV
	bi = dX
	bj = dW
	goto aZ
j:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bs
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bp
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = br
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 16
	bt = 0
	goto i
a0:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aq = d4
	goto a1
a2:
	d6 = m.G0
	bk = d6 - 32
	m.G0 = bk
	I = 1
	z = bk
	goto a3
a4:
	switch B {
	case 0:
		goto bg
	default:
	case 6:
		V = I
		goto h
	}
	bn = I
	goto ba
bg:
	V = 0
	goto h
a5:
	m.StepsLeft = b - 1
	Fn4006(m, 17977440, z)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		bp = B
		bq = U
		br = I
		bs = 0
		goto j
	}
	goto a6
a7:
	bm = I
	goto a8
a9:
	m.G0 = z + 32
	bt = V
	goto i
bb:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = B
	ed = *(*int32)(unsafe.Add(a, _consts[8]))
	ar = ed
	as = z + 16
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn3993(m, ar, 17977440, as)
	a = m.M
	b = m.StepsLeft
	bo = 1
	ef = m.G1
	if ef == bo {
		bp = ar
		bq = as
		br = bn
		bs = bo
		goto j
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	C = at
	goto S
T:
	if C != 0 {
		aE = f
		aF = H
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	X = H + h
	goto U
V:
	au = 0
	eu = m.G1
	if eu == 2 {
		goto bh
	}
	D = h
	v = X
	Y = u
	bu = au
	bv = au
bi:
	eE = m.G1
	if eE == 2 {
		goto bj
	}
	bw = au
bk:
	eL = m.G1
	if eL == 0 {
		goto bl
	}
	aw = D
	ax = bu
	ay = bv
bm:
	eO = m.G1
	if eO == 0 {
		goto bn
	}
	az = ay
bo:
	w = aw
	bx = ax
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = m.G1
	if eP == 0 {
		goto bq
	}
	aA = bx
br:
	eR = m.G1
	if eR == 0 {
		goto bs
	}
	aB = aA
bt:
	eT = m.G1
	aa = 0
	eU = m.G1
	if base.B2i32(az&base.B2i32(eT == aa) == aa)&(base.B2i32(eU == aa)|base.B2i32(bw == aa)) != 0 {
		goto bu
	}
	bz = aB
bv:
	eX = m.G1
	if eX != 0 {
		goto bw
	}
	bA = bz + w
bx:
	K = bA
by:
	eY = m.G1
	if eY == 0 {
		goto bz
	}
bA:
	aC = K
k:
	e0 = m.G1
	if e0 == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fa = m.G1
	if fa == 1 {
		i = c
		j = f
		k = X
		l = h
		n = C
		o = g
		p = u
		q = 6
		goto a
	}
	ab = bB
	goto W
bh:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 20
	ey = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(J)))
	eA = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(J)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(J)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	D = ez
	v = eD
	Y = eA
	bu = eB
	bv = eC
	goto bi
bC:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(L))) = w
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = az
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 20
	bB = 0
	goto l
bj:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	bw = eK
	goto bk
bl:
	if uint32(D) < uint32(v) {
		goto bD
	}
	av = D
bE:
	m.StepsLeft = b - 1
	eN = Fn3564(m, Y)
	a = m.M
	b = m.StepsLeft
	aw = av
	ax = eN
	ay = base.B2i32(uint32(v) <= uint32(av))
	goto bm
bD:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	av = base.B2i32(eM == 47) + D
	goto bE
bn:
	if ay != 0 {
		aC = aw
		goto k
	}
	az = base.B2i32(uint32(ax) < 3)
	goto bo
bq:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aA = base.B2i32(eQ != 47)
	goto br
bs:
	if aA != 0 {
		aB = 1
		goto bt
	}
	Z = w + 1
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(v) <= uint32(Z) {
		aC = w
		goto k
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	by = Z + 1
	if eS == 47 {
		Z = by
		goto bF
	}
	K = by - 1
	goto by
bu:
	m.StepsLeft = b - 1
	eV = Fn3608(m, w, v, Y)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		goto bC
	}
	bz = eV
	goto bv
bw:
	bA = w
	goto bx
bz:
	eZ = base.B2i32(uint32(K) < uint32(v))
	if uint32(K) < uint32(v) {
		w = K
		bx = eZ
		goto bp
	}
	goto bA
bB:
	bB = aC
	goto l
X:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	N = c + 4
	goto Y
Z:
	m.StepsLeft = b - 1
	fd = Fn8092(m, 2374, N, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		i = c
		j = N
		k = ab
		l = h
		n = C
		o = g
		p = u
		q = 7
		goto a
	}
	aD = fd
	goto aa
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	ac = c + 4
	goto ae
af:
	m.StepsLeft = b - 1
	fi = Fn8092(m, 2375, ac, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		i = c
		j = ac
		k = aF
		l = h
		n = C
		o = g
		p = u
		q = 8
		goto a
	}
	bC = fi
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 28
	aH = base.B2i32(0 <= aG)
	goto ai
aj:
	if aH != 0 {
		bI = c
		goto ao
	}
	fm = *(*int32)(unsafe.Add(a, _consts[46]))
	ad = fm
	goto ak
al:
	fo = m.G1
	if fo == 2 {
		goto bG
	}
	ae = 16825733
	aJ = ad
	aK = g
bH:
	fw = m.G1
	if fw == 2 {
		goto bI
	}
	aL = 0
bJ:
	fD = m.G1
	bE = 0
	if base.B2i32(fD == bE)|base.B2i32(aL == bE) != 0 {
		goto bK
	}
	aM = ae
bL:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(aL == 1) != 0 {
		goto bM
	}
bN:
	fI = m.G1
	if fI == 0 {
		goto bO
	}
bP:
	fS = m.G1
	if fS == 1 {
		i = ad
		j = aH
		k = aG
		l = h
		n = C
		o = g
		p = u
		q = 9
		goto a
	}
	goto am
bG:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 12
	fs = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(aI)))
	fu = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	ae = ft
	aJ = fu
	aK = fv
	goto bH
m:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = bH
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bG
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aK
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 12
	goto bP
bI:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	aL = fC
	goto bJ
bK:
	m.StepsLeft = b - 1
	fE = Fn4099(m, ae, aJ, aK)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		bG = ae
		bH = 0
		goto m
	}
	aM = fE
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn4122(m, aM)
	a = m.M
	b = m.StepsLeft
	bF = 1
	fH = m.G1
	if fH == bF {
		bG = aM
		bH = bF
		goto m
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.G0 = bI + 32
	m.StepsLeft = b
	return 1
}
func Fn4293(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bP, bQ, bR, bS, bT, x, bU, bV, bW, bX, bY, bZ, g, s, ar int32
	var aW, aX, u, b0, b1, b2, b3, b4, b5, b6, e, b7, b8, as, c, U int32
	var b9, aY, aZ, a0, at, ca, E, F, cb, a1, cc, a2, cd, ce, au, cf int32
	var G, cg, av, ch, ci, cj, ck, cl, H, cm, cn, co, cp, cq, V, aw int32
	var ax, ay, az, cr, cs, ct, cu, cv, cw, cx, cy, a3, a4, cz, cA, a5 int32
	var cB, cC, cD, cE, cF, cG, cH, I, cI, cJ, cK, a6, a7, cL, aA, cM int32
	var W, cN, aB, cO, cP, cQ, cR, cS, a8, cT, cU, X, a9, cV, cW, cX int32
	var cY, cZ, c0, c1, ba, c2, bb, v, bc, c3, c4, c5, bd, c6, c7, aC int32
	var c8, be, c9, da, db, dc, dd, de, df, bf, dg, dh, di, bg, dj, bh int32
	var dk, dl, bi, Y, Z, aD, dm, aa, dn, do, dp, dq, dr, ab, ds, dt int32
	var du, dv, d, bj, bk, J, dw, dx, dy, dz, dA, dB, dC, y, dD, dE int32
	var bl, bm, ac, aE, dF, bn, aF, dG, bo, dH, dI, o, dJ, ad, dK, ae int32
	var bp, bq, K, aG, dL, dM, br, dN, L, dO, dP, dQ, af, ag, dR, dS int32
	var dT, bs, w, z, A, B, dU, dV, dW, ah, dX, dY, dZ, bt, d0, N int32
	var O, P, Q, R, d1, d2, d3, d4, d5, d6, ai, d7, d8, d9, bu, ea int32
	var aH, eb, aI, aJ, ec, aK, ed, ee, ef, eg, eh, aj, ei, ej, ek, el int32
	var ak, aL, aM, bv, em, en, eo, ep, eq, er, es, bw, et, eu, ev, aN int32
	var aO, ew, bx, ex, ey, by, ez, eA, eB, eC, eD, eE, eF, al, eG, eH int32
	var eI, bz, eJ, f, eK, q, r, bA, bB, eL, bC, bD, eM, eN, bE, bF int32
	var eO, eP, bG, am, aP, eQ, eR, eS, p, eT, eU, t, bH, eV, eW, eX int32
	var S, eY, eZ, e0, bI, e1, an, e2, e3, T, e4, e5, e6, bJ, e7, e8 int32
	var ao, e9, fa, fb, fc, fd, fe, aQ, ff, fg, fh, ap, aR, aS, fi, fj int32
	var fk, fl, fm, fn, fo, aT, fp, bK, fq, fr, aU, fs, bL, ft, fu, bM int32
	var bN, fv, fw, fx, fy, fz, fA, aV, fB, fC, fD, fE, fF, bO, aq, fG int32
	var fH, fI, fJ, h, i, j, k, l, n, fK, fL, fM, fN, fO, fP, C int32
	var fQ, fR, fS int32
	_ = fH
	D = 0
	bP = m.G1
	if bP == 2 {
		goto k
	}
	g = l0
	s = l1
	ar = D
	aW = D
	aX = D
	u = D
l:
	b0 = m.G1
	if b0 == 2 {
		goto m
	}
	e = D
n:
	b7 = m.G1
	if b7 == 0 {
		goto o
	}
	c = aW
	U = aX
p:
	b9 = m.G1
	if b9 == 0 {
		goto q
	}
	E = ar
	F = U
r:
	cb = m.G1
	if E != 0 {
		goto s
	}
	a1 = 1
t:
	if a1 != 0 {
		goto u
	}
	G = E
v:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	aA = g
x:
	cM = m.G1
	if cM == 0 {
		goto y
	}
	W = aA
z:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	bh = W
B:
	dk = m.G1
	if dk == 0 {
		goto C
	}
	bi = bh
D:
	Y = bi
	Z = G
	aD = F
E:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	aH = Y
G:
	eb = m.G1
	if eb == 0 {
		goto H
	}
	aI = aH
	aJ = aD
I:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
	f = s
K:
	eK = m.G1
	if eK != 0 {
		goto L
	}
	q = f + 16
M:
	r = aI
	bA = Z
	bB = u
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = m.G1
	if eL == 0 {
		goto O
	}
	am = bA
	aP = bB
P:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
	p = am
R:
	eT = m.G1
	eU = m.G1
	if eU != 0 {
		goto S
	}
	t = base.B2i32(r != p)
T:
	if t != 0 {
		goto U
	}
	bH = 1
V:
	if bH != 0 {
		goto W
	}
	bI = r
X:
	e1 = m.G1
	if e1 != 0 {
		goto Y
	}
	an = base.B2i32(0 <= p)
Z:
	e2 = m.G1
	if e2 == 0 {
		goto aa
	}
	T = an
ab:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(e == 8) != 0 {
		goto ac
	}
	bJ = f
ad:
	e7 = m.G1
	if e7 == 0 {
		goto ae
	}
	ao = bJ
af:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(e == 9) != 0 {
		goto ag
	}
ah:
	fF = m.G1
	if fF == 0 {
		goto ai
	}
	bO = T
	aq = ao
aj:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(e == 10) != 0 {
		goto ak
	}
al:
	fJ = m.G1
	if fJ == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 24
	bT = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	bV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g = bU
	s = bZ
	ar = bV
	aW = bW
	aX = bX
	u = bY
	goto l
a:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = n
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = l
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 24
	m.StepsLeft = b
	return 0
m:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	e = b6
	goto n
o:
	b8 = m.G0
	as = b8 - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as))) = g
	c = as
	U = base.B2i32(g == 0)
	goto p
q:
	if U != 0 {
		at = U
		goto d
	}
	aY = g & 3
	if aY != 0 {
		at = aY
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	a0 = base.B2i32(aZ&31 == 5)
	if aZ&31 == 5 {
		Y = g
		Z = ar
		aD = a0
		goto E
	}
	at = a0
d:
	ca = *(*int32)(unsafe.Add(a, _consts[71]))
	E = ca
	F = at
	goto r
s:
	a1 = cb
	goto t
u:
	cc = m.G1
	a2 = 0
	if base.B2i32(cc == a2)|base.B2i32(e == a2) != 0 {
		goto an
	}
	au = E
ao:
	cf = m.G1
	if cf == 0 {
		goto ap
	}
aq:
	G = au
	goto v
an:
	m.StepsLeft = b - 1
	cd = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		h = g
		i = s
		j = E
		k = F
		l = u
		n = 0
		goto a
	}
	au = cd
	goto ao
ap:
	*(*int32)(unsafe.Add(a, _consts[71])) = au
	goto aq
w:
	av = 0
	ch = m.G1
	if ch == 2 {
		goto ar
	}
	V = g
	aw = G
	ax = av
	ay = av
	az = g
as:
	cr = m.G1
	cs = m.G1
	if cs == 2 {
		goto at
	}
	a3 = av
au:
	if base.B2i32(cr == 0)|base.B2i32(a3 == 0) != 0 {
		goto av
	}
	a5 = V
aw:
	cB = m.G1
	if cB == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a7 = 1
	cL = m.G1
	if cL == a7 {
		h = g
		i = s
		j = G
		k = F
		l = u
		n = a7
		goto a
	}
	aA = a6
	goto x
ar:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 20
	cl = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(H)))
	cn = *(*int32)(unsafe.Add(a, uint32(H)+4))
	co = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(H)+16))
	V = cm
	aw = cn
	ax = co
	ay = cp
	az = cq
	goto as
ay:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = a4
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(I))) = V
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = az
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 20
	a6 = 0
	goto e
at:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	a3 = cy
	goto au
av:
	a4 = 0
	m.StepsLeft = b - 1
	cz = Fn8637(m, V, aw, ax, ay, az, a4)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto ay
	}
	a5 = cz
	goto aw
ax:
	a6 = a5
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aA
	W = c + 4
	goto z
A:
	aB = 0
	cO = m.G1
	if cO == 2 {
		goto az
	}
	X = W
	a9 = aB
aA:
	cV = m.G1
	if cV == 2 {
		goto aB
	}
	ba = aB
aC:
	c2 = m.G1
	if c2 == 0 {
		goto aD
	}
	v = a9
	bc = aB
aE:
	c3 = m.G1
	if c3 == 0 {
		goto aF
	}
aG:
	c5 = m.G1
	bd = 0
	if base.B2i32(c5 == bd)|base.B2i32(ba == bd) != 0 {
		goto aH
	}
	aC = v
aI:
	c8 = m.G1
	if c8 == 0 {
		goto aJ
	}
aK:
	be = aC
aL:
	c9 = m.G1
	if c9 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dj = m.G1
	if dj == 1 {
		h = W
		i = s
		j = G
		k = F
		l = u
		n = 2
		goto a
	}
	bh = bg
	goto B
az:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(a8)))
	cU = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	X = cT
	a9 = cU
	goto aA
aN:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = X
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = v
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	bg = 0
	goto f
aB:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	ba = c1
	goto aC
aD:
	bb = *(*int32)(unsafe.Add(a, uint32(X)))
	v = bb
	bc = base.B2i32(bb == 0)
	goto aE
aF:
	if bc != 0 {
		goto g
	}
	if v&3 != 0 {
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if c4&31 == 5 {
		be = v
		goto aL
	}
g:
	goto aG
aH:
	m.StepsLeft = b - 1
	c6 = Fn6094(m, v, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aN
	}
	aC = c6
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(X))) = aC
	goto aK
aM:
	bg = be
	goto f
C:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = dl
	goto D
F:
	aa = 0
	dn = m.G1
	if dn == 2 {
		goto aO
	}
	d = Y
	bj = aa
	bk = aa
	J = aa
aP:
	dw = m.G1
	if dw == 2 {
		goto aQ
	}
	y = aa
aR:
	dD = m.G1
	if dD == 0 {
		goto aS
	}
	ac = bj
	aE = bk
aT:
	dF = m.G1
	if ac != 0 {
		goto aU
	}
	bn = 1
aV:
	aF = 0
	dG = m.G1
	if base.B2i32(dG == aF)|base.B2i32(y == aF) != 0 {
		goto aW
	}
	bo = aF
aX:
	if bo != 0 {
		goto aY
	}
	o = aE
aZ:
	dJ = m.G1
	if dJ != 0 {
		goto a0
	}
	ad = base.B2i32(o&-3 == 0)
a1:
	dK = m.G1
	if dK == 0 {
		goto a2
	}
	K = ad
	aG = J
a3:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(y == 1) != 0 {
		goto a4
	}
	L = aG
a5:
	dO = m.G1
	if dO == 0 {
		goto a6
	}
	af = K
	ag = o
a7:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(y == 2) != 0 {
		goto a8
	}
	bs = d
a9:
	w = bs
	z = af
	A = ag
	B = L
c:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(y == 3) != 0 {
		goto ba
	}
	ah = w
bb:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(y == 4) != 0 {
		goto bc
	}
	bt = ah
bd:
	d0 = m.G1
	if d0 == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ea = m.G1
	if ea == 1 {
		h = Y
		i = s
		j = Z
		k = aD
		l = u
		n = 3
		goto a
	}
	aH = bu
	goto G
aO:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 16
	dr = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(ab)))
	dt = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	du = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	d = ds
	bj = dt
	bk = dv
	J = du
	goto aP
b:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = R
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = N
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = Q
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	bu = 0
	goto h
aQ:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	y = dC
	goto aR
aS:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	bl = 127
	bm = int32(uint32(dE)>>22) & bl
	ac = base.B2i32(bm != bl)
	aE = bm
	goto aT
aU:
	bn = dF
	goto aV
aW:
	bo = bn
	goto aX
aY:
	m.StepsLeft = b - 1
	dH = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		N = d
		O = ac
		P = aE
		Q = J
		R = 0
		goto b
	}
	o = dH
	goto aZ
a0:
	ad = ac
	goto a1
a2:
	if ad != 0 {
		w = d
		z = ad
		A = o
		B = J
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[72]))
	if ae == o {
		w = d
		z = ae
		A = o
		B = J
		goto c
	}
	m.StepsLeft = b - 1
	bp = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	bq = base.B2i32(bp == 0)
	if bp == 0 {
		w = d
		z = ae
		A = o
		B = bq
		goto c
	}
	K = ae
	aG = bq
	goto a3
a4:
	m.StepsLeft = b - 1
	dM = Fn7542(m, d)
	a = m.M
	b = m.StepsLeft
	br = 1
	dN = m.G1
	if dN == br {
		N = d
		O = K
		P = o
		Q = aG
		R = br
		goto b
	}
	L = dM
	goto a5
a6:
	if L != 0 {
		w = d
		z = K
		A = o
		B = L
		goto c
	}
	m.StepsLeft = b - 1
	dP = Fn3575(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dQ = Fn3575(m, K)
	a = m.M
	b = m.StepsLeft
	af = dQ
	ag = dP
	goto a7
a8:
	m.StepsLeft = b - 1
	dS = Fn7566(m, d, ag, af)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		N = d
		O = af
		P = ag
		Q = L
		R = 2
		goto b
	}
	bs = dS
	goto a9
ba:
	m.StepsLeft = b - 1
	dV = Fn4284(m, w)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		N = w
		O = z
		P = A
		Q = B
		R = 3
		goto b
	}
	ah = dV
	goto bb
bc:
	m.StepsLeft = b - 1
	dY = Fn7572(m, ah)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		N = ah
		O = z
		P = A
		Q = B
		R = 4
		goto b
	}
	bt = dY
	goto bd
be:
	bu = bt
	goto h
H:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	aI = 100
	aJ = c
	goto I
J:
	aK = 0
	ed = m.G1
	if ed == 2 {
		goto bf
	}
	ak = aK
	aL = 100
	aM = s
	bv = aK
bg:
	em = m.G1
	if em == 2 {
		goto bh
	}
	bw = aK
bi:
	et = m.G1
	if et == 0 {
		goto bj
	}
	aN = aM
	aO = bv
bk:
	ew = m.G1
	bx = 0
	if base.B2i32(ew == bx)|base.B2i32(bw == bx) != 0 {
		goto bl
	}
	by = ak
bm:
	ez = m.G1
	if ez == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eJ = m.G1
	if eJ == 1 {
		h = aI
		i = s
		j = Z
		k = aJ
		l = u
		n = 4
		goto a
	}
	f = bz
	goto K
bf:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 16
	eh = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(aj)))
	ej = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	el = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = ei
	aL = ej
	aM = ek
	bv = el
	goto bg
bo:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = 0
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aO
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 16
	bz = 0
	goto i
bh:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bw = es
	goto bi
bj:
	eu = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	ev = Fn3564(m, aM)
	a = m.M
	b = m.StepsLeft
	aN = ev
	aO = eu
	goto bk
bl:
	m.StepsLeft = b - 1
	ex = Fn7552(m, aO, ak, aL, aN)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		goto bo
	}
	by = ex
	goto bm
bn:
	bz = by
	goto i
L:
	q = aJ
	goto M
O:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	bD = bC + 16
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+1)))
	if eM&32 != 0 {
		goto bp
	}
	bE = bD
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	eO = base.B2i32(bF&32 == 0)
	if bF&32 == 0 {
		goto br
	}
	eP = *(*int32)(unsafe.Add(a, uint32(q)))
	bG = eP
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	am = c + 4
	aP = eO
	goto P
bp:
	eN = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = eN
	goto bq
br:
	bG = q
	goto bs
Q:
	m.StepsLeft = b - 1
	eR = Fn8092(m, 2395, am, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		h = r
		i = f
		j = am
		k = q
		l = aP
		n = 5
		goto a
	}
	p = eR
	goto R
S:
	t = aP
	goto T
U:
	bH = eT
	goto V
W:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 6) != 0 {
		goto bt
	}
bu:
	eX = m.G1
	if eX != 0 {
		goto bv
	}
	S = r << 1
bw:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(e == 7) != 0 {
		goto bx
	}
by:
	e0 = m.G1
	if e0 == 0 {
		r = S
		bA = p
		bB = t
		goto N
	}
	bI = S
	goto X
bt:
	m.StepsLeft = b - 1
	Fn7609(m, f, r)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		h = r
		i = f
		j = p
		k = q
		l = t
		n = 6
		goto a
	}
	goto bu
bv:
	S = r
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn7561(m, f, S)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		h = S
		i = f
		j = p
		k = q
		l = t
		n = 7
		goto a
	}
	goto by
Y:
	an = bI
	goto Z
aa:
	if an != 0 {
		bO = an
		aq = f
		goto aj
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[46]))
	T = e3
	goto ab
ac:
	m.StepsLeft = b - 1
	e5 = Fn7528(m, f, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		h = T
		i = f
		j = p
		k = q
		l = t
		n = 8
		goto a
	}
	bJ = e5
	goto ad
ae:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = e8
	goto af
ag:
	fa = m.G1
	if fa == 2 {
		goto bz
	}
	ap = 16852755
	aR = T
	aS = ao
bA:
	fi = m.G1
	if fi == 2 {
		goto bB
	}
	aT = 0
bC:
	fp = m.G1
	bK = 0
	if base.B2i32(fp == bK)|base.B2i32(aT == bK) != 0 {
		goto bD
	}
	aU = ap
bE:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(aT == 1) != 0 {
		goto bF
	}
bG:
	fu = m.G1
	if fu == 0 {
		goto bH
	}
bI:
	fE = m.G1
	if fE == 1 {
		h = T
		i = ao
		j = p
		k = q
		l = t
		n = 9
		goto a
	}
	goto ah
bz:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 12
	fe = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(aQ)))
	fg = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	ap = ff
	aR = fg
	aS = fh
	goto bA
j:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = bN
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bM
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aS
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 12
	goto bI
bB:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	aT = fo
	goto bC
bD:
	m.StepsLeft = b - 1
	fq = Fn4099(m, ap, aR, aS)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		bM = ap
		bN = 0
		goto j
	}
	aU = fq
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn4122(m, aU)
	a = m.M
	b = m.StepsLeft
	bL = 1
	ft = m.G1
	if ft == bL {
		bM = aU
		bN = bL
		goto j
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	fH = Fn7528(m, aq, p)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		h = bO
		i = aq
		j = p
		k = q
		l = t
		n = 10
		goto a
	}
	goto al
am:
	m.G0 = c + 16
	m.StepsLeft = b
	return aq
}
func Fn4544(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aW, aX, aY, aZ, a0, p, a1, a2, a3, a4, b, af, l, ag, a5 int32
	var a6, a7, a8, a9, ba, bb, n, bc, bd, G, H, ah, I, ai, be, q int32
	var bf, r, bg, bh, aj, bi, bj, bk, bl, ak, bm, al, bn, am, bo, J int32
	var d, K, bp, bq, an, br, bs, s, bt, L, bu, ao, N, O, bv, P int32
	var ap, Q, bw, g, R, aq, ar, t, bx, e, S, as, f, by, at, au int32
	var u, av, aw, bz, ax, o, v, bA, ay, bB, bC, az, T, bD, aA, bE int32
	var w, aB, bF, bG, bH, U, aC, aD, aE, aF, h, i, j, bI, V, W int32
	var x, bJ, aG, bK, bL, bM, bN, bO, aH, bP, bQ, X, aI, bR, bS, bT int32
	var bU, bV, bW, bX, aJ, bY, bZ, y, b0, Y, Z, b1, aK, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, aL, ca, cb, cc, aM, cd, ce, aa, z, ab, cf int32
	var aN, cg, ch, ci, cj, ck, aO, cl, cm, ac, aP, cn, co, cp, cq, cr int32
	var cs, ct, aQ, cu, cv, A, cw, ad, ae, cx, aR, cy, cz, cA, cB, cC int32
	var cD, cE, cF, aS, cG, cH, cI, cJ, cK, aT, aU, aV, cL, cM, cN, B int32
	var C, D, E, cO, cP, cQ, cR, cS, cT, F, cU, cV, cW int32
	var cX, cY int64
	k = 0
	aW = m.G1
	if aW == 2 {
		goto e
	}
	b = l0
	af = k
	l = k
	ag = k
f:
	a5 = m.G1
	if a5 == 2 {
		goto g
	}
	n = k
h:
	bc = m.G1
	if bc == 0 {
		goto i
	}
	J = af
	d = k
	K = ag
j:
	bp = m.G1
	if bp == 0 {
		goto k
	}
	s = J
l:
	bt = m.G1
	if bt == 0 {
		goto m
	}
	o = s
	v = l
n:
	bA = m.G1
	ay = 0
	if base.B2i32(bA == ay)|base.B2i32(n == ay) != 0 {
		goto o
	}
p:
	bC = m.G1
	if bC == 0 {
		h = b
		i = o
		j = v
		goto a
	}
	az = o
	T = v
q:
	bD = m.G1
	if bD == 0 {
		goto r
	}
	aE = b
	aF = az
s:
	h = aE
	i = aF
	j = T
a:
	bI = m.G1
	if bI == 0 {
		goto t
	}
	V = h
	W = i
	x = j
u:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
w:
	ce = m.G1
	if ce == 0 {
		goto x
	}
	aa = V
	z = W
	ab = x
y:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
A:
	cK = m.G1
	if cK == 0 {
		goto B
	}
	aT = aa
	aU = z
	aV = ab
C:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(n == 3) != 0 {
		goto D
	}
E:
	cN = m.G1
	if cN == 0 {
		goto F
	}
	m.StepsLeft = c
	return
e:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 16
	a0 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = a1
	af = a4
	l = a2
	ag = a3
	goto f
b:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = E
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = K
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	m.StepsLeft = c
	return
g:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	n = bb
	goto h
i:
	bd = m.G0
	G = bd - 16
	m.G0 = G
	H = 0
	ah = *(*int32)(unsafe.Add(a, _consts[62]))
	if ah == H {
		goto G
	}
	q = ah
H:
	if q != 0 {
		goto I
	}
J:
	r = q
c:
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if bg == 1 {
		goto K
	}
L:
	if r == 0 {
		goto M
	}
	ak = r + 328
N:
	bm = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bm
O:
	am = al
P:
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	J = base.B2i32(bo == 0)
	d = am
	K = G
	goto j
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(q+328)))
	am = bn
	goto P
G:
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = I
	if I == 0 {
		r = H
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(I+28)))
	if ai == 0 {
		r = H
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	q = be
	goto H
I:
	bf = *(*int32)(unsafe.Add(a, _consts[66]))
	if bf == 0 {
		goto Q
	}
	goto J
K:
	bh = *(*int32)(unsafe.Add(a, _consts[61]))
	aj = bh + 616
	bi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bi != 0 {
		ak = aj
		goto N
	}
	goto L
M:
	bj = *(*int32)(unsafe.Add(a, _consts[61]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+32)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+328)))
	al = bl
	goto O
k:
	if J == 0 {
		goto R
	}
S:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d+1400))))
	s = base.B2i32(bs != 1)
	goto l
R:
	bq = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	an = *(*int32)(unsafe.Add(a, uint32(bq+36)))
	br = base.B2i32(d != an)
	if d != an {
		h = b
		i = br
		j = l
		goto a
	}
	goto S
m:
	if s != 0 {
		az = s
		T = l
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	cX = *(*int64)(unsafe.Add(a, uint32(L+8)))
	bu = *(*int32)(unsafe.Add(a, uint32(L+4)))
	ao = base.I32_wrap_i64(int64(uint64(cX*base.I64_extend_i32_u(b-bu)) >> 48))
	N = int32(1) << (uint(ao) % 32)
	O = int32(uint32(ao)>>5)<<2 + L
	bv = *(*int32)(unsafe.Add(a, uint32(O+316)))
	if N&bv == 0 {
		h = b
		i = O
		j = l
		goto a
	}
	P = O + 828
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = N & ap
	if Q != 0 {
		h = b
		i = P
		j = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = int32(int64(ap) | int64(N))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bw&2 != 0 {
		goto T
	}
	ax = Q
U:
	o = d + 480
	v = ax
	goto n
T:
	g = *(*int32)(unsafe.Add(a, uint32(d+1328)))
	if g == 0 {
		goto V
	}
	R = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = base.B2i32(uint32(R) <= uint32(aq))
	if ar == 0 {
		goto W
	}
	if R == 0 {
		e = 1
		goto d
	}
	t = R << 1
	bx = base.B2i32(1073741824 <= uint32(t))
	if 1073741824 <= uint32(t) {
		V = b
		W = bx
		x = t
		goto u
	}
	e = t
d:
	S = e << 2
	as = S + 8
	if uint32(as) < uint32(S) {
		aa = b
		z = S
		ab = e
		goto y
	}
	m.StepsLeft = c - 1
	f = Fn9851(m, g, as)
	a = m.M
	c = m.StepsLeft
	if f == 0 {
		aT = b
		aU = f
		aV = e
		goto C
	}
	if g != 0 {
		goto X
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	au = at
Y:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = e
	*(*int32)(unsafe.Add(a, uint32(d+1328))) = f
	u = f
	av = e
	aw = au
Z:
	*(*int32)(unsafe.Add(a, uint32(aw<<2+u+8))) = b
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bz + 1
	ax = av
	goto U
V:
	e = 1
	goto d
W:
	u = g
	av = ar
	aw = aq
	goto Z
X:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	au = by
	goto Y
o:
	m.StepsLeft = c - 1
	Fn4545(m, o, b)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		B = b
		C = o
		D = v
		E = 0
		goto b
	}
	goto p
r:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bE = base.B2i32(aA&32 == 0)
	if aA&32 == 0 {
		h = b
		i = bE
		j = T
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aB = w + 28
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bG = bF | 2
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bG)
	cY = *(*int64)(unsafe.Add(a, uint32(w+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(w+4)))
	U = base.I32_wrap_i64(int64(uint64(cY*base.I64_extend_i32_u(b-bH)) >> 48))
	aC = w + int32(uint32(U)>>3)&8188 + 1084
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = int32(int64(aD) | int64(int32(1)<<(uint(U)%32)))
	aE = U
	aF = aD
	goto s
t:
	m.G0 = K + 16
	m.StepsLeft = c
	return
v:
	aG = 0
	bK = m.G1
	if bK == 2 {
		goto aa
	}
	X = x
	aI = aG
ab:
	bR = m.G1
	if bR == 2 {
		goto ac
	}
	aJ = aG
ad:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
	Y = X
	Z = aI
af:
	b1 = m.G1
	aK = 0
	if base.B2i32(b1 == aK)|base.B2i32(aJ == aK) != 0 {
		goto ag
	}
ah:
	b3 = m.G1
	if b3 == 0 {
		goto ai
	}
aj:
	aM = 1
	cd = m.G1
	if cd == aM {
		B = V
		C = W
		D = x
		E = aM
		goto b
	}
	goto w
aa:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 8
	bO = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(aH)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	X = bP
	aI = bQ
	goto ab
ak:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = Y
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = Z
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	goto aj
ac:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aJ = bX
	goto ad
ae:
	bZ = m.G0
	y = bZ - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y))) = X
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 4
	b0 = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = b0
	Z = y
	goto af
ag:
	m.StepsLeft = c - 1
	Fn3993(m, Y, 16959708, Z)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto ak
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aN = 0
	cg = m.G1
	if cg == 2 {
		goto al
	}
	ac = z
	aP = aN
am:
	cn = m.G1
	if cn == 2 {
		goto an
	}
	aQ = aN
ao:
	cu = m.G1
	if cu == 0 {
		goto ap
	}
	ad = ac
	ae = aP
aq:
	cx = m.G1
	aR = 0
	if base.B2i32(cx == aR)|base.B2i32(aQ == aR) != 0 {
		goto ar
	}
as:
	cz = m.G1
	if cz == 0 {
		goto at
	}
au:
	cJ = m.G1
	if cJ == 1 {
		B = aa
		C = z
		D = ab
		E = 2
		goto b
	}
	goto A
al:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 8
	ck = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(aO)))
	cm = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ac = cl
	aP = cm
	goto am
av:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ad
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = ae
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	goto au
an:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aQ = ct
	goto ao
ap:
	cv = m.G0
	A = cv - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A))) = ac
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 8
	cw = *(*int32)(unsafe.Add(a, _consts[8]))
	ad = cw
	ae = A
	goto aq
ar:
	m.StepsLeft = c - 1
	Fn3993(m, ad, 16959664, ae)
	a = m.M
	c = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto av
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = c - 1
	Fn4013(m, 16901297, 0)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		B = aT
		C = aU
		D = aV
		E = 3
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4805(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ct, cu, cv, cw, cx, f, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var d, a2, F, G, z, O, a3, a4, j, cH, cI, cJ, cK, cL, cM, cN int32
	var g, cO, a5, a6, P, k, as, cP, a7, at, cQ, a8, au, cR, cS, cT int32
	var cU, cV, a9, cW, cX, av, ba, cY, aw, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, bb, c7, c8, ax, c9, bc, da, db, ay, dc, dd, de, df, dg, dh int32
	var bd, di, dj, dk, be, dl, h, dm, A, dn, do, dp, dq, dr, H, ds int32
	var dt, du, dv, dw, bf, bg, bh, az, Q, dx, dy, dz, dA, dB, dC, dD int32
	var R, dE, dF, bi, dG, dH, I, S, T, dI, bj, dJ, bk, dK, dL, aA int32
	var dM, U, dN, bl, V, dO, dP, bm, dQ, J, dR, bn, bo, aB, aC, dS int32
	var dT, dU, bp, dV, bq, dW, aD, aE, aF, aG, dX, dY, dZ, d0, d1, d2 int32
	var K, d3, d4, d5, br, bs, d6, c, d7, d8, W, d9, X, ea, L, eb int32
	var ec, ed, ee, ef, Y, eg, eh, ei, ej, Z, bt, bu, bv, ek, el, em int32
	var en, eo, ep, eq, bw, er, es, aH, bx, by, bz, bA, bB, et, aa, eu int32
	var bC, ab, bD, ac, ev, bE, ew, bF, bG, bH, bI, bJ, ex, aI, aJ, ey int32
	var bK, ez, eA, eB, eC, eD, eE, eF, eG, ad, eH, eI, eJ, eK, bL, eL int32
	var bM, bN, ae, aK, af, eM, bO, bP, l, w, bQ, eN, bR, bS, eO, aL int32
	var ag, ah, eP, B, x, eQ, bT, eR, aM, eS, eT, eU, eV, eW, ai, eX int32
	var eY, eZ, e0, aj, aN, bU, bV, e1, e2, e3, e4, e5, e6, e7, bW, e8 int32
	var e9, fa, aO, aP, fb, bX, fc, fd, bY, fe, ff, fg, fh, fi, fj, fk int32
	var ak, fl, fm, fn, bZ, fo, aQ, fp, al, fq, aR, fr, fs, ft, fu, fv int32
	var am, fw, fx, fy, fz, an, aS, b0, b1, fA, fB, fC, fD, fE, fF, fG int32
	var b2, fH, fI, fJ, aT, aU, fK, b3, fL, fM, b4, fN, fO, fP, fQ, fR int32
	var fS, fT, ao, fU, fV, fW, b5, fX, b6, ap, fY, fZ, f0, b7, aV, b8 int32
	var aW, f1, aX, b9, ca, cb, cc, cd, ce, cf, f2, cg, ch, aq, f3, f4 int32
	var aY, f5, ci, f6, cj, ck, f7, cl, C, cm, cn, N, co, cp, D, E int32
	var f8, cq, f9, ga, aZ, gb, ar, a0, gc, gd, ge, y, gf, gg, gh, cr int32
	var a1, gi, gj, gk, gl, cs, gm, gn, n, o, p, q, r, s, t, u int32
	var v, gp, gq, gr, gs, gt, gu, i, gv, gw, gx int32
	e = 0
	ct = m.G1
	if ct == 2 {
		goto n
	}
	d = l0
	a2 = e
	F = e
	G = e
	z = e
	O = e
	a3 = e
	a4 = e
	j = e
o:
	cH = m.G1
	if cH == 2 {
		goto p
	}
	g = e
q:
	cO = m.G1
	if cO == 0 {
		goto r
	}
	P = a2
	k = a3
	as = a4
s:
	cP = m.G1
	if d != 0 {
		goto t
	}
	a7 = 1
u:
	at = 0
	cQ = m.G1
	if base.B2i32(cQ == at)|base.B2i32(g == at) != 0 {
		goto v
	}
	a8 = at
w:
	if a8 != 0 {
		goto x
	}
	h = as
y:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	c = O
A:
	d7 = m.G1
	if d7 == 0 {
		goto B
	}
	W = P
C:
	d9 = m.G1
	if d9 == 0 {
		goto D
	}
	X = W
E:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	bL = X
H:
	eL = m.G1
	if eL == 0 {
		goto I
	}
	ae = bL
	aK = F
	af = G
J:
	eM = m.G1
	if eM == 0 {
		goto K
	}
	bO = af
L:
	bP = ae
	l = aK
	w = bO
	bQ = z
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = m.G1
	if eN == 0 {
		goto N
	}
	ag = bP
	ah = bQ
O:
	eP = m.G1
	if eP == 0 {
		goto P
	}
	B = ag
	x = ah
Q:
	eQ = m.G1
	if B != 0 {
		goto R
	}
	bT = 1
S:
	if bT != 0 {
		goto T
	}
	al = l
U:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
	b6 = al
W:
	ap = b6
X:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
	b7 = B
Z:
	aV = b7
	b8 = ap
	aW = x
aa:
	f1 = m.G1
	if f1 == 0 {
		goto ab
	}
	ca = b8
	cb = w
ac:
	cc = aV
	cd = ca
	ce = cb
	cf = aW
ad:
	f2 = m.G1
	if f2 == 0 {
		goto ae
	}
	ck = cc
af:
	f7 = m.G1
	if f7 == 0 {
		goto ag
	}
	C = ck
	cm = ce
	cn = cf
	N = j
ah:
	co = d
	cp = cd
	D = cm
	E = cn
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = m.G1
	if f8 == 0 {
		goto aj
	}
	ar = co
	a0 = cp
ak:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(g == 6) != 0 {
		goto al
	}
	y = a0
am:
	gf = m.G1
	if gf == 0 {
		goto an
	}
	a1 = ar
ao:
	gi = m.G1
	if gi == 0 {
		goto ap
	}
aq:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(g == 7) != 0 {
		goto ar
	}
b:
	gl = m.G1
	if gl == 0 {
		goto as
	}
c:
	gn = m.G1
	if gn == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 36
	cx = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = cy
	a2 = cz
	F = cG
	G = cA
	z = cB
	O = cC
	a3 = cD
	a4 = cE
	j = cF
	goto o
a:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = v
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = u
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 36
	m.StepsLeft = b
	return 0
p:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	g = cN
	goto q
r:
	a5 = m.G0
	a6 = a5 - 16
	m.G0 = a6
	P = a5
	k = a6
	as = 0
	goto s
t:
	a7 = cP
	goto u
v:
	a8 = a7
	goto w
x:
	au = 0
	cR = m.G1
	if cR == 2 {
		goto au
	}
	av = au
	ba = au
av:
	cY = m.G1
	if cY != 0 {
		goto aw
	}
	aw = 0
ax:
	cZ = m.G1
	c0 = m.G1
	if c0 == 2 {
		goto ay
	}
	bb = au
az:
	if base.B2i32(cZ == 0)|base.B2i32(bb == 0) != 0 {
		goto aA
	}
	ax = av
aB:
	c9 = m.G1
	if c9 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dl = m.G1
	if dl == 1 {
		n = d
		o = P
		p = F
		q = G
		r = z
		s = O
		t = as
		u = j
		v = 0
		goto a
	}
	h = be
	goto y
au:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 8
	cV = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(a9)))
	cX = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	av = cX
	ba = cW
	goto av
aD:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = aw
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = av
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	be = 0
	goto e
aw:
	aw = ba
	goto ax
ay:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bb = c6
	goto az
aA:
	m.StepsLeft = b - 1
	c7 = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aD
	}
	ax = c7
	goto aB
aC:
	if ax < 0 {
		ay = aw
		goto f
	}
	bc = ax & 16777215
	da = *(*int32)(unsafe.Add(a, _consts[6]))
	if da <= bc {
		ay = 0
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(bc<<4)+uint32(_consts[7])))
	ay = db
f:
	be = ay
	goto e
z:
	A = 0
	dn = m.G1
	if dn == 2 {
		goto aE
	}
	bf = A
	bg = A
	bh = A
	az = A
	Q = A
aF:
	dx = m.G1
	if dx == 2 {
		goto aG
	}
	R = A
aH:
	dE = m.G1
	if dE == 0 {
		goto aI
	}
	I = bf
	S = bg
	T = bh
aJ:
	dI = m.G1
	if S != 0 {
		goto aK
	}
	bj = 1
aL:
	if bj != 0 {
		goto aM
	}
	U = I
aN:
	dN = m.G1
	if dN == 0 {
		goto aO
	}
	V = S
aP:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(R == 1) != 0 {
		goto aQ
	}
	J = U
aR:
	dR = m.G1
	if dR == 0 {
		goto aS
	}
	aB = V
	aC = Q
aT:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(R == 2) != 0 {
		goto aU
	}
	bp = az
aV:
	dV = m.G1
	if dV == 0 {
		goto aW
	}
aX:
	bq = J
aY:
	dW = m.G1
	if dW == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bs = 1
	d6 = m.G1
	if d6 == bs {
		n = d
		o = P
		p = F
		q = G
		r = z
		s = O
		t = h
		u = j
		v = bs
		goto a
	}
	c = br
	goto A
aE:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 20
	dr = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(H)))
	dt = *(*int32)(unsafe.Add(a, uint32(H)+4))
	du = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bf = ds
	bg = dt
	bh = du
	az = dw
	Q = dv
	goto aF
d:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = aG
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aD
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = az
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 20
	br = 0
	goto g
aG:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	R = dD
	goto aH
aI:
	dF = m.G0
	bi = dF - 16
	m.G0 = bi
	dG = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	dH = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	I = dG
	S = base.B2i32(dH == 0)
	T = bi
	goto aJ
aK:
	bj = dI
	goto aL
aM:
	dJ = m.G1
	bk = 0
	if base.B2i32(dJ == bk)|base.B2i32(R == bk) != 0 {
		goto a0
	}
	aA = I
a1:
	dM = m.G1
	if dM == 0 {
		bq = aA
		goto aY
	}
	U = aA
	goto aN
a0:
	m.StepsLeft = b - 1
	dK = Fn4463(m, I, 8199, 24)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		aD = I
		aE = S
		aF = Q
		aG = 0
		goto d
	}
	aA = dK
	goto a1
aO:
	bl = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bl
	V = bl
	goto aP
aQ:
	m.StepsLeft = b - 1
	dP = Fn4462(m, V, U, 7, 24)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dQ = m.G1
	if dQ == bm {
		aD = U
		aE = V
		aF = Q
		aG = bm
		goto d
	}
	J = dP
	goto aR
aS:
	bn = J + 20
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = J + 12
	*(*int64)(unsafe.Add(a, uint32(bo))) = 0
	aB = bn
	aC = bo
	goto aT
aU:
	m.StepsLeft = b - 1
	dT = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		aD = J
		aE = aB
		aF = aC
		aG = 2
		goto d
	}
	bp = dT
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = bp
	goto aX
aZ:
	m.G0 = T + 16
	br = bq
	goto g
B:
	d8 = *(*int32)(unsafe.Add(a, _consts[62]))
	W = d8
	goto C
D:
	if W != 0 {
		bL = W
		goto H
	}
	X = k + 4
	goto E
F:
	L = 0
	eb = m.G1
	if eb == 2 {
		goto a2
	}
	Z = X
	bt = L
	bu = L
	bv = L
a3:
	ek = m.G1
	if ek == 2 {
		goto a4
	}
	bw = L
a5:
	er = m.G1
	if er == 0 {
		goto a6
	}
	bC = L
	ab = bt
	bD = bu
	ac = bv
a7:
	ev = m.G1
	if ev == 0 {
		goto a8
	}
	aJ = bD
a9:
	ey = m.G1
	bK = 0
	if base.B2i32(ey == bK)|base.B2i32(bw == bK) != 0 {
		goto ba
	}
h:
	eA = m.G1
	if eA == 0 {
		goto bb
	}
i:
	eK = m.G1
	if eK == 1 {
		n = d
		o = X
		p = F
		q = G
		r = z
		s = c
		t = h
		u = j
		v = 2
		goto a
	}
	goto G
a2:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 16
	ef = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(Y)))
	eh = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = eg
	bt = ej
	bu = eh
	bv = ei
	goto a3
bc:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ab
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 16
	goto i
a4:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bw = eq
	goto a5
a6:
	es = m.G0
	aH = es - 16
	m.G0 = aH
	bx = *(*int32)(unsafe.Add(a, _consts[61]))
	by = *(*int32)(unsafe.Add(a, _consts[62]))
	if by != 0 {
		aa = by
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bz
	bA = 0
	bB = *(*int32)(unsafe.Add(a, uint32(bz+28)))
	if bB == bA {
		aa = bA
		goto j
	}
	et = *(*int32)(unsafe.Add(a, uint32(bB+12)))
	aa = et
j:
	eu = *(*int32)(unsafe.Add(a, uint32(bx+44)))
	bC = base.B2i32(aa != eu)
	ab = aH
	bD = aa
	ac = bx
	goto a7
a8:
	if bC == 0 {
		goto bd
	}
	bG = *(*int32)(unsafe.Add(a, _consts[62]))
	if bG != 0 {
		aI = bG
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bH
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	if bJ == bI {
		aI = bI
		goto k
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	aI = ex
k:
	aJ = aI
	goto a9
bd:
	bE = ac + 48
	ew = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = ew + 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	*(*int32)(unsafe.Add(a, uint32(Z))) = bF
	goto h
ba:
	m.StepsLeft = b - 1
	Fn9086(m, aJ, ac, Z)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto bc
	}
	goto h
bb:
	m.G0 = ab + 16
	goto i
I:
	bM = *(*int32)(unsafe.Add(a, _consts[39]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ae = base.B2i32(bN == 0)
	aK = bN
	af = bM
	goto J
K:
	if ae != 0 {
		cc = ae
		cd = aK
		ce = af
		cf = z
		goto ad
	}
	bO = af + 4
	goto L
N:
	bR = 61
	m.StepsLeft = b - 1
	bS = Fn9834(m, l, bR)
	a = m.M
	b = m.StepsLeft
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if eO == bR {
		goto be
	}
	aL = 0
bf:
	ag = base.B2i32(aL == 0)
	ah = aL
	goto O
be:
	aL = bS
	goto bf
P:
	if ag != 0 {
		aV = ag
		b8 = l
		aW = ah
		goto aa
	}
	B = base.B2i32(d == 0)
	x = ah - l
	goto Q
R:
	bT = eQ
	goto S
T:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(g == 3) != 0 {
		goto bg
	}
	aQ = l
bh:
	fp = m.G1
	if fp == 0 {
		ap = aQ
		goto X
	}
	al = aQ
	goto U
bg:
	aM = 0
	eS = m.G1
	if eS == 2 {
		goto bi
	}
	aj = l
	aN = x
	bU = aM
	bV = aM
bj:
	e1 = m.G1
	if e1 == 2 {
		goto bk
	}
	bW = aM
bl:
	e8 = m.G1
	if e8 == 0 {
		goto bm
	}
	aO = bU
	aP = bV
bn:
	fb = m.G1
	bX = 0
	if base.B2i32(fb == bX)|base.B2i32(bW == bX) != 0 {
		goto bo
	}
	bY = aj
bp:
	fe = m.G1
	if fe == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fo = m.G1
	if fo == 1 {
		n = d
		o = B
		p = l
		q = w
		r = x
		s = c
		t = h
		u = j
		v = 3
		goto a
	}
	aQ = bZ
	goto bh
bi:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 16
	eW = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(ai)))
	eY = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = eX
	aN = eY
	bU = e0
	bV = eZ
	goto bj
br:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = 0
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aO
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 16
	bZ = 0
	goto l
bk:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	bW = e7
	goto bl
bm:
	e9 = *(*int32)(unsafe.Add(a, _consts[75]))
	fa = *(*int32)(unsafe.Add(a, _consts[25]))
	aO = fa
	aP = e9
	goto bn
bo:
	m.StepsLeft = b - 1
	fc = Fn7527(m, aO, aj, aN, aP)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		goto br
	}
	bY = fc
	goto bp
bq:
	bZ = bY
	goto l
V:
	aR = 0
	fr = m.G1
	if fr == 2 {
		goto bs
	}
	an = al
	aS = x
	b0 = aR
	b1 = aR
bt:
	fA = m.G1
	if fA == 2 {
		goto bu
	}
	b2 = aR
bv:
	fH = m.G1
	if fH == 0 {
		goto bw
	}
	aT = b0
	aU = b1
bx:
	fK = m.G1
	b3 = 0
	if base.B2i32(fK == b3)|base.B2i32(b2 == b3) != 0 {
		goto by
	}
	b4 = an
bz:
	fN = m.G1
	if fN == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fX = m.G1
	if fX == 1 {
		n = d
		o = B
		p = al
		q = w
		r = x
		s = c
		t = h
		u = j
		v = 4
		goto a
	}
	b6 = b5
	goto W
bs:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 16
	fv = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(am)))
	fx = *(*int32)(unsafe.Add(a, uint32(am)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(am)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = fw
	aS = fx
	b0 = fz
	b1 = fy
	goto bt
bB:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = 0
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aT
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 16
	b5 = 0
	goto m
bu:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	b2 = fG
	goto bv
bw:
	fI = *(*int32)(unsafe.Add(a, _consts[26]))
	fJ = *(*int32)(unsafe.Add(a, _consts[25]))
	aT = fJ
	aU = fI
	goto bx
by:
	m.StepsLeft = b - 1
	fL = Fn7527(m, aT, an, aS, aU)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		goto bB
	}
	b4 = fL
	goto bz
bA:
	b5 = b4
	goto m
Y:
	m.StepsLeft = b - 1
	fZ = Fn3077(m, c, ap)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		n = d
		o = B
		p = ap
		q = w
		r = x
		s = c
		t = h
		u = j
		v = 5
		goto a
	}
	b7 = fZ
	goto Z
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	b9 = w + 4
	if aX != 0 {
		bP = aV
		l = aX
		w = b9
		bQ = aW
		goto M
	}
	ca = aX
	cb = b9
	goto ac
ae:
	cg = *(*int32)(unsafe.Add(a, _consts[62]))
	if cg == 0 {
		goto bC
	}
	cj = cg
bD:
	ck = cj
	goto af
bC:
	ch = k + 4
	aq = *(*int32)(unsafe.Add(a, _consts[61]))
	f3 = *(*int32)(unsafe.Add(a, uint32(aq+184)))
	f4 = *(*int32)(unsafe.Add(a, uint32(aq+44)))
	if f3 == f4 {
	}
	aY = aq + 48
	f5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	ci = f5 - 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ci
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	f6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if f6 == 0 {
		goto bE
	}
bF:
	cj = ch
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(aq+44))) = 0
	goto bF
ag:
	if d != 0 {
		goto c
	}
	cl = 0
	C = c + 12
	cm = cl
	cn = cl
	N = c + 20
	goto ah
aj:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if cq&8192 == 0 {
		goto bG
	}
	if uint32(int32(uint32(cq)>>15)&127) <= uint32(E) {
		goto c
	}
	aZ = C
bH:
	gb = *(*int32)(unsafe.Add(a, uint32(aZ+D)))
	ar = gb
	a0 = aZ
	goto ak
bG:
	f9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if f9 <= E {
		goto c
	}
	ga = *(*int32)(unsafe.Add(a, uint32(N)))
	aZ = ga
	goto bH
al:
	m.StepsLeft = b - 1
	gd = Fn4806(m, ar, h)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		n = ar
		o = C
		p = a0
		q = D
		r = E
		s = c
		t = h
		u = N
		v = 6
		goto a
	}
	y = gd
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if gg&32 != 0 {
		goto bI
	}
	gh = *(*int32)(unsafe.Add(a, uint32(N)))
	cr = gh
bJ:
	*(*int32)(unsafe.Add(a, uint32(cr+D))) = y
	a1 = base.B2i32(y == 0)
	goto ao
bI:
	cr = C
	goto bJ
ap:
	if a1 != 0 {
		goto b
	}
	if y&3 != 0 {
		goto b
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4467(m, c, y)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		n = a1
		o = C
		p = y
		q = D
		r = E
		s = c
		t = h
		u = N
		v = 7
		goto a
	}
	goto b
as:
	cs = k + 12
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cs
	gm = *(*int32)(unsafe.Add(a, uint32(cs)))
	co = gm
	cp = y
	D = D + 4
	E = E + 1
	goto ai
at:
	m.G0 = k + 16
	m.StepsLeft = b
	return c
}
func Fn4842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bP, bQ, bR, bS, bT, h, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var w, f, d, aY, aA, S, aZ, x, E, b3, b4, b5, b6, b7, b8, b9 int32
	var y, ca, cb, a0, Z, g, cc, n, cd, a1, aa, ce, a2, a3, a4, cf int32
	var a5, ab, aB, ac, aC, cg, a6, o, p, a7, a8, z, ch, a9, e, ad int32
	var ci, ae, ba, bb, bc, aD, cj, bd, be, ck, cl, aE, cm, bf, bg, bh int32
	var aF, aG, aH, cn, bi, aI, bj, bk, aJ, af, aK, aL, aM, co, bl, q int32
	var r, i, j, k, cp, bm, bn, bo, cq, bp, bq, ag, s, A, B, C int32
	var cr, ah, cs, ct, cu, cv, cw, T, cx, cy, cz, cA, cB, D, U, br int32
	var bs, bt, cC, cD, cE, cF, cG, cH, cI, V, cJ, cK, cL, cM, bu, ai int32
	var t, aj, aN, cN, bv, cO, cP, u, cQ, W, cR, cS, bw, cT, cU, bx int32
	var aO, cV, cW, cX, ak, cY, cZ, c0, al, am, an, ao, c1, c2, c3, c4 int32
	var c5, c6, X, c7, c8, c9, by, bz, da, c, db, dc, dd, bA, bB, de int32
	var df, dg, dh, bC, di, bD, aP, bE, dj, dk, bF, ap, F, aq, dl, ar int32
	var as, at, dm, bG, dn, do, dp, bH, au, av, dq, aQ, dr, ds, dt, du int32
	var dv, G, dw, dx, dy, dz, dA, dB, aR, aS, aT, aw, bI, bJ, dC, dD int32
	var dE, dF, dG, dH, dI, bK, dJ, dK, aU, bL, aV, aW, dL, bM, dM, dN int32
	var bN, dO, dP, dQ, dR, dS, dT, dU, H, dV, dW, dX, bO, dY, aX, dZ int32
	var ax, ay, az, Y, d0, d1, d2, I, J, K, L, N, O, P, Q, R int32
	var d3, d4, d5, d6, d7, d8, l, d9, ea, eb int32
	_ = df
	v = 0
	bP = m.G1
	if bP == 2 {
		goto j
	}
	w = l0
	f = l1
	d = l2
	aY = v
	aA = v
	S = v
	aZ = v
	x = v
	E = v
k:
	b3 = m.G1
	if b3 == 2 {
		goto l
	}
	y = v
m:
	ca = m.G1
	if ca == 0 {
		goto n
	}
	Z = aY
	g = aZ
o:
	cc = m.G1
	if cc == 0 {
		goto p
	}
	ab = Z
	aB = aA
	ac = S
	aC = E
q:
	cg = m.G1
	if cg == 0 {
		goto r
	}
	a6 = ab
s:
	o = a6
	p = aB
	a7 = ac
	a8 = x
	z = aC
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = m.G1
	if ch == 0 {
		goto u
	}
	e = a7
	ad = a8
v:
	ci = m.G1
	if ci == 0 {
		goto w
	}
	aD = ad
x:
	cj = m.G1
	bd = 0
	if base.B2i32(cj == bd)|base.B2i32(y == bd) != 0 {
		goto y
	}
	aE = e
z:
	cm = m.G1
	if cm == 0 {
		goto A
	}
	bg = p
	bh = aE
B:
	aF = bg
	aG = bh
	aH = aD
C:
	cn = m.G1
	if cn == 0 {
		goto D
	}
	bj = o
	bk = z
E:
	aJ = bj
	af = aF
	aK = aG
	aL = aH
	aM = bk
F:
	co = m.G1
	if af != 0 {
		goto G
	}
	bl = 1
H:
	if bl == 0 {
		ag = aJ
		s = af
		A = aK
		B = aL
		C = aM
		goto f
	}
	q = aJ
	r = af
	i = aK
	j = aL
	k = aM
a:
	cp = m.G1
	if cp == 0 {
		goto I
	}
	bp = q
	bq = r
J:
	ag = bp
	s = bq
	A = i
	B = j
	C = k
f:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(y == 1) != 0 {
		goto K
	}
	c = ag
L:
	db = m.G1
	dc = m.G1
	if dc != 0 {
		goto M
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	bA = base.B2i32(dd&1 == 0)
N:
	if bA != 0 {
		goto O
	}
	bB = 1
P:
	if bB != 0 {
		goto Q
	}
R:
	dh = m.G1
	if dh == 0 {
		goto S
	}
	F = w
	aq = d
T:
	dl = m.G1
	if dl == 0 {
		goto U
	}
	as = F
	at = aq
V:
	dm = m.G1
	if as != 0 {
		goto W
	}
	bG = 1
X:
	if bG != 0 {
		goto Y
	}
Z:
	dp = m.G1
	if dp == 0 {
		goto aa
	}
	au = as
	av = f
ab:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(y == 4) != 0 {
		goto ac
	}
	aX = c
ad:
	dZ = m.G1
	if dZ == 0 {
		goto ae
	}
	ax = au
	ay = av
	az = at
	Y = aX
d:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(y == 5) != 0 {
		goto af
	}
ag:
	d2 = m.G1
	if d2 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 36
	bT = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = bU
	f = b2
	d = bV
	aY = bW
	aA = bX
	S = bY
	aZ = bZ
	x = b0
	E = b1
	goto k
b:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = R
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = Q
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 36
	m.StepsLeft = b
	return 0
l:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	y = b9
	goto m
n:
	cb = m.G0
	a0 = cb - 32
	m.G0 = a0
	Z = base.B2i32(w != 1)
	g = a0
	goto o
p:
	if Z != 0 {
		q = Z
		r = aA
		i = S
		j = x
		k = E
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	cd = base.B2i32(n == 0)
	if n == 0 {
		q = n
		r = cd
		i = S
		j = x
		k = E
		goto a
	}
	a1 = n & 3
	if a1 != 0 {
		q = n
		r = a1
		i = S
		j = x
		k = E
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	ce = base.B2i32(aa&32799 != 8)
	if aa&32799 != 8 {
		q = n
		r = ce
		i = aa
		j = x
		k = E
		goto a
	}
	a2 = int32(uint32(aa)>>20) & 15
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a4&32768 == a3 {
		goto ai
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d+28)))
	a5 = cf
aj:
	ab = n
	aB = a5
	ac = base.B2i32(a2 == a3)
	aC = a2
	goto q
ai:
	a5 = int32(uint32(a4)>>16) & 15
	goto aj
r:
	if ac != 0 {
		aJ = ab
		af = aB
		aK = ac
		aL = x
		aM = aC
		goto F
	}
	a6 = ab + 20
	goto s
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	e = a9
	ad = base.B2i32(a9 == 10)
	goto v
w:
	if ad != 0 {
		aF = p
		aG = e
		aH = ad
		goto C
	}
	ae = base.B2i32(e&255 == 14)
	if ae == 0 {
		goto ak
	}
	bc = ae
al:
	aD = bc
	goto x
ak:
	if e == 0 {
		q = o
		r = p
		i = e
		j = ae
		k = z
		goto a
	}
	if e&3 != 0 {
		q = o
		r = p
		i = e
		j = ae
		k = z
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	bb = base.B2i32(ba&31 != 20)
	if ba&31 != 20 {
		q = o
		r = p
		i = e
		j = bb
		k = z
		goto a
	}
	bc = bb
	goto al
y:
	be = 0
	m.StepsLeft = b - 1
	ck = Fn4759(m, d, e, be)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		I = w
		J = f
		K = d
		L = o
		N = p
		O = e
		P = aD
		Q = z
		R = be
		goto b
	}
	aE = ck
	goto z
A:
	bf = base.B2i32(aE == 0)
	bg = bf + p
	bh = bf
	goto B
D:
	bi = o + 8
	aI = z - 1
	if aI != 0 {
		o = bi
		p = aF
		a7 = aG
		a8 = aH
		z = aI
		goto t
	}
	bj = bi
	bk = aI
	goto E
G:
	bl = co
	goto H
I:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if bm&32768 != 0 {
		bo = d + 28
		cq = *(*int32)(unsafe.Add(a, uint32(bo)))
		bp = bo
		bq = cq
		goto J
	}
	bn = int32(uint32(bm) >> 16)
	ag = bn
	s = bn & 15
	A = i
	B = j
	C = k
	goto f
K:
	ah = 0
	cs = m.G1
	if cs == 2 {
		goto am
	}
	D = d
	U = s
	br = ah
	bs = ah
	bt = ah
an:
	cC = m.G1
	if cC == 2 {
		goto ao
	}
	V = ah
ap:
	cJ = m.G1
	if cJ == 0 {
		goto aq
	}
	ai = U
	t = br
	aj = bs
	aN = bt
ar:
	cN = m.G1
	bv = 0
	if base.B2i32(cN == bv)|base.B2i32(V == bv) != 0 {
		goto as
	}
	u = ai
at:
	cQ = m.G1
	if cQ == 0 {
		goto au
	}
	W = aj
av:
	cR = m.G1
	if cR == 0 {
		goto aw
	}
ax:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(V == 1) != 0 {
		goto ay
	}
e:
	cU = m.G1
	if cU == 0 {
		goto az
	}
	aO = t
aA:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(V == 2) != 0 {
		goto aB
	}
	ak = aO
aC:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(V == 3) != 0 {
		goto aD
	}
aE:
	c0 = m.G1
	if c0 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bz = 1
	da = m.G1
	if da == bz {
		I = w
		J = f
		K = d
		L = ag
		N = s
		O = A
		P = B
		Q = C
		R = bz
		goto b
	}
	c = by
	goto L
am:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 20
	cw = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(T)))
	cy = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(T)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(T)+4))
	D = cx
	U = cB
	br = cy
	bs = cz
	bt = cA
	goto an
c:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = ao
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(X))) = D
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = aN
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 20
	by = 0
	goto g
ao:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	V = cI
	goto ap
aq:
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	cL = Fn6057(m, D)
	a = m.M
	b = m.StepsLeft
	cM = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if 4 < uint32(U) {
		goto h
	}
	if uint32(U) <= 2 {
		goto h
	}
	bu = U<<3 + 20
aG:
	ai = bu
	t = cM
	aj = cK&16384 | 8
	aN = cL
	goto ar
h:
	bu = 40
	goto aG
as:
	m.StepsLeft = b - 1
	cO = Fn4463(m, aN, aj, ai)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		al = ai
		am = t
		an = aj
		ao = 0
		goto c
	}
	u = cO
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = t
	W = base.B2i32(t == 0)
	goto av
aw:
	if W != 0 {
		goto e
	}
	if t&3 != 0 {
		goto e
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4467(m, u, t)
	a = m.M
	b = m.StepsLeft
	bw = 1
	cT = m.G1
	if cT == bw {
		al = u
		am = t
		an = W
		ao = bw
		goto c
	}
	goto e
az:
	bx = u + 16
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	aO = bx
	goto aA
aB:
	m.StepsLeft = b - 1
	cW = Fn4746(m, u, D)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		al = u
		am = aO
		an = W
		ao = 2
		goto c
	}
	ak = cW
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn8509(m, ak, D)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		al = u
		am = ak
		an = W
		ao = 3
		goto c
	}
	goto aE
aF:
	by = ak
	goto g
M:
	bA = d
	goto N
O:
	bB = db
	goto P
Q:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(y == 2) != 0 {
		goto aH
	}
aI:
	goto R
aH:
	m.StepsLeft = b - 1
	df = Fn4792(m, c)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		I = w
		J = f
		K = d
		L = c
		N = s
		O = A
		P = B
		Q = C
		R = 2
		goto b
	}
	goto aI
S:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	di = m.G0
	bD = 16
	aP = di - bD
	m.G0 = aP
	bE = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bE
	dj = *(*int32)(unsafe.Add(a, uint32(bE+8)))
	m.StepsLeft = b - 1
	dk = Fn8588(m, dj)
	a = m.M
	b = m.StepsLeft
	m.G0 = aP + bD
	bF = base.B2i32(dk != bC)
	ap = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+30)) = uint16(ap)
	*(*uint8)(unsafe.Add(a, uint32(g)+29)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(base.B2i32(bF != ap))
	F = base.B2i32(c == ap)
	aq = bF
	goto T
U:
	if F != 0 {
		ax = F
		ay = f
		az = aq
		Y = c
		goto d
	}
	if c&3 != 0 {
		ax = F
		ay = f
		az = aq
		Y = c
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&2048 != 0 {
		ax = F
		ay = f
		az = ar
		Y = c
		goto d
	}
	as = base.B2i32(ar&16415 != 16389)
	at = ar
	goto V
W:
	bG = dm
	goto X
Y:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(y == 3) != 0 {
		goto aJ
	}
aK:
	goto Z
aJ:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		I = as
		J = f
		K = at
		L = c
		N = s
		O = A
		P = B
		Q = C
		R = 3
		goto b
	}
	goto aK
aa:
	bH = g + 12
	au = bH
	av = bH
	goto ab
ac:
	aQ = 0
	dr = m.G1
	if dr == 2 {
		goto aL
	}
	aR = 2758
	aS = au
	aT = 2759
	aw = av
	bI = aQ
	bJ = aQ
aM:
	dC = m.G1
	if dC == 2 {
		goto aN
	}
	bK = aQ
aO:
	dJ = m.G1
	if dJ == 0 {
		goto aP
	}
	aV = bI
	aW = bJ
aQ:
	dL = m.G1
	bM = 0
	if base.B2i32(dL == bM)|base.B2i32(bK == bM) != 0 {
		goto aR
	}
	bN = aw
aS:
	dO = m.G1
	if dO == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dY = m.G1
	if dY == 1 {
		I = au
		J = av
		K = at
		L = c
		N = s
		O = A
		P = B
		Q = C
		R = 4
		goto b
	}
	aX = bO
	goto ad
aL:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 24
	dv = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(G)))
	dx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(G)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(G)+20))
	aR = dw
	aS = dx
	aT = dy
	aw = dz
	bI = dB
	bJ = dA
	goto aM
aU:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aR
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = aV
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 24
	bO = 0
	goto i
aN:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bK = dI
	goto aO
aP:
	dK = m.G0
	aU = dK - 16
	m.G0 = aU
	bL = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bL
	aV = bL
	aW = aU
	goto aQ
aR:
	m.StepsLeft = b - 1
	dM = Fn4149(m, aV, aR, aS, aT, aw)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aU
	}
	bN = dM
	goto aS
aT:
	m.G0 = aW + 16
	bO = bN
	goto i
ae:
	m.G0 = g + 32
	m.StepsLeft = b
	return aX
af:
	m.StepsLeft = b - 1
	Fn4103(m, Y)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		I = ax
		J = ay
		K = az
		L = Y
		N = s
		O = A
		P = B
		Q = C
		R = 5
		goto b
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5017(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cJ, cK, cL, cM, cN, y, cO, cP, cQ, cR, cS, cT, cU, u, bq int32
	var W, X, Y, Z, aa, cV, cW, cX, cY, cZ, c0, c1, c, c2, ab, c3 int32
	var c4, ac, c5, br, c6, bs, bt, bu, d, f, g, h, bv, bw, bx, c7 int32
	var by, bz, ad, B, e, c8, bA, c9, bB, I, da, db, dc, dd, de, J int32
	var df, dg, dh, di, v, K, bC, bD, dj, dk, dl, dm, dn, do, dp, aJ int32
	var dq, dr, aK, bE, aL, C, aM, ds, dt, bF, bG, bH, ae, af, du, aN int32
	var bI, dv, bJ, dw, dx, dy, bK, dz, bL, bM, ag, ah, dA, bN, dB, dC int32
	var bO, bP, bQ, dD, dE, dF, dG, dH, dI, L, dJ, dK, dL, bR, dM, ai int32
	var dN, dO, bS, aj, dP, dQ, bT, dR, aO, dS, aP, dT, N, dU, dV, dW int32
	var dX, dY, O, dZ, d0, d1, d2, d3, i, bU, bV, aQ, aR, d4, d5, d6 int32
	var d7, d8, d9, ea, ak, eb, bW, P, al, ec, ed, ee, ef, eg, z, D int32
	var E, eh, bX, ei, ej, s, ek, bY, el, em, en, bZ, eo, b0, F, ep int32
	var b1, eq, b2, er, aS, aT, aU, aV, es, b3, et, eu, b4, ev, aW, aX int32
	var aY, aZ, a0, ew, ex, ey, ez, eA, eB, Q, eC, eD, eE, am, eF, b5 int32
	var a1, eG, eH, eI, an, ao, eJ, a2, b6, eK, eL, eM, eN, eO, ap, eP int32
	var eQ, eR, eS, w, G, aq, a3, eT, eU, eV, eW, eX, eY, eZ, H, e0 int32
	var b7, a4, b8, e1, e2, b9, e3, ca, cb, a5, a6, e4, cc, e5, e6, a7 int32
	var ar, e7, e8, cd, e9, ce, fa, fb, cf, cg, a8, fc, ch, a9, fd, fe int32
	var as, ff, fg, fh, ba, bb, fi, fj, fk, fl, bc, fm, fn, fo, R, S int32
	var T, fp, fq, fr, fs, ft, fu, at, fv, fw, fx, bd, fy, t, fz, au int32
	var fA, ci, fB, av, fC, fD, fE, be, bf, fF, fG, fH, cj, aw, U, ax int32
	var fI, fJ, ck, cl, cm, fK, ay, fL, bg, fM, fN, fO, fP, fQ, cn, fR int32
	var fS, co, cp, fT, fU, fV, fW, fX, fY, fZ, cq, f0, f1, bh, cr, bi int32
	var bj, f2, cs, f3, f4, f5, f6, f7, f8, f9, ga, ct, gb, gc, gd, ge int32
	var gf, gg, az, gh, gi, gj, bk, aA, aB, aC, aD, aE, aF, gk, bl, gl int32
	var gm, gn, gp, gq, cu, gr, gs, cv, cw, gt, gu, gv, gw, gx, gy, gz int32
	var cx, gA, gB, bm, cy, bn, bo, gC, cz, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, cA, gL, gM, gN, gO, gP, gQ, aG, gR, gS, gT, cB, cC, cD, cE int32
	var cF, cG, cH, gU, gV, bp, gW, gX, gY, j, k, l, n, o, p, q int32
	var r, gZ, g0, g1, g2, g3, g4, A, g5, g6, g7 int32
	var g8, V, g9, aH, ha, aI, cI int64
	x = 0
	cJ = m.G1
	if cJ == 2 {
		goto l
	}
	u = l0
	bq = x
	W = x
	X = x
	Y = x
	Z = x
	aa = x
m:
	cV = m.G1
	if cV == 2 {
		goto n
	}
	c = x
o:
	c2 = m.G1
	if c2 != 0 {
		goto p
	}
	ab = base.B2i32(u == 0)
q:
	c3 = m.G1
	if c3 == 0 {
		goto r
	}
	ac = ab
s:
	c5 = m.G1
	if c5 == 0 {
		goto t
	}
	bu = ac
	d = X
	f = Y
	g = Z
u:
	h = u
	bv = bu
	bw = W
	bx = aa
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = m.G1
	if c7 == 0 {
		goto w
	}
	ad = bv
	B = bw
	e = bx
x:
	c8 = m.G1
	bA = 0
	if e&base.B2i32(c8 == bA) == bA {
		goto y
	}
	aj = ad
z:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(c == 1) != 0 {
		goto A
	}
	aO = aj
B:
	dS = m.G1
	if dS == 0 {
		a1 = aO
		goto C
	}
	aP = aO
D:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(c == 2) != 0 {
		goto E
	}
	b5 = aP
F:
	a1 = b5
C:
	eG = m.G1
	if eG == 0 {
		goto G
	}
	an = a1
	ao = B
H:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(c == 3) != 0 {
		goto I
	}
	t = an
J:
	fz = m.G1
	if fz != 0 {
		goto K
	}
	au = base.B2i32(t&-3 == 0)
L:
	fA = m.G1
	if fA == 0 {
		goto M
	}
	av = h
N:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(c == 4) != 0 {
		goto O
	}
P:
	fE = m.G1
	if fE == 0 {
		goto Q
	}
	be = av
	bf = au
R:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(c == 5) != 0 {
		goto S
	}
	cj = t
T:
	aw = be
	U = bf
	ax = cj
U:
	fI = m.G1
	if fI == 0 {
		goto V
	}
	cm = ax
W:
	fK = m.G1
	if fK == 0 {
		goto X
	}
	ay = cm
Y:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(c == 6) != 0 {
		goto Z
	}
aa:
	gf = m.G1
	if gf == 0 {
		goto ab
	}
	az = aw
ac:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(c == 7) != 0 {
		goto ad
	}
ae:
	gj = m.G1
	if gj == 0 {
		goto af
	}
	bk = az
	aA = ay
	aB = U
	aC = d
	aD = f
	aE = g
	aF = e
ag:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(c == 8) != 0 {
		goto ah
	}
ai:
	gP = m.G1
	if gP == 0 {
		goto aj
	}
	aG = bk
ak:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(c == 9) != 0 {
		goto al
	}
am:
	gT = m.G1
	if gT == 0 {
		goto an
	}
	cB = aG
	cC = aA
	cD = aB
	cE = aC
	cF = aD
	cG = aE
	cH = aF
ao:
	gU = m.G1
	if gU == 0 {
		goto ap
	}
	bp = cB
aq:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(c == 10) != 0 {
		goto ar
	}
as:
	gY = m.G1
	if gY == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 28
	cN = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(y)))
	cP = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(y)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(y)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	u = cO
	bq = cU
	W = cP
	X = cQ
	Y = cS
	Z = cR
	aa = cT
	goto m
a:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = r
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = q
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 28
	m.StepsLeft = b
	return 0
n:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c = c1
	goto o
p:
	ab = bq
	goto q
r:
	if ab != 0 {
		cB = u
		cC = ab
		cD = W
		cE = X
		cF = Y
		cG = Z
		cH = aa
		goto ao
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	ac = base.B2i32(c4 < 0)
	goto s
t:
	if ac != 0 {
		bk = u
		aA = ac
		aB = W
		aC = X
		aD = Y
		aE = Z
		aF = aa
		goto ag
	}
	br = u + 40
	c6 = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = 0
	bt = base.B2i32(bs < c6)
	if bt != bs {
		bu = bt
		d = u + 124
		f = u + 8
		g = br
		goto u
	}
	m.StepsLeft = b
	return 0
w:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	bz = 2
	ad = bz
	B = by
	e = base.B2i32(by == bz)
	goto x
y:
	c9 = m.G1
	bB = 0
	if base.B2i32(c9 == bB)|base.B2i32(c == bB) != 0 {
		goto au
	}
	ai = ad
av:
	dN = m.G1
	if dN != 0 {
		goto aw
	}
	if ai != 0 {
		aP = ai
		goto D
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	bS = dO
ax:
	aj = bS
	goto z
au:
	I = 0
	da = m.G1
	if da == 2 {
		goto ay
	}
	v = B
	K = I
	bC = I
	bD = I
	V = 0
az:
	dj = m.G1
	if dj == 2 {
		goto aA
	}
	aJ = I
aB:
	dq = m.G1
	if dq == 0 {
		goto aC
	}
	aL = I
	C = bC
	aM = bD
aD:
	ds = m.G1
	if ds == 0 {
		goto aE
	}
	bH = aL
	ae = K
	af = C
	aH = V
aF:
	du = m.G1
	if du == 0 {
		goto aG
	}
aH:
	dv = m.G1
	bJ = 0
	if base.B2i32(dv == bJ)|base.B2i32(aJ == bJ) != 0 {
		goto aI
	}
aJ:
	dx = m.G1
	if dx == 0 {
		goto aK
	}
aL:
	dy = m.G1
	if dy == 0 {
		goto aM
	}
	ag = ae
	ah = af
	aI = aH
d:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(aJ == 1) != 0 {
		goto aN
	}
aO:
	dC = m.G1
	if dC == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dM = m.G1
	if dM == 1 {
		j = h
		k = ad
		l = B
		n = d
		o = f
		p = g
		q = e
		r = 0
		goto a
	}
	ai = bR
	goto av
ay:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 24
	de = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(J)))
	dg = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(J)+8))
	g8 = *(*int64)(unsafe.Add(a, uint32(J)+12))
	di = *(*int32)(unsafe.Add(a, uint32(J)+20))
	v = df
	K = di
	bC = dg
	bD = dh
	V = g8
	goto az
h:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bQ
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(L))) = v
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bO
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 24
	bR = 0
	goto g
aA:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	aJ = dp
	goto aB
aC:
	dr = m.G0
	aK = dr - 16
	m.G0 = aK
	bE = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bE
	aL = bE
	C = base.B2i32(v == 0)
	aM = aK
	goto aD
aE:
	if C != 0 {
		ag = K
		ah = C
		aI = V
		goto d
	}
	if v&3 != 0 {
		ag = K
		ah = C
		aI = V
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(v)))
	if dt&31 != 12 {
		ag = K
		ah = C
		aI = V
		goto d
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(aL+32)))
	bF = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bG = bF & -2
	bH = bG
	ae = bF
	af = bG
	aH = g9
	goto aF
aG:
	aN = bH
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == 18084512 {
		goto aL
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aN+52)))
	if bI != 0 {
		aN = bI
		goto aQ
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4019(m, af, 18084512)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		bO = ae
		bP = af
		cI = aH
		bQ = 0
		goto h
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	bK = v + 20
	if ae&1 != 0 {
		goto aR
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = dz
aS:
	ha = *(*int64)(unsafe.Add(a, uint32(bL)))
	m.G0 = aM + 16
	if aH == ha {
		goto aT
	}
	bM = 0
aU:
	bR = bM
	goto g
aR:
	bL = bK
	goto aS
aT:
	bM = 6
	goto aU
aN:
	m.StepsLeft = b - 1
	Fn4020(m, v, 16782526)
	a = m.M
	b = m.StepsLeft
	bN = 1
	dB = m.G1
	if dB == bN {
		bO = ag
		bP = ah
		cI = aI
		bQ = bN
		goto h
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	bS = ai
	goto ax
A:
	m.StepsLeft = b - 1
	dQ = Fn8033(m, aj, 2819, h)
	a = m.M
	b = m.StepsLeft
	bT = 1
	dR = m.G1
	if dR == bT {
		j = h
		k = aj
		l = B
		n = d
		o = f
		p = g
		q = e
		r = bT
		goto a
	}
	aO = dQ
	goto B
E:
	N = 0
	dU = m.G1
	if dU == 2 {
		goto aV
	}
	i = h
	bU = N
	bV = N
	aQ = N
	aR = N
aW:
	d4 = m.G1
	if d4 == 2 {
		goto aX
	}
	ak = N
aY:
	eb = m.G1
	if eb == 0 {
		goto aZ
	}
	P = bU
	al = bV
a0:
	ec = m.G1
	if ec == 0 {
		goto a1
	}
	z = al
	D = aQ
	E = aR
a2:
	eh = m.G1
	bX = 0
	if base.B2i32(eh == bX)|base.B2i32(ak == bX) != 0 {
		goto a3
	}
	s = P
a4:
	ek = m.G1
	if ek != 0 {
		goto a5
	}
	if s == 10 {
		aS = s
		aT = z
		aU = D
		aV = E
		goto i
	}
	bY = base.B2i32(s&1 == 0)
a6:
	el = m.G1
	if bY|el == 0 {
		goto a7
	}
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(ak == 1) != 0 {
		goto a8
	}
	b0 = s
a9:
	F = b0
ba:
	ep = m.G1
	if ep == 0 {
		goto bb
	}
	aS = F
	aT = z
	aU = D
	aV = E
i:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(ak == 2) != 0 {
		goto bc
	}
	b4 = i
bd:
	ev = m.G1
	if ev == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eF = m.G1
	if eF == 1 {
		j = h
		k = aP
		l = B
		n = d
		o = f
		p = g
		q = e
		r = 2
		goto a
	}
	b5 = am
	goto F
aV:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 20
	dY = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(O)))
	d0 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	i = dZ
	bU = d3
	bV = d0
	aQ = d1
	aR = d2
	goto aW
e:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aZ
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 20
	am = 0
	goto c
aX:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ak = ea
	goto aY
aZ:
	m.StepsLeft = b - 1
	bW = Fn7279(m)
	a = m.M
	b = m.StepsLeft
	P = bW
	al = base.B2i32(bW == 2)
	goto a0
a1:
	if al != 0 {
		aS = P
		aT = al
		aU = aQ
		aV = aR
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i+32)))
	ee = *(*int32)(unsafe.Add(a, uint32(i+36)))
	ef = *(*int32)(unsafe.Add(a, uint32(i+40)))
	eg = *(*int32)(unsafe.Add(a, uint32(i)))
	z = eg
	D = ed + ee
	E = ef
	goto a2
a3:
	m.StepsLeft = b - 1
	ei = Fn7295(m, P, z, D, E)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		aW = P
		aX = z
		aY = D
		aZ = E
		a0 = 0
		goto e
	}
	s = ei
	goto a4
a5:
	bY = z
	goto a6
a7:
	if !(s < 0) {
		F = int32(uint32(s) >> 1)
		goto ba
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 0 - s>>1
	am = -1
	goto c
a8:
	m.StepsLeft = b - 1
	en = Fn5925(m, s)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	eo = m.G1
	if eo == bZ {
		aW = s
		aX = z
		aY = D
		aZ = E
		a0 = bZ
		goto e
	}
	b0 = en
	goto a9
bb:
	if 0 < F {
		goto bf
	}
bg:
	am = F >> 31
	goto c
bf:
	b1 = i + 36
	eq = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = eq + F
	b2 = i + 40
	er = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = er - F
	goto bg
bc:
	b3 = 2
	m.StepsLeft = b - 1
	et = Fn8102(m, i, 2820, i, b3)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		aW = aS
		aX = aT
		aY = aU
		aZ = aV
		a0 = b3
		goto e
	}
	b4 = et
	goto bd
be:
	am = b4
	goto c
G:
	if a1 != 0 {
		eH = *(*int32)(unsafe.Add(a, uint32(h)))
		eI = *(*int32)(unsafe.Add(a, _consts[46]))
		an = eI
		ao = eH
		goto H
	}
	m.StepsLeft = b
	return 0
I:
	a2 = 0
	b6 = 2
	eK = m.G1
	if eK == b6 {
		goto bh
	}
	w = an
	G = ao
	aq = 5
	a3 = b6
bi:
	eT = m.G1
	if eT == 2 {
		goto bj
	}
	H = a2
bk:
	e0 = m.G1
	if e0 == 0 {
		goto bl
	}
	a4 = a2
	b8 = a2
bm:
	e1 = m.G1
	if e1 == 0 {
		goto bn
	}
	b9 = a4
bo:
	e3 = m.G1
	if e3 == 0 {
		goto bp
	}
	a5 = w
	a6 = G
bq:
	e4 = m.G1
	cc = 0
	if base.B2i32(e4 == cc)|base.B2i32(H == cc) != 0 {
		goto br
	}
bs:
	e6 = m.G1
	if e6 == 0 {
		goto bt
	}
	a7 = a5
	ar = a6
bu:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(H == 1) != 0 {
		goto bv
	}
	ce = ar
bw:
	fa = m.G1
	if fa == 0 {
		goto bx
	}
	cf = a7
by:
	cg = cf
	a8 = ce
bz:
	fc = m.G1
	if fc == 0 {
		goto bA
	}
	ch = cg
	a9 = a8
bB:
	fd = m.G1
	if fd == 0 {
		goto bC
	}
	as = ch
bD:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(H == 2) != 0 {
		goto bE
	}
bF:
	fh = m.G1
	if fh == 0 {
		goto bG
	}
	ba = as
	bb = a9
bH:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(H == 3) != 0 {
		goto bI
	}
bJ:
	fk = m.G1
	if fk == 0 {
		goto bK
	}
	bc = ba
bL:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(H == 4) != 0 {
		goto bM
	}
bN:
	fo = m.G1
	if fo == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fy = m.G1
	if fy == 1 {
		j = h
		k = an
		l = ao
		n = d
		o = f
		p = g
		q = e
		r = 3
		goto a
	}
	t = bd
	goto J
bh:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 16
	eO = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(ap)))
	eQ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	w = eP
	G = eQ
	aq = eR
	a3 = eS
	goto bi
b:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = T
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(at))) = R
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = a3
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 16
	bd = 0
	goto f
bj:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	H = eZ
	goto bk
bl:
	b7 = *(*int32)(unsafe.Add(a, uint32(G+12)))
	a4 = b7
	b8 = base.B2i32(b7 == 0)
	goto bm
bn:
	if b8 != 0 {
		ch = w
		a9 = G
		goto bB
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	if e2 < 0 {
		ba = w
		bb = G
		goto bH
	}
	b9 = base.B2i32(w == 6)
	goto bo
bp:
	if b9 != 0 {
		a7 = w
		ar = G
		goto bu
	}
	ca = 2
	cb = base.B2i32(w != 27)
	if w != 27 {
		cg = cb
		a8 = ca
		goto bz
	}
	a5 = cb
	a6 = ca
	goto bq
br:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		R = a5
		S = a6
		T = 0
		goto b
	}
	goto bs
bt:
	bd = aq
	goto f
bv:
	m.StepsLeft = b - 1
	e8 = Fn5023(m, ar, aq, a3)
	a = m.M
	b = m.StepsLeft
	cd = 1
	e9 = m.G1
	if e9 == cd {
		R = a7
		S = ar
		T = cd
		goto b
	}
	ce = e8
	goto bw
bx:
	fb = 18890484
	*(*int32)(unsafe.Add(a, _consts[46])) = 6
	cf = fb
	goto by
bA:
	bd = a8
	goto f
bC:
	fe = *(*int32)(unsafe.Add(a, _consts[76]))
	as = fe
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn3993(m, as, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		R = as
		S = a9
		T = 2
		goto b
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		R = ba
		S = bb
		T = 3
		goto b
	}
	goto bJ
bK:
	fl = *(*int32)(unsafe.Add(a, _consts[76]))
	bc = fl
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn3993(m, bc, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		R = bc
		S = bb
		T = 4
		goto b
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	au = ao
	goto L
M:
	if au == 0 {
		goto bP
	}
	if t != 0 {
		goto bQ
	}
	fB = *(*int32)(unsafe.Add(a, _consts[77]))
	av = fB
	goto N
bP:
	ci = base.B2i32(t&1 == 0)
	if t&1 == 0 {
		be = h
		bf = ci
		goto R
	}
	aw = h
	U = ci
	ax = t >> 1
	goto U
bQ:
	m.StepsLeft = b
	return -1
O:
	m.StepsLeft = b - 1
	Fn3993(m, av, 16986252, 0)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		j = av
		k = t
		l = au
		n = d
		o = f
		p = g
		q = e
		r = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	fG = Fn5901(m, t)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		j = be
		k = t
		l = bf
		n = d
		o = f
		p = g
		q = e
		r = 5
		goto a
	}
	cj = fG
	goto T
V:
	if ax == 0 {
		goto bR
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if fJ < 0 {
		ay = ax
		goto Y
	}
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	cl = base.B2i32(0 < ck)
	if 0 < ck {
		h = aw
		bv = cl
		bw = U
		bx = e
		goto v
	}
	cm = cl
	goto W
bR:
	m.StepsLeft = b
	return -1
X:
	m.StepsLeft = b
	return 0
Z:
	bg = 0
	fM = m.G1
	if fM == 2 {
		goto bS
	}
	co = bg
	cp = bg
bT:
	fT = m.G1
	if fT == 2 {
		goto bU
	}
	cq = bg
bV:
	f0 = m.G1
	if f0 == 0 {
		goto bW
	}
	bi = co
	bj = cp
bX:
	f2 = m.G1
	cs = 0
	if base.B2i32(f2 == cs)|base.B2i32(cq == cs) != 0 {
		goto bY
	}
bZ:
	f4 = m.G1
	if f4 == 0 {
		goto b0
	}
j:
	ge = m.G1
	if ge == 1 {
		j = aw
		k = ay
		l = U
		n = d
		o = f
		p = g
		q = e
		r = 6
		goto a
	}
	goto aa
bS:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 8
	fQ = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(cn)))
	fS = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	co = fS
	cp = fR
	goto bT
b1:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = 0
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = bj
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = bi
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 8
	goto j
bU:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cq = fZ
	goto bV
bW:
	f1 = m.G0
	bh = f1 - 16
	m.G0 = bh
	cr = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = cr
	bi = cr
	bj = bh
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn8087(m, bi)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		goto b1
	}
	goto bZ
b0:
	m.G0 = bj + 16
	goto j
ab:
	gg = *(*int32)(unsafe.Add(a, _consts[76]))
	az = gg
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3993(m, az, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		j = az
		k = ay
		l = U
		n = d
		o = f
		p = g
		q = e
		r = 7
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bl = 0
	gl = m.G1
	if gl == 2 {
		goto b2
	}
	cv = bl
	cw = bl
b3:
	gt = m.G1
	if gt == 2 {
		goto b4
	}
	cx = bl
b5:
	gA = m.G1
	if gA == 0 {
		goto b6
	}
	bn = cv
	bo = cw
b7:
	gC = m.G1
	cz = 0
	if base.B2i32(gC == cz)|base.B2i32(cx == cz) != 0 {
		goto b8
	}
b9:
	gE = m.G1
	if gE == 0 {
		goto ca
	}
k:
	gO = m.G1
	if gO == 1 {
		j = bk
		k = aA
		l = aB
		n = aC
		o = aD
		p = aE
		q = aF
		r = 8
		goto a
	}
	goto ai
b2:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 8
	gq = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(cu)))
	gs = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	cv = gs
	cw = gr
	goto b3
cb:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = 0
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = bo
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = bn
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 8
	goto k
b4:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	cx = gz
	goto b5
b6:
	gB = m.G0
	bm = gB - 16
	m.G0 = bm
	cy = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = cy
	bn = cy
	bo = bm
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn8087(m, bn)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		goto cb
	}
	goto b9
ca:
	m.G0 = bo + 16
	goto k
aj:
	gQ = *(*int32)(unsafe.Add(a, _consts[76]))
	aG = gQ
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3993(m, aG, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		j = aG
		k = aA
		l = aB
		n = aC
		o = aD
		p = aE
		q = aF
		r = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	gV = *(*int32)(unsafe.Add(a, _consts[76]))
	bp = gV
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3993(m, bp, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		j = bp
		k = cC
		l = cD
		n = cE
		o = cF
		p = cG
		q = cH
		r = 10
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bU, bV, bW, bX, bY, e, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var r, ar, G, a0, as, a1, at, au, av, b8, b9, ca, cb, cc, cd, ce int32
	var l, cf, cg, a2, R, c, ch, ci, a3, h, d, a4, a5, s, H, t int32
	var cj, a6, n, S, ck, a7, a8, a9, aw, I, cl, ba, bb, cm, cn, co int32
	var cp, cq, T, cr, cs, ct, cu, U, ax, ay, bc, cv, cw, cx, cy, cz int32
	var cA, cB, bd, cC, cD, az, cE, be, aA, cF, cG, bf, cH, cI, cJ, cK int32
	var cL, cM, cN, V, cO, cP, cQ, bg, cR, W, cS, cT, X, cU, aB, cV int32
	var cW, cX, cY, cZ, aC, c0, c1, c2, f, bh, aD, c3, c4, c5, c6, c7 int32
	var c8, c9, aE, da, db, bi, bj, dc, aF, aG, dd, bk, aH, de, df, o int32
	var dg, aI, dh, di, dj, dk, bl, dl, bm, bn, dm, bo, bp, bq, dn, do int32
	var dp, dq, dr, ds, aJ, dt, du, dv, aK, br, dw, bs, i, bt, dx, bu int32
	var dy, Y, Z, dz, dA, bv, dB, bw, dC, bx, by, bz, aa, p, j, J int32
	var dD, bA, dE, dF, dG, bB, ab, dH, bC, bD, dI, dJ, aL, q, ac, dK int32
	var aM, ad, ae, dL, aN, dM, u, v, w, K, dN, dO, dP, af, dQ, dR int32
	var bE, ag, L, N, ah, dS, bF, dT, ai, aj, ak, al, am, dU, dV, bG int32
	var an, O, P, Q, x, dW, ao, dX, dY, dZ, bH, aO, aP, aQ, aR, aS int32
	var d0, bI, aT, bJ, bK, d1, bL, bM, bN, bO, bP, bQ, bR, d2, d3, d4 int32
	var aU, aV, d5, d6, d7, d8, d9, ea, ap, eb, ec, ed, ee, aW, aX, aY int32
	var aZ, ef, eg, eh, ei, ej, ek, el, em, bS, bT, en, eo, ep, eq, er int32
	var es, et, eu, ev, aq, ew, ex, ey, ez, eA, y, z, A, B, C, D int32
	var E, F, eB, eC, eD, eE, eF, eG, g, eH, eI, eJ int32
	_ = en
	k = 0
	bU = m.G1
	if bU == 2 {
		goto m
	}
	r = l0
	ar = l1
	G = l2
	a0 = k
	as = k
	a1 = k
	at = k
	au = k
	av = k
n:
	b8 = m.G1
	if b8 == 2 {
		goto o
	}
	l = k
p:
	cf = m.G1
	if cf == 0 {
		goto q
	}
	R = a0
	c = a1
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	a3 = R
t:
	h = r
	d = ar
	a4 = a3
	a5 = as
	s = at
	H = au
	t = av
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto v
	}
	n = a4
	S = a5
w:
	ck = m.G1
	if ck == 0 {
		goto x
	}
	I = S
y:
	cl = m.G1
	ba = 0
	if base.B2i32(cl == ba)|base.B2i32(l == ba) != 0 {
		goto z
	}
	W = n
A:
	cS = m.G1
	if cS == 0 {
		goto B
	}
	X = W
C:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	bs = X
E:
	i = bs
	bt = I
F:
	dx = m.G1
	if dx == 0 {
		goto G
	}
	Y = bt
	Z = H
H:
	dz = m.G1
	if dz == 0 {
		goto I
	}
	aa = Y
	p = s
	j = Z
	J = t
J:
	dD = m.G1
	if J != 0 {
		goto K
	}
	bA = 1
L:
	if bA != 0 {
		goto M
	}
	ab = aa
N:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	q = i
	ac = ab
P:
	dK = m.G1
	if dK == 0 {
		goto Q
	}
	ad = ac
	ae = J
R:
	dL = m.G1
	if dL == 0 {
		goto S
	}
	u = ad
	v = p
	w = j
	K = ae
T:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(l == 3) != 0 {
		goto U
	}
	af = q
V:
	dQ = m.G1
	if dQ == 0 {
		goto W
	}
	bE = af
	ag = u
	L = v
	N = w
	ah = K
X:
	dS = m.G1
	if dS == 0 {
		goto Y
	}
	ai = bE
	aj = ag
	ak = L
	al = N
	am = ah
b:
	dU = m.G1
	if dU != 0 {
		goto Z
	}
	dV = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dV
	bG = 2
aa:
	an = aj
	O = ak
	P = al
	Q = am
	x = bG
c:
	dW = m.G1
	if dW != 0 {
		goto ab
	}
	ao = c + 4
ac:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(l == 4) != 0 {
		goto ad
	}
	bH = x
ae:
	aO = bH
	aP = ao
	aQ = O
	aR = P
	aS = Q
af:
	d0 = m.G1
	if d0 == 0 {
		goto ag
	}
	bJ = h
	bK = d
ah:
	d1 = m.G1
	if d1 == 0 {
		goto d
	}
	bL = bJ
	bM = bK
	bN = aO
	bO = aP
	bP = aQ
	bQ = aR
	bR = aS
ai:
	d2 = m.G1
	if d2 == 0 {
		goto aj
	}
	aU = bL
	aV = bM
ak:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(l == 5) != 0 {
		goto al
	}
d:
	eA = m.G1
	if eA == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 36
	bY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = bZ
	ar = b7
	G = b0
	a0 = b1
	as = b2
	a1 = b3
	at = b4
	au = b5
	av = b6
	goto n
a:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = F
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = E
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 36
	m.StepsLeft = b
	return 0
o:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	l = ce
	goto p
q:
	cg = m.G0
	a2 = cg - 16
	m.G0 = a2
	R = base.B2i32(r == 0)
	c = a2
	goto r
s:
	if R != 0 {
		bL = r
		bM = ar
		bN = R
		bO = as
		bP = at
		bQ = au
		bR = av
		goto ai
	}
	ci = base.B2i32(r <= 0)
	if r <= 0 {
		goto d
	}
	a3 = ci
	goto t
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	n = a6
	S = base.B2i32(a6 == 0)
	goto w
x:
	if S != 0 {
		aw = S
		goto g
	}
	a7 = n & 3
	if a7 != 0 {
		aw = a7
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	a9 = base.B2i32(a8&31 == 5)
	if a8&31 == 5 {
		i = n
		bt = a9
		goto F
	}
	aw = a9
g:
	I = aw
	goto y
z:
	bb = 0
	cm = m.G1
	if cm == 2 {
		goto an
	}
	U = 2829
	ax = n
	ay = G
	bc = bb
ao:
	cv = m.G1
	if cv == 2 {
		goto ap
	}
	bd = bb
aq:
	cC = m.G1
	if cC == 0 {
		goto ar
	}
	az = bc
as:
	cE = m.G1
	be = 0
	if base.B2i32(cE == be)|base.B2i32(bd == be) != 0 {
		goto at
	}
	bf = U
au:
	cH = m.G1
	if cH == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cR = m.G1
	if cR == 1 {
		y = h
		z = d
		A = n
		B = I
		C = s
		D = H
		E = t
		F = 0
		goto a
	}
	W = bg
	goto A
an:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 16
	cq = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	cs = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = cr
	ax = cs
	ay = ct
	bc = cu
	goto ao
aw:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aA
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = az
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	bg = 0
	goto h
ap:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	bd = cB
	goto aq
ar:
	m.StepsLeft = b - 1
	cD = Fn4153(m)
	a = m.M
	b = m.StepsLeft
	az = cD
	goto as
at:
	aA = 0
	m.StepsLeft = b - 1
	cF = Fn8127(m, U, ax, aA, ay, aA, az)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aw
	}
	bf = cF
	goto au
av:
	bg = bf
	goto h
B:
	if W != 0 {
		aO = W
		aP = I
		aQ = s
		aR = H
		aS = t
		goto af
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	X = cT
	goto C
D:
	aB = 0
	cV = m.G1
	if cV == 2 {
		goto ax
	}
	f = X
	bh = aB
	aD = aB
ay:
	c3 = m.G1
	if c3 == 2 {
		goto az
	}
	aE = aB
aA:
	da = m.G1
	if da == 0 {
		goto aB
	}
	aG = bh
aC:
	dd = m.G1
	bk = 0
	if base.B2i32(dd == bk)|base.B2i32(aE == bk) != 0 {
		goto aD
	}
	o = aG
aE:
	dg = m.G1
	if dg != 0 {
		goto aF
	}
	aI = base.B2i32(o == 0)
aG:
	dh = m.G1
	if dh == 0 {
		goto aH
	}
aI:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(aE == 1) != 0 {
		goto aJ
	}
	bm = o
aK:
	bn = bm
aL:
	dm = m.G1
	if dm == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	br = 1
	dw = m.G1
	if dw == br {
		y = h
		z = d
		A = X
		B = I
		C = s
		D = H
		E = t
		F = br
		goto a
	}
	bs = aK
	goto E
ax:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 12
	cZ = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	f = c0
	bh = c2
	aD = c1
	goto ay
i:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = bq
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bp
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	aK = 0
	goto e
az:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aE = c9
	goto aA
aB:
	db = base.B2i32(f == 0)
	if f == 0 {
		aF = db
		goto f
	}
	bi = f & 3
	if bi != 0 {
		aF = bi
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	dc = base.B2i32(bj&31 != 5)
	if bj&31 != 5 {
		aF = dc
		goto f
	}
	aK = f
	goto e
f:
	aG = aF
	goto aC
aD:
	aH = 0
	m.StepsLeft = b - 1
	de = Fn8625(m, f, 3473, aH, aH)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		bo = aG
		bp = aD
		bq = aH
		goto i
	}
	o = de
	goto aE
aF:
	aI = aD
	goto aG
aH:
	if aI != 0 {
		goto j
	}
	if o&3 != 0 {
		goto j
	}
	di = *(*int32)(unsafe.Add(a, uint32(o)))
	if di&31 == 5 {
		bn = o
		goto aL
	}
j:
	goto aI
aJ:
	m.StepsLeft = b - 1
	dk = Fn6072(m, f)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dl = m.G1
	if dl == bl {
		bo = o
		bp = aI
		bq = bl
		goto i
	}
	bm = dk
	goto aK
aM:
	aK = bn
	goto e
G:
	bu = i + 12
	dy = *(*int32)(unsafe.Add(a, uint32(bu)))
	Y = dy
	Z = bu
	goto H
I:
	if Y == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	bv = i + 16
	dB = *(*int32)(unsafe.Add(a, uint32(Z)))
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if bw&8192 != 0 {
		goto aO
	}
	bx = bv
aP:
	by = 127
	bz = int32(uint32(bw)>>22) & by
	aa = bz
	p = bx
	j = dB
	J = base.B2i32(bz != by)
	goto J
aN:
	dA = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dA
	an = Y
	O = s
	P = Z
	Q = t
	x = 1
	goto c
aO:
	dC = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = dC
	goto aP
K:
	bA = dD
	goto L
M:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(l == 2) != 0 {
		goto aQ
	}
	bB = aa
aR:
	ab = bB
	goto N
aQ:
	m.StepsLeft = b - 1
	dF = Fn3568(m, i)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		y = h
		z = d
		A = i
		B = aa
		C = p
		D = j
		E = J
		F = 2
		goto a
	}
	bB = dF
	goto aR
O:
	bC = 0
	if ab < bC {
		aL = bC
		goto k
	}
	bD = ab & 16777215
	dI = *(*int32)(unsafe.Add(a, _consts[6]))
	if dI <= bD {
		aL = 0
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bD<<4)+uint32(_consts[7])))
	aL = dJ
k:
	q = aL
	ac = base.B2i32(j == 0)
	goto P
Q:
	if ac != 0 {
		ai = q
		aj = ac
		ak = p
		al = j
		am = J
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
	ad = aM
	ae = base.B2i32(aM == 1)
	goto R
S:
	if ae != 0 {
		bE = q
		ag = ad
		L = p
		N = j
		ah = ae
		goto X
	}
	aN = j - 1
	dM = base.I32_rem_s(aN, ad)
	u = p + (aN - dM)
	v = c + 12
	w = p + j
	K = aN
	goto T
U:
	m.StepsLeft = b - 1
	dO = Fn3610(m, u, w, v, q)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		y = h
		z = d
		A = q
		B = u
		C = v
		D = w
		E = K
		F = 3
		goto a
	}
	af = dO
	goto V
W:
	dR = base.B2i32(af != 10)
	if af != 10 {
		ai = dR
		aj = u
		ak = v
		al = w
		am = K
		goto b
	}
	an = u
	O = v
	P = w
	Q = K
	x = 1
	goto c
Y:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(L+N-1))))
	dT = base.B2i32(bF != 10)
	if bF != 10 {
		ai = dT
		aj = ag
		ak = L
		al = N
		am = ah
		goto b
	}
	an = ag
	O = L
	P = N
	Q = ah
	x = 1
	goto c
Z:
	bG = ai
	goto aa
ab:
	ao = an
	goto ac
ad:
	m.StepsLeft = b - 1
	dY = Fn5080(m, G, x, ao)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		y = h
		z = d
		A = x
		B = ao
		C = O
		D = P
		E = Q
		F = 4
		goto a
	}
	bH = dY
	goto ae
ag:
	bI = d + 4
	aT = h - 1
	if aT != 0 {
		h = aT
		d = bI
		a4 = aO
		a5 = aP
		s = aQ
		H = aR
		t = aS
		goto u
	}
	bJ = aT
	bK = bI
	goto ah
aj:
	d3 = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d3
	d4 = *(*int32)(unsafe.Add(a, _consts[79]))
	aU = d4
	aV = c + 4
	goto ak
al:
	d6 = m.G1
	if d6 == 2 {
		goto aS
	}
	aW = G
	aX = aU
	aY = 1
	aZ = aV
aT:
	ef = m.G1
	eg = m.G1
	if eg == 2 {
		goto aU
	}
	bS = 0
aV:
	if base.B2i32(ef == 0)|base.B2i32(bS == 0) != 0 {
		goto aW
	}
aX:
	ep = m.G1
	if ep == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ez = m.G1
	if ez == 1 {
		y = aU
		z = aV
		A = bN
		B = bO
		C = bP
		D = bQ
		E = bR
		F = 5
		goto a
	}
	goto d
aS:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 16
	ea = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(ap)))
	ec = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aW = eb
	aX = ec
	aY = ed
	aZ = ee
	goto aT
aY:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = aZ
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 16
	goto l
aU:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	bS = em
	goto aV
aW:
	bT = 1
	m.StepsLeft = b - 1
	en = Fn8649(m, aW, aX, aY, aZ, bT)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == bT {
		goto aY
	}
	goto aX
am:
	m.G0 = c + 16
	m.StepsLeft = b
	return 2
}
func Fn5243(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bN, bO, bP, bQ, bR, s, bS, bT, bU, bV, bW, bX, d, e, aN int32
	var aO, y, aP, bY, bZ, b0, b1, b2, b3, b4, f, b5, b6, aQ, aR, H int32
	var c, t, b7, b8, aS, ad, ae, I, q, b9, aT, af, ca, aU, cb, cc int32
	var u, cd, aV, aW, J, ag, ce, aX, cf, cg, ch, ci, cj, aY, ck, cl int32
	var K, aZ, cm, ah, cn, co, cp, cq, cr, cs, ct, cu, a0, cv, cw, ai int32
	var cx, a1, cy, cz, aj, cA, cB, cC, cD, cE, cF, a2, cG, cH, cI, a3 int32
	var a4, cJ, h, cK, cL, z, cM, a5, cN, ak, cO, cP, cQ, cR, cS, a6 int32
	var cT, cU, a7, a8, cV, cW, cX, cY, cZ, c0, c1, a9, c2, c3, L, c4 int32
	var al, ba, c5, c6, am, an, N, c7, bb, c8, c9, ao, da, bc, db, dc int32
	var bd, O, dd, de, df, dg, dh, di, dj, be, dk, dl, dm, ap, dn, bf int32
	var g, do, dp, A, dq, bg, dr, P, ds, dt, du, dv, dw, Q, dx, dy int32
	var dz, dA, p, bh, bi, aq, dB, dC, dD, dE, dF, dG, dH, ar, dI, dJ int32
	var bj, bk, R, as, dK, bl, at, dL, bm, dM, dN, au, dO, bn, dP, dQ int32
	var dR, dS, bo, S, av, aw, dT, dU, bp, dV, ax, dW, dX, bq, br, bs int32
	var bt, dY, dZ, d0, d1, d2, d3, T, d4, d5, d6, bu, d7, bv, r, d8 int32
	var d9, ea, eb, ec, ed, U, ee, ef, eg, eh, ei, V, ej, ek, el, em int32
	var W, ay, az, bw, en, eo, ep, eq, er, es, et, bx, eu, ev, ew, aA int32
	var aB, ex, by, ey, ez, bz, eA, eB, eC, eD, eE, eF, eG, X, eH, eI int32
	var eJ, bA, eK, B, eL, eM, eN, eO, C, D, E, eP, v, F, G, eQ int32
	var eR, eS, aC, aD, aE, eT, eU, Y, eV, eW, eX, aF, Z, aa, ab, eY int32
	var aG, eZ, e0, e1, e2, e3, bB, e4, e5, bC, bD, e6, e7, e8, e9, fa int32
	var fb, fc, bE, fd, fe, aH, bF, aI, aJ, ff, bG, fg, fh, fi, fj, fk int32
	var fl, fm, fn, bH, fo, fp, fq, fr, fs, ft, ac, fu, fv, fw, bI, aK int32
	var aL, bJ, fx, bK, bL, fy, fz, aM, bM, fA, fB, fC, i, j, k, l int32
	var n, o, fD, fE, fF, fG, fH, fI, w, fJ, fK, fL int32
	_ = eM
	x = 0
	bN = m.G1
	if bN == 2 {
		goto m
	}
	d = l0
	e = l1
	aN = x
	aO = x
	y = x
	aP = x
n:
	bY = m.G1
	if bY == 2 {
		goto o
	}
	f = x
p:
	b5 = m.G1
	if b5 == 0 {
		goto q
	}
	H = aN
	c = aO
	t = aP
r:
	b7 = m.G1
	if b7 == 0 {
		goto s
	}
	I = H
	q = y
t:
	b9 = m.G1
	if I != 0 {
		goto u
	}
	aT = 1
v:
	af = 0
	ca = m.G1
	if base.B2i32(ca == af)|base.B2i32(f == af) != 0 {
		goto w
	}
	aU = af
x:
	if aU != 0 {
		goto y
	}
z:
	cc = m.G1
	if cc == 0 {
		goto A
	}
	J = e
	ag = I
B:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	h = ag
D:
	cK = m.G1
	if cK == 0 {
		goto E
	}
	z = J
F:
	cM = m.G1
	if z != 0 {
		goto G
	}
	a5 = 1
H:
	if a5 != 0 {
		goto I
	}
	g = z
J:
	do = m.G1
	if do == 0 {
		goto K
	}
	A = q
L:
	dq = m.G1
	if A != 0 {
		goto M
	}
	bg = 1
N:
	if bg != 0 {
		goto O
	}
	r = A
P:
	d8 = m.G1
	if d8 == 0 {
		goto Q
	}
R:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
	B = g
T:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
V:
	eO = m.G1
	if eO == 0 {
		goto W
	}
X:
	C = B
	D = h
	E = r
b:
	eP = m.G1
	if eP == 0 {
		goto Y
	}
	v = C
	F = D
	G = E
c:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
aa:
	eS = m.G1
	if eS == 0 {
		goto ab
	}
	aC = v
	aD = F
	aE = G
ac:
	eT = m.G1
	if eT == 0 {
		goto ad
	}
	Y = d
ae:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
ag:
	eX = m.G1
	if eX == 0 {
		goto ah
	}
	aF = Y
	Z = aC
	aa = aD
	ab = aE
ai:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(f == 8) != 0 {
		goto aj
	}
ak:
	fs = m.G1
	if fs == 0 {
		goto al
	}
	ac = aF
am:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(f == 9) != 0 {
		goto an
	}
ao:
	fw = m.G1
	if fw == 0 {
		goto ap
	}
	bI = ac
	aK = Z
	aL = aa
	bJ = ab
aq:
	fx = m.G1
	if fx == 0 {
		goto ar
	}
	aM = bI
	bM = c
as:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(f == 10) != 0 {
		goto at
	}
au:
	fC = m.G1
	if fC == 0 {
		goto av
	}
	m.StepsLeft = b
	return
m:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 24
	bR = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = bS
	e = bX
	aN = bT
	aO = bU
	y = bW
	aP = bV
	goto n
a:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = o
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = n
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 24
	m.StepsLeft = b
	return
o:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	f = b4
	goto p
q:
	b6 = m.G0
	aQ = b6 - 16
	m.G0 = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	H = base.B2i32(aR == 2)
	c = aR
	t = aQ
	goto r
s:
	if H != 0 {
		C = e
		D = H
		E = y
		goto b
	}
	b8 = base.B2i32(e == 0)
	if e == 0 {
		v = e
		F = b8
		G = y
		goto c
	}
	aS = e & 3
	if aS != 0 {
		v = e
		F = aS
		G = y
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = ad & 2048
	if ae != 0 {
		v = e
		F = ad
		G = ae
		goto c
	}
	I = base.B2i32(ad&16415 != 16389)
	q = ae
	goto t
u:
	aT = b9
	goto v
w:
	aU = aT
	goto x
y:
	m.StepsLeft = b - 1
	Fn7564(m, e)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		i = d
		j = e
		k = I
		l = c
		n = q
		o = 0
		goto a
	}
	goto z
A:
	u = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cd = base.B2i32(u == 0)
	if u == 0 {
		aC = u
		aD = cd
		aE = q
		goto ac
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u+8)))
	aW = base.B2i32(aV < 0)
	if aV < 0 {
		aF = d
		Z = u
		aa = aW
		ab = q
		goto ai
	}
	J = u
	ag = aW
	goto B
C:
	aX = 0
	cf = m.G1
	if cf == 2 {
		goto aw
	}
	K = c
	aZ = aX
ax:
	cm = m.G1
	if cm != 0 {
		goto ay
	}
	ah = 0
az:
	cn = m.G1
	co = m.G1
	if co == 2 {
		goto aA
	}
	a0 = aX
aB:
	if base.B2i32(cn == 0)|base.B2i32(a0 == 0) != 0 {
		goto aC
	}
	ai = K
aD:
	cx = m.G1
	if cx == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = 1
	cJ = m.G1
	if cJ == a4 {
		i = d
		j = J
		k = ag
		l = c
		n = q
		o = a4
		goto a
	}
	h = a3
	goto D
aF:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = K
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ah
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	a3 = 0
	goto f
aw:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aY)))
	cl = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	K = ck
	aZ = cl
	goto ax
ay:
	ah = aZ
	goto az
aA:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	a0 = cu
	goto aB
aC:
	m.StepsLeft = b - 1
	cv = Fn3568(m, K)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aF
	}
	ai = cv
	goto aD
aE:
	if ai < 0 {
		aj = ah
		goto g
	}
	a1 = ai & 16777215
	cy = *(*int32)(unsafe.Add(a, _consts[6]))
	if cy <= a1 {
		aj = 0
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(a1<<4)+uint32(_consts[7])))
	aj = cz
g:
	a3 = aj
	goto f
E:
	cL = *(*int32)(unsafe.Add(a, uint32(J+68)))
	z = cL
	goto F
G:
	a5 = cM
	goto H
I:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(f == 2) != 0 {
		goto aG
	}
	bf = z
aH:
	g = bf
	goto J
aG:
	ak = 0
	cO = m.G1
	if cO == 2 {
		goto aI
	}
	a7 = ak
	a8 = ak
aJ:
	cV = m.G1
	if cV == 2 {
		goto aK
	}
	a9 = ak
aL:
	c2 = m.G1
	if c2 == 0 {
		goto aM
	}
	L = a8
aN:
	c4 = m.G1
	if c4 == 0 {
		goto aO
	}
	an = a7
	N = L
aP:
	c7 = m.G1
	bb = 0
	if base.B2i32(c7 == bb)|base.B2i32(a9 == bb) != 0 {
		goto aQ
	}
	ao = an
aR:
	da = m.G1
	if da == 0 {
		goto aS
	}
	bd = N
aT:
	O = bd
d:
	dd = m.G1
	if dd == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dn = m.G1
	if dn == 1 {
		i = d
		j = z
		k = h
		l = c
		n = q
		o = 2
		goto a
	}
	bf = ap
	goto aH
aI:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(a6)))
	cU = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	a7 = cU
	a8 = cT
	goto aJ
aV:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(be))) = N
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = an
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
	ap = 0
	goto e
aK:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	a9 = c1
	goto aL
aM:
	c3 = *(*int32)(unsafe.Add(a, _consts[80]))
	L = c3
	goto aN
aO:
	if L != 0 {
		O = L
		goto d
	}
	al = *(*int32)(unsafe.Add(a, _consts[81]))
	if !(0 <= al) {
		an = al
		N = 0
		goto aP
	}
	ba = al & 16777215
	c5 = *(*int32)(unsafe.Add(a, _consts[6]))
	if ba < c5 {
		goto aW
	}
	am = 0
aX:
	*(*int32)(unsafe.Add(a, _consts[80])) = am
	ap = am
	goto e
aW:
	c6 = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[7])))
	am = c6
	goto aX
aQ:
	m.StepsLeft = b - 1
	c8 = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aV
	}
	ao = c8
	goto aR
aS:
	if ao < 0 {
		O = N
		goto d
	}
	bc = ao & 16777215
	db = *(*int32)(unsafe.Add(a, _consts[6]))
	if db <= bc {
		O = 0
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bc<<4)+uint32(_consts[7])))
	bd = dc
	goto aT
aU:
	ap = O
	goto e
K:
	if g == h {
		C = g
		D = h
		E = q
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	A = dp & 3145728
	goto L
M:
	bg = dq
	goto N
O:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(f == 3) != 0 {
		goto aY
	}
	bv = A
aZ:
	r = bv
	goto P
aY:
	P = 0
	ds = m.G1
	if ds == 2 {
		goto a0
	}
	p = c
	bh = P
	bi = P
	aq = P
a1:
	dB = m.G1
	if dB == 2 {
		goto a2
	}
	ar = P
a3:
	dI = m.G1
	if dI == 0 {
		goto a4
	}
	R = bh
	as = bi
a5:
	dK = m.G1
	if R != 0 {
		goto a6
	}
	bl = 1
a7:
	at = 0
	dL = m.G1
	if base.B2i32(dL == at)|base.B2i32(ar == at) != 0 {
		goto a8
	}
	bm = at
a9:
	if bm != 0 {
		goto ba
	}
	au = as
bb:
	dO = m.G1
	if dO == 0 {
		goto bc
	}
	S = R
	av = au
	aw = aq
bd:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(ar == 1) != 0 {
		goto be
	}
	ax = S
bf:
	dW = m.G1
	if dW == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d7 = m.G1
	if d7 == 1 {
		i = d
		j = g
		k = h
		l = c
		n = A
		o = 3
		goto a
	}
	bv = bu
	goto aZ
a0:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 16
	dw = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(Q)))
	dy = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	p = dx
	bh = dA
	bi = dy
	aq = dz
	goto a1
i:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bt
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(T))) = p
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bs
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 16
	bu = 0
	goto h
a2:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	ar = dH
	goto a3
a4:
	dJ = *(*int32)(unsafe.Add(a, uint32(p)))
	bj = 127
	bk = int32(uint32(dJ)>>22) & bj
	R = base.B2i32(bk != bj)
	as = bk
	goto a5
a6:
	bl = dK
	goto a7
a8:
	bm = bl
	goto a9
ba:
	m.StepsLeft = b - 1
	dM = Fn3568(m, p)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		bq = R
		br = as
		bs = aq
		bt = 0
		goto i
	}
	au = dM
	goto bb
bc:
	bn = p + 16
	m.StepsLeft = b - 1
	dP = Fn3575(m, au)
	a = m.M
	b = m.StepsLeft
	dQ = *(*int32)(unsafe.Add(a, uint32(p+12)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if dR&32 != 0 {
		goto bh
	}
	bo = bn
bi:
	S = bo
	av = dP
	aw = dQ
	goto bd
bh:
	dS = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = dS
	goto bi
be:
	m.StepsLeft = b - 1
	dU = Fn7540(m, S, aw, av)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dV = m.G1
	if dV == bp {
		bq = S
		br = av
		bs = aw
		bt = bp
		goto i
	}
	ax = dU
	goto bf
bg:
	dX = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = dX&-3145729 | ax
	bu = ax
	goto h
Q:
	if r != 1048576 {
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if d9 <= 0 {
		C = g
		D = h
		E = r
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ea != 1 {
		goto j
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(g+71))))
	if eb&1 == 0 {
		C = g
		D = h
		E = r
		goto b
	}
j:
	ec = *(*int32)(unsafe.Add(a, _consts[78]))
	if c != ec {
		bI = d
		aK = g
		aL = h
		bJ = r
		goto aq
	}
	goto R
S:
	U = 0
	ee = m.G1
	if ee == 2 {
		goto bj
	}
	W = U
	ay = U
	az = g
	bw = U
bk:
	en = m.G1
	if en == 2 {
		goto bl
	}
	bx = U
bm:
	eu = m.G1
	if eu == 0 {
		goto bn
	}
	aA = az
	aB = bw
bo:
	ex = m.G1
	by = 0
	if base.B2i32(ex == by)|base.B2i32(bx == by) != 0 {
		goto bp
	}
	bz = W
bq:
	eA = m.G1
	if eA == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eK = m.G1
	if eK == 1 {
		i = d
		j = g
		k = h
		l = c
		n = r
		o = 4
		goto a
	}
	B = bA
	goto T
bj:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(V)))
	ek = *(*int32)(unsafe.Add(a, uint32(V)+4))
	el = *(*int32)(unsafe.Add(a, uint32(V)+8))
	em = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = ej
	ay = ek
	az = el
	bw = em
	goto bk
bs:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aB
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 16
	bA = 0
	goto k
bl:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bx = et
	goto bm
bn:
	ev = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	ew = Fn3564(m, az)
	a = m.M
	b = m.StepsLeft
	aA = ew
	aB = ev
	goto bo
bp:
	m.StepsLeft = b - 1
	ey = Fn7552(m, aB, W, ay, aA)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto bs
	}
	bz = ey
	goto bq
br:
	bA = bz
	goto k
U:
	m.StepsLeft = b - 1
	eM = Fn7632(m, B, 17013873)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		i = d
		j = B
		k = h
		l = c
		n = r
		o = 5
		goto a
	}
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	goto X
Y:
	m.G0 = t + 16
	m.StepsLeft = b
	return
Z:
	m.StepsLeft = b - 1
	Fn4103(m, v)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		i = d
		j = v
		k = F
		l = c
		n = G
		o = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	eU = *(*int32)(unsafe.Add(a, _consts[76]))
	Y = eU
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		i = Y
		j = aC
		k = aD
		l = c
		n = aE
		o = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	aG = 0
	eZ = m.G1
	if eZ == 2 {
		goto bt
	}
	bC = aG
	bD = aG
bu:
	e6 = m.G1
	if e6 == 2 {
		goto bv
	}
	bE = aG
bw:
	fd = m.G1
	if fd == 0 {
		goto bx
	}
	aI = bC
	aJ = bD
by:
	ff = m.G1
	bG = 0
	if base.B2i32(ff == bG)|base.B2i32(bE == bG) != 0 {
		goto bz
	}
bA:
	fh = m.G1
	if fh == 0 {
		goto bB
	}
l:
	fr = m.G1
	if fr == 1 {
		i = aF
		j = Z
		k = aa
		l = c
		n = ab
		o = 8
		goto a
	}
	goto ak
bt:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 8
	e3 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(bB)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = e5
	bD = e4
	goto bu
bC:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = aJ
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aI
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 8
	goto l
bv:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bE = fc
	goto bw
bx:
	fe = m.G0
	aH = fe - 16
	m.G0 = aH
	bF = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bF
	aI = bF
	aJ = aH
	goto by
bz:
	m.StepsLeft = b - 1
	Fn8087(m, aI)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		goto bC
	}
	goto bA
bB:
	m.G0 = aJ + 16
	goto l
al:
	ft = *(*int32)(unsafe.Add(a, _consts[76]))
	ac = ft
	goto am
an:
	m.StepsLeft = b - 1
	Fn3993(m, ac, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		i = ac
		j = Z
		k = aa
		l = c
		n = ab
		o = 9
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	bK = 4
	bL = *(*int32)(unsafe.Add(a, uint32(aL+bK)))
	fy = *(*int32)(unsafe.Add(a, uint32(aK+bK)))
	*(*int32)(unsafe.Add(a, uint32(t))) = fy
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bL
	fz = *(*int32)(unsafe.Add(a, _consts[8]))
	aM = fz
	bM = bL
	goto as
at:
	m.StepsLeft = b - 1
	Fn3993(m, aM, 16918550, t)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		i = aM
		j = aK
		k = aL
		l = bM
		n = bJ
		o = 10
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5347(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aR, aS, aT, aU, aV, u, aW, aX, aY, aZ, a0, a1, c, d, ax int32
	var v, p, q, a2, a3, a4, a5, a6, a7, a8, f, a9, w, ba, S, T int32
	var D, bb, ay, bc, az, bd, be, bf, aA, U, bg, aB, aC, ad, r, s int32
	var bh, E, aD, ae, af, ag, bi, aE, bj, bk, aF, F, bl, aG, bm, G int32
	var bn, aH, aI, e, ah, g, H, bo, V, ai, aj, bp, bq, br, aJ, bs int32
	var aK, bt, x, t, y, bu, z, W, ak, al, bv, bw, X, Y, Z, aa int32
	var ab, bx, I, J, K, L, N, by, bz, bA, am, an, ao, ap, aq, bB int32
	var bC, bD, A, O, P, Q, R, bE, bF, bG, ar, as, at, au, av, bH int32
	var bI, ac, bJ, bK, bL, aL, aM, aN, aO, aP, aQ, bM, bN, aw, bO, bP int32
	var bQ, h, i, j, k, l, n, o, bR, bS, bT, bU, bV, bW, B, bX int32
	var bY, bZ int32
	var b0 int64
	C = 0
	aR = m.G1
	if aR == 2 {
		goto e
	}
	c = l0
	d = l1
	ax = C
	v = C
	p = C
	q = C
f:
	a2 = m.G1
	if a2 == 2 {
		goto g
	}
	f = C
h:
	a9 = m.G1
	if a9 != 0 {
		goto i
	}
	w = base.B2i32(c == d)
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	T = w
	D = v
l:
	bb = m.G1
	if D != 0 {
		goto m
	}
	ay = 1
n:
	if ay != 0 {
		goto o
	}
	U = T
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	ad = U
	r = D
	s = q
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	af = ad
	ag = p
t:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	bk = m.G1
	if bk == 0 {
		goto w
	}
	aF = af
	F = ag
x:
	bl = m.G1
	if bl == 0 {
		goto y
	}
	e = aF
	ah = r
	g = F
	H = s
z:
	bo = m.G1
	if bo == 0 {
		goto A
	}
	aj = ah
B:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	br = m.G1
	if br == 0 {
		goto E
	}
	aJ = aj
F:
	bs = m.G1
	if bs == 0 {
		goto G
	}
	W = d
	ak = aJ
	al = H
H:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
J:
	X = W
	Y = e
	Z = ak
	aa = g
	ab = al
b:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	I = X
	J = Y
	K = Z
	L = aa
	N = ab
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	bA = m.G1
	if bA == 0 {
		goto N
	}
	am = I
	an = J
	ao = K
	ap = L
	aq = N
O:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	bD = m.G1
	if bD == 0 {
		goto R
	}
	A = am
	O = an
	P = ao
	Q = ap
	R = aq
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
T:
	bG = m.G1
	if bG == 0 {
		goto U
	}
	ar = A
	as = O
	at = P
	au = Q
	av = R
V:
	bH = m.G1
	if bH == 0 {
		goto W
	}
	ac = c
X:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(f == 7) != 0 {
		goto Y
	}
Z:
	bL = m.G1
	if bL == 0 {
		goto aa
	}
	aL = ac
	aM = ar
	aN = as
	aO = at
	aP = au
	aQ = av
ab:
	bM = m.G1
	if bM == 0 {
		goto ac
	}
	aw = aL
ad:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 8) != 0 {
		goto ae
	}
af:
	bQ = m.G1
	if bQ == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 24
	aV = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	aX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	c = aW
	d = aX
	ax = aY
	v = aZ
	p = a1
	q = a0
	goto f
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = o
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = l
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 24
	m.StepsLeft = b
	return 0
g:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	f = a8
	goto h
i:
	w = ax
	goto j
k:
	if w != 0 {
		X = d
		Y = w
		Z = v
		aa = p
		ab = q
		goto b
	}
	if c == 0 {
		I = d
		J = w
		K = v
		L = p
		N = q
		goto c
	}
	if c&3 != 0 {
		I = d
		J = w
		K = v
		L = p
		N = q
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S&2048 != 0 {
		I = d
		J = S
		K = v
		L = p
		N = q
		goto c
	}
	T = S
	D = base.B2i32(S&16415 != 16389)
	goto l
m:
	ay = bb
	goto n
o:
	bc = m.G1
	az = 0
	if base.B2i32(bc == az)|base.B2i32(f == az) != 0 {
		goto ah
	}
ai:
	be = m.G1
	if be != 0 {
		goto aj
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bf
ak:
	U = aA
	goto p
ah:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		h = c
		i = d
		j = T
		k = D
		l = p
		n = q
		o = 0
		goto a
	}
	goto ai
aj:
	aA = T
	goto ak
q:
	if U&31 != 12 {
		am = d
		an = U
		ao = D
		ap = p
		aq = q
		goto O
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aC = aB & -2
	ad = aC
	r = aB
	s = aC
	goto r
s:
	E = ad
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = base.B2i32(E == 17969552)
	if E == 17969552 {
		aF = E
		F = aD
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if ae != 0 {
		E = ae
		goto al
	}
	af = ae
	ag = aD
	goto t
u:
	m.StepsLeft = b - 1
	Fn4019(m, s, 17969552)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bj = m.G1
	if bj == aE {
		h = c
		i = d
		j = af
		k = r
		l = ag
		n = s
		o = aE
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aG = c + 20
	if r&1 == 0 {
		goto am
	}
	G = aG
an:
	if d == 0 {
		A = d
		O = G
		P = r
		Q = F
		R = s
		goto d
	}
	if d&3 != 0 {
		A = d
		O = G
		P = r
		Q = F
		R = s
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if bn&31 != 12 {
		A = d
		O = G
		P = r
		Q = F
		R = s
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aI = aH & -2
	e = G
	ah = aI
	g = aI
	H = aH
	goto z
am:
	bm = *(*int32)(unsafe.Add(a, uint32(aG)))
	G = bm
	goto an
A:
	V = ah
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 17969552 {
		aJ = V
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if ai != 0 {
		V = ai
		goto ao
	}
	aj = ai
	goto B
C:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17969552)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		h = c
		i = d
		j = e
		k = aj
		l = g
		n = H
		o = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aK = d + 20
	if H&1 == 0 {
		goto ap
	}
	x = aK
aq:
	t = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if t&512 == 0 {
		ar = x
		as = e
		at = t
		au = g
		av = H
		goto V
	}
	y = e + 12
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if bu != 2 {
		aL = c
		aM = x
		aN = e
		aO = t
		aP = g
		aQ = y
		goto ab
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(e))) = b0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = t
	z = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z == 0 {
		X = z
		Y = e
		Z = t
		aa = g
		ab = y
		goto b
	}
	if z&3 != 0 {
		X = z
		Y = e
		Z = t
		aa = g
		ab = y
		goto b
	}
	W = z
	ak = t
	al = y
	goto H
ap:
	bt = *(*int32)(unsafe.Add(a, uint32(aK)))
	x = bt
	goto aq
I:
	m.StepsLeft = b - 1
	Fn4467(m, c, W)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		h = c
		i = W
		j = e
		k = ak
		l = g
		n = al
		o = 3
		goto a
	}
	goto J
K:
	m.StepsLeft = b
	return c
L:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		h = c
		i = I
		j = J
		k = K
		l = L
		n = N
		o = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16829911)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		h = c
		i = am
		j = an
		k = ao
		l = ap
		n = aq
		o = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn4020(m, A, 16829911)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		h = c
		i = A
		j = O
		k = P
		l = Q
		n = R
		o = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bI = *(*int32)(unsafe.Add(a, _consts[53]))
	ac = bI
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3993(m, ac, 16986451, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		h = ac
		i = ar
		j = as
		k = at
		l = au
		n = av
		o = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bN = *(*int32)(unsafe.Add(a, _consts[3]))
	aw = bN
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3993(m, aw, 16986543, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		h = aw
		i = aM
		j = aN
		k = aO
		l = aP
		n = aQ
		o = 8
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, a1, a2, a3, a4, a5, g, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var z, A, w, aL, aM, K, h, L, i, bf, bg, bh, bi, bj, bk, bl int32
	var f, bm, bn, aN, N, j, bo, O, bp, aO, bq, br, x, bs, bt, bu int32
	var P, B, c, d, bv, bw, aP, bx, Q, by, y, al, aQ, bz, bA, R int32
	var am, an, bB, ao, bC, bD, bE, bF, bG, C, bH, bI, bJ, bK, bL, ap int32
	var aq, S, aR, aS, bM, bN, bO, bP, bQ, bR, bS, aT, bT, bU, ar, aU int32
	var bV, bW, bX, as, at, bY, aV, bZ, b0, aW, b1, b2, b3, b4, b5, b6 int32
	var b7, D, b8, b9, ca, aX, cb, e, cc, k, E, F, cd, aY, ce, aZ int32
	var G, au, H, I, cf, T, av, aw, cg, ch, ci, ax, cj, ck, U, V int32
	var cl, cm, cn, co, W, ay, az, aA, aB, aC, aD, cp, cq, cr, a0, aE int32
	var aF, aG, aH, aI, aJ, cs, ct, X, cu, cv, cw, aK, Y, Z, aa, ab int32
	var ac, ad, cx, cy, ae, cz, cA, cB, J, af, ag, ah, ai, aj, ak, cC int32
	var cD, cE, l, n, o, p, q, r, s, t, cF, cG, cH, cI, cJ, cK int32
	var u, cL, cM, cN int32
	v = 0
	a1 = m.G1
	if a1 == 2 {
		goto f
	}
	z = l0
	A = l1
	w = l2
	aL = v
	aM = v
	K = v
	h = v
	L = v
	i = v
g:
	bf = m.G1
	if bf == 2 {
		goto h
	}
	f = v
i:
	bm = m.G1
	if bm == 0 {
		goto j
	}
	N = aL
	j = aM
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	O = N
m:
	bp = m.G1
	aO = 0
	if base.B2i32(bp == aO)|base.B2i32(f == aO) != 0 {
		goto n
	}
	x = z
o:
	bs = m.G1
	if bs == 0 {
		goto p
	}
	P = A
	B = O
	c = K
	d = L
q:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	Q = P
s:
	by = m.G1
	if by == 0 {
		goto t
	}
	R = x
	am = Q
	an = B
u:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	e = R
w:
	cc = m.G1
	if cc == 0 {
		goto x
	}
	G = am
	au = an
	H = h
	I = i
y:
	cf = m.G1
	if cf == 0 {
		goto z
	}
	aw = au
A:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	ci = m.G1
	if ci == 0 {
		goto D
	}
	ax = aw
E:
	cj = m.G1
	if cj == 0 {
		goto F
	}
	V = G
G:
	cl = m.G1
	if cl == 0 {
		goto H
	}
I:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
b:
	co = m.G1
	if co == 0 {
		goto K
	}
	W = e
	ay = V
	az = ax
	aA = c
	aB = H
	aC = d
	aD = I
L:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	cr = m.G1
	if cr == 0 {
		goto O
	}
	a0 = W
	aE = ay
	aF = az
	aG = aA
	aH = aB
	aI = aC
	aJ = aD
P:
	cs = m.G1
	if cs == 0 {
		goto Q
	}
	X = a0
R:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
T:
	cw = m.G1
	if cw == 0 {
		goto U
	}
	aK = X
	Y = aE
	Z = aF
	aa = aG
	ab = aH
	ac = aI
	ad = aJ
d:
	cx = m.G1
	if cx == 0 {
		goto V
	}
	ae = aK
W:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
Y:
	cB = m.G1
	if cB == 0 {
		goto Z
	}
	J = ae
	af = Y
	ag = Z
	ah = aa
	ai = ab
	aj = ac
	ak = ad
c:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 8) != 0 {
		goto aa
	}
ab:
	cE = m.G1
	if cE == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 36
	a5 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+32))
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = a6
	A = be
	w = a7
	aL = a8
	aM = a9
	K = ba
	h = bb
	L = bc
	i = bd
	goto g
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = t
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = s
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 36
	m.StepsLeft = b
	return 0
h:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	f = bl
	goto i
j:
	bn = m.G0
	aN = bn - 16
	m.G0 = aN
	N = base.B2i32(3 <= uint32(z))
	j = aN
	goto k
l:
	if N != 0 {
		W = z
		ay = A
		az = N
		aA = K
		aB = h
		aC = L
		aD = i
		goto L
	}
	O = j + 4
	goto m
n:
	m.StepsLeft = b - 1
	bq = Fn5395(m, w, z, A, O, j)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		l = z
		n = A
		o = O
		p = K
		q = h
		r = L
		s = i
		t = 0
		goto a
	}
	x = bq
	goto o
p:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = j + 12
	B = j + 8
	c = bu
	d = bt
	goto q
r:
	m.StepsLeft = b - 1
	bw = Fn5324(m, x, P, B)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bx = m.G1
	if bx == aP {
		l = x
		n = P
		o = B
		p = c
		q = h
		r = d
		s = i
		t = aP
		goto a
	}
	Q = bw
	goto s
t:
	if Q == 0 {
		a0 = x
		aE = Q
		aF = B
		aG = c
		aH = h
		aI = d
		aJ = i
		goto P
	}
	y = c + d
	al = base.B2i32(uint32(y) < uint32(c))
	if uint32(y) < uint32(c) {
		aK = x
		Y = y
		Z = al
		aa = c
		ab = h
		ac = d
		ad = i
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x+4)))
	bz = base.B2i32(uint32(aQ) < uint32(y))
	if uint32(aQ) < uint32(y) {
		aK = bz
		Y = y
		Z = al
		aa = c
		ab = h
		ac = d
		ad = i
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, _consts[82]))
	R = bA
	am = y
	an = al
	goto u
v:
	ao = 0
	bC = m.G1
	if bC == 2 {
		goto ad
	}
	ap = R
	aq = 16
	S = 17969552
	aR = ao
	aS = ao
ae:
	bM = m.G1
	if bM == 2 {
		goto af
	}
	aT = ao
ag:
	bT = m.G1
	if bT == 0 {
		goto ah
	}
	as = aR
	at = aS
ai:
	bY = m.G1
	aV = 0
	if base.B2i32(bY == aV)|base.B2i32(aT == aV) != 0 {
		goto aj
	}
	aW = S
ak:
	b1 = m.G1
	if b1 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cb = m.G1
	if cb == 1 {
		l = R
		n = am
		o = an
		p = c
		q = h
		r = d
		s = i
		t = 2
		goto a
	}
	e = aX
	goto w
ad:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 20
	bG = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	bI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ap = bH
	aq = bI
	S = bJ
	aR = bL
	aS = bK
	goto ae
am:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = as
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 20
	aX = 0
	goto e
af:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aT = bS
	goto ag
ah:
	bU = m.G0
	ar = bU - 16
	m.G0 = ar
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aU
	bV = *(*int32)(unsafe.Add(a, uint32(aU+28)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+328)))
	as = bX
	at = ar
	goto ai
aj:
	m.StepsLeft = b - 1
	bZ = Fn4474(m, as, ap, aq, S)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto am
	}
	aW = bZ
	goto ak
al:
	m.G0 = at + 16
	aX = aW
	goto e
x:
	k = e + 20
	E = *(*int32)(unsafe.Add(a, uint32(e+16)))
	F = E & 1
	if F != 0 {
		goto an
	}
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = cd
ao:
	*(*int64)(unsafe.Add(a, uint32(aY+8))) = 8589935104
	if e == 0 {
		J = e
		af = k
		ag = k
		ah = c
		ai = E
		aj = d
		ak = F
		goto c
	}
	if e&3 != 0 {
		J = e
		af = k
		ag = k
		ah = c
		ai = E
		aj = d
		ak = F
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if ce&31 != 12 {
		J = e
		af = k
		ag = k
		ah = c
		ai = E
		aj = d
		ak = F
		goto c
	}
	aZ = E & -2
	G = k
	au = aZ
	H = aZ
	I = F
	goto y
an:
	aY = k
	goto ao
z:
	T = au
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 17969552 {
		ax = T
		goto E
	}
	av = *(*int32)(unsafe.Add(a, uint32(T+52)))
	if av != 0 {
		T = av
		goto ap
	}
	aw = av
	goto A
B:
	m.StepsLeft = b - 1
	Fn4019(m, H, 17969552)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		l = e
		n = G
		o = aw
		p = c
		q = H
		r = d
		s = I
		t = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if I == 0 {
		goto aq
	}
	U = G
ar:
	*(*int32)(unsafe.Add(a, uint32(U))) = c
	*(*int32)(unsafe.Add(a, uint32(U+12))) = w
	*(*int32)(unsafe.Add(a, uint32(U+4))) = d
	V = base.B2i32(w == 0)
	goto G
aq:
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	U = ck
	goto ar
H:
	if V != 0 {
		goto b
	}
	if w&3 != 0 {
		goto b
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn4467(m, e, w)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		l = e
		n = V
		o = ax
		p = c
		q = H
		r = d
		s = I
		t = 4
		goto a
	}
	goto b
K:
	m.G0 = j + 16
	m.StepsLeft = b
	return e
M:
	m.StepsLeft = b - 1
	Fn8601(m, W, 0, 2)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		l = W
		n = ay
		o = az
		p = aA
		q = aB
		r = aC
		s = aD
		t = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ct = *(*int32)(unsafe.Add(a, _consts[83]))
	X = ct
	goto R
S:
	m.StepsLeft = b - 1
	Fn3993(m, X, 16986619, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		l = X
		n = aE
		o = aF
		p = aG
		q = aH
		r = aI
		s = aJ
		t = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cy = *(*int32)(unsafe.Add(a, _consts[8]))
	ae = cy
	goto W
X:
	m.StepsLeft = b - 1
	Fn3993(m, ae, 16985702, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		l = ae
		n = Y
		o = Z
		p = aa
		q = ab
		r = ac
		s = ad
		t = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = b - 1
	Fn4020(m, J, 16829911)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		l = J
		n = af
		o = ag
		p = ah
		q = ai
		r = aj
		s = ak
		t = 8
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aI, aJ, aK, aL, aM, c, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, e, l, j, E, f, O, g, af, ag, ah, ai, aj, aZ int32
	var a0, a1, a2, a3, a4, a5, k, a6, a7, ak, a8, a9, al, am, ba, P int32
	var bb, bc, an, ao, bd, be, y, F, n, h, o, Q, bf, ap, bg, bh int32
	var bi, p, G, bj, z, bk, R, bl, bm, aq, H, bn, S, ar, bo, bp int32
	var T, as, bq, br, U, at, bs, bt, au, I, bu, V, W, A, bv, X int32
	var bw, bx, Y, by, bz, B, bA, av, aw, bB, bC, q, bD, Z, aa, ax int32
	var i, J, K, bE, ay, bF, az, bG, bH, C, bI, ab, aA, aB, aC, aD int32
	var ac, ad, bJ, L, bK, aE, bL, bM, D, bN, ae, aF, bO, aG, bP, bQ int32
	var N, bR, aH, r, s, t, u, v, w, bS, bT, bU, bV, bW, bX, d int32
	var bY, bZ, b0 int32
	x = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	e = l0
	l = l1
	j = l2
	E = l3
	f = l4
	O = l5
	g = l6
	af = x
	ag = x
	ah = x
	ai = x
	aj = x
g:
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	k = x
i:
	a6 = m.G1
	if a6 == 0 {
		goto j
	}
	y = E
	F = af
	n = ag
	h = ah
	o = ai
	Q = aj
k:
	bf = m.G1
	ap = 0
	if base.B2i32(bf == ap)|base.B2i32(k == ap) != 0 {
		goto l
	}
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	p = l
	G = F
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
	A = G
q:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	bx = m.G1
	if bx == 0 {
		B = A
		goto t
	}
	Y = A
u:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	B = Y
t:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(k == 3) != 0 {
		goto x
	}
	q = g
y:
	bD = m.G1
	if bD == 0 {
		goto z
	}
	i = p
	J = j
	K = f
A:
	bE = m.G1
	if O != 0 {
		goto B
	}
	ay = 1
C:
	if ay != 0 {
		goto D
	}
	aD = J
	ac = K
	ad = q
E:
	bJ = m.G1
	if bJ == 0 {
		goto F
	}
	L = aD
G:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(k == 5) != 0 {
		goto H
	}
	D = ad
I:
	bN = m.G1
	if bN == 0 {
		goto J
	}
	aF = ac
K:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(k == 6) != 0 {
		goto L
	}
	N = e
M:
	bR = m.G1
	if bR == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 48
	aM = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = aN
	l = aY
	j = aO
	E = aP
	f = aQ
	O = aR
	g = aS
	af = aT
	ag = aU
	ah = aV
	ai = aW
	aj = aX
	goto g
a:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = w
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Q
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 48
	m.StepsLeft = b
	return
h:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	k = a5
	goto i
j:
	a7 = m.G0
	ak = a7 - 32
	m.G0 = ak
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	al = g + 84
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	ba = *(*int32)(unsafe.Add(a, uint32(l+16)))
	P = *(*int32)(unsafe.Add(a, uint32(am+ba<<2-4)))
	if P&1 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	bb = Fn7945(m, P)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(al)))
	an = bb
	ao = bc
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(l+40)))
	be = *(*int32)(unsafe.Add(a, uint32(ao+bd<<2-4)))
	y = a9
	F = l + 20
	n = a8
	h = an
	o = ak
	Q = be
	goto k
P:
	an = P<<8 | 14
	ao = am
	goto Q
l:
	m.StepsLeft = b - 1
	Fn5461(m, e, h, F, n, f, g)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		r = l
		s = j
		t = f
		u = g
		v = F
		w = 0
		goto a
	}
	goto m
n:
	bi = *(*int32)(unsafe.Add(a, uint32(l+36)))
	p = bi
	G = base.B2i32(j == 0)
	goto o
p:
	if G != 0 {
		Y = G
		goto u
	}
	z = 0
	bk = m.G0
	R = bk - 16
	if h == z {
		goto b
	}
	if h&3 != 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if bl&31 != 20 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h+16)))
	W = bm
c:
	A = W
	goto q
b:
	if 44799 < uint32(h) {
		goto R
	}
	aq = 8
S:
	H = int32(uint32(h) >> (uint(aq) % 32))
	if H == 0 {
		V = z
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(bn) <= uint32(H) {
		V = z
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	ar = S + 20
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(S+16))))
	if bo&1 == 0 {
		goto T
	}
	T = ar
U:
	as = int32(uint32(H) >> 9)
	bq = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(bq) <= uint32(as) {
		I = z
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = *(*int32)(unsafe.Add(a, uint32(br+as<<2)))
	if U == 0 {
		I = z
		goto e
	}
	at = U + 20
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(U+16))))
	if bs&1 != 0 {
		goto V
	}
	bt = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bt
W:
	I = au + H&511<<3 + 8
e:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = R + 12
	if I == 0 {
		goto X
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I+4)))
	V = bu
d:
	W = V
	goto c
R:
	aq = 12
	goto S
T:
	bp = *(*int32)(unsafe.Add(a, uint32(ar)))
	T = bp
	goto U
V:
	au = at
	goto W
X:
	W = 0
	goto c
r:
	X = 1
	m.StepsLeft = b - 1
	Fn5604(m, e, p, j, A, f, g, X)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == X {
		r = p
		s = j
		t = f
		u = g
		v = A
		w = X
		goto a
	}
	goto s
v:
	m.StepsLeft = b - 1
	Fn5444(m, e, p, f, 0, g)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		r = p
		s = j
		t = f
		u = g
		v = Y
		w = 2
		goto a
	}
	goto w
x:
	av = 3
	aw = 0
	m.StepsLeft = b - 1
	bB = Fn5455(m, e, y, n, Q, av, aw, 33, aw)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		r = p
		s = j
		t = f
		u = g
		v = B
		w = av
		goto a
	}
	q = bB
	goto y
z:
	Z = f + 12
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(q+8))) = aa
	*(*int32)(unsafe.Add(a, uint32(Z))) = q
	ax = aa + 4
	*(*int32)(unsafe.Add(a, uint32(ax))) = q
	i = Z
	J = ax
	K = aa
	goto A
B:
	ay = bE
	goto C
D:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(k == 4) != 0 {
		goto Y
	}
	C = q
Z:
	bI = m.G1
	if bI == 0 {
		goto aa
	}
	aB = J
	aC = K
ab:
	aD = aB
	ac = aC
	ad = C
	goto E
Y:
	az = 0
	m.StepsLeft = b - 1
	bG = Fn5414(m, e, y, n, 18, az, az)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		r = i
		s = J
		t = K
		u = q
		v = B
		w = 4
		goto a
	}
	C = bG
	goto Z
aa:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	aA = ab + 4
	*(*int32)(unsafe.Add(a, uint32(aA))) = C
	aB = aA
	aC = ab
	goto ab
F:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 7
	L = o + 16
	goto G
H:
	aE = 1
	m.StepsLeft = b - 1
	bL = Fn5417(m, e, y, n, 16, aE, L)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == aE {
		r = i
		s = L
		t = ac
		u = ad
		v = B
		w = 5
		goto a
	}
	D = bL
	goto I
J:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = ae
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	*(*int32)(unsafe.Add(a, uint32(ae+4))) = D
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	aF = ae
	goto K
L:
	aG = 1
	m.StepsLeft = b - 1
	bP = Fn5417(m, e, y, n, 38, aG, o)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == aG {
		r = i
		s = L
		t = aF
		u = D
		v = B
		w = 6
		goto a
	}
	N = bP
	goto M
N:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = aH
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	*(*int32)(unsafe.Add(a, uint32(aH+4))) = N
	m.G0 = o + 32
	goto O
}
func Fn6004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, aL, aM, aN, aO, aP, v, aQ, aR, aS, aT, aU, o, l, c, aj int32
	var S, aV, aW, aX, aY, aZ, a0, a1, e, a2, a3, ak, p, a4, al, a5 int32
	var a6, f, a7, a8, a9, A, ba, bb, am, bc, d, bd, be, B, bf, an int32
	var ao, C, bg, bh, bi, T, bj, D, U, bk, q, bl, ap, aq, ar, as int32
	var n, bm, at, bn, w, au, bo, bp, bq, V, br, av, bs, W, bt, aw int32
	var E, bu, bv, bw, ax, r, u, bx, ay, X, by, bz, F, bA, bB, bC int32
	var G, Y, bD, az, bE, bF, H, s, bG, bH, bI, I, x, bJ, J, bK int32
	var bL, bM, bN, bO, K, bP, bQ, bR, bS, t, aA, aB, aC, bT, bU, bV int32
	var bW, bX, bY, bZ, aD, b0, b1, Z, aE, y, b2, b3, aa, L, ab, ac int32
	var b4, aF, b5, b6, N, b7, aG, b8, b9, ad, ca, cb, cc, cd, ce, cf int32
	var O, cg, ch, ci, aH, cj, P, ck, cl, cm, cn, aI, ae, af, co, cp int32
	var Q, cq, cr, cs, aJ, ag, aK, ct, cu, ah, ai, cv, cw, cx, g, h int32
	var i, j, k, cy, cz, cA, cB, cC, cD, z, cE, cF, cG int32
	R = 0
	aL = m.G1
	if aL == 2 {
		goto i
	}
	o = l0
	l = l1
	c = l2
	aj = R
	S = R
j:
	aV = m.G1
	if aV == 2 {
		goto k
	}
	e = R
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	p = aj
n:
	a4 = m.G1
	al = 0
	if base.B2i32(a4 == al)|base.B2i32(e == al) != 0 {
		goto o
	}
	f = S
p:
	a7 = m.G1
	if a7 == 0 {
		goto q
	}
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	A = o
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	d = A
v:
	bd = m.G1
	if bd == 0 {
		goto w
	}
	B = l
x:
	bf = m.G1
	if bf == 0 {
		goto y
	}
	C = B
z:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	T = d
B:
	bj = m.G1
	if bj == 0 {
		r = T
		u = C
		goto b
	}
	D = T
	U = C
e:
	bk = m.G1
	if bk == 0 {
		goto C
	}
	aq = D
	ar = U
D:
	as = aq
	n = ar
E:
	bm = m.G1
	at = 1
	bn = m.G1
	if bn != 0 {
		goto F
	}
	w = base.B2i32(c&at == 0)
G:
	if w != 0 {
		goto H
	}
	au = at
I:
	if au != 0 {
		goto J
	}
	av = w
K:
	bs = m.G1
	if bs == 0 {
		goto L
	}
	E = av
M:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
	ax = E
O:
	r = ax
	u = n
b:
	bx = m.G1
	if bx == 0 {
		goto P
	}
	ay = r
	X = u
Q:
	by = m.G1
	if by == 0 {
		goto R
	}
	F = ay
S:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 5) != 0 {
		goto T
	}
U:
	bC = m.G1
	if bC == 0 {
		goto V
	}
	G = F
	Y = X
W:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
Y:
	bF = m.G1
	if bF == 0 {
		goto Z
	}
	H = G
	s = Y
d:
	bG = m.G1
	if bG == 0 {
		goto aa
	}
	I = H
	x = c
ab:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 7) != 0 {
		goto ac
	}
	P = I
ad:
	ck = m.G1
	if ck == 0 {
		goto ae
	}
af:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 8) != 0 {
		goto ag
	}
ah:
	cn = m.G1
	if cn == 0 {
		goto ai
	}
	aI = P
	ae = s
	af = x
aj:
	co = m.G1
	if co == 0 {
		goto ak
	}
	Q = aI
al:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 9) != 0 {
		goto am
	}
an:
	cs = m.G1
	if cs == 0 {
		goto ao
	}
	aJ = Q
	ag = ae
	aK = af
ap:
	ct = m.G1
	if ct == 0 {
		goto aq
	}
	ah = aJ
	ai = ag
ar:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 10) != 0 {
		goto as
	}
at:
	cx = m.G1
	if cx == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	aR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	o = aQ
	l = aU
	c = aR
	aj = aS
	S = aT
	goto j
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = k
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = j
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	m.StepsLeft = b
	return 0
k:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	e = a1
	goto l
m:
	a3 = m.G0
	ak = a3 - 32
	m.G0 = ak
	p = ak
	goto n
o:
	m.StepsLeft = b - 1
	a5 = Fn5881(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		g = o
		h = l
		i = c
		j = S
		k = 0
		goto a
	}
	f = a5
	goto p
q:
	if f != 0 {
		ay = o
		X = l
		goto Q
	}
	if 2 <= uint32(o) {
		G = o
		Y = l
		goto W
	}
	goto r
s:
	if o != 0 {
		a9 = *(*int32)(unsafe.Add(a, uint32(l)))
		A = a9
		goto t
	}
	as = o
	n = 10
	goto E
u:
	m.StepsLeft = b - 1
	bb = Fn6098(m, A)
	a = m.M
	b = m.StepsLeft
	am = 1
	bc = m.G1
	if bc == am {
		g = A
		h = l
		i = c
		j = f
		k = am
		goto a
	}
	d = bb
	goto v
w:
	if d&1 == 0 {
		goto av
	}
aw:
	B = d & 3
	goto x
av:
	if d == 0 {
		H = d
		s = l
		goto d
	}
	if d&2 != 0 {
		H = d
		s = l
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if be&31 != 10 {
		H = d
		s = l
		goto d
	}
	goto aw
y:
	if B != 0 {
		D = d
		U = B
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = base.B2i32(an&31 != 10)
	if an&31 != 10 {
		D = d
		U = ao
		goto e
	}
	C = ao
	goto z
A:
	m.StepsLeft = b - 1
	bh = Fn6027(m, c, d)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = d
		h = C
		i = c
		j = f
		k = 2
		goto a
	}
	T = bh
	goto B
C:
	q = D >> 1
	bl = base.B2i32(q < 0)
	if q < 0 {
		aI = bl
		ae = q
		af = c
		goto aj
	}
	ap = base.B2i32(uint32(q) <= 1)
	if uint32(q) <= 1 {
		aJ = ap
		ag = q
		aK = c
		goto ap
	}
	aq = ap
	ar = q
	goto D
F:
	w = as
	goto G
H:
	au = bm
	goto I
J:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 3) != 0 {
		goto ax
	}
	V = w
ay:
	br = m.G1
	if br == 0 {
		r = V
		u = n
		goto b
	}
	av = V
	goto K
ax:
	m.StepsLeft = b - 1
	bp = Fn6028(m, c, n)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		g = w
		h = n
		i = c
		j = f
		k = 3
		goto a
	}
	V = bp
	goto ay
L:
	W = 2
	if c == 0 {
		r = W
		u = n
		goto b
	}
	if c&2 != 0 {
		r = W
		u = n
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt&31 != 10 {
		r = W
		u = n
		goto b
	}
	aw = 1
	E = n<<(uint(aw)%32) | aw
	goto M
N:
	m.StepsLeft = b - 1
	bv = Fn6027(m, c, E)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		g = E
		h = n
		i = c
		j = f
		k = 4
		goto a
	}
	ax = bv
	goto O
P:
	m.G0 = p + 32
	m.StepsLeft = b
	return r
R:
	bz = *(*int32)(unsafe.Add(a, _consts[84]))
	F = bz
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16844902, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		g = F
		h = X
		i = c
		j = f
		k = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	az = 1
	m.StepsLeft = b - 1
	Fn8601(m, G, 0, az)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == az {
		g = G
		h = Y
		i = c
		j = f
		k = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bH = *(*int32)(unsafe.Add(a, _consts[53]))
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	I = bI
	x = bH
	goto ab
ac:
	J = 0
	bK = m.G1
	if bK == 2 {
		goto az
	}
	t = I
	aA = J
	aB = J
	aC = J
aA:
	bT = m.G1
	if bT == 2 {
		goto aB
	}
	aD = J
aC:
	b0 = m.G1
	if b0 == 0 {
		goto aD
	}
	aa = t
	L = aA
	ab = aB
	ac = aC
aE:
	b4 = m.G1
	aF = 0
	if base.B2i32(b4 == aF)|base.B2i32(aD == aF) != 0 {
		goto aF
	}
	N = L
aG:
	b7 = m.G1
	if b7 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cj = m.G1
	if cj == 1 {
		g = I
		h = s
		i = x
		j = f
		k = 7
		goto a
	}
	P = aH
	goto ad
az:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(K)+12))
	t = bP
	aA = bQ
	aB = bS
	aC = bR
	goto aA
aI:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aa
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ab
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	aH = 0
	goto f
aB:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aD = bZ
	goto aC
aD:
	b1 = m.G0
	Z = b1 - 16
	m.G0 = Z
	if t == 0 {
		goto g
	}
	if t&3 != 0 {
		goto g
	}
	y = t + 4
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	b3 = Fn6056(m, b2)
	a = m.M
	b = m.StepsLeft
	aa = 0
	L = b3
	ab = Z + 15
	ac = Z
	goto aE
g:
	switch t {
	case 0:
		y = 18725124
		goto c
	default:
	case 2:
		goto aJ
	case 6:
		goto aK
	}
	if t&1 != 0 {
		goto aL
	}
	aE = 18726620
aM:
	y = aE
	goto c
aK:
	y = 18725120
	goto c
aJ:
	y = 18725116
	goto c
aL:
	aE = 18725052
	goto aM
aF:
	m.StepsLeft = b - 1
	b5 = Fn8430(m, L, ab, 4644)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto aI
	}
	N = b5
	goto aG
aH:
	if N == 2 {
		ad = aa
		goto h
	}
	aG = N + 16
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if b8&32 == 0 {
		ad = aG
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	ad = b9
h:
	m.G0 = ac + 16
	aH = ad
	goto f
ae:
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3993(m, x, 16963854, p)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		g = P
		h = s
		i = x
		j = f
		k = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	cp = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = cp
	goto al
am:
	m.StepsLeft = b - 1
	Fn3993(m, Q, 16782511, 0)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		g = Q
		h = ae
		i = af
		j = f
		k = 9
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ag
	cu = *(*int32)(unsafe.Add(a, _consts[8]))
	ah = cu
	ai = p + 16
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3993(m, ah, 16894088, ai)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		g = ah
		h = ai
		i = aK
		j = f
		k = 10
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bg, bh, bi, bj, bk, r, bl, bm, bn, bo, bp, bq, o, c, s int32
	var av, A, aa, br, bs, bt, bu, bv, bw, bx, d, by, H, bz, aw, bA int32
	var t, g, bB, bC, ax, ay, bD, bE, bF, bG, bH, az, bI, bJ, I, aA int32
	var bK, bL, bM, bN, bO, bP, bQ, aB, bR, bS, ab, bT, aC, bU, bV, aD int32
	var bW, bX, bY, bZ, b0, b1, b2, aE, b3, b4, b5, aF, b6, ac, b7, J int32
	var b8, b9, u, ca, cb, aG, cc, e, cd, v, ce, cf, cg, ch, ci, B int32
	var cj, ck, cl, cm, cn, aH, aI, aJ, ad, K, co, cp, cq, cr, cs, ct int32
	var cu, L, cv, cw, aK, cx, cy, C, N, O, cz, aL, cA, aM, cB, cC int32
	var ae, cD, P, cE, aN, Q, cF, cG, aO, cH, D, cI, aP, aQ, af, ag int32
	var cJ, cK, cL, aR, cM, aS, cN, ah, ai, aj, ak, cO, cP, cQ, cR, cS int32
	var cT, E, cU, cV, cW, aT, cX, f, cY, cZ, c0, c1, R, c2, al, c3 int32
	var c4, c5, aU, S, c6, c7, c8, aV, c9, aW, da, am, db, dc, dd, p int32
	var de, T, df, U, dg, dh, di, aX, dj, aY, dk, dl, V, dm, dn, do int32
	var aZ, dp, w, an, ao, ap, aq, dq, a0, dr, ds, dt, du, dv, a1, dw int32
	var dx, W, a2, dy, dz, dA, dB, dC, dD, dE, a3, dF, dG, ar, dH, a4 int32
	var dI, dJ, a5, dK, dL, dM, dN, dO, dP, dQ, a6, dR, dS, dT, a7, dU int32
	var as, dV, dW, a8, a9, ba, bb, x, X, F, y, bc, dX, dY, Y, dZ int32
	var d0, d1, q, d2, at, d3, d4, d5, bd, Z, d6, d7, d8, be, d9, bf int32
	var au, ea, h, i, j, k, l, n, eb, ec, ed, ee, ef, eg, z, eh int32
	var ei, ej int32
	G = 0
	bg = m.G1
	if bg == 2 {
		goto g
	}
	o = l0
	c = l1
	s = l2
	av = G
	A = G
	aa = G
h:
	br = m.G1
	if br == 2 {
		goto i
	}
	d = G
j:
	by = m.G1
	if by != 0 {
		goto k
	}
	H = base.B2i32(o != 2)
l:
	bz = m.G1
	if bz == 0 {
		goto m
	}
	t = H
	g = aa
n:
	bB = m.G1
	if bB == 0 {
		goto o
	}
p:
	bC = m.G1
	ax = 0
	if base.B2i32(bC == ax)|base.B2i32(d == ax) != 0 {
		goto q
	}
	ac = A
r:
	b7 = m.G1
	if b7 == 0 {
		a9 = o
		ba = c
		bb = t
		x = ac
		X = g
		goto s
	}
	J = ac
t:
	b8 = m.G1
	if b8 == 0 {
		goto u
	}
	u = o
v:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	e = t
x:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
	f = J
z:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
B:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	R = u
D:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
F:
	c4 = m.G1
	if c4 == 0 {
		goto G
	}
	S = R
H:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(d == 5) != 0 {
		goto I
	}
	aV = S
J:
	c9 = m.G1
	if c9 == 0 {
		goto K
	}
	am = aV
L:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(d == 6) != 0 {
		goto M
	}
	p = c
N:
	de = m.G1
	if de != 0 {
		goto O
	}
	T = base.B2i32(p&1 == 0)
P:
	df = m.G1
	if df == 0 {
		goto Q
	}
	U = T
R:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(d == 7) != 0 {
		goto S
	}
	aX = U
T:
	dj = m.G1
	if dj == 0 {
		goto U
	}
	aY = aX
V:
	dk = m.G1
	if dk == 0 {
		goto W
	}
	V = aY
X:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(d == 8) != 0 {
		goto Y
	}
	aZ = V
Z:
	dp = m.G1
	if dp == 0 {
		goto aa
	}
	w = aZ
	an = p
	ao = e
	ap = f
	aq = g
ab:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(d == 9) != 0 {
		goto ac
	}
	as = ap
ad:
	dV = m.G1
	if dV == 0 {
		goto ae
	}
	a8 = ao
af:
	a9 = w
	ba = an
	bb = a8
	x = as
	X = aq
s:
	F = a9
	y = ba
	bc = bb
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = m.G1
	if dX == 0 {
		goto ah
	}
	Y = bc
ai:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 10) != 0 {
		goto aj
	}
	q = Y
ak:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(d == 11) != 0 {
		goto al
	}
am:
	d4 = m.G1
	if d4 == 0 {
		goto an
	}
	Z = q
ao:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 12) != 0 {
		goto ap
	}
	be = Z
aq:
	d9 = m.G1
	if d9 == 0 {
		goto ar
	}
as:
	au = x
c:
	ea = m.G1
	if ea == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	o = bl
	c = bq
	s = bm
	av = bn
	A = bo
	aa = bp
	goto h
a:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = n
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = l
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 24
	m.StepsLeft = b
	return 0
i:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	d = bx
	goto j
k:
	H = av
	goto l
m:
	if H != 0 {
		w = o
		an = c
		ao = H
		ap = A
		aq = aa
		goto ab
	}
	aw = c + 4
	bA = *(*int32)(unsafe.Add(a, uint32(aw)))
	t = bA
	g = aw
	goto n
o:
	switch t {
	case 0, 6:
		J = A
		goto t
	default:
	}
	goto p
q:
	ay = 0
	bD = m.G1
	if bD == 2 {
		goto au
	}
	I = o
	aA = ay
av:
	bK = m.G1
	if bK == 2 {
		goto aw
	}
	aB = ay
ax:
	bR = m.G1
	if bR == 0 {
		goto ay
	}
	ab = aA
az:
	bT = m.G1
	aC = 0
	if base.B2i32(bT == aC)|base.B2i32(aB == aC) != 0 {
		goto aA
	}
	aD = I
aB:
	bW = m.G1
	if bW == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b6 = m.G1
	if b6 == 1 {
		h = o
		i = c
		j = t
		k = A
		l = g
		n = 0
		goto a
	}
	ac = aF
	goto r
au:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 8
	bH = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(az)))
	bJ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	I = bI
	aA = bJ
	goto av
aD:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = I
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ab
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	aF = 0
	goto d
aw:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aB = bQ
	goto ax
ay:
	bS = *(*int32)(unsafe.Add(a, _consts[67]))
	ab = bS
	goto az
aA:
	m.StepsLeft = b - 1
	bU = Fn3063(m, ab, I)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto aD
	}
	aD = bU
	goto aB
aC:
	aF = aD
	goto d
u:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	u = b9
	goto v
w:
	m.StepsLeft = b - 1
	cb = Fn6090(m, s, u)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cc = m.G1
	if cc == aG {
		h = u
		i = c
		j = t
		k = J
		l = g
		n = aG
		goto a
	}
	e = cb
	goto x
y:
	v = 0
	ce = m.G1
	if ce == 2 {
		goto aE
	}
	aH = v
	aI = v
	aJ = v
	ad = v
	K = v
aF:
	co = m.G1
	if co == 2 {
		goto aG
	}
	L = v
aH:
	cv = m.G1
	if cv == 0 {
		goto aI
	}
	C = aH
	N = aI
	O = aJ
aJ:
	cz = m.G1
	if N != 0 {
		goto aK
	}
	aL = 1
aL:
	if aL != 0 {
		goto aM
	}
	P = C
aN:
	cE = m.G1
	if cE == 0 {
		goto aO
	}
	Q = N
aP:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(L == 1) != 0 {
		goto aQ
	}
	D = P
aR:
	cI = m.G1
	if cI == 0 {
		goto aS
	}
	af = Q
	ag = K
aT:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(L == 2) != 0 {
		goto aU
	}
	aR = ad
aV:
	cM = m.G1
	if cM == 0 {
		goto aW
	}
aX:
	aS = D
aY:
	cN = m.G1
	if cN == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cX = m.G1
	if cX == 1 {
		h = u
		i = c
		j = e
		k = J
		l = g
		n = 2
		goto a
	}
	f = aT
	goto z
aE:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 20
	ci = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(B)))
	ck = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aH = cj
	aI = ck
	aJ = cl
	ad = cn
	K = cm
	goto aF
b:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = ak
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ah
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ad
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
	aT = 0
	goto e
aG:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	L = cu
	goto aH
aI:
	cw = m.G0
	aK = cw - 16
	m.G0 = aK
	cx = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	cy = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	C = cx
	N = base.B2i32(cy == 0)
	O = aK
	goto aJ
aK:
	aL = cz
	goto aL
aM:
	cA = m.G1
	aM = 0
	if base.B2i32(cA == aM)|base.B2i32(L == aM) != 0 {
		goto a0
	}
	ae = C
a1:
	cD = m.G1
	if cD == 0 {
		aS = ae
		goto aY
	}
	P = ae
	goto aN
a0:
	m.StepsLeft = b - 1
	cB = Fn4463(m, C, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		ah = C
		ai = N
		aj = K
		ak = 0
		goto b
	}
	ae = cB
	goto a1
aO:
	aN = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aN
	Q = aN
	goto aP
aQ:
	m.StepsLeft = b - 1
	cG = Fn4462(m, Q, P, 7, 24)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cH = m.G1
	if cH == aO {
		ah = P
		ai = Q
		aj = K
		ak = aO
		goto b
	}
	D = cG
	goto aR
aS:
	aP = D + 20
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = D + 12
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 0
	af = aP
	ag = aQ
	goto aT
aU:
	m.StepsLeft = b - 1
	cK = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		ah = D
		ai = af
		aj = ag
		ak = 2
		goto b
	}
	aR = cK
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = aR
	goto aX
aZ:
	m.G0 = O + 16
	aT = aS
	goto e
A:
	m.StepsLeft = b - 1
	Fn4007(m, 16897441, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		h = u
		i = c
		j = e
		k = f
		l = g
		n = 3
		goto a
	}
	goto B
C:
	c1 = *(*int32)(unsafe.Add(a, uint32(g)))
	R = base.B2i32(c1&-3 != 0)
	goto D
E:
	al = 1
	m.StepsLeft = b - 1
	Fn8722(m, s, e, al, R, al)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == al {
		h = R
		i = c
		j = e
		k = f
		l = g
		n = 4
		goto a
	}
	goto F
G:
	if e&1 != 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	c5 = Fn7945(m, e)
	a = m.M
	b = m.StepsLeft
	aU = c5
a3:
	S = aU
	goto H
a2:
	aU = e<<8 | 14
	goto a3
I:
	m.StepsLeft = b - 1
	c7 = Fn3077(m, f, S)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		h = S
		i = c
		j = e
		k = f
		l = g
		n = 5
		goto a
	}
	aV = c7
	goto J
K:
	aW = *(*int32)(unsafe.Add(a, uint32(c+4)))
	da = base.B2i32(aW != 6)
	if aW != 6 {
		au = f
		goto c
	}
	am = da
	goto L
M:
	m.StepsLeft = b - 1
	dc = Fn7929(m, e)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		h = am
		i = c
		j = e
		k = f
		l = g
		n = 6
		goto a
	}
	p = dc
	goto N
O:
	T = am
	goto P
Q:
	if T != 0 {
		aY = T
		goto V
	}
	U = p<<8 | 14
	goto R
S:
	m.StepsLeft = b - 1
	dh = Fn3077(m, f, U)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		h = U
		i = p
		j = e
		k = f
		l = g
		n = 7
		goto a
	}
	aX = dh
	goto T
U:
	m.StepsLeft = b
	return f
W:
	m.StepsLeft = b - 1
	dl = Fn7945(m, p)
	a = m.M
	b = m.StepsLeft
	V = dl
	goto X
Y:
	m.StepsLeft = b - 1
	dn = Fn3077(m, f, V)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		h = V
		i = p
		j = e
		k = f
		l = g
		n = 8
		goto a
	}
	aZ = dn
	goto Z
aa:
	m.StepsLeft = b
	return f
ac:
	a0 = 0
	dr = m.G1
	if dr == 2 {
		goto a4
	}
	W = w
	a2 = a0
a5:
	dy = m.G1
	if dy == 2 {
		goto a6
	}
	a3 = a0
a7:
	dF = m.G1
	if dF == 0 {
		goto a8
	}
	ar = a2
a9:
	dH = m.G1
	a4 = 0
	if base.B2i32(dH == a4)|base.B2i32(a3 == a4) != 0 {
		goto ba
	}
	a5 = W
bb:
	dK = m.G1
	if dK == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dU = m.G1
	if dU == 1 {
		h = w
		i = an
		j = ao
		k = ap
		l = aq
		n = 9
		goto a
	}
	as = a7
	goto ad
a4:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 8
	dv = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(a1)))
	dx = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	W = dw
	a2 = dx
	goto a5
bd:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = W
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = ar
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 8
	a7 = 0
	goto f
a6:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	a3 = dE
	goto a7
a8:
	dG = *(*int32)(unsafe.Add(a, _consts[67]))
	ar = dG
	goto a9
ba:
	m.StepsLeft = b - 1
	dI = Fn3063(m, ar, W)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto bd
	}
	a5 = dI
	goto bb
bc:
	a7 = a5
	goto f
ae:
	dW = base.B2i32(w <= 0)
	if w <= 0 {
		au = as
		goto c
	}
	a8 = dW
	goto af
ah:
	dY = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = dY
	goto ai
aj:
	m.StepsLeft = b - 1
	d0 = Fn6090(m, s, Y)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		h = F
		i = y
		j = Y
		k = x
		l = X
		n = 10
		goto a
	}
	q = d0
	goto ak
al:
	at = 1
	m.StepsLeft = b - 1
	Fn8722(m, s, q, at, 0, at)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == at {
		h = F
		i = y
		j = q
		k = x
		l = X
		n = 11
		goto a
	}
	goto am
an:
	if q&1 != 0 {
		goto be
	}
	m.StepsLeft = b - 1
	d5 = Fn7945(m, q)
	a = m.M
	b = m.StepsLeft
	bd = d5
bf:
	Z = bd
	goto ao
be:
	bd = q<<8 | 14
	goto bf
ap:
	m.StepsLeft = b - 1
	d7 = Fn3077(m, x, Z)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		h = F
		i = y
		j = Z
		k = x
		l = X
		n = 12
		goto a
	}
	be = d7
	goto aq
ar:
	bf = F - 1
	if bf != 0 {
		F = bf
		y = y + 4
		bc = be
		goto ag
	}
	goto as
at:
	m.StepsLeft = b
	return au
}
func Fn6318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, ar, as, at, au, av, r, aw, ax, ay, az, aA, h, x, i, y int32
	var s, aB, aC, aD, aE, aF, aG, aH, j, aI, aJ, z, aK, X, A, aL int32
	var aM, aN, aO, aP, B, aQ, aR, aS, aT, C, N, O, Y, aU, aV, aW int32
	var aX, aY, aZ, a0, Z, a1, a2, a3, P, Q, a4, aa, a5, a6, ab, a7 int32
	var a8, a9, ba, bb, bc, bd, D, be, bf, bg, ac, bh, t, bi, bj, E int32
	var bk, bl, ad, bm, c, bn, ae, af, ag, bo, ah, bp, F, R, S, bq int32
	var br, bs, T, bt, u, e, f, ai, U, bu, bv, G, bw, bx, by, bz int32
	var bA, bB, bC, V, bD, v, bE, aj, bF, H, I, bG, bH, bI, d, bJ int32
	var W, ak, al, bK, bL, bM, J, K, bN, bO, bP, g, bQ, am, an, bR int32
	var bS, k, l, n, o, p, q, bT, bU, bV, bW, bX, bY, w, bZ, b0 int32
	var b1 int32
	var ao, b2, b3, b4, b5, ap, b6, b7, aq, b8, b9 int64
	L = 0
	ar = m.G1
	if ar == 2 {
		goto c
	}
	h = l0
	x = l1
	i = l2
	y = L
	s = L
d:
	aB = m.G1
	if aB == 2 {
		goto e
	}
	j = L
f:
	aI = m.G1
	if aI == 0 {
		goto g
	}
	z = x
h:
	aK = m.G1
	X = 0
	if base.B2i32(aK == X)|base.B2i32(j == X) != 0 {
		goto i
	}
	t = y
j:
	bi = m.G1
	if bi == 0 {
		goto k
	}
	E = z
l:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
	c = E
n:
	bn = m.G1
	if bn == 0 {
		goto o
	}
	F = h
	R = i
	S = s
p:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 2) != 0 {
		goto q
	}
	T = R
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
	u = F
	e = c
	f = T
	ai = t
	U = S
t:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	G = ai
v:
	bw = m.G1
	if bw == 0 {
		goto w
	}
x:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
	V = u
z:
	bD = m.G1
	if bD == 0 {
		goto A
	}
	v = V
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
	H = G
	I = U
D:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 4) != 0 {
		goto E
	}
	d = H
F:
	bJ = m.G1
	if bJ == 0 {
		goto G
	}
	J = v
	K = e
H:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(j == 5) != 0 {
		goto I
	}
	g = K
J:
	bQ = m.G1
	if bQ == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+12))
	az = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = aw
	x = aA
	i = ax
	y = ay
	s = az
	goto d
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = q
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = p
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 20
	m.StepsLeft = b
	return 0
e:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	j = aH
	goto f
g:
	if x != 0 {
		u = h
		e = x
		f = i
		ai = y
		U = s
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h+156)))
	z = aJ
	goto h
i:
	A = 0
	aL = m.G1
	if aL == 2 {
		goto L
	}
	C = A
	N = A
	O = z
	Y = A
M:
	aU = m.G1
	if aU == 2 {
		goto N
	}
	Z = A
O:
	a1 = m.G1
	if a1 == 0 {
		goto P
	}
	P = O
	Q = Y
Q:
	a4 = m.G1
	aa = 0
	if base.B2i32(a4 == aa)|base.B2i32(Z == aa) != 0 {
		goto R
	}
	ab = C
S:
	a7 = m.G1
	if a7 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bh = m.G1
	if bh == 1 {
		k = h
		l = z
		n = i
		o = y
		p = s
		q = 0
		goto a
	}
	t = ac
	goto j
L:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	aR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = aQ
	N = aR
	O = aS
	Y = aT
	goto M
U:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Q
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	ac = 0
	goto b
N:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Z = a0
	goto O
P:
	a2 = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	a3 = Fn3564(m, O)
	a = m.M
	b = m.StepsLeft
	P = a3
	Q = a2
	goto Q
R:
	m.StepsLeft = b - 1
	a5 = Fn7552(m, Q, C, N, P)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto U
	}
	ab = a5
	goto S
T:
	ac = ab
	goto b
k:
	bj = *(*int32)(unsafe.Add(a, uint32(h+204)))
	E = bj
	goto l
m:
	m.StepsLeft = b - 1
	bl = Fn5868(m, E, 101, 28)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bm = m.G1
	if bm == ad {
		k = h
		l = E
		n = i
		o = t
		p = s
		q = ad
		goto a
	}
	c = bl
	goto n
o:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = ao
	*(*int64)(unsafe.Add(a, uint32(c+12))) = ao
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 25856
	b2 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = b3
	ae = h + 208
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = af
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = bo << 15
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah | bp&32767
	F = c + 24
	R = ah
	S = ag
	goto p
q:
	m.StepsLeft = b - 1
	br = Fn6202(m, c, t)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		k = F
		l = c
		n = R
		o = t
		p = S
		q = 2
		goto a
	}
	T = br
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(F))) = T
	m.StepsLeft = b
	return c
u:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	G = int32(uint32(bv)>>8)&127 - 63
	goto v
w:
	switch G {
	case 0:
	case 1:
		goto V
	default:
		v = u
		goto B
	}
	goto x
V:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bx&-32513 | 26112
	b4 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e+12))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e+4))) = b5
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = by&32767 | bz<<15
	m.StepsLeft = b
	return e
y:
	m.StepsLeft = b - 1
	bB = Fn6347(m, u, e, f)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		k = u
		l = e
		n = f
		o = G
		p = U
		q = 3
		goto a
	}
	V = bB
	goto z
A:
	m.StepsLeft = b
	return V
C:
	aj = v + 204
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	H = bF
	I = aj
	goto D
E:
	m.StepsLeft = b - 1
	bH = Fn5868(m, H, 43, 36)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		k = v
		l = e
		n = f
		o = H
		p = I
		q = 4
		goto a
	}
	d = bH
	goto F
G:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = ap
	*(*int64)(unsafe.Add(a, uint32(d+12))) = ap
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	b6 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d+12))) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d+4))) = b7
	W = v + 208
	ak = *(*int32)(unsafe.Add(a, uint32(W)))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = ak + al
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d+28))) = al
	*(*int32)(unsafe.Add(a, uint32(d+24))) = e
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = ak
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bL&32767 | bK<<15
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	J = W
	K = bM
	goto H
I:
	m.StepsLeft = b - 1
	bO = Fn5868(m, K, 102, 36)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		k = J
		l = K
		n = f
		o = d
		p = I
		q = 5
		goto a
	}
	g = bO
	goto J
K:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = aq
	*(*int64)(unsafe.Add(a, uint32(g+12))) = aq
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 26112
	b8 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g+12))) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g+4))) = b9
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = am + an
	*(*int32)(unsafe.Add(a, uint32(g+32))) = d
	*(*int32)(unsafe.Add(a, uint32(g+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+20))) = am
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bR&32767 | bS<<15
	*(*int32)(unsafe.Add(a, uint32(g+28))) = an
	m.StepsLeft = b
	return g
}
func Fn6344(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bl, bm, bn, bo, bp, f, bq, br, bs, bt, bu, bv, g, Q, ay int32
	var R, C, az, bw, bx, by, bz, bA, bB, bC, h, bD, bE, aA, bF, D int32
	var e, bG, E, bH, aB, F, bI, bJ, bK, bL, bM, p, bN, bO, bP, bQ int32
	var bR, S, G, aC, T, aD, bS, bT, bU, bV, bW, bX, bY, U, bZ, aE int32
	var V, W, X, b0, aF, b1, b2, i, b3, aG, b4, b5, aH, Y, b6, aI int32
	var b7, b8, aJ, aK, aL, b9, ca, cb, cc, cd, ce, q, cf, cg, ch, aM int32
	var ci, d, cj, aN, Z, H, ck, aO, j, k, aP, cl, cm, r, aQ, cn int32
	var co, aR, cp, aS, aT, cq, aU, aa, cr, aV, cs, ct, cu, cv, cw, I int32
	var cx, cy, cz, cA, ab, ac, s, aW, cB, cC, cD, cE, cF, cG, cH, aX int32
	var cI, cJ, ad, ae, cK, aY, cL, cM, aZ, cN, cO, cP, cQ, cR, cS, cT int32
	var J, cU, cV, cW, a0, cX, af, cY, a1, ag, a2, a3, ah, ai, aj, cZ int32
	var c0, c1, a4, c2, c3, ak, c4, c5, c6, c7, c8, c9, t, da, db, dc int32
	var dd, de, l, u, a5, n, a6, df, dg, dh, di, dj, dk, dl, al, dm int32
	var dn, am, an, K, a7, v, do, dp, L, dq, a8, a9, dr, ds, ba, ao int32
	var ap, dt, aq, du, dv, dw, ar, dx, as, dy, dz, dA, dB, dC, N, dD int32
	var dE, dF, dG, at, au, bb, bc, dH, dI, dJ, dK, dL, dM, dN, bd, dO int32
	var dP, O, dQ, av, aw, ax, dR, be, bf, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, P, d1, d2, d3, bg, d4, d5, bh, bi, bj, bk, d6, d7, d8 int32
	var d9, ea, eb, w, ec, ed, ee, ef, eg, x, y, z, A, B, eh, ei int32
	var ej, ek, el, em, o, en, eo, ep int32
	var eq int64
	_ = dS
	c = 0
	bl = m.G1
	if bl == 2 {
		goto k
	}
	g = l0
	Q = l1
	ay = c
	R = c
	C = c
	az = c
l:
	bw = m.G1
	if bw == 2 {
		goto m
	}
	h = c
n:
	bD = m.G1
	if bD == 0 {
		goto o
	}
	D = ay
	e = az
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	E = Q
r:
	bH = m.G1
	aB = 0
	if base.B2i32(bH == aB)|base.B2i32(h == aB) != 0 {
		goto s
	}
	d = D
t:
	cj = m.G1
	if cj == 0 {
		goto u
	}
	Z = E
	H = R
v:
	ck = m.G1
	if ck == 0 {
		goto w
	}
	aO = H
x:
	j = Z
	k = aO
	aP = C
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = m.G1
	cm = m.G1
	if cm != 0 {
		goto z
	}
	r = base.B2i32(k <= 0)
A:
	if r != 0 {
		goto B
	}
	aQ = 1
C:
	if aQ != 0 {
		goto D
	}
	aT = r
E:
	cq = m.G1
	if cq == 0 {
		goto F
	}
	aa = aT
G:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
	af = aa
I:
	cY = m.G1
	if cY == 0 {
		goto J
	}
	a2 = j
	a3 = k
K:
	ah = a2
	ai = a3
	aj = af
L:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	a4 = ah
N:
	c2 = m.G1
	if c2 == 0 {
		goto O
	}
	ak = a4
P:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
c:
	eg = m.G1
	if eg == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
k:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 24
	bp = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = bq
	Q = bv
	ay = br
	R = bs
	C = bu
	az = bt
	goto l
a:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = B
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = A
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 24
	m.StepsLeft = b
	return
m:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	h = bC
	goto n
o:
	bE = m.G0
	aA = bE - 32
	m.G0 = aA
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(g+241))))
	D = base.B2i32(bF&1 == 0)
	e = aA
	goto p
q:
	if D != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Q
	E = e + 16
	goto r
s:
	F = 0
	bI = m.G1
	if bI == 2 {
		goto T
	}
	S = 16913358
	G = E
	aC = F
	T = F
	aD = F
U:
	bS = m.G1
	if bS == 2 {
		goto V
	}
	U = F
W:
	bZ = m.G1
	if bZ == 0 {
		goto X
	}
	W = aC
	X = aD
Y:
	b0 = m.G1
	aF = 0
	if base.B2i32(b0 == aF)|base.B2i32(U == aF) != 0 {
		goto Z
	}
	i = W
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	Y = T
ac:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(U == 1) != 0 {
		goto ad
	}
ae:
	b8 = m.G1
	if b8 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ci = m.G1
	if ci == 1 {
		x = E
		y = D
		z = R
		A = C
		B = 0
		goto a
	}
	d = aM
	goto t
T:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 20
	bM = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(p)))
	bO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	S = bN
	G = bR
	aC = bO
	T = bP
	aD = bQ
	goto U
e:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aL
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = X
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 20
	aM = 0
	goto d
V:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	U = bY
	goto W
X:
	aE = m.G0
	V = aE - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = G
	W = aE
	X = V
	goto Y
Z:
	m.StepsLeft = b - 1
	b1 = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		aJ = W
		aK = T
		aL = 0
		goto e
	}
	i = b1
	goto aa
ab:
	aG = i + 16
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if b4&32 != 0 {
		goto ag
	}
	aH = aG
ah:
	Y = aH
	goto ac
ag:
	b5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = b5
	goto ah
ad:
	m.StepsLeft = b - 1
	Fn7445(m, i, Y, S, G)
	a = m.M
	b = m.StepsLeft
	aI = 1
	b7 = m.G1
	if b7 == aI {
		aJ = i
		aK = Y
		aL = aI
		goto e
	}
	goto ae
af:
	m.G0 = X + 16
	aM = i
	goto d
u:
	aN = *(*int32)(unsafe.Add(a, uint32(g+268)))
	Z = aN
	H = base.B2i32(aN == 0)
	goto v
w:
	if H != 0 {
		ah = Z
		ai = H
		aj = C
		goto L
	}
	aO = 0
	goto x
z:
	r = aP
	goto A
B:
	aQ = cl
	goto C
D:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 1) != 0 {
		goto ai
	}
	aS = r
aj:
	aT = aS
	goto E
ai:
	m.StepsLeft = b - 1
	co = Fn7565(m, d, 16994187, 2)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cp = m.G1
	if cp == aR {
		x = j
		y = d
		z = k
		A = r
		B = aR
		goto a
	}
	aS = co
	goto aj
F:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	eq = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(e))) = eq
	aa = aU
	goto G
H:
	aV = 0
	cs = m.G1
	if cs == 2 {
		goto ak
	}
	ab = d
	ac = 16913189
	s = e
	aW = aV
al:
	cB = m.G1
	if cB == 2 {
		goto am
	}
	aX = aV
an:
	cI = m.G1
	if cI == 0 {
		goto ao
	}
	ae = aW
ap:
	cK = m.G1
	aY = 0
	if base.B2i32(cK == aY)|base.B2i32(aX == aY) != 0 {
		goto aq
	}
	aZ = s
ar:
	cN = m.G1
	if cN == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cX = m.G1
	if cX == 1 {
		x = j
		y = d
		z = k
		A = aa
		B = 2
		goto a
	}
	af = a0
	goto I
ak:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 16
	cw = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	cy = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ab = cx
	ac = cy
	s = cz
	aW = cA
	goto al
at:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ab
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ae
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	a0 = 0
	goto f
am:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aX = cH
	goto an
ao:
	cJ = m.G0
	ad = cJ - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = s
	ae = ad
	goto ap
aq:
	m.StepsLeft = b - 1
	cL = Fn7440(m, ab, ac, s)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto at
	}
	aZ = cL
	goto ar
as:
	m.G0 = ae + 16
	a0 = aZ
	goto f
J:
	a1 = k + 1
	ag = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ag != 0 {
		j = ag
		k = a1
		aP = af
		goto y
	}
	a2 = ag
	a3 = a1
	goto K
M:
	m.StepsLeft = b - 1
	c0 = Fn7565(m, d, 17008312, 2)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		x = ah
		y = d
		z = ai
		A = aj
		B = 3
		goto a
	}
	a4 = c0
	goto N
O:
	c3 = *(*int32)(unsafe.Add(a, uint32(g+180)))
	ak = c3
	goto P
Q:
	c5 = m.G1
	if c5 == 2 {
		goto au
	}
	l = ak
	u = d
	a5 = c
	n = g
	a6 = c
av:
	df = m.G1
	if df == 2 {
		goto aw
	}
	al = c
ax:
	dm = m.G1
	if dm == 0 {
		goto ay
	}
	K = a5
	a7 = c
	v = a6
az:
	do = m.G1
	if do == 0 {
		goto aA
	}
	L = v
aB:
	dq = m.G1
	a8 = 0
	if base.B2i32(dq == a8)|base.B2i32(al == a8) != 0 {
		goto aC
	}
	ba = l
aD:
	ao = ba
	ap = L
g:
	dt = m.G1
	if dt != 0 {
		goto aE
	}
	aq = base.B2i32(u == 2)
aF:
	du = m.G1
	if du == 0 {
		goto aG
	}
	ar = n
aH:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(al == 1) != 0 {
		goto aI
	}
b:
	d5 = m.G1
	if d5 == 0 {
		goto aJ
	}
h:
	ef = m.G1
	if ef == 1 {
		x = ak
		y = d
		z = ai
		A = aj
		B = 4
		goto a
	}
	goto c
au:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 20
	c9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(t)))
	db = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(t)+12))
	de = *(*int32)(unsafe.Add(a, uint32(t)+16))
	l = db
	u = dc
	a5 = de
	n = da
	a6 = dd
	goto av
i:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = bk
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bi
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = K
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	goto h
aw:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	al = dl
	goto ax
ay:
	dn = m.G0
	am = dn - 16
	m.G0 = am
	an = *(*int32)(unsafe.Add(a, uint32(n+176)))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = an
	K = am
	a7 = base.B2i32(an == 2)
	v = an
	goto az
aA:
	if a7 != 0 {
		ao = l
		ap = v
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if dp == 0 {
		ao = l
		ap = v
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n+176))) = 2
	L = K + 12
	goto aB
aC:
	a9 = 1
	m.StepsLeft = b - 1
	dr = Fn5078(m, a9, L, l)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == a9 {
		bh = l
		bi = n
		bj = L
		bk = 0
		goto i
	}
	ba = dr
	goto aD
aE:
	aq = ao
	goto aF
aG:
	if aq != 0 {
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if dv == 0 {
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(n+180)))
	ar = dw
	goto aH
aI:
	as = 0
	dy = m.G1
	if dy == 2 {
		goto aK
	}
	at = ar
	au = u
	bb = as
	bc = as
aL:
	dH = m.G1
	if dH == 2 {
		goto aM
	}
	bd = as
aN:
	dO = m.G1
	if dO == 0 {
		goto aO
	}
	av = au
	aw = bb
	ax = bc
aP:
	dR = m.G1
	be = 0
	if base.B2i32(dR == be)|base.B2i32(bd == be) != 0 {
		goto aQ
	}
aR:
	dU = m.G1
	if dU == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bg = 1
	d4 = m.G1
	if d4 == bg {
		bh = aq
		bi = ar
		bj = ap
		bk = bg
		goto i
	}
	goto b
aK:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 16
	dC = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(N)))
	dE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(N)+12))
	at = dD
	au = dE
	bb = dG
	bc = dF
	goto aL
aT:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(P))) = at
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aw
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 16
	goto j
aM:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bd = dN
	goto aN
aO:
	dP = m.G0
	O = dP - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = au
	dQ = *(*int32)(unsafe.Add(a, _consts[79]))
	av = dQ
	aw = O + 12
	ax = O
	goto aP
aQ:
	bf = 1
	m.StepsLeft = b - 1
	dS = Fn8712(m, at, av, bf, aw)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == bf {
		goto aT
	}
	goto aR
aS:
	m.G0 = ax + 16
	goto j
aJ:
	m.G0 = K + 16
	goto h
R:
	m.G0 = e + 32
	goto S
}
func Fn6479(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aU, aV, aW, aX, aY, j, aZ, a0, a1, a2, a3, a4, a5, c, e int32
	var aa, ab, E, ac, F, a6, a7, a8, a9, ba, bb, bc, G, bd, ad, H int32
	var d, be, bf, bg, I, ae, af, p, J, ag, bh, K, L, bi, ah, r int32
	var bj, bk, bl, bm, bn, s, bo, bp, bq, br, g, n, q, ai, bs, bt int32
	var bu, bv, bw, bx, by, N, bz, o, bA, bB, aj, ak, al, t, u, bC int32
	var O, am, bD, an, bE, bF, bG, ao, bH, ap, v, w, bI, bJ, P, bK int32
	var aq, bL, bM, ar, as, at, au, bN, bO, bP, bQ, bR, bS, x, bT, bU int32
	var bV, av, bW, aw, bX, ax, bY, bZ, Q, ay, b0, b1, R, S, az, b2 int32
	var h, T, aA, b3, i, b4, b5, y, b6, b7, z, U, V, A, B, C int32
	var W, b8, b9, ca, cb, cc, cd, aB, ce, cf, X, Y, cg, ch, ci, cj int32
	var ck, cl, cm, aC, cn, aD, co, cp, D, Z, cq, aE, cr, cs, aF, ct int32
	var cu, cv, cw, cx, cy, cz, aG, cA, cB, cC, aH, aI, cD, aJ, cE, aK int32
	var cF, cG, cH, cI, aL, aM, f, cJ, aN, aO, aP, aQ, aR, aS, aT, cK int32
	var cL, cM, cN, cO, cP, k, cQ, cR, cS int32
	l = 0
	aU = m.G1
	if aU == 2 {
		goto k
	}
	c = l0
	e = l1
	aa = l
	ab = l
	E = l
	ac = l
	F = l
l:
	a6 = m.G1
	if a6 == 2 {
		goto m
	}
	G = l
n:
	bd = m.G1
	if bd == 0 {
		goto o
	}
	H = aa
	d = ac
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	K = H
	L = ab
r:
	bi = m.G1
	ah = 0
	if base.B2i32(bi == ah)|base.B2i32(G == ah) != 0 {
		goto s
	}
	aw = K
t:
	bX = m.G1
	if bX == 0 {
		goto u
	}
	U = c
	V = e
	A = aw
	B = L
	C = E
	W = F
v:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(G == 1) != 0 {
		goto w
	}
	aJ = C
x:
	cE = m.G1
	if cE == 0 {
		goto y
	}
	aM = d
z:
	f = aM
a:
	cJ = m.G1
	if cJ == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 28
	aY = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = aZ
	e = a5
	aa = a0
	ab = a1
	E = a2
	ac = a3
	F = a4
	goto l
f:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aT
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aS
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 28
	m.StepsLeft = b
	return 0
m:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	G = bc
	goto n
o:
	ad = 0
	H = base.B2i32(e == ad)
	d = ad
	goto p
q:
	if H != 0 {
		f = d
		goto a
	}
	if e&3 != 0 {
		f = d
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if bf&31 != 12 {
		f = d
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e+16)))
	I = bg & -2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 18074624 {
		goto C
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if ae != 0 {
		I = ae
		goto B
	}
	f = d
	goto a
C:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	p = c + 4
b:
	J = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	bh = base.B2i32(J != ag)
	if J != ag {
		f = d
		goto a
	}
	K = bh
	L = J
	goto r
g:
	switch c {
	case 0:
		p = 18725124
		goto b
	default:
	case 2:
		goto D
	case 6:
		goto E
	}
	if c&1 != 0 {
		goto F
	}
	af = 18726620
G:
	p = af
	goto b
E:
	p = 18725120
	goto b
D:
	p = 18725116
	goto b
F:
	af = 18725052
	goto G
s:
	r = 0
	bj = m.G1
	if bj == 2 {
		goto H
	}
	g = c
	n = 18074624
	q = r
	ai = r
I:
	bs = m.G1
	if bs == 2 {
		goto J
	}
	N = r
K:
	bz = m.G1
	if bz != 0 {
		goto L
	}
	o = base.B2i32(g == 0)
M:
	bA = m.G1
	if bA == 0 {
		goto N
	}
	al = r
	t = q
	u = o
O:
	bC = m.G1
	if bC == 0 {
		goto P
	}
Q:
	bD = m.G1
	an = 0
	if base.B2i32(bD == an)|base.B2i32(N == an) != 0 {
		goto R
	}
S:
	bF = m.G1
	if bF == 0 {
		goto T
	}
U:
	bG = m.G1
	if bG == 0 {
		goto V
	}
	v = t
	w = u
c:
	bI = m.G1
	if bI == 0 {
		goto W
	}
	P = n
X:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(N == 1) != 0 {
		goto Y
	}
Z:
	bM = m.G1
	if bM == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bW = m.G1
	if bW == 1 {
		aN = c
		aO = e
		aP = K
		aQ = L
		aR = E
		aS = F
		aT = 0
		goto f
	}
	aw = av
	goto t
H:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 16
	bn = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	br = *(*int32)(unsafe.Add(a, uint32(s)+12))
	g = bo
	n = bp
	q = br
	ai = bq
	goto I
i:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = au
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = as
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	av = 0
	goto h
J:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	N = by
	goto K
L:
	o = ai
	goto M
N:
	if o != 0 {
		v = q
		w = o
		goto c
	}
	if g&3 != 0 {
		v = q
		w = o
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if bB&31 != 12 {
		v = q
		w = o
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ak = aj & -2
	al = ak
	t = aj
	u = ak
	goto O
P:
	O = al
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == O {
		goto U
	}
	am = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if am != 0 {
		O = am
		goto ab
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4019(m, u, n)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		ar = n
		as = t
		at = u
		au = 0
		goto i
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ao = g + 20
	if t&1 != 0 {
		goto ac
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bH
ad:
	av = ap
	goto h
ac:
	ap = ao
	goto ad
W:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	P = bJ
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4020(m, g, P)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bL = m.G1
	if bL == aq {
		ar = P
		as = v
		at = w
		au = aq
		goto i
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ax = c + 20
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bY&1 == 0 {
		goto ae
	}
	Q = ax
af:
	ay = e + 20
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if b0&1 == 0 {
		goto ag
	}
	R = ay
ah:
	S = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	az = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if az == 0 {
		goto ai
	}
	h = az
aj:
	T = *(*int32)(unsafe.Add(a, uint32(R+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if aA == 0 {
		goto ak
	}
	i = aA
al:
	if h == 0 {
		y = h
		goto d
	}
	if h&3 != 0 {
		y = h
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b4&31 != 28 {
		y = h
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	y = b5
d:
	if i == 0 {
		z = i
		goto e
	}
	if i&3 != 0 {
		z = i
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b6&31 != 28 {
		z = i
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	z = b7
e:
	U = z
	V = y
	A = Q
	B = R
	C = S
	W = T
	goto v
ae:
	bZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	Q = bZ
	goto af
ag:
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	R = b1
	goto ah
ai:
	b2 = *(*int32)(unsafe.Add(a, uint32(S+16)))
	h = b2
	goto aj
ak:
	b3 = *(*int32)(unsafe.Add(a, uint32(T+16)))
	i = b3
	goto al
w:
	b9 = m.G1
	if b9 == 2 {
		goto am
	}
	X = C
	Y = W
an:
	cg = m.G1
	if cg == 2 {
		goto ao
	}
	aC = 0
ap:
	cn = m.G1
	if cn == 0 {
		goto aq
	}
	D = X
	Z = Y
ar:
	cq = m.G1
	aE = 0
	if base.B2i32(cq == aE)|base.B2i32(aC == aE) != 0 {
		goto as
	}
	aF = D
at:
	ct = m.G1
	if ct == 0 {
		aH = aF
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aI = 1
	cD = m.G1
	if cD == aI {
		aN = U
		aO = V
		aP = A
		aQ = B
		aR = C
		aS = W
		aT = aI
		goto f
	}
	aJ = aH
	goto x
am:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aB)))
	cf = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	X = ce
	Y = cf
	goto an
au:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = D
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = Z
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	aH = 0
	goto j
ao:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aC = cm
	goto ap
aq:
	aD = 8
	co = *(*int32)(unsafe.Add(a, uint32(Y+aD)))
	cp = *(*int32)(unsafe.Add(a, uint32(X+aD)))
	D = cp
	Z = co
	goto ar
as:
	m.StepsLeft = b - 1
	cr = Fn8703(m, D, Z)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto au
	}
	aF = cr
	goto at
y:
	if aJ == 0 {
		f = d
		goto a
	}
	if U != V {
		f = d
		goto a
	}
	aK = 4
	cF = *(*int32)(unsafe.Add(a, uint32(A+aK)))
	cG = *(*int32)(unsafe.Add(a, uint32(B+aK)))
	if cF != cG {
		f = d
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	cI = *(*int32)(unsafe.Add(a, uint32(B)))
	if cH == cI {
		goto av
	}
	aL = 0
aw:
	aM = aL
	goto z
av:
	aL = 6
	goto aw
A:
	m.StepsLeft = b
	return f
}
func Fn6498(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aQ, aR, aS, aT, aU, s, aV, aW, aX, aY, aZ, a0, a1, e, d int32
	var ax, w, ay, x, y, a2, a3, a4, a5, a6, a7, a8, h, a9, ba, az int32
	var v, f, bb, bc, aA, aB, K, Y, g, bd, z, aC, Z, aa, ab, be int32
	var aD, bf, bg, aE, aF, bh, aG, bi, aH, L, A, B, i, bj, ac, bk int32
	var bl, bm, N, bn, ad, bo, bp, bq, br, bs, C, bt, bu, bv, bw, bx int32
	var ae, af, O, aI, aJ, by, bz, bA, bB, bC, bD, bE, aK, bF, bG, ag int32
	var aL, bH, bI, bJ, ah, ai, bK, aM, bL, bM, aN, bN, bO, bP, bQ, bR int32
	var bS, bT, D, bU, bV, bW, aO, bX, c, bY, aP, bZ, b0, aj, j, P int32
	var b1, ak, al, b2, b3, am, b4, an, E, Q, b5, ao, ap, b6, b7, aq int32
	var b8, ar, F, R, b9, as, at, ca, cb, au, cc, av, G, H, cd, ce int32
	var cf, cg, aw, I, S, ch, ci, cj, ck, J, T, U, V, W, X, cl int32
	var cm, cn, k, l, n, o, p, q, r, co, cp, cq, cr, cs, ct, t int32
	var cu, cv, cw int32
	u = 0
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	e = l0
	d = l1
	ax = u
	w = u
	ay = u
	x = u
	y = u
j:
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	h = u
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	v = ax
	f = ay
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	K = v
	Y = w
	g = y
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	aa = Y
	ab = x
r:
	be = m.G1
	aD = 0
	if base.B2i32(be == aD)|base.B2i32(h == aD) != 0 {
		goto s
	}
t:
	bg = m.G1
	if bg == 0 {
		goto u
	}
	aE = aa
	aF = ab
v:
	bh = m.G1
	if bh == 0 {
		goto w
	}
	L = e
	A = K
	B = aE
	i = aF
x:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
z:
	bl = m.G1
	if bl == 0 {
		goto A
	}
	N = L
B:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	c = B
D:
	bY = m.G1
	if bY == 0 {
		goto E
	}
	j = N
	P = A
F:
	b1 = m.G1
	if b1 == 0 {
		goto G
	}
	al = P
H:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
J:
	am = al
e:
	b4 = m.G1
	if b4 == 0 {
		goto K
	}
	E = d
	Q = am
L:
	b5 = m.G1
	if b5 == 0 {
		goto M
	}
	ap = Q
N:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
P:
	aq = ap
f:
	b8 = m.G1
	if b8 == 0 {
		goto Q
	}
	F = E
	R = aq
R:
	b9 = m.G1
	if b9 == 0 {
		goto S
	}
	at = R
T:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(h == 5) != 0 {
		goto U
	}
V:
	au = at
g:
	cc = m.G1
	if cc == 0 {
		goto W
	}
	G = F
	H = au
X:
	cd = m.G1
	if cd == 0 {
		goto Y
	}
Z:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
b:
	cg = m.G1
	if cg == 0 {
		goto ab
	}
	I = j
	S = G
ac:
	ch = m.G1
	if ch == 0 {
		goto ad
	}
ae:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(h == 7) != 0 {
		goto af
	}
c:
	ck = m.G1
	if ck == 0 {
		goto ag
	}
	J = I
	T = S
	U = H
	V = c
	W = i
	X = g
d:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 8) != 0 {
		goto ah
	}
ai:
	cn = m.G1
	if cn == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = aV
	d = a1
	ax = aW
	w = aX
	ay = aY
	x = aZ
	y = a0
	goto j
a:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = r
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = q
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 28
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
	h = a8
	goto l
m:
	ba = m.G0
	az = ba - 16
	m.G0 = az
	v = base.B2i32(e == 0)
	f = az
	goto n
o:
	if v != 0 {
		J = e
		T = d
		U = v
		V = w
		W = x
		X = y
		goto d
	}
	if e&3 != 0 {
		J = e
		T = d
		U = v
		V = w
		W = x
		X = y
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if bc&31 != 12 {
		J = e
		T = d
		U = v
		V = w
		W = x
		X = y
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aB = aA & -2
	K = aB
	Y = aB
	g = aA
	goto p
q:
	z = Y
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = base.B2i32(z == 18074624)
	if z == 18074624 {
		aE = z
		aF = aC
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if Z != 0 {
		z = Z
		goto ak
	}
	aa = Z
	ab = aC
	goto r
s:
	m.StepsLeft = b - 1
	Fn4019(m, K, 18074624)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		k = e
		l = d
		n = K
		o = aa
		p = ab
		q = g
		r = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aG = e + 20
	if g&1 != 0 {
		goto al
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = bi
am:
	L = aH
	A = f + 4
	B = f + 8
	i = f + 12
	goto x
al:
	aH = aG
	goto am
y:
	ac = 1
	m.StepsLeft = b - 1
	Fn6511(m, L, d, i, B, A, f, ac)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == ac {
		k = L
		l = d
		n = A
		o = B
		p = i
		q = g
		r = ac
		goto a
	}
	goto z
A:
	bm = *(*int32)(unsafe.Add(a, _consts[85]))
	N = bm
	goto B
C:
	ad = 0
	bo = m.G1
	if bo == 2 {
		goto an
	}
	ae = N
	af = 20
	O = 18074624
	aI = ad
	aJ = ad
ao:
	by = m.G1
	if by == 2 {
		goto ap
	}
	aK = ad
aq:
	bF = m.G1
	if bF == 0 {
		goto ar
	}
	ah = aI
	ai = aJ
as:
	bK = m.G1
	aM = 0
	if base.B2i32(bK == aM)|base.B2i32(aK == aM) != 0 {
		goto at
	}
	aN = O
au:
	bN = m.G1
	if bN == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bX = m.G1
	if bX == 1 {
		k = N
		l = d
		n = A
		o = B
		p = i
		q = g
		r = 2
		goto a
	}
	c = aO
	goto D
an:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	bu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ae = bt
	af = bu
	O = bv
	aI = bx
	aJ = bw
	goto ao
aw:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ae
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ah
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 20
	aO = 0
	goto h
ap:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aK = bE
	goto aq
ar:
	bG = m.G0
	ag = bG - 16
	m.G0 = ag
	aL = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aL
	bH = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+328)))
	ah = bJ
	ai = ag
	goto as
at:
	m.StepsLeft = b - 1
	bL = Fn4474(m, ah, ae, af, O)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto aw
	}
	aN = bL
	goto au
av:
	m.G0 = ai + 16
	aO = aN
	goto h
E:
	aP = c + 20
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bZ&1 == 0 {
		goto ax
	}
	aj = aP
ay:
	*(*int32)(unsafe.Add(a, uint32(aj))) = d
	j = aj
	P = base.B2i32(d == 0)
	goto F
ax:
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	aj = b0
	goto ay
G:
	if P != 0 {
		am = P
		goto e
	}
	ak = d & 3
	if ak != 0 {
		am = ak
		goto e
	}
	al = ak
	goto H
I:
	m.StepsLeft = b - 1
	Fn4467(m, c, d)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		k = j
		l = d
		n = al
		o = c
		p = i
		q = g
		r = 3
		goto a
	}
	goto J
K:
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j+4))) = an
	E = an
	Q = base.B2i32(an == 0)
	goto L
M:
	if Q != 0 {
		aq = Q
		goto f
	}
	ao = E & 3
	if ao != 0 {
		aq = ao
		goto f
	}
	ap = ao
	goto N
O:
	m.StepsLeft = b - 1
	Fn4467(m, c, E)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		k = j
		l = E
		n = ap
		o = c
		p = i
		q = g
		r = 4
		goto a
	}
	goto P
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ar
	F = ar
	R = base.B2i32(ar == 0)
	goto R
S:
	if R != 0 {
		au = R
		goto g
	}
	as = F & 3
	if as != 0 {
		au = as
		goto g
	}
	at = as
	goto T
U:
	m.StepsLeft = b - 1
	Fn4467(m, c, F)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		k = j
		l = F
		n = at
		o = c
		p = i
		q = g
		r = 5
		goto a
	}
	goto V
W:
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = av
	G = av
	H = base.B2i32(av == 0)
	goto X
Y:
	if H != 0 {
		goto b
	}
	if G&3 != 0 {
		goto b
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4467(m, c, G)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		k = j
		l = G
		n = H
		o = c
		p = i
		q = g
		r = 6
		goto a
	}
	goto b
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = aw
	I = aw
	S = base.B2i32(aw == 0)
	goto ac
ad:
	if S != 0 {
		goto c
	}
	if I&3 != 0 {
		goto c
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4467(m, c, I)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		k = I
		l = S
		n = H
		o = c
		p = i
		q = g
		r = 7
		goto a
	}
	goto c
ag:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
ah:
	m.StepsLeft = b - 1
	Fn4020(m, J, 16892237)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		k = J
		l = T
		n = U
		o = V
		p = W
		q = X
		r = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, dF, dG, dH, dI, dJ, w, dK, dL, dM, dN, dO, dP, dQ, dR, b7 int32
	var E, aj, F, h, b8, b9, U, dS, dT, dU, dV, dW, dX, dY, i, dZ int32
	var d0, ca, cb, d1, cc, aV, cd, d2, d3, d4, g, V, j, k, d5, ce int32
	var aW, d6, d7, d8, d9, ea, ak, eb, ec, ed, ee, B, al, cf, aX, ef int32
	var eg, eh, ei, ej, ek, el, aY, em, en, am, eo, cg, ep, eq, l, er int32
	var aZ, es, et, ch, eu, ev, ci, ew, cj, ck, cl, ex, ey, ez, eA, eB int32
	var eC, an, eD, eE, eF, a0, eG, W, eH, eI, cm, eJ, c, eK, eL, G int32
	var eM, eN, eO, eP, eQ, H, eR, eS, eT, eU, eV, eW, d, cn, co, ao int32
	var a1, ap, eX, eY, eZ, e0, e1, e2, e3, a2, e4, a3, e5, cp, cq, aq int32
	var a4, e6, a5, a6, a7, cr, e7, X, ar, as, at, au, e8, cs, e9, fa int32
	var a8, fb, a9, ba, bb, bc, bd, fc, fd, ct, fe, cu, av, ff, cv, cw int32
	var cx, cy, cz, cA, fg, fh, fi, fj, fk, fl, I, fm, fn, fo, cB, fp int32
	var cC, fq, cD, be, n, x, fr, cE, fs, cF, y, ft, cG, fu, Y, fv int32
	var fw, fx, fy, fz, Z, fA, fB, fC, fD, fE, aa, J, cH, cI, bf, fF int32
	var fG, fH, fI, fJ, fK, fL, aw, fM, fN, cJ, fO, fP, bg, z, fQ, ax int32
	var fR, cK, fS, fT, ay, fU, fV, az, fW, fX, cL, fY, bh, fZ, f0, f1 int32
	var bi, bj, bk, f2, cM, f3, f4, f5, bl, bm, bn, bo, bp, f6, f7, f8 int32
	var f9, ga, gb, ab, gc, gd, ge, gf, gg, ac, gh, gi, gj, C, gk, gl int32
	var cN, gm, cO, gn, bq, K, gp, L, gq, gr, gs, gt, gu, N, gv, gw int32
	var gx, gy, gz, gA, e, cP, cQ, aA, br, aB, gB, gC, gD, gE, gF, gG int32
	var gH, bs, gI, bt, gJ, cR, cS, aC, bu, gK, bv, bw, bx, cT, gL, ad int32
	var aD, aE, aF, aG, gM, cU, gN, gO, by, gP, bz, bA, bB, bC, bD, gQ int32
	var gR, cV, gS, cW, aH, gT, cX, cY, cZ, c0, c1, c2, gU, gV, gW, gX int32
	var gY, gZ, O, g0, g1, g2, c3, g3, bE, g4, P, g5, g6, g7, g8, g9 int32
	var Q, ha, hb, hc, hd, he, hf, f, c4, c5, aI, bF, aJ, hg, hh, hi int32
	var hj, hk, hl, hm, bG, hn, bH, ho, c6, c7, aK, bI, hp, bJ, bK, bL int32
	var c8, hq, ae, aL, aM, aN, aO, hr, c9, hs, ht, bM, hu, bN, bO, bP int32
	var bQ, bR, hv, hw, da, hx, db, aP, hy, dc, dd, de, df, dg, dh, hz int32
	var hA, hB, hC, hD, hE, R, hF, hG, hH, di, hI, dj, hJ, hK, aQ, hL int32
	var aR, hM, hN, hO, hP, hQ, S, hR, hS, hT, hU, hV, hW, bS, aS, bT int32
	var af, bU, dk, hX, hY, hZ, h0, h1, h2, h3, bV, h4, h5, D, bW, aT int32
	var bX, ag, h6, dl, bY, h7, dm, dn, h8, h9, bZ, ia, do, b0, b1, ib int32
	var ic, dp, id, dq, ie, dr, ds, dt, du, ig, ih, ii, ij, ik, il, T int32
	var im, in, io, dv, ip, ah, iq, dw, ir, is, b2, it, iu, dx, b3, dy int32
	var dz, dA, iv, dB, b4, b5, b6, dC, aU, iw, ix, iy, dD, iz, dE, iA int32
	var o, p, q, r, s, t, u, v, iB, iC, iD, iE, iF, iG, A, iH int32
	var iI, iJ int32
	_ = f3
	ai = 0
	dF = m.G1
	if dF == 2 {
		goto v
	}
	b7 = l0
	E = l1
	aj = l2
	F = l3
	h = l4
	b8 = ai
	b9 = ai
	U = ai
w:
	dS = m.G1
	if dS == 2 {
		goto x
	}
	i = ai
y:
	dZ = m.G1
	if dZ == 0 {
		goto z
	}
	g = b7
	V = E
	j = b8
	k = b9
A:
	d5 = m.G1
	ce = 0
	if base.B2i32(d5 == ce)|base.B2i32(i == ce) != 0 {
		goto B
	}
	W = aj
C:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	c = V
E:
	eK = m.G1
	if eK == 0 {
		goto F
	}
G:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
	cC = W
I:
	fq = m.G1
	if fq == 0 {
		goto J
	}
	be = cC
	n = F
	x = U
K:
	fr = m.G1
	if fr == 0 {
		goto L
	}
	y = be
M:
	ft = m.G1
	if y != 0 {
		goto N
	}
	cG = 1
O:
	if cG != 0 {
		goto P
	}
Q:
	gg = m.G1
	if gg == 0 {
		goto R
	}
	ac = k
S:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(i == 4) != 0 {
		goto T
	}
	C = h
U:
	gk = m.G1
	if gk == 0 {
		goto V
	}
	bq = g
	K = ac
W:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(i == 5) != 0 {
		goto X
	}
	bE = bq
Y:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(i == 6) != 0 {
		goto Z
	}
	dj = bE
aa:
	hJ = m.G1
	if hJ == 0 {
		goto ab
	}
	aQ = dj
ac:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(i == 7) != 0 {
		goto ad
	}
	ah = c
ae:
	iq = m.G1
	if iq == 0 {
		goto af
	}
	dx = aQ
	b3 = ah
	dy = y
	dz = C
	dA = K
ag:
	iv = m.G1
	if iv != 0 {
		goto ah
	}
	dB = b3 + 12
ai:
	b4 = dx
	b5 = dy
	b6 = dz
	dC = dA
	aU = dB
aj:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(i == 8) != 0 {
		goto ak
	}
	dD = aU
al:
	iz = m.G1
	if iz == 0 {
		goto am
	}
an:
	dE = dD
ao:
	iA = m.G1
	if iA == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 32
	dJ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(w)))
	dL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(w)+24))
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+28))
	dR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b7 = dK
	E = dR
	aj = dL
	F = dM
	h = dN
	b8 = dO
	b9 = dP
	U = dQ
	goto w
a:
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = v
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 4
	iG = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = u
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 32
	m.StepsLeft = b
	return 0
x:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	i = dY
	goto y
z:
	d0 = m.G0
	ca = 32
	cb = d0 - ca
	m.G0 = cb
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if d1&ca != 0 {
		goto aq
	}
	cc = *(*int32)(unsafe.Add(a, uint32(E+20)))
	aV = cc
	cd = cc + 4
ar:
	d2 = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	d3 = *(*int32)(unsafe.Add(a, uint32(cd)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	g = d4
	V = d3
	j = cb
	k = d2
	goto A
aq:
	aV = E + 12
	cd = E + 16
	goto ar
B:
	aW = 0
	d6 = m.G1
	if d6 == 2 {
		goto as
	}
	B = aj
	al = F
	cf = aW
	aX = aW
at:
	ef = m.G1
	if ef == 2 {
		goto au
	}
	aY = aW
av:
	em = m.G1
	if em == 0 {
		goto aw
	}
	am = cf
ax:
	eo = m.G1
	cg = 0
	if base.B2i32(eo == cg)|base.B2i32(aY == cg) != 0 {
		goto ay
	}
	l = am
az:
	er = m.G1
	if er != 0 {
		goto aA
	}
	aZ = base.B2i32(B <= 0)
aB:
	es = m.G1
	if es == 0 {
		goto aC
	}
aD:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(aY == 1) != 0 {
		goto aE
	}
aF:
	ev = m.G1
	if ev == 0 {
		goto aG
	}
b:
	ew = m.G1
	if ew == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eG = m.G1
	if eG == 1 {
		o = g
		p = V
		q = aj
		r = F
		s = h
		t = k
		u = U
		v = 0
		goto a
	}
	W = a0
	goto C
as:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 16
	ea = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(ak)))
	ec = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	B = eb
	al = ee
	cf = ec
	aX = ed
	goto at
h:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = cl
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(an))) = B
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ck
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 16
	a0 = 0
	goto c
au:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	aY = el
	goto av
aw:
	en = *(*int32)(unsafe.Add(a, _consts[67]))
	am = en
	goto ax
ay:
	m.StepsLeft = b - 1
	ep = Fn3063(m, am, B)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		cj = am
		ck = aX
		cl = 0
		goto h
	}
	l = ep
	goto az
aA:
	aZ = aX
	goto aB
aC:
	if aZ != 0 {
		goto b
	}
	if al == 0 {
		goto b
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn3067(m, l, 0, B, al, l)
	a = m.M
	b = m.StepsLeft
	ch = 1
	eu = m.G1
	if eu == ch {
		cj = l
		ck = aZ
		cl = ch
		goto h
	}
	goto aF
aG:
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if ci&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l+12))) = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ci&-4161537 | B<<15
	a0 = l
	goto c
aH:
	a0 = l
	goto c
D:
	m.StepsLeft = b - 1
	eI = Fn3127(m, V, W)
	a = m.M
	b = m.StepsLeft
	cm = 1
	eJ = m.G1
	if eJ == cm {
		o = g
		p = V
		q = W
		r = F
		s = h
		t = k
		u = U
		v = cm
		goto a
	}
	c = eI
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = c
	goto G
H:
	G = 0
	eM = m.G1
	if eM == 2 {
		goto aI
	}
	d = c
	cn = G
	co = G
	ao = G
	a1 = G
	ap = G
aJ:
	eX = m.G1
	if eX == 2 {
		goto aK
	}
	a2 = G
aL:
	e4 = m.G1
	if e4 != 0 {
		goto aM
	}
	a3 = base.B2i32(d == 0)
aN:
	e5 = m.G1
	if e5 == 0 {
		goto aO
	}
	aq = a3
	a4 = co
aP:
	e6 = m.G1
	if e6 == 0 {
		goto aQ
	}
	X = aq
	ar = a4
	as = ao
	at = a1
	au = ap
aR:
	e8 = m.G1
	cs = 0
	if base.B2i32(e8 == cs)|base.B2i32(a2 == cs) != 0 {
		goto aS
	}
	a8 = ar
aT:
	fb = m.G1
	if fb == 0 {
		goto aU
	}
aV:
	a9 = X
	ba = a8
	bb = as
	bc = at
	bd = au
i:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(a2 == 1) != 0 {
		goto aW
	}
	cu = d
aX:
	av = cu
d:
	ff = m.G1
	if ff == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fp = m.G1
	if fp == 1 {
		o = g
		p = c
		q = W
		r = F
		s = h
		t = k
		u = U
		v = 2
		goto a
	}
	cC = cB
	goto I
aI:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 24
	eQ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(H)))
	eS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(H)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(H)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(H)+8))
	d = eR
	cn = eS
	co = eW
	ao = eT
	a1 = eU
	ap = eV
	goto aJ
k:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = cA
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(I))) = d
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = cy
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cz
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 24
	cB = 0
	goto j
aK:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	a2 = e3
	goto aL
aM:
	a3 = cn
	goto aN
aO:
	if a3 != 0 {
		av = d
		goto d
	}
	if d&3 != 0 {
		av = d
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = cp & 2048
	if cq != 0 {
		av = d
		goto d
	}
	aq = cp & 16789504
	a4 = cq
	goto aP
aQ:
	if aq != 0 {
		a9 = aq
		ba = a4
		bb = ao
		bc = a1
		bd = ap
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	a6 = d + 16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 <= a5 {
		a9 = a5
		ba = a7
		bb = ao
		bc = a6
		bd = ap
		goto i
	}
	cr = d + 20
	e7 = *(*int32)(unsafe.Add(a, uint32(cr)))
	X = a5
	ar = a7
	as = e7
	at = a6
	au = cr
	goto aR
aS:
	m.StepsLeft = b - 1
	e9 = Fn4613(m, as, X, 4, ar)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		cv = X
		cw = ar
		cx = as
		cy = at
		cz = au
		cA = 0
		goto k
	}
	a8 = e9
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(at))) = X
	*(*int32)(unsafe.Add(a, uint32(au))) = a8
	goto aV
aW:
	m.StepsLeft = b - 1
	fd = Fn6077(m, d)
	a = m.M
	b = m.StepsLeft
	ct = 1
	fe = m.G1
	if fe == ct {
		cv = a9
		cw = ba
		cx = bb
		cy = bc
		cz = bd
		cA = ct
		goto k
	}
	cu = fd
	goto aX
aY:
	cB = av
	goto j
J:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	be = cD
	n = k >> 1
	x = cD & 8192
	goto K
L:
	if x == 0 {
		goto aZ
	}
	cF = int32(uint32(be)>>15) & 127
	if n <= cF {
		dx = g
		b3 = c
		dy = cF
		dz = h
		dA = k
		goto ag
	}
a0:
	y = base.B2i32(h == 2)
	goto M
aZ:
	cE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if cE < n {
		goto a0
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c+20)))
	b4 = g
	b5 = cE
	b6 = h
	dC = k
	aU = fs
	goto aj
N:
	cG = ft
	goto O
P:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(i == 3) != 0 {
		goto a1
	}
a2:
	goto Q
a1:
	Y = 0
	fv = m.G1
	if fv == 2 {
		goto a3
	}
	aa = 16898753
	J = Y
	cH = Y
	cI = Y
	bf = Y
a4:
	fF = m.G1
	if fF == 2 {
		goto a5
	}
	aw = Y
a6:
	fM = m.G1
	if fM == 0 {
		goto a7
	}
	bg = cH
	z = cI
a8:
	fQ = m.G1
	if fQ == 0 {
		goto a9
	}
	ax = bg
ba:
	fR = m.G1
	cK = 0
	if base.B2i32(fR == cK)|base.B2i32(aw == cK) != 0 {
		goto bb
	}
	ay = ax
bc:
	fU = m.G1
	if fU == 0 {
		goto bd
	}
	az = bf
be:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(aw == 1) != 0 {
		goto bf
	}
	bh = J
bg:
	fZ = m.G1
	if fZ == 0 {
		goto bh
	}
	bi = aa
	bj = bh
	bk = ay
bi:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(aw == 2) != 0 {
		goto bj
	}
l:
	f5 = m.G1
	if f5 == 0 {
		goto bk
	}
m:
	gf = m.G1
	if gf == 1 {
		o = g
		p = c
		q = y
		r = n
		s = h
		t = k
		u = x
		v = 3
		goto a
	}
	goto a2
a3:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 20
	fz = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(Z)))
	fB = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = fA
	J = fE
	cH = fB
	cI = fC
	bf = fD
	goto a4
e:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = bp
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bl
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bo
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 20
	goto m
a5:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	aw = fL
	goto a6
a7:
	fN = m.G0
	cJ = fN - 16
	m.G0 = cJ
	m.StepsLeft = b - 1
	fO = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	bg = base.B2i32(fP == 2)
	z = cJ
	goto a8
a9:
	if bg != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = J
	ax = z + 8
	goto ba
bb:
	m.StepsLeft = b - 1
	fS = Fn8830(m, ax)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		bl = aa
		bm = J
		bn = ax
		bo = bf
		bp = 0
		goto e
	}
	ay = fS
	goto bc
bd:
	fV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	az = fV
	goto be
bf:
	m.StepsLeft = b - 1
	fX = Fn4000(m, 0, ay, az, aa, J)
	a = m.M
	b = m.StepsLeft
	cL = 1
	fY = m.G1
	if fY == cL {
		bl = aa
		bm = J
		bn = ay
		bo = az
		bp = cL
		goto e
	}
	bh = fX
	goto bg
bh:
	f0 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bh
	f1 = *(*int32)(unsafe.Add(a, _consts[52]))
	bi = f0
	bj = f1
	bk = z + 12
	goto bi
bj:
	cM = 1
	m.StepsLeft = b - 1
	f3 = Fn8712(m, bi, bj, cM, bk)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == cM {
		bl = bi
		bm = bj
		bn = bk
		bo = az
		bp = 2
		goto e
	}
	goto l
bk:
	m.G0 = z + 16
	goto m
R:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	ac = g + 20
	goto S
T:
	m.StepsLeft = b - 1
	gi = Fn3065(m, 3, j)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		o = g
		p = c
		q = y
		r = n
		s = h
		t = ac
		u = x
		v = 4
		goto a
	}
	C = gi
	goto U
V:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	cN = gl & 1
	if cN != 0 {
		goto bl
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ac)))
	cO = gm
bm:
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	bq = cN
	K = gn
	goto W
bl:
	cO = ac
	goto bm
X:
	L = 0
	gq = m.G1
	if gq == 2 {
		goto bn
	}
	e = c
	cP = L
	cQ = L
	aA = L
	br = L
	aB = L
bo:
	gB = m.G1
	if gB == 2 {
		goto bp
	}
	bs = L
bq:
	gI = m.G1
	if gI != 0 {
		goto br
	}
	bt = base.B2i32(e == 0)
bs:
	gJ = m.G1
	if gJ == 0 {
		goto bt
	}
	aC = bt
	bu = cQ
bu:
	gK = m.G1
	if gK == 0 {
		goto bv
	}
	ad = aC
	aD = bu
	aE = aA
	aF = br
	aG = aB
bw:
	gM = m.G1
	cU = 0
	if base.B2i32(gM == cU)|base.B2i32(bs == cU) != 0 {
		goto bx
	}
	by = aD
by:
	gP = m.G1
	if gP == 0 {
		goto bz
	}
bA:
	bz = ad
	bA = by
	bB = aE
	bC = aF
	bD = aG
n:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(bs == 1) != 0 {
		goto bB
	}
	cW = e
bC:
	aH = cW
f:
	gT = m.G1
	if gT == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g3 = m.G1
	if g3 == 1 {
		o = bq
		p = c
		q = y
		r = n
		s = C
		t = K
		u = x
		v = 5
		goto a
	}
	bE = c3
	goto Y
bn:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 24
	gu = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(N)))
	gw = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(N)+16))
	gz = *(*int32)(unsafe.Add(a, uint32(N)+20))
	gA = *(*int32)(unsafe.Add(a, uint32(N)+8))
	e = gv
	cP = gw
	cQ = gA
	aA = gx
	br = gy
	aB = gz
	goto bo
p:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = c2
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(O))) = e
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = c1
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 24
	c3 = 0
	goto o
bp:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	bs = gH
	goto bq
br:
	bt = cP
	goto bs
bt:
	if bt != 0 {
		aH = e
		goto f
	}
	if e&3 != 0 {
		aH = e
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	cS = cR & 2048
	if cS != 0 {
		aH = e
		goto f
	}
	aC = cR & 16789504
	bu = cS
	goto bu
bv:
	if aC != 0 {
		bz = aC
		bA = bu
		bB = aA
		bC = br
		bD = aB
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bw = e + 16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if bx <= bv {
		bz = bv
		bA = bx
		bB = aA
		bC = bw
		bD = aB
		goto n
	}
	cT = e + 20
	gL = *(*int32)(unsafe.Add(a, uint32(cT)))
	ad = bv
	aD = bx
	aE = gL
	aF = bw
	aG = cT
	goto bw
bx:
	m.StepsLeft = b - 1
	gN = Fn4613(m, aE, ad, 4, aD)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		cX = ad
		cY = aD
		cZ = aE
		c0 = aF
		c1 = aG
		c2 = 0
		goto p
	}
	by = gN
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(aF))) = ad
	*(*int32)(unsafe.Add(a, uint32(aG))) = by
	goto bA
bB:
	m.StepsLeft = b - 1
	gR = Fn6077(m, e)
	a = m.M
	b = m.StepsLeft
	cV = 1
	gS = m.G1
	if gS == cV {
		cX = bz
		cY = bA
		cZ = bB
		c0 = bC
		c1 = bD
		c2 = cV
		goto p
	}
	cW = gR
	goto bC
bD:
	c3 = aH
	goto o
Z:
	P = 0
	g5 = m.G1
	if g5 == 2 {
		goto bE
	}
	f = C
	c4 = P
	c5 = P
	aI = P
	bF = P
	aJ = P
bF:
	hg = m.G1
	if hg == 2 {
		goto bG
	}
	bG = P
bH:
	hn = m.G1
	if hn != 0 {
		goto bI
	}
	bH = base.B2i32(f == 0)
bJ:
	ho = m.G1
	if ho == 0 {
		goto bK
	}
	aK = bH
	bI = c5
bL:
	hp = m.G1
	if hp == 0 {
		goto bM
	}
	ae = aK
	aL = bI
	aM = aI
	aN = bF
	aO = aJ
bN:
	hr = m.G1
	c9 = 0
	if base.B2i32(hr == c9)|base.B2i32(bG == c9) != 0 {
		goto bO
	}
	bM = aL
bP:
	hu = m.G1
	if hu == 0 {
		goto bQ
	}
bR:
	bN = ae
	bO = bM
	bP = aM
	bQ = aN
	bR = aO
q:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(bG == 1) != 0 {
		goto bS
	}
	db = f
bT:
	aP = db
g:
	hy = m.G1
	if hy == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hI = m.G1
	if hI == 1 {
		o = bE
		p = c
		q = y
		r = n
		s = C
		t = K
		u = x
		v = 6
		goto a
	}
	dj = di
	goto aa
bE:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 24
	g9 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = *(*int32)(unsafe.Add(a, uint32(Q)))
	hb = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	he = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	hf = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	f = ha
	c4 = hb
	c5 = hf
	aI = hc
	bF = hd
	aJ = he
	goto bF
s:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = dh
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(R))) = f
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = df
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = dg
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 24
	di = 0
	goto r
bG:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	bG = hm
	goto bH
bI:
	bH = c4
	goto bJ
bK:
	if bH != 0 {
		aP = f
		goto g
	}
	if f&3 != 0 {
		aP = f
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	c7 = c6 & 2048
	if c7 != 0 {
		aP = f
		goto g
	}
	aK = c6 & 16789504
	bI = c7
	goto bL
bM:
	if aK != 0 {
		bN = aK
		bO = bI
		bP = aI
		bQ = bF
		bR = aJ
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bK = f + 16
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if bL <= bJ {
		bN = bJ
		bO = bL
		bP = aI
		bQ = bK
		bR = aJ
		goto q
	}
	c8 = f + 20
	hq = *(*int32)(unsafe.Add(a, uint32(c8)))
	ae = bJ
	aL = bL
	aM = hq
	aN = bK
	aO = c8
	goto bN
bO:
	m.StepsLeft = b - 1
	hs = Fn4613(m, aM, ae, 4, aL)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		dc = ae
		dd = aL
		de = aM
		df = aN
		dg = aO
		dh = 0
		goto s
	}
	bM = hs
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(aN))) = ae
	*(*int32)(unsafe.Add(a, uint32(aO))) = bM
	goto bR
bS:
	m.StepsLeft = b - 1
	hw = Fn6077(m, f)
	a = m.M
	b = m.StepsLeft
	da = 1
	hx = m.G1
	if hx == da {
		dc = bN
		dd = bO
		de = bP
		df = bQ
		dg = bR
		dh = da
		goto s
	}
	db = hw
	goto bT
bU:
	di = aP
	goto r
ab:
	hK = *(*int32)(unsafe.Add(a, _consts[86]))
	aQ = hK
	goto ac
ad:
	aR = 0
	hM = m.G1
	if hM == 2 {
		goto bV
	}
	bS = aQ
	aS = 3185
	bT = aR
	af = 3609
	bU = C
	dk = aR
bW:
	hX = m.G1
	if hX == 2 {
		goto bX
	}
	bV = aR
bY:
	h4 = m.G1
	if h4 == 0 {
		goto bZ
	}
	aT = bS
	bX = bT
	ag = dk
b0:
	h6 = m.G1
	if aT != 0 {
		goto b1
	}
	dl = 1
b2:
	bY = 0
	h7 = m.G1
	if base.B2i32(h7 == bY)|base.B2i32(bV == bY) != 0 {
		goto b3
	}
	dm = bY
b4:
	if dm != 0 {
		goto b5
	}
	bZ = bX
b6:
	ia = m.G1
	if ia == 0 {
		goto b7
	}
	b0 = aT
	b1 = aS
b8:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(bV == 1) != 0 {
		goto b9
	}
	dq = af
ca:
	ie = m.G1
	if ie == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ip = m.G1
	if ip == 1 {
		o = aQ
		p = c
		q = y
		r = n
		s = C
		t = K
		u = x
		v = 7
		goto a
	}
	ah = dv
	goto ae
bV:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 24
	hQ = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(S)))
	hS = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(S)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(S)+12))
	hV = *(*int32)(unsafe.Add(a, uint32(S)+16))
	hW = *(*int32)(unsafe.Add(a, uint32(S)+20))
	bS = hR
	aS = hS
	bT = hT
	af = hU
	bU = hV
	dk = hW
	goto bW
u:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = du
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(T))) = dr
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bU
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = ag
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 24
	dv = 0
	goto t
bX:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	bV = h3
	goto bY
bZ:
	h5 = m.G0
	D = h5 - 32
	m.G0 = D
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = bW
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bT
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bS
	aT = base.B2i32(af == bW)
	bX = bW
	ag = D
	goto b0
b1:
	dl = h6
	goto b2
b3:
	dm = dl
	goto b4
b5:
	dn = 0
	m.StepsLeft = b - 1
	h8 = Fn6413(m, af, bU, dn, -1)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		dr = aT
		ds = aS
		dt = bX
		du = dn
		goto u
	}
	bZ = h8
	goto b6
b7:
	do = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = do
	b0 = ag + 8
	b1 = do
	goto b8
b9:
	m.StepsLeft = b - 1
	ic = Fn8784(m, 4743, b0, bZ, b1)
	a = m.M
	b = m.StepsLeft
	dp = 1
	id = m.G1
	if id == dp {
		dr = b0
		ds = b1
		dt = bZ
		du = dp
		goto u
	}
	dq = ic
	goto ca
cb:
	m.G0 = ag + 32
	dv = dq
	goto t
af:
	dw = ah + 20
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(ah+16))))
	if ir&1 == 0 {
		goto cc
	}
	b2 = dw
cd:
	it = int32(*(*uint16)(unsafe.Add(a, uint32(b2))))
	iu = it&65023 | K&512
	*(*uint16)(unsafe.Add(a, uint32(b2))) = uint16(iu)
	dE = ah
	goto ao
cc:
	is = *(*int32)(unsafe.Add(a, uint32(dw)))
	b2 = is
	goto cd
ah:
	dB = b3
	goto ai
ak:
	m.StepsLeft = b - 1
	ix = Fn6421(m, b4, b5, aU, b6, 0)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		o = b4
		p = aU
		q = b5
		r = n
		s = b6
		t = dC
		u = x
		v = 8
		goto a
	}
	dD = ix
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = j + 28
	goto an
ap:
	m.G0 = j + 32
	m.StepsLeft = b
	return dE
}
func Fn6633(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ay, az, aA, aB, aC, d, aD, aE, aF, aG, aH, aI, aJ, e, c int32
	var C, W, X, Y, Z, aK, aL, aM, aN, aO, aP, aQ, o, aR, aS, aa int32
	var ab, aT, aU, aV, ac, ad, p, D, i, j, aW, aX, g, q, aY, ae int32
	var aZ, a0, k, a1, l, a2, a3, n, af, r, E, ag, ah, ai, aj, a4 int32
	var s, t, ak, al, am, an, ao, ap, u, aq, ar, as, at, au, av, a5 int32
	var a6, a7, v, w, x, a8, aw, a9, ba, bb, y, F, G, H, bc, z int32
	var I, J, K, bd, L, N, A, B, be, ax, bf, bg, O, P, bh, bi int32
	var Q, bj, bk, bl, bm, R, S, T, U, V, bn, bo, bp, bq, br, bs int32
	var f, bt, bu, bv int32
	h = 0
	ay = m.G1
	if ay == 2 {
		goto f
	}
	e = l0
	c = l1
	C = l2
	W = h
	X = h
	Y = h
	Z = h
g:
	aK = m.G1
	if aK == 2 {
		goto h
	}
	o = h
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	p = W
	D = X
	i = Y
	j = Z
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	g = p
	q = D
m:
	aY = m.G1
	ae = 0
	if base.B2i32(aY == ae)|base.B2i32(o == ae) != 0 {
		goto n
	}
	k = i
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
	v = g
	w = q
	x = k
b:
	a8 = m.G1
	if a8 == 0 {
		goto q
	}
	z = e
	I = v
	J = w
	K = x
r:
	bd = m.G1
	if bd == 0 {
		goto s
	}
	A = z
	B = J
t:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
x:
	O = A
	P = B
d:
	bh = m.G1
	if bh == 0 {
		goto y
	}
	Q = O
z:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
B:
	bl = m.G1
	if bl == 0 {
		goto C
	}
e:
	bm = m.G1
	if bm == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 28
	aC = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = aD
	c = aJ
	C = aE
	W = aG
	X = aF
	Y = aH
	Z = aI
	goto g
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = V
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = j
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 28
	m.StepsLeft = b
	return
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
	aS = m.G0
	aa = aS - 16
	m.G0 = aa
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	if ab != 0 {
		goto F
	}
G:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+84)))
	p = base.B2i32(ad == 0)
	D = ac
	i = ad
	j = aa
	goto k
F:
	aT = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(aU+320))) = uint8(aV)
	goto G
l:
	if p != 0 {
		v = p
		w = D
		x = i
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e+4)))
	g = j + 12
	q = aX
	goto m
n:
	m.StepsLeft = b - 1
	aZ = Fn7464(m, i, q, g)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		R = e
		S = g
		T = q
		U = i
		V = 0
		goto c
	}
	k = aZ
	goto o
p:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		v = g
		w = l
		x = k
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+8))))
	if a3 != 0 {
		v = g
		w = l
		x = k
		goto b
	}
	n = c + 12
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	r = 4
	E = c + 16
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(af+r))) = ag
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	*(*int32)(unsafe.Add(a, uint32(E))) = n
	ah = *(*int32)(unsafe.Add(a, uint32(l+68)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	ai = ah + r
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aj
	*(*int32)(unsafe.Add(a, uint32(aj))) = n
	a4 = *(*int32)(unsafe.Add(a, uint32(e+r)))
	*(*int32)(unsafe.Add(a, uint32(c+r))) = a4
	*(*int32)(unsafe.Add(a, uint32(ai))) = n
	s = l + 72
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == s {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	al = 4
	am = *(*int32)(unsafe.Add(a, uint32(t+al)))
	*(*int32)(unsafe.Add(a, uint32(ak+al))) = am
	*(*int32)(unsafe.Add(a, uint32(am))) = ak
	an = t - 8
	if an == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	ao = l + 72
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if s == ap {
		goto a
	}
	u = ap
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	ar = 4
	as = *(*int32)(unsafe.Add(a, uint32(u+ar)))
	*(*int32)(unsafe.Add(a, uint32(aq+ar))) = as
	*(*int32)(unsafe.Add(a, uint32(as))) = aq
	at = u - 8
	if at == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = 1
	au = *(*int32)(unsafe.Add(a, uint32(ao)))
	if s != au {
		u = au
		goto H
	}
a:
	av = *(*int32)(unsafe.Add(a, _consts[9]))
	if av != 0 {
		goto I
	}
J:
	goto e
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(av+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(a6+320))) = uint8(a7)
	goto J
q:
	aw = *(*int32)(unsafe.Add(a, _consts[9]))
	if aw != 0 {
		goto K
	}
L:
	y = c + 12
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	G = c + 16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F+4))) = H
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = y
	*(*int32)(unsafe.Add(a, uint32(y))) = y
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c+21))))
	z = base.B2i32(bc != 1)
	I = H
	J = F
	K = G
	goto r
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(ba+320))) = uint8(bb)
	goto L
s:
	if z != 0 {
		O = z
		P = J
		goto d
	}
	L = c + 8
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		O = L
		P = N
		goto d
	}
	A = L
	B = N
	goto t
u:
	m.StepsLeft = b - 1
	Fn6628(m, B)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bf = m.G1
	if bf == ax {
		R = A
		S = I
		T = B
		U = K
		V = ax
		goto c
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	goto x
y:
	m.StepsLeft = b - 1
	Fn4615(m, c)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, _consts[87]))
	Q = bi
	goto z
A:
	m.StepsLeft = b - 1
	Fn3993(m, Q, 16898850, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		R = Q
		S = I
		T = P
		U = K
		V = 2
		goto c
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = j + 16
	goto E
}
func Fn6714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, bF, bG, bH, bI, bJ, q, bK, bL, bM, bN, bO, d, v, aj, aO int32
	var w, bP, bQ, bR, bS, bT, bU, bV, e, bW, bX, aP, x, c, bY, aQ int32
	var bZ, aR, aS, b0, b1, b2, b3, b4, b5, b6, aT, b7, b8, b9, ca, cb int32
	var cc, cd, aU, ce, cf, H, cg, aV, aW, ch, ci, aX, cj, ck, cl, cm int32
	var cn, co, aY, cp, cq, cr, cs, ct, aZ, cu, ak, cv, al, cw, a0, cx int32
	var cy, cz, cA, cB, cC, cD, a1, cE, cF, cG, cH, cI, cJ, cK, a2, cL int32
	var cM, I, cN, a3, a4, cO, cP, a5, cQ, cR, cS, cT, cU, cV, a6, cW int32
	var cX, cY, cZ, c0, a7, a8, c1, a9, n, c2, am, c3, ba, c4, c5, an int32
	var c6, bb, c7, c8, bc, bd, be, s, J, c9, bf, da, bg, K, db, dc int32
	var dd, L, de, bh, y, df, ao, dg, dh, di, dj, dk, ap, dl, dm, dn int32
	var t, aq, ar, do, dp, dq, dr, ds, dt, du, N, dv, bi, dw, dx, z int32
	var dy, dz, bj, dA, O, dB, dC, bk, bl, dD, dE, dF, as, at, au, dG int32
	var dH, dI, dJ, dK, dL, av, dM, dN, dO, bm, dP, u, dQ, A, B, dR int32
	var dS, dT, P, dU, dV, bn, aw, ax, ay, dW, dX, Q, dY, dZ, d0, C int32
	var bo, bp, R, d1, d2, S, D, d3, d4, d5, T, d6, d7, d8, d9, ea int32
	var eb, ec, U, ed, ee, ef, eg, E, az, V, W, eh, ei, ej, ek, el int32
	var em, en, X, eo, ep, bq, eq, br, er, es, Y, et, eu, bs, ev, aA int32
	var ew, ex, ey, aB, aC, aD, ez, eA, eB, eC, eD, eE, Z, eF, eG, eH int32
	var eI, eJ, bt, bu, aE, aF, eK, eL, aa, ab, eM, eN, eO, aG, eP, bv int32
	var eQ, eR, eS, eT, eU, aH, eV, eW, eX, ac, ad, bw, eY, eZ, e0, e1 int32
	var e2, e3, e4, aI, e5, ae, e6, e7, af, e8, bx, e9, fa, by, fb, bz int32
	var fc, fd, bA, bB, fe, ff, fg, fh, fi, fj, aJ, fk, fl, fm, fn, fo int32
	var f, g, h, i, j, fp, fq, fr, fs, ft, fu, r, fv, fw, fx int32
	var bC, fy, fz, F, G, bD, bE, o, p, aK, aL, ag, ah, aM, aN, k int64
	var l int64
	_ = e9
	ai = 0
	bC = 0
	bF = m.G1
	if bF == 2 {
		goto j
	}
	d = l0
	v = l1
	aj = l2
	aO = ai
	w = ai
	F = bC
	G = bC
k:
	bP = m.G1
	if bP == 2 {
		goto l
	}
	e = ai
m:
	bW = m.G1
	if bW == 0 {
		goto n
	}
	x = aj
	c = aO
o:
	bY = m.G1
	if x != 0 {
		goto p
	}
	aQ = 1
q:
	if aQ != 0 {
		goto r
	}
	al = x
s:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	a9 = al
u:
	n = a9
v:
	c2 = m.G1
	if c2 != 0 {
		goto w
	}
	am = v & -3
x:
	c3 = m.G1
	if c3 == 0 {
		goto y
	}
	s = am
	J = w
	o = F
	p = G
z:
	c9 = m.G1
	if c9 == 0 {
		goto A
	}
	K = J
B:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	L = K
D:
	de = m.G1
	if L != 0 {
		goto E
	}
	bh = 1
F:
	if bh == 0 {
		C = d
		bo = s
		bp = n
		R = L
		ag = o
		ah = p
		goto G
	}
	y = L
b:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	u = n
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	A = s
	B = y
K:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	P = d
M:
	dU = m.G1
	if dU == 0 {
		goto N
	}
	bn = P
	aw = A
	ax = u
	ay = B
	aK = o
	aL = p
O:
	dW = m.G1
	if dW == 0 {
		goto P
	}
	Q = bn
Q:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
S:
	d0 = m.G1
	if d0 == 0 {
		goto T
	}
	C = Q
	bo = aw
	bp = ax
	R = ay
	ag = aK
	ah = aL
G:
	d1 = m.G1
	if d1 == 0 {
		goto U
	}
	S = bo
	D = bp
V:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
	T = S
X:
	d6 = m.G1
	if d6 == 0 {
		goto Y
	}
Z:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
ab:
	eJ = m.G1
	if eJ == 0 {
		goto ac
	}
	bt = C
	bu = T
	aE = D
	aF = R
	aM = ag
	aN = ah
ad:
	eK = m.G1
	if eK == 0 {
		goto ae
	}
	aa = bt
	ab = bu
af:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 8) != 0 {
		goto ag
	}
	aG = ab
ah:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 9) != 0 {
		goto ai
	}
aj:
	fo = m.G1
	if fo == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 36
	bJ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	bL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+16))
	fy = *(*int64)(unsafe.Add(a, uint32(q)+20))
	fz = *(*int64)(unsafe.Add(a, uint32(q)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = bK
	v = bO
	aj = bL
	aO = bM
	w = bN
	F = fy
	G = fz
	goto k
a:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = j
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = l
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 36
	m.StepsLeft = b
	return 0
l:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	e = bV
	goto m
n:
	bX = m.G0
	aP = bX + -64
	m.G0 = aP
	x = base.B2i32(aj == 0)
	c = aP
	goto o
p:
	aQ = bY
	goto q
r:
	bZ = m.G1
	aR = 0
	if base.B2i32(bZ == aR)|base.B2i32(e == aR) != 0 {
		goto al
	}
	ak = x
am:
	cv = m.G1
	if cv == 0 {
		n = ak
		goto v
	}
	al = ak
	goto s
al:
	aS = 0
	b0 = m.G1
	if b0 == 2 {
		goto an
	}
	aT = aS
ao:
	b7 = m.G1
	if b7 == 2 {
		goto ap
	}
	aU = aS
aq:
	ce = m.G1
	if ce == 0 {
		goto ar
	}
	H = aT
as:
	cg = m.G1
	aV = 0
	if base.B2i32(cg == aV)|base.B2i32(aU == aV) != 0 {
		goto at
	}
	aX = H
au:
	cj = m.G1
	if cj == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cu = m.G1
	if cu == 1 {
		f = d
		g = v
		h = x
		i = w
		k = F
		l = G
		j = 0
		goto a
	}
	ak = aZ
	goto am
an:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aT = b6
	goto ao
aw:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + aY
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = H
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + aY
	aZ = 0
	goto e
ap:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aU = cd
	goto aq
ar:
	cf = *(*int32)(unsafe.Add(a, _consts[23]))
	H = cf
	goto as
at:
	aW = 1
	m.StepsLeft = b - 1
	ch = Fn6416(m, H, aW)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == aW {
		goto aw
	}
	aX = ch
	goto au
av:
	aZ = aX
	goto e
t:
	a0 = 0
	cx = m.G1
	if cx == 2 {
		goto ax
	}
	a1 = a0
ay:
	cE = m.G1
	if cE == 2 {
		goto az
	}
	a2 = a0
aA:
	cL = m.G1
	if cL == 0 {
		goto aB
	}
	I = a1
aC:
	cN = m.G1
	a3 = 0
	if base.B2i32(cN == a3)|base.B2i32(a2 == a3) != 0 {
		goto aD
	}
	a5 = I
aE:
	cQ = m.G1
	if cQ == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a8 = 1
	c1 = m.G1
	if c1 == a8 {
		f = d
		g = v
		h = al
		i = w
		k = F
		l = G
		j = a8
		goto a
	}
	a9 = a7
	goto u
ax:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	a1 = cD
	goto ay
aG:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = a4
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + a6
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = I
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + a6
	a7 = 0
	goto f
az:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	a2 = cK
	goto aA
aB:
	cM = *(*int32)(unsafe.Add(a, _consts[23]))
	I = cM
	goto aC
aD:
	a4 = 0
	m.StepsLeft = b - 1
	cO = Fn6416(m, I, a4)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto aG
	}
	a5 = cO
	goto aE
aF:
	a7 = a5
	goto f
w:
	am = v
	goto x
y:
	if am != 0 {
		goto g
	}
	ba = n + 20
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	if c4&1 == 0 {
		goto aH
	}
	an = ba
aI:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if c6 != 1 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(an+12)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	if c7 == 3545 {
		goto aJ
	}
	bc = 0
aK:
	bd = bc & -3
	if bd != 0 {
		bn = d
		aw = bd
		ax = n
		ay = w
		aK = F
		aL = G
		goto O
	}
g:
	be = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = be
	bD = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bE
	s = be
	J = base.B2i32(d == 0)
	o = bD
	p = bE
	goto z
aH:
	c5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	an = c5
	goto aI
aJ:
	c8 = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	bc = c8
	goto aK
A:
	if J != 0 {
		y = J
		goto b
	}
	bf = d & 3
	if bf != 0 {
		y = bf
		goto b
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bg = da & 1
	if bg != 0 {
		y = bg
		goto b
	}
	K = c + 16
	goto B
C:
	m.StepsLeft = b - 1
	dc = Fn6660(m, d, 3716, K, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		f = d
		g = s
		h = n
		i = K
		k = o
		l = p
		j = 2
		goto a
	}
	L = dc
	goto D
E:
	bh = de
	goto F
H:
	ao = 0
	dg = m.G1
	if dg == 2 {
		goto aL
	}
	t = n
	aq = ao
	ar = ao
aM:
	do = m.G1
	if do == 2 {
		goto aN
	}
	N = ao
aO:
	dv = m.G1
	bi = 0
	if base.B2i32(dv == bi)|base.B2i32(N == bi) != 0 {
		goto aP
	}
	z = aq
aQ:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(N == 1) != 0 {
		goto aR
	}
	O = t
aS:
	dB = m.G1
	dC = m.G1
	if dC != 0 {
		goto aT
	}
	bk = base.B2i32(O == 2)
aU:
	if bk != 0 {
		goto aV
	}
	bl = 1
aW:
	if bl != 0 {
		goto aX
	}
aY:
	dF = m.G1
	if dF == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dP = m.G1
	if dP == 1 {
		f = d
		g = s
		h = n
		i = y
		k = o
		l = p
		j = 3
		goto a
	}
	u = bm
	goto I
aL:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(ap)))
	dm = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	t = dl
	aq = dn
	ar = dm
	goto aM
c:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = au
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(av))) = as
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = ar
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	bm = 0
	goto h
aN:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	N = du
	goto aO
aP:
	m.StepsLeft = b - 1
	dw = Fn8834(m, t)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		as = t
		at = aq
		au = 0
		goto c
	}
	z = dw
	goto aQ
aR:
	m.StepsLeft = b - 1
	dz = Fn6400(m, t)
	a = m.M
	b = m.StepsLeft
	bj = 1
	dA = m.G1
	if dA == bj {
		as = t
		at = z
		au = bj
		goto c
	}
	O = dz
	goto aS
aT:
	bk = ar
	goto aU
aV:
	bl = dB
	goto aW
aX:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(N == 2) != 0 {
		goto a0
	}
a1:
	goto aY
a0:
	m.StepsLeft = b - 1
	Fn6401(m, z, O)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		as = O
		at = z
		au = 2
		goto c
	}
	goto a1
aZ:
	bm = z
	goto h
J:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	A = c + 40
	B = c + 36
	goto K
L:
	m.StepsLeft = b - 1
	dS = Fn8836(m, u, d, A, B)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		f = d
		g = A
		h = u
		i = B
		k = o
		l = p
		j = 4
		goto a
	}
	P = dS
	goto M
N:
	dV = base.B2i32(P == 0)
	if P == 0 {
		bt = dV
		bu = A
		aE = u
		aF = B
		aM = o
		aN = p
		goto ad
	}
	m.G0 = c - -64
	m.StepsLeft = b
	return u
P:
	dX = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = dX
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3993(m, Q, 16907231, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		f = Q
		g = aw
		h = ax
		i = ay
		k = aK
		l = aL
		j = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	d2 = *(*int32)(unsafe.Add(a, _consts[91]))
	S = c + 16
	D = d2
	goto V
W:
	m.StepsLeft = b - 1
	d4 = Fn6661(m, S)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		f = C
		g = S
		h = D
		i = R
		k = ag
		l = ah
		j = 6
		goto a
	}
	T = d4
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	goto Z
aa:
	d8 = m.G1
	if d8 == 2 {
		goto a2
	}
	E = D
	az = T
	V = 16997261
	W = c
a3:
	eh = m.G1
	if eh == 2 {
		goto a4
	}
	X = 0
a5:
	eo = m.G1
	if eo == 0 {
		goto a6
	}
a7:
	eq = m.G1
	br = 0
	if base.B2i32(eq == br)|base.B2i32(X == br) != 0 {
		goto a8
	}
	Y = V
a9:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(X == 1) != 0 {
		goto ba
	}
	aA = E
bb:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(X == 2) != 0 {
		goto bc
	}
bd:
	ey = m.G1
	if ey == 0 {
		goto be
	}
bf:
	eI = m.G1
	if eI == 1 {
		f = C
		g = T
		h = D
		i = R
		k = ag
		l = ah
		j = 7
		goto a
	}
	goto ab
a2:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 16
	ec = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(U)))
	ee = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(U)+12))
	E = ed
	az = ee
	V = ef
	W = eg
	goto a3
d:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = aD
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = W
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 16
	goto bf
a4:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	X = en
	goto a5
a6:
	ep = m.G0
	bq = ep - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = W
	goto a7
a8:
	m.StepsLeft = b - 1
	er = Fn7448(m, V, W)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		aB = E
		aC = V
		aD = 0
		goto d
	}
	Y = er
	goto a9
ba:
	m.StepsLeft = b - 1
	eu = Fn3997(m, E, Y)
	a = m.M
	b = m.StepsLeft
	bs = 1
	ev = m.G1
	if ev == bs {
		aB = E
		aC = Y
		aD = bs
		goto d
	}
	aA = eu
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn6662(m, aA, az)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		aB = aA
		aC = Y
		aD = 2
		goto d
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	eL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aa = eL
	ab = c + 40
	goto af
ag:
	m.StepsLeft = b - 1
	eN = Fn6661(m, ab)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		f = aa
		g = ab
		h = aE
		i = aF
		k = aM
		l = aN
		j = 8
		goto a
	}
	aG = eN
	goto ah
ai:
	bv = 0
	eQ = m.G1
	if eQ == 2 {
		goto bg
	}
	ac = aa
	ad = aG
	bw = bv
bh:
	eY = m.G1
	if eY == 2 {
		goto bi
	}
	aI = bv
bj:
	e5 = m.G1
	if e5 != 0 {
		goto bk
	}
	ae = base.B2i32(ad == 2)
bl:
	e6 = m.G1
	if e6 == 0 {
		goto bm
	}
	af = ae
bn:
	e8 = m.G1
	bx = 0
	if base.B2i32(e8 == bx)|base.B2i32(aI == bx) != 0 {
		goto bo
	}
bp:
	by = af
bq:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(aI == 1) != 0 {
		goto br
	}
bs:
	fd = m.G1
	if fd == 0 {
		goto bt
	}
bu:
	fn = m.G1
	if fn == 1 {
		f = aa
		g = aG
		h = aE
		i = aF
		k = aM
		l = aN
		j = 9
		goto a
	}
	goto aj
bg:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 12
	eU = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(aH)))
	eW = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	ac = eV
	ad = eW
	bw = eX
	goto bh
i:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = bB
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ac
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bA
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 12
	goto bu
bi:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	aI = e4
	goto bj
bk:
	ae = bw
	goto bl
bm:
	if ae != 0 {
		by = ae
		goto bq
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[92]))
	af = e7
	goto bn
bo:
	m.StepsLeft = b - 1
	e9 = Fn8500(m, ac, af, ad)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		bA = af
		bB = 0
		goto i
	}
	goto bp
br:
	m.StepsLeft = b - 1
	Fn4122(m, ac)
	a = m.M
	b = m.StepsLeft
	bz = 1
	fc = m.G1
	if fc == bz {
		bA = by
		bB = bz
		goto i
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6900(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, b0, b1, b2, b3, b4, l, b5, b6, b7, b8, b9, ca, cb, d, e int32
	var aS, aT, aU, aV, aW, cc, cd, ce, cf, cg, ch, ci, h, cj, ck, aX int32
	var aY, aZ, P, G, n, ae, cl, af, ag, a0, cm, ah, a1, a2, cn, a3 int32
	var a4, a5, ai, aj, a6, co, a7, H, Q, R, a8, cp, ak, al, a9, cq int32
	var am, ba, bb, cr, bc, bd, be, an, ao, bf, cs, bg, I, J, bh, ap int32
	var aq, ar, ct, bi, cu, cv, i, cw, cx, bj, bk, cy, cz, bl, bm, bn int32
	var S, cA, as, cB, cC, cD, cE, cF, T, cG, cH, cI, cJ, w, U, bo int32
	var at, cK, cL, cM, cN, cO, cP, cQ, au, cR, bp, cS, V, bq, cT, br int32
	var cU, cV, av, cW, x, cX, y, aw, cY, cZ, c0, c1, bs, c2, bt, W int32
	var c3, bu, bv, bw, bx, c4, c5, c6, c7, c8, c9, X, da, db, dc, ax int32
	var by, dd, ay, de, z, K, df, Y, dg, bz, dh, di, bA, c, az, aA int32
	var dj, aB, A, dk, aC, dl, aD, g, dm, L, dn, bB, do, bC, bD, bE int32
	var N, aE, dp, dq, dr, aF, ds, O, dt, du, bF, dv, dw, bG, f, j int32
	var dx, bH, dy, bI, bJ, bK, bL, o, k, p, dz, aG, dA, dB, dC, dD int32
	var dE, aH, dF, dG, dH, B, bM, aI, dI, dJ, dK, dL, dM, dN, dO, aJ int32
	var dP, Z, dQ, bN, aK, bO, bP, aL, aM, dR, bQ, dS, dT, aN, dU, C int32
	var bR, dV, D, aO, dW, dX, dY, dZ, bS, d0, bT, aa, d1, bU, bV, bW int32
	var bX, d2, d3, d4, d5, d6, d7, aP, d8, d9, ea, ab, eb, aQ, ec, ac int32
	var E, ad, ed, ee, aR, ef, bY, eg, eh, bZ, F, ei, q, r, s, t int32
	var ej, ek, el, em, en, eo, u, ep, eq, er int32
	v = 0
	b0 = m.G1
	if b0 == 2 {
		goto y
	}
	d = l0
	e = l1
	aS = v
	aT = v
	aU = v
	aV = v
	aW = v
z:
	cc = m.G1
	if cc == 2 {
		goto A
	}
	h = v
B:
	cj = m.G1
	if cj == 0 {
		goto C
	}
	P = aS
	G = aT
	n = aU
	ae = aV
D:
	cl = m.G1
	if cl == 0 {
		goto E
	}
	ap = P
	aq = ae
	ar = aW
F:
	ct = m.G1
	bi = 0
	if base.B2i32(ct == bi)|base.B2i32(h == bi) != 0 {
		goto G
	}
	i = ap
H:
	cw = m.G1
	cx = m.G1
	if cx != 0 {
		goto I
	}
	bj = base.B2i32(i == 3)
J:
	if bj != 0 {
		goto K
	}
	bk = 1
L:
	if bk == 0 {
		c = d
		az = i
		aA = G
		goto r
	}
	cy = m.G1
	if cy|G == 0 {
		goto M
	}
	S = G
N:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(h == 1) != 0 {
		goto O
	}
	ay = d
P:
	de = m.G1
	if de == 0 {
		c = ay
		az = i
		aA = S
		goto r
	}
	z = ay
	K = S
h:
	df = m.G1
	if df == 0 {
		goto Q
	}
	Y = i
R:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(h == 2) != 0 {
		goto S
	}
	bA = z
T:
	c = bA
	az = Y
	aA = K
r:
	dj = m.G1
	if dj == 0 {
		goto U
	}
	aB = az
	A = aA
V:
	dk = m.G1
	if dk == 0 {
		goto W
	}
	aD = aB
	g = A
X:
	dm = m.G1
	if dm == 0 {
		goto Y
	}
	aE = aD
Z:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 3) != 0 {
		goto aa
	}
	aF = aE
ab:
	ds = m.G1
	if ds == 0 {
		f = aF
		j = g
		goto i
	}
	O = aF
j:
	dt = m.G1
	if dt == 0 {
		goto ac
	}
ad:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 4) != 0 {
		goto ae
	}
	bG = O
af:
	f = bG
	j = g
i:
	dx = m.G1
	if dx == 0 {
		goto ag
	}
	bL = c
ah:
	o = bL
	k = f
	p = j
b:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(h == 5) != 0 {
		goto ai
	}
	aQ = k
aj:
	ec = m.G1
	if ec == 0 {
		F = aQ
		goto c
	}
	ac = o
	E = aQ
	ad = p
k:
	ed = m.G1
	if ed == 0 {
		goto ak
	}
	aR = ac
al:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 6) != 0 {
		goto am
	}
	bZ = E
an:
	F = bZ
c:
	ei = m.G1
	if ei == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 28
	b4 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = b5
	e = cb
	aS = b6
	aT = b7
	aU = b8
	aV = b9
	aW = ca
	goto z
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = t
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = ar
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 28
	m.StepsLeft = b
	return 0
A:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	h = ci
	goto B
C:
	ck = m.G0
	aX = ck - 32
	m.G0 = aX
	aY = 1
	aZ = d & aY
	P = aY
	G = aZ
	n = aX
	ae = base.B2i32(aZ == 0)
	goto D
E:
	if ae == 0 {
		goto ap
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af&16384 == 0 {
		goto aq
	}
	ah = 1
	a1 = af & 16744448
	if a1 == 0 {
		H = ah
		goto d
	}
	a2 = d + 12
	cn = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cn == 0 {
		goto ar
	}
	Q = 0
l:
	if Q != 0 {
		F = P
		goto c
	}
as:
	R = 1
	a8 = e & R
	if a8 != 0 {
		goto at
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak&16384 == 0 {
		goto au
	}
	am = 1
	ba = ak & 16744448
	if ba == 0 {
		I = am
		goto e
	}
	bb = e + 12
	cr = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cr == 0 {
		goto av
	}
	J = 0
m:
	if J != 0 {
		F = R
		goto c
	}
	bh = J
aw:
	ap = R
	aq = a8
	ar = bh
	goto F
ap:
	if d != 1 {
		goto as
	}
	F = P
	goto c
d:
	Q = H
	goto l
s:
	H = 1
	goto d
t:
	aj = ai<<2 + a5 - 4
	a6 = ai
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(aj)))
	if co != 0 {
		goto ay
	}
	a7 = a6 - 1
	if a7 != 0 {
		aj = aj - 4
		a6 = a7
		goto ax
	}
	goto s
ar:
	if a1 == 32768 {
		H = ah
		goto d
	}
	a4 = int32(uint32(af)>>15) & 511
	if a4 == 0 {
		H = ah
		goto d
	}
	a5 = a2
	ai = a4
	goto t
az:
	a3 = 1
	if ag != a3 {
		a5 = a0
		ai = ag
		goto t
	}
	H = a3
	goto d
aq:
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cm = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cm == 0 {
		goto az
	}
	Q = 0
	goto l
ay:
	Q = 0
	goto l
at:
	cp = base.B2i32(e != 1)
	if e != 1 {
		bh = cp
		goto aw
	}
	F = R
	goto c
e:
	J = I
	goto m
u:
	I = 1
	goto e
v:
	ao = an<<2 + be - 4
	bf = an
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cs != 0 {
		goto aB
	}
	bg = bf - 1
	if bg != 0 {
		ao = ao - 4
		bf = bg
		goto aA
	}
	goto u
av:
	if ba == 32768 {
		I = am
		goto e
	}
	bd = int32(uint32(ak)>>15) & 511
	if bd == 0 {
		I = am
		goto e
	}
	be = bb
	an = bd
	goto v
aC:
	bc = 1
	if al != bc {
		be = a9
		an = al
		goto v
	}
	I = bc
	goto e
au:
	al = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if al == 0 {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cq == 0 {
		goto aC
	}
	J = 0
	goto m
aB:
	J = 0
	goto m
G:
	m.StepsLeft = b - 1
	cu = Fn6868(m, d, e)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		q = d
		r = ap
		s = G
		t = 0
		goto a
	}
	i = cu
	goto H
I:
	bj = ar
	goto J
K:
	bk = cw
	goto L
M:
	cz = base.B2i32(d == 0)
	if d == 0 {
		z = d
		K = cz
		goto h
	}
	bl = d & 2
	if bl != 0 {
		z = d
		K = bl
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = base.B2i32(bm&31 != 10)
	if bm&31 != 10 {
		z = d
		K = bn
		goto h
	}
	S = bn
	goto N
O:
	as = 0
	cB = m.G1
	if cB == 2 {
		goto aD
	}
	w = d
	U = i
	bo = as
	at = as
aE:
	cK = m.G1
	if cK == 2 {
		goto aF
	}
	au = as
aG:
	cR = m.G1
	bp = 1
	cS = m.G1
	if cS != 0 {
		goto aH
	}
	V = base.B2i32(w&bp == 0)
aI:
	if V != 0 {
		goto aJ
	}
	bq = bp
aK:
	if bq != 0 {
		goto aL
	}
	x = w
aM:
	cX = m.G1
	if cX == 0 {
		goto aN
	}
	y = V
	aw = at
aO:
	cY = m.G1
	if cY == 0 {
		goto aP
	}
aQ:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(au == 1) != 0 {
		goto aR
	}
	bt = y
aS:
	W = bt
n:
	c3 = m.G1
	if c3 == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	by = 1
	dd = m.G1
	if dd == by {
		q = d
		r = i
		s = S
		t = by
		goto a
	}
	ay = ax
	goto P
aD:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(T)))
	cH = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	w = cG
	U = cJ
	bo = cH
	at = cI
	goto aE
w:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = bx
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bu
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bw
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	ax = 0
	goto o
aF:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	au = cQ
	goto aG
aH:
	V = bo
	goto aI
aJ:
	bq = cR
	goto aK
aL:
	cT = m.G1
	br = 0
	if base.B2i32(cT == br)|base.B2i32(au == br) != 0 {
		goto aU
	}
	av = w
aV:
	cW = m.G1
	if cW == 0 {
		goto aW
	}
	x = av
	goto aM
aU:
	m.StepsLeft = b - 1
	cU = Fn5912(m, w, U, 47)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		bu = w
		bv = V
		bw = at
		bx = 0
		goto w
	}
	av = cU
	goto aV
aW:
	ax = av
	goto o
aN:
	y = 2
	aw = base.B2i32(x == 0)
	goto aO
aP:
	if aw != 0 {
		W = y
		goto n
	}
	if x&2 != 0 {
		W = y
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if cZ&31 != 10 {
		W = y
		goto n
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	c1 = Fn3318(m, x, U)
	a = m.M
	b = m.StepsLeft
	bs = 1
	c2 = m.G1
	if c2 == bs {
		bu = x
		bv = y
		bw = aw
		bx = bs
		goto w
	}
	bt = c1
	goto aS
aT:
	ax = W
	goto o
Q:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = i
	Y = n + 16
	goto R
S:
	bz = 1
	m.StepsLeft = b - 1
	dh = Fn8625(m, z, 47, bz, Y)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == bz {
		q = z
		r = Y
		s = K
		t = 2
		goto a
	}
	bA = dh
	goto T
U:
	aB = c
	A = e - 1
	goto V
W:
	switch A {
	case 0:
		goto aX
	default:
	case 2:
		f = aB
		j = A
		goto i
	}
p:
	aD = e
	g = c - 1
	goto X
aX:
	aC = 1
	if c&aC != 0 {
		o = c
		k = aC
		p = A
		goto b
	}
	if c == 0 {
		goto p
	}
	if c&2 != 0 {
		goto p
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if dl&31 == 10 {
		o = c
		k = aC
		p = A
		goto b
	}
	goto p
Y:
	switch g {
	case 0:
		goto aY
	default:
	case 2:
		f = aD
		j = g
		goto i
	}
	bB = c & 1
	if bB != 0 {
		N = bB
		goto f
	}
	do = base.B2i32(c == 0)
	if c == 0 {
		O = do
		goto j
	}
	bC = c & 2
	if bC != 0 {
		O = bC
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = base.B2i32(bD&31 != 10)
	if bD&31 != 10 {
		O = bE
		goto j
	}
	N = bE
f:
	aE = N
	goto Z
aY:
	L = 1
	if aq != 0 {
		o = c
		k = L
		p = g
		goto b
	}
	if e == 0 {
		N = L
		goto f
	}
	if e&2 != 0 {
		N = L
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if dn&31 != 10 {
		N = L
		goto f
	}
	o = c
	k = L
	p = g
	goto b
aa:
	m.StepsLeft = b - 1
	dq = Fn5913(m, c, e)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		q = c
		r = aE
		s = g
		t = 3
		goto a
	}
	aF = dq
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	goto ad
ae:
	bF = 1
	m.StepsLeft = b - 1
	dv = Fn8625(m, c, 42, bF, n)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == bF {
		q = c
		r = O
		s = g
		t = 4
		goto a
	}
	bG = dv
	goto af
ag:
	bH = f & 1
	if bH != 0 {
		o = bH
		k = f
		p = j
		goto b
	}
	dy = base.B2i32(f == 0)
	if f == 0 {
		ac = dy
		E = f
		ad = j
		goto k
	}
	bI = f & 2
	if bI != 0 {
		ac = bI
		E = f
		ad = j
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	bK = base.B2i32(bJ&31 != 10)
	if bJ&31 != 10 {
		ac = bK
		E = f
		ad = j
		goto k
	}
	bL = bK
	goto ah
ai:
	aG = 0
	dA = m.G1
	if dA == 2 {
		goto aZ
	}
	B = k
	bM = aG
	aI = aG
a0:
	dI = m.G1
	if dI == 2 {
		goto a1
	}
	aJ = aG
a2:
	dP = m.G1
	if dP != 0 {
		goto a3
	}
	Z = base.B2i32(B&1 == 0)
a4:
	dQ = m.G1
	if dQ == 0 {
		goto a5
	}
	aL = B
	aM = Z
a6:
	dR = m.G1
	bQ = 0
	if base.B2i32(dR == bQ)|base.B2i32(aJ == bQ) != 0 {
		goto a7
	}
	aN = aL
a8:
	dU = m.G1
	if dU == 0 {
		goto a9
	}
	C = aN
	bR = aM
ba:
	dV = m.G1
	if dV == 0 {
		goto bb
	}
	D = bR
	aO = aI
bc:
	dW = m.G1
	if dW == 0 {
		goto bd
	}
be:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(aJ == 1) != 0 {
		goto bf
	}
	bT = D
bg:
	aa = bT
q:
	d1 = m.G1
	if d1 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eb = m.G1
	if eb == 1 {
		q = o
		r = k
		s = p
		t = 5
		goto a
	}
	aQ = ab
	goto aj
aZ:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 12
	dE = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(aH)))
	dG = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	B = dF
	bM = dH
	aI = dG
	goto a0
x:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bX
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bU
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = bW
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 12
	ab = 0
	goto g
a1:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aJ = dO
	goto a2
a3:
	Z = bM
	goto a4
a5:
	if Z != 0 {
		C = B
		bR = Z
		goto ba
	}
	bN = B >> 31
	aK = B>>1 ^ bN - bN
	bO = base.B2i32(1073741823 < uint32(aK))
	if bO != 0 {
		aL = aK
		aM = bO
		goto a6
	}
	bP = 1
	ab = aK<<(uint(bP)%32) | bP
	goto g
a7:
	m.StepsLeft = b - 1
	dS = Fn3269(m, 1073741824)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		bU = aL
		bV = aM
		bW = aI
		bX = 0
		goto x
	}
	aN = dS
	goto a8
a9:
	ab = aN
	goto g
bb:
	D = 2
	aO = base.B2i32(C == 0)
	goto bc
bd:
	if aO != 0 {
		aa = D
		goto q
	}
	if C&2 != 0 {
		aa = D
		goto q
	}
	dX = *(*int32)(unsafe.Add(a, uint32(C)))
	if dX&31 != 10 {
		aa = D
		goto q
	}
	goto be
bf:
	m.StepsLeft = b - 1
	dZ = Fn3339(m, C)
	a = m.M
	b = m.StepsLeft
	bS = 1
	d0 = m.G1
	if d0 == bS {
		bU = C
		bV = D
		bW = aO
		bX = bS
		goto x
	}
	bT = dZ
	goto bg
bh:
	ab = aa
	goto g
ak:
	ee = *(*int32)(unsafe.Add(a, _consts[93]))
	aR = ee
	goto al
am:
	bY = 0
	m.StepsLeft = b - 1
	eg = Fn8625(m, E, aR, bY, bY)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		q = aR
		r = E
		s = ad
		t = 6
		goto a
	}
	bZ = eg
	goto an
ao:
	m.G0 = n + 32
	m.StepsLeft = b
	return F
}
func Fn6975(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, b4, b5, b6, b7, b8, x, b9, ca, cb, cc, cd, c, aK, ad, aL int32
	var y, ce, cf, cg, ch, ci, cj, ck, e, cl, cm, aM, cn, ae, d, co int32
	var cp, af, ag, aN, aO, aP, cq, aQ, cr, aR, f, C, cs, ah, ct, aS int32
	var aT, cu, cv, aU, aV, ai, p, cw, aW, aj, cx, aX, cy, cz, q, cA int32
	var cB, cC, aY, aZ, D, a0, a1, cD, cE, a2, cF, a3, E, cG, cH, ak int32
	var a4, a5, cI, cJ, a6, F, cK, cL, a7, a8, al, am, a9, cM, cN, ba int32
	var an, bb, ao, bc, bd, be, bf, G, H, g, cO, cP, bg, I, J, cQ int32
	var ap, cR, cS, cT, cU, cV, r, cW, cX, cY, cZ, c0, c1, aq, K, L int32
	var N, bh, bi, c2, c3, c4, c5, c6, c7, c8, ar, c9, da, as, bj, db int32
	var dc, dd, O, P, at, de, bk, bl, df, dg, h, dh, di, bm, Q, R int32
	var au, dj, bn, bo, bp, dk, bq, br, bs, bt, dl, bu, dm, dn, bv, bw int32
	var bx, by, do, dp, dq, dr, ds, dt, s, du, dv, dw, bz, dx, i, dy int32
	var bA, bB, av, dz, aw, dA, dB, z, dC, bC, bD, A, dD, dE, bE, S int32
	var T, dF, ax, dG, dH, dI, dJ, dK, t, dL, dM, dN, dO, dP, dQ, ay int32
	var U, V, W, bF, bG, dR, dS, dT, dU, dV, dW, dX, az, dY, dZ, aA int32
	var bH, d0, d1, d2, X, Y, aB, d3, bI, bJ, d4, d5, j, d6, d7, bK int32
	var Z, aa, aC, d8, bL, bM, bN, d9, bO, bP, bQ, bR, ea, bS, eb, ec int32
	var bT, bU, bV, bW, ed, ee, ef, eg, eh, ei, u, ej, ek, el, bX, em int32
	var v, en, bY, bZ, aD, eo, aE, ep, eq, ab, er, b0, ac, aF, aG, es int32
	var aH, aI, aJ, et, eu, ev, b1, b2, b3, ew, ex, ey, k, l, n, o int32
	var ez, eA, eB, eC, eD, eE, B, eF, eG, eH int32
	w = 0
	b4 = m.G1
	if b4 == 2 {
		goto j
	}
	c = l0
	aK = w
	ad = w
	aL = w
	y = w
k:
	ce = m.G1
	if ce == 2 {
		goto l
	}
	e = w
m:
	cl = m.G1
	if cl == 0 {
		goto n
	}
	ae = aK
	d = aL
o:
	co = m.G1
	if co == 0 {
		goto p
	}
	f = ae
	C = ad
q:
	cs = m.G1
	if cs == 0 {
		goto r
	}
	ai = C
	p = y
s:
	cw = m.G1
	if p != 0 {
		goto t
	}
	aW = 1
u:
	aj = 0
	cx = m.G1
	if base.B2i32(cx == aj)|base.B2i32(e == aj) != 0 {
		goto v
	}
	aX = aj
w:
	if aX != 0 {
		goto x
	}
	q = ai
y:
	cA = m.G1
	cB = m.G1
	if cB != 0 {
		goto z
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = 127
	aZ = int32(uint32(cC)>>22) & aY
	D = aZ
	a0 = base.B2i32(aZ != aY)
A:
	if a0 != 0 {
		goto B
	}
	a1 = 1
C:
	if a1 != 0 {
		goto D
	}
	E = D
E:
	cG = m.G1
	if cG == 0 {
		goto F
	}
	bd = E
	be = q
	bf = p
G:
	G = bd
	H = be
	g = bf
b:
	cO = m.G1
	if cO == 0 {
		goto H
	}
	I = G
	J = H
I:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
	i = I
K:
	dy = m.G1
	if dy == 0 {
		goto L
	}
	av = J
M:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
	z = av
O:
	dC = m.G1
	if dC == 0 {
		goto P
	}
	bC = i
	bD = z
	A = g
Q:
	dD = m.G1
	if dD == 0 {
		goto R
	}
	S = bC
	T = bD
S:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 4) != 0 {
		goto T
	}
	v = S
U:
	en = m.G1
	if en == 0 {
		goto V
	}
	aD = T
W:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 5) != 0 {
		goto X
	}
	ab = aD
Y:
	er = m.G1
	if ab != 0 {
		goto Z
	}
	b0 = 1
aa:
	if b0 == 0 {
		b1 = v
		b2 = ab
		b3 = A
		goto ab
	}
	ac = v
	aF = ab
	aG = A
e:
	es = m.G1
	if es == 0 {
		goto ac
	}
	aH = ac
	aI = aF
	aJ = aG
ad:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 6) != 0 {
		goto ae
	}
af:
	ev = m.G1
	if ev == 0 {
		goto ag
	}
	b1 = aH
	b2 = aI
	b3 = aJ
ab:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(e == 7) != 0 {
		goto ah
	}
ai:
	ey = m.G1
	if ey == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 20
	b8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	ca = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = b9
	aK = cd
	ad = ca
	aL = cb
	y = cc
	goto k
a:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = o
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 20
	m.StepsLeft = b
	return 0
l:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	e = ck
	goto m
n:
	cm = m.G0
	aM = cm - 96
	m.G0 = aM
	cn = *(*int32)(unsafe.Add(a, _consts[62]))
	ae = cn
	d = aM
	goto o
p:
	if ae == 0 {
		goto ak
	}
al:
	aR = *(*int32)(unsafe.Add(a, _consts[94]))
	f = aR
	C = base.B2i32(aR == 0)
	goto q
ak:
	cp = m.G0
	af = 16
	ag = cp - af
	m.G0 = ag
	aN = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	cq = *(*int32)(unsafe.Add(a, uint32(aO+af)))
	aQ = *(*int32)(unsafe.Add(a, uint32(cq+32)))
	m.G0 = ag + af
	cr = base.B2i32(base.B2i32(aQ == aP) == 0)
	if base.B2i32(aQ == aP) == 0 {
		bC = cr
		bD = ad
		A = y
		goto Q
	}
	goto al
r:
	if C != 0 {
		G = f
		H = C
		g = y
		goto b
	}
	ah = 12
	ct = *(*int32)(unsafe.Add(a, uint32(f+ah)))
	aS = *(*int32)(unsafe.Add(a, uint32(ct+ah)))
	aT = *(*int32)(unsafe.Add(a, uint32(c+ah)))
	cu = base.B2i32(aS != aT)
	if aS != aT {
		G = f
		H = cu
		g = y
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = 127
	aV = int32(uint32(cv)>>22) & aU
	ai = aV
	p = base.B2i32(aV != aU)
	goto s
t:
	aW = cw
	goto u
v:
	aX = aW
	goto w
x:
	m.StepsLeft = b - 1
	cy = Fn3568(m, f)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		k = f
		l = ai
		n = p
		o = 0
		goto a
	}
	q = cy
	goto y
z:
	D = f
	a0 = p
	goto A
B:
	a1 = cA
	goto C
D:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 1) != 0 {
		goto am
	}
	a3 = D
an:
	E = a3
	goto E
am:
	m.StepsLeft = b - 1
	cE = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cF = m.G1
	if cF == a2 {
		k = D
		l = q
		n = p
		o = a2
		goto a
	}
	a3 = cE
	goto an
F:
	cH = base.B2i32(E != q)
	if E != q {
		G = cH
		H = q
		g = p
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[94]))
	a4 = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	a5 = a4 + 16
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+1)))
	if cI&32 != 0 {
		goto ao
	}
	a6 = a5
ap:
	F = c + 16
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cK&32 != 0 {
		goto aq
	}
	a7 = F
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if a8 != 0 {
		goto as
	}
at:
	ao = 0
au:
	bc = base.B2i32(ao == 0)
	if ao == 0 {
		ac = ak
		aF = bc
		aG = F
		goto e
	}
	bd = ak
	be = bc
	bf = F
	goto G
ao:
	cJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = cJ
	goto ap
aq:
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	a7 = cL
	goto ar
as:
	al = a6
	am = a7
	a9 = a8
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	ba = cM - cN
	if ba != 0 {
		ao = ba
		goto au
	}
	an = 1
	bb = a9 - an
	if bb != 0 {
		al = al + an
		am = am + an
		a9 = bb
		goto av
	}
	goto at
H:
	cP = *(*int32)(unsafe.Add(a, _consts[95]))
	bg = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	I = cP
	J = bg
	goto I
J:
	ap = 0
	cR = m.G1
	if cR == 2 {
		goto aw
	}
	aq = J
	K = I
	L = 6
	N = 424
	bh = ap
	bi = ap
ax:
	c2 = m.G1
	if c2 == 2 {
		goto ay
	}
	ar = ap
az:
	c9 = m.G1
	if c9 == 0 {
		goto aA
	}
	O = aq
	P = bh
	at = bi
aB:
	de = m.G1
	bk = 0
	if base.B2i32(de == bk)|base.B2i32(ar == bk) != 0 {
		goto aC
	}
	h = O
aD:
	dh = m.G1
	di = m.G1
	if di != 0 {
		goto aE
	}
	bm = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if h&3 != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q&31 != 26 {
		goto c
	}
	if Q&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q & -131078
	bo = Q
	bp = bm
aF:
	dk = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	bq = bo
	br = bp
	bs = base.B2i32(dk&64 == 0)
aG:
	if bs != 0 {
		goto aH
	}
	bt = 1
aI:
	if bt != 0 {
		goto aJ
	}
aK:
	dn = m.G1
	if dn == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dx = m.G1
	if dx == 1 {
		k = I
		l = J
		n = g
		o = 2
		goto a
	}
	i = bz
	goto K
aw:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 24
	cV = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(r)))
	cX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aq = cW
	K = c1
	L = cX
	N = cY
	bh = cZ
	bi = c0
	goto ax
g:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = by
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = at
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 24
	bz = 0
	goto f
ay:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	ar = c8
	goto az
aA:
	da = m.G0
	as = da - 16
	m.G0 = as
	bj = 12
	db = *(*int32)(unsafe.Add(a, uint32(aq+28)))
	dc = *(*int32)(unsafe.Add(a, uint32(db+bj)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc+328)))
	O = dd
	P = as
	at = as + bj
	goto aB
aC:
	bl = 1
	m.StepsLeft = b - 1
	df = Fn4460(m, O, K, L, bl, N, at)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == bl {
		bv = O
		bw = L
		bx = N
		by = 0
		goto g
	}
	h = df
	goto aD
aE:
	bq = L
	br = N
	bs = K
	goto aG
c:
	R = int32(uint32(bm-12) >> 2)
	au = 127
	dj = base.B2i32(uint32(R) < uint32(au))
	if uint32(R) < uint32(au) {
		goto aM
	}
	bn = au
aN:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = bn<<19 | 1610612736
	bo = dj
	bp = R
	goto aF
aM:
	bn = R
	goto aN
aH:
	bt = dh
	goto aI
aJ:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(ar == 1) != 0 {
		goto aO
	}
aP:
	goto aK
aO:
	m.StepsLeft = b - 1
	Fn4461(m, h)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dm = m.G1
	if dm == bu {
		bv = h
		bw = bq
		bx = br
		by = bu
		goto g
	}
	goto aP
aL:
	m.G0 = P + 16
	bz = h
	goto f
L:
	bA = i + 12
	bB = 0
	base.MemoryFill(m, bA, bB, int32(408))
	base.MemoryFill(m, d, bB, int32(90))
	av = bA
	goto M
N:
	aw = 0
	m.StepsLeft = b - 1
	dA = Fn6969(m, i, c, aw, d, aw, aw)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		k = i
		l = av
		n = g
		o = 3
		goto a
	}
	z = dA
	goto O
P:
	if z != 0 {
		aH = i
		aI = z
		aJ = g
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = i
	ac = i
	aF = z
	aG = g
	goto e
R:
	dE = *(*int32)(unsafe.Add(a, _consts[95]))
	bE = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	S = dE
	T = bE
	goto S
T:
	ax = 0
	dG = m.G1
	if dG == 2 {
		goto aQ
	}
	ay = T
	U = S
	V = 6
	W = 424
	bF = ax
	bG = ax
aR:
	dR = m.G1
	if dR == 2 {
		goto aS
	}
	az = ax
aT:
	dY = m.G1
	if dY == 0 {
		goto aU
	}
	X = ay
	Y = bF
	aB = bG
aV:
	d3 = m.G1
	bI = 0
	if base.B2i32(d3 == bI)|base.B2i32(az == bI) != 0 {
		goto aW
	}
	j = X
aX:
	d6 = m.G1
	d7 = m.G1
	if d7 != 0 {
		goto aY
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if j&3 != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if Z&31 != 26 {
		goto d
	}
	if Z&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z & -131078
	bM = Z
	bN = bK
aZ:
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	bO = bM
	bP = bN
	bQ = base.B2i32(d9&64 == 0)
a0:
	if bQ != 0 {
		goto a1
	}
	bR = 1
a2:
	if bR != 0 {
		goto a3
	}
a4:
	ec = m.G1
	if ec == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	em = m.G1
	if em == 1 {
		k = S
		l = T
		n = A
		o = 4
		goto a
	}
	v = bX
	goto U
aQ:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 24
	dK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(t)))
	dM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(t)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ay = dL
	U = dQ
	V = dM
	W = dN
	bF = dO
	bG = dP
	goto aR
i:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bW
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bT
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aB
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 24
	bX = 0
	goto h
aS:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	az = dX
	goto aT
aU:
	dZ = m.G0
	aA = dZ - 16
	m.G0 = aA
	bH = 12
	d0 = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+bH)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+328)))
	X = d2
	Y = aA
	aB = aA + bH
	goto aV
aW:
	bJ = 1
	m.StepsLeft = b - 1
	d4 = Fn4460(m, X, U, V, bJ, W, aB)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == bJ {
		bT = X
		bU = V
		bV = W
		bW = 0
		goto i
	}
	j = d4
	goto aX
aY:
	bO = V
	bP = W
	bQ = U
	goto a0
d:
	aa = int32(uint32(bK-12) >> 2)
	aC = 127
	d8 = base.B2i32(uint32(aa) < uint32(aC))
	if uint32(aa) < uint32(aC) {
		goto a6
	}
	bL = aC
a7:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = bL<<19 | 1610612736
	bM = d8
	bN = aa
	goto aZ
a6:
	bL = aa
	goto a7
a1:
	bR = d6
	goto a2
a3:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(az == 1) != 0 {
		goto a8
	}
a9:
	goto a4
a8:
	m.StepsLeft = b - 1
	Fn4461(m, j)
	a = m.M
	b = m.StepsLeft
	bS = 1
	eb = m.G1
	if eb == bS {
		bT = j
		bU = bO
		bV = bP
		bW = bS
		goto i
	}
	goto a9
a5:
	m.G0 = Y + 16
	bX = j
	goto h
V:
	bY = v + 12
	bZ = 0
	base.MemoryFill(m, bY, bZ, int32(408))
	base.MemoryFill(m, d, bZ, int32(90))
	aD = bY
	goto W
X:
	aE = 0
	m.StepsLeft = b - 1
	ep = Fn6969(m, v, c, aE, d, aE, aE)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		k = v
		l = aD
		n = A
		o = 5
		goto a
	}
	ab = ep
	goto Y
Z:
	b0 = er
	goto aa
ac:
	m.G0 = d + 96
	m.StepsLeft = b
	return ac
ae:
	m.StepsLeft = b - 1
	Fn6970(m, c, 0, d)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		k = aH
		l = aI
		n = aJ
		o = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	Fn6970(m, c, 0, d)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		k = b1
		l = b2
		n = b3
		o = 7
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, a9, ba, bb, bc, bd, g, be, bf, bg, bh, bi, bj, bk, bl, j int32
	var s, t, f, c, N, ai, O, bm, bn, bo, bp, bq, br, bs, u, bt int32
	var bu, d, v, aj, w, e, bv, bw, P, ak, n, al, am, an, ao, ap int32
	var bx, aq, ar, as, by, at, au, bz, bA, x, k, av, y, aw, ax, z int32
	var ay, A, h, B, Q, az, aA, C, bB, aB, aC, R, S, aD, aE, aF int32
	var aG, aH, D, E, bC, F, G, H, bD, aI, bE, bF, I, bG, bH, aJ int32
	var bI, aK, bJ, bK, aL, J, o, K, bL, bM, bN, p, T, aM, U, aN int32
	var aO, bO, aP, bP, bQ, bR, V, aQ, W, aR, aS, bS, aT, aU, aV, X int32
	var aW, aX, aY, bT, bU, Y, bV, Z, bW, bX, bY, bZ, b0, aZ, b1, b2 int32
	var q, a0, b3, b4, b5, b6, b7, b8, b9, aa, ca, cb, a1, r, a2, cc int32
	var cd, a3, ce, cf, cg, ch, ab, ci, a4, cj, ck, a5, a6, cl, cm, cn int32
	var co, cp, cq, a7, cr, cs, ct, cu, cv, cw, ac, ad, ae, af, ag, ah int32
	var cx, cy, cz, cA, cB, cC, i, cD, cE, cF int32
	var L, a8 int64
	l = 0
	a9 = m.G1
	if a9 == 2 {
		goto e
	}
	j = l0
	s = l1
	t = l2
	f = l3
	c = l4
	N = l
	ai = l
	O = l
f:
	bm = m.G1
	if bm == 2 {
		goto g
	}
	u = l
h:
	bt = m.G1
	if bt == 0 {
		goto i
	}
	aj = l
	w = N
	e = ai
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	F = c
	G = w
	H = O
l:
	bD = m.G1
	aI = 0
	if base.B2i32(bD == aI)|base.B2i32(u == aI) != 0 {
		goto m
	}
	I = F
n:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(u == 1) != 0 {
		goto o
	}
	aK = H
p:
	bJ = m.G1
	if bJ == 0 {
		goto q
	}
	aL = G
r:
	J = I
	o = aL
	K = aK
s:
	bL = m.G1
	if bL == 0 {
		goto t
	}
	X = j
	aW = f
	aX = J
	aY = o
u:
	bT = m.G1
	if bT == 0 {
		goto v
	}
	Y = X
w:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(u == 2) != 0 {
		goto x
	}
y:
	cv = m.G1
	if cv == 0 {
		goto z
	}
A:
	cw = m.G1
	if cw == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 32
	bd = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+28))
	j = be
	s = bf
	t = bg
	f = bh
	c = bi
	N = bj
	ai = bk
	O = bl
	goto f
b:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = ah
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ag
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 32
	m.StepsLeft = b
	return 0
g:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	u = bs
	goto h
i:
	bu = m.G0
	d = bu - 80
	m.G0 = d
	L = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = v
	aj = base.B2i32(c == v)
	w = v
	e = d
	goto j
k:
	if aj != 0 {
		D = w
		E = O
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j+12)))
	P = bw + 1
	ak = 4
	if P <= ak {
		goto C
	}
	n = P
D:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al == 0 {
		goto E
	}
	if n <= al {
		goto F
	}
	ap = c + 8
	bx = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = n << 2
	m.StepsLeft = b - 1
	ar = Fn9851(m, bx, aq)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar
	as = c + 12
	by = *(*int32)(unsafe.Add(a, uint32(as)))
	m.StepsLeft = b - 1
	at = Fn9851(m, by, aq)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = at
G:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
F:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = P
	x = 0
H:
	if x != 0 {
		J = c
		o = w
		K = x
		goto s
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if k <= 0 {
		D = k
		E = x
		goto c
	}
	av = k & 3
	y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ax = 0
	if 4 <= uint32(k) {
		goto I
	}
	aB = ax
J:
	aC = aB << 2
	R = aw + aC
	S = aC + y
	aD = av
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aE
	*(*int32)(unsafe.Add(a, uint32(S))) = aE
	aF = 4
	aG = S + aF
	aH = aD - 1
	if aH != 0 {
		R = R + aF
		S = aG
		aD = aH
		goto K
	}
	D = aG
	E = y
c:
	bC = *(*int32)(unsafe.Add(a, uint32(j+60)))
	F = bC
	G = D
	H = E
	goto l
C:
	n = ak
	goto D
a:
	au = c + 8
	bz = *(*int32)(unsafe.Add(a, uint32(au)))
	m.StepsLeft = b - 1
	Fn9849(m, bz)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b - 1
	Fn9849(m, bA)
	a = m.M
	b = m.StepsLeft
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(au))) = a8
	*(*int64)(unsafe.Add(a, uint32(c))) = a8
	x = -5
	goto H
E:
	am = n << 2
	m.StepsLeft = b - 1
	an = Fn9848(m, am)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+8))) = an
	m.StepsLeft = b - 1
	ao = Fn9848(m, am)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ao
	if an == 0 {
		goto a
	}
	if ao != 0 {
		goto G
	}
	goto a
I:
	z = 0
	ay = ax
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = z + aw
	h = -1
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	B = z + y
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(A+Q))) = h
	*(*int32)(unsafe.Add(a, uint32(B+Q))) = h
	az = 8
	*(*int32)(unsafe.Add(a, uint32(A+az))) = h
	*(*int32)(unsafe.Add(a, uint32(B+az))) = h
	aA = 12
	*(*int32)(unsafe.Add(a, uint32(A+aA))) = h
	*(*int32)(unsafe.Add(a, uint32(B+aA))) = h
	C = ay + Q
	bB = base.B2i32(k&2147483644 != C)
	if k&2147483644 != C {
		z = z + 16
		ay = C
		goto L
	}
	if av == 0 {
		D = bB
		E = y
		goto c
	}
	aB = C
	goto J
m:
	m.StepsLeft = b - 1
	bE = Fn7105(m, F, s, f, t)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		ac = j
		ad = f
		ae = F
		af = G
		ag = H
		ah = 0
		goto b
	}
	I = bE
	goto n
o:
	m.StepsLeft = b - 1
	bH = Fn7136(m, j, s, t, f, I, e)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bI = m.G1
	if bI == aJ {
		ac = j
		ad = f
		ae = I
		af = G
		ag = H
		ah = aJ
		goto b
	}
	aK = bH
	goto p
q:
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = bK
	goto r
t:
	m.StepsLeft = b - 1
	Fn9849(m, o)
	a = m.M
	b = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(e)+60))
	m.StepsLeft = b - 1
	Fn9849(m, bM)
	a = m.M
	b = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(e)+68))
	m.StepsLeft = b - 1
	Fn9849(m, bN)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if p != 0 {
		goto M
	}
	aT = f
	aU = J
	aV = o
N:
	*(*int64)(unsafe.Add(a, uint32(e)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = 0
	X = base.B2i32(K != -1100)
	aW = aT
	aX = aU
	aY = aV
	goto u
M:
	T = p + 4
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	if aM != 0 {
		goto O
	}
	aR = J
	aS = o
P:
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn9849(m, bS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, p)
	a = m.M
	b = m.StepsLeft
	aT = T
	aU = aR
	aV = aS
	goto N
O:
	U = 12
	aN = 0
	aO = aM
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	aP = U + bO
	bP = *(*int32)(unsafe.Add(a, uint32(aP-12)))
	if 0 <= bP {
		goto R
	}
	V = aO
S:
	aQ = U + 16
	W = aN + 1
	if uint32(W) < uint32(V) {
		U = aQ
		aN = W
		aO = V
		goto Q
	}
	aR = aQ
	aS = W
	goto P
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.StepsLeft = b - 1
	Fn9849(m, bQ)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	V = bR
	goto S
v:
	if X != 0 {
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+36))
	Y = bU
	goto w
x:
	Z = 0
	bW = m.G1
	if bW == 2 {
		goto T
	}
	q = Y
	a0 = Z
U:
	b3 = m.G1
	if b3 == 2 {
		goto V
	}
	aa = Z
W:
	ca = m.G1
	if ca == 0 {
		goto X
	}
	r = a0
	a2 = Z
Y:
	cc = m.G1
	if cc == 0 {
		goto Z
	}
aa:
	cd = m.G1
	a3 = 0
	if base.B2i32(cd == a3)|base.B2i32(aa == a3) != 0 {
		goto ab
	}
ac:
	cf = m.G1
	if cf == 0 {
		goto ad
	}
ae:
	cg = m.G1
	if cg == 0 {
		goto af
	}
	ab = r
ag:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(aa == 1) != 0 {
		goto ah
	}
ai:
	ck = m.G1
	if ck == 0 {
		goto aj
	}
ak:
	cu = m.G1
	if cu == 1 {
		ac = Y
		ad = aW
		ae = aX
		af = aY
		ag = K
		ah = 2
		goto b
	}
	goto y
T:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	q = b1
	a0 = b2
	goto U
d:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = a6
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = q
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = a5
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	goto ak
V:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aa = b9
	goto W
X:
	cb = m.G0
	a1 = cb - 16
	m.G0 = a1
	r = a1
	a2 = base.B2i32(4294967287 < uint32(q-9))
	goto Y
Z:
	if a2 != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4013(m, 16905361, r)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		a5 = r
		a6 = 0
		goto d
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	ch = Fn4127(m)
	a = m.M
	b = m.StepsLeft
	ab = ch
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4142(m, ab, q)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cj = m.G1
	if cj == a4 {
		a5 = ab
		a6 = a4
		goto d
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.G0 = e + 80
	m.StepsLeft = b
	return K
}
func Fn7484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var G, c, H, j, I, J, s, t, K, k, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, u, aP, ab, aQ, ac, aR, ad int32
	var g, v, ae, w, l, n, o, af, ag, ah, ai, aj, x, y, z, A int32
	var p, ak, al, am, B, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, C, e, q, d, D, aB, aS, h, aT, aC, aU, aD, aV int32
	var aE, E, aF, f, i, r, aG, aW, aH, aX, aI, aY, aJ, F, aK, aL int32
	var aM, aN, aO int32
	_ = aS
	G = 0
	if uint32(l1) < 4 {
		goto j
	}
	c = l0 & 3
	switch c - 1 {
	case 0:
		goto k
	case 1:
		ab = G
		goto b
	case 2:
		ac = G
		goto c
	default:
	}
	H = 4
	j = l1 - H
	if j&H != 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = int32(uint32(I*-862048943)>>15) | I*1520566272 ^ l2
	s = l0 + 4
	t = int32(uint32(J*461845907)>>21) | J*967612416
	K = j
m:
	if uint32(j) < 4 {
		f = s
		i = t
		r = j
		goto a
	}
	k = s
	L = t
	N = K
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(k+4)))
	P = -862048943
	Q = 15
	R = 1520566272
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	T = int32(uint32(S*P)>>(uint(Q)%32)) | S*R ^ L
	U = 461845907
	V = 21
	W = 967612416
	X = int32(uint32(O*P)>>(uint(Q)%32)) | O*R ^ (int32(uint32(T*U)>>(uint(V)%32)) | T*W)
	Y = int32(uint32(X*U)>>(uint(V)%32)) | X*W
	Z = 8
	aa = k + Z
	u = N - Z
	if 3 < uint32(u) {
		k = aa
		L = Y
		N = u
		goto n
	}
	f = aa
	i = Y
	r = u
a:
	aG = 0
	switch r - 1 {
	case 0:
		aI = aG
		goto d
	case 1:
		aH = aG
		goto e
	case 2:
		goto o
	default:
		aK = i
	}
p:
	aL = l1 ^ aK
	aM = 16
	aN = (int32(uint32(aL)>>(uint(aM)%32)) ^ aL) * -2048144789
	aO = (int32(uint32(aN)>>13) ^ aN) * -1028477387
	m.StepsLeft = b
	return int32(uint32(aO)>>(uint(aM)%32)) ^ aO
f:
	aK = (aJ ^ F - base.I32_rotl(F, int32(7))) * 461845907
	goto p
j:
	f = l0
	i = l2
	r = l1
	goto a
c:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ad = 3
	g = c << (uint(ad) % 32)
	v = (ac | aR) << (uint(g) % 32)
	ae = 4
	w = ae - c
	l = w << (uint(ad) % 32)
	n = l0 + w
	o = l1 - w
	if uint32(o) < uint32(ae) {
		e = n
		q = l2
		d = o
		D = v
		goto g
	}
	af = l1 + c
	if af&4 == 0 {
		goto q
	}
	x = n
	y = l2
	z = o
	A = v
r:
	if af&-4 == 8 {
		e = x
		q = y
		d = z
		D = A
		goto g
	}
	p = x
	ak = y
	al = z
	am = A
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(p+4)))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	ao = int32(int64(B<<(uint(l)%32)) | int64(int32(uint32(an)>>(uint(g)%32))))
	ap = -862048943
	aq = 15
	ar = 1520566272
	as = int32(int64(int32(uint32(am)>>(uint(g)%32))) | int64(an<<(uint(l)%32)))
	at = int32(uint32(as*ap)>>(uint(aq)%32)) | as*ar ^ ak
	au = 461845907
	av = 21
	aw = 967612416
	ax = int32(uint32(ao*ap)>>(uint(aq)%32)) | ao*ar ^ (int32(uint32(at*au)>>(uint(av)%32)) | at*aw)
	ay = int32(uint32(ax*au)>>(uint(av)%32)) | ax*aw
	az = 8
	aA = p + az
	C = al - az
	if 3 < uint32(C) {
		p = aA
		ak = ay
		al = C
		am = B
		goto s
	}
	e = aA
	q = ay
	d = C
	D = B
g:
	aB = 0
	aS = base.B2i32(uint32(d) < uint32(c))
	if uint32(d) < uint32(c) {
		goto t
	}
	h = c
u:
	switch h - 1 {
	case 0:
		aD = aB
		goto h
	case 1:
		aC = aB
		goto i
	case 2:
		goto v
	default:
		aE = h
	}
w:
	E = int32(int64(aE<<(uint(l)%32)) | int64(int32(uint32(D)>>(uint(g)%32))))
	if uint32(d) < uint32(c) {
		aJ = q
		F = E
		goto f
	}
	aF = E*1520566272 | int32(uint32(E*-862048943)>>15) ^ q
	f = e + h
	i = int32(uint32(aF*461845907)>>21) | aF*967612416
	r = d - h
	goto a
b:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	ac = aQ<<8 | ab
	goto c
k:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	ab = aP << 16
	goto b
l:
	s = l0
	t = l2
	K = l1
	goto m
q:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = int32(int64(int32(uint32(v)>>(uint(g)%32))) | int64(ag<<(uint(l)%32)))
	ai = int32(uint32(ah*-862048943)>>15) | ah*1520566272 ^ l2
	aj = 4
	x = n + aj
	y = int32(uint32(ai*461845907)>>21) | ai*967612416
	z = o - aj
	A = ag
	goto r
t:
	h = d
	goto u
h:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aE = aD | aV
	goto w
i:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	aD = aU<<8 | aC
	goto h
v:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	aC = aT << 16
	goto i
d:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aJ = i
	F = aI | aY
	goto f
e:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	aI = aX<<8 | aH
	goto d
o:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	aH = aW << 16
	goto e
}
func Fn7647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aK, aL, aM, aN, aO, l, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var c, d, f, ar, W, X, Y, Z, aa, aY, aZ, a0, a1, a2, a3, a4 int32
	var q, a5, a6, L, a7, e, I, J, ab, ac, ad, a8, as, g, h, D int32
	var i, E, j, a9, N, at, ae, ba, au, af, ag, r, bb, av, bc, bd int32
	var k, be, O, aw, bf, bg, ah, ai, bh, ax, s, bi, P, bj, bk, ay int32
	var bl, Q, bm, bn, aj, az, aA, aB, aC, bo, aD, ak, u, bp, al, aE int32
	var R, bq, aF, aG, aH, am, S, F, G, br, n, o, bs, bt, bu, an int32
	var bv, ao, bw, bx, T, by, bz, bA, ap, bB, bC, H, U, bD, bE, bF int32
	var K, bG, bH, V, bI, bJ, bK, bL, bM, bN, aI, bO, aJ, aq, bP, v int32
	var w, x, y, z, A, B, C, bQ, bR, bS, bT, bU, bV, p, bW, bX int32
	var bY int32
	_ = bJ
	t = 0
	aK = m.G1
	if aK == 2 {
		goto f
	}
	c = l0
	d = l1
	f = l2
	ar = t
	W = t
	X = t
	Y = t
	Z = t
	aa = t
g:
	aY = m.G1
	if aY == 2 {
		goto h
	}
	q = t
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	L = ar
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	e = X
	I = Z
	J = aa
m:
	ab = L
	ac = W
	ad = Y
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = m.G1
	if a8 != 0 {
		goto n
	}
	as = e
o:
	h = as
	i = ac
	j = ad
	g = h
	D = i
	E = j
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	af = g
	ag = D
	r = E
q:
	bb = m.G1
	av = 0
	if base.B2i32(bb == av)|base.B2i32(q == av) != 0 {
		goto r
	}
	k = ag
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	ah = af
	ai = k
u:
	bh = m.G1
	if J&base.B2i32(bh == 0) != 0 {
		ak = ah
		u = ai
		goto d
	}
	ax = ah
	s = ai
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = m.G1
	if bi != 0 {
		goto w
	}
	P = c + s
x:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(q == 1) != 0 {
		goto y
	}
	Q = P
z:
	bm = m.G1
	if bm == 0 {
		goto A
	}
	aB = Q
	aC = s
B:
	bo = m.G1
	if bo != 0 {
		goto C
	}
	aD = 0
D:
	ak = aB
	u = aD
d:
	bp = m.G1
	if bp == 0 {
		goto E
	}
	aE = ak
	R = r
F:
	bq = m.G1
	if bq == 0 {
		goto G
	}
	aG = aE
	aH = u
	am = e
	S = R
	F = I
	G = J
H:
	br = m.G1
	if br == 0 {
		goto I
	}
	n = aG
	o = aH
J:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(q == 2) != 0 {
		goto K
	}
	an = am
L:
	bv = m.G1
	if bv != 0 {
		goto M
	}
	ao = base.B2i32(an <= 0)
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	T = ao
P:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(q == 3) != 0 {
		goto Q
	}
	ap = T
R:
	bB = m.G1
	if bB == 0 {
		goto S
	}
	H = ap
	U = S
T:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(q == 4) != 0 {
		goto U
	}
	K = U
V:
	bG = m.G1
	if bG == 0 {
		goto W
	}
	V = d
X:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(q == 5) != 0 {
		goto Y
	}
Z:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(q == 6) != 0 {
		goto aa
	}
	aI = c
ab:
	bO = m.G1
	if bO != 0 {
		goto ac
	}
	aJ = base.B2i32(0 < aI)
ad:
	aq = aJ
e:
	bP = m.G1
	if bP == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 36
	aO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = aP
	d = aX
	f = aQ
	ar = aR
	W = aS
	X = aT
	Y = aU
	Z = aV
	aa = aW
	goto g
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = C
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = B
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 36
	m.StepsLeft = b
	return 0
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	q = a4
	goto i
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	L = base.B2i32(1 < a6)
	goto k
l:
	if L != 0 {
		aG = L
		aH = W
		am = X
		S = Y
		F = Z
		G = aa
		goto H
	}
	e = d - 1
	I = c + d
	J = base.B2i32(uint32(d) < 2)
	goto m
n:
	as = ab
	goto o
p:
	N = c + g
	at = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if at != 255 {
		au = at + 1
		*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(au)
		af = au
		ag = N
		r = g
		goto q
	}
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ae)
	ba = base.B2i32(ae < g)
	if ae < g {
		h = g - 1
		i = ba
		j = g
		g = h
		D = i
		E = j
		goto b
	}
	m.StepsLeft = b
	return 2
r:
	m.StepsLeft = b - 1
	bc = Fn3609(m, c, I, f)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		v = d
		w = af
		x = ag
		y = e
		z = r
		A = I
		B = J
		C = 0
		goto a
	}
	k = bc
	goto s
t:
	if 0 < k {
		goto af
	}
	bf = base.B2i32(k != -1)
	if k != -1 {
		h = e
		i = bf
		j = r
		g = h
		D = i
		E = j
		goto b
	}
	bg = base.B2i32(e <= r)
	if e <= r {
		h = e
		i = bg
		j = r
		g = h
		D = i
		E = j
		goto b
	}
	ah = e
	ai = e
	goto u
af:
	if d == k {
		goto ag
	}
	O = d - k
	if O == 0 {
		h = e
		i = k
		j = O
		g = h
		D = i
		E = j
		goto b
	}
	aw = c + k
	base.MemoryFill(m, aw, int32(255), O)
	ab = aw
	ac = k
	ad = O
	goto c
ag:
	m.StepsLeft = b
	return 1
w:
	P = ax
	goto x
y:
	m.StepsLeft = b - 1
	bk = Fn3609(m, c, P, f)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bl = m.G1
	if bl == ay {
		v = d
		w = P
		x = s
		y = e
		z = r
		A = I
		B = J
		C = ay
		goto a
	}
	Q = bk
	goto z
A:
	bn = base.B2i32(Q != -1)
	if Q != -1 {
		ak = bn
		u = s
		goto d
	}
	aj = 1
	az = base.B2i32(aj < s)
	aA = s - aj
	if aj < s {
		ax = az
		s = aA
		goto v
	}
	aB = az
	aC = aA
	goto B
C:
	aD = aC
	goto D
E:
	al = u ^ -1 + d
	if al == 0 {
		h = e
		i = u
		j = al
		g = h
		D = i
		E = j
		goto b
	}
	aE = e
	R = al
	goto F
G:
	aF = c + u + 1
	base.MemoryFill(m, aF, int32(255), R)
	ab = aF
	ac = u
	ad = R
	goto c
I:
	n = c + d
	o = 0
	goto J
K:
	m.StepsLeft = b - 1
	bt = Fn3609(m, c, n, f)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		v = d
		w = n
		x = o
		y = am
		z = S
		A = F
		B = G
		C = 2
		goto a
	}
	an = bt
	goto L
M:
	ao = an
	goto N
O:
	if ao != 0 {
		aq = o
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f+20)))
	T = bx
	goto P
Q:
	m.StepsLeft = b - 1
	bz = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, n, f)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		v = d
		w = n
		x = o
		y = T
		z = S
		A = F
		B = G
		C = 3
		goto a
	}
	ap = bz
	goto R
S:
	bC = *(*int32)(unsafe.Add(a, uint32(f+24)))
	H = ap + 1
	U = bC
	goto T
U:
	m.StepsLeft = b - 1
	bE = m.T0[U].(func(*base.Module, int32, int32) int32)(m, H, f)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		v = d
		w = n
		x = o
		y = H
		z = U
		A = F
		B = G
		C = 4
		goto a
	}
	K = bE
	goto V
W:
	if K == 0 {
		aq = o
		goto e
	}
	if d == K {
		bH = *(*int32)(unsafe.Add(a, uint32(f+28)))
		V = bH
		goto X
	}
	m.StepsLeft = b
	return 2
Y:
	m.StepsLeft = b - 1
	bJ = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, H, c, f)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		v = V
		w = n
		x = o
		y = H
		z = K
		A = F
		B = G
		C = 5
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	bM = Fn3609(m, c, n, f)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		v = V
		w = n
		x = o
		y = H
		z = K
		A = F
		B = G
		C = 6
		goto a
	}
	aI = bM
	goto ab
ac:
	aJ = o
	goto ad
ae:
	m.StepsLeft = b
	return aq
}
func Fn7673(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, bA, bB, bC, bD, bE, t, bF, bG, bH, bI, bJ, bK, bL, bM, b int32
	var G, B, aM, x, y, z, g, bN, bO, bP, bQ, bR, bS, bT, h, bU int32
	var H, bV, aN, aO, av, aP, aQ, bW, bX, aw, ax, N, ay, bY, aR, az int32
	var bZ, aS, aA, b0, b1, b2, b3, b4, aT, b5, b6, aU, aV, b7, b8, b9 int32
	var ca, cb, cc, cd, aW, ce, cf, O, cg, aB, aX, ch, ci, aC, aD, P int32
	var cj, aY, ck, cl, aE, cm, aZ, cn, co, a0, Q, cp, cq, cr, cs, ct int32
	var cu, cv, a1, cw, cx, cy, aF, cz, R, cA, cB, a2, a3, S, T, cC int32
	var a4, cD, cE, a5, cF, a6, U, cG, a7, a8, cH, cI, V, aG, a9, cJ int32
	var ba, cK, W, A, C, D, d, E, cL, X, cM, bb, bc, Y, Z, cN int32
	var bd, cO, cP, cQ, be, aa, cR, bf, bg, cS, cT, aH, cU, cV, cW, bh int32
	var ab, ac, ad, cX, cY, cZ, aI, c0, c1, bi, bj, I, bk, aJ, c2, bl int32
	var bm, bn, bo, bp, c3, e, u, v, bq, f, J, c4, br, aK, c5, c6 int32
	var c7, F, c8, c9, ae, da, db, dc, K, dd, de, af, ag, df, dg, dh int32
	var ah, di, bs, ai, aj, ak, al, am, an, dj, dk, dl, bt, aL, bu, bv int32
	var bw, bx, by, bz, dm, L, ao, ap, aq, ar, as, at, au, dn, do, dp int32
	var i, j, k, l, n, o, p, q, r, dq, dr, ds, dt, du, dv, w int32
	var dw, dx, dy int32
	s = 0
	bA = m.G1
	if bA == 2 {
		goto i
	}
	b = l0
	G = s
	B = s
	aM = s
	x = s
	y = s
	z = s
	g = s
j:
	bN = m.G1
	if bN == 2 {
		goto k
	}
	h = s
l:
	bU = m.G1
	if bU != 0 {
		goto m
	}
	H = base.B2i32(b == 0)
n:
	bV = m.G1
	if bV == 0 {
		goto o
	}
	N = G
	ay = H
p:
	bY = m.G1
	if N != 0 {
		goto q
	}
	aR = 1
r:
	az = 0
	bZ = m.G1
	if base.B2i32(bZ == az)|base.B2i32(h == az) != 0 {
		goto s
	}
	aS = az
t:
	if aS != 0 {
		goto u
	}
	R = N
v:
	cA = m.G1
	if cA == 0 {
		goto w
	}
	S = B
	T = ay
x:
	cC = m.G1
	if S != 0 {
		goto y
	}
	a4 = 1
z:
	if a4 != 0 {
		goto A
	}
	U = T
B:
	cG = m.G1
	if cG == 0 {
		goto C
	}
	W = R
	A = S
	C = U
	D = x
	d = y
	E = z
D:
	cL = m.G1
	if cL == 0 {
		goto E
	}
	X = W
F:
	cM = m.G1
	if cM == 0 {
		goto G
	}
	Y = X
	Z = D
H:
	cN = m.G1
	if Z != 0 {
		goto I
	}
	bd = 1
J:
	if bd != 0 {
		goto K
	}
	aa = Y
L:
	cR = m.G1
	if cR == 0 {
		goto M
	}
	ab = aa
	ac = A
	ad = Z
N:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	aI = ab
P:
	c0 = m.G1
	if c0 == 0 {
		goto Q
	}
	bj = ac
R:
	I = aI
	bk = bj
	aJ = ad
S:
	c2 = m.G1
	if c2 == 0 {
		goto T
	}
	bm = bk
U:
	bn = I
	bo = bm
	bp = aJ
V:
	c3 = m.G1
	if c3 == 0 {
		goto W
	}
	e = bn
	u = E
	v = g
X:
	bq = bo
	f = C
	J = bp
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c4 = m.G1
	if c4 == 0 {
		goto Z
	}
	aK = bq
aa:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
	F = aK
ac:
	c8 = m.G1
	if c8 == 0 {
		goto ad
	}
	ae = J
ae:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(h == 5) != 0 {
		goto af
	}
	K = ae
ag:
	dd = m.G1
	if dd == 0 {
		goto ah
	}
	af = F
	ag = f
ai:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(h == 6) != 0 {
		goto aj
	}
	ah = af
ak:
	di = m.G1
	if ah != 0 {
		goto al
	}
	bs = 1
am:
	if bs == 0 {
		bq = ah
		f = ag
		J = K
		goto Y
	}
	ai = e
	aj = ah
	ak = ag
	al = K
	am = u
	an = v
e:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(h == 7) != 0 {
		goto an
	}
	bt = b
ao:
	aL = bt
	bu = ai
	bv = aj
	bw = ak
	bx = al
	by = am
	bz = an
ap:
	dm = m.G1
	if dm == 0 {
		goto aq
	}
	L = aL
	ao = bu
	ap = bv
	aq = bw
	ar = bx
	as = d
	at = by
	au = bz
b:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 8) != 0 {
		goto ar
	}
as:
	dp = m.G1
	if dp == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 32
	bE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = bF
	G = bM
	B = bG
	aM = bH
	x = bI
	y = bJ
	z = bK
	g = bL
	goto j
a:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = r
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = q
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 32
	m.StepsLeft = c
	return 0
k:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	h = bT
	goto l
m:
	H = aM
	goto n
o:
	if H != 0 {
		L = b
		ao = G
		ap = B
		aq = H
		ar = x
		as = y
		at = z
		au = g
		goto b
	}
	if b&3 != 0 {
		L = b
		ao = G
		ap = B
		aq = H
		ar = x
		as = y
		at = z
		au = g
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	aO = base.B2i32(aN&31 != 5)
	if aN&31 != 5 {
		L = b
		ao = G
		ap = B
		aq = aO
		ar = x
		as = y
		at = z
		au = g
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[97]))
	if av != 0 {
		ax = av
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, _consts[98]))
	if aP < 0 {
		ax = av
		goto f
	}
	aQ = aP & 16777215
	bW = *(*int32)(unsafe.Add(a, _consts[6]))
	if aQ < bW {
		goto au
	}
	aw = 0
av:
	*(*int32)(unsafe.Add(a, _consts[97])) = aw
	ax = aw
f:
	N = ax
	ay = aO
	goto p
au:
	bX = *(*int32)(unsafe.Add(a, uint32(aQ<<4)+uint32(_consts[7])))
	aw = bX
	goto av
q:
	aR = bY
	goto r
s:
	aS = aR
	goto t
u:
	aA = 0
	b0 = m.G1
	if b0 == 2 {
		goto aw
	}
	aU = aA
	aV = aA
ax:
	b7 = m.G1
	if b7 == 2 {
		goto ay
	}
	aW = aA
az:
	ce = m.G1
	if ce == 0 {
		goto aA
	}
	O = aV
aB:
	cg = m.G1
	if cg == 0 {
		goto aC
	}
	aD = aU
	P = O
aD:
	cj = m.G1
	aY = 0
	if base.B2i32(cj == aY)|base.B2i32(aW == aY) != 0 {
		goto aE
	}
	aE = aD
aF:
	cm = m.G1
	if cm == 0 {
		goto aG
	}
	a0 = P
aH:
	Q = a0
c:
	cp = m.G1
	if cp == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cz = m.G1
	if cz == 1 {
		i = b
		j = N
		k = B
		l = ay
		n = x
		o = y
		p = z
		q = g
		r = 0
		goto a
	}
	R = aF
	goto v
aw:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aU = b6
	aV = b5
	goto ax
aJ:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = P
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aD
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 8
	aF = 0
	goto d
ay:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aW = cd
	goto az
aA:
	cf = *(*int32)(unsafe.Add(a, _consts[80]))
	O = cf
	goto aB
aC:
	if O != 0 {
		Q = O
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, _consts[81]))
	if !(0 <= aB) {
		aD = aB
		P = 0
		goto aD
	}
	aX = aB & 16777215
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	if aX < ch {
		goto aK
	}
	aC = 0
aL:
	*(*int32)(unsafe.Add(a, _consts[80])) = aC
	aF = aC
	goto d
aK:
	ci = *(*int32)(unsafe.Add(a, uint32(aX<<4)+uint32(_consts[7])))
	aC = ci
	goto aL
aE:
	m.StepsLeft = c - 1
	ck = Fn3614(m)
	a = m.M
	c = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto aJ
	}
	aE = ck
	goto aF
aG:
	if aE < 0 {
		Q = P
		goto c
	}
	aZ = aE & 16777215
	cn = *(*int32)(unsafe.Add(a, _consts[6]))
	if cn <= aZ {
		Q = 0
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(aZ<<4)+uint32(_consts[7])))
	a0 = co
	goto aH
aI:
	aF = Q
	goto d
w:
	cB = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = 127
	a3 = int32(uint32(cB)>>22) & a2
	S = base.B2i32(a3 != a2)
	T = a3
	goto x
y:
	a4 = cC
	goto z
A:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(h == 1) != 0 {
		goto aM
	}
	a6 = T
aN:
	U = a6
	goto B
aM:
	m.StepsLeft = c - 1
	cE = Fn3568(m, b)
	a = m.M
	c = m.StepsLeft
	a5 = 1
	cF = m.G1
	if cF == a5 {
		i = b
		j = R
		k = S
		l = T
		n = x
		o = y
		p = z
		q = g
		r = a5
		goto a
	}
	a6 = cE
	goto aN
C:
	a7 = 0
	if U < a7 {
		V = a7
		goto g
	}
	a8 = U & 16777215
	cH = *(*int32)(unsafe.Add(a, _consts[6]))
	if cH <= a8 {
		V = 0
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a8<<4)+uint32(_consts[7])))
	V = cI
g:
	aG = b + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a9&8192 != 0 {
		goto aO
	}
	ba = aG
aP:
	cK = *(*int32)(unsafe.Add(a, uint32(b+12)))
	W = base.B2i32(R == V)
	A = aG
	C = ba
	D = a9
	d = V
	E = cK
	goto D
aO:
	cJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	ba = cJ
	goto aP
E:
	if W != 0 {
		bn = W
		bo = A
		bp = D
		goto V
	}
	X = D & 3145728
	goto F
G:
	if X != 0 {
		I = X
		bk = A
		aJ = D
		goto S
	}
	bb = 127
	bc = int32(uint32(D)>>22) & bb
	Y = bc
	Z = base.B2i32(bc != bb)
	goto H
I:
	bd = cN
	goto J
K:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(h == 2) != 0 {
		goto aQ
	}
	be = Y
aR:
	aa = be
	goto L
aQ:
	m.StepsLeft = c - 1
	cP = Fn3568(m, b)
	a = m.M
	c = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		i = b
		j = Y
		k = A
		l = C
		n = Z
		o = d
		p = E
		q = g
		r = 2
		goto a
	}
	be = cP
	goto aR
M:
	bf = 0
	if aa < bf {
		aH = bf
		goto h
	}
	bg = aa & 16777215
	cS = *(*int32)(unsafe.Add(a, _consts[6]))
	if cS <= bg {
		aH = 0
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bg<<4)+uint32(_consts[7])))
	aH = cT
h:
	cU = *(*int32)(unsafe.Add(a, uint32(b+12)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cV&32 != 0 {
		goto aS
	}
	bh = A
aT:
	ab = aH
	ac = bh
	ad = cU
	goto N
aS:
	cW = *(*int32)(unsafe.Add(a, uint32(A)))
	bh = cW
	goto aT
O:
	m.StepsLeft = c - 1
	cY = Fn7540(m, ac, ad, ab)
	a = m.M
	c = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		i = b
		j = ab
		k = ac
		l = C
		n = ad
		o = d
		p = E
		q = g
		r = 3
		goto a
	}
	aI = cY
	goto P
Q:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)))
	bi = aI | c1&-3145729
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	bj = bi
	goto R
T:
	bl = base.B2i32(I != 1048576)
	if I != 1048576 {
		ai = I
		aj = bl
		ak = C
		al = aJ
		am = E
		an = g
		goto e
	}
	bm = bl
	goto U
W:
	e = C + E
	u = d + 48
	v = d + 20
	goto X
Z:
	br = base.B2i32(uint32(e) <= uint32(f))
	if uint32(e) <= uint32(f) {
		aL = b
		bu = e
		bv = br
		bw = f
		bx = J
		by = u
		bz = v
		goto ap
	}
	aK = br
	goto aa
ab:
	m.StepsLeft = c - 1
	c6 = Fn3609(m, f, e, d)
	a = m.M
	c = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		i = b
		j = e
		k = aK
		l = f
		n = J
		o = d
		p = u
		q = v
		r = 4
		goto a
	}
	F = c6
	goto ac
ad:
	if F <= 0 {
		ai = e
		aj = F
		ak = f
		al = J
		am = u
		an = v
		goto e
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	ae = c9
	goto ae
af:
	m.StepsLeft = c - 1
	db = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, f, e, d)
	a = m.M
	c = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		i = b
		j = e
		k = F
		l = f
		n = ae
		o = d
		p = u
		q = v
		r = 5
		goto a
	}
	K = db
	goto ag
ah:
	de = *(*int32)(unsafe.Add(a, uint32(u)))
	af = de
	ag = F + f
	goto ai
aj:
	m.StepsLeft = c - 1
	dg = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, K, 7, d)
	a = m.M
	c = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		i = b
		j = e
		k = af
		l = ag
		n = K
		o = d
		p = u
		q = v
		r = 6
		goto a
	}
	ah = dg
	goto ak
al:
	bs = di
	goto am
an:
	m.StepsLeft = c - 1
	dk = Fn7659(m, b)
	a = m.M
	c = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		i = b
		j = ai
		k = aj
		l = ak
		n = al
		o = d
		p = am
		q = an
		r = 7
		goto a
	}
	bt = dk
	goto ao
aq:
	m.StepsLeft = c
	return aL
ar:
	m.StepsLeft = c - 1
	Fn3996(m, L, 5)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == 1 {
		i = L
		j = ao
		k = ap
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = 8
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, a8, a9, ba, bb, bc, s, bd, be, bf, bg, bh, t, o, d, aG int32
	var aH, bi, bj, bk, bl, bm, bn, bo, e, bp, bq, aI, P, k, br, aJ int32
	var aK, Q, l, bs, aL, bt, bu, u, bv, aM, bw, bx, ah, ai, y, R int32
	var by, aN, bz, bA, bB, z, bC, bD, bE, bF, bG, A, bH, bI, bJ, bK int32
	var bL, n, B, C, aO, aP, bM, bN, bO, bP, bQ, bR, bS, S, bT, bU int32
	var aQ, v, D, bV, bW, aR, aS, aj, E, F, bX, T, ak, al, bY, aT int32
	var bZ, b0, aU, b1, aV, b2, U, b3, G, H, I, b4, aW, b5, b6, aX int32
	var aY, aZ, b7, b8, b9, am, ca, cb, cc, an, ao, ap, aq, cd, ce, cf int32
	var cg, ch, ci, J, cj, ck, cl, a0, cm, c, cn, a1, q, V, co, cp int32
	var ar, as, cq, cr, W, cs, a2, K, X, ct, at, au, cu, cv, av, cw int32
	var a3, L, Y, cx, aw, ax, cy, cz, ay, cA, a4, N, Z, cB, az, aA int32
	var cC, cD, aB, cE, a5, O, aa, cF, cG, cH, cI, a6, cJ, cK, ab, aC int32
	var aD, cL, a7, cM, cN, ac, ad, ae, cO, cP, cQ, f, g, h, i, cR int32
	var cS, cT, cU, cV, cW, w, cX, cY, cZ int32
	var c0, p, c1, r, c2, c3, aE, x, aF, af, j int64
	ag = 0
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	t = l0
	o = l1
	d = l2
	aG = ag
	aH = ag
	p = 0
l:
	bi = m.G1
	if bi == 2 {
		goto m
	}
	e = ag
n:
	bp = m.G1
	if bp == 0 {
		goto o
	}
	P = aG
	k = aH
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	Q = t
	l = P
r:
	bs = m.G1
	aL = 0
	if base.B2i32(bs == aL)|base.B2i32(e == aL) != 0 {
		goto s
	}
t:
	bu = m.G1
	if bu != 0 {
		goto u
	}
	u = k + 8
v:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	bx = m.G1
	if bx == 0 {
		goto y
	}
	y = u
	R = o
	r = p
z:
	by = m.G1
	if y != 0 {
		goto A
	}
	aN = 1
B:
	if aN != 0 {
		goto C
	}
D:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	c = y
F:
	cn = m.G1
	if cn == 0 {
		goto G
	}
	q = R
	V = l
H:
	co = m.G1
	if co == 0 {
		goto I
	}
	as = V
J:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
L:
	W = as
b:
	cs = m.G1
	if cs == 0 {
		goto M
	}
	K = q
	X = W
	x = r
N:
	ct = m.G1
	if ct == 0 {
		goto O
	}
	au = X
P:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
R:
	av = au
g:
	cw = m.G1
	if cw == 0 {
		goto S
	}
	L = K
	Y = av
T:
	cx = m.G1
	if cx == 0 {
		goto U
	}
	ax = Y
V:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
X:
	ay = ax
h:
	cA = m.G1
	if cA == 0 {
		goto Y
	}
	N = L
	Z = ay
Z:
	cB = m.G1
	if cB == 0 {
		goto aa
	}
	aA = Z
ab:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(e == 7) != 0 {
		goto ac
	}
ad:
	aB = aA
i:
	cE = m.G1
	if cE == 0 {
		goto ae
	}
	O = N
	aa = aB
af:
	cF = m.G1
	if cF == 0 {
		goto ag
	}
ah:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
c:
	cI = m.G1
	if cI == 0 {
		goto aj
	}
	ab = c
	aC = O
	aD = aa
	aF = x
ak:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(e == 9) != 0 {
		goto al
	}
am:
	cN = m.G1
	if cN == 0 {
		goto an
	}
	ac = ab
	ad = aC
	ae = aD
	af = aF
d:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 10) != 0 {
		goto ao
	}
ap:
	cQ = m.G1
	if cQ == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 28
	bc = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	be = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c0 = *(*int64)(unsafe.Add(a, uint32(s)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = bd
	o = bh
	d = be
	aG = bf
	aH = bg
	p = c0
	goto l
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = i
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(w)+20)) = j
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 28
	m.StepsLeft = b
	return 0
m:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	e = bo
	goto n
o:
	bq = m.G0
	aI = bq - 32
	m.G0 = aI
	P = base.B2i32(uint32(t-8) <= 4294967288)
	k = aI
	goto p
q:
	if P != 0 {
		ab = t
		aC = o
		aD = P
		aF = p
		goto ak
	}
	aJ = 6
	if uint32(aJ) <= uint32(t) {
		goto ar
	}
	aK = t
as:
	Q = aK
	l = k + 8
	goto r
ar:
	aK = aJ
	goto as
s:
	m.StepsLeft = b - 1
	Fn8287(m, Q, o, l)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		f = Q
		g = o
		h = l
		j = p
		i = 0
		goto a
	}
	goto t
u:
	u = Q
	goto v
w:
	m.StepsLeft = b - 1
	Fn8288(m, k, u)
	a = m.M
	b = m.StepsLeft
	aM = 1
	bw = m.G1
	if bw == aM {
		f = u
		g = o
		h = l
		j = p
		i = aM
		goto a
	}
	goto x
y:
	if d == 0 {
		ac = u
		ad = o
		ae = l
		af = p
		goto d
	}
	if d&3 != 0 {
		ac = u
		ad = o
		ae = l
		af = p
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = ah & 2048
	if ai != 0 {
		ac = ah
		ad = ai
		ae = l
		af = p
		goto d
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(k)))
	y = base.B2i32(ah&16415 != 16389)
	R = ai
	r = c1
	goto z
A:
	aN = by
	goto B
C:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 2) != 0 {
		goto at
	}
au:
	goto D
at:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		f = y
		g = R
		h = l
		j = r
		i = 2
		goto a
	}
	goto au
E:
	z = 0
	bC = m.G1
	if bC == 2 {
		goto av
	}
	n = d
	B = z
	C = z
	aO = z
	aP = z
aw:
	bM = m.G1
	if bM == 2 {
		goto ax
	}
	S = z
ay:
	bT = m.G1
	if bT == 0 {
		goto az
	}
	v = aO
	D = aP
aA:
	bV = m.G1
	if bV == 0 {
		goto aB
	}
	aj = B
	E = C
	F = v
aC:
	bX = m.G1
	if bX == 0 {
		goto aD
	}
	al = aj
aE:
	bY = m.G1
	aT = 0
	if base.B2i32(bY == aT)|base.B2i32(S == aT) != 0 {
		goto aF
	}
aG:
	b0 = m.G1
	if b0 == 0 {
		goto aH
	}
	aU = al
aI:
	b1 = m.G1
	if b1 == 0 {
		goto aJ
	}
	G = aU
	H = E
	I = F
e:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(S == 1) != 0 {
		goto aK
	}
aL:
	b6 = m.G1
	if b6 == 0 {
		goto aM
	}
	aX = G
	aY = H
	aZ = I
aN:
	b7 = m.G1
	if b7 == 0 {
		goto aO
	}
	am = aX
aP:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(S == 2) != 0 {
		goto aQ
	}
aR:
	cc = m.G1
	if cc == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cm = m.G1
	if cm == 1 {
		f = y
		g = R
		h = l
		j = r
		i = 3
		goto a
	}
	c = a0
	goto F
av:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 20
	bG = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	bI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+16))
	n = bH
	B = bI
	C = bL
	aO = bJ
	aP = bK
	goto aw
f:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aq
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(J))) = n
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ao
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 20
	a0 = 0
	goto j
ax:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	S = bS
	goto ay
az:
	bU = m.G0
	aQ = bU - 16
	m.G0 = aQ
	v = base.B2i32(n == 0)
	D = aQ
	goto aA
aB:
	if v != 0 {
		G = B
		H = C
		I = v
		goto e
	}
	if n&3 != 0 {
		G = B
		H = C
		I = v
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	if bW&31 != 12 {
		G = B
		H = C
		I = v
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n+16)))
	aS = aR & -2
	aj = aS
	E = aR
	F = aS
	goto aC
aD:
	T = aj
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 18085776 {
		aU = T
		goto aI
	}
	ak = *(*int32)(unsafe.Add(a, uint32(T+52)))
	if ak != 0 {
		T = ak
		goto aT
	}
	al = ak
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4019(m, F, 18085776)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		an = al
		ao = E
		ap = F
		aq = 0
		goto f
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	aV = n + 20
	if E&1 == 0 {
		goto aU
	}
	U = aV
aV:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(U+28))))
	if b3&14336 != 6144 {
		aX = U
		aY = E
		aZ = F
		goto aN
	}
	m.G0 = D + 16
	a0 = U
	goto j
aU:
	b2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	U = b2
	goto aV
aK:
	m.StepsLeft = b - 1
	Fn4020(m, n, 16877298)
	a = m.M
	b = m.StepsLeft
	aW = 1
	b5 = m.G1
	if b5 == aW {
		an = G
		ao = H
		ap = I
		aq = aW
		goto f
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	b8 = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	b9 = Fn6057(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D))) = b9
	am = b8
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn3993(m, am, 16996195, D)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		an = am
		ao = aY
		ap = aZ
		aq = 2
		goto f
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	a1 = base.I32_wrap_i64(r)
	q = a1
	V = a1 & 1
	goto H
I:
	if V != 0 {
		W = V
		goto b
	}
	cp = base.B2i32(q == 0)
	if q == 0 {
		W = cp
		goto b
	}
	ar = q & 2
	if ar != 0 {
		W = ar
		goto b
	}
	as = ar
	goto J
K:
	m.StepsLeft = b - 1
	Fn4467(m, d, q)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		f = c
		g = q
		h = as
		j = r
		i = 4
		goto a
	}
	goto L
M:
	c2 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(c+24))) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(c+16))) = c3
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c+8))) = aE
	a2 = base.I32_wrap_i64(aE)
	K = a2
	X = base.B2i32(a2 == 0)
	x = aE
	goto N
O:
	if X != 0 {
		av = X
		goto g
	}
	at = K & 3
	if at != 0 {
		av = at
		goto g
	}
	au = at
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4467(m, d, K)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		f = c
		g = K
		h = au
		j = x
		i = 5
		goto a
	}
	goto R
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	L = a3
	Y = base.B2i32(a3 == 0)
	goto T
U:
	if Y != 0 {
		ay = Y
		goto h
	}
	aw = L & 3
	if aw != 0 {
		ay = aw
		goto h
	}
	ax = aw
	goto V
W:
	m.StepsLeft = b - 1
	Fn4467(m, d, L)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		f = c
		g = L
		h = ax
		j = x
		i = 6
		goto a
	}
	goto X
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	N = a4
	Z = base.B2i32(a4 == 0)
	goto Z
aa:
	if Z != 0 {
		aB = Z
		goto i
	}
	az = N & 3
	if az != 0 {
		aB = az
		goto i
	}
	aA = az
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4467(m, d, N)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		f = c
		g = N
		h = aA
		j = x
		i = 7
		goto a
	}
	goto ad
ae:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	O = a5
	aa = base.B2i32(a5 == 0)
	goto af
ag:
	if aa != 0 {
		goto c
	}
	if O&3 != 0 {
		goto c
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4467(m, d, O)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		f = c
		g = O
		h = aa
		j = x
		i = 8
		goto a
	}
	goto c
aj:
	a6 = c + 28
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	cK = cJ&51199 | 2048
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(cK)
	m.G0 = k + 32
	m.StepsLeft = b
	return d
al:
	a7 = 1
	m.StepsLeft = b - 1
	Fn8601(m, ab, a7, 7)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == a7 {
		f = ab
		g = aC
		h = aD
		j = aF
		i = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		f = ac
		g = ad
		h = ae
		j = af
		i = 10
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8302(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, cR, cS, cT, cU, cV, h, cW, cX, cY, cZ, c0, c1, V, aN, z int32
	var Q, o, p, c2, c3, c4, c5, c6, c7, c8, q, c9, ai, da, aO, db int32
	var bA, aP, dc, bB, bC, dd, de, df, dg, dh, aQ, di, bD, dj, dk, dl int32
	var dm, dn, do, dp, bE, dq, bF, dr, aj, ds, bG, bH, dt, du, i, dv int32
	var bI, bJ, bK, dw, bL, dx, dy, dz, dA, dB, dC, dD, aR, dE, dF, dG int32
	var aS, dH, aT, dI, aU, dJ, aV, dK, bM, bN, bO, aW, dL, bP, dM, dN int32
	var dO, dP, dQ, aX, dR, bQ, dS, dT, dU, dV, dW, dX, dY, bR, dZ, bS int32
	var d0, ak, d1, bT, bU, d2, d3, j, d4, bV, bW, bX, d5, bY, d6, d7 int32
	var d8, d9, ea, eb, ec, aY, ed, ee, ef, aZ, bZ, eg, b0, a0, d, eh int32
	var al, ei, b1, b2, a1, ej, b3, ek, el, em, en, eo, a2, ep, b4, eq int32
	var er, es, et, eu, ev, ew, b5, ex, b6, ey, am, ez, b7, b8, eA, eB int32
	var k, eC, b9, ca, cb, eD, cc, eE, eF, eG, eH, eI, eJ, eK, a3, eL int32
	var eM, eN, a4, eO, a5, eP, cd, eQ, ce, f, eR, an, eS, a6, cf, l int32
	var W, r, eT, eU, a7, eV, eW, eX, eY, eZ, a8, e0, e1, e2, X, cg int32
	var ch, e3, e4, e5, e6, e7, e8, e9, ci, fa, cj, fb, ao, ap, fc, ck int32
	var a9, fd, fe, A, ff, ba, cl, fg, cm, cn, fh, fi, fj, fk, fl, fm int32
	var bb, fn, fo, fp, co, fq, bc, fr, aq, fs, ar, cp, Y, as, at, au int32
	var ft, bd, fu, fv, fw, fx, fy, av, fz, fA, fB, fC, e, s, cq, cr int32
	var fD, fE, fF, fG, fH, fI, fJ, Z, fK, fL, be, aw, ax, fM, cs, ct int32
	var cu, bf, fN, cv, fO, fP, bg, fQ, g, ay, fR, aa, fS, fT, az, fU int32
	var bh, fV, fW, bi, fX, B, fY, fZ, f0, bj, f1, f2, f3, cw, bk, f4 int32
	var aA, aB, aC, aD, f5, f6, f7, f8, f9, ga, aE, gb, gc, gd, cx, ge int32
	var cy, c, aF, aG, aH, gf, gg, gh, gi, ab, aI, gj, gk, gl, bl, bm int32
	var bn, bo, bp, gm, cz, gn, gp, gq, gr, gs, gt, gu, cA, gv, gw, gx int32
	var gy, gz, gA, gB, cB, gC, gD, bq, gE, cC, cD, gF, gG, gH, gI, gJ int32
	var gK, gL, cE, gM, gN, gO, gP, gQ, gR, gS, C, D, E, F, G, H int32
	var gT, gU, gV, gW, gX, gY, n, gZ, g0, g1 int32
	var br, g2, g3, g4, cF, cG, ac, cH, cI, R, bs, S, aJ, ad, T, cJ int64
	var bt, bu, aK, g5, g6, I, cK, cL, t, aL, cM, bv, g7, u, ae, af int64
	var g8, g9, J, cN, cO, v, w, U, x, aM, ag, ha, hb, K, cP, cQ int64
	var y, bw, L, bx, by, bz, N, O, P int64
	ah = 0
	br = 0
	cR = m.G1
	if cR == 2 {
		goto s
	}
	V = l0
	aN = l1
	z = l2
	Q = ah
	o = ah
	p = ah
	cF = br
	cG = br
	ac = br
t:
	c2 = m.G1
	if c2 == 2 {
		goto u
	}
	q = ah
v:
	c9 = m.G1
	if c9 == 0 {
		goto w
	}
	ai = aN
	R = cF
	bs = cG
x:
	da = m.G1
	if da == 0 {
		goto y
	}
	aP = ai
	bt = R
	bu = bs
	aK = ac
z:
	dc = m.G1
	bB = 0
	if base.B2i32(dc == bB)|base.B2i32(q == bB) != 0 {
		goto A
	}
	aT = aP
B:
	dI = m.G1
	if dI == 0 {
		goto C
	}
	aU = aT
	aL = bt
	cM = bu
	bv = aK
D:
	dJ = m.G1
	if dJ == 0 {
		goto E
	}
	aV = aU
	u = aL
	ae = cM
	af = bv
i:
	dK = m.G1
	if dK == 0 {
		goto F
	}
	aW = aV
G:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(q == 1) != 0 {
		goto H
	}
	b0 = z
I:
	a0 = aW
	w = u
	U = ae
	x = af
	d = b0
j:
	eh = m.G1
	if eh != 0 {
		goto J
	}
	al = base.B2i32(U&1 == 0)
K:
	ei = m.G1
	if ei == 0 {
		goto L
	}
	a1 = al
	ag = U
M:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(q == 2) != 0 {
		goto N
	}
	a5 = a1
O:
	eP = m.G1
	if eP == 0 {
		f = a5
		L = ag
		goto k
	}
	cd = a5
	bw = ag
P:
	eQ = m.G1
	if eQ != 0 {
		goto Q
	}
	ce = base.I32_wrap_i64(bw)
R:
	f = ce
	L = bw
k:
	eR = m.G1
	if eR != 0 {
		goto S
	}
	an = base.B2i32(f&d&1 == 0)
T:
	eS = m.G1
	if eS == 0 {
		goto U
	}
	l = an
	W = o
	r = p
V:
	eT = m.G1
	if eT == 0 {
		goto W
	}
X:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(q == 3) != 0 {
		goto Y
	}
	bc = f
Z:
	fr = m.G1
	if fr == 0 {
		c = bc
		aF = l
		aG = W
		aH = r
		goto l
	}
	aq = bc
m:
	fs = m.G1
	if fs == 0 {
		goto aa
	}
	Y = aq
	as = l
	at = W
	au = r
n:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(q == 4) != 0 {
		goto ab
	}
	cy = Y
ac:
	c = cy
	aF = as
	aG = at
	aH = au
l:
	gf = m.G1
	if gf == 0 {
		goto ad
	}
	aI = c
ae:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(q == 5) != 0 {
		goto af
	}
ag:
	gl = m.G1
	if gl == 0 {
		goto ah
	}
	bl = aI
	bm = d
	bn = aF
	bo = aG
	bp = aH
	bx = w
	by = L
	bz = x
o:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(q == 6) != 0 {
		goto ai
	}
aj:
	gS = m.G1
	if gS == 0 {
		goto ak
	}
	m.StepsLeft = b
	return
s:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 48
	cV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	cX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	g2 = *(*int64)(unsafe.Add(a, uint32(h)+12))
	g3 = *(*int64)(unsafe.Add(a, uint32(h)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	g4 = *(*int64)(unsafe.Add(a, uint32(h)+36))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = cW
	aN = c1
	z = cX
	Q = cY
	o = cZ
	p = c0
	cF = g2
	cG = g3
	ac = g4
	goto t
a:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = H
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = N
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(n)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = G
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 48
	m.StepsLeft = b
	return
u:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	q = c8
	goto v
w:
	cH = *(*int64)(unsafe.Add(a, uint32(aN)))
	cI = cH & 1
	ai = base.B2i32(cI == 0)
	R = cH
	bs = cI
	goto x
y:
	if ai != 0 {
		aU = ai
		aL = R
		cM = bs
		bv = ac
		goto D
	}
	S = *(*int64)(unsafe.Add(a, uint32(z)))
	aO = base.I32_wrap_i64(S) & 1
	if aO == 0 {
		goto al
	}
	aJ = S >> 1
	if aJ == 0 {
		bl = aO
		bm = z
		bn = Q
		bo = o
		bp = p
		bx = R
		by = S
		bz = ac
		goto o
	}
	ad = R >> 1
	T = base.I64_div_s(ad, aJ)
	db = base.B2i32(ad != aJ*T)
	if ad != aJ*T {
		aV = db
		u = ad
		ae = S
		af = T
		goto i
	}
	bA = base.B2i32(T == 4611686018427387904)
	if bA == 0 {
		goto am
	}
	aP = bA
	bt = ad
	bu = S
	aK = T
	goto z
al:
	aV = aO
	u = R >> 1
	ae = S
	af = ac
	goto i
am:
	cJ = 1
	*(*int64)(unsafe.Add(a, uint32(V))) = T<<(uint(cJ)%64) | cJ
	m.StepsLeft = b
	return
A:
	bC = 0
	dd = m.G1
	if dd == 2 {
		goto an
	}
	I = aK
	bD = bC
	cK = 0
ao:
	dj = m.G1
	if dj == 2 {
		goto ap
	}
	bE = bC
aq:
	dq = m.G1
	if dq == 0 {
		goto ar
	}
	aj = bD
	t = cK
as:
	ds = m.G1
	bG = 0
	if base.B2i32(ds == bG)|base.B2i32(bE == bG) != 0 {
		goto at
	}
	i = aj
au:
	dv = m.G1
	if dv == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dH = m.G1
	if dH == 1 {
		C = aP
		D = z
		E = Q
		F = o
		G = p
		N = bt
		O = bu
		P = aK
		H = 0
		goto a
	}
	aT = aS
	goto B
an:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 20
	dh = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dh)))
	g5 = *(*int64)(unsafe.Add(a, uint32(aQ)))
	g6 = *(*int64)(unsafe.Add(a, uint32(aQ)+12))
	di = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	I = g5
	bD = di
	cK = g6
	goto ao
aw:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int64)(unsafe.Add(a, uint32(aR))) = I
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(aR)+12)) = t
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 20
	aS = 0
	goto d
ap:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bE = dp
	goto aq
ar:
	if !(uint64(I+1073741824) <= 2147483647) {
		cL = I >> 63
		dr = *(*int32)(unsafe.Add(a, _consts[13]))
		aj = dr
		t = cL ^ I - cL
		goto as
	}
	bF = 1
	aS = base.I32_wrap_i64(I)<<(uint(bF)%32) | bF
	goto d
at:
	bH = 1
	m.StepsLeft = b - 1
	dt = Fn3252(m, aj, 2, bH)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == bH {
		goto aw
	}
	i = dt
	goto au
av:
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if bI&16384 != 0 {
		goto ax
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int64)(unsafe.Add(a, uint32(dw))) = t
	if 4294967296 <= uint64(t) {
		goto ay
	}
	bL = base.B2i32(base.I32_wrap_i64(t) != 0)
az:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bL
aA:
	if I < 0 {
		goto aB
	}
aC:
	aS = i
	goto d
ax:
	*(*int64)(unsafe.Add(a, uint32(i+12))) = t
	if base.I32_wrap_i64(t) != 0 {
		goto aD
	}
	bJ = 0
aE:
	if 4294967296 <= uint64(t) {
		goto aF
	}
	bK = bJ
aG:
	*(*int32)(unsafe.Add(a, uint32(i))) = bI&-16744449 | bK
	goto aA
aD:
	bJ = 32768
	goto aE
aF:
	bK = 65536
	goto aG
ay:
	bL = 2
	goto az
aB:
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dx & -8193
	goto aC
C:
	*(*int64)(unsafe.Add(a, uint32(V))) = base.I64_extend_i32_u(aT)
	m.StepsLeft = b
	return
E:
	g7 = *(*int64)(unsafe.Add(a, uint32(z)))
	a0 = aU
	w = aL
	U = g7
	x = bv
	d = base.I32_wrap_i64(aL)
	goto j
F:
	bM = base.B2i32(2147483647 < uint64(u+1073741824))
	if bM != 0 {
		aW = bM
		goto G
	}
	bN = 1
	bO = base.I32_wrap_i64(u) << (uint(bN) % 32)
	a0 = bO
	w = u
	U = ae
	x = af
	d = bO | bN
	goto j
H:
	bP = 0
	dM = m.G1
	if dM == 2 {
		goto aH
	}
	J = u
	bQ = bP
	cN = 0
aI:
	dS = m.G1
	if dS == 2 {
		goto aJ
	}
	bR = bP
aK:
	dZ = m.G1
	if dZ == 0 {
		goto aL
	}
	ak = bQ
	v = cN
aM:
	d1 = m.G1
	bT = 0
	if base.B2i32(d1 == bT)|base.B2i32(bR == bT) != 0 {
		goto aN
	}
	j = ak
aO:
	d4 = m.G1
	if d4 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bZ = 1
	eg = m.G1
	if eg == bZ {
		C = aW
		D = z
		E = Q
		F = o
		G = p
		N = u
		O = ae
		P = af
		H = bZ
		goto a
	}
	b0 = aZ
	goto I
aH:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 20
	dQ = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dQ)))
	g8 = *(*int64)(unsafe.Add(a, uint32(aX)))
	g9 = *(*int64)(unsafe.Add(a, uint32(aX)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	J = g8
	bQ = dR
	cN = g9
	goto aI
aQ:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int64)(unsafe.Add(a, uint32(aY))) = J
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(aY)+12)) = v
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 20
	aZ = 0
	goto e
aJ:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bR = dY
	goto aK
aL:
	if !(uint64(J+1073741824) <= 2147483647) {
		cO = J >> 63
		d0 = *(*int32)(unsafe.Add(a, _consts[13]))
		ak = d0
		v = cO ^ J - cO
		goto aM
	}
	bS = 1
	aZ = base.I32_wrap_i64(J)<<(uint(bS)%32) | bS
	goto e
aN:
	bU = 1
	m.StepsLeft = b - 1
	d2 = Fn3252(m, ak, 2, bU)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == bU {
		goto aQ
	}
	j = d2
	goto aO
aP:
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if bV&16384 != 0 {
		goto aR
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int64)(unsafe.Add(a, uint32(d5))) = v
	if 4294967296 <= uint64(v) {
		goto aS
	}
	bY = base.B2i32(base.I32_wrap_i64(v) != 0)
aT:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = bY
aU:
	if J < 0 {
		goto aV
	}
aW:
	aZ = j
	goto e
aR:
	*(*int64)(unsafe.Add(a, uint32(j+12))) = v
	if base.I32_wrap_i64(v) != 0 {
		goto aX
	}
	bW = 0
aY:
	if 4294967296 <= uint64(v) {
		goto aZ
	}
	bX = bW
a0:
	*(*int32)(unsafe.Add(a, uint32(j))) = bV&-16744449 | bX
	goto aU
aX:
	bW = 32768
	goto aY
aZ:
	bX = 65536
	goto a0
aS:
	bY = 2
	goto aT
aV:
	d6 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d6 & -8193
	goto aW
J:
	al = a0
	goto K
L:
	if al != 0 {
		cd = al
		bw = U
		goto P
	}
	aM = U >> 1
	b1 = base.B2i32(2147483647 < uint64(aM+1073741824))
	if b1 != 0 {
		a1 = b1
		ag = aM
		goto M
	}
	b2 = 1
	f = base.I32_wrap_i64(aM)<<(uint(b2)%32) | b2
	L = aM
	goto k
N:
	b3 = 0
	ek = m.G1
	if ek == 2 {
		goto a1
	}
	K = ag
	b4 = b3
	cP = 0
a2:
	eq = m.G1
	if eq == 2 {
		goto a3
	}
	b5 = b3
a4:
	ex = m.G1
	if ex == 0 {
		goto a5
	}
	am = b4
	y = cP
a6:
	ez = m.G1
	b7 = 0
	if base.B2i32(ez == b7)|base.B2i32(b5 == b7) != 0 {
		goto a7
	}
	k = am
a8:
	eC = m.G1
	if eC == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eO = m.G1
	if eO == 1 {
		C = a1
		D = d
		E = Q
		F = o
		G = p
		N = w
		O = ag
		P = x
		H = 2
		goto a
	}
	a5 = a4
	goto O
a1:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 20
	eo = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(eo)))
	ha = *(*int64)(unsafe.Add(a, uint32(a2)))
	hb = *(*int64)(unsafe.Add(a, uint32(a2)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	K = ha
	b4 = ep
	cP = hb
	goto a2
ba:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int64)(unsafe.Add(a, uint32(a3))) = K
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(a3)+12)) = y
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 20
	a4 = 0
	goto f
a3:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	b5 = ew
	goto a4
a5:
	if !(uint64(K+1073741824) <= 2147483647) {
		cQ = K >> 63
		ey = *(*int32)(unsafe.Add(a, _consts[13]))
		am = ey
		y = cQ ^ K - cQ
		goto a6
	}
	b6 = 1
	a4 = base.I32_wrap_i64(K)<<(uint(b6)%32) | b6
	goto f
a7:
	b8 = 1
	m.StepsLeft = b - 1
	eA = Fn3252(m, am, 2, b8)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == b8 {
		goto ba
	}
	k = eA
	goto a8
a9:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b9&16384 != 0 {
		goto bb
	}
	eD = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int64)(unsafe.Add(a, uint32(eD))) = y
	if 4294967296 <= uint64(y) {
		goto bc
	}
	cc = base.B2i32(base.I32_wrap_i64(y) != 0)
bd:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = cc
be:
	if K < 0 {
		goto bf
	}
bg:
	a4 = k
	goto f
bb:
	*(*int64)(unsafe.Add(a, uint32(k+12))) = y
	if base.I32_wrap_i64(y) != 0 {
		goto bh
	}
	ca = 0
bi:
	if 4294967296 <= uint64(y) {
		goto bj
	}
	cb = ca
bk:
	*(*int32)(unsafe.Add(a, uint32(k))) = b9&-16744449 | cb
	goto be
bh:
	ca = 32768
	goto bi
bj:
	cb = 65536
	goto bk
bc:
	cc = 2
	goto bd
bf:
	eE = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = eE & -8193
	goto bg
Q:
	ce = cd
	goto R
S:
	an = Q
	goto T
U:
	if an != 0 {
		Y = f
		as = an
		at = o
		au = p
		goto n
	}
	a6 = f >> 1
	if a6 == 0 {
		bl = f
		bm = d
		bn = a6
		bo = o
		bp = p
		bx = w
		by = L
		bz = x
		goto o
	}
	cf = d >> 1
	l = a6
	W = base.B2i32(cf != -1073741824)
	r = cf
	goto V
W:
	if W != 0 {
		aq = f
		goto m
	}
	if l != -1 {
		aq = f
		goto m
	}
	goto X
Y:
	a7 = 0
	eV = m.G1
	if eV == 2 {
		goto bl
	}
	X = 1073741824
	cg = a7
	ch = a7
bm:
	e3 = m.G1
	if e3 == 2 {
		goto bn
	}
	ci = a7
bo:
	fa = m.G1
	if fa == 0 {
		goto bp
	}
	ao = cg
	ap = ch
bq:
	fc = m.G1
	ck = 0
	if base.B2i32(fc == ck)|base.B2i32(ci == ck) != 0 {
		goto br
	}
	A = ao
bs:
	ff = m.G1
	if ff == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fq = m.G1
	if fq == 1 {
		C = f
		D = d
		E = l
		F = W
		G = r
		N = w
		O = L
		P = x
		H = 3
		goto a
	}
	bc = co
	goto Z
bl:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 12
	eZ = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	e1 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	X = e0
	cg = e1
	ch = e2
	goto bm
bu:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = 0
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = X
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = ap
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 12
	co = 0
	goto p
bn:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	ci = e9
	goto bo
bp:
	cj = X >> 31
	fb = *(*int32)(unsafe.Add(a, _consts[13]))
	ao = fb
	ap = cj ^ X - cj
	goto bq
br:
	a9 = 1
	m.StepsLeft = b - 1
	fd = Fn3252(m, ao, a9, a9)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == a9 {
		goto bu
	}
	A = fd
	goto bs
bt:
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if ba&16384 != 0 {
		goto bv
	}
	fg = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = ap
	cm = ba
	cn = 1
bw:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = cn
	if X < 0 {
		goto bx
	}
by:
	co = A
	goto p
bv:
	cl = ba&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	cm = cl
	cn = ap
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(A))) = cm & -8193
	goto by
aa:
	ar = base.I32_div_s(r, l)
	if r != ar*l {
		Y = aq
		as = l
		at = ar
		au = r
		goto n
	}
	cp = 1
	c = ar<<(uint(cp)%32) | cp
	aF = l
	aG = ar
	aH = r
	goto l
ab:
	bd = 0
	fu = m.G1
	if fu == 2 {
		goto bz
	}
	e = d
	s = Y
	cq = bd
	cr = bd
bA:
	fD = m.G1
	if fD == 2 {
		goto bB
	}
	Z = bd
bC:
	fK = m.G1
	if fK == 0 {
		goto bD
	}
	aw = cq
	ax = cr
bE:
	fM = m.G1
	if fM == 0 {
		goto bF
	}
	bf = aw
bG:
	fN = m.G1
	cv = 0
	if base.B2i32(fN == cv)|base.B2i32(Z == cv) != 0 {
		goto bH
	}
	bg = s
bI:
	fQ = m.G1
	if fQ == 0 {
		bk = bg
		goto q
	}
	g = bg
	ay = bf
g:
	fR = m.G1
	if fR != 0 {
		goto bJ
	}
	aa = base.B2i32(g == 0)
bK:
	fS = m.G1
	if fS == 0 {
		goto bL
	}
	az = g
bM:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(Z == 1) != 0 {
		goto bN
	}
	bi = az
bO:
	fX = m.G1
	if fX == 0 {
		bk = bi
		goto q
	}
	B = bi
h:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(Z == 2) != 0 {
		goto bP
	}
	bj = e
bQ:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(Z == 3) != 0 {
		goto bR
	}
	cw = B
bS:
	bk = cw
q:
	f4 = m.G1
	if f4 == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ge = m.G1
	if ge == 1 {
		C = Y
		D = d
		E = as
		F = at
		G = au
		N = w
		O = L
		P = x
		H = 4
		goto a
	}
	cy = cx
	goto ac
bz:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 16
	fy = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(av)))
	fA = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(av)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(av)+4))
	e = fz
	s = fC
	cq = fA
	cr = fB
	goto bA
b:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = aD
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = ax
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 16
	cx = 0
	goto r
bB:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	Z = fJ
	goto bC
bD:
	fL = m.G0
	be = fL - 16
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = s
	aw = base.B2i32(e == 0)
	ax = be
	goto bE
bF:
	if aw != 0 {
		g = s
		ay = aw
		goto g
	}
	cs = e & 3
	if cs != 0 {
		g = s
		ay = cs
		goto g
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = base.B2i32(ct&31 != 14)
	if ct&31 != 14 {
		g = s
		ay = cu
		goto g
	}
	bf = cu
	goto bG
bH:
	m.StepsLeft = b - 1
	fO = Fn3505(m, e, s)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		aA = e
		aB = s
		aC = bf
		aD = 0
		goto b
	}
	bg = fO
	goto bI
bJ:
	aa = ay
	goto bK
bL:
	if aa != 0 {
		B = g
		goto h
	}
	if g&3 != 0 {
		B = g
		goto h
	}
	fT = *(*int32)(unsafe.Add(a, uint32(g)))
	if fT&31 != 4 {
		B = g
		goto h
	}
	az = ax + 12
	goto bM
bN:
	bh = 1
	m.StepsLeft = b - 1
	fV = Fn8712(m, e, 3729, bh, az)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == bh {
		aA = e
		aB = az
		aC = aa
		aD = bh
		goto b
	}
	bi = fV
	goto bO
bP:
	m.StepsLeft = b - 1
	fZ = Fn6092(m, e, 15, 16851886, 16832083)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		aA = e
		aB = B
		aC = aa
		aD = 2
		goto b
	}
	bj = fZ
	goto bQ
bR:
	m.StepsLeft = b - 1
	f2 = Fn6879(m, bj, B)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		aA = bj
		aB = B
		aC = aa
		aD = 3
		goto b
	}
	cw = f2
	goto bS
bT:
	m.G0 = ax + 16
	cx = bk
	goto r
ad:
	if c == 0 {
		ab = c
		goto c
	}
	if c&3 != 0 {
		ab = c
		goto c
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)))
	if gg&31 != 15 {
		ab = c
		goto c
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if gh != 3 {
		ab = c
		goto c
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ab = gi
c:
	aI = ab
	goto ae
af:
	m.StepsLeft = b - 1
	Fn8221(m, V, aI)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		C = aI
		D = d
		E = aF
		F = aG
		G = aH
		N = w
		O = L
		P = x
		H = 5
		goto a
	}
	goto ag
ah:
	m.StepsLeft = b
	return
ai:
	cz = 0
	gn = m.G1
	if gn == 2 {
		goto bU
	}
	cA = cz
bV:
	gv = m.G1
	if gv == 2 {
		goto bW
	}
	cB = cz
bX:
	gC = m.G1
	if gC == 0 {
		goto bY
	}
	bq = cA
bZ:
	gE = m.G1
	cC = 0
	if base.B2i32(gE == cC)|base.B2i32(cB == cC) != 0 {
		goto b0
	}
b1:
	gG = m.G1
	if gG == 0 {
		goto b2
	}
b3:
	gR = m.G1
	if gR == 1 {
		C = bl
		D = bm
		E = bn
		F = bo
		G = bp
		N = bx
		O = by
		P = bz
		H = 6
		goto a
	}
	goto aj
bU:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cA = gu
	goto bV
b4:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = cD
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	cE = 4
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + cE
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = bq
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + cE
	goto b3
bW:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	cB = gB
	goto bX
bY:
	gD = *(*int32)(unsafe.Add(a, _consts[99]))
	bq = gD
	goto bZ
b0:
	cD = 0
	m.StepsLeft = b - 1
	Fn3993(m, bq, 16951680, cD)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		goto b4
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8386(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bk, bl, bm, bn, bo, r, bp, bq, br, bs, bt, bu, c, X, ax int32
	var ay, A, B, bv, bw, bx, by, bz, bA, bB, d, bC, az, Y, s, C int32
	var e, bD, bE, aA, aB, Z, p, t, bF, D, aC, aa, ab, ac, bG, aD int32
	var bH, bI, ad, u, bJ, aE, bK, L, f, N, bL, ae, bM, bN, bO, bP int32
	var bQ, aF, bR, bS, O, aG, bT, bU, bV, bW, bX, bY, bZ, aH, b0, aI int32
	var q, aJ, b1, b2, b3, aK, b4, b5, af, b6, aL, b7, b8, b9, ca, cb int32
	var cc, cd, aM, ce, cf, cg, aN, aO, ch, aP, ci, aQ, ag, cj, ah, ck int32
	var cl, ai, aj, cm, o, ak, g, cn, aR, co, cp, cq, cr, cs, aS, ct int32
	var cu, P, aT, cv, al, cw, cx, cy, cz, cA, cB, cC, cD, aU, cE, cF int32
	var am, cG, aV, aW, aX, cH, cI, aY, cJ, cK, cL, cM, cN, cO, aZ, cP int32
	var cQ, cR, a0, cS, Q, cT, a1, cU, cV, cW, cX, cY, a2, cZ, c0, R int32
	var a3, c1, c2, c3, c4, c5, c6, c7, a4, c8, c9, a5, E, da, db, an int32
	var a6, dc, ao, a7, ap, dd, a8, de, df, aq, dg, dh, di, dj, dk, dl int32
	var dm, a9, dn, do, dp, ba, dq, ar, dr, S, T, ds, bb, dt, du, U int32
	var dv, dw, v, dx, dy, dz, w, dA, bc, dB, dC, bd, dD, F, G, dE int32
	var dF, dG, V, dH, dI, x, H, I, J, K, dJ, dK, dL, be, as, at int32
	var au, av, dM, dN, W, dO, dP, dQ, bf, bg, bh, bi, bj, dR, dS, aw int32
	var dT, dU, dV, h, i, j, k, l, n, dW, dX, dY, dZ, d0, d1, y int32
	var d2, d3, d4 int32
	z = 0
	bk = m.G1
	if bk == 2 {
		goto i
	}
	c = l0
	X = l1
	ax = z
	ay = z
	A = z
	B = z
j:
	bv = m.G1
	if bv == 2 {
		goto k
	}
	d = z
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	s = X
	C = ax
	e = ay
n:
	bD = m.G1
	if bD == 0 {
		goto o
	}
	Z = s
	p = C
	t = B
p:
	bF = m.G1
	if bF == 0 {
		goto q
	}
	ab = Z
	ac = A
r:
	bG = m.G1
	aD = 0
	if base.B2i32(bG == aD)|base.B2i32(d == aD) != 0 {
		goto s
	}
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	ad = ab
	u = ac
v:
	bJ = m.G1
	if bJ == 0 {
		goto w
	}
	f = c
	N = ad
x:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	aP = N
z:
	ci = m.G1
	if ci == 0 {
		goto A
	}
	o = aP
	ak = p
	g = t
B:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	Q = ak
D:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	ar = Q
F:
	dr = m.G1
	if dr == 0 {
		goto G
	}
	S = ar
	T = u
H:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
	U = S
J:
	dv = m.G1
	if dv == 0 {
		goto K
	}
	v = T
L:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
	w = o
N:
	dA = m.G1
	if dA == 0 {
		goto O
	}
	F = w
	G = U
P:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(d == 6) != 0 {
		goto Q
	}
	V = f
R:
	dH = m.G1
	if dH == 0 {
		goto S
	}
	x = V
	H = F
	I = G
	J = v
	K = g
b:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 7) != 0 {
		goto T
	}
U:
	dL = m.G1
	if dL == 0 {
		goto V
	}
	be = x
	as = H
	at = I
	au = J
	av = K
W:
	dM = m.G1
	if dM == 0 {
		goto X
	}
	W = be
Y:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(d == 8) != 0 {
		goto Z
	}
aa:
	dQ = m.G1
	if dQ == 0 {
		goto ab
	}
	bf = W
	bg = as
	bh = at
	bi = au
	bj = av
ac:
	dR = m.G1
	if dR == 0 {
		goto ad
	}
	aw = bf
ae:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(d == 9) != 0 {
		goto af
	}
ag:
	dV = m.G1
	if dV == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	br = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bp
	X = bu
	ax = bq
	ay = br
	A = bs
	B = bt
	goto j
a:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = n
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = l
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 24
	m.StepsLeft = b
	return 0
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	d = bB
	goto l
m:
	az = m.G0
	Y = az - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = X
	s = base.B2i32(c == 0)
	C = az
	e = Y
	goto n
o:
	if s != 0 {
		x = c
		H = s
		I = C
		J = A
		K = B
		goto b
	}
	if c&3 != 0 {
		x = c
		H = s
		I = C
		J = A
		K = B
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if bE&31 != 12 {
		x = c
		H = s
		I = C
		J = A
		K = B
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aB = aA & -2
	Z = aB
	p = aB
	t = aA
	goto p
q:
	D = Z
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = base.B2i32(D == 18087952)
	if D == 18087952 {
		ad = D
		u = aC
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if aa != 0 {
		D = aa
		goto ai
	}
	ab = aa
	ac = aC
	goto r
s:
	m.StepsLeft = b - 1
	Fn4019(m, p, 18087952)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		h = c
		i = ab
		j = p
		k = ac
		l = t
		n = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aE = c + 20
	if t&1 == 0 {
		goto aj
	}
	L = aE
ak:
	if L == 0 {
		be = L
		as = ad
		at = p
		au = u
		av = t
		goto W
	}
	f = L
	N = e + 4
	goto x
aj:
	bK = *(*int32)(unsafe.Add(a, uint32(aE)))
	L = bK
	goto ak
y:
	ae = 0
	bM = m.G1
	if bM == 2 {
		goto al
	}
	O = N
	aG = ae
am:
	bT = m.G1
	if bT == 2 {
		goto an
	}
	aH = ae
ao:
	b0 = m.G1
	if b0 == 0 {
		goto ap
	}
	q = aG
	aJ = ae
aq:
	b1 = m.G1
	if b1 == 0 {
		goto ar
	}
as:
	b3 = m.G1
	aK = 0
	if base.B2i32(b3 == aK)|base.B2i32(aH == aK) != 0 {
		goto at
	}
	af = q
au:
	b6 = m.G1
	if b6 == 0 {
		goto av
	}
aw:
	aL = af
ax:
	b7 = m.G1
	if b7 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aO = 1
	ch = m.G1
	if ch == aO {
		h = f
		i = N
		j = p
		k = u
		l = t
		n = aO
		goto a
	}
	aP = aN
	goto z
al:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 8
	bQ = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(aF)))
	bS = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	O = bR
	aG = bS
	goto am
az:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = O
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = q
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	aN = 0
	goto c
an:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aH = bZ
	goto ao
ap:
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	q = aI
	aJ = base.B2i32(aI == 0)
	goto aq
ar:
	if aJ != 0 {
		goto d
	}
	if q&3 != 0 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b2&31 == 5 {
		aL = q
		goto ax
	}
d:
	goto as
at:
	m.StepsLeft = b - 1
	b4 = Fn6094(m, q, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto az
	}
	af = b4
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(O))) = af
	goto aw
ay:
	aN = aL
	goto c
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+68)))
	if aQ == 0 {
		ai = p
		aj = 17013876
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cj = *(*int32)(unsafe.Add(a, uint32(ag+44)))
	ah = base.B2i32(cj != 2)
	if ah == 0 {
		goto aA
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ai = ah
	aj = cl
e:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = cm
	ak = ai
	g = aj
	goto B
aA:
	ck = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = ah
	aj = ck
	goto e
C:
	aR = 0
	co = m.G1
	if co == 2 {
		goto aB
	}
	P = g
	aT = aR
aC:
	cv = m.G1
	if cv != 0 {
		goto aD
	}
	al = 0
aE:
	cw = m.G1
	cx = m.G1
	if cx == 2 {
		goto aF
	}
	aU = aR
aG:
	if base.B2i32(cw == 0)|base.B2i32(aU == 0) != 0 {
		goto aH
	}
	am = P
aI:
	cG = m.G1
	if cG == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cS = m.G1
	if cS == 1 {
		h = f
		i = o
		j = ak
		k = u
		l = g
		n = 2
		goto a
	}
	Q = a0
	goto D
aK:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = P
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = al
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 8
	a0 = 0
	goto f
aB:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 8
	cs = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(aS)))
	cu = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	P = ct
	aT = cu
	goto aC
aD:
	al = aT
	goto aE
aF:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aU = cD
	goto aG
aH:
	m.StepsLeft = b - 1
	cE = Fn3569(m, P)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		goto aK
	}
	am = cE
	goto aI
aJ:
	aV = 0
	if aV < am {
		goto aL
	}
	aW = aV
aM:
	aX = aW & 16777215
	cH = *(*int32)(unsafe.Add(a, _consts[6]))
	if aX < cH {
		goto aN
	}
	aY = al
aO:
	a0 = aY
	goto f
aL:
	aW = am
	goto aM
aN:
	cI = *(*int32)(unsafe.Add(a, uint32(aX<<4)+uint32(_consts[7])))
	aY = cI
	goto aO
E:
	a1 = 0
	cU = m.G1
	if cU == 2 {
		goto aP
	}
	R = Q
	a3 = a1
aQ:
	c1 = m.G1
	if c1 == 2 {
		goto aR
	}
	a4 = a1
aS:
	c8 = m.G1
	if c8 == 0 {
		goto aT
	}
	E = a3
aU:
	da = m.G1
	if da == 0 {
		goto aV
	}
	ap = R
aW:
	dd = m.G1
	a8 = 0
	if base.B2i32(dd == a8)|base.B2i32(a4 == a8) != 0 {
		goto aX
	}
aY:
	df = m.G1
	if df == 0 {
		goto aZ
	}
	aq = ap
g:
	dg = m.G1
	if dg == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dq = m.G1
	if dq == 1 {
		h = f
		i = o
		j = Q
		k = u
		l = g
		n = 3
		goto a
	}
	ar = ba
	goto F
aP:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 8
	cY = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	c0 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	R = cZ
	a3 = c0
	goto aQ
a1:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ap
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = E
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	ba = 0
	goto h
aR:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a4 = c7
	goto aS
aT:
	c9 = m.G0
	a5 = c9 - 16
	m.G0 = a5
	E = a5
	goto aU
aV:
	if R == 0 {
		goto a2
	}
	db = *(*int32)(unsafe.Add(a, uint32(R+68)))
	an = db & 16777215
	a6 = base.B2i32(255 < uint32(an))
	if a6 == 0 {
		goto a3
	}
	a7 = a6
a4:
	*(*int32)(unsafe.Add(a, uint32(E))) = an
	ap = a7
	goto aW
a2:
	aq = 2
	goto g
a3:
	dc = *(*int32)(unsafe.Add(a, _consts[100]))
	m.StepsLeft = b - 1
	ao = Fn3087(m, dc, an)
	a = m.M
	b = m.StepsLeft
	if ao != 2 {
		aq = ao
		goto g
	}
	a7 = ao
	goto a4
aX:
	m.StepsLeft = b - 1
	Fn4013(m, 16795137, E)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto a1
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.G0 = E + 16
	ba = aq
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	S = e + 12
	T = e + 8
	goto H
I:
	bb = 1
	m.StepsLeft = b - 1
	dt = Fn8362(m, bb, S, T, 0, 2)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == bb {
		h = f
		i = o
		j = S
		k = T
		l = g
		n = 4
		goto a
	}
	U = dt
	goto J
K:
	dw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = dw
	goto L
M:
	m.StepsLeft = b - 1
	dy = Fn8363(m, v, o, U)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		h = f
		i = o
		j = U
		k = v
		l = g
		n = 5
		goto a
	}
	w = dy
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	bc = w + 16
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if dB&32 != 0 {
		goto a5
	}
	bd = bc
a6:
	dD = *(*int32)(unsafe.Add(a, uint32(w+12)))
	F = dD
	G = bd
	goto P
a5:
	dC = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = dC
	goto a6
Q:
	m.StepsLeft = b - 1
	dF = Fn8344(m, f, G, F, g)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		h = f
		i = F
		j = G
		k = v
		l = g
		n = 6
		goto a
	}
	V = dF
	goto R
S:
	dI = base.B2i32(V == -1)
	if V == -1 {
		bf = dI
		bg = F
		bh = G
		bi = v
		bj = g
		goto ac
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return 2
T:
	m.StepsLeft = b - 1
	Fn4020(m, x, 16783904)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		h = x
		i = H
		j = I
		k = J
		l = K
		n = 7
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	dN = *(*int32)(unsafe.Add(a, _consts[53]))
	W = dN
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3993(m, W, 16826287, 0)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		h = W
		i = as
		j = at
		k = au
		l = av
		n = 8
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	dS = *(*int32)(unsafe.Add(a, _consts[8]))
	aw = dS
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3993(m, aw, 16859959, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		h = aw
		i = bg
		j = bh
		k = bi
		l = bj
		n = 9
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8466(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bZ, b0, b1, b2, b3, r, b4, b5, b6, b7, b8, b9, ca, i, s int32
	var aR, ak, al, aS, H, cb, cc, cd, ce, cf, cg, ch, g, ci, aT, aU int32
	var am, d, cj, aV, an, ck, cl, cm, cn, co, aW, cp, cq, aX, aY, cr int32
	var cs, ct, cu, cv, cw, cx, aZ, cy, cz, a0, cA, J, K, cB, cC, a1 int32
	var L, cD, a2, cE, cF, a3, ao, cG, cH, cI, cJ, cK, cL, cM, a4, cN int32
	var cO, cP, a5, cQ, e, cR, cS, N, h, cT, O, cU, I, cV, cW, cX int32
	var cY, cZ, P, c0, c1, c2, c3, Q, a6, a7, a8, c4, c5, c6, c7, c8 int32
	var c9, da, a9, db, dc, ap, ba, bb, bc, bd, be, dd, R, de, bf, S int32
	var bg, T, df, bh, dg, bi, bj, bk, bl, bm, dh, aq, ar, di, bn, dj int32
	var dk, dl, dm, dn, do, dp, dq, U, dr, ds, dt, bo, du, bp, dv, V int32
	var dw, dx, dy, t, dz, dA, j, dB, dC, W, dD, dE, dF, dG, as, dH int32
	var bq, X, Y, dI, dJ, dK, br, dL, bs, x, f, dM, bt, bu, Z, dN int32
	var dO, at, dP, bv, dQ, bw, au, dR, dS, aa, c, dT, y, dU, ab, bx int32
	var ac, ad, ae, dV, av, dW, dX, dY, dZ, d0, z, d1, d2, d3, d4, d5 int32
	var d6, aw, ax, ay, af, by, bz, d7, d8, d9, ea, eb, ec, ed, bA, ee int32
	var ef, az, bB, aA, aB, eg, bC, eh, ei, bD, ej, ek, el, em, en, eo int32
	var ep, A, eq, er, es, bE, et, aC, eu, bF, aD, bG, ev, ew, ex, ey int32
	var ag, ah, u, ez, eA, eB, B, eC, bH, ai, aE, eD, aF, eE, eF, eG int32
	var eH, eI, C, eJ, eK, eL, eM, eN, eO, aG, aH, aI, aj, bI, bJ, eP int32
	var eQ, eR, eS, eT, eU, eV, bK, eW, eX, aJ, bL, aK, aL, eY, bM, eZ int32
	var e0, bN, e1, e2, e3, e4, e5, e6, e7, D, e8, e9, fa, bO, fb, bP int32
	var E, F, G, fc, aM, bQ, bR, bS, fd, aN, fe, ff, fg, fh, fi, bT int32
	var fj, fk, bU, bV, fl, fm, fn, fo, fp, fq, fr, bW, fs, ft, aO, fu int32
	var fv, aP, aQ, fw, bX, fx, fy, fz, fA, fB, fC, fD, fE, bY, fF, fG int32
	var fH, fI, fJ, k, l, n, o, p, q, fK, fL, fM, fN, fO, fP, v int32
	var fQ, fR, fS int32
	w = 0
	bZ = m.G1
	if bZ == 2 {
		goto l
	}
	i = l0
	s = l1
	aR = w
	ak = w
	al = w
	aS = w
	H = w
m:
	cb = m.G1
	if cb == 2 {
		goto n
	}
	g = w
o:
	ci = m.G1
	if ci == 0 {
		goto p
	}
	am = aR
	d = aS
q:
	cj = m.G1
	aV = 0
	if base.B2i32(cj == aV)|base.B2i32(g == aV) != 0 {
		goto r
	}
	e = am
s:
	cR = m.G1
	if cR == 0 {
		goto t
	}
	N = ak
	h = al
u:
	cT = m.G1
	if cT == 0 {
		goto v
	}
	O = N
w:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
y:
	bp = O
z:
	dv = m.G1
	if dv != 0 {
		goto A
	}
	V = d + 7
B:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	t = V
D:
	dz = m.G1
	if dz == 0 {
		goto E
	}
	j = H
F:
	dB = m.G1
	if dB == 0 {
		goto G
	}
	X = e
	Y = h
H:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	br = X
J:
	dL = m.G1
	if dL != 0 {
		goto K
	}
	bs = 1
L:
	x = br
	f = bs
b:
	dM = m.G1
	if dM == 0 {
		goto M
	}
	au = x
N:
	dR = m.G1
	if dR == 0 {
		goto O
	}
	aa = i
	c = au
P:
	dT = m.G1
	if dT == 0 {
		goto Q
	}
	ac = aa
	ad = t
	ae = f
R:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	aC = ac
T:
	eu = m.G1
	if eu == 0 {
		E = aC
		F = ad
		G = ae
		goto c
	}
	bF = aC
	aD = ad
	bG = ae
U:
	ev = m.G1
	if ev == 0 {
		goto V
	}
	ag = bF
	ah = aD
	u = bG
W:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(g == 5) != 0 {
		goto X
	}
Y:
	eB = m.G1
	if eB == 0 {
		goto Z
	}
	ai = ag
	aE = ah
aa:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 6) != 0 {
		goto ab
	}
	bP = ai
ac:
	E = bP
	F = aE
	G = u
c:
	fc = m.G1
	if fc == 0 {
		goto ad
	}
	aM = E
	bQ = c
	bR = F
	bS = G
ae:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(g == 7) != 0 {
		goto af
	}
ag:
	fJ = m.G1
	if fJ == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 28
	b3 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i = b4
	s = ca
	aR = b5
	ak = b6
	al = b7
	aS = b8
	H = b9
	goto m
a:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = q
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = p
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 28
	m.StepsLeft = b
	return 0
n:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	g = ch
	goto o
p:
	aT = m.G0
	aU = aT - 16
	m.G0 = aU
	am = aT
	d = aU
	goto q
r:
	an = 0
	ck = m.G1
	if ck == 2 {
		goto ai
	}
	aX = an
	aY = an
aj:
	cr = m.G1
	if cr == 2 {
		goto ak
	}
	aZ = an
al:
	cy = m.G1
	if cy == 0 {
		goto am
	}
	J = aX
	K = aY
an:
	cB = m.G1
	if cB == 0 {
		goto ao
	}
	L = J
ap:
	cD = m.G1
	a2 = 0
	if base.B2i32(cD == a2)|base.B2i32(aZ == a2) != 0 {
		goto aq
	}
	a3 = L
ar:
	ao = a3
d:
	cG = m.G1
	if cG == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cQ = m.G1
	if cQ == 1 {
		k = i
		l = am
		n = ak
		o = al
		p = H
		q = 0
		goto a
	}
	e = a5
	goto s
ai:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aW)))
	cq = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aX = cp
	aY = cq
	goto aj
at:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = L
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = K
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 8
	a5 = 0
	goto e
ak:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aZ = cx
	goto al
am:
	cz = m.G0
	a0 = cz - 16
	m.G0 = a0
	cA = *(*int32)(unsafe.Add(a, _consts[59]))
	J = cA
	K = a0
	goto an
ao:
	if J == 0 {
		goto au
	}
	cC = *(*int32)(unsafe.Add(a, _consts[60]))
	if cC == 0 {
		ao = J
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a1
	L = a1
	goto ap
au:
	ao = 18709248
	goto d
aq:
	m.StepsLeft = b - 1
	cE = Fn8865(m, L)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		goto at
	}
	a3 = cE
	goto ar
as:
	m.G0 = K + 16
	a5 = ao
	goto e
t:
	cS = *(*int32)(unsafe.Add(a, _consts[62]))
	N = cS
	h = 0
	goto u
v:
	if N != 0 {
		bp = N
		goto z
	}
	O = d + 8
	goto w
x:
	I = 0
	cV = m.G1
	if cV == 2 {
		goto av
	}
	Q = O
	a6 = I
	a7 = I
	a8 = I
aw:
	c4 = m.G1
	if c4 == 2 {
		goto ax
	}
	a9 = I
ay:
	db = m.G1
	if db == 0 {
		goto az
	}
	bf = I
	S = a6
	bg = a7
	T = a8
aA:
	df = m.G1
	if df == 0 {
		goto aB
	}
	ar = bg
aC:
	di = m.G1
	bn = 0
	if base.B2i32(di == bn)|base.B2i32(a9 == bn) != 0 {
		goto aD
	}
f:
	dk = m.G1
	if dk == 0 {
		goto aE
	}
g:
	bo = 1
	du = m.G1
	if du == bo {
		k = i
		l = e
		n = O
		o = h
		p = H
		q = bo
		goto a
	}
	goto y
av:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 16
	cZ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(P)))
	c1 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = c0
	a6 = c3
	a7 = c1
	a8 = c2
	goto aw
aF:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(U))) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = S
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 16
	goto g
ax:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	a9 = da
	goto ay
az:
	dc = m.G0
	ap = dc - 16
	m.G0 = ap
	ba = *(*int32)(unsafe.Add(a, _consts[61]))
	bb = *(*int32)(unsafe.Add(a, _consts[62]))
	if bb != 0 {
		R = bb
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bc
	bd = 0
	be = *(*int32)(unsafe.Add(a, uint32(bc+28)))
	if be == bd {
		R = bd
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(be+12)))
	R = dd
h:
	de = *(*int32)(unsafe.Add(a, uint32(ba+44)))
	bf = base.B2i32(R != de)
	S = ap
	bg = R
	T = ba
	goto aA
aB:
	if bf == 0 {
		goto aG
	}
	bj = *(*int32)(unsafe.Add(a, _consts[62]))
	if bj != 0 {
		aq = bj
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bk
	bl = 0
	bm = *(*int32)(unsafe.Add(a, uint32(bk+28)))
	if bm == bl {
		aq = bl
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	aq = dh
i:
	ar = aq
	goto aC
aG:
	bh = T + 48
	dg = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = dg + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	*(*int32)(unsafe.Add(a, uint32(Q))) = bi
	goto f
aD:
	m.StepsLeft = b - 1
	Fn9086(m, ar, T, Q)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aF
	}
	goto f
aE:
	m.G0 = S + 16
	goto g
A:
	V = bp
	goto B
C:
	m.StepsLeft = b - 1
	dx = Fn8450(m, i, V)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		k = i
		l = e
		n = V
		o = h
		p = H
		q = 2
		goto a
	}
	t = dx
	goto D
E:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	j = dA
	goto F
G:
	if j != 0 {
		x = e
		f = h
		goto b
	}
	if e == 0 {
		x = e
		f = h
		goto b
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(e+73))))
	if dC != 1 {
		x = e
		f = h
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(W+37))))
	if dD != 0 {
		x = e
		f = h
		goto b
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(W+36))))
	if dE == 1 {
		goto aH
	}
aI:
	dG = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	as = *(*int32)(unsafe.Add(a, uint32(W+32)))
	if as&1 != 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	dH = Fn7945(m, as)
	a = m.M
	b = m.StepsLeft
	bq = dH
aK:
	X = dG
	Y = bq
	goto H
aH:
	dF = *(*int32)(unsafe.Add(a, uint32(W+16)))
	if dF == 2981 {
		x = e
		f = h
		goto b
	}
	goto aI
aJ:
	bq = as<<8 | 14
	goto aK
I:
	m.StepsLeft = b - 1
	dJ = Fn4775(m, X, Y, s)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		k = i
		l = X
		n = t
		o = Y
		p = j
		q = 3
		goto a
	}
	br = dJ
	goto J
K:
	bs = Y
	goto L
M:
	bt = *(*int32)(unsafe.Add(a, _consts[62]))
	if bt == 0 {
		goto aL
	}
	bw = bt
aM:
	au = bw
	goto N
aL:
	bu = d + 8
	Z = *(*int32)(unsafe.Add(a, _consts[61]))
	dN = *(*int32)(unsafe.Add(a, uint32(Z+184)))
	dO = *(*int32)(unsafe.Add(a, uint32(Z+44)))
	if dN == dO {
	}
	at = Z + 48
	dP = *(*int32)(unsafe.Add(a, uint32(at)))
	bv = dP - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = bv
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	dQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if dQ == 0 {
		goto aN
	}
aO:
	bw = bu
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(Z+44))) = 0
	goto aO
O:
	if j != 0 {
		aM = i
		bQ = au
		bR = t
		bS = f
		goto ae
	}
	dS = *(*int32)(unsafe.Add(a, uint32(t)))
	aa = base.B2i32(f == 0)
	c = dS
	goto P
Q:
	if aa != 0 {
		bF = aa
		aD = t
		bG = f
		goto U
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+28)))
	dU = base.B2i32(y == 0)
	if y == 0 {
		E = dU
		F = y
		G = f
		goto c
	}
	ab = c + 4
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bx != 0 {
		E = bx
		F = y
		G = ab
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	ac = d + 8
	ad = y
	ae = ab
	goto R
S:
	av = 0
	dW = m.G1
	if dW == 2 {
		goto aP
	}
	aw = 4661
	ax = ac
	ay = 4662
	af = c
	by = av
	bz = av
aQ:
	d7 = m.G1
	if d7 == 2 {
		goto aR
	}
	bA = av
aS:
	ee = m.G1
	if ee == 0 {
		goto aT
	}
	aA = by
	aB = bz
aU:
	eg = m.G1
	bC = 0
	if base.B2i32(eg == bC)|base.B2i32(bA == bC) != 0 {
		goto aV
	}
	bD = af
aW:
	ej = m.G1
	if ej == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	et = m.G1
	if et == 1 {
		k = ac
		l = c
		n = ad
		o = ae
		p = j
		q = 4
		goto a
	}
	aC = bE
	goto T
aP:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 24
	d0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(z)))
	d2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	aw = d1
	ax = d2
	ay = d3
	af = d4
	by = d6
	bz = d5
	goto aQ
aY:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aw
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aA
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 24
	bE = 0
	goto j
aR:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bA = ed
	goto aS
aT:
	ef = m.G0
	az = ef - 16
	m.G0 = az
	bB = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bB
	aA = bB
	aB = az
	goto aU
aV:
	m.StepsLeft = b - 1
	eh = Fn4149(m, aA, aw, ax, ay, af)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto aY
	}
	bD = eh
	goto aW
aX:
	m.G0 = aB + 16
	bE = bD
	goto j
V:
	ew = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	ex = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ey = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ag = ew
	ah = ey
	u = ex
	goto W
X:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32, int32, int32))(m, s, ag, u)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		k = ag
		l = c
		n = ah
		o = u
		p = j
		q = 5
		goto a
	}
	goto Y
Z:
	B = *(*int32)(unsafe.Add(a, uint32(c+28)))
	eC = base.B2i32(B == 0)
	if B == 0 {
		E = eC
		F = B
		G = u
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bH != 0 {
		E = bH
		F = B
		G = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	ai = d + 8
	aE = B
	goto aa
ab:
	aF = 0
	eE = m.G1
	if eE == 2 {
		goto aZ
	}
	aG = 4661
	aH = ai
	aI = 4662
	aj = c
	bI = aF
	bJ = aF
a0:
	eP = m.G1
	if eP == 2 {
		goto a1
	}
	bK = aF
a2:
	eW = m.G1
	if eW == 0 {
		goto a3
	}
	aK = bI
	aL = bJ
a4:
	eY = m.G1
	bM = 0
	if base.B2i32(eY == bM)|base.B2i32(bK == bM) != 0 {
		goto a5
	}
	bN = aj
a6:
	e1 = m.G1
	if e1 == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fb = m.G1
	if fb == 1 {
		k = ai
		l = c
		n = aE
		o = u
		p = j
		q = 6
		goto a
	}
	bP = bO
	goto ac
aZ:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 24
	eI = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(C)))
	eK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(C)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(C)+20))
	aG = eJ
	aH = eK
	aI = eL
	aj = eM
	bI = eO
	bJ = eN
	goto a0
a8:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aG
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = aK
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 24
	bO = 0
	goto k
a1:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bK = eV
	goto a2
a3:
	eX = m.G0
	aJ = eX - 16
	m.G0 = aJ
	bL = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bL
	aK = bL
	aL = aJ
	goto a4
a5:
	m.StepsLeft = b - 1
	eZ = Fn4149(m, aK, aG, aH, aI, aj)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto a8
	}
	bN = eZ
	goto a6
a7:
	m.G0 = aL + 16
	bO = bN
	goto k
ad:
	m.G0 = d + 16
	m.StepsLeft = b
	return s
af:
	aN = 0
	fe = m.G1
	if fe == 2 {
		goto a9
	}
	bU = aN
	bV = aN
ba:
	fl = m.G1
	if fl == 2 {
		goto bb
	}
	bW = aN
bc:
	fs = m.G1
	if fs == 0 {
		goto bd
	}
	aP = bU
	aQ = bV
be:
	fw = m.G1
	bX = 0
	if base.B2i32(fw == bX)|base.B2i32(bW == bX) != 0 {
		goto bf
	}
bg:
	fy = m.G1
	if fy == 0 {
		goto bh
	}
bi:
	fI = m.G1
	if fI == 1 {
		k = aM
		l = bQ
		n = bR
		o = bS
		p = j
		q = 7
		goto a
	}
	goto ag
a9:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 8
	fi = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(bT)))
	fk = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bU = fk
	bV = fj
	goto ba
bj:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = aP
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 8
	goto bi
bb:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	bW = fr
	goto bc
bd:
	ft = m.G0
	aO = ft - 16
	m.G0 = aO
	fu = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	fv = Fn7947(m, aM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aO))) = fv
	aP = fu
	aQ = aO
	goto be
bf:
	m.StepsLeft = b - 1
	Fn3993(m, aP, 16821689, aQ)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		goto bj
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8549(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, bZ, b0, b1, b2, b3, k, b4, b5, b6, b7, b8, b9, ca, b, L int32
	var aQ, D, x, aR, l, cb, cc, cd, ce, cf, cg, ch, h, ci, aS, aT int32
	var aw, d, cj, aU, ax, ck, aV, ay, cl, cm, cn, co, cp, aW, cq, cr int32
	var az, aA, cs, ct, cu, cv, cw, cx, cy, aB, cz, aX, cA, cB, aC, cC int32
	var cD, aY, cE, y, cF, aZ, a0, cG, cH, cI, cJ, cK, cL, a1, cM, cN int32
	var cO, a2, cP, e, cQ, cR, aD, cS, a3, aE, cT, aF, cU, cV, cW, cX int32
	var cY, a4, cZ, c0, a5, a6, c1, c2, c3, c4, c5, c6, c7, a7, c8, c9 int32
	var a8, da, N, O, db, dc, a9, P, dd, ba, de, df, bb, aG, dg, dh int32
	var di, dj, dk, dl, dm, bc, dn, do, dp, bd, be, dq, f, dr, ds, dt int32
	var bf, du, z, Q, dv, R, dw, dx, S, E, F, dy, dz, dA, T, dB int32
	var bg, dC, bh, bi, A, U, V, W, dD, bj, bk, bl, bm, X, n, i int32
	var Y, dE, dF, aH, dG, dH, Z, dI, aa, dJ, G, dK, dL, dM, dN, dO int32
	var ab, dP, dQ, dR, dS, ac, bn, bo, bp, dT, dU, dV, dW, dX, dY, dZ int32
	var bq, d0, d1, aI, br, bs, bt, bu, bv, d2, ad, d3, bw, ae, bx, af int32
	var d4, by, d5, bz, bA, bB, bC, bD, d6, aJ, aK, d7, bE, d8, d9, ea int32
	var eb, ec, ed, ee, ef, ag, eg, eh, ei, ej, bF, ek, el, j, ah, em int32
	var bG, bH, ai, en, aL, eo, ep, eq, er, es, bI, et, eu, bJ, bK, ev int32
	var ew, ex, ey, ez, eA, eB, bL, eC, eD, bM, eE, aj, ak, eF, eG, bN int32
	var al, eH, bO, eI, eJ, bP, aM, eK, eL, eM, eN, eO, eP, eQ, bQ, eR int32
	var eS, eT, bR, eU, g, eV, eW, eX, eY, bS, B, H, eZ, aN, e0, am int32
	var I, J, e1, e2, e3, an, e4, bT, e5, bU, bV, ao, C, ap, aq, bW int32
	var e6, bX, ar, K, as, at, au, e7, e8, aO, e9, fa, fb, fc, av, fd int32
	var fe, aP, ff, bY, fg, fh, o, p, q, r, s, t, u, fi, fj, fk int32
	var fl, fm, fn, v, fo, fp, fq int32
	w = 0
	bZ = m.G1
	if bZ == 2 {
		goto s
	}
	b = l0
	L = l1
	aQ = w
	D = w
	x = w
	aR = w
	l = w
t:
	cb = m.G1
	if cb == 2 {
		goto u
	}
	h = w
v:
	ci = m.G1
	if ci == 0 {
		goto w
	}
	aw = aQ
	d = aR
x:
	cj = m.G1
	if L != 0 {
		goto y
	}
	aU = 1
z:
	ax = 0
	ck = m.G1
	if base.B2i32(ck == ax)|base.B2i32(h == ax) != 0 {
		goto A
	}
	aV = ax
B:
	if aV != 0 {
		goto C
	}
	e = L
D:
	cQ = m.G1
	if cQ == 0 {
		goto E
	}
	aD = aw
F:
	cS = m.G1
	if cS == 0 {
		goto G
	}
	aE = aD
H:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(h == 1) != 0 {
		goto I
	}
	f = D
J:
	dr = m.G1
	if dr == 0 {
		goto K
	}
	z = aE
	Q = x
L:
	dv = m.G1
	if dv == 0 {
		goto M
	}
	S = f
	E = Q
	F = l
N:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(h == 2) != 0 {
		goto O
	}
	T = S
P:
	dB = m.G1
	if dB == 0 {
		goto Q
	}
	bh = z
	bi = T
R:
	A = bh
	U = bi
	V = E
	W = F
b:
	dD = m.G1
	if dD != 0 {
		goto S
	}
	bj = b + 16
	if A != 0 {
		goto T
	}
	bk = bj
U:
	bl = bj
	bm = bk
V:
	X = bl
	n = V
	i = W
	Y = bm
f:
	dE = m.G1
	if dE == 0 {
		goto W
	}
	aH = Y
X:
	dG = m.G1
	if dG == 0 {
		goto Y
	}
	Z = aH
Z:
	dI = m.G1
	if dI == 0 {
		goto aa
	}
	aa = Z
ab:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(h == 3) != 0 {
		goto ac
	}
ad:
	bF = aa
ae:
	ek = m.G1
	if ek == 0 {
		goto af
	}
	j = bF
	ah = X
ag:
	em = m.G1
	if em == 0 {
		goto ah
	}
	ai = ah
ai:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(h == 4) != 0 {
		goto aj
	}
	g = n
ak:
	eV = m.G1
	if eV == 0 {
		goto al
	}
	B = ai
	H = i
am:
	eZ = m.G1
	if eZ == 0 {
		goto an
	}
	am = b
	I = g
	J = H
ao:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(h == 5) != 0 {
		goto ap
	}
	an = am
aq:
	e4 = m.G1
	if e4 == 0 {
		goto ar
	}
	bU = an
	bV = B
as:
	ao = bU
	C = bV
	ap = I
	aq = J
c:
	if C != 0 {
		goto at
	}
	bW = j
au:
	e6 = m.G1
	if e6 != 0 {
		goto av
	}
	bX = bW
aw:
	ar = ao
	K = bX
	as = C
	at = ap
	au = aq
d:
	e7 = m.G1
	if e7 == 0 {
		goto ax
	}
	aO = ar
ay:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(h == 6) != 0 {
		goto az
	}
aA:
	fb = m.G1
	if fb == 0 {
		goto aB
	}
e:
	fh = m.G1
	if fh == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 28
	b3 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = b4
	L = ca
	aQ = b5
	D = b6
	x = b7
	aR = b8
	l = b9
	goto t
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = u
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = t
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 28
	m.StepsLeft = c
	return 0
u:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	h = ch
	goto v
w:
	aS = m.G0
	aT = aS - 16
	m.G0 = aT
	aw = aS
	d = aT
	goto x
y:
	aU = cj
	goto z
A:
	aV = aU
	goto B
C:
	ay = 0
	cl = m.G1
	if cl == 2 {
		goto aD
	}
	az = ay
	aA = ay
aE:
	cs = m.G1
	if cs == 2 {
		goto aF
	}
	aB = ay
aG:
	cz = m.G1
	aX = 0
	if base.B2i32(cz == aX)|base.B2i32(aB == aX) != 0 {
		goto aH
	}
	aC = aA
aI:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(aB == 1) != 0 {
		goto aJ
	}
	y = az
aK:
	cF = m.G1
	if cF == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cP = m.G1
	if cP == 1 {
		o = b
		p = L
		q = aw
		r = D
		s = x
		t = l
		u = 0
		goto a
	}
	e = a2
	goto D
aD:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(aW)))
	cr = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	az = cq
	aA = cr
	goto aE
h:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = a0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = az
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aZ
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	a2 = 0
	goto g
aF:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aB = cy
	goto aG
aH:
	m.StepsLeft = c - 1
	cA = Fn4592(m, 48)
	a = m.M
	c = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		aZ = aA
		a0 = 0
		goto h
	}
	aC = cA
	goto aI
aJ:
	m.StepsLeft = c - 1
	cD = Fn4592(m, 24)
	a = m.M
	c = m.StepsLeft
	aY = 1
	cE = m.G1
	if cE == aY {
		aZ = aC
		a0 = aY
		goto h
	}
	y = cD
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aC
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 18082736
	*(*int64)(unsafe.Add(a, uint32(y))) = 770
	a2 = y
	goto g
E:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aD = base.B2i32(cR&1 == 0)
	goto F
G:
	if aD == 0 {
		goto aM
	}
aN:
	X = D
	n = x
	i = l
	Y = b + 16
	goto f
aO:
	aE = a3
	goto H
aM:
	a3 = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if a3 != 0 {
		goto aO
	}
	goto aN
I:
	aF = 0
	cU = m.G1
	if cU == 2 {
		goto aP
	}
	a5 = aF
	a6 = aF
aQ:
	c1 = m.G1
	if c1 == 2 {
		goto aR
	}
	a7 = aF
aS:
	c8 = m.G1
	if c8 == 0 {
		goto aT
	}
	N = a5
	O = a6
aU:
	db = m.G1
	if db == 0 {
		goto aV
	}
	P = N
aW:
	dd = m.G1
	ba = 0
	if base.B2i32(dd == ba)|base.B2i32(a7 == ba) != 0 {
		goto aX
	}
	bb = P
aY:
	aG = bb
i:
	dg = m.G1
	if dg == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	be = 1
	dq = m.G1
	if dq == be {
		o = b
		p = e
		q = aE
		r = D
		s = x
		t = l
		u = be
		goto a
	}
	f = bd
	goto J
aP:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 8
	cY = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	a5 = cZ
	a6 = c0
	goto aQ
a0:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = P
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = O
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	bd = 0
	goto j
aR:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a7 = c7
	goto aS
aT:
	c9 = m.G0
	a8 = c9 - 16
	m.G0 = a8
	da = *(*int32)(unsafe.Add(a, _consts[59]))
	N = da
	O = a8
	goto aU
aV:
	if N == 0 {
		goto a1
	}
	dc = *(*int32)(unsafe.Add(a, _consts[60]))
	if dc == 0 {
		aG = N
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = a9
	P = a9
	goto aW
a1:
	aG = 18709248
	goto i
aX:
	m.StepsLeft = c - 1
	de = Fn8865(m, P)
	a = m.M
	c = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto a0
	}
	bb = de
	goto aY
aZ:
	m.G0 = O + 16
	bd = aG
	goto j
K:
	if f == 0 {
		goto k
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if ds != 0 {
		goto k
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if dt == 0 {
		X = f
		n = x
		i = l
		Y = b + 16
		goto f
	}
k:
	bf = 0
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	z = bf
	Q = base.B2i32(du&1 == bf)
	goto L
M:
	if Q != 0 {
		A = z
		U = f
		V = Q
		W = l
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+96)))
	dw = base.B2i32(R == 0)
	if R == 0 {
		A = z
		U = f
		V = R
		W = dw
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(f)))
	S = dx
	E = R
	F = d + 8
	goto N
O:
	m.StepsLeft = c - 1
	dz = Fn7464(m, E, S, F)
	a = m.M
	c = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		o = b
		p = e
		q = z
		r = S
		s = E
		t = F
		u = 2
		goto a
	}
	T = dz
	goto P
Q:
	bg = base.B2i32(T == 0)
	if T == 0 {
		A = z
		U = bg
		V = E
		W = F
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bh = dC
	bi = bg
	goto R
S:
	bl = U
	bm = A
	goto V
T:
	bk = A
	goto U
W:
	dF = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	aH = base.B2i32(dF == 0)
	goto X
Y:
	if aH != 0 {
		goto e
	}
	dH = *(*int32)(unsafe.Add(a, _consts[62]))
	Z = dH
	goto Z
aa:
	if Z != 0 {
		bF = Z
		goto ae
	}
	aa = d + 4
	goto ab
ac:
	G = 0
	dK = m.G1
	if dK == 2 {
		goto a2
	}
	ac = aa
	bn = G
	bo = G
	bp = G
a3:
	dT = m.G1
	if dT == 2 {
		goto a4
	}
	bq = G
a5:
	d0 = m.G1
	if d0 == 0 {
		goto a6
	}
	bw = G
	ae = bn
	bx = bo
	af = bp
a7:
	d4 = m.G1
	if d4 == 0 {
		goto a8
	}
	aK = bx
a9:
	d7 = m.G1
	bE = 0
	if base.B2i32(d7 == bE)|base.B2i32(bq == bE) != 0 {
		goto ba
	}
l:
	d9 = m.G1
	if d9 == 0 {
		goto bb
	}
m:
	ej = m.G1
	if ej == 1 {
		o = b
		p = e
		q = aa
		r = X
		s = n
		t = i
		u = 3
		goto a
	}
	goto ad
a2:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 16
	dO = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(ab)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = dP
	bn = dS
	bo = dQ
	bp = dR
	goto a3
bc:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ae
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 16
	goto m
a4:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bq = dZ
	goto a5
a6:
	d1 = m.G0
	aI = d1 - 16
	m.G0 = aI
	br = *(*int32)(unsafe.Add(a, _consts[61]))
	bs = *(*int32)(unsafe.Add(a, _consts[62]))
	if bs != 0 {
		ad = bs
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bt
	bu = 0
	bv = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	if bv == bu {
		ad = bu
		goto n
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	ad = d2
n:
	d3 = *(*int32)(unsafe.Add(a, uint32(br+44)))
	bw = base.B2i32(ad != d3)
	ae = aI
	bx = ad
	af = br
	goto a7
a8:
	if bw == 0 {
		goto bd
	}
	bA = *(*int32)(unsafe.Add(a, _consts[62]))
	if bA != 0 {
		aJ = bA
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bB
	bC = 0
	bD = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	if bD == bC {
		aJ = bC
		goto o
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	aJ = d6
o:
	aK = aJ
	goto a9
bd:
	by = af + 48
	d5 = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	*(*int32)(unsafe.Add(a, uint32(ac))) = bz
	goto l
ba:
	m.StepsLeft = c - 1
	Fn9086(m, aK, af, ac)
	a = m.M
	c = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto bc
	}
	goto l
bb:
	m.G0 = ae + 16
	goto m
af:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	j = b + 16
	ah = base.B2i32(el&1 == 0)
	goto ag
ah:
	if ah != 0 {
		ar = b
		K = j
		as = ah
		at = n
		au = i
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+96)))
	bH = base.B2i32(bG == 0)
	if bG == 0 {
		ar = b
		K = j
		as = bH
		at = n
		au = i
		goto d
	}
	ai = bH
	goto ai
aj:
	aL = 0
	eo = m.G1
	if eo == 2 {
		goto be
	}
	bJ = aL
	bK = aL
bf:
	ev = m.G1
	if ev == 2 {
		goto bg
	}
	bL = aL
bh:
	eC = m.G1
	if eC == 0 {
		goto bi
	}
	aj = bJ
	ak = bK
bj:
	eF = m.G1
	if eF == 0 {
		goto bk
	}
	al = aj
bl:
	eH = m.G1
	bO = 0
	if base.B2i32(eH == bO)|base.B2i32(bL == bO) != 0 {
		goto bm
	}
	bP = al
bn:
	aM = bP
p:
	eK = m.G1
	if eK == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eU = m.G1
	if eU == 1 {
		o = b
		p = e
		q = j
		r = ai
		s = n
		t = i
		u = 4
		goto a
	}
	g = bR
	goto ak
be:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 8
	es = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(bI)))
	eu = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	bJ = et
	bK = eu
	goto bf
bp:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = al
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = ak
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 8
	bR = 0
	goto q
bg:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bL = eB
	goto bh
bi:
	eD = m.G0
	bM = eD - 16
	m.G0 = bM
	eE = *(*int32)(unsafe.Add(a, _consts[59]))
	aj = eE
	ak = bM
	goto bj
bk:
	if aj == 0 {
		goto bq
	}
	eG = *(*int32)(unsafe.Add(a, _consts[60]))
	if eG == 0 {
		aM = aj
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bN
	al = bN
	goto bl
bq:
	aM = 18709248
	goto p
bm:
	m.StepsLeft = c - 1
	eI = Fn8865(m, al)
	a = m.M
	c = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto bp
	}
	bP = eI
	goto bn
bo:
	m.G0 = ak + 16
	bR = aM
	goto q
al:
	if g == 0 {
		goto r
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if eW != 0 {
		goto r
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if eX != 1 {
		ar = b
		K = j
		as = ai
		at = g
		au = i
		goto d
	}
r:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bS = 0
	B = bS
	H = base.B2i32(eY&1 == bS)
	goto am
an:
	if H != 0 {
		ao = b
		C = B
		ap = g
		aq = H
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if aN == 0 {
		ao = aN
		C = B
		ap = g
		aq = H
		goto c
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(g)))
	am = aN
	I = e0
	J = d + 12
	goto ao
ap:
	m.StepsLeft = c - 1
	e2 = Fn7464(m, am, I, J)
	a = m.M
	c = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		o = am
		p = e
		q = j
		r = B
		s = I
		t = J
		u = 5
		goto a
	}
	an = e2
	goto aq
ar:
	bT = base.B2i32(an == 0)
	if an == 0 {
		ao = bT
		C = B
		ap = I
		aq = J
		goto c
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bU = bT
	bV = e5
	goto as
at:
	bW = C
	goto au
av:
	bX = j
	goto aw
ax:
	e8 = *(*int32)(unsafe.Add(a, uint32(K+20)))
	aO = e8
	goto ay
az:
	m.StepsLeft = c - 1
	Fn7978(m, aO, 4678, e)
	a = m.M
	c = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		o = aO
		p = e
		q = K
		r = as
		s = at
		t = au
		u = 6
		goto a
	}
	goto aA
aB:
	fc = *(*int32)(unsafe.Add(a, _consts[62]))
	if fc != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, _consts[61]))
	fd = *(*int32)(unsafe.Add(a, uint32(av+184)))
	fe = *(*int32)(unsafe.Add(a, uint32(av+44)))
	if fd == fe {
	}
	aP = av + 48
	ff = *(*int32)(unsafe.Add(a, uint32(aP)))
	bY = ff - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bY
	*(*int32)(unsafe.Add(a, uint32(d+4))) = bY
	fg = *(*int32)(unsafe.Add(a, uint32(aP)))
	if fg == 0 {
		goto br
	}
bs:
	goto e
br:
	*(*int32)(unsafe.Add(a, uint32(av+44))) = 0
	goto bs
aC:
	m.G0 = d + 16
	m.StepsLeft = c
	return e
}
func Fn8555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bQ, bR, bS, bT, bU, d, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, z, a1, Q, av, a2, a3, a4, a5, a6, a7, a8, a9, b7 int32
	var b8, b9, ca, cb, cc, cd, s, ce, cf, ba, bb, k, bc, aw, bd, ax int32
	var ay, az, aA, aB, aC, cg, ch, R, be, f, bf, c, l, S, o, g int32
	var ci, T, cj, bg, ck, cl, aD, cm, A, cn, bh, co, bi, cp, aE, B int32
	var cq, t, cr, cs, bj, ct, C, cu, bk, cv, bl, cw, cx, cy, cz, cA int32
	var aF, cB, cC, cD, U, V, bm, cE, h, cF, cG, cH, cI, cJ, cK, cL int32
	var D, cM, bn, cN, cO, E, cP, aG, cQ, cR, aH, cS, aI, W, cT, cU int32
	var bo, cV, p, cW, cX, X, cY, cZ, c0, q, c1, c2, Y, c3, Z, c4 int32
	var aJ, F, c5, c6, c7, bp, c8, c9, bq, aa, da, br, u, db, ab, ac int32
	var ad, ae, dc, dd, de, df, dg, dh, aK, di, dj, dk, bs, dl, af, dm int32
	var dn, bt, aL, aM, aN, do, bu, v, bv, n, dp, dq, dr, ag, ds, aO int32
	var aP, bw, bx, aQ, w, dt, aR, du, dv, dw, dx, dy, by, dz, dA, bz int32
	var bA, dB, dC, dD, dE, dF, dG, dH, bB, dI, dJ, bC, dK, ah, ai, dL int32
	var dM, bD, aj, dN, bE, dO, dP, bF, aS, dQ, dR, dS, dT, dU, dV, dW int32
	var bG, dX, dY, dZ, bH, d0, i, d1, d2, bI, d3, bJ, x, ak, d4, al int32
	var d5, d6, G, am, H, d7, d8, d9, an, ea, bK, eb, bL, bM, y, ao int32
	var ap, aq, bN, ec, bO, ar, as, at, au, aT, ed, bP, aU, aV, aW, aX int32
	var aY, aZ, ee, a0, ef, eg, r, eh, I, J, K, L, N, O, P, ei int32
	var ej, ek, el, em, en, e, eo, ep, eq int32
	var er, es int64
	j = 0
	bQ = m.G1
	if bQ == 2 {
		goto o
	}
	z = l0
	a1 = l1
	Q = l2
	av = l3
	a2 = j
	a3 = j
	a4 = j
	a5 = 1
	a6 = j
	a7 = j
	a8 = j
	a9 = j
p:
	b7 = m.G1
	if b7 == 2 {
		goto q
	}
	s = j
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	bb = a3
	k = a7
	bc = a9
t:
	aw = a1
	bd = a2
	ax = bb
	ay = a4
	az = a5
	aA = a6
	aB = a8
	aC = bc
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = m.G1
	ch = m.G1
	if ch != 0 {
		goto v
	}
	R = base.B2i32(ax == 0)
w:
	if R != 0 {
		goto x
	}
	be = 1
y:
	if be == 0 {
		aU = aw
		aV = R
		aW = ay
		aX = az
		aY = aA
		aZ = aB
		goto g
	}
	f = aw
	bf = R
	c = ax
	l = ay
	S = az
	o = aA
	g = aB
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = m.G1
	if ci != 0 {
		goto A
	}
	T = k + 12
B:
	cj = m.G1
	bg = 0
	if base.B2i32(cj == bg)|base.B2i32(s == bg) != 0 {
		goto C
	}
	aD = T
D:
	cm = m.G1
	if cm != 0 {
		goto E
	}
	A = base.B2i32(aD == 0)
F:
	cn = m.G1
	if cn == 0 {
		goto G
	}
	aE = A
	B = S
H:
	cq = m.G1
	if cq == 0 {
		goto I
	}
	t = aE
J:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(s == 1) != 0 {
		goto K
	}
	C = B
L:
	cu = m.G1
	if C != 0 {
		goto M
	}
	bk = 1
N:
	if bk == 0 {
		aL = f
		aM = t
		aN = C
		goto h
	}
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(s == 2) != 0 {
		goto O
	}
	af = f
P:
	dm = m.G1
	if dm == 0 {
		goto Q
	}
	bt = af
R:
	aL = bt
	aM = t
	aN = C
h:
	do = m.G1
	if do == 0 {
		goto S
	}
	v = aL
	bv = aM
	n = aN
T:
	dp = m.G1
	if dp == 0 {
		goto U
	}
	ag = bv
V:
	ds = m.G1
	if ds == 0 {
		goto W
	}
	aQ = ag
	w = o
X:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(s == 3) != 0 {
		goto Y
	}
	i = l
Z:
	d1 = m.G1
	if d1 == 0 {
		goto aa
	}
	x = aQ
	ak = g
ab:
	d4 = m.G1
	if d4 == 0 {
		goto ac
	}
	G = i
	am = w
	H = ak
ad:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(s == 4) != 0 {
		goto ae
	}
	an = am
af:
	ea = m.G1
	if ea == 0 {
		goto ag
	}
	bL = x
	bM = an
ah:
	y = bL
	ao = G
	ap = bM
	aq = H
e:
	if y != 0 {
		goto ai
	}
	bN = c + 16
aj:
	ec = m.G1
	if ec != 0 {
		goto ak
	}
	bO = bN
al:
	ar = y
	as = ao
	at = ap
	au = aq
	aT = bO
i:
	ed = m.G1
	if ed == 0 {
		goto am
	}
an:
	aU = v
	aV = ar
	aW = as
	aX = n
	aY = at
	aZ = au
g:
	ee = m.G1
	if ee == 0 {
		goto ao
	}
	r = aV
a:
	eh = m.G1
	if eh == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 48
	bU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = bV
	a1 = b6
	Q = bW
	av = bY
	a2 = bZ
	a3 = b0
	a4 = b1
	a5 = bX
	a6 = b3
	a7 = b2
	a8 = b4
	a9 = b5
	goto p
b:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = P
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aC
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 48
	m.StepsLeft = b
	return 0
q:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	s = cd
	goto r
s:
	cf = m.G0
	ba = cf - 32
	m.G0 = ba
	bb = z
	k = ba
	bc = 0
	goto t
v:
	R = bd
	goto w
x:
	be = cg
	goto y
A:
	T = bf
	goto B
C:
	m.StepsLeft = b - 1
	ck = Fn8548(m, c, f, T)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		I = f
		J = T
		K = l
		L = S
		N = o
		O = g
		P = 0
		goto b
	}
	aD = ck
	goto D
E:
	A = aD
	goto F
G:
	if A != 0 {
		v = f
		bv = A
		n = S
		goto T
	}
	if av != 0 {
		goto aq
	}
	bi = A
ar:
	cp = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aE = bi
	B = base.B2i32(cp != 10)
	goto H
aq:
	bh = 0
	co = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if co == 1 {
		r = bh
		goto a
	}
	bi = bh
	goto ar
I:
	if B != 0 {
		aL = f
		aM = aE
		aN = B
		goto h
	}
	t = 0
	goto J
K:
	m.StepsLeft = b - 1
	cs = Fn8529(m, c, f, 0)
	a = m.M
	b = m.StepsLeft
	bj = 1
	ct = m.G1
	if ct == bj {
		I = f
		J = t
		K = l
		L = B
		N = o
		O = g
		P = bj
		goto b
	}
	C = cs
	goto L
M:
	bk = cu
	goto N
O:
	bl = 0
	cw = m.G1
	if cw == 2 {
		goto as
	}
	U = c
	V = f
	bm = bl
at:
	cE = m.G1
	if cE != 0 {
		goto au
	}
	h = 0
av:
	cF = m.G1
	if cF == 2 {
		goto aw
	}
	D = bl
ax:
	cM = m.G1
	bn = 0
	if base.B2i32(cM == bn)|base.B2i32(D == bn) != 0 {
		goto ay
	}
	E = V
az:
	cP = m.G1
	if cP != 0 {
		goto aA
	}
	aG = base.B2i32(E == 0)
aB:
	cQ = m.G1
	if cQ == 0 {
		goto aC
	}
	aI = aG
	W = E
aD:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(D == 1) != 0 {
		goto aE
	}
	p = aI
aF:
	cW = m.G1
	if cW == 0 {
		goto aG
	}
	X = W
aH:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(D == 2) != 0 {
		goto aI
	}
	q = X
aJ:
	c1 = m.G1
	if c1 == 0 {
		goto aK
	}
	Y = h
aL:
	c3 = m.G1
	if c3 == 0 {
		goto aM
	}
	aJ = q
	F = Y
aN:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(D == 3) != 0 {
		goto aO
	}
	bp = aJ
aP:
	c8 = m.G1
	if c8 == 0 {
		goto aQ
	}
	bq = F
aR:
	aa = bq
f:
	da = m.G1
	if da != 0 {
		goto aS
	}
	br = 0
aT:
	u = br
c:
	db = m.G1
	if db == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dl = m.G1
	if dl == 1 {
		I = f
		J = t
		K = l
		L = C
		N = o
		O = g
		P = 2
		goto b
	}
	af = bs
	goto P
as:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aF)))
	cC = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	U = cB
	V = cD
	bm = cC
	goto at
d:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = ae
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ab
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = ad
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	bs = 0
	goto j
au:
	h = bm
	goto av
aw:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	D = cL
	goto ax
ay:
	m.StepsLeft = b - 1
	cN = Fn8522(m, U, V)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		ab = U
		ac = V
		ad = h
		ae = 0
		goto d
	}
	E = cN
	goto az
aA:
	aG = U
	goto aB
aC:
	if aG != 0 {
		u = h
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if cR != 10 {
		u = h
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E+12)))
	cS = base.B2i32(aH == 0)
	if aH == 0 {
		u = h
		goto c
	}
	aI = cS
	W = aH
	goto aD
aE:
	m.StepsLeft = b - 1
	cU = Fn4021(m, W, 18088648)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cV = m.G1
	if cV == bo {
		ab = aI
		ac = W
		ad = h
		ae = bo
		goto d
	}
	p = cU
	goto aF
aG:
	cX = *(*int32)(unsafe.Add(a, uint32(p+8)))
	X = cX
	goto aH
aI:
	m.StepsLeft = b - 1
	cZ = Fn4021(m, X, 18088712)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		ab = p
		ac = X
		ad = h
		ae = 2
		goto d
	}
	q = cZ
	goto aJ
aK:
	if q == 0 {
		u = h
		goto c
	}
	er = *(*int64)(unsafe.Add(a, uint32(q+8)))
	c2 = *(*int32)(unsafe.Add(a, _consts[61]))
	es = *(*int64)(unsafe.Add(a, uint32(c2+192)))
	Y = base.B2i32(er == es)
	goto aL
aM:
	if Y == 0 {
		goto aV
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q+4)))
	c4 = base.B2i32(Z == 2)
	if Z == 2 {
		aa = Z
		goto f
	}
	aJ = c4
	F = Z
	goto aN
aV:
	*(*int64)(unsafe.Add(a, uint32(q+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 2
	aa = Y
	goto f
aO:
	m.StepsLeft = b - 1
	c6 = Fn8025(m, F)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		ab = p
		ac = aJ
		ad = F
		ae = 3
		goto d
	}
	bp = c6
	goto aP
aQ:
	if bp == 0 {
		aa = F
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(p+28)))
	if c9 != 10 {
		u = p
		goto c
	}
	bq = p
	goto aR
aS:
	br = aa
	goto aT
aU:
	bs = u
	goto j
Q:
	dn = base.B2i32(af == 0)
	if af == 0 {
		r = t
		goto a
	}
	bt = dn
	goto R
S:
	if Q == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, _consts[54]))
	if c != bu {
		goto k
	}
	if z != bu {
		r = 0
		goto a
	}
k:
	r = 6
	goto a
U:
	dq = base.B2i32(n == 0)
	if n == 0 {
		aU = v
		aV = dq
		aW = l
		aX = n
		aY = o
		aZ = g
		goto g
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ag = base.B2i32(dr&1 == 0)
	goto V
W:
	if ag == 0 {
		goto aW
	}
	bw = ag
	bx = o
aX:
	ar = bw
	as = l
	at = bx
	au = g
	aT = c + 16
	goto i
aY:
	aQ = aP
	w = aO
	goto X
aW:
	aO = c + 96
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP != 0 {
		goto aY
	}
	bw = aP
	bx = aO
	goto aX
Y:
	aR = 0
	du = m.G1
	if du == 2 {
		goto aZ
	}
	bz = aR
	bA = aR
a0:
	dB = m.G1
	if dB == 2 {
		goto a1
	}
	bB = aR
a2:
	dI = m.G1
	if dI == 0 {
		goto a3
	}
	ah = bz
	ai = bA
a4:
	dL = m.G1
	if dL == 0 {
		goto a5
	}
	aj = ah
a6:
	dN = m.G1
	bE = 0
	if base.B2i32(dN == bE)|base.B2i32(bB == bE) != 0 {
		goto a7
	}
	bF = aj
a8:
	aS = bF
l:
	dQ = m.G1
	if dQ == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d0 = m.G1
	if d0 == 1 {
		I = v
		J = aQ
		K = l
		L = n
		N = w
		O = g
		P = 3
		goto b
	}
	i = bH
	goto Z
aZ:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 8
	dy = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(by)))
	dA = *(*int32)(unsafe.Add(a, uint32(by)+4))
	bz = dz
	bA = dA
	goto a0
ba:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aj
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = ai
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 8
	bH = 0
	goto m
a1:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bB = dH
	goto a2
a3:
	dJ = m.G0
	bC = dJ - 16
	m.G0 = bC
	dK = *(*int32)(unsafe.Add(a, _consts[59]))
	ah = dK
	ai = bC
	goto a4
a5:
	if ah == 0 {
		goto bb
	}
	dM = *(*int32)(unsafe.Add(a, _consts[60]))
	if dM == 0 {
		aS = ah
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bD
	aj = bD
	goto a6
bb:
	aS = 18709248
	goto l
a7:
	m.StepsLeft = b - 1
	dO = Fn8865(m, aj)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto ba
	}
	bF = dO
	goto a8
a9:
	m.G0 = ai + 16
	bH = aS
	goto m
aa:
	if i == 0 {
		goto n
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+72))))
	if d2 != 0 {
		goto n
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(i+73))))
	if bI == 0 {
		ar = bI
		as = i
		at = w
		au = g
		aT = c + 16
		goto i
	}
n:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bJ = 0
	x = bJ
	ak = base.B2i32(d3&1 == bJ)
	goto ab
ac:
	if ak != 0 {
		y = x
		ao = i
		ap = w
		aq = ak
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	d5 = base.B2i32(al == 0)
	if al == 0 {
		y = x
		ao = i
		ap = al
		aq = d5
		goto e
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(i)))
	G = d6
	am = al
	H = k + 28
	goto ad
ae:
	m.StepsLeft = b - 1
	d8 = Fn7464(m, am, G, H)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		I = v
		J = x
		K = G
		L = n
		N = am
		O = H
		P = 4
		goto b
	}
	an = d8
	goto af
ag:
	bK = base.B2i32(an == 0)
	if an == 0 {
		y = x
		ao = G
		ap = bK
		aq = H
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bL = eb
	bM = bK
	goto ah
ai:
	bN = y
	goto aj
ak:
	bO = c
	goto al
am:
	bP = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	if bP != 0 {
		f = v
		bf = ar
		c = bP
		l = as
		S = n
		o = at
		g = au
		goto z
	}
	goto an
ao:
	a0 = 0
	if Q|aC != 0 {
		r = a0
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(z)))
	if ef&31 != 3 {
		r = a0
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, _consts[54]))
	aw = aU
	bd = a0
	ax = eg
	ay = aW
	az = aX
	aA = aY
	aB = aZ
	aC = 1
	goto u
ap:
	m.G0 = k + 32
	m.StepsLeft = b
	return r
}
func Fn8610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bp, bq, br, bs, bt, c, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, ah, O, d, H, ai, aJ, aK, x, y, aj, j, bF, bG, bH int32
	var bI, bJ, bK, bL, k, bM, bN, P, Q, e, bO, aL, bP, bQ, l, bR int32
	var o, bS, aM, I, bT, g, R, bU, ak, aN, al, bV, am, bW, bX, bY int32
	var bZ, b0, aO, b1, b2, aP, aQ, b3, b4, b5, b6, b7, b8, b9, aR, ca int32
	var cb, aS, cc, S, T, cd, ce, aT, U, cf, aU, cg, ch, aV, an, ci int32
	var cj, ck, cl, cm, cn, co, aW, cp, cq, cr, aX, aY, cs, h, ct, cu int32
	var cv, cw, aZ, z, V, cx, ao, cy, W, J, K, cz, cA, cB, X, cC int32
	var a0, cD, a1, a2, Y, A, Z, aa, a3, cE, a4, ap, B, C, D, ab int32
	var cF, a5, E, F, cG, aq, a6, cH, cI, ar, as, ac, a7, a8, a9, ba int32
	var bb, at, bc, bd, be, au, bf, av, bg, bh, cJ, aw, ax, i, ad, cK int32
	var bi, cL, cM, cN, ae, cO, ay, az, cP, cQ, aA, cR, aB, aC, cS, cT int32
	var cU, bj, L, cV, af, cW, aD, N, cX, aE, bk, cY, cZ, aF, bl, c0 int32
	var c1, aG, bm, c2, c3, bn, ag, aH, aI, bo, c4, c5, G, c6, c7, c8 int32
	var p, q, r, s, t, u, v, w, c9, da, db, dc, dd, de, f, df int32
	var dg, dh int32
	var di int64
	n = 0
	bp = m.G1
	if bp == 2 {
		goto l
	}
	ah = l0
	O = l1
	d = l2
	H = l3
	ai = l4
	aJ = n
	aK = n
	x = n
	y = n
	aj = n
	j = n
m:
	bF = m.G1
	if bF == 2 {
		goto n
	}
	k = n
o:
	bM = m.G1
	if bM == 0 {
		goto p
	}
	Q = aJ
	e = aK
q:
	bO = m.G1
	aL = 0
	if base.B2i32(bO == aL)|base.B2i32(k == aL) != 0 {
		goto r
	}
	l = aj
s:
	bR = m.G1
	if bR == 0 {
		goto t
	}
	g = O
	R = Q
u:
	bU = m.G1
	if bU == 0 {
		goto v
	}
	al = R
w:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
	h = al
y:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	z = x
	V = y
A:
	cx = m.G1
	if cx == 0 {
		goto B
	}
	W = h
	J = V
	K = j
C:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	X = W
E:
	cC = m.G1
	if cC == 0 {
		goto F
	}
	a1 = X
	a2 = z
G:
	Y = a1
	A = a2
	Z = J
	aa = K
c:
	if A != 0 {
		goto H
	}
	a3 = g + 16
I:
	cE = m.G1
	if cE != 0 {
		goto J
	}
	a4 = a3
K:
	ap = Y
	B = A
	C = Z
	D = aa
	ab = a4
e:
	cF = m.G1
	if cF == 0 {
		goto L
	}
	E = ab
	F = ap
M:
	cG = m.G1
	if cG == 0 {
		goto N
	}
	i = E
	ad = d
O:
	cK = m.G1
	if ad != 0 {
		goto P
	}
	bi = 1
Q:
	if bi != 0 {
		goto R
	}
S:
	cN = m.G1
	if cN == 0 {
		goto T
	}
	ae = ad
U:
	cO = m.G1
	if cO == 0 {
		goto V
	}
	az = ae
W:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(k == 4) != 0 {
		goto X
	}
Y:
	aA = az
f:
	cR = m.G1
	if cR == 0 {
		goto Z
	}
	aB = i
	aC = aA
aa:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(k == 5) != 0 {
		goto ab
	}
ac:
	cU = m.G1
	if cU == 0 {
		goto ad
	}
	bj = aB
	L = aC
ae:
	cV = m.G1
	if cV == 0 {
		goto af
	}
ag:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(k == 6) != 0 {
		goto ah
	}
ai:
	c8 = m.G1
	if c8 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 44
	bt = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = bu
	O = bE
	d = bv
	H = bw
	ai = bx
	aJ = by
	aK = bz
	x = bA
	y = bB
	aj = bC
	j = bD
	goto m
a:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = w
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = v
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 44
	m.StepsLeft = b
	return 0
n:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	k = bL
	goto o
p:
	bN = m.G0
	P = bN - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 0
	Q = P + 8
	e = P
	goto q
r:
	m.StepsLeft = b - 1
	bP = Fn8570(m, O, d, Q)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		p = O
		q = d
		r = Q
		s = x
		t = y
		u = aj
		v = j
		w = 0
		goto a
	}
	l = bP
	goto s
t:
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o == 0 {
		I = o
		goto d
	}
	if o&3 != 0 {
		I = o
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if bS&31 != 28 {
		I = o
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aM
	I = aM
d:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	g = I
	R = base.B2i32(bT&1 == 0)
	goto u
v:
	if R == 0 {
		goto ak
	}
	aN = R
al:
	ap = aN
	B = x
	C = y
	D = j
	ab = g + 16
	goto e
am:
	al = ak
	goto w
ak:
	ak = *(*int32)(unsafe.Add(a, uint32(g+96)))
	if ak != 0 {
		goto am
	}
	aN = ak
	goto al
x:
	am = 0
	bW = m.G1
	if bW == 2 {
		goto an
	}
	aP = am
	aQ = am
ao:
	b3 = m.G1
	if b3 == 2 {
		goto ap
	}
	aR = am
aq:
	ca = m.G1
	if ca == 0 {
		goto ar
	}
	S = aP
	T = aQ
as:
	cd = m.G1
	if cd == 0 {
		goto at
	}
	U = S
au:
	cf = m.G1
	aU = 0
	if base.B2i32(cf == aU)|base.B2i32(aR == aU) != 0 {
		goto av
	}
	aV = U
aw:
	an = aV
g:
	ci = m.G1
	if ci == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aY = 1
	cs = m.G1
	if cs == aY {
		p = g
		q = d
		r = al
		s = x
		t = y
		u = l
		v = j
		w = aY
		goto a
	}
	h = aX
	goto y
an:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = b1
	aQ = b2
	goto ao
ay:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = U
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = T
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	aX = 0
	goto h
ap:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aR = b9
	goto aq
ar:
	cb = m.G0
	aS = cb - 16
	m.G0 = aS
	cc = *(*int32)(unsafe.Add(a, _consts[59]))
	S = cc
	T = aS
	goto as
at:
	if S == 0 {
		goto az
	}
	ce = *(*int32)(unsafe.Add(a, _consts[60]))
	if ce == 0 {
		an = S
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aT
	U = aT
	goto au
az:
	an = 18709248
	goto g
av:
	m.StepsLeft = b - 1
	cg = Fn8865(m, U)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto ay
	}
	aV = cg
	goto aw
ax:
	m.G0 = T + 16
	aX = an
	goto h
z:
	if h == 0 {
		goto i
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if cu != 0 {
		goto i
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if cv == 0 {
		ap = h
		B = x
		C = y
		D = j
		ab = g + 16
		goto e
	}
i:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	aZ = 0
	z = aZ
	V = base.B2i32(cw&1 == aZ)
	goto A
B:
	if V != 0 {
		Y = h
		A = z
		Z = V
		aa = j
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g+96)))
	if ao == 0 {
		Y = h
		A = z
		Z = ao
		aa = j
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	W = cy
	J = ao
	K = e + 12
	goto C
D:
	m.StepsLeft = b - 1
	cA = Fn7464(m, J, W, K)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		p = g
		q = d
		r = W
		s = z
		t = J
		u = l
		v = K
		w = 2
		goto a
	}
	X = cA
	goto E
F:
	a0 = base.B2i32(X == 0)
	if X == 0 {
		Y = a0
		A = z
		Z = J
		aa = K
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = a0
	a2 = cD
	goto G
H:
	a3 = A
	goto I
J:
	a4 = g
	goto K
L:
	a5 = *(*int32)(unsafe.Add(a, uint32(ab+32)))
	E = a5
	F = base.B2i32(a5 == 0)
	goto M
N:
	if F != 0 {
		aB = E
		aC = d
		goto aa
	}
	aq = 0
	a6 = E + 20
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	if cH&1 == aq {
		goto aA
	}
	ar = a6
aB:
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as <= 0 {
		aw = aq
		goto j
	}
	if 174 < uint32(d) {
		goto aC
	}
	ac = d
aD:
	a7 = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	a8 = 2
	a9 = a7 + as<<(uint(a8)%32)
	ba = 1
	bb = as - ba
	at = ac & bb
	bc = *(*int32)(unsafe.Add(a, uint32(a9+at<<(uint(a8)%32))))
	if ac != int32(uint32(bc)>>(uint(ba)%32)) {
		goto aE
	}
	bh = at
aF:
	cJ = *(*int32)(unsafe.Add(a, uint32(a7+bh<<2)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = cJ
	aw = 1
j:
	if aw == 0 {
		bj = E
		L = d
		goto ae
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(ax+16))) = H
	di = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(ax+8))) = di
	i = ax
	ad = H & 3
	goto O
aA:
	cI = *(*int32)(unsafe.Add(a, uint32(a6)))
	ar = cI
	goto aB
aC:
	ac = int32(uint32(d) >> 4)
	goto aD
aE:
	bd = at
	be = bc
	au = 1
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be&1 == 0 {
		aw = aq
		goto j
	}
	bf = 1
	av = (bd + au) & bb
	bg = *(*int32)(unsafe.Add(a, uint32(a9+av<<2)))
	if ac != int32(uint32(bg)>>(uint(bf)%32)) {
		bd = av
		be = bg
		au = au + bf
		goto aG
	}
	bh = av
	goto aF
P:
	bi = cK
	goto Q
R:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(k == 3) != 0 {
		goto aH
	}
aI:
	goto S
aH:
	m.StepsLeft = b - 1
	Fn4467(m, i, H)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		p = i
		q = ad
		r = F
		s = B
		t = C
		u = l
		v = D
		w = 3
		goto a
	}
	goto aI
T:
	*(*int32)(unsafe.Add(a, uint32(ai))) = i
	ae = base.B2i32(i == 0)
	goto U
V:
	if ae != 0 {
		aA = ae
		goto f
	}
	ay = i & 3
	if ay != 0 {
		aA = ay
		goto f
	}
	az = ay
	goto W
X:
	m.StepsLeft = b - 1
	Fn4467(m, ah, i)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		p = i
		q = az
		r = F
		s = B
		t = C
		u = l
		v = D
		w = 4
		goto a
	}
	goto Y
Z:
	m.G0 = e + 16
	m.StepsLeft = b
	return l
ab:
	m.StepsLeft = b - 1
	Fn4013(m, 16796306, 0)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		p = aB
		q = aC
		r = F
		s = B
		t = C
		u = l
		v = D
		w = 5
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	af = 0
	cW = m.G0
	aD = cW - 16
	if 174 < uint32(L) {
		goto aJ
	}
	N = L
aK:
	if N == 0 {
		G = af
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(cX) <= uint32(N) {
		G = af
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aE
	bk = aE + 20
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aE+16))))
	if cY&1 == 0 {
		goto aL
	}
	aF = bk
aM:
	bl = int32(uint32(N) >> 9)
	c0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(c0) <= uint32(bl) {
		ag = af
		goto k
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(c1+bl<<2)))
	if aG == 0 {
		ag = af
		goto k
	}
	bm = aG + 20
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aG+16))))
	if c2&1 != 0 {
		goto aN
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = c3
aO:
	ag = bn + N&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aD + 12
	aH = 0
	if ag == aH {
		G = aH
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if aI == 0 {
		G = aH
		goto b
	}
	bo = aI + 16
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1)))
	if c4&32 == 0 {
		G = bo
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	G = c5
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	goto ag
aJ:
	N = int32(uint32(L) >> 4)
	goto aK
aL:
	cZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	aF = cZ
	goto aM
aN:
	bn = bm
	goto aO
ah:
	m.StepsLeft = b - 1
	Fn4013(m, 16962562, e)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		p = bj
		q = L
		r = F
		s = B
		t = C
		u = l
		v = D
		w = 6
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, b0, b1, b2, b3, b4, d, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, am, r, C, an, aO, aP, aQ, aR, aS, aT, cf, cg, ch, ci, cj int32
	var ck, cl, s, cm, aU, aV, aW, f, cn, aX, c, aY, ao, t, ap, j int32
	var co, cp, D, cq, aq, ar, aZ, a0, as, k, cr, a1, at, cs, ct, cu int32
	var cv, cw, a2, cx, cy, a3, a4, cz, cA, cB, cC, cD, cE, cF, a5, cG int32
	var cH, a6, cI, E, F, cJ, cK, a7, G, cL, a8, cM, cN, a9, au, cO int32
	var cP, cQ, cR, cS, cT, cU, ba, cV, cW, cX, bb, cY, g, cZ, c0, c1 int32
	var c2, bc, l, H, c3, I, c4, c5, J, u, v, c6, c7, bd, c8, K int32
	var c9, be, da, bf, bg, L, n, N, O, db, bh, bi, bj, bk, av, P int32
	var aw, Q, dc, bl, ax, ay, R, bm, bn, bo, bp, bq, az, br, bs, aA int32
	var bt, bu, aB, bv, bw, dd, aC, w, aD, bx, by, bz, bA, de, bB, bC int32
	var bD, df, S, T, aE, x, dg, aF, aG, bE, bF, aH, o, dh, aI, di int32
	var dj, dk, dl, dm, bG, dn, do, bH, bI, dp, dq, dr, ds, dt, du, dv int32
	var bJ, dw, dx, bK, dy, U, V, dz, dA, bL, W, dB, bM, dC, dD, bN int32
	var aJ, dE, dF, dG, dH, dI, dJ, dK, bO, dL, dM, dN, bP, dO, h, dP int32
	var dQ, bQ, dR, bR, p, X, dS, Y, dT, dU, Z, y, z, dV, dW, dX int32
	var aa, dY, bS, dZ, bT, bU, ab, q, ac, ad, bV, d0, bW, ae, aK, aL int32
	var aM, af, d1, aN, bX, d2, bY, bZ, A, B, d3, ag, ah, ai, aj, ak int32
	var al, d4, d5, d6, d7, d8, d9, e, ea, eb, ec int32
	i = 0
	b0 = m.G1
	if b0 == 2 {
		goto n
	}
	am = l0
	r = l1
	C = l2
	an = l3
	aO = i
	aP = i
	aQ = i
	aR = i
	aS = i
	aT = i
o:
	cf = m.G1
	if cf == 2 {
		goto p
	}
	s = i
q:
	cm = m.G1
	if cm == 0 {
		goto r
	}
	aW = aO
	f = aR
s:
	cn = m.G1
	if cn|am == 0 {
		goto t
	}
	c = am
	aY = aW
	ao = aP
	t = aQ
	ap = aS
	j = aT
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co == 0 {
		goto v
	}
	D = aY
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	as = D
	k = ap
y:
	cr = m.G1
	a1 = 0
	if base.B2i32(cr == a1)|base.B2i32(s == a1) != 0 {
		goto z
	}
	g = as
A:
	cZ = m.G1
	if cZ == 0 {
		goto B
	}
	l = ao
	H = t
C:
	c3 = m.G1
	if c3 == 0 {
		goto D
	}
	J = g
	u = H
	v = k
E:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(s == 1) != 0 {
		goto F
	}
	K = J
G:
	c9 = m.G1
	if c9 == 0 {
		goto H
	}
	bf = K
	bg = l
I:
	L = bf
	n = bg
	N = u
	O = v
c:
	db = m.G1
	if db != 0 {
		goto J
	}
	bh = c + 16
	if n != 0 {
		goto K
	}
	bi = bh
L:
	bj = bh
	bk = bi
M:
	av = bj
	P = N
	aw = O
	Q = bk
e:
	dc = m.G1
	if dc == 0 {
		goto N
	}
	S = av
	T = Q
	aE = P
	x = aw
O:
	dg = m.G1
	if dg == 0 {
		goto P
	}
	aH = S
	o = aE
Q:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(s == 2) != 0 {
		goto R
	}
	h = aH
S:
	dP = m.G1
	if dP == 0 {
		goto T
	}
	p = T
	X = j
U:
	dS = m.G1
	if dS == 0 {
		goto V
	}
	Z = h
	y = o
	z = X
W:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(s == 3) != 0 {
		goto X
	}
	aa = Z
Y:
	dY = m.G1
	if dY == 0 {
		goto Z
	}
	bT = aa
	bU = p
aa:
	ab = bT
	q = bU
	ac = y
	ad = z
d:
	if q != 0 {
		goto ab
	}
	bV = c + 16
ac:
	d0 = m.G1
	if d0 != 0 {
		goto ad
	}
	bW = bV
ae:
	ae = ab
	aK = q
	aL = ac
	aM = ad
	af = bW
f:
	d1 = m.G1
	if d1 == 0 {
		goto af
	}
	bX = af
ag:
	d2 = m.G1
	if d2 == 0 {
		goto ah
	}
	bY = bX
	bZ = ae
ai:
	A = bY
	B = bZ
a:
	d3 = m.G1
	if d3 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 40
	b4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = b5
	r = ce
	C = b6
	an = b7
	aO = b8
	aP = b9
	aQ = ca
	aR = cb
	aS = cc
	aT = cd
	goto o
b:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = al
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ak
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 40
	m.StepsLeft = b
	return 0
p:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	s = cl
	goto q
r:
	aU = m.G0
	aV = aU - 16
	m.G0 = aV
	aW = aU
	f = aV
	goto s
t:
	aX = 0
	A = aX
	B = aX
	goto a
v:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	D = base.B2i32(cp&1 == 0)
	goto w
x:
	if D == 0 {
		goto ak
	}
	aZ = D
	a0 = ap
al:
	av = aZ
	P = t
	aw = a0
	Q = c + 16
	goto e
am:
	as = ar
	k = aq
	goto y
ak:
	aq = c + 96
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar != 0 {
		goto am
	}
	aZ = ar
	a0 = aq
	goto al
z:
	at = 0
	cs = m.G1
	if cs == 2 {
		goto an
	}
	a3 = at
	a4 = at
ao:
	cz = m.G1
	if cz == 2 {
		goto ap
	}
	a5 = at
aq:
	cG = m.G1
	if cG == 0 {
		goto ar
	}
	E = a3
	F = a4
as:
	cJ = m.G1
	if cJ == 0 {
		goto at
	}
	G = E
au:
	cL = m.G1
	a8 = 0
	if base.B2i32(cL == a8)|base.B2i32(a5 == a8) != 0 {
		goto av
	}
	a9 = G
aw:
	au = a9
g:
	cO = m.G1
	if cO == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cY = m.G1
	if cY == 1 {
		ag = as
		ah = ao
		ai = t
		aj = k
		ak = j
		al = 0
		goto b
	}
	g = bb
	goto A
an:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(a2)))
	cy = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = cx
	a4 = cy
	goto ao
ay:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = G
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = F
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	bb = 0
	goto h
ap:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	a5 = cF
	goto aq
ar:
	cH = m.G0
	a6 = cH - 16
	m.G0 = a6
	cI = *(*int32)(unsafe.Add(a, _consts[59]))
	E = cI
	F = a6
	goto as
at:
	if E == 0 {
		goto az
	}
	cK = *(*int32)(unsafe.Add(a, _consts[60]))
	if cK == 0 {
		au = E
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a7
	G = a7
	goto au
az:
	au = 18709248
	goto g
av:
	m.StepsLeft = b - 1
	cM = Fn8865(m, G)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto ay
	}
	a9 = cM
	goto aw
ax:
	m.G0 = F + 16
	bb = au
	goto h
B:
	if g == 0 {
		goto i
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if c0 != 0 {
		goto i
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if c1 == 0 {
		av = g
		P = t
		aw = k
		Q = c + 16
		goto e
	}
i:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bc = 0
	l = bc
	H = base.B2i32(c2&1 == bc)
	goto C
D:
	if H != 0 {
		L = g
		n = l
		N = H
		O = k
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	c4 = base.B2i32(I == 0)
	if I == 0 {
		L = g
		n = l
		N = c4
		O = I
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g)))
	J = c5
	u = f + 8
	v = I
	goto E
F:
	m.StepsLeft = b - 1
	c7 = Fn7464(m, v, J, u)
	a = m.M
	b = m.StepsLeft
	bd = 1
	c8 = m.G1
	if c8 == bd {
		ag = J
		ah = l
		ai = u
		aj = v
		ak = j
		al = bd
		goto b
	}
	K = c7
	goto G
H:
	be = base.B2i32(K == 0)
	if K == 0 {
		L = be
		n = l
		N = u
		O = v
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bf = be
	bg = da
	goto I
J:
	bj = L
	bk = n
	goto M
K:
	bi = n
	goto L
N:
	bl = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	ax = 0
	ay = *(*int32)(unsafe.Add(a, uint32(bl)))
	if ay <= ax {
		aC = ax
		goto j
	}
	if 174 < uint32(r) {
		goto aA
	}
	R = r
aB:
	bm = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	bn = 2
	bo = bm + ay<<(uint(bn)%32)
	bp = 1
	bq = ay - bp
	az = R & bq
	br = *(*int32)(unsafe.Add(a, uint32(bo+az<<(uint(bn)%32))))
	if R != int32(uint32(br)>>(uint(bp)%32)) {
		goto aC
	}
	bw = az
aD:
	dd = *(*int32)(unsafe.Add(a, uint32(bm+bw<<2)))
	*(*int32)(unsafe.Add(a, uint32(f+4))) = dd
	aC = 1
j:
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aC != 0 {
		goto aE
	}
	aD = 0
aF:
	bx = 0
	by = base.B2i32(aD == bx)
	if by == bx {
		goto aG
	}
	bC = by
	bD = P
aH:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	S = base.B2i32(df&1 == 0)
	T = bC
	aE = bD
	x = aD
	goto O
aA:
	R = int32(uint32(r) >> 4)
	goto aB
aC:
	bs = az
	aA = 1
	bt = br
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bt&1 == 0 {
		aC = ax
		goto j
	}
	bu = 1
	aB = (bs + aA) & bq
	bv = *(*int32)(unsafe.Add(a, uint32(bo+aB<<2)))
	if R != int32(uint32(bv)>>(uint(bu)%32)) {
		bs = aB
		aA = aA + bu
		bt = bv
		goto aI
	}
	bw = aB
	goto aD
aE:
	aD = w
	goto aF
aG:
	if an == 0 {
		A = c
		B = w
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w+8)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	de = base.B2i32(bA&15 != 11)
	if bA&15 != 11 {
		A = c
		B = w
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	if bB != 0 {
		A = c
		B = w
		goto a
	}
	bC = bB
	bD = de
	goto aH
P:
	if S == 0 {
		goto aJ
	}
	bE = S
	bF = aE
aK:
	ae = bE
	aK = T
	aL = bF
	aM = j
	af = c + 16
	goto f
aL:
	aH = aG
	o = aF
	goto Q
aJ:
	aF = c + 96
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG != 0 {
		goto aL
	}
	bE = aG
	bF = aF
	goto aK
R:
	aI = 0
	di = m.G1
	if di == 2 {
		goto aM
	}
	bH = aI
	bI = aI
aN:
	dp = m.G1
	if dp == 2 {
		goto aO
	}
	bJ = aI
aP:
	dw = m.G1
	if dw == 0 {
		goto aQ
	}
	U = bH
	V = bI
aR:
	dz = m.G1
	if dz == 0 {
		goto aS
	}
	W = U
aT:
	dB = m.G1
	bM = 0
	if base.B2i32(dB == bM)|base.B2i32(bJ == bM) != 0 {
		goto aU
	}
	bN = W
aV:
	aJ = bN
k:
	dE = m.G1
	if dE == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dO = m.G1
	if dO == 1 {
		ag = aH
		ah = T
		ai = o
		aj = x
		ak = j
		al = 2
		goto b
	}
	h = bP
	goto S
aM:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 8
	dm = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(bG)))
	do = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	bH = dn
	bI = do
	goto aN
aX:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = W
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = V
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 8
	bP = 0
	goto l
aO:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bJ = dv
	goto aP
aQ:
	dx = m.G0
	bK = dx - 16
	m.G0 = bK
	dy = *(*int32)(unsafe.Add(a, _consts[59]))
	U = dy
	V = bK
	goto aR
aS:
	if U == 0 {
		goto aY
	}
	dA = *(*int32)(unsafe.Add(a, _consts[60]))
	if dA == 0 {
		aJ = U
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bL
	W = bL
	goto aT
aY:
	aJ = 18709248
	goto k
aU:
	m.StepsLeft = b - 1
	dC = Fn8865(m, W)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto aX
	}
	bN = dC
	goto aV
aW:
	m.G0 = V + 16
	bP = aJ
	goto l
T:
	if h == 0 {
		goto m
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if dQ != 0 {
		goto m
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if bQ == 0 {
		ae = h
		aK = bQ
		aL = o
		aM = j
		af = c + 16
		goto f
	}
m:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bR = 0
	p = bR
	X = base.B2i32(dR&1 == bR)
	goto U
V:
	if X != 0 {
		ab = h
		q = p
		ac = o
		ad = X
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	dT = base.B2i32(Y == 0)
	if Y == 0 {
		ab = h
		q = p
		ac = Y
		ad = dT
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = dU
	y = Y
	z = f + 12
	goto W
X:
	m.StepsLeft = b - 1
	dW = Fn7464(m, y, Z, z)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		ag = Z
		ah = p
		ai = y
		aj = x
		ak = z
		al = 3
		goto b
	}
	aa = dW
	goto Y
Z:
	bS = base.B2i32(aa == 0)
	if aa == 0 {
		ab = bS
		q = p
		ac = y
		ad = z
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bT = bS
	bU = dZ
	goto aa
ab:
	bV = q
	goto ac
ad:
	bW = c
	goto ae
af:
	aN = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if aN != 0 {
		c = aN
		aY = ae
		ao = aK
		t = aL
		ap = x
		j = aM
		goto u
	}
	bX = aN
	goto ag
ah:
	bY = 0
	bZ = x
	goto ai
aj:
	if C != 0 {
		goto aZ
	}
a0:
	m.G0 = f + 16
	m.StepsLeft = b
	return B
aZ:
	*(*int32)(unsafe.Add(a, uint32(C))) = A
	goto a0
}
func Fn9471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bU, bV, bW, bX, bY, h, bZ, b0, b1, b2, b3, b4, b5, b6, d int32
	var c, n, aI, aJ, aK, aL, aM, b7, b8, b9, ca, cb, cc, cd, o, ce int32
	var ae, g, cf, aN, cg, aO, e, q, P, i, ch, aP, ci, E, af, cj int32
	var aQ, ck, cl, ag, cm, F, aR, cn, aS, aT, r, aU, co, aV, cp, ah int32
	var ai, cq, cr, cs, ct, cu, cv, cw, cx, aW, cy, aX, aY, cz, cA, aZ int32
	var cB, cC, a0, cD, cE, a1, a2, cF, cG, cH, aj, cI, a3, cJ, cK, cL int32
	var cM, cN, cO, cP, G, a4, cQ, a5, ak, s, cR, al, a6, am, cS, a7 int32
	var a8, a9, Q, cT, cU, cV, H, I, cW, cX, cY, R, cZ, j, an, S int32
	var T, c0, c1, U, c2, ao, c3, c4, c5, c6, c7, ba, c8, c9, ap, V int32
	var da, db, dc, dd, de, df, dg, bb, dh, bc, di, bd, be, bf, aq, ar int32
	var bg, bh, as, bi, W, bj, bk, bl, dj, bm, dk, dl, J, dm, bn, dn int32
	var do, bo, bp, dp, dq, dr, ds, dt, du, bq, dv, dw, dx, X, dy, at int32
	var dz, br, bs, bt, au, av, dA, bu, bv, aw, ax, ay, dB, Y, Z, bw int32
	var f, bx, t, dC, dD, dE, u, aa, dF, by, dG, ab, ac, dH, dI, dJ int32
	var az, dK, K, bz, aA, dL, bA, bB, L, bC, bD, dM, bE, dN, bF, bG int32
	var aB, k, dO, dP, dQ, dR, dS, dT, dU, dV, bH, dW, bI, bJ, dX, dY int32
	var bK, dZ, d0, bL, d1, d2, bM, bN, d3, d4, d5, aC, d6, bO, d7, d8 int32
	var d9, ea, eb, ec, ed, N, ee, bP, aD, O, ef, bQ, aE, eg, aF, ad int32
	var eh, bR, bS, aG, aH, ei, bT, v, ej, w, x, y, z, A, B, C int32
	var D, ek, el, em, en, eo, ep, l, eq, er, es int32
	p = 0
	bU = m.G1
	if bU == 2 {
		goto o
	}
	d = l0
	c = l1
	n = l2
	aI = p
	aJ = p
	aK = p
	aL = p
	aM = p
p:
	b7 = m.G1
	if b7 == 2 {
		goto q
	}
	o = p
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	ae = aI
	g = aL
t:
	cf = m.G1
	if cf == 0 {
		goto u
	}
	e = ae
	q = aJ
	P = aK
	i = aM
v:
	ch = m.G1
	if ch == 0 {
		goto w
	}
	E = q
	af = P
x:
	cj = m.G1
	aQ = 0
	if base.B2i32(cj == aQ)|base.B2i32(o == aQ) != 0 {
		goto y
	}
	ag = af
z:
	cm = m.G1
	if cm == 0 {
		ak = E
		s = ag
		goto h
	}
	F = E
	aR = ag
A:
	cn = m.G1
	if cn == 0 {
		goto B
	}
	aT = aR
C:
	r = F
	aU = aT
D:
	co = m.G1
	if co == 0 {
		goto E
	}
	ah = r
	ai = aU
F:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(o == 1) != 0 {
		goto G
	}
	a5 = ai
H:
	ak = ah
	s = a5
h:
	cR = m.G1
	if cR == 0 {
		goto I
	}
	a6 = ak
	am = s
J:
	cS = m.G1
	if cS == 0 {
		goto K
	}
	a8 = a6
L:
	a9 = a8
	Q = am
M:
	cT = m.G1
	if cT == 0 {
		goto N
	}
	H = a9
	I = i
O:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(o == 2) != 0 {
		goto P
	}
	R = e
Q:
	cZ = m.G1
	if cZ == 0 {
		goto R
	}
	j = R
	an = H
	S = Q
	T = I
i:
	c0 = m.G1
	if c0 == 0 {
		goto S
	}
	U = an
T:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(o == 3) != 0 {
		goto U
	}
	at = j
V:
	dz = m.G1
	if at != 0 {
		goto W
	}
	br = 1
X:
	if br == 0 {
		v = g
		goto b
	}
	bs = at
	bt = U
	au = S
	av = T
Y:
	dA = m.G1
	if dA == 0 {
		goto Z
	}
	aw = c
	ax = bs
	ay = g
aa:
	dB = m.G1
	if dB == 0 {
		goto ab
	}
	Y = ax
	Z = bt
ac:
	bw = d
	f = aw
	bx = au
	t = ay
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = m.G1
	if dC == 0 {
		goto ae
	}
	u = bw
	aa = bx
af:
	dF = m.G1
	if dF == 0 {
		goto ag
	}
	ab = u
	ac = aa
ah:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(o == 4) != 0 {
		goto ai
	}
	az = t
aj:
	dK = m.G1
	if dK == 0 {
		aD = ac
		O = az
		goto j
	}
	K = ab
	bz = ac
	aA = az
ak:
	dL = m.G1
	if dL == 0 {
		goto al
	}
	bB = bz
am:
	L = K
	bC = bB
	bD = aA
an:
	dM = m.G1
	if dM == 0 {
		goto ao
	}
	bG = L
	aB = bC
	k = bD
ap:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(o == 5) != 0 {
		goto aq
	}
	bP = k
ar:
	aD = aB
	O = bP
j:
	ef = m.G1
	if ef|O == 0 {
		aG = f
		aH = O
		goto k
	}
	bQ = aD
	aE = O
as:
	eg = m.G1
	if eg == 0 {
		goto at
	}
	bR = f
	bS = aE
au:
	aG = bR
	aH = bS
k:
	ei = m.G1
	if ei != 0 {
		goto av
	}
	bT = base.B2i32(aG == n)
aw:
	v = bT
b:
	ej = m.G1
	if ej == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 32
	bY = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = bZ
	c = b6
	n = b0
	aI = b2
	aJ = b1
	aK = b3
	aL = b4
	aM = b5
	goto p
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = D
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = C
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 32
	m.StepsLeft = b
	return 0
q:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	o = cd
	goto r
s:
	ae = base.B2i32(c == n)
	g = 0
	goto t
u:
	if ae != 0 {
		v = g
		goto b
	}
	aN = n - c
	if aN <= 0 {
		v = g
		goto b
	}
	cg = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+486))))
	e = aN
	q = cg
	P = base.B2i32(aO != 1)
	i = aO
	goto v
w:
	if P != 0 {
		F = q
		aR = P
		goto A
	}
	aP = base.B2i32(0 <= q)
	if 0 <= q {
		r = q
		aU = aP
		goto D
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d+336)))
	E = ci
	af = aP
	goto x
y:
	m.StepsLeft = b - 1
	ck = Fn9237(m, E, c, e)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		w = d
		x = c
		y = e
		z = E
		A = af
		B = g
		C = i
		D = 0
		goto a
	}
	ag = ck
	goto z
B:
	aS = base.B2i32(F < 0)
	if F < 0 {
		ah = F
		ai = aS
		goto F
	}
	aT = aS
	goto C
E:
	aV = 1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[102]))))
	if cp&aV != 0 {
		a6 = r
		am = aV
		goto J
	}
	ak = r
	s = base.B2i32(r == 95)
	goto h
G:
	cr = m.G1
	if cr == 2 {
		goto ay
	}
	aW = 0
az:
	cy = m.G1
	aX = 0
	if base.B2i32(cy == aX)&base.B2i32(aX <= e) != 0 {
		goto aA
	}
	cI = m.G1
	a3 = 0
	if base.B2i32(cI == a3)|base.B2i32(aW == a3) != 0 {
		goto aB
	}
aC:
	cK = m.G1
	if cK == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = 1
	cQ = m.G1
	if cQ == a4 {
		w = d
		x = c
		y = e
		z = ah
		A = ai
		B = g
		C = i
		D = a4
		goto a
	}
	a5 = G
	goto H
aE:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	G = 0
	goto c
ay:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aW = cx
	goto az
aA:
	aY = 0
	if e == aY {
		aj = aY
		goto l
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[103]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[104]))))
	if aZ == 0 {
		goto aF
	}
	if e == 1 {
		goto f
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[103]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(cC+aZ<<4)+uint32(_consts[104]))))
	if a0 == 0 {
		goto aG
	}
	if e == 2 {
		goto f
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[103]))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(cE+a0<<4)+uint32(_consts[104]))))
	if a1 == 0 {
		goto aH
	}
	if e == 3 {
		goto f
	}
	a2 = 4
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[103]))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG+a1<<(uint(a2)%32))+uint32(_consts[104]))))
	if cH == 0 {
		aj = a2
		goto l
	}
f:
	aj = 0
l:
	G = aj
	goto c
aF:
	G = 1
	goto c
aG:
	G = 2
	goto c
aH:
	G = 3
	goto c
aB:
	m.StepsLeft = b - 1
	Fn9753(m, 16951989, 16908904, 365, 16856397)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aE
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if s == 0 {
		v = g
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d+486))))
	if al != 0 {
		a9 = al
		Q = s
		goto M
	}
	j = e
	an = al
	S = s
	T = i
	goto i
K:
	a7 = base.B2i32(i == 0)
	if i == 0 {
		j = e
		an = a7
		S = am
		T = i
		goto i
	}
	a8 = a7
	goto L
N:
	cU = *(*int32)(unsafe.Add(a, uint32(d+472)))
	cV = *(*int32)(unsafe.Add(a, uint32(d+336)))
	H = cV
	I = cU
	goto O
P:
	m.StepsLeft = b - 1
	cX = Fn9240(m, H, c, e, I)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		w = d
		x = c
		y = e
		z = H
		A = Q
		B = g
		C = I
		D = 2
		goto a
	}
	R = cX
	goto Q
R:
	if R != 0 {
		v = g
		goto b
	}
	bs = R
	bt = H
	au = Q
	av = I
	goto Y
S:
	c1 = *(*int32)(unsafe.Add(a, uint32(d+472)))
	U = c1
	goto T
U:
	ao = 0
	c3 = m.G1
	if c3 == 2 {
		goto aI
	}
	ap = U
	V = ao
aJ:
	da = m.G1
	if da == 2 {
		goto aK
	}
	bb = ao
aL:
	dh = m.G1
	if dh != 0 {
		goto aM
	}
	bc = base.B2i32(j == 0)
aN:
	di = m.G1
	if di == 0 {
		goto aO
	}
aP:
	dj = m.G1
	bm = 0
	if base.B2i32(dj == bm)|base.B2i32(bb == bm) != 0 {
		goto aQ
	}
aR:
	dl = m.G1
	if dl == 0 {
		goto aS
	}
	J = V
m:
	dm = m.G1
	if dm == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dy = m.G1
	if dy == 1 {
		w = d
		x = c
		y = j
		z = U
		A = S
		B = g
		C = T
		D = 3
		goto a
	}
	at = X
	goto V
aI:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 8
	c7 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	ap = c8
	V = c9
	goto aJ
aU:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ap
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = V
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 8
	X = 0
	goto e
aK:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	bb = dg
	goto aL
aM:
	bc = ao
	goto aN
aO:
	if bc == 0 {
		goto aV
	}
aW:
	X = 0
	goto e
aV:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= bd {
		goto aX
	}
	if j < 0 {
		goto aP
	}
	be = 4
	if uint32(be) <= uint32(j) {
		goto aY
	}
	bf = j
aZ:
	aq = c
	ar = 0
	bg = V
	bh = bf
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[103]))))
	if ar != 0 {
		goto a1
	}
	W = as & int32(base.Ui32(int32(255))>>(uint(bi)%32))
a2:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+ar<<4)+uint32(_consts[104]))))
	if bj == 0 {
		goto a3
	}
	bk = 1
	bl = bh - bk
	if bl != 0 {
		aq = aq + bk
		ar = bj
		bg = W
		bh = bl
		goto a0
	}
	J = 0
	goto m
aX:
	X = base.B2i32(uint32((bd-65)&255) < 26)
	goto e
aY:
	bf = be
	goto aZ
a3:
	if uint32(W) <= 130047 {
		J = W
		goto m
	}
	goto aW
a1:
	W = as&63 | bg<<6
	goto a2
aQ:
	m.StepsLeft = b - 1
	Fn9753(m, 16951989, 16908904, 335, 16789062)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aU
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bn = 3
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>8))+uint32(_consts[105]))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(bn)%32))&31|dn<<5)+uint32(_consts[106]))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(J&7|do<<(uint(bn)%32))+uint32(_consts[107]))))
	bp = 4
	X = base.B2i32(uint32(int32(uint32(bo&240)>>(uint(bp)%32))) <= uint32(ap)) & int32(uint32(bo&bp)>>2)
	goto e
W:
	br = dz
	goto X
Z:
	bu = c + au
	bv = n - bu
	aw = bu
	ax = base.B2i32(bv <= 0)
	ay = bv
	goto aa
ab:
	if ax != 0 {
		aG = aw
		aH = ay
		goto k
	}
	Y = d + 336
	Z = d + 486
	goto ac
ae:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	dE = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	u = dE
	aa = base.B2i32(dD != 1)
	goto af
ag:
	if aa != 0 {
		K = u
		bz = aa
		aA = t
		goto ak
	}
	by = base.B2i32(0 <= u)
	if 0 <= u {
		L = u
		bC = by
		bD = t
		goto an
	}
	dG = *(*int32)(unsafe.Add(a, uint32(Y)))
	ab = dG
	ac = by
	goto ah
ai:
	m.StepsLeft = b - 1
	dI = Fn9237(m, ab, f, t)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		w = ab
		x = f
		y = Y
		z = Z
		A = ac
		B = t
		C = av
		D = 4
		goto a
	}
	az = dI
	goto aj
al:
	bA = base.B2i32(K < 0)
	if K < 0 {
		bG = K
		aB = bA
		k = aA
		goto ap
	}
	bB = bA
	goto am
ao:
	bE = base.B2i32(L == 95)
	if L == 95 {
		bQ = bE
		aE = 1
		goto as
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[102]))))
	bF = 1
	aD = bE
	O = int32(uint32(dN)>>(uint(bF)%32)) & bF
	goto j
aq:
	dP = m.G1
	if dP == 2 {
		goto a4
	}
	bH = 0
a5:
	dW = m.G1
	bI = 0
	if base.B2i32(dW == bI)&base.B2i32(bI <= k) != 0 {
		goto a6
	}
	d6 = m.G1
	bO = 0
	if base.B2i32(d6 == bO)|base.B2i32(bH == bO) != 0 {
		goto a7
	}
a8:
	d8 = m.G1
	if d8 == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ee = m.G1
	if ee == 1 {
		w = bG
		x = f
		y = Y
		z = Z
		A = aB
		B = k
		C = av
		D = 5
		goto a
	}
	bP = N
	goto ar
ba:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	N = 0
	goto d
a4:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bH = dV
	goto a5
a6:
	bJ = 0
	if k == bJ {
		aC = bJ
		goto n
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+uint32(_consts[103]))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+uint32(_consts[104]))))
	if bK == 0 {
		goto bb
	}
	if k == 1 {
		goto g
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[103]))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d0+bK<<4)+uint32(_consts[104]))))
	if bL == 0 {
		goto bc
	}
	if k == 2 {
		goto g
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[103]))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d2+bL<<4)+uint32(_consts[104]))))
	if bM == 0 {
		goto bd
	}
	if k == 3 {
		goto g
	}
	bN = 4
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+uint32(_consts[103]))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+bM<<(uint(bN)%32))+uint32(_consts[104]))))
	if d5 == 0 {
		aC = bN
		goto n
	}
g:
	aC = 0
n:
	N = aC
	goto d
bb:
	N = 1
	goto d
bc:
	N = 2
	goto d
bd:
	N = 3
	goto d
a7:
	m.StepsLeft = b - 1
	Fn9753(m, 16951989, 16908904, 365, 16856397)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto ba
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aF = f + aE
	ad = n - aF
	eh = base.B2i32(0 < ad)
	if 0 < ad {
		bw = eh
		f = aF
		bx = bQ
		t = ad
		goto ad
	}
	bR = aF
	bS = ad
	goto au
av:
	bT = aH
	goto aw
ax:
	m.StepsLeft = b
	return v
}
func Fn9521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, aN, aO, aP, aQ, aR, e, aS, aT, aU, aV, aW, aX, aY, aZ, b int32
	var q, h, r, y, af, ag, ah, a0, a1, a2, a3, a4, a5, a6, f, a7 int32
	var a8, ai, a9, aj, ak, ba, z, d, X, bb, al, bc, am, bd, be, bf int32
	var an, ao, bg, ap, A, p, s, t, bh, bi, aq, bj, B, bk, ar, bl int32
	var bm, bn, bo, bp, C, u, D, E, F, bq, as, br, bs, bt, bu, bv int32
	var at, bw, bx, G, H, by, bz, bA, bB, bC, bD, bE, au, bF, bG, av int32
	var aw, bH, ax, bI, bJ, bK, ay, bL, az, bM, bN, bO, bP, bQ, bR, aA int32
	var bS, bT, bU, bV, bW, I, J, K, L, N, bX, bY, Y, Z, O, P int32
	var Q, bZ, aB, R, v, b0, aC, b1, b2, b3, b4, b5, b6, b7, w, S int32
	var T, U, b8, aD, b9, ca, cb, cc, cd, aE, ce, cf, V, W, cg, ch int32
	var ci, cj, ck, cl, cm, aF, cn, co, aG, aH, cp, aI, cq, cr, cs, aJ int32
	var ct, aK, cu, cv, cw, cx, cy, cz, aL, cA, cB, cC, cD, cE, aa, ab int32
	var ac, ad, ae, cF, cG, cH, cI, cJ, cK, aM, cL, i, j, k, l, n int32
	var o, cM, cN, cO, cP, cQ, cR, g, cS, cT, cU int32
	var cV, cW int64
	x = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	b = l0
	q = l1
	h = l2
	r = l3
	y = l4
	af = x
	ag = x
	ah = x
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	f = x
i:
	a7 = m.G1
	if a7 == 0 {
		goto j
	}
	z = af
	d = ag
	X = ah
k:
	bb = m.G1
	if z != 0 {
		goto l
	}
	al = 1
m:
	if al != 0 {
		goto n
	}
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	A = r
	p = y
	s = z
	t = X
q:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	B = A
s:
	bk = m.G1
	if bk == 0 {
		goto t
	}
	C = h
	u = B
	D = p
	E = s
	F = t
u:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
w:
	bW = m.G1
	if bW == 0 {
		goto x
	}
	I = C
	J = u
	K = D
	L = E
	N = F
y:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	Y = I
	Z = J
	O = K
	P = L
	Q = N
c:
	bZ = m.G1
	if bZ == 0 {
		goto B
	}
	R = Y
	v = Z
C:
	b0 = m.G1
	if R != 0 {
		goto D
	}
	aC = 1
E:
	if aC != 0 {
		goto F
	}
G:
	b4 = m.G1
	if b4 == 0 {
		goto H
	}
	w = R
	S = O
	T = P
	U = Q
I:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
K:
	cE = m.G1
	if cE == 0 {
		goto L
	}
	aa = w
	ab = v
	ac = S
	ad = T
	ae = U
M:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 6) != 0 {
		goto N
	}
O:
	cH = m.G1
	if cH == 0 {
		goto P
	}
b:
	cJ = m.G1
	if cJ == 0 {
		goto Q
	}
R:
	m.StepsLeft = c
	return
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = aS
	q = aZ
	h = aT
	r = aU
	y = aV
	af = aW
	ag = aX
	ah = aY
	goto g
a:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = o
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = n
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 32
	m.StepsLeft = c
	return
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	f = a6
	goto i
j:
	a8 = m.G0
	ai = a8 - 32
	m.G0 = ai
	a9 = *(*int32)(unsafe.Add(a, uint32(b+192)))
	aj = *(*int32)(unsafe.Add(a, uint32(b+188)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+172)))
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(a9-aj)<<32 | base.I64_extend_i32_u(aj-ak)
	ba = *(*int32)(unsafe.Add(a, uint32(b+196)))
	z = base.B2i32(ba != 17)
	d = ai
	X = ak
	goto k
l:
	al = bb
	goto m
n:
	bc = m.G1
	am = 0
	if base.B2i32(bc == am)|base.B2i32(f == am) != 0 {
		goto S
	}
T:
	be = m.G1
	if be == 0 {
		goto b
	}
	goto o
S:
	m.StepsLeft = c - 1
	Fn9371(m, b)
	a = m.M
	c = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		i = h
		j = r
		k = y
		l = z
		n = X
		o = 0
		goto a
	}
	goto T
p:
	an = r & 59
	ao = *(*int32)(unsafe.Add(a, uint32(b+472)))
	bg = base.B2i32(uint32(ao) < 2)
	if uint32(ao) < 2 {
		goto U
	}
	ap = r | 4
V:
	A = ap
	p = (y + 1) & 65535
	s = an
	t = bg
	goto q
U:
	ap = an
	goto V
r:
	m.StepsLeft = c - 1
	bi = Fn9437(m, b, q, h, 17, A, p)
	a = m.M
	c = m.StepsLeft
	aq = 1
	bj = m.G1
	if bj == aq {
		i = h
		j = A
		k = p
		l = s
		n = t
		o = aq
		goto a
	}
	B = bi
	goto s
t:
	if h != 0 {
		Y = h
		Z = B
		O = p
		P = s
		Q = t
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+184)))
	bl = base.B2i32(ar != 3)
	if ar != 3 {
		Y = bl
		Z = B
		O = p
		P = s
		Q = t
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+192)))
	bn = *(*int32)(unsafe.Add(a, uint32(b+188)))
	bo = *(*int32)(unsafe.Add(a, uint32(b+196)))
	bp = *(*int32)(unsafe.Add(a, uint32(b+172)))
	C = bp
	u = bn
	D = d + 24
	E = bm
	F = bo
	goto u
v:
	as = 0
	br = m.G1
	if br == 2 {
		goto W
	}
	G = D
	H = F
X:
	by = m.G1
	if by == 2 {
		goto Y
	}
	au = as
Z:
	bF = m.G1
	bG = m.G1
	if bG != 0 {
		goto aa
	}
	av = base.B2i32(4294967125 < uint32(H-171))
ab:
	if av != 0 {
		goto ac
	}
	aw = 1
ad:
	if aw != 0 {
		goto ae
	}
af:
	bK = m.G1
	if bK == 0 {
		goto ag
	}
d:
	bV = m.G1
	if bV == 1 {
		i = C
		j = u
		k = D
		l = E
		n = F
		o = 2
		goto a
	}
	goto w
W:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 8
	bv = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(at)))
	bx = *(*int32)(unsafe.Add(a, uint32(at)+4))
	G = bw
	H = bx
	goto X
ah:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = G
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = H
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 8
	goto d
Y:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	au = bE
	goto Z
aa:
	av = as
	goto ab
ac:
	aw = bF
	goto ad
ae:
	bH = m.G1
	ax = 0
	if base.B2i32(bH == ax)|base.B2i32(au == ax) != 0 {
		goto ai
	}
aj:
	bJ = m.G1
	if bJ == 0 {
		goto ak
	}
	goto af
ai:
	m.StepsLeft = c - 1
	Fn9753(m, 16983047, 16908607, 723, 16859501)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto ah
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ay = H << 1
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+uint32(_consts[108]))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+uint32(_consts[109]))))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bL - az
	*(*int32)(unsafe.Add(a, uint32(G))) = az + 18107472
	goto d
x:
	cV = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cV
	I = u - C
	J = E - u
	K = b + 4
	L = d + 16
	N = b + 276
	goto y
z:
	m.StepsLeft = c - 1
	Fn9231(m, K, N, I, J, 90, L)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		i = I
		j = J
		k = K
		l = L
		n = N
		o = 3
		goto a
	}
	goto A
B:
	aB = *(*int32)(unsafe.Add(a, uint32(b+196)))
	R = base.B2i32(aB != 17)
	v = aB
	goto C
D:
	aC = b0
	goto E
F:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(f == 4) != 0 {
		goto al
	}
am:
	b3 = m.G1
	if b3 == 0 {
		goto b
	}
	goto G
al:
	m.StepsLeft = c - 1
	Fn9371(m, b)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		i = R
		j = v
		k = O
		l = P
		n = Q
		o = 4
		goto a
	}
	goto am
H:
	b5 = *(*int32)(unsafe.Add(a, uint32(b+172)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b+204)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b+200)))
	w = b7
	S = b6
	T = b5
	U = d + 24
	goto I
J:
	aD = 0
	b9 = m.G1
	if b9 == 2 {
		goto an
	}
	V = U
	W = v
ao:
	cg = m.G1
	if cg == 2 {
		goto ap
	}
	aF = aD
aq:
	cn = m.G1
	co = m.G1
	if co != 0 {
		goto ar
	}
	aG = base.B2i32(4294967125 < uint32(W-171))
as:
	if aG != 0 {
		goto at
	}
	aH = 1
au:
	if aH != 0 {
		goto av
	}
aw:
	cs = m.G1
	if cs == 0 {
		goto ax
	}
e:
	cD = m.G1
	if cD == 1 {
		i = w
		j = v
		k = S
		l = T
		n = U
		o = 5
		goto a
	}
	goto K
an:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aE)))
	cf = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	V = ce
	W = cf
	goto ao
ay:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = V
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = W
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	goto e
ap:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aF = cm
	goto aq
ar:
	aG = aD
	goto as
at:
	aH = cn
	goto au
av:
	cp = m.G1
	aI = 0
	if base.B2i32(cp == aI)|base.B2i32(aF == aI) != 0 {
		goto az
	}
aA:
	cr = m.G1
	if cr == 0 {
		goto aB
	}
	goto aw
az:
	m.StepsLeft = c - 1
	Fn9753(m, 16983047, 16908607, 723, 16859501)
	a = m.M
	c = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto ay
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	aJ = W << 1
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+uint32(_consts[108]))))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+uint32(_consts[109]))))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ct - aK
	*(*int32)(unsafe.Add(a, uint32(V))) = aK + 18107472
	goto e
L:
	cW = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cW
	aa = S - w
	ab = b + 4
	ac = d + 8
	ad = w - T
	ae = b + 276
	goto M
N:
	m.StepsLeft = c - 1
	Fn9231(m, ab, ae, ad, aa, 23, ac)
	a = m.M
	c = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		i = aa
		j = ab
		k = ac
		l = ad
		n = ae
		o = 6
		goto a
	}
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(b+188))) = cI
	goto b
Q:
	cK = *(*int32)(unsafe.Add(a, uint32(b+192)))
	aM = *(*int32)(unsafe.Add(a, uint32(b+188)))
	cL = *(*int32)(unsafe.Add(a, uint32(b+172)))
	*(*int64)(unsafe.Add(a, uint32(q+28))) = base.I64_extend_i32_u(cK-aM)<<32 | base.I64_extend_i32_u(aM-cL)
	m.G0 = d + 32
	goto R
}
