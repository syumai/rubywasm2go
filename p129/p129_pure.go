package p129

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p119"
	"math"
	"unsafe"
)

func Fn237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aC, aD, aE, aF, aG, e, aH, aI, aJ, aK, aL, aM, c, E, Y int32
	var F, Z, G, aN, aO, aP, aQ, aR, aS, aT, f, aU, aV, aa, ab, w int32
	var g, ac, aW, ad, aX, o, H, aY, I, p, aZ, J, ae, q, h, i int32
	var a0, a1, af, ag, a2, a3, a4, a5, a6, K, a7, a8, a9, x, L, ah int32
	var ba, bb, bc, bd, be, bf, bg, ai, bh, bi, N, bj, aj, ak, bk, bl int32
	var al, bm, bn, bo, bp, bq, br, bs, O, bt, bu, bv, am, bw, an, y int32
	var bx, z, by, ao, ap, bz, bA, bB, bC, bD, P, bE, bF, bG, A, Q int32
	var aq, bH, bI, bJ, bK, bL, bM, bN, ar, bO, bP, R, bQ, as, at, bR int32
	var bS, au, bT, bU, bV, bW, bX, bY, bZ, S, b0, b1, b2, av, aw, b3 int32
	var T, b4, ax, ay, az, b5, aA, j, k, l, b6, B, b7, aB, b8, b9 int32
	var C, ca, cb, cc, U, cd, D, V, W, X, ce, cf, cg, r, s, t int32
	var u, v, ch, ci, cj, ck, cl, cm, n, cn, co, cp int32
	d = 0
	aC = m.G1
	if aC == 2 {
		goto f
	}
	c = l0
	E = l2
	Y = d
	F = d
	Z = d
	G = d
g:
	aN = m.G1
	if aN == 2 {
		goto h
	}
	f = d
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	w = Y
	g = Z
	ac = d
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	q = w
	h = F
	i = G
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
o:
	a1 = m.G1
	af = 0
	if base.B2i32(a1 == af)|base.B2i32(f == af) != 0 {
		goto p
	}
	an = h
q:
	y = an
r:
	bx = m.G1
	if bx != 0 {
		goto s
	}
	z = 4598323
t:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	T = i
v:
	b4 = m.G1
	if b4 == 0 {
		j = z
		k = y
		l = T
		goto b
	}
	ax = z
	ay = y
	az = T
w:
	b5 = m.G1
	if b5 != 0 {
		goto x
	}
	aA = 4598323
y:
	j = aA
	k = ay
	l = az
b:
	b6 = m.G1
	if b6 == 0 {
		goto z
	}
	B = c
A:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	C = B
C:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	U = C
E:
	cd = m.G1
	if cd == 0 {
		goto F
	}
	D = U
	V = j
	W = k
	X = l
c:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	cg = m.G1
	if cg == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 24
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = aH
	E = aI
	Y = aJ
	F = aM
	Z = aK
	G = aL
	goto g
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = v
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 24
	m.StepsLeft = b
	return 0
h:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	f = aT
	goto i
j:
	aV = m.G0
	aa = aV - 16
	m.G0 = aa
	ab = 0
	w = ab
	g = aa
	ac = base.B2i32(c < ab)
	goto k
l:
	if ac != 0 {
		D = c
		V = w
		W = F
		X = G
		goto c
	}
	ad = 2
	if c != 0 {
		goto J
	}
	o = w
	H = ad
K:
	if uint32(c) <= uint32(o) {
		I = ad
		p = o
		goto L
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o<<2+l1)))
	I = aY
	p = o + 1
L:
	if uint32(c) <= uint32(p) {
		goto M
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p<<2+l1)))
	J = aZ
	ae = p + 1
N:
	if ae != c {
		D = c
		V = J
		W = H
		X = I
		goto c
	}
	q = J
	h = H
	i = I
	goto m
J:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = 1
	H = aX
	goto K
M:
	J = 2
	ae = p
	goto N
n:
	switch c {
	case 0:
	case 1:
		y = h
		goto r
	case 2:
		ax = q
		ay = h
		az = i
		goto w
	default:
		j = q
		k = h
		l = i
		goto b
	}
	goto o
p:
	ag = 0
	a2 = m.G1
	if a2 == 2 {
		goto O
	}
	x = 16949904
	L = 11
	ah = ag
P:
	ba = m.G1
	if ba == 2 {
		goto Q
	}
	ai = ag
R:
	bh = m.G1
	if bh == 0 {
		goto S
	}
	N = ah
T:
	bj = m.G1
	aj = 0
	if base.B2i32(bj == aj)|base.B2i32(ai == aj) != 0 {
		goto U
	}
	al = x
V:
	bm = m.G1
	if bm == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bw = m.G1
	if bw == 1 {
		r = c
		s = q
		t = h
		u = i
		v = 0
		goto a
	}
	an = am
	goto q
O:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	a8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	x = a7
	L = a8
	ah = a9
	goto P
X:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ak
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(O))) = x
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	am = 0
	goto d
Q:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ai = bg
	goto R
S:
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	N = bi
	goto T
U:
	ak = 0
	m.StepsLeft = b - 1
	bk = Fn7552(m, N, x, L, ak)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto X
	}
	al = bk
	goto V
W:
	am = al
	goto d
s:
	z = q
	goto t
u:
	ao = 2
	ap = 0
	bz = m.G1
	if bz == ao {
		goto Y
	}
	A = 16928872
	Q = ao
	aq = ap
Z:
	bH = m.G1
	if bH == 2 {
		goto aa
	}
	ar = ap
ab:
	bO = m.G1
	if bO == 0 {
		goto ac
	}
	R = aq
ad:
	bQ = m.G1
	as = 0
	if base.B2i32(bQ == as)|base.B2i32(ar == as) != 0 {
		goto ae
	}
	au = A
af:
	bT = m.G1
	if bT == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = 1
	b3 = m.G1
	if b3 == aw {
		r = c
		s = z
		t = y
		u = i
		v = aw
		goto a
	}
	T = av
	goto v
Y:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 12
	bD = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	bF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(P)+8))
	A = bE
	Q = bF
	aq = bG
	goto Z
ah:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = at
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(S))) = A
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	av = 0
	goto e
aa:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ar = bN
	goto ab
ac:
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	R = bP
	goto ad
ae:
	at = 0
	m.StepsLeft = b - 1
	bR = Fn7552(m, R, A, Q, at)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto ah
	}
	au = bR
	goto af
ag:
	av = au
	goto e
x:
	aA = ax
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	B = g + 8
	goto A
B:
	aB = 2
	m.StepsLeft = b - 1
	b8 = Fn356(m, aB, B, 16928872)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		r = B
		s = j
		t = k
		u = l
		v = aB
		goto a
	}
	C = b8
	goto C
D:
	m.StepsLeft = b - 1
	cb = Fn357(m, E, C, j)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		r = C
		s = j
		t = k
		u = l
		v = 3
		goto a
	}
	U = cb
	goto E
F:
	m.G0 = g + 16
	m.StepsLeft = b
	return U
G:
	m.StepsLeft = b - 1
	Fn8601(m, D, 0, 3)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		r = D
		s = V
		t = W
		u = X
		v = 4
		goto a
	}
	goto H
I:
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
	var p, a3, a4, a5, a6, a7, j, a8, a9, ba, bb, bc, e, ae, af, q int32
	var r, bd, be, bf, bg, bh, bi, bj, s, bk, bl, ag, k, f, bm, bn int32
	var ah, ai, P, x, l, bo, y, Q, R, bp, aj, bq, br, ak, bs, al int32
	var bt, S, am, d, t, u, bu, bv, i, bw, an, bx, by, ao, ap, aq int32
	var ar, T, as, at, au, av, aw, ax, ay, U, bz, bA, az, aA, aB, bB int32
	var aC, bC, bD, bE, bF, V, bG, z, bH, bI, bJ, bK, bL, A, bM, bN int32
	var bO, c, aD, aE, bP, bQ, bR, bS, bT, bU, bV, aF, bW, bX, aG, aH int32
	var B, aI, g, bY, bZ, b0, W, aJ, aK, v, aL, aM, X, aN, aO, b1 int32
	var aP, aQ, Y, b2, aR, b3, b4, aS, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, C, ch, ci, cj, ck, Z, cl, cm, w, D, E, F int32
	var cn, co, cp, G, H, I, J, K, cq, cr, cs, ct, cu, cv, n, cw int32
	var cx, cy int32
	var cz, h, cA, o, L, aT, aU, aV, aW, aX, aY, aa, aZ, a0, ab, cB float64
	var ac, cC, a1, ad, N, O float64
	var a2 int64
	p = 0
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	e = l0
	ae = p
	af = p
	q = p
	r = p
	h = float64(0)
h:
	bd = m.G1
	if bd == 2 {
		goto i
	}
	s = p
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	k = ae
	f = af
l:
	bm = m.G1
	if bm == 0 {
		goto m
	}
	P = k
	x = q
	l = r
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
	R = P
p:
	bp = m.G1
	aj = 0
	if base.B2i32(bp == aj)|base.B2i32(s == aj) != 0 {
		goto q
	}
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	ak = R
t:
	bs = m.G1
	if bs == 0 {
		goto u
	}
	d = e
	t = ak
	u = x
v:
	bu = m.G1
	if bu == 0 {
		goto w
	}
	i = t
x:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(s == 1) != 0 {
		goto y
	}
	o = h
z:
	by = m.G1
	if by == 0 {
		goto A
	}
	V = i
	ab = o
B:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(s == 2) != 0 {
		goto C
	}
D:
	Z = V
	ad = ab
c:
	cl = m.G1
	if cl == 0 {
		goto E
	}
	w = d
	D = Z
	E = u
	F = l
	N = ad
b:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(s == 3) != 0 {
		goto F
	}
G:
	cp = m.G1
	if cp == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 28
	a7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cz = *(*float64)(unsafe.Add(a, uint32(j)+20))
	e = a8
	ae = a9
	af = ba
	q = bb
	r = bc
	h = cz
	goto h
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = K
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = J
	*(*float64)(unsafe.Add(a, uint32(n)+20)) = O
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 28
	m.StepsLeft = b
	return 0
i:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	s = bj
	goto j
k:
	bl = m.G0
	ag = bl - 16
	m.G0 = ag
	k = base.B2i32(e == 0)
	f = ag
	goto l
m:
	if k != 0 {
		w = e
		D = k
		E = q
		F = r
		N = h
		goto b
	}
	if e&3 != 0 {
		w = e
		D = k
		E = q
		F = r
		N = h
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if bn&31 != 12 {
		w = e
		D = k
		E = q
		F = r
		N = h
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = ah & -2
	P = ai
	x = ai
	l = ah
	goto n
o:
	y = P
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 17201076 {
		ak = y
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if Q != 0 {
		y = Q
		goto I
	}
	R = Q
	goto p
q:
	m.StepsLeft = b - 1
	Fn4019(m, x, 17201076)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		G = e
		H = R
		I = x
		J = l
		O = h
		K = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	al = e + 20
	if l&1 == 0 {
		goto J
	}
	S = al
K:
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	d = S
	t = am
	u = am & 128
	goto v
J:
	bt = *(*int32)(unsafe.Add(a, uint32(al)))
	S = bt
	goto K
w:
	if u != 0 {
		V = t
		ab = h
		goto B
	}
	if t&4 != 0 {
		Z = t
		ad = h
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = bv
	goto x
y:
	m.StepsLeft = b - 1
	cA = Fn366(m, d)
	a = m.M
	b = m.StepsLeft
	an = 1
	bx = m.G1
	if bx == an {
		G = d
		H = i
		I = u
		J = l
		O = h
		K = an
		goto a
	}
	o = cA
	goto z
A:
	ao = f + 12
	ap = f + 8
	aq = f + 4
	L = base.F64_convert_i32_s(i)
	if uint32(i-538000001) < 3392967295 {
		goto d
	}
	if base.B2i32(base.F64_le(o, L) == 0)&base.F64_ne(o, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	ar = i << 2
	T = ar - 6884477
	if T < 0 {
		goto L
	}
	av = 146097
	aw = base.I32_div_u_s(T, av)
	ax = T - aw*av
	ay = aw
M:
	a2 = base.I64_extend_i32_u(ax|3) * 2939745
	U = base.I32_wrap_i64(a2)
	bz = base.B2i32(3598247879 < uint32(U))
	*(*int32)(unsafe.Add(a, uint32(ao))) = base.I32_wrap_i64(int64(uint64(a2)>>32)) + ay*100 + bz
	bA = base.I32_div_u_s(U, int32(11758980))
	az = bA*2141 + 197913
	aA = int32(uint32(az) >> 16)
	if 3598247879 < uint32(U) {
		goto N
	}
	aB = aA
O:
	*(*int32)(unsafe.Add(a, uint32(ap))) = aB
	bB = base.I32_div_u_s(az&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB + 1
P:
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bD | 4
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bE<<17 | bF<<22
	Z = i
	ad = o
	goto c
d:
	if base.F64_gt(o, L) != 0 {
		goto Q
	}
	aT = base.F64_floor(base.F64_div(base.F64_add(L, float64(-1.86721625e+06)), float64(36524.25)))
	aU = base.F64_sub(base.F64_add(aT, base.F64_convert_i32_s(i+1)), base.F64_floor(base.F64_mul(aT, float64(0.25))))
R:
	aV = base.F64_add(aU, float64(1524))
	aW = float64(365.25)
	aX = base.F64_floor(base.F64_div(base.F64_add(aV, float64(-122.1)), aW))
	aY = base.F64_sub(aV, base.F64_floor(base.F64_mul(aX, aW)))
	aa = base.F64_floor(base.F64_div(aY, float64(30.6001)))
	aC = base.F64_le(aa, float64(13))
	if aC != 0 {
		goto S
	}
	aZ = float64(-4715)
T:
	*(*int32)(unsafe.Add(a, uint32(ao))) = base.I32_trunc_sat_f64_s(base.F64_add(aX, aZ))
	if aC != 0 {
		goto U
	}
	a0 = float64(-13)
V:
	*(*int32)(unsafe.Add(a, uint32(ap))) = base.I32_trunc_sat_f64_s(base.F64_add(aa, a0))
	*(*int32)(unsafe.Add(a, uint32(aq))) = base.I32_trunc_sat_f64_s(base.F64_sub(aY, base.F64_floor(base.F64_mul(aa, float64(30.6001)))))
	goto P
L:
	as = 6884476 - ar
	at = 146097
	au = base.I32_div_u_s(as, at)
	ax = au*at - as + 146096
	ay = au ^ -1
	goto M
N:
	aB = aA - 12
	goto O
Q:
	aU = L
	goto R
S:
	aZ = float64(-4716)
	goto T
U:
	a0 = float64(-1)
	goto V
C:
	z = 0
	bH = m.G1
	if bH == 2 {
		goto W
	}
	c = d
	aD = z
	aE = z
	ac = float64(0)
X:
	bP = m.G1
	if bP == 2 {
		goto Y
	}
	aF = z
Z:
	bW = m.G1
	if bW == 0 {
		goto aa
	}
	B = aD
	aI = z
	g = aE
ab:
	bY = m.G1
	if bY == 0 {
		goto ac
	}
	Y = B
ad:
	b2 = m.G1
	aR = 0
	if base.B2i32(b2 == aR)|base.B2i32(aF == aR) != 0 {
		goto ae
	}
	a1 = ac
af:
	b4 = m.G1
	if b4 == 0 {
		goto ag
	}
e:
	ca = m.G1
	if ca == 0 {
		goto ah
	}
f:
	ck = m.G1
	if ck == 1 {
		G = d
		H = V
		I = u
		J = l
		O = ab
		K = 2
		goto a
	}
	goto D
W:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 20
	bL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cB = *(*float64)(unsafe.Add(a, uint32(A)+12))
	c = bM
	aD = bN
	aE = bO
	ac = cB
	goto X
ai:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(C)+12)) = ac
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
	goto f
Y:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aF = bV
	goto Z
aa:
	bX = m.G0
	aG = bX - 16
	m.G0 = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aH
	aI = aH & 4
	g = aG
	goto ab
ac:
	if aI != 0 {
		goto e
	}
	if B&2 != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B | 2
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = 63
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = W&aJ - aK + int32(uint32(W)>>12)&31*3600 + int32(uint32(W)>>6)&aJ*60
	aL = 86400
	if 86399 < uint32(v) {
		goto ak
	}
	aM = v
al:
	if v < 0 {
		goto am
	}
	X = aM
an:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	aN = X
	aO = aK
ao:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = aN + aO
	if aP < 0 {
		goto ap
	}
	aQ = base.B2i32(86399 < uint32(aP))
aq:
	Y = b1 + aQ
	goto ad
aj:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = b0
	aO = bZ
	goto ao
ak:
	aM = v - aL
	goto al
am:
	X = v + aL
	goto an
ap:
	aQ = -1
	goto aq
ae:
	m.StepsLeft = b - 1
	cC = Fn366(m, c)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto ai
	}
	a1 = cC
	goto af
ag:
	aS = 4
	m.StepsLeft = b - 1
	Fn367(m, Y, a1, g+12, g+8, g+aS)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 | aS
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b7&131071 | b8<<22 | b9<<17
	goto e
ah:
	m.G0 = g + 16
	goto f
E:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.G0 = f + 16
	m.StepsLeft = b
	return int32(uint32(cm)>>21)&30 | 1
F:
	m.StepsLeft = b - 1
	Fn4020(m, w, 16871513)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		G = w
		H = D
		I = E
		J = F
		O = N
		K = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aB, aC, aD, aE, aF, e, aG, aH, aI, aJ, aK, aL, c, E, Y int32
	var F, Z, G, aM, aN, aO, aP, aQ, aR, aS, f, aT, aU, aa, ab, w int32
	var g, ac, aV, ad, aW, o, H, aX, I, p, aY, J, ae, q, h, i int32
	var aZ, a0, af, ag, a1, a2, a3, a4, a5, K, a6, a7, a8, x, L, ah int32
	var a9, ba, bb, bc, bd, be, bf, ai, bg, bh, N, bi, aj, ak, bj, bk int32
	var al, bl, bm, bn, bo, bp, bq, br, O, bs, bt, bu, am, bv, an, y int32
	var bw, z, bx, ao, by, bz, bA, bB, bC, P, bD, bE, bF, A, Q, ap int32
	var bG, bH, bI, bJ, bK, bL, bM, aq, bN, bO, R, bP, ar, as, bQ, bR int32
	var at, bS, bT, bU, bV, bW, bX, bY, S, bZ, b0, b1, au, av, b2, T int32
	var b3, aw, ax, ay, b4, az, j, k, l, b5, B, b6, aA, b7, b8, C int32
	var b9, ca, cb, U, cc, D, V, W, X, cd, ce, cf, r, s, t, u int32
	var v, cg, ch, ci, cj, ck, cl, n, cm, cn, co int32
	d = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	c = l0
	E = l2
	Y = d
	F = d
	Z = d
	G = d
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	f = d
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	w = Y
	g = Z
	ac = d
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	q = w
	h = F
	i = G
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
o:
	a0 = m.G1
	af = 0
	if base.B2i32(a0 == af)|base.B2i32(f == af) != 0 {
		goto p
	}
	an = h
q:
	y = an
r:
	bw = m.G1
	if bw != 0 {
		goto s
	}
	z = 4598323
t:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	T = i
v:
	b3 = m.G1
	if b3 == 0 {
		j = z
		k = y
		l = T
		goto b
	}
	aw = z
	ax = y
	ay = T
w:
	b4 = m.G1
	if b4 != 0 {
		goto x
	}
	az = 4598323
y:
	j = az
	k = ax
	l = ay
b:
	b5 = m.G1
	if b5 == 0 {
		goto z
	}
	B = c
A:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	C = B
C:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	U = C
E:
	cc = m.G1
	if cc == 0 {
		goto F
	}
	D = U
	V = j
	W = k
	X = l
c:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	cf = m.G1
	if cf == 0 {
		goto I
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
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = aG
	E = aH
	Y = aI
	F = aL
	Z = aJ
	G = aK
	goto g
a:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = v
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 24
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
	f = aS
	goto i
j:
	aU = m.G0
	aa = aU - 16
	m.G0 = aa
	ab = 0
	w = ab
	g = aa
	ac = base.B2i32(c < ab)
	goto k
l:
	if ac != 0 {
		D = c
		V = w
		W = F
		X = G
		goto c
	}
	ad = 2
	if c != 0 {
		goto J
	}
	o = w
	H = ad
K:
	if uint32(c) <= uint32(o) {
		I = ad
		p = o
		goto L
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o<<2+l1)))
	I = aX
	p = o + 1
L:
	if uint32(c) <= uint32(p) {
		goto M
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p<<2+l1)))
	J = aY
	ae = p + 1
N:
	if ae != c {
		D = c
		V = J
		W = H
		X = I
		goto c
	}
	q = J
	h = H
	i = I
	goto m
J:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = 1
	H = aW
	goto K
M:
	J = 2
	ae = p
	goto N
n:
	switch c {
	case 0:
	case 1:
		y = h
		goto r
	case 2:
		aw = q
		ax = h
		ay = i
		goto w
	default:
		j = q
		k = h
		l = i
		goto b
	}
	goto o
p:
	ag = 0
	a1 = m.G1
	if a1 == 2 {
		goto O
	}
	x = 16951158
	L = 26
	ah = ag
P:
	a9 = m.G1
	if a9 == 2 {
		goto Q
	}
	ai = ag
R:
	bg = m.G1
	if bg == 0 {
		goto S
	}
	N = ah
T:
	bi = m.G1
	aj = 0
	if base.B2i32(bi == aj)|base.B2i32(ai == aj) != 0 {
		goto U
	}
	al = x
V:
	bl = m.G1
	if bl == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bv = m.G1
	if bv == 1 {
		r = c
		s = q
		t = h
		u = i
		v = 0
		goto a
	}
	an = am
	goto q
O:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	x = a6
	L = a7
	ah = a8
	goto P
X:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ak
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(O))) = x
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
	am = 0
	goto d
Q:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ai = bf
	goto R
S:
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	N = bh
	goto T
U:
	ak = 0
	m.StepsLeft = b - 1
	bj = Fn7552(m, N, x, L, ak)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto X
	}
	al = bj
	goto V
W:
	am = al
	goto d
s:
	z = q
	goto t
u:
	ao = 0
	by = m.G1
	if by == 2 {
		goto Y
	}
	A = 16777447
	Q = 7
	ap = ao
Z:
	bG = m.G1
	if bG == 2 {
		goto aa
	}
	aq = ao
ab:
	bN = m.G1
	if bN == 0 {
		goto ac
	}
	R = ap
ad:
	bP = m.G1
	ar = 0
	if base.B2i32(bP == ar)|base.B2i32(aq == ar) != 0 {
		goto ae
	}
	at = A
af:
	bS = m.G1
	if bS == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	av = 1
	b2 = m.G1
	if b2 == av {
		r = c
		s = z
		t = y
		u = i
		v = av
		goto a
	}
	T = au
	goto v
Y:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	bE = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(P)+8))
	A = bD
	Q = bE
	ap = bF
	goto Z
ah:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = as
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(S))) = A
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 12
	au = 0
	goto e
aa:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aq = bM
	goto ab
ac:
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	R = bO
	goto ad
ae:
	as = 0
	m.StepsLeft = b - 1
	bQ = Fn7552(m, R, A, Q, as)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto ah
	}
	at = bQ
	goto af
ag:
	au = at
	goto e
x:
	az = aw
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	B = g + 8
	goto A
B:
	aA = 2
	m.StepsLeft = b - 1
	b7 = Fn356(m, aA, B, 16928872)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		r = B
		s = j
		t = k
		u = l
		v = aA
		goto a
	}
	C = b7
	goto C
D:
	m.StepsLeft = b - 1
	ca = Fn385(m, E, C, j)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		r = C
		s = j
		t = k
		u = l
		v = 3
		goto a
	}
	U = ca
	goto E
F:
	m.G0 = g + 16
	m.StepsLeft = b
	return U
G:
	m.StepsLeft = b - 1
	Fn8601(m, D, 0, 3)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		r = D
		s = V
		t = W
		u = X
		v = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn335(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aD, aE, aF, aG, aH, k, aI, aJ, aK, aL, aM, c, Z, aa, l int32
	var n, aN, aO, aP, aQ, aR, aS, aT, g, aU, aV, ab, h, d, aW, aX int32
	var ac, ad, G, e, f, aY, x, H, I, aZ, ae, a0, a1, af, a2, ag int32
	var a3, J, a4, y, i, a5, ah, a6, ai, a7, a8, a9, ba, bb, K, bc int32
	var bd, be, z, L, aj, bf, bg, bh, bi, bj, bk, bl, ak, bm, bn, N int32
	var bo, al, bp, bq, am, br, bs, bt, bu, bv, bw, bx, O, by, bz, bA int32
	var an, ao, bB, P, bC, o, bD, bE, bF, bG, Q, ap, aq, ar, as, R int32
	var at, S, A, T, bH, au, bI, bJ, bK, bL, bM, B, bN, bO, bP, bQ int32
	var U, V, p, av, bR, bS, bT, bU, bV, bW, bX, aw, bY, bZ, W, X int32
	var b0, ax, b1, b2, ay, b3, b4, b5, b6, b7, b8, b9, C, ca, cb, cc int32
	var az, cd, aA, Y, aB, aC, ce, q, D, E, F, cf, cg, ch, r, s int32
	var t, u, v, ci, cj, ck, cl, cm, cn, w, co, cp, cq int32
	j = 0
	aD = m.G1
	if aD == 2 {
		goto e
	}
	c = l0
	Z = j
	aa = j
	l = j
	n = j
f:
	aN = m.G1
	if aN == 2 {
		goto g
	}
	g = j
h:
	aU = m.G1
	if aU == 0 {
		goto i
	}
	h = Z
	d = aa
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	G = h
	e = l
	f = n
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	I = G
n:
	aZ = m.G1
	ae = 0
	if base.B2i32(aZ == ae)|base.B2i32(g == ae) != 0 {
		goto o
	}
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	af = I
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	y = c
	i = af
t:
	a5 = m.G1
	if i != 0 {
		goto u
	}
	ah = 1
v:
	if ah != 0 {
		goto w
	}
	o = y
x:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	bF = m.G1
	if bF == 0 {
		goto A
	}
	S = o
	A = i
	T = e
B:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
	aA = S
D:
	Y = aA
	aB = A
	aC = T
E:
	ce = m.G1
	if ce == 0 {
		goto F
	}
	q = Y
	D = aB
	E = aC
	F = f
b:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	ch = m.G1
	if ch == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aI
	Z = aM
	aa = aJ
	l = aK
	n = aL
	goto f
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = v
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	m.StepsLeft = b
	return 0
g:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	g = aT
	goto h
i:
	aV = m.G0
	ab = aV - 16
	m.G0 = ab
	h = base.B2i32(c == 0)
	d = ab
	goto j
k:
	if h != 0 {
		q = c
		D = h
		E = l
		F = n
		goto b
	}
	if c&3 != 0 {
		q = c
		D = h
		E = l
		F = n
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX&31 != 12 {
		q = c
		D = h
		E = l
		F = n
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = ac & -2
	G = ad
	e = ac
	f = ad
	goto l
m:
	x = G
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 17201076 {
		af = x
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if H != 0 {
		x = H
		goto J
	}
	I = H
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17201076)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		r = c
		s = I
		t = e
		u = f
		v = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ag = c + 20
	if e&1 == 0 {
		goto K
	}
	J = ag
L:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	y = J
	i = a4 & 128
	goto t
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	J = a3
	goto L
u:
	ah = a5
	goto v
w:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 1) != 0 {
		goto M
	}
	P = y
N:
	bC = m.G1
	if bC == 0 {
		Y = P
		aB = i
		aC = e
		goto E
	}
	o = P
	goto x
M:
	ai = 0
	a7 = m.G1
	if a7 == 2 {
		goto O
	}
	z = 16951178
	L = 6
	aj = ai
P:
	bf = m.G1
	if bf == 2 {
		goto Q
	}
	ak = ai
R:
	bm = m.G1
	if bm == 0 {
		goto S
	}
	N = aj
T:
	bo = m.G1
	al = 0
	if base.B2i32(bo == al)|base.B2i32(ak == al) != 0 {
		goto U
	}
	am = z
V:
	br = m.G1
	if br == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ao = 1
	bB = m.G1
	if bB == ao {
		r = y
		s = i
		t = e
		u = f
		v = ao
		goto a
	}
	P = an
	goto N
O:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	bd = *(*int32)(unsafe.Add(a, uint32(K)+4))
	be = *(*int32)(unsafe.Add(a, uint32(K)+8))
	z = bc
	L = bd
	aj = be
	goto P
X:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(O))) = z
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	an = 0
	goto c
Q:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ak = bl
	goto R
S:
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	N = bn
	goto T
U:
	m.StepsLeft = b - 1
	bp = Fn7552(m, N, z, L, 2)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto X
	}
	am = bp
	goto V
W:
	an = am
	goto c
y:
	m.StepsLeft = b - 1
	Fn371(m, o)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		r = o
		s = i
		t = e
		u = f
		v = 2
		goto a
	}
	goto z
A:
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if Q < 0 {
		goto Y
	}
	ap = 43
Z:
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = Q >> 31
	ar = aq ^ Q - aq
	as = 3600
	R = base.I32_div_u_s(ar, as)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	at = base.I32_div_u_s((ar-R*as)&65535, int32(60))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	S = at
	A = bG
	T = R
	goto B
Y:
	ap = 45
	goto Z
C:
	au = 0
	bI = m.G1
	if bI == 2 {
		goto aa
	}
	U = A
	V = 16904121
	p = d
	av = au
ab:
	bR = m.G1
	if bR == 2 {
		goto ac
	}
	aw = au
ad:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
	X = av
af:
	b0 = m.G1
	ax = 0
	if base.B2i32(b0 == ax)|base.B2i32(aw == ax) != 0 {
		goto ag
	}
	ay = p
ah:
	b3 = m.G1
	if b3 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cd = m.G1
	if cd == 1 {
		r = S
		s = A
		t = T
		u = f
		v = 3
		goto a
	}
	aA = az
	goto D
aa:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 16
	bM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(B)))
	bO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	U = bN
	V = bO
	p = bP
	av = bQ
	goto ab
aj:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(C))) = U
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = X
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	az = 0
	goto d
ac:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aw = bX
	goto ad
ae:
	bZ = m.G0
	W = bZ - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = p
	X = W
	goto af
ag:
	m.StepsLeft = b - 1
	b1 = Fn7439(m, U, V, p)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto aj
	}
	ay = b1
	goto ah
ai:
	m.G0 = X + 16
	az = ay
	goto d
F:
	m.G0 = d + 16
	m.StepsLeft = b
	return Y
G:
	m.StepsLeft = b - 1
	Fn4020(m, q, 16871513)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		r = q
		s = D
		t = E
		u = F
		v = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aN, aO, aP, aQ, aR, i, aS, aT, aU, aV, aW, aX, v, w, z int32
	var ak, al, x, aY, aZ, a0, a1, a2, a3, a4, g, a5, a6, am, A, d int32
	var a7, B, C, a8, D, an, Q, E, R, a9, ao, ba, bb, ap, F, G int32
	var f, bc, bd, aq, be, j, bf, bg, k, l, bh, bi, S, bj, bk, bl int32
	var bm, bn, n, bo, bp, bq, br, bs, bt, h, H, T, I, ar, as, bu int32
	var bv, bw, bx, by, bz, bA, at, bB, bC, au, J, c, bD, av, aw, bE int32
	var ax, U, V, W, bF, ay, bG, bH, X, bI, bJ, bK, Y, bL, bM, bN int32
	var bO, bP, bQ, bR, o, bS, bT, bU, az, bV, Z, bW, aA, aa, K, bX int32
	var L, bY, bZ, b0, N, b1, ab, b2, b3, b4, b5, b6, ac, b7, b8, b9 int32
	var ad, e, aB, ca, cb, cc, cd, ce, cf, cg, ae, ch, ci, af, aC, O int32
	var cj, ck, cl, aD, cm, cn, ag, co, P, cp, cq, aE, cr, aF, cs, aG int32
	var aH, ct, cu, cv, cw, cx, cy, ah, cz, cA, cB, aI, cC, ai, cD, aj int32
	var aJ, aK, aL, cE, aM, cF, cG, p, q, r, s, t, cH, cI, cJ, cK int32
	var cL, cM, u, cN, cO, cP int32
	var cQ int64
	y = 0
	aN = m.G1
	if aN == 2 {
		goto h
	}
	v = l0
	w = l1
	z = l2
	ak = y
	al = y
	x = y
i:
	aY = m.G1
	if aY == 2 {
		goto j
	}
	g = y
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	A = ak
	d = al
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	B = v
	C = A
o:
	a8 = m.G1
	if a8 == 0 {
		goto p
	}
	E = B
	R = w
q:
	a9 = m.G1
	ao = 0
	if base.B2i32(a9 == ao)|base.B2i32(g == ao) != 0 {
		goto r
	}
	ap = C
s:
	F = E
	G = R
	f = ap
b:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	j = G
u:
	bf = m.G1
	if bf == 0 {
		goto v
	}
	k = F
	l = x
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
y:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	Z = f
A:
	bW = m.G1
	if bW != 0 {
		goto B
	}
	aA = k + Z
C:
	aa = aA
	K = Z
D:
	bX = m.G1
	if bX == 0 {
		goto E
	}
	L = aa
F:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	N = L
H:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	ai = N
J:
	cD = m.G1
	if cD == 0 {
		goto K
	}
	aj = ai
	aJ = j
	aK = K
	aL = l
L:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
N:
	cG = m.G1
	if cG == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = aS
	w = aX
	z = aT
	ak = aU
	al = aV
	x = aW
	goto i
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = t
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 24
	m.StepsLeft = b
	return 0
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	g = a4
	goto k
l:
	a6 = m.G0
	am = a6 - 48
	m.G0 = am
	A = base.B2i32(2 <= uint32(v))
	d = am
	goto m
n:
	if A != 0 {
		aj = v
		aJ = w
		aK = A
		aL = x
		goto L
	}
	B = base.B2i32(v != 1)
	C = 0
	goto o
p:
	if B != 0 {
		F = B
		G = w
		f = C
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	an = 0
	Q = base.B2i32(D&1 == an)
	if Q != an {
		E = D
		R = Q
		goto q
	}
	F = D
	G = Q
	f = D >> 1
	goto b
r:
	m.StepsLeft = b - 1
	ba = Fn5901(m, E)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		p = E
		q = R
		r = C
		s = x
		t = 0
		goto a
	}
	ap = ba
	goto s
t:
	m.StepsLeft = b - 1
	bd = Fn377(m, 16904832, z)
	a = m.M
	b = m.StepsLeft
	aq = 1
	be = m.G1
	if be == aq {
		p = F
		q = G
		r = f
		s = x
		t = aq
		goto a
	}
	j = bd
	goto u
v:
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(bg)
	cQ = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cQ
	k = d + 16 | 9
	l = base.B2i32(f <= 0)
	goto w
x:
	if l != 0 {
		aa = k
		K = f
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	goto y
z:
	S = 0
	bj = m.G1
	if bj == 2 {
		goto P
	}
	h = k
	H = 18
	T = 16923601
	I = d
	ar = S
	as = S
Q:
	bu = m.G1
	if bu == 2 {
		goto R
	}
	at = S
S:
	bB = m.G1
	if bB == 0 {
		goto T
	}
	J = ar
	c = as
U:
	bD = m.G1
	if bD == 0 {
		goto V
	}
	V = H
	W = J
W:
	bF = m.G1
	ay = 0
	if base.B2i32(bF == ay)|base.B2i32(at == ay) != 0 {
		goto X
	}
	X = W
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
aa:
	Y = X
c:
	bL = m.G1
	if bL == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bV = m.G1
	if bV == 1 {
		p = k
		q = j
		r = f
		s = l
		t = 2
		goto a
	}
	Z = az
	goto A
P:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 24
	bn = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	br = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(n)+20))
	h = bo
	H = bp
	T = bq
	I = br
	ar = bt
	as = bs
	goto Q
ac:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = W
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 24
	az = 0
	goto d
R:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	at = bA
	goto S
T:
	bC = m.G0
	au = bC - 32
	m.G0 = au
	J = base.B2i32(h == 0)
	c = au
	goto U
V:
	if J == 0 {
		goto ad
	}
	aw = J
ae:
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	bE = 520
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bE)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4155
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ax
	if h != 0 {
		goto af
	}
	U = ax
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	V = c + 4
	W = aw
	goto W
ad:
	av = -1
	if H <= 0 {
		Y = av
		goto c
	}
	aw = av
	goto ae
af:
	U = H - 1
	goto ag
X:
	m.StepsLeft = b - 1
	bG = Fn7443(m, V, T, I)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto ac
	}
	X = bG
	goto Y
Z:
	if h == 0 {
		Y = X
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(bK)
	goto aa
ab:
	m.G0 = c + 32
	az = Y
	goto d
B:
	aA = k
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 8010277
	L = d + 16
	goto F
G:
	m.StepsLeft = b - 1
	bZ = Fn377(m, L, z)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		p = L
		q = j
		r = K
		s = l
		t = 3
		goto a
	}
	N = bZ
	goto H
I:
	ab = 0
	b2 = m.G1
	if b2 == 2 {
		goto ah
	}
	ad = j
	e = N
	aB = ab
ai:
	ca = m.G1
	if ca == 2 {
		goto aj
	}
	ae = ab
ak:
	ch = m.G1
	if ch == 0 {
		goto al
	}
	aC = ab
	O = aB
am:
	cj = m.G1
	if cj == 0 {
		goto an
	}
ao:
	cl = m.G1
	aD = 0
	if base.B2i32(cl == aD)|base.B2i32(ae == aD) != 0 {
		goto ap
	}
	ag = e
aq:
	co = m.G1
	if co == 0 {
		goto ar
	}
as:
	P = ag
at:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(ae == 1) != 0 {
		goto au
	}
	aF = P
av:
	cs = m.G1
	if cs == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cC = m.G1
	if cC == 1 {
		p = N
		q = j
		r = K
		s = l
		t = 4
		goto a
	}
	ai = aI
	goto J
ah:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ad = b7
	e = b8
	aB = b9
	goto ai
f:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aH
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = O
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 12
	aI = 0
	goto e
aj:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ae = cg
	goto ak
al:
	ci = m.G0
	af = ci - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = e
	aC = base.B2i32(e == 0)
	O = af
	goto am
an:
	if aC != 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if ck&31 == 5 {
		P = e
		goto at
	}
g:
	goto ao
ap:
	m.StepsLeft = b - 1
	cm = Fn6094(m, e, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aG = e
		aH = 0
		goto f
	}
	ag = cm
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ag
	goto as
au:
	m.StepsLeft = b - 1
	cq = Fn7633(m, ad, P)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cr = m.G1
	if cr == aE {
		aG = P
		aH = aE
		goto f
	}
	aF = cq
	goto av
aw:
	m.G0 = O + 16
	aI = aF
	goto e
K:
	m.G0 = d + 48
	m.StepsLeft = b
	return ai
M:
	aM = 1
	m.StepsLeft = b - 1
	Fn8601(m, aj, 0, aM)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == aM {
		p = aj
		q = aJ
		r = aK
		s = aL
		t = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aN, aO, aP, aQ, aR, i, aS, aT, aU, aV, aW, aX, v, w, z int32
	var ak, al, x, aY, aZ, a0, a1, a2, a3, a4, g, a5, a6, am, A, d int32
	var a7, B, C, a8, D, an, Q, E, R, a9, ao, ba, bb, ap, F, G int32
	var f, bc, bd, aq, be, j, bf, bg, k, l, bh, bi, S, bj, bk, bl int32
	var bm, bn, n, bo, bp, bq, br, bs, bt, h, H, T, I, ar, as, bu int32
	var bv, bw, bx, by, bz, bA, at, bB, bC, au, J, c, bD, av, aw, bE int32
	var ax, U, V, W, bF, ay, bG, bH, X, bI, bJ, bK, Y, bL, bM, bN int32
	var bO, bP, bQ, bR, o, bS, bT, bU, az, bV, Z, bW, aA, aa, K, bX int32
	var L, bY, bZ, b0, N, b1, ab, b2, b3, b4, b5, b6, ac, b7, b8, b9 int32
	var ad, e, aB, ca, cb, cc, cd, ce, cf, cg, ae, ch, ci, af, aC, O int32
	var cj, ck, cl, aD, cm, cn, ag, co, P, cp, cq, aE, cr, aF, cs, aG int32
	var aH, ct, cu, cv, cw, cx, cy, ah, cz, cA, cB, aI, cC, ai, cD, aj int32
	var aJ, aK, aL, cE, aM, cF, cG, p, q, r, s, t, cH, cI, cJ, cK int32
	var cL, cM, u, cN, cO, cP int32
	var cQ int64
	y = 0
	aN = m.G1
	if aN == 2 {
		goto h
	}
	v = l0
	w = l1
	z = l2
	ak = y
	al = y
	x = y
i:
	aY = m.G1
	if aY == 2 {
		goto j
	}
	g = y
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	A = ak
	d = al
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	B = v
	C = A
o:
	a8 = m.G1
	if a8 == 0 {
		goto p
	}
	E = B
	R = w
q:
	a9 = m.G1
	ao = 0
	if base.B2i32(a9 == ao)|base.B2i32(g == ao) != 0 {
		goto r
	}
	ap = C
s:
	F = E
	G = R
	f = ap
b:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	j = G
u:
	bf = m.G1
	if bf == 0 {
		goto v
	}
	k = F
	l = x
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
y:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	Z = f
A:
	bW = m.G1
	if bW != 0 {
		goto B
	}
	aA = k + Z
C:
	aa = aA
	K = Z
D:
	bX = m.G1
	if bX == 0 {
		goto E
	}
	L = aa
F:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	N = L
H:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	ai = N
J:
	cD = m.G1
	if cD == 0 {
		goto K
	}
	aj = ai
	aJ = j
	aK = K
	aL = l
L:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
N:
	cG = m.G1
	if cG == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = aS
	w = aX
	z = aT
	ak = aU
	al = aV
	x = aW
	goto i
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = t
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 24
	m.StepsLeft = b
	return 0
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	g = a4
	goto k
l:
	a6 = m.G0
	am = a6 - 48
	m.G0 = am
	A = base.B2i32(2 <= uint32(v))
	d = am
	goto m
n:
	if A != 0 {
		aj = v
		aJ = w
		aK = A
		aL = x
		goto L
	}
	B = base.B2i32(v != 1)
	C = 0
	goto o
p:
	if B != 0 {
		F = B
		G = w
		f = C
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	an = 0
	Q = base.B2i32(D&1 == an)
	if Q != an {
		E = D
		R = Q
		goto q
	}
	F = D
	G = Q
	f = D >> 1
	goto b
r:
	m.StepsLeft = b - 1
	ba = Fn5901(m, E)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		p = E
		q = R
		r = C
		s = x
		t = 0
		goto a
	}
	ap = ba
	goto s
t:
	m.StepsLeft = b - 1
	bd = Fn310(m, z)
	a = m.M
	b = m.StepsLeft
	aq = 1
	be = m.G1
	if be == aq {
		p = F
		q = G
		r = f
		s = x
		t = aq
		goto a
	}
	j = bd
	goto u
v:
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(bg)
	cQ = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cQ
	k = d + 16 | 9
	l = base.B2i32(f <= 0)
	goto w
x:
	if l != 0 {
		aa = k
		K = f
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	goto y
z:
	S = 0
	bj = m.G1
	if bj == 2 {
		goto P
	}
	h = k
	H = 18
	T = 16923601
	I = d
	ar = S
	as = S
Q:
	bu = m.G1
	if bu == 2 {
		goto R
	}
	at = S
S:
	bB = m.G1
	if bB == 0 {
		goto T
	}
	J = ar
	c = as
U:
	bD = m.G1
	if bD == 0 {
		goto V
	}
	V = H
	W = J
W:
	bF = m.G1
	ay = 0
	if base.B2i32(bF == ay)|base.B2i32(at == ay) != 0 {
		goto X
	}
	X = W
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
aa:
	Y = X
c:
	bL = m.G1
	if bL == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bV = m.G1
	if bV == 1 {
		p = k
		q = j
		r = f
		s = l
		t = 2
		goto a
	}
	Z = az
	goto A
P:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 24
	bn = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	br = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(n)+20))
	h = bo
	H = bp
	T = bq
	I = br
	ar = bt
	as = bs
	goto Q
ac:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = W
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 24
	az = 0
	goto d
R:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	at = bA
	goto S
T:
	bC = m.G0
	au = bC - 32
	m.G0 = au
	J = base.B2i32(h == 0)
	c = au
	goto U
V:
	if J == 0 {
		goto ad
	}
	aw = J
ae:
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	bE = 520
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bE)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4155
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ax
	if h != 0 {
		goto af
	}
	U = ax
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	V = c + 4
	W = aw
	goto W
ad:
	av = -1
	if H <= 0 {
		Y = av
		goto c
	}
	aw = av
	goto ae
af:
	U = H - 1
	goto ag
X:
	m.StepsLeft = b - 1
	bG = Fn7443(m, V, T, I)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto ac
	}
	X = bG
	goto Y
Z:
	if h == 0 {
		Y = X
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(bK)
	goto aa
ab:
	m.G0 = c + 32
	az = Y
	goto d
B:
	aA = k
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 8010277
	L = d + 16
	goto F
G:
	m.StepsLeft = b - 1
	bZ = Fn377(m, L, z)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		p = L
		q = j
		r = K
		s = l
		t = 3
		goto a
	}
	N = bZ
	goto H
I:
	ab = 0
	b2 = m.G1
	if b2 == 2 {
		goto ah
	}
	ad = j
	e = N
	aB = ab
ai:
	ca = m.G1
	if ca == 2 {
		goto aj
	}
	ae = ab
ak:
	ch = m.G1
	if ch == 0 {
		goto al
	}
	aC = ab
	O = aB
am:
	cj = m.G1
	if cj == 0 {
		goto an
	}
ao:
	cl = m.G1
	aD = 0
	if base.B2i32(cl == aD)|base.B2i32(ae == aD) != 0 {
		goto ap
	}
	ag = e
aq:
	co = m.G1
	if co == 0 {
		goto ar
	}
as:
	P = ag
at:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(ae == 1) != 0 {
		goto au
	}
	aF = P
av:
	cs = m.G1
	if cs == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cC = m.G1
	if cC == 1 {
		p = N
		q = j
		r = K
		s = l
		t = 4
		goto a
	}
	ai = aI
	goto J
ah:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ad = b7
	e = b8
	aB = b9
	goto ai
f:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aH
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = O
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 12
	aI = 0
	goto e
aj:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ae = cg
	goto ak
al:
	ci = m.G0
	af = ci - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = e
	aC = base.B2i32(e == 0)
	O = af
	goto am
an:
	if aC != 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if ck&31 == 5 {
		P = e
		goto at
	}
g:
	goto ao
ap:
	m.StepsLeft = b - 1
	cm = Fn6094(m, e, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aG = e
		aH = 0
		goto f
	}
	ag = cm
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ag
	goto as
au:
	m.StepsLeft = b - 1
	cq = Fn7633(m, ad, P)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cr = m.G1
	if cr == aE {
		aG = P
		aH = aE
		goto f
	}
	aF = cq
	goto av
aw:
	m.G0 = O + 16
	aI = aF
	goto e
K:
	m.G0 = d + 48
	m.StepsLeft = b
	return ai
M:
	aM = 1
	m.StepsLeft = b - 1
	Fn8601(m, aj, 0, aM)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == aM {
		p = aj
		q = aJ
		r = aK
		s = aL
		t = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn399(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, ab, ac, ad, ae, af, f, ag, ah, ai, aj, ak, al, b, e, v int32
	var H, I, h, am, an, ao, ap, aq, ar, as, l, at, au, J, w, d int32
	var av, aw, K, L, N, x, O, ax, ay, n, i, az, P, Q, aA, aB int32
	var o, aC, aD, R, S, aE, aF, T, p, j, aG, U, q, r, aH, y int32
	var aI, aJ, s, aK, V, W, z, aL, X, aM, aN, A, aO, t, u, Y int32
	var aP, Z, aa, aQ, B, C, D, E, F, aR, aS, aT, aU, aV, aW, g int32
	var aX, aY, aZ int32
	var a0, G float64
	k = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	b = l0
	e = l1
	G = l2
	v = l3
	H = k
	I = k
	h = k
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	l = k
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	w = H
	d = I
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	n = w
	i = h
l:
	az = m.G1
	P = 0
	if base.B2i32(az == P)|base.B2i32(l == P) != 0 {
		goto m
	}
	o = n
n:
	aC = m.G1
	if aC == 0 {
		goto o
	}
	R = o
	S = i
p:
	aE = m.G1
	if aE == 0 {
		goto q
	}
	T = R
r:
	p = T
	j = S
a:
	aG = m.G1
	if aG == 0 {
		goto s
	}
	q = b
	r = p
t:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	s = q
v:
	aK = m.G1
	if aK == 0 {
		goto w
	}
	z = e
x:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	A = s
z:
	aO = m.G1
	if aO == 0 {
		aa = A
		goto A
	}
	t = A
	u = z
b:
	Y = 1
	aP = m.G1
	if aP != 0 {
		goto B
	}
	Z = u<<(uint(Y)%32) | Y
C:
	aa = Z
A:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
E:
	m.StepsLeft = c
	return
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 32
	af = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+28))
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = ag
	e = al
	G = a0
	v = ah
	H = ai
	I = aj
	h = ak
	goto f
c:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = F
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = E
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 32
	m.StepsLeft = c
	return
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
	J = au - 48
	m.G0 = J
	w = base.B2i32(b == 0)
	d = J
	goto j
k:
	if w != 0 {
		goto d
	}
	if b&3 != 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	N = aw & 31
F:
	x = N - 10
	switch x {
	case 0:
		p = x
		j = h
		goto a
	default:
	case 5:
		goto G
	case 11:
		R = x
		S = h
		goto p
	}
H:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	n = ay
	i = d + 32
	goto l
G:
	O = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ax = base.B2i32(O == 1)
	if O == 1 {
		t = b
		u = e
		goto b
	}
	p = ax
	j = h
	goto a
d:
	K = base.I32_rotl(b, int32(31))
	if int32(1)<<(uint(K)%32)&43 != 0 {
		goto I
	}
	L = 0
J:
	if L != 0 {
		goto H
	}
	N = b&1 | 20
	goto F
I:
	L = base.B2i32(uint32(K) <= 5)
	goto J
m:
	Q = 1
	m.StepsLeft = c - 1
	aA = Fn8625(m, b, n, Q, i)
	a = m.M
	c = m.StepsLeft
	aB = m.G1
	if aB == Q {
		B = b
		C = e
		D = n
		E = i
		F = 0
		goto c
	}
	o = aA
	goto n
o:
	aD = base.B2i32(o == 0)
	if o == 0 {
		p = aD
		j = i
		goto a
	}
	t = b
	u = e
	goto b
q:
	aF = base.B2i32(uint32(b) < 2)
	if uint32(b) < 2 {
		t = b
		u = e
		goto b
	}
	T = aF
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	if base.F64_lt(G, float64(0)) != 0 {
		goto K
	}
	U = 1168777
L:
	q = U
	r = d + 16
	goto t
K:
	U = 1168801
	goto L
u:
	y = 1
	m.StepsLeft = c - 1
	aI = Fn8625(m, q, 42, y, r)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == y {
		B = q
		C = e
		D = r
		E = j
		F = y
		goto c
	}
	s = aI
	goto v
w:
	V = 1
	W = e<<(uint(V)%32) | V
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	z = W
	goto x
y:
	X = 1
	m.StepsLeft = c - 1
	aM = Fn8625(m, s, 43, X, d)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == X {
		B = s
		C = z
		D = r
		E = j
		F = 2
		goto c
	}
	A = aM
	goto z
B:
	Z = t
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	m.G0 = d + 48
	goto E
}
func Fn467(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aA, aB, aC, aD, aE, g, aF, aG, aH, aI, aJ, n, T, U, x int32
	var V, aK, aL, aM, aN, aO, aP, aQ, y, aR, aS, z, o, p, c, aT int32
	var W, X, Y, aU, aV, A, aW, aX, Z, B, e, C, aY, aa, h, D int32
	var q, aZ, ab, r, ac, E, ad, ae, a0, af, F, G, s, H, ag, I int32
	var J, t, a1, i, u, K, ah, L, N, ai, aj, a2, O, a3, a4, a5 int32
	var a6, a7, P, a8, a9, ba, j, ak, al, bb, bc, bd, be, bf, bg, bh int32
	var am, bi, an, bj, v, w, bk, ao, Q, bl, bm, d, bn, R, ap, bo int32
	var aq, ar, bp, bq, br, bs, bt, bu, S, bv, bw, bx, as, at, by, au int32
	var k, bz, av, aw, ax, ay, az, bA, bB, bC, bD, bE, bF, l, bG, bH int32
	var bI int32
	f = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	n = l0
	T = f
	U = f
	x = f
	V = f
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	y = f
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	o = T
	p = U
	c = V
j:
	aT = m.G1
	W = 0
	if base.B2i32(aT == W)|base.B2i32(y == W) != 0 {
		goto k
	}
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	B = n
	e = p
	C = x
n:
	aY = m.G1
	if aY == 0 {
		goto o
	}
	L = B
	N = o
	ai = e
	aj = C
p:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(y == 1) != 0 {
		goto q
	}
	au = N
r:
	k = au
a:
	bz = m.G1
	if bz == 0 {
		goto s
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
	g = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = aF
	T = aG
	U = aJ
	x = aH
	V = aI
	goto f
c:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = az
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 20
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
	y = aQ
	goto h
i:
	aS = m.G0
	z = aS - 16
	m.G0 = z
	o = 1
	p = z + 8
	c = z
	goto j
k:
	X = 0
	Y = 1
	m.StepsLeft = b - 1
	Fn520(m, p, n, X, Y)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == Y {
		av = n
		aw = o
		ax = p
		ay = x
		az = X
		goto c
	}
	goto l
m:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(A)+12)))
	Z = aX + 3
	B = Z
	e = A
	C = base.B2i32(6 < uint32(Z&65535))
	goto n
o:
	if base.B2i32(C == 0)&(int32(base.Ui32(int32(93))>>(uint(B)%32))&1) != 0 {
		k = o
		goto a
	}
	aa = 1
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 0 < h {
		goto t
	}
	if h == 0 {
		k = aa
		goto a
	}
	r = h
u:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ac == 0 {
		goto v
	}
	E = ac
	ad = 9
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = ad - 1
	a0 = base.I32_div_u_s(E, int32(10))
	if 9 < uint32(E) {
		E = a0
		ad = ae
		goto w
	}
	af = ae
x:
	F = *(*int32)(unsafe.Add(a, uint32(e+12+r<<2)))
	G = base.I32_rem_u_s(F, int32(10))
	s = 0
	if F == s {
		i = s
		u = G
		goto b
	}
	if G != 0 {
		i = s
		u = G
		goto b
	}
	H = F
	ag = s
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = ag - 1
	J = 10
	t = base.I32_div_u_s(H, J)
	a1 = base.I32_rem_u_s(t, J)
	if uint32(H) < uint32(J) {
		i = I
		u = t
		goto b
	}
	if a1 == 0 {
		H = t
		ag = I
		goto y
	}
	i = I
	u = t
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	K = i + (r*9 - af)
	if 0 <= K+1073741824 {
		goto z
	}
	L = K
	N = i
	ai = u
	aj = r
	goto p
t:
	D = e + h<<2 + 12
	q = h
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aZ != 0 {
		r = q
		goto u
	}
	ab = 1
	if ab < q {
		D = D - 4
		q = q - ab
		goto A
	}
	k = aa
	goto a
v:
	af = 9
	goto x
z:
	ah = 1
	k = K<<(uint(ah)%32) | ah
	goto a
q:
	O = 0
	a3 = m.G1
	if a3 == 2 {
		goto B
	}
	j = L
	ak = O
	al = O
C:
	bb = m.G1
	if bb == 2 {
		goto D
	}
	am = O
E:
	bi = m.G1
	if bi == 0 {
		goto F
	}
	v = ak
	w = al
G:
	bk = m.G1
	ao = 0
	if base.B2i32(bk == ao)|base.B2i32(am == ao) != 0 {
		goto H
	}
	d = v
I:
	bn = m.G1
	if bn == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = 1
	by = m.G1
	if by == at {
		av = L
		aw = N
		ax = ai
		ay = aj
		az = at
		goto c
	}
	au = as
	goto r
B:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 12
	a7 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(P)+8))
	j = a8
	ak = a9
	al = ba
	goto C
K:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = w
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 12
	as = 0
	goto d
D:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	am = bh
	goto E
F:
	an = j >> 31
	bj = *(*int32)(unsafe.Add(a, _consts[5]))
	v = bj
	w = an ^ j - an
	goto G
H:
	Q = 1
	m.StepsLeft = b - 1
	bl = Fn3252(m, v, Q, Q)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == Q {
		goto K
	}
	d = bl
	goto I
J:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if R&16384 != 0 {
		goto L
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = w
	aq = R
	ar = 1
M:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ar
	if j < 0 {
		goto N
	}
O:
	as = d
	goto d
L:
	ap = R&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = ap
	ar = w
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = aq & -8193
	goto O
s:
	m.G0 = c + 16
	m.StepsLeft = b
	return k
}
func Fn581(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, au, av, aw, ax, ay, g, az, aA, aB, aC, aD, aE, c, J, U int32
	var V, h, K, aF, aG, aH, aI, aJ, aK, aL, i, aM, W, L, X, o int32
	var w, aN, Y, N, aO, Z, aa, x, j, e, aP, ab, aQ, aR, d, aS int32
	var k, aT, aU, ac, ad, O, y, p, aV, z, P, Q, aW, ae, aX, aY int32
	var af, aZ, ag, a0, ah, q, A, a1, R, a2, a3, a4, a5, a6, ai, a7 int32
	var a8, B, aj, a9, ba, bb, bc, bd, be, bf, ak, bg, al, f, am, bh int32
	var bi, bj, an, bk, bl, S, bm, ao, bn, bo, bp, bq, br, bs, bt, ap int32
	var bu, bv, bw, aq, bx, ar, by, T, as, bz, bA, bB, at, bC, C, D int32
	var E, bD, bE, bF, F, G, H, I, bG, bH, bI, r, s, t, u, v int32
	var bJ, bK, bL, bM, bN, bO, l, bP, bQ, bR int32
	n = 0
	au = m.G1
	if au == 2 {
		goto g
	}
	c = l0
	J = l1
	U = n
	V = n
	h = n
	K = n
h:
	aF = m.G1
	if aF == 2 {
		goto i
	}
	i = n
j:
	aM = m.G1
	if aM == 0 {
		goto k
	}
	x = J
	j = U
	e = V
l:
	aP = m.G1
	ab = 0
	if base.B2i32(aP == ab)|base.B2i32(i == ab) != 0 {
		goto m
	}
	d = K
n:
	aS = m.G1
	if aS != 0 {
		goto o
	}
	k = base.B2i32(c == 0)
p:
	aT = m.G1
	if aT == 0 {
		goto q
	}
	O = k
	y = j
	p = h
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	Q = O
t:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	aY = m.G1
	if aY == 0 {
		goto w
	}
	af = Q
x:
	aZ = m.G1
	if aZ == 0 {
		goto y
	}
	q = af
	A = y
z:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	ar = A
B:
	by = m.G1
	if by == 0 {
		goto C
	}
	C = ar
	D = p
	E = d
D:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
F:
	bF = m.G1
	if bF == 0 {
		goto G
	}
	F = q
	G = C
	H = D
	I = E
c:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
I:
	bI = m.G1
	if bI == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = az
	J = aE
	U = aA
	V = aB
	h = aC
	K = aD
	goto h
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = v
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = u
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 24
	m.StepsLeft = b
	return 0
i:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	i = aL
	goto j
k:
	W = m.G0
	L = W - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = J
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	o = c + 4
b:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if w == 0 {
		goto K
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if aN&8220 != 0 {
		goto L
	}
	Z = w
M:
	aa = Z
N:
	x = aa
	j = W
	e = L
	goto l
d:
	switch c {
	case 0:
		o = 18725124
		goto b
	default:
	case 2:
		goto O
	case 6:
		goto P
	}
	if c&1 != 0 {
		goto Q
	}
	X = 18726620
R:
	o = X
	goto b
P:
	o = 18725120
	goto b
O:
	o = 18725116
	goto b
Q:
	X = 18725052
	goto R
K:
	aa = 0
	goto N
L:
	Y = w
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if aO&8220 != 0 {
		Y = N
		goto S
	}
	Z = N
	goto M
m:
	m.StepsLeft = b - 1
	aQ = Fn586(m, x)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		r = x
		s = j
		t = h
		u = K
		v = 0
		goto a
	}
	d = aQ
	goto n
o:
	k = x
	goto p
q:
	if k != 0 {
		F = k
		G = j
		H = h
		I = d
		goto c
	}
	if c&3 != 0 {
		F = k
		G = j
		H = h
		I = d
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&31 != 12 {
		F = k
		G = j
		H = h
		I = d
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = ac & -2
	O = ad
	y = ad
	p = ac
	goto r
s:
	z = O
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 17213280 {
		af = z
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if P != 0 {
		z = P
		goto T
	}
	Q = P
	goto t
u:
	m.StepsLeft = b - 1
	Fn4019(m, y, 17213280)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aX = m.G1
	if aX == ae {
		r = Q
		s = y
		t = p
		u = d
		v = ae
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ag = c + 20
	if p&1 != 0 {
		goto U
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = a0
V:
	q = ah
	A = e + 12
	goto z
U:
	ah = ag
	goto V
A:
	R = 0
	a2 = m.G1
	if a2 == 2 {
		goto W
	}
	B = A
	aj = R
X:
	a9 = m.G1
	if a9 == 2 {
		goto Y
	}
	ak = R
Z:
	bg = m.G1
	if bg == 0 {
		goto aa
	}
	f = aj
	am = R
ab:
	bh = m.G1
	if bh == 0 {
		goto ac
	}
ad:
	bj = m.G1
	an = 0
	if base.B2i32(bj == an)|base.B2i32(ak == an) != 0 {
		goto ae
	}
	S = f
af:
	bm = m.G1
	if bm == 0 {
		goto ag
	}
ah:
	ao = S
ai:
	bn = m.G1
	if bn == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bx = m.G1
	if bx == 1 {
		r = q
		s = A
		t = p
		u = d
		v = 2
		goto a
	}
	ar = aq
	goto B
W:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	B = a7
	aj = a8
	goto X
ak:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = B
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = f
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	aq = 0
	goto e
Y:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ak = bf
	goto Z
aa:
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	f = al
	am = base.B2i32(al == 0)
	goto ab
ac:
	if am != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if bi&31 == 5 {
		ao = f
		goto ai
	}
f:
	goto ad
ae:
	m.StepsLeft = b - 1
	bk = Fn6094(m, f, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto ak
	}
	S = bk
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(B))) = S
	goto ah
aj:
	aq = ao
	goto e
C:
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = T + 16
	bz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if bA&32 != 0 {
		goto al
	}
	at = as
am:
	bC = *(*int32)(unsafe.Add(a, uint32(T)+12))
	C = at
	D = bC
	E = bz
	goto D
al:
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bB
	goto am
E:
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32, int32))(m, q, C, D)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		r = q
		s = C
		t = D
		u = E
		v = 3
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	m.G0 = e + 16
	m.StepsLeft = b
	return c
H:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16787299)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		r = F
		s = G
		t = H
		u = I
		v = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn591(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, Z, aa, ab, ac, ad, g, ae, af, ag, ah, b, v, w, x, ai int32
	var aj, ak, al, am, an, ao, n, ap, y, z, A, aq, o, d, ar, h int32
	var as, at, B, au, e, p, av, C, aw, D, ax, ay, i, az, q, aA int32
	var aB, E, aC, F, G, H, aD, I, J, K, j, L, aE, aF, N, O int32
	var r, aG, aH, aI, P, k, Q, R, aJ, aK, S, aL, s, aM, aN, T int32
	var t, aO, U, V, aP, aQ, u, aR, aS, W, X, Y, aT, aU, aV, aW int32
	var aX, aY, l, aZ, a0, a1 int32
	f = 0
	Z = m.G1
	if Z == 2 {
		goto g
	}
	b = l0
	v = f
	w = f
	x = f
h:
	ai = m.G1
	if ai == 2 {
		goto i
	}
	n = f
j:
	ap = m.G1
	if ap == 0 {
		goto k
	}
	o = v
	d = w
l:
	ar = m.G1
	if ar == 0 {
		goto m
	}
	e = o
	p = x
n:
	av = m.G1
	if e != 0 {
		goto o
	}
	C = 1
p:
	if C == 0 {
		q = e
		goto b
	}
	aw = m.G1
	D = 0
	if base.B2i32(aw == D)|base.B2i32(n == D) != 0 {
		goto q
	}
	i = e
r:
	az = m.G1
	if az == 0 {
		goto s
	}
	q = i
b:
	aA = m.G1
	if aA == 0 {
		goto t
	}
	J = q
	K = p
u:
	j = J
	L = K
v:
	aE = m.G1
	if aE == 0 {
		goto w
	}
	N = j
x:
	O = N
	r = L
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aG = m.G1
	aH = m.G1
	if aH != 0 {
		goto z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k = P
	Q = base.B2i32(uint32(P+5) < uint32(aI))
A:
	if Q != 0 {
		goto B
	}
	R = 1
C:
	if R != 0 {
		goto D
	}
	t = k
E:
	aO = m.G1
	if aO == 0 {
		goto F
	}
a:
	aS = m.G1
	if aS == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = ae
	v = ah
	w = af
	x = ag
	goto h
c:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = Y
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = X
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 16
	m.StepsLeft = c
	return 0
i:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	n = ao
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	z = 0
	if z < y {
		goto H
	}
	A = z
I:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+176))
	o = base.B2i32(aq == 0)
	d = A
	goto l
H:
	A = y
	goto I
m:
	if o != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if d < h {
		goto d
	}
	as = base.B2i32(h != d)
	if h != d {
		j = h
		L = as
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if at != 0 {
		goto a
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e = base.B2i32(uint32(au+5) < uint32(B))
	p = B
	goto n
o:
	C = av
	goto p
q:
	m.StepsLeft = c - 1
	ax = Fn1228(m, b)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		W = e
		X = p
		Y = 0
		goto c
	}
	i = ax
	goto r
s:
	if i != 0 {
		q = i
		goto b
	}
	m.StepsLeft = c
	return 0
t:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	switch aB - 1 {
	case 0:
		F = 13
		goto e
	case 1:
		goto f
	case 2:
		goto J
	default:
	}
K:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = H
	aD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	I = aD + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = I
	J = H
	K = I
	goto u
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 1
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(F)
	goto K
f:
	F = 10
	goto e
J:
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 1
	aC = 13
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aC)
	goto f
w:
	aF = base.B2i32(d <= j)
	if d <= j {
		goto a
	}
	N = aF
	goto x
z:
	k = O
	Q = r
	goto A
B:
	R = aG
	goto C
D:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(n == 1) != 0 {
		goto L
	}
	s = k
M:
	aM = m.G1
	if aM != 0 {
		goto N
	}
	if s == 0 {
		goto O
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	T = aN
P:
	t = T
	goto E
L:
	m.StepsLeft = c - 1
	aK = Fn1228(m, b)
	a = m.M
	c = m.StepsLeft
	S = 1
	aL = m.G1
	if aL == S {
		W = k
		X = r
		Y = S
		goto c
	}
	s = aK
	goto M
N:
	T = s
	goto P
O:
	m.StepsLeft = c
	return 0
F:
	U = 1
	V = t + U
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	aP = 32
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	u = aQ + U
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u
	aR = base.B2i32(u < d)
	if u < d {
		O = aR
		r = V
		goto y
	}
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = 4294967297
	m.StepsLeft = c
	return 1
}
func Fn991(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var q, R, S, T, U, V, W, X, Y, r, u, h, v, Z, w, aa int32
	var x, i, y, c, z, j, A, k, B, d, C, ab, ac, ad, at, ae int32
	var af, ag, ah, s, D, g, E, l, F, ai, G, H, I, e, J, n int32
	var K, f, L, o, N, aj, O, ak, p, t, al, au, av, am, P, Q int32
	var an, ao, aw, ap, aq, ar, as int32
	q = l0 + 40
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = T
	v = 0
	w = R
	x = V
	y = W
	z = S
	A = U
	B = X
	C = Y
	r = u
	h = v
	Z = w
	aa = x
	i = y
	c = z
	j = A
	k = B
	d = C
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		ab = *(*int32)(unsafe.Add(a, uint32(l1+h)))
		ac = 16711935
		ad = base.I32_rotr(ab&ac, int32(8)) | base.I32_rotr(ab, int32(24))&ac
		*(*int32)(unsafe.Add(a, uint32(l0+h+40))) = ad
		at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
		ae = at + (aa + (base.I32_rotl(c, int32(26)) ^ base.I32_rotl(c, int32(21)) ^ base.I32_rotl(c, int32(7))) + (j ^ (j^r)&c) + ad)
		af = ae + (base.I32_rotl(d, int32(30)) ^ base.I32_rotl(d, int32(19)) ^ base.I32_rotl(d, int32(10)) + (d&(k^i) ^ i&k))
		ag = Z + ae
		ah = h + 4
		if ah != 64 {
			u = c
			v = ah
			w = i
			x = j
			y = k
			z = ag
			A = r
			B = d
			C = af
			r = u
			h = v
			Z = w
			aa = x
			i = y
			c = z
			j = A
			k = B
			d = C
			continue
		}
		break
		break
	}
	D = c
	E = 30
	F = d
	G = j
	I = 17313232
	J = ag
	K = r
	L = af
	N = k
	O = i
	s = D
	g = E
	l = F
	ai = G
	H = I
	e = J
	n = K
	f = L
	o = N
	aj = O
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		ak = 14
		p = 15
		t = 2
		al = q + (g-ak)&p<<(uint(t)%32)
		au = *(*int32)(unsafe.Add(a, uint32(al)))
		av = *(*int32)(unsafe.Add(a, uint32(q+(g-5)&p<<(uint(t)%32))))
		am = 13
		P = *(*int32)(unsafe.Add(a, uint32(q+(g-am)&p<<(uint(t)%32))))
		Q = *(*int32)(unsafe.Add(a, uint32(q+g&p<<(uint(t)%32))))
		an = 10
		ao = au + (av + (base.I32_rotl(P, int32(25)) ^ base.I32_rotl(P, ak) ^ int32(uint32(P)>>3)) + (base.I32_rotl(Q, p) ^ base.I32_rotl(Q, am) ^ int32(uint32(Q)>>(uint(an)%32))))
		*(*int32)(unsafe.Add(a, uint32(al))) = ao
		aw = *(*int32)(unsafe.Add(a, uint32(H)))
		ap = aw + (ai + (base.I32_rotl(e, int32(26)) ^ base.I32_rotl(e, int32(21)) ^ base.I32_rotl(e, int32(7))) + (n ^ (n^s)&e)) + ao
		aq = base.I32_rotl(f, int32(30)) ^ base.I32_rotl(f, int32(19)) ^ base.I32_rotl(f, an) + (f&(l^o) ^ l&o) + ap
		ar = ap + aj
		as = g + 1
		if as != 78 {
			D = e
			E = as
			F = f
			G = n
			I = H + 4
			J = ar
			K = s
			L = aq
			N = l
			O = o
			s = D
			g = E
			l = F
			ai = G
			H = I
			e = J
			n = K
			f = L
			o = N
			aj = O
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n + V
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s + U
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + T
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ar + S
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + R
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l + W
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + X
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq + Y
	m.StepsLeft = b
	return
}
func Fn1021(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bg, bh, bi, bj, bk, B, bl, bm, bn, bo, c, C, Y, j, bp int32
	var bq, br, bs, bt, bu, bv, i, bw, av, bx, by, d, bz, k, bA, Z int32
	var aa, v, D, bB, aw, bC, ax, bD, bE, E, bF, bG, bH, bI, bJ, F int32
	var bK, bL, bM, bN, g, l, w, ay, bO, bP, bQ, bR, bS, bT, bU, ab int32
	var bV, n, bW, bX, az, aA, aB, G, H, bY, ac, aC, bZ, aD, b0, b1 int32
	var b2, aE, b3, aF, I, J, b4, b5, ad, b6, aG, b7, b8, aH, aI, aJ int32
	var aK, b9, ca, cb, cc, cd, ce, K, cf, cg, ch, aL, ci, e, cj, aM int32
	var ae, ck, L, cl, cm, cn, co, cp, N, cq, cr, cs, ct, h, o, x int32
	var aN, cu, cv, cw, cx, cy, cz, cA, af, cB, p, cC, cD, aO, aP, aQ int32
	var O, P, cE, ag, aR, cF, aS, cG, cH, cI, aT, cJ, aU, Q, R, cK int32
	var cL, ah, cM, aV, cN, cO, aW, aX, aY, aZ, cP, cQ, cR, cS, cT, cU int32
	var S, cV, cW, cX, a0, cY, f, cZ, a1, a2, c0, ai, c1, a3, aj, ak int32
	var a4, c2, y, c3, c4, T, c5, al, c6, am, a5, an, a6, c7, U, c8 int32
	var ao, c9, da, a7, ap, db, aq, a8, ar, a9, dc, V, dd, as, de, df int32
	var ba, dg, at, dh, di, bb, bc, bd, dj, z, A, dk, dl, dm, be, bf int32
	var dn, do, au, dp, dq, dr, q, r, s, t, u, ds, dt, du, dv, dw int32
	var dx, W, dy, dz, dA int32
	X = 0
	bg = m.G1
	if bg == 2 {
		goto n
	}
	c = l0
	C = l1
	Y = X
	j = X
o:
	bp = m.G1
	if bp == 2 {
		goto p
	}
	i = X
q:
	bw = m.G1
	av = 0
	if base.B2i32(bw == av)|base.B2i32(i == av) != 0 {
		goto r
	}
	d = C
s:
	bz = m.G1
	if bz != 0 {
		goto t
	}
	k = base.B2i32(c == d)
u:
	bA = m.G1
	if bA == 0 {
		goto v
	}
	v = k
	D = j
w:
	bB = m.G1
	if v != 0 {
		goto x
	}
	aw = 1
y:
	if aw != 0 {
		goto z
	}
A:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	e = v
C:
	cj = m.G1
	if cj == 0 {
		goto D
	}
	ae = D
E:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
	f = ae
G:
	cZ = m.G1
	if cZ == 0 {
		goto H
	}
	bb = f
I:
	bc = e
	bd = bb
J:
	dj = m.G1
	if dj == 0 {
		goto K
	}
	z = bc
	A = bd
c:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
M:
	dm = m.G1
	if dm == 0 {
		goto N
	}
	be = z
	bf = A
O:
	dn = m.G1
	if dn == 0 {
		goto P
	}
	au = c
Q:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
S:
	dr = m.G1
	if dr == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 16
	bk = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	bm = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = bl
	C = bo
	Y = bm
	j = bn
	goto o
a:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = u
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(W))) = q
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = t
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	m.StepsLeft = b
	return 0
p:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	i = bv
	goto q
r:
	m.StepsLeft = b - 1
	bx = Fn6092(m, C, 12, 16922954, 16836813)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		q = c
		r = C
		s = Y
		t = j
		u = 0
		goto a
	}
	d = bx
	goto s
t:
	k = Y
	goto u
v:
	if k != 0 {
		bc = k
		bd = j
		goto J
	}
	if c == 0 {
		z = k
		A = j
		goto c
	}
	if c&3 != 0 {
		z = k
		A = j
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = Z & 2048
	if aa != 0 {
		z = Z
		A = aa
		goto c
	}
	v = base.B2i32(Z&16415 != 16389)
	D = aa
	goto w
x:
	aw = bB
	goto y
z:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 1) != 0 {
		goto U
	}
V:
	goto A
U:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bD = m.G1
	if bD == ax {
		q = c
		r = d
		s = v
		t = D
		u = ax
		goto a
	}
	goto V
B:
	E = 0
	bF = m.G1
	if bF == 2 {
		goto W
	}
	g = d
	l = 17317276
	w = E
	ay = E
X:
	bO = m.G1
	if bO == 2 {
		goto Y
	}
	ab = E
Z:
	bV = m.G1
	if bV != 0 {
		goto aa
	}
	n = base.B2i32(g == 0)
ab:
	bW = m.G1
	if bW == 0 {
		goto ac
	}
	aB = E
	G = w
	H = n
ad:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
af:
	bZ = m.G1
	aD = 0
	if base.B2i32(bZ == aD)|base.B2i32(ab == aD) != 0 {
		goto ag
	}
ah:
	b1 = m.G1
	if b1 == 0 {
		goto ai
	}
aj:
	b2 = m.G1
	if b2 == 0 {
		goto ak
	}
	I = G
	J = H
d:
	b4 = m.G1
	if b4 == 0 {
		goto al
	}
	ad = l
am:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(ab == 1) != 0 {
		goto an
	}
ao:
	b8 = m.G1
	if b8 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ci = m.G1
	if ci == 1 {
		q = c
		r = d
		s = v
		t = D
		u = 2
		goto a
	}
	e = aL
	goto C
W:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	bL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(F)+12))
	g = bK
	l = bL
	w = bN
	ay = bM
	goto X
h:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aK
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aI
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
	aL = 0
	goto g
Y:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ab = bU
	goto Z
aa:
	n = ay
	goto ab
ac:
	if n != 0 {
		I = w
		J = n
		goto d
	}
	if g&3 != 0 {
		I = w
		J = n
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if bX&31 != 12 {
		I = w
		J = n
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aA = az & -2
	aB = aA
	G = az
	H = aA
	goto ad
ae:
	ac = aB
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == ac {
		goto aj
	}
	aC = *(*int32)(unsafe.Add(a, uint32(ac+52)))
	if aC != 0 {
		ac = aC
		goto aq
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4019(m, H, l)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		aH = l
		aI = G
		aJ = H
		aK = 0
		goto h
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	aE = g + 20
	if G&1 != 0 {
		goto ar
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = b3
as:
	aL = aF
	goto g
ar:
	aF = aE
	goto as
al:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	ad = b5
	goto am
an:
	m.StepsLeft = b - 1
	Fn4020(m, g, ad)
	a = m.M
	b = m.StepsLeft
	aG = 1
	b7 = m.G1
	if b7 == aG {
		aH = ad
		aI = I
		aJ = J
		aK = aG
		goto h
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aM = base.B2i32(e == 0)
	if e == 0 {
		be = e
		bf = aM
		goto O
	}
	ae = aM
	goto E
F:
	L = 0
	cl = m.G1
	if cl == 2 {
		goto at
	}
	h = c
	o = 17317276
	x = L
	aN = L
au:
	cu = m.G1
	if cu == 2 {
		goto av
	}
	af = L
aw:
	cB = m.G1
	if cB != 0 {
		goto ax
	}
	p = base.B2i32(h == 0)
ay:
	cC = m.G1
	if cC == 0 {
		goto az
	}
	aQ = L
	O = x
	P = p
aA:
	cE = m.G1
	if cE == 0 {
		goto aB
	}
aC:
	cF = m.G1
	aS = 0
	if base.B2i32(cF == aS)|base.B2i32(af == aS) != 0 {
		goto aD
	}
aE:
	cH = m.G1
	if cH == 0 {
		goto aF
	}
aG:
	cI = m.G1
	if cI == 0 {
		goto aH
	}
	Q = O
	R = P
e:
	cK = m.G1
	if cK == 0 {
		goto aI
	}
	ah = o
aJ:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(af == 1) != 0 {
		goto aK
	}
aL:
	cO = m.G1
	if cO == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cY = m.G1
	if cY == 1 {
		q = c
		r = d
		s = e
		t = ae
		u = 3
		goto a
	}
	f = a0
	goto G
at:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(N)))
	cr = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(N)+12))
	h = cq
	o = cr
	x = ct
	aN = cs
	goto au
j:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aZ
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(S))) = h
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aX
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 16
	a0 = 0
	goto i
av:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	af = cA
	goto aw
ax:
	p = aN
	goto ay
az:
	if p != 0 {
		Q = x
		R = p
		goto e
	}
	if h&3 != 0 {
		Q = x
		R = p
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if cD&31 != 12 {
		Q = x
		R = p
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aP = aO & -2
	aQ = aP
	O = aO
	P = aP
	goto aA
aB:
	ag = aQ
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == ag {
		goto aG
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ag+52)))
	if aR != 0 {
		ag = aR
		goto aN
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4019(m, P, o)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		aW = o
		aX = O
		aY = P
		aZ = 0
		goto j
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	aT = h + 20
	if O&1 != 0 {
		goto aO
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cJ
aP:
	a0 = aU
	goto i
aO:
	aU = aT
	goto aP
aI:
	cL = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = cL
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4020(m, h, ah)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cN = m.G1
	if cN == aV {
		aW = ah
		aX = Q
		aY = R
		aZ = aV
		goto j
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if f == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a1 - a2
	if a1 != a2 {
		goto k
	}
	c0 = m.G0
	ai = c0 - 16
	m.G0 = ai
	if f == 0 {
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[7]))
	if c1 != 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn9849(m, f)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = ai + 16
k:
	al = 0
	c6 = m.G0
	am = c6 - 16
	m.G0 = am
	a5 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a5 == al {
		goto aR
	}
	U = a5
aS:
	if U != 0 {
		goto aT
	}
aU:
	ao = U
l:
	m.StepsLeft = b - 1
	c9 = Fn4448(m, ao)
	a = m.M
	b = m.StepsLeft
	a7 = c9
aV:
	m.StepsLeft = b - 1
	Fn4543(m, a7, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = am + 16
	ap = 0
	db = m.G0
	aq = db - 16
	m.G0 = aq
	a8 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a8 == ap {
		goto aW
	}
	V = a8
aX:
	if V != 0 {
		goto aY
	}
aZ:
	as = V
m:
	m.StepsLeft = b - 1
	de = Fn4448(m, as)
	a = m.M
	b = m.StepsLeft
	ba = de
a0:
	m.StepsLeft = b - 1
	Fn4543(m, ba, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = aq + 16
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	at = dg & -196609
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = at | dh&196608
	di = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = di + 1
	bb = at
	goto I
aQ:
	a3 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a3 == 0 {
		goto a1
	}
	y = a3
a2:
	if y == 0 {
		T = y
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[9]))
	if c3 != 0 {
		T = y
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(y+328)))
	m.StepsLeft = b - 1
	Fn4538(m, c4, f)
	a = m.M
	b = m.StepsLeft
	goto f
b:
	m.StepsLeft = b - 1
	c5 = Fn4448(m, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, c5, f)
	a = m.M
	b = m.StepsLeft
	goto f
a1:
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aj
	ak = 0
	if aj == ak {
		T = ak
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if a4 == 0 {
		T = ak
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	y = c2
	goto a2
a3:
	da = *(*int32)(unsafe.Add(a, uint32(U+328)))
	a7 = da
	goto aV
aR:
	an = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = an
	if an == 0 {
		ao = al
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(an+28)))
	if a6 == 0 {
		ao = al
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	U = c7
	goto aS
aT:
	c8 = *(*int32)(unsafe.Add(a, _consts[9]))
	if c8 == 0 {
		goto a3
	}
	goto aU
a4:
	df = *(*int32)(unsafe.Add(a, uint32(V+328)))
	ba = df
	goto a0
aW:
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ar
	if ar == 0 {
		as = ap
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	if a9 == 0 {
		as = ap
		goto m
	}
	dc = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	V = dc
	goto aX
aY:
	dd = *(*int32)(unsafe.Add(a, _consts[9]))
	if dd == 0 {
		goto a4
	}
	goto aZ
K:
	m.StepsLeft = b
	return c
L:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		q = c
		r = d
		s = z
		t = A
		u = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	do = *(*int32)(unsafe.Add(a, _consts[11]))
	au = do
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3993(m, au, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		q = au
		r = d
		s = be
		t = bf
		u = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1110(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bm, bn, bo, bp, bq, j, br, bs, bt, bu, bv, bw, C, d, Z int32
	var aa, w, e, bx, by, bz, bA, bB, bC, bD, g, bE, aw, D, bF, bG int32
	var bH, bI, bJ, E, bK, bL, bM, bN, f, k, x, ax, bO, bP, bQ, bR int32
	var bS, bT, bU, ab, bV, l, bW, bX, ay, az, aA, F, G, bY, ac, aB int32
	var bZ, aC, b0, b1, b2, aD, b3, aE, H, I, b4, b5, ad, b6, aF, b7 int32
	var b8, aG, aH, aI, aJ, b9, ca, cb, cc, cd, ce, J, cf, cg, ch, aK int32
	var ci, c, cj, aL, y, K, ck, L, cl, cm, cn, aM, co, aN, cp, cq int32
	var aO, h, z, cr, cs, aP, aQ, A, i, aR, aS, ct, N, cu, cv, cw int32
	var cx, cy, O, cz, cA, cB, cC, P, ae, aT, aU, cD, cE, cF, cG, cH int32
	var cI, cJ, aV, cK, cL, cM, af, ag, cN, aW, cO, cP, aX, cQ, cR, cS int32
	var cT, cU, cV, cW, Q, cX, cY, cZ, aY, c0, ah, c1, R, c2, ai, c3 int32
	var aZ, a0, a1, c4, c5, a2, S, aj, T, ak, c6, al, c7, c8, c9, da int32
	var db, U, dc, dd, de, df, V, am, a3, a4, dg, dh, di, dj, dk, dl int32
	var dm, a5, dn, do, dp, an, ao, dq, a6, dr, ds, a7, dt, du, dv, dw int32
	var dx, dy, dz, W, dA, dB, dC, a8, dD, a9, ap, B, aq, ar, dE, dF int32
	var X, dG, dH, dI, dJ, dK, dL, ba, dM, dN, as, Y, dO, dP, dQ, dR int32
	var dS, dT, dU, at, dV, bb, dW, dX, au, dY, dZ, bc, d0, bd, be, d1 int32
	var d2, d3, d4, d5, d6, bf, d7, d8, d9, ea, eb, bg, bh, bi, bj, bk int32
	var bl, ec, ed, av, ee, ef, eg, n, o, p, q, r, s, t, eh, ei int32
	var ej, ek, el, em, u, en, eo, ep int32
	_ = dZ
	v = 0
	bm = m.G1
	if bm == 2 {
		goto i
	}
	C = l0
	d = l1
	Z = v
	aa = v
	w = v
	e = v
j:
	bx = m.G1
	if bx == 2 {
		goto k
	}
	g = v
l:
	bE = m.G1
	aw = 0
	if base.B2i32(bE == aw)|base.B2i32(g == aw) != 0 {
		goto m
	}
	c = C
n:
	cj = m.G1
	if cj == 0 {
		goto o
	}
	y = Z
	K = aa
p:
	ck = m.G1
	if ck == 0 {
		goto q
	}
	L = K
r:
	cl = m.G1
	if cl|L == 0 {
		goto s
	}
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	aN = d
u:
	cp = m.G1
	if cp == 0 {
		goto v
	}
	aO = y
w:
	h = aN
	z = aO
x:
	cr = m.G1
	cs = m.G1
	if cs != 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = aP
	i = aQ
	aR = base.B2i32(aQ < aP)
z:
	if aR != 0 {
		goto A
	}
	aS = 1
B:
	if aS != 0 {
		goto C
	}
	R = z
D:
	c2 = m.G1
	if c2 == 0 {
		goto E
	}
	S = h
	aj = R
	T = A
	ak = e
F:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	a9 = aj
H:
	ap = S
	B = a9
	aq = T
	ar = ak
I:
	dE = m.G1
	if dE == 0 {
		goto J
	}
	X = c
K:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
M:
	eb = m.G1
	if eb == 0 {
		goto N
	}
	bg = X
	bh = ap
	bi = B
	bj = aq
	bk = i
	bl = ar
O:
	ec = m.G1
	if ec == 0 {
		goto P
	}
	av = bg
Q:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	eg = m.G1
	if eg == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	C = br
	d = bw
	Z = bs
	aa = bt
	w = bu
	e = bv
	goto j
a:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = t
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 24
	m.StepsLeft = b
	return 0
k:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	g = bD
	goto l
m:
	D = 0
	bF = m.G1
	if bF == 2 {
		goto U
	}
	f = C
	k = 17317340
	x = D
	ax = D
V:
	bO = m.G1
	if bO == 2 {
		goto W
	}
	ab = D
X:
	bV = m.G1
	if bV != 0 {
		goto Y
	}
	l = base.B2i32(f == 0)
Z:
	bW = m.G1
	if bW == 0 {
		goto aa
	}
	aA = D
	F = x
	G = l
ab:
	bY = m.G1
	if bY == 0 {
		goto ac
	}
ad:
	bZ = m.G1
	aC = 0
	if base.B2i32(bZ == aC)|base.B2i32(ab == aC) != 0 {
		goto ae
	}
af:
	b1 = m.G1
	if b1 == 0 {
		goto ag
	}
ah:
	b2 = m.G1
	if b2 == 0 {
		goto ai
	}
	H = F
	I = G
b:
	b4 = m.G1
	if b4 == 0 {
		goto aj
	}
	ad = k
ak:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(ab == 1) != 0 {
		goto al
	}
am:
	b8 = m.G1
	if b8 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ci = m.G1
	if ci == 1 {
		n = C
		o = d
		p = Z
		q = aa
		r = w
		s = e
		t = 0
		goto a
	}
	c = aK
	goto n
U:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	bL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f = bK
	k = bL
	x = bN
	ax = bM
	goto V
d:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aJ
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(J))) = f
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aH
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
	aK = 0
	goto c
W:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ab = bU
	goto X
Y:
	l = ax
	goto Z
aa:
	if l != 0 {
		H = x
		I = l
		goto b
	}
	if f&3 != 0 {
		H = x
		I = l
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if bX&31 != 12 {
		H = x
		I = l
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+16)))
	az = ay & -2
	aA = az
	F = ay
	G = az
	goto ab
ac:
	ac = aA
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == ac {
		goto ah
	}
	aB = *(*int32)(unsafe.Add(a, uint32(ac+52)))
	if aB != 0 {
		ac = aB
		goto ao
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4019(m, G, k)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		aG = k
		aH = F
		aI = G
		aJ = 0
		goto d
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aD = f + 20
	if F&1 != 0 {
		goto ap
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = b3
aq:
	aK = aE
	goto c
ap:
	aE = aD
	goto aq
aj:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = b5
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4020(m, f, ad)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b7 = m.G1
	if b7 == aF {
		aG = ad
		aH = H
		aI = I
		aJ = aF
		goto d
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = aL
	K = base.B2i32(aL == 2)
	goto p
q:
	if K != 0 {
		bg = c
		bh = d
		bi = y
		bj = K
		bk = w
		bl = e
		goto O
	}
	L = base.B2i32(d&1 == 0)
	goto r
s:
	h = d >> 1
	z = y
	goto x
t:
	m.StepsLeft = b - 1
	cn = Fn5901(m, d)
	a = m.M
	b = m.StepsLeft
	aM = 1
	co = m.G1
	if co == aM {
		n = c
		o = d
		p = y
		q = L
		r = w
		s = e
		t = aM
		goto a
	}
	aN = cn
	goto u
v:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = cq
	goto w
y:
	A = L
	i = w
	aR = e
	goto z
A:
	aS = cr
	goto B
C:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(g == 2) != 0 {
		goto ar
	}
	ah = z
as:
	c1 = m.G1
	if c1 == 0 {
		ap = h
		B = ah
		aq = A
		ar = e
		goto I
	}
	R = ah
	goto D
ar:
	N = 0
	cu = m.G1
	if cu == 2 {
		goto at
	}
	P = 17013876
	ae = N
	aT = N
	aU = N
au:
	cD = m.G1
	if cD == 2 {
		goto av
	}
	aV = N
aw:
	cK = m.G1
	if cK == 0 {
		goto ax
	}
	af = aT
	ag = aU
ay:
	cN = m.G1
	aW = 0
	if base.B2i32(cN == aW)|base.B2i32(aV == aW) != 0 {
		goto az
	}
	aX = P
aA:
	cQ = m.G1
	if cQ == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c0 = m.G1
	if c0 == 1 {
		n = c
		o = h
		p = z
		q = A
		r = i
		s = e
		t = 2
		goto a
	}
	ah = aY
	goto as
at:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(O)))
	cA = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = cz
	ae = cA
	aT = cC
	aU = cB
	goto au
aC:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = af
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 16
	aY = 0
	goto e
av:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aV = cJ
	goto aw
ax:
	cL = *(*int32)(unsafe.Add(a, _consts[12]))
	cM = *(*int32)(unsafe.Add(a, _consts[0]))
	af = cM
	ag = cL
	goto ay
az:
	m.StepsLeft = b - 1
	cO = Fn7527(m, af, P, ae, ag)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto aC
	}
	aX = cO
	goto aA
aB:
	aY = aX
	goto e
E:
	ai = A - i
	c3 = base.B2i32(h < ai)
	if h < ai {
		goto aD
	}
	aZ = ai
aE:
	a0 = R + 16
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	c4 = base.B2i32(a1&32 == 0)
	if a1&32 == 0 {
		goto aF
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = c5
aG:
	S = a2 + i
	aj = c4
	T = aZ
	ak = c3
	goto F
aD:
	aZ = h
	goto aE
aF:
	a2 = a0
	goto aG
G:
	al = 0
	c7 = m.G1
	if c7 == 2 {
		goto aH
	}
	V = S
	am = T
	a3 = al
	a4 = al
aI:
	dg = m.G1
	if dg == 2 {
		goto aJ
	}
	a5 = al
aK:
	dn = m.G1
	if dn == 0 {
		goto aL
	}
	an = a3
	ao = a4
aM:
	dq = m.G1
	a6 = 0
	if base.B2i32(dq == a6)|base.B2i32(a5 == a6) != 0 {
		goto aN
	}
	a7 = V
aO:
	dt = m.G1
	if dt == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dD = m.G1
	if dD == 1 {
		n = c
		o = S
		p = aj
		q = T
		r = i
		s = ak
		t = 3
		goto a
	}
	a9 = a8
	goto H
aH:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(U)))
	dd = *(*int32)(unsafe.Add(a, uint32(U)+4))
	de = *(*int32)(unsafe.Add(a, uint32(U)+8))
	df = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = dc
	am = dd
	a3 = df
	a4 = de
	goto aI
aQ:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = an
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 16
	a8 = 0
	goto f
aJ:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	a5 = dm
	goto aK
aL:
	do = *(*int32)(unsafe.Add(a, _consts[12]))
	dp = *(*int32)(unsafe.Add(a, _consts[0]))
	an = dp
	ao = do
	goto aM
aN:
	m.StepsLeft = b - 1
	dr = Fn7527(m, an, V, am, ao)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aQ
	}
	a7 = dr
	goto aO
aP:
	a8 = a7
	goto f
J:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = dF
	goto K
L:
	dH = m.G1
	if dH == 2 {
		goto aR
	}
	as = B
	Y = X
aS:
	dO = m.G1
	if dO == 2 {
		goto aT
	}
	at = 0
aU:
	dV = m.G1
	bb = 0
	if base.B2i32(dV == bb)|base.B2i32(at == bb) != 0 {
		goto aV
	}
	au = Y
aW:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(at == 1) != 0 {
		goto aX
	}
g:
	ea = m.G1
	if ea == 1 {
		n = X
		o = ap
		p = B
		q = aq
		r = i
		s = ar
		t = 4
		goto a
	}
	goto M
aR:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 8
	dL = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(ba)))
	dN = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	as = dM
	Y = dN
	goto aS
h:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = be
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = as
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bd
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 8
	goto g
aT:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	at = dU
	goto aU
aV:
	m.StepsLeft = b - 1
	dW = Fn3568(m, Y)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bd = Y
		be = 0
		goto h
	}
	au = dW
	goto aW
aX:
	m.StepsLeft = b - 1
	dZ = Fn3597(m, as, au)
	a = m.M
	b = m.StepsLeft
	bc = 1
	d0 = m.G1
	if d0 == bc {
		bd = au
		be = bc
		goto h
	}
	goto g
N:
	m.StepsLeft = b
	return B
P:
	ed = *(*int32)(unsafe.Add(a, _consts[13]))
	av = ed
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3993(m, av, 16797766, 0)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		n = av
		o = bh
		p = bi
		q = bj
		r = bk
		s = bl
		t = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1551(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, W, X, Y, Z, aa, u, ab, ac, ad, c, d, B, ae, af, ag int32
	var ah, ai, aj, ak, e, al, am, C, an, l, D, ao, ap, n, aq, E int32
	var F, ar, as, G, at, au, o, av, H, aw, ax, I, ay, az, p, aA int32
	var aB, aC, J, aD, aE, q, aF, aG, aH, K, aI, aJ, r, aK, aL, aM int32
	var i, aN, aO, s, aP, v, aQ, aR, aS, aT, aU, L, aV, aW, j, N int32
	var aX, aY, aZ, a0, a1, a2, a3, w, a4, a5, O, k, P, a6, a7, Q int32
	var a8, a9, ba, bb, x, bc, R, bd, be, S, T, bf, bg, bh, bi, bj int32
	var bk, U, bl, bm, bn, bo, bp, V, y, bq, br, z, bs, bt, bu, f int32
	var g, h, bv, bw, bx, by, bz, bA, A, bB, bC, bD int32
	t = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	c = l0
	d = l1
	B = t
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	e = t
f:
	al = m.G1
	if al == 0 {
		goto g
	}
	l = B
	D = t
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	n = c
j:
	aq = m.G1
	E = 0
	if base.B2i32(aq == E)|base.B2i32(e == E) != 0 {
		goto k
	}
l:
	as = m.G1
	if as == 0 {
		goto m
	}
	G = n
n:
	at = m.G1
	if at == 0 {
		goto o
	}
	o = G
p:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	I = o
t:
	ay = m.G1
	if ay == 0 {
		goto u
	}
	p = I
v:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
x:
	aC = m.G1
	if aC == 0 {
		goto y
	}
	J = p
z:
	aD = m.G1
	if aD == 0 {
		goto A
	}
	q = J
B:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	aH = m.G1
	if aH == 0 {
		goto E
	}
	K = q
F:
	aI = m.G1
	if aI == 0 {
		goto G
	}
	r = K
H:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	aM = m.G1
	if aM == 0 {
		goto K
	}
	i = r
L:
	aN = m.G1
	if aN == 0 {
		goto M
	}
	s = d
N:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
P:
	bp = m.G1
	if bp == 0 {
		goto Q
	}
	V = i
	y = s
R:
	bq = m.G1
	if bq == 0 {
		goto S
	}
	z = V
T:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
V:
	bu = m.G1
	if bu == 0 {
		goto W
	}
	m.StepsLeft = b
	return
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	ac = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c = ab
	d = ac
	B = ad
	goto d
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = h
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 12
	m.StepsLeft = b
	return
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	e = ak
	goto f
g:
	am = m.G0
	C = am - 16
	m.G0 = C
	an = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = an
	l = C
	D = d + 6
	goto h
i:
	switch D {
	case 0:
		i = c
		goto L
	case 1:
		K = c
		goto F
	case 2:
		J = c
		goto z
	case 3:
		I = c
		goto t
	case 4:
		G = c
		goto n
	case 5:
	default:
		V = c
		y = d
		goto R
	}
	ap = *(*int32)(unsafe.Add(a, _consts[15]))
	n = ap
	goto j
k:
	F = 0
	m.StepsLeft = b - 1
	Fn3993(m, n, 16902548, F)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		f = n
		g = d
		h = F
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	au = *(*int32)(unsafe.Add(a, _consts[16]))
	o = au
	goto p
q:
	m.StepsLeft = b - 1
	Fn3993(m, o, 16868181, 0)
	a = m.M
	b = m.StepsLeft
	H = 1
	aw = m.G1
	if aw == H {
		f = o
		g = d
		h = H
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	az = *(*int32)(unsafe.Add(a, _consts[17]))
	p = az
	goto v
w:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16834078, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		f = p
		g = d
		h = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aE = *(*int32)(unsafe.Add(a, _consts[18]))
	q = aE
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, q, 16875395, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		f = q
		g = d
		h = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aJ = *(*int32)(unsafe.Add(a, _consts[19]))
	r = aJ
	goto H
I:
	m.StepsLeft = b - 1
	Fn3993(m, r, 16875328, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		f = r
		g = d
		h = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+384))
	*(*int32)(unsafe.Add(a, uint32(i)+384)) = 0
	s = aO
	goto N
O:
	v = 0
	aQ = m.G1
	if aQ == 2 {
		goto X
	}
	j = s
	N = v
Y:
	aX = m.G1
	if aX == 2 {
		goto Z
	}
	w = v
aa:
	a4 = m.G1
	if a4 == 0 {
		goto ab
	}
	k = N
	P = v
ac:
	a6 = m.G1
	if a6 == 0 {
		goto ad
	}
ae:
	a7 = m.G1
	Q = 0
	if base.B2i32(a7 == Q)|base.B2i32(w == Q) != 0 {
		goto af
	}
ag:
	a9 = m.G1
	if a9 == 0 {
		goto ah
	}
ai:
	ba = m.G1
	if ba == 0 {
		goto aj
	}
	x = k
ak:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(w == 1) != 0 {
		goto al
	}
am:
	be = m.G1
	if be == 0 {
		goto an
	}
ao:
	bo = m.G1
	if bo == 1 {
		f = i
		g = s
		h = 5
		goto a
	}
	goto P
X:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 8
	aU = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	aW = *(*int32)(unsafe.Add(a, uint32(L)+4))
	j = aV
	N = aW
	goto Y
b:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = T
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(U))) = j
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 8
	goto ao
Z:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	w = a3
	goto aa
ab:
	a5 = m.G0
	O = a5 - 16
	m.G0 = O
	k = O
	P = base.B2i32(4294967287 < uint32(j-9))
	goto ac
ad:
	if P != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4013(m, 16905361, k)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		S = k
		T = 0
		goto b
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	bb = Fn4127(m)
	a = m.M
	b = m.StepsLeft
	x = bb
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4142(m, x, j)
	a = m.M
	b = m.StepsLeft
	R = 1
	bd = m.G1
	if bd == R {
		S = x
		T = R
		goto b
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	br = *(*int32)(unsafe.Add(a, _consts[14]))
	z = br
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, z, 16905459, l)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		f = z
		g = y
		h = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1602(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ak, al, am, an, ao, s, ap, aq, ar, as, at, c, d, t, Q int32
	var u, au, av, aw, ax, ay, az, aA, g, aB, j, aC, aD, R, S, F int32
	var f, h, aE, B, G, H, aF, T, aG, aH, U, aI, V, aJ, W, I int32
	var e, X, aK, aL, aM, Y, aN, Z, i, aO, k, aP, aa, ab, ac, C int32
	var aQ, aR, aS, v, w, x, y, aT, aU, aV, J, K, L, N, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, D, a4, a5, a6, a7, a8, a9, ba, O, bb int32
	var ad, bc, bd, E, be, bf, ae, bg, af, bh, ag, ah, bi, bj, bk, bl int32
	var bm, ai, bn, bo, bp, bq, br, aj, bs, P, bt, bu, bv, l, n, o int32
	var p, q, r, bw, bx, by, bz, bA, bB, z, bC, bD, bE int32
	_ = aP
	A = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	c = l0
	d = l1
	t = A
	Q = A
	u = A
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	g = A
h:
	aB = m.G1
	if aB != 0 {
		goto i
	}
	j = base.B2i32(c == 0)
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	F = t
	f = j
	h = u
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	H = F
n:
	aF = m.G1
	T = 0
	if base.B2i32(aF == T)|base.B2i32(g == T) != 0 {
		goto o
	}
p:
	aH = m.G1
	if aH == 0 {
		goto q
	}
	U = H
r:
	aI = m.G1
	if aI != 0 {
		goto s
	}
	V = c + 20
	if h&1 != 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aJ
u:
	I = *(*int32)(unsafe.Add(a, uint32(W)))
	if I == 0 {
		J = d
		K = I
		L = f
		N = h
		goto v
	}
	e = I
	X = base.B2i32(d&1 == 0)
w:
	aK = m.G1
	if X|aK != 0 {
		goto x
	}
	i = d >> 1
y:
	aO = m.G1
	if aO == 0 {
		goto z
	}
	C = i
A:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	aS = m.G1
	if aS == 0 {
		goto D
	}
	v = C
	w = e
	x = f
	y = h
b:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
F:
	aV = m.G1
	if aV == 0 {
		goto G
	}
	J = v
	K = w
	L = x
	N = y
v:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
	P = c
I:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
K:
	bv = m.G1
	if bv == 0 {
		goto L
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
	s = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(s)+12))
	as = *(*int32)(unsafe.Add(a, uint32(s)+16))
	at = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = ap
	d = at
	t = aq
	Q = ar
	u = as
	goto f
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = r
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = q
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 20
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
	g = aA
	goto h
i:
	j = Q
	goto j
k:
	if j != 0 {
		v = d
		w = t
		x = j
		y = u
		goto b
	}
	if c&3 != 0 {
		v = d
		w = t
		x = j
		y = u
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD&31 != 12 {
		v = d
		w = t
		x = j
		y = u
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = R & -2
	F = S
	f = S
	h = R
	goto l
m:
	B = F
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 17925172 {
		U = B
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if G != 0 {
		B = G
		goto M
	}
	H = G
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17925172)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		l = c
		n = d
		o = H
		p = f
		q = h
		r = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	e = U
	X = f
	goto w
t:
	W = V
	goto u
x:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(g == 1) != 0 {
		goto N
	}
	Z = d
O:
	i = Z
	goto y
N:
	m.StepsLeft = b - 1
	aM = Fn5901(m, d)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aN = m.G1
	if aN == Y {
		l = c
		n = d
		o = e
		p = f
		q = h
		r = Y
		goto a
	}
	Z = aM
	goto O
z:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(e)+480)) = k
	aP = base.B2i32(k < i)
	if k < i {
		goto P
	}
	aa = k
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+524)) = aa
	if k < i {
		goto R
	}
	ab = 0
S:
	*(*int32)(unsafe.Add(a, uint32(e)+476)) = ab
	if k < i {
		goto T
	}
	ac = 0
U:
	*(*int32)(unsafe.Add(a, uint32(e)+472)) = ac
	C = 0
	goto A
P:
	aa = i
	goto Q
R:
	ab = e
	goto S
T:
	ac = 1163
	goto U
B:
	m.StepsLeft = b - 1
	Fn1556(m, e, C)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		l = c
		n = C
		o = e
		p = f
		q = h
		r = 2
		goto a
	}
	goto C
D:
	m.StepsLeft = b
	return c
E:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16873807)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		l = c
		n = v
		o = w
		p = x
		q = y
		r = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aX = m.G1
	if aX == 2 {
		goto V
	}
	D = 16839278
W:
	a4 = m.G1
	if a4 == 2 {
		goto X
	}
	O = 0
Y:
	bb = m.G1
	ad = 0
	if base.B2i32(bb == ad)|base.B2i32(O == ad) != 0 {
		goto Z
	}
	E = D
aa:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(O == 1) != 0 {
		goto ab
	}
	af = E
ac:
	bh = m.G1
	if bh == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bs = m.G1
	if bs == 1 {
		l = c
		n = J
		o = K
		p = L
		q = N
		r = 4
		goto a
	}
	P = aj
	goto I
V:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	D = a3
	goto W
d:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ah
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + ai
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ag
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + ai
	aj = 0
	goto c
X:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	O = ba
	goto Y
Z:
	m.StepsLeft = b - 1
	bc = Fn7547(m, D)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		ag = D
		ah = 0
		goto d
	}
	E = bc
	goto aa
ab:
	m.StepsLeft = b - 1
	bf = Fn8435(m, E)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bg = m.G1
	if bg == ae {
		ag = E
		ah = ae
		goto d
	}
	af = bf
	goto ac
ad:
	aj = af
	goto c
J:
	m.StepsLeft = b - 1
	Fn3993(m, P, 16873695, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		l = P
		n = J
		o = K
		p = L
		q = N
		r = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1646(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aJ, aK, aL, aM, aN, I, aO, aP, aQ, c, n, aa, aR, aS, aT int32
	var aU, aV, aW, aX, d, aY, k, aZ, a0, ab, ac, ad, e, f, a1, J int32
	var ae, a2, af, a3, a4, a5, ag, a6, s, a7, a8, t, a9, ah, u, ba int32
	var v, bb, bc, bd, be, bf, w, bg, bh, bi, bj, K, ai, aj, L, bk int32
	var bl, bm, bn, bo, bp, bq, N, br, ak, bs, O, x, bt, bu, y, bv int32
	var al, am, bw, bx, o, by, bz, bA, P, Q, bB, bC, an, bD, ao, bE int32
	var ap, aq, ar, as, bF, bG, bH, bI, bJ, bK, z, bL, bM, bN, at, au int32
	var bO, A, bP, bQ, bR, R, bS, l, p, q, bT, bU, bV, S, B, C int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, D, b4, b5, b6, b7, b8, b9, ca int32
	var T, cb, av, cc, cd, E, ce, cf, aw, cg, ax, ch, ay, az, ci, cj int32
	var ck, cl, cm, aA, cn, co, cp, cq, cr, aB, cs, F, ct, cu, cv, U int32
	var V, W, cw, cx, cy, cz, cA, cB, cC, cD, G, cE, cF, cG, cH, cI int32
	var cJ, cK, X, cL, aC, cM, cN, H, cO, cP, aD, cQ, aE, cR, aF, aG int32
	var cS, cT, cU, cV, cW, aH, cX, cY, cZ, c0, c1, aI, c2, Y, c3, c4 int32
	var c5, g, h, i, j, c6, c7, c8, c9, da, db, Z, dc, dd, de int32
	r = 0
	aJ = m.G1
	if aJ == 2 {
		goto i
	}
	c = l0
	n = r
	aa = r
j:
	aR = m.G1
	if aR == 2 {
		goto k
	}
	d = r
l:
	aY = m.G1
	if aY != 0 {
		goto m
	}
	k = base.B2i32(c == 0)
n:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
	ad = r
	e = n
	f = k
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
r:
	a2 = m.G1
	af = 0
	if base.B2i32(a2 == af)|base.B2i32(d == af) != 0 {
		goto s
	}
t:
	a4 = m.G1
	if a4 == 0 {
		goto u
	}
v:
	a5 = m.G1
	if a5 == 0 {
		goto w
	}
	u = c
x:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	A = u
z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	R = A
B:
	bS = m.G1
	if bS == 0 {
		goto C
	}
	l = R
	p = e
	q = f
b:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
E:
	bV = m.G1
	if bV == 0 {
		goto F
	}
	S = l
	B = p
	C = q
G:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	F = S
I:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(d == 5) != 0 {
		goto J
	}
K:
	cv = m.G1
	if cv == 0 {
		goto L
	}
	U = F
	V = B
	W = C
M:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(d == 6) != 0 {
		goto N
	}
	Y = U
O:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(d == 7) != 0 {
		goto P
	}
Q:
	c5 = m.G1
	if c5 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(I)))
	aP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	c = aO
	n = aQ
	aa = aP
	goto j
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = j
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = g
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = h
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 12
	m.StepsLeft = b
	return 0
k:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	d = aX
	goto l
m:
	k = aa
	goto n
o:
	if k != 0 {
		l = c
		p = n
		q = k
		goto b
	}
	if c&3 != 0 {
		l = c
		p = n
		q = k
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0&31 != 12 {
		l = c
		p = n
		q = k
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = ab & -2
	ad = ac
	e = ab
	f = ac
	goto p
q:
	J = ad
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 17925240 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if ae != 0 {
		J = ae
		goto S
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17925240)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		g = c
		h = e
		i = f
		j = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ag = c + 20
	if e&1 == 0 {
		goto T
	}
	s = ag
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+52)))
	if a8&2 != 0 {
		S = s
		B = e
		C = f
		goto G
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		U = t
		V = e
		W = f
		goto M
	}
	if t != 0 {
		goto V
	}
	ah = 0
W:
	u = ah
	goto x
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	s = a6
	goto U
V:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+200))
	ah = a9
	goto W
y:
	v = 0
	bb = m.G1
	if bb == 2 {
		goto X
	}
	K = u
	ai = v
	aj = v
	L = v
Y:
	bk = m.G1
	if bk == 2 {
		goto Z
	}
	N = v
aa:
	br = m.G1
	if br == 0 {
		goto ab
	}
	O = ai
	x = aj
ac:
	bt = m.G1
	if bt == 0 {
		goto ad
	}
	y = K
ae:
	bv = m.G1
	al = 0
	if base.B2i32(bv == al)|base.B2i32(N == al) != 0 {
		goto af
	}
ag:
	bx = m.G1
	if bx == 0 {
		goto ah
	}
	o = y
ai:
	by = m.G1
	if by == 0 {
		goto aj
	}
	P = x
	Q = L
ak:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(N == 1) != 0 {
		goto al
	}
	ao = o
am:
	bE = m.G1
	if bE == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	au = 1
	bO = m.G1
	if bO == au {
		g = u
		h = e
		i = f
		j = au
		goto a
	}
	A = at
	goto z
X:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	bh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(w)+12))
	K = bg
	ai = bj
	aj = bh
	L = bi
	goto Y
d:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = as
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ap
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = O
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	at = 0
	goto c
Z:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	N = bq
	goto aa
ab:
	ak = *(*int32)(unsafe.Add(a, _consts[20]))
	bs = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	O = ak
	x = base.B2i32(bs == 1)
	goto ac
ad:
	if x != 0 {
		o = K
		goto ai
	}
	bu = *(*int32)(unsafe.Add(a, _consts[13]))
	y = bu
	goto ae
af:
	am = 0
	m.StepsLeft = b - 1
	Fn3993(m, y, 16845613, am)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		ap = y
		aq = x
		ar = L
		as = am
		goto d
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bA = Fn9840(m, o)
	a = m.M
	b = m.StepsLeft
	P = bz
	Q = bA
	goto ak
al:
	m.StepsLeft = b - 1
	bC = Fn7527(m, P, o, Q, O)
	a = m.M
	b = m.StepsLeft
	an = 1
	bD = m.G1
	if bD == an {
		ap = o
		aq = P
		ar = Q
		as = an
		goto d
	}
	ao = bC
	goto am
an:
	at = ao
	goto c
A:
	m.StepsLeft = b - 1
	bQ = Fn6077(m, A)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		g = A
		h = e
		i = f
		j = 2
		goto a
	}
	R = bQ
	goto B
C:
	m.StepsLeft = b
	return R
D:
	m.StepsLeft = b - 1
	Fn4020(m, l, 16793025)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		g = l
		h = p
		i = q
		j = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bX = m.G1
	if bX == 2 {
		goto ao
	}
	D = 16839278
ap:
	b4 = m.G1
	if b4 == 2 {
		goto aq
	}
	T = 0
ar:
	cb = m.G1
	av = 0
	if base.B2i32(cb == av)|base.B2i32(T == av) != 0 {
		goto as
	}
	E = D
at:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(T == 1) != 0 {
		goto au
	}
	ax = E
av:
	ch = m.G1
	if ch == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cs = m.G1
	if cs == 1 {
		g = S
		h = B
		i = C
		j = 4
		goto a
	}
	F = aB
	goto I
ao:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	D = b3
	goto ap
f:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = az
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + aA
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ay
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + aA
	aB = 0
	goto e
aq:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	T = ca
	goto ar
as:
	m.StepsLeft = b - 1
	cc = Fn7547(m, D)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		ay = D
		az = 0
		goto f
	}
	E = cc
	goto at
au:
	m.StepsLeft = b - 1
	cf = Fn8435(m, E)
	a = m.M
	b = m.StepsLeft
	aw = 1
	cg = m.G1
	if cg == aw {
		ay = E
		az = aw
		goto f
	}
	ax = cf
	goto av
aw:
	aB = ax
	goto e
J:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16873724, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		g = F
		h = B
		i = C
		j = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cx = m.G1
	if cx == 2 {
		goto ax
	}
	G = 16839278
ay:
	cE = m.G1
	if cE == 2 {
		goto az
	}
	X = 0
aA:
	cL = m.G1
	aC = 0
	if base.B2i32(cL == aC)|base.B2i32(X == aC) != 0 {
		goto aB
	}
	H = G
aC:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(X == 1) != 0 {
		goto aD
	}
	aE = H
aE:
	cR = m.G1
	if cR == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c2 = m.G1
	if c2 == 1 {
		g = U
		h = V
		i = W
		j = 6
		goto a
	}
	Y = aI
	goto O
ax:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	G = cD
	goto ay
h:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aG
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + aH
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aF
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + aH
	aI = 0
	goto g
az:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	X = cK
	goto aA
aB:
	m.StepsLeft = b - 1
	cM = Fn7547(m, G)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		aF = G
		aG = 0
		goto h
	}
	H = cM
	goto aC
aD:
	m.StepsLeft = b - 1
	cP = Fn8435(m, H)
	a = m.M
	b = m.StepsLeft
	aD = 1
	cQ = m.G1
	if cQ == aD {
		aF = H
		aG = aD
		goto h
	}
	aE = cP
	goto aE
aF:
	aI = aE
	goto g
P:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16792079, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		g = Y
		h = V
		i = W
		j = 7
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1667(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, T, U, V, W, X, e, Y, Z, aa, ab, ac, ad, d, c, w int32
	var A, B, C, ae, af, ag, ah, ai, aj, ak, h, al, am, D, E, i int32
	var F, G, H, an, I, J, l, n, o, ao, ap, p, aq, K, ar, j int32
	var as, x, L, at, au, av, aw, ax, ay, az, f, aA, N, aB, O, aC int32
	var aD, aE, aF, q, aG, aH, r, aI, aJ, aK, y, aL, aM, aN, aO, aP int32
	var P, Q, R, S, aQ, aR, z, aS, aT, s, t, u, v, aU, aV, aW int32
	var aX, aY, aZ, g, a0, a1, a2 int32
	_, _ = aM, aO
	k = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	d = l0
	c = l1
	w = l2
	A = k
	B = k
	C = k
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	h = k
f:
	al = m.G1
	if al == 0 {
		goto g
	}
	D = w
	E = A
h:
	i = D
	F = E
	G = B
	H = C
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = m.G1
	if an == 0 {
		goto j
	}
	l = F
	n = G
	o = H
k:
	ao = m.G1
	if ao == 0 {
		goto l
	}
	p = l
m:
	aq = m.G1
	K = 0
	if base.B2i32(aq == K)|base.B2i32(h == K) != 0 {
		goto n
	}
o:
	j = p
p:
	as = m.G1
	if as == 0 {
		goto q
	}
	L = i
r:
	at = m.G1
	if at == 0 {
		goto s
	}
	f = L
t:
	aA = m.G1
	if f != 0 {
		goto u
	}
	N = 1
v:
	if N != 0 {
		goto w
	}
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	q = d
z:
	aG = m.G1
	if aG == 0 {
		goto A
	}
	r = q
B:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	y = f
D:
	aL = m.G1
	if aL == 0 {
		goto E
	}
	Q = r
F:
	R = Q
	S = y
G:
	aQ = m.G1
	if aQ == 0 {
		goto H
	}
	z = R
I:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
b:
	m.StepsLeft = b
	return
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 24
	X = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = Y
	c = ad
	w = Z
	A = aa
	B = ab
	C = ac
	goto d
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = v
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 24
	m.StepsLeft = b
	return
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	h = ak
	goto f
g:
	am = base.B2i32(c == 0)
	if c == 0 {
		goto b
	}
	D = w * 20
	E = am
	goto h
j:
	I = c + i
	J = int32(*(*int8)(unsafe.Add(a, uint32(I-19))))
	l = I
	n = base.B2i32(-7 < J)
	o = J
	goto k
l:
	if n != 0 {
		j = l
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l-4)))
	p = ap
	goto m
n:
	m.StepsLeft = b - 1
	Fn1862(m, d, o, p)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		s = d
		t = i
		u = p
		v = 0
		goto a
	}
	goto o
q:
	x = i - 20
	if x != 0 {
		i = x
		F = j
		G = n
		H = o
		goto i
	}
	L = x
	goto r
s:
	au = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(au) <= uint32(c) {
		goto K
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(av) <= uint32(c) {
		goto L
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(ax)) {
		ay = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = ay
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		m.StepsLeft = b
		return
	}
K:
	az = *(*int32)(unsafe.Add(a, uint32(d)+552))
	f = base.B2i32(az == 0)
	goto t
L:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return
u:
	N = aA
	goto v
w:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(h == 1) != 0 {
		goto M
	}
N:
	aD = m.G1
	if aD == 0 {
		goto O
	}
	goto x
M:
	m.StepsLeft = b - 1
	Fn1663(m, d, c)
	a = m.M
	b = m.StepsLeft
	O = 1
	aC = m.G1
	if aC == O {
		s = d
		t = f
		u = j
		v = O
		goto a
	}
	goto N
O:
	m.StepsLeft = b
	return
y:
	aF = *(*int32)(unsafe.Add(a, _consts[21]))
	q = base.B2i32(aF == 0)
	goto z
A:
	if q != 0 {
		R = q
		S = f
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, _consts[22]))
	r = aH
	goto B
C:
	m.StepsLeft = b - 1
	aJ = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		s = r
		t = f
		u = j
		v = 2
		goto a
	}
	y = aJ
	goto D
E:
	aM = 18699368
	aN = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = aN - y
	aO = 18699404
	aP = *(*int32)(unsafe.Add(a, _consts[24]))
	P = aP - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = P
	Q = P
	goto F
H:
	aR = *(*int32)(unsafe.Add(a, _consts[25]))
	z = aR
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		s = z
		t = S
		u = j
		v = 3
		goto a
	}
	goto b
	goto b
}
func Fn1727(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, J, K, L, N, O, e, P, Q, R, S, T, U, f, k, l int32
	var w, x, y, V, W, X, Y, Z, aa, ab, i, ac, ad, z, A, n int32
	var d, o, ae, B, b, C, af, ag, ah, ai, aj, ak, al, am, D, an int32
	var ao, ap, aq, p, ar, as, q, at, au, E, av, u, aw, ax, ay, az int32
	var aA, F, G, H, aB, aC, r, aD, aE, j, aF, aG, v, aH, aI, aJ int32
	var I, aK, s, t, aL, aM, aN, aO, aP, aQ, g, aR, aS, aT int32
	_, _ = ax, az
	h = 0
	J = m.G1
	if J == 2 {
		goto d
	}
	f = l0
	k = l1
	l = l2
	w = h
	x = h
	y = h
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	i = h
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	n = w
	d = x
	o = y
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
	b = n
	C = h
k:
	af = m.G1
	if af == 0 {
		goto l
	}
m:
	am = m.G1
	D = 0
	if base.B2i32(am == D)|base.B2i32(i == D) != 0 {
		goto n
	}
o:
	ao = m.G1
	if ao == 0 {
		j = b
		goto a
	}
c:
	ap = m.G1
	if ap == 0 {
		goto p
	}
	p = b
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	q = p
s:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	u = q
u:
	aw = m.G1
	if aw == 0 {
		goto v
	}
	G = u
w:
	H = G
x:
	aB = m.G1
	if aB == 0 {
		goto y
	}
	r = H
z:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
B:
	j = r
a:
	aF = m.G1
	if aF == 0 {
		goto C
	}
	v = j
D:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
	I = k
F:
	aK = m.G1
	if aK == 0 {
		goto G
	}
H:
	m.StepsLeft = c
	return
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 24
	O = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	U = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f = P
	k = Q
	l = R
	w = S
	x = T
	y = U
	goto e
b:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = t
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 24
	m.StepsLeft = c
	return
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	i = ab
	goto g
h:
	ad = m.G0
	z = ad - 16
	m.G0 = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+124))
	n = base.B2i32(A == 0)
	d = A
	o = z
	goto i
j:
	if n != 0 {
		j = n
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	b = B
	C = base.B2i32(B == 0)
	goto k
l:
	if C != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(ag) <= uint32(d) {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(ah) <= uint32(d) {
		goto J
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(aj)) {
		ak = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = ak
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		j = b
		goto a
	}
I:
	al = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if al == 0 {
		goto c
	}
	goto m
J:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	j = b
	goto a
n:
	m.StepsLeft = c - 1
	Fn1663(m, b, d)
	a = m.M
	c = m.StepsLeft
	an = m.G1
	if an == 1 {
		s = b
		t = 0
		goto b
	}
	goto o
p:
	aq = *(*int32)(unsafe.Add(a, _consts[21]))
	p = base.B2i32(aq == 0)
	goto q
r:
	if p != 0 {
		H = p
		goto x
	}
	as = *(*int32)(unsafe.Add(a, _consts[22]))
	q = as
	goto s
t:
	m.StepsLeft = c - 1
	au = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	E = 1
	av = m.G1
	if av == E {
		s = q
		t = E
		goto b
	}
	u = au
	goto u
v:
	ax = 18699368
	ay = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ay - u
	az = 18699404
	aA = *(*int32)(unsafe.Add(a, _consts[24]))
	F = aA - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = F
	G = F
	goto w
y:
	aC = *(*int32)(unsafe.Add(a, _consts[25]))
	r = aC
	goto z
A:
	m.StepsLeft = c - 1
	m.T0[r].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		s = r
		t = 2
		goto b
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	v = aG
	goto D
E:
	m.StepsLeft = c - 1
	aI = Fn1740(m, v, k, l)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		s = v
		t = 3
		goto b
	}
	I = aI
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = I
	m.G0 = o + 16
	goto H
}
func Fn1733(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, X, Y, Z, aa, ab, k, ac, ad, ae, af, ag, i, f, n, y int32
	var z, ah, ai, aj, ak, al, am, an, r, ao, A, j, B, ap, aq, s int32
	var C, ar, D, E, F, G, as, t, b, H, c, o, at, p, I, J int32
	var au, av, u, aw, K, ax, ay, v, az, L, aA, q, N, O, aB, aC int32
	var w, aD, x, aE, aF, P, e, aG, aH, Q, aI, R, aJ, S, aK, T int32
	var U, g, aL, V, W, aM, aN, aO, aP, aQ, aR, l, aS, aT, aU int32
	h = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	i = l0
	f = l1
	n = h
	y = h
	z = h
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	r = h
g:
	ao = m.G1
	if ao == 0 {
		goto h
	}
	j = y
	B = h
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	t = i
	b = f
	H = h
	c = n
	o = z
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	u = j
m:
	aw = m.G1
	K = 0
	if base.B2i32(aw == K)|base.B2i32(r == K) != 0 {
		goto n
	}
	v = u
o:
	az = m.G1
	if az == 0 {
		e = v
		goto a
	}
	L = v
p:
	aA = m.G1
	if aA == 0 {
		goto q
	}
	w = L
r:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(r == 1) != 0 {
		goto s
	}
	P = w
t:
	e = P
a:
	aG = m.G1
	if aG == 0 {
		goto u
	}
	U = e
v:
	g = U
b:
	aL = m.G1
	if aL == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 20
	ab = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+16))
	i = ac
	f = ad
	n = ae
	y = af
	z = ag
	goto e
c:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = W
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = o
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 20
	m.StepsLeft = d
	return 0
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	r = an
	goto g
h:
	A = 0
	j = A
	B = base.B2i32(f < A)
	goto i
j:
	if B != 0 {
		g = j
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+153)))
	s = aq & 3
	if s != 0 {
		goto x
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i)+144)))
	if uint32(D) <= uint32(f) {
		g = j
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+116))
	F = 40
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G)+83)))
	t = as
	b = G
	H = 1
	c = E + n*D*F + f*F
	o = E
	goto k
x:
	if n != 0 {
		g = j
		goto b
	}
	if s == 1 {
		goto y
	}
	C = 4
z:
	if uint32(C) <= uint32(f) {
		g = 0
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f<<2+s<<5)+uint32(_consts[26])))
	m.StepsLeft = d
	return ar
y:
	C = 8
	goto z
l:
	if H != 0 {
		L = j
		goto p
	}
	p = 0
	if o == p {
		e = p
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	J = 514
	if I&J != J {
		goto A
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if au == 2 {
		av = *(*int32)(unsafe.Add(a, uint32(c)+8))
		e = av
		goto a
	}
A:
	if I&1 != 0 {
		e = p
		goto a
	}
	u = p
	goto m
n:
	m.StepsLeft = d - 1
	ax = Fn1677(m, c, 2)
	a = m.M
	d = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		V = u
		W = 0
		goto c
	}
	v = ax
	goto o
q:
	q = 0
	if o == q {
		e = q
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	O = 514
	if N&O != O {
		goto B
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if aB == 1 {
		aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
		e = aC
		goto a
	}
B:
	if N&1 != 0 {
		e = q
		goto a
	}
	w = q
	goto r
s:
	x = 1
	m.StepsLeft = d - 1
	aE = Fn1677(m, c, x)
	a = m.M
	d = m.StepsLeft
	aF = m.G1
	if aF == x {
		V = w
		W = x
		goto c
	}
	P = aE
	goto t
u:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if uint32(aH) <= uint32(t&255) {
		g = e
		goto b
	}
	Q = 0
	aI = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if aI != 0 {
		g = Q
		goto b
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(R)
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	S = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = S
	if S != 0 {
		goto C
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	T = aK
D:
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(T)
	U = Q
	goto v
C:
	T = 0
	goto D
w:
	m.StepsLeft = d
	return g
}
func Fn1747(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, X, Y, Z, aa, ab, e, ac, ad, ae, af, ag, ah, c, f, A int32
	var B, C, D, ai, aj, ak, al, am, an, ao, r, ap, aq, E, ar, s int32
	var n, g, k, as, F, at, au, i, av, t, aw, G, u, ax, H, I int32
	var J, K, d, v, ay, L, az, aA, aB, o, aC, aD, N, aE, w, aF int32
	var l, aG, aH, aI, aJ, p, aK, aL, O, x, aM, P, Q, R, S, aN int32
	var aO, aP, aQ, aR, aS, h, aT, aU, aV int32
	var aW, T, q, U, V, aX, y, z, W int64
	j = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	c = l0
	f = l1
	A = j
	B = j
	C = j
	D = j
	T = 0
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	r = j
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	s = A
	n = B
	g = C
	k = D
	q = T
i:
	as = m.G1
	F = 0
	if base.B2i32(as == F)|base.B2i32(r == F) != 0 {
		goto j
	}
	i = n
k:
	av = m.G1
	if av != 0 {
		goto l
	}
	t = base.B2i32(i == 0)
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	u = t
o:
	ax = m.G1
	if ax == 0 {
		goto p
	}
	I = u
	J = i
q:
	K = I
	d = J
	v = g
	U = q
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = m.G1
	if ay == 0 {
		goto s
	}
	o = K
	z = U
t:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
	w = o
v:
	aF = m.G1
	if aF == 0 {
		goto w
	}
a:
	aL = m.G1
	if aL != 0 {
		goto x
	}
	O = 0
y:
	x = O
b:
	aM = m.G1
	if aM == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 32
	ab = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aW = *(*int64)(unsafe.Add(a, uint32(e)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ac
	f = ah
	A = ad
	B = ae
	C = af
	D = ag
	T = aW
	goto e
c:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = S
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = k
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 32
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
	r = ao
	goto g
h:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+104))
	E = f * 48
	ar = *(*int32)(unsafe.Add(a, uint32(c)+100))
	s = E
	n = ar
	g = aq
	k = 7
	q = base.I64_extend_i32_u(E)
	goto i
j:
	m.StepsLeft = b - 1
	at = Fn1672(m, n, q)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		P = s
		Q = n
		R = g
		W = q
		S = 0
		goto c
	}
	i = at
	goto k
l:
	t = s
	goto m
n:
	if t != 0 {
		x = k
		goto b
	}
	G = (f - g) * 48
	if G != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = i
	u = base.B2i32(f <= g)
	goto o
A:
	base.MemoryFill(m, i+g*48, int32(0), G)
	goto B
p:
	if u != 0 {
		goto a
	}
	H = g * 48
	I = H
	J = i + H
	goto q
s:
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = L
	az = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA != 0 {
		goto C
	}
D:
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(c)+156)))
	y = aX
E:
	*(*int64)(unsafe.Add(a, uint32(d))) = y
	aB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(d+24))) = aB
	o = L
	z = y
	goto t
C:
	V = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if 0 < V {
		y = V
		goto E
	}
	goto D
u:
	m.StepsLeft = b - 1
	aD = Fn1917(m, o)
	a = m.M
	b = m.StepsLeft
	N = 1
	aE = m.G1
	if aE == N {
		P = o
		Q = d
		R = v
		W = z
		S = N
		goto c
	}
	w = aD
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = 1
	*(*int32)(unsafe.Add(a, uint32(d+16))) = w
	if w == 0 {
		x = k
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if l != 0 {
		goto F
	}
G:
	p = v + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = p
	aK = base.B2i32(f != p)
	if f != p {
		K = aK
		d = d + 48
		v = p
		U = z
		goto r
	}
	goto a
F:
	aG = *(*int32)(unsafe.Add(a, uint32(l)+68))
	*(*int32)(unsafe.Add(a, uint32(d+32))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l)+76))
	*(*int32)(unsafe.Add(a, uint32(d+36))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)+80))
	*(*int32)(unsafe.Add(a, uint32(d+40))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+112))
	*(*int32)(unsafe.Add(a, uint32(d+44))) = aJ
	goto G
x:
	O = k
	goto y
z:
	m.StepsLeft = b
	return x
}
func Fn2115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var z, G, H, I, J, K, g, L, N, O, P, Q, b, h, i, j int32
	var A, R, S, T, U, V, W, X, f, Y, Z, v, w, aa, B, ab int32
	var ac, c, ad, ae, af, C, ag, e, ah, k, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, t, au, av, u, aw, ax, ay, x, az, aA int32
	var aB, aC, aD, D, E, F, aE, aF, y, aG, aH, l, aI, n, o, p int32
	var q, r, aJ, aK, aL, aM, aN, aO, s, aP, aQ, aR int32
	_, _ = aA, aC
	z = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	b = l0
	h = l1
	i = l2
	j = l3
	A = z
e:
	R = m.G1
	if R == 2 {
		goto f
	}
	f = z
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	w = A
i:
	aa = m.G1
	B = 0
	if base.B2i32(aa == B)|base.B2i32(f == B) != 0 {
		goto j
	}
	c = j
k:
	ad = m.G1
	if ad|c == 0 {
		goto l
	}
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(f == 1) != 0 {
		goto m
	}
	e = i
n:
	ah = m.G1
	if ah != 0 {
		goto o
	}
	k = base.B2i32(b == 0)
p:
	ai = m.G1
	if ai == 0 {
		goto q
	}
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(f == 2) != 0 {
		goto s
	}
t:
	ar = m.G1
	if ar == 0 {
		l = e
		goto b
	}
c:
	as = m.G1
	if as == 0 {
		goto u
	}
	t = b
v:
	au = m.G1
	if au == 0 {
		goto w
	}
	u = t
x:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(f == 3) != 0 {
		goto y
	}
	x = u
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	E = x
B:
	F = E
C:
	aE = m.G1
	if aE == 0 {
		goto D
	}
	y = F
E:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	l = e
b:
	aI = m.G1
	if aI == 0 {
		goto H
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
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = L
	h = Q
	i = N
	j = O
	A = P
	goto e
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = r
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = w
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 20
	m.StepsLeft = d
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
	Z = m.G0
	v = Z - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	w = v
	goto i
j:
	m.StepsLeft = d - 1
	ab = Fn1740(m, b, i, j)
	a = m.M
	d = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		n = b
		o = h
		p = i
		q = j
		r = 0
		goto a
	}
	c = ab
	goto k
l:
	l = 7
	goto b
m:
	m.StepsLeft = d - 1
	af = Fn2116(m, b, h, c)
	a = m.M
	d = m.StepsLeft
	C = 1
	ag = m.G1
	if ag == C {
		n = b
		o = h
		p = i
		q = c
		r = C
		goto a
	}
	e = af
	goto n
o:
	k = h
	goto p
q:
	if k != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(aj) <= uint32(c) {
		goto I
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(ak) <= uint32(c) {
		goto J
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(c) < uint32(am)) {
		an = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = an
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = c
		l = e
		goto b
	}
I:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if ao == 0 {
		goto c
	}
	goto r
J:
	al = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = c
	l = e
	goto b
s:
	m.StepsLeft = d - 1
	Fn1663(m, b, c)
	a = m.M
	d = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		n = b
		o = k
		p = e
		q = c
		r = 2
		goto a
	}
	goto t
u:
	at = *(*int32)(unsafe.Add(a, _consts[21]))
	t = base.B2i32(at == 0)
	goto v
w:
	if t != 0 {
		F = t
		goto C
	}
	av = *(*int32)(unsafe.Add(a, _consts[22]))
	u = av
	goto x
y:
	m.StepsLeft = d - 1
	ax = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		n = u
		o = k
		p = e
		q = c
		r = 3
		goto a
	}
	x = ax
	goto z
A:
	aA = 18699368
	aB = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = aB - x
	aC = 18699404
	aD = *(*int32)(unsafe.Add(a, _consts[24]))
	D = aD - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = D
	E = D
	goto B
D:
	aF = *(*int32)(unsafe.Add(a, _consts[25]))
	y = aF
	goto E
F:
	m.StepsLeft = d - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	d = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		n = y
		o = k
		p = e
		q = c
		r = 4
		goto a
	}
	goto G
H:
	m.G0 = w + 16
	m.StepsLeft = d
	return l
}
func Fn2164(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, ai, aj, ak, al, am, f, an, ao, ap, aq, ar, as, at, d, v int32
	var F, G, w, H, I, au, av, aw, ax, ay, az, aA, x, aB, J, aC int32
	var y, b, aD, aE, K, L, aF, aG, i, j, k, z, aH, N, aI, O int32
	var A, aJ, aK, l, aL, P, Q, aM, R, n, o, aN, S, T, U, V int32
	var p, q, aO, aP, aQ, aR, r, aS, s, aT, aU, W, aV, t, aW, X int32
	var Y, aX, B, Z, aa, C, aY, aZ, ab, a0, a1, ac, ad, D, E, a2 int32
	var h, u, a3, a4, ae, af, ag, ah, a5, a6, a7, a8, a9, ba, g, bb int32
	var bc, bd int32
	e = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	d = l0
	v = e
	F = e
	G = e
	w = e
	H = e
	I = e
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	x = e
g:
	aB = m.G1
	if aB == 0 {
		goto h
	}
	y = F
	b = G
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	i = v
	j = y
	k = H
	z = I
k:
	aH = m.G1
	if j != 0 {
		goto l
	}
	N = 1
m:
	if N != 0 {
		goto n
	}
	Q = i
o:
	aM = m.G1
	if aM == 0 {
		goto p
	}
	n = Q
	o = j
q:
	aN = m.G1
	if aN == 0 {
		goto r
	}
	T = o
	U = w
s:
	V = n
	p = T
	q = U
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aO = m.G1
	if aO == 0 {
		goto u
	}
	r = V
v:
	aS = m.G1
	if aS == 0 {
		goto w
	}
	s = r
x:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(x == 1) != 0 {
		goto y
	}
	t = s
z:
	aW = m.G1
	if t != 0 {
		goto A
	}
	X = 1
B:
	if X == 0 {
		h = d
		u = t
		goto a
	}
	Y = t
C:
	aX = m.G1
	if aX == 0 {
		goto D
	}
	aa = Y
E:
	C = aa
F:
	aY = m.G1
	if aY == 0 {
		goto G
	}
	ad = d
H:
	D = ad
	E = C
b:
	a2 = m.G1
	if a2 == 0 {
		goto I
	}
	h = D
	u = E
a:
	a3 = m.G1
	if a3 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 28
	am = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+20))
	as = *(*int32)(unsafe.Add(a, uint32(f)+24))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = an
	v = at
	F = ao
	G = ap
	w = aq
	H = ar
	I = as
	goto e
c:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ah
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = z
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 28
	m.StepsLeft = c
	return 0
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	x = aA
	goto g
h:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(J)+201)))
	y = aC
	b = J
	goto i
j:
	if y != 0 {
		D = d
		E = v
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+77)))
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(L)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(K)+78)))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = L
	j = aF & 1
	k = d + 4
	z = aG
	goto k
l:
	N = aH
	goto m
n:
	aI = m.G1
	O = 0
	if base.B2i32(aI == O)|base.B2i32(x == O) != 0 {
		goto K
	}
	l = i
L:
	aL = m.G1
	if l != 0 {
		goto M
	}
	P = 1
N:
	if P == 0 {
		h = d
		u = l
		goto a
	}
	Q = l
	goto o
K:
	A = 0
	m.StepsLeft = c - 1
	aJ = Fn1851(m, b, A, k, A)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		ae = i
		af = j
		ag = w
		ah = A
		goto c
	}
	l = aJ
	goto L
M:
	P = aL
	goto N
p:
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n = base.B2i32(R < 2)
	o = R
	goto q
r:
	if n != 0 {
		C = n
		goto F
	}
	S = 4
	T = o<<(uint(S)%32) - S
	U = o + 1
	goto s
u:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(p+aP)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+78)))
	r = aR & 1
	goto v
w:
	if r != 0 {
		Y = r
		goto C
	}
	s = q - 2
	goto x
y:
	m.StepsLeft = c - 1
	aU = Fn1851(m, b, s, k, 0)
	a = m.M
	c = m.StepsLeft
	W = 1
	aV = m.G1
	if aV == W {
		ae = s
		af = p
		ag = q
		ah = W
		goto c
	}
	t = aU
	goto z
A:
	X = aW
	goto B
D:
	B = q - 1
	Z = base.B2i32(2 < uint32(B))
	if 2 < uint32(B) {
		V = Z
		p = p - 16
		q = B
		goto t
	}
	aa = Z
	goto E
G:
	if z&1 == 0 {
		goto O
	}
P:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+91)))
	a0 = base.B2i32(ab == 0)
	if ab == 0 {
		D = a0
		E = C
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = a1 | 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = ac
	goto H
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aZ & -2
	goto P
I:
	m.StepsLeft = c
	return 0
J:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = a4 + 1
	m.StepsLeft = c
	return u
}
func Fn2173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aG, aH, aI, aJ, aK, g, aL, aM, aN, aO, aP, aQ, i, q, e int32
	var ad, ae, af, aR, aS, aT, aU, aV, aW, aX, j, aY, ag, ah, F, k int32
	var G, aZ, ai, d, r, s, a0, l, a1, aj, ak, al, am, an, t, H int32
	var I, a2, ao, a3, J, K, u, f, a4, ap, aq, ar, a5, v, L, a6 int32
	var a7, a8, n, o, a9, N, ba, O, bb, P, bc, bd, be, bf, bg, as int32
	var bh, bi, c, w, bj, bk, bl, bm, bn, bo, bp, at, bq, br, x, au int32
	var bs, bt, av, y, bu, aw, bv, Q, R, S, bw, ax, bx, by, ay, bz int32
	var bA, bB, bC, bD, bE, bF, bG, az, bH, bI, bJ, T, aA, bK, aB, U int32
	var bL, V, W, X, bM, bN, bO, Y, Z, aa, aC, ab, bP, aD, bQ, bR int32
	var bS, ac, bT, aE, aF, bU, bV, z, A, B, C, D, E, bW, bX, bY int32
	var bZ, b0, b1, h, b2, b3, b4 int32
	p = 0
	aG = m.G1
	if aG == 2 {
		goto f
	}
	i = l0
	q = l1
	e = l2
	ad = p
	ae = p
	af = p
g:
	aR = m.G1
	if aR == 2 {
		goto h
	}
	j = p
i:
	aY = m.G1
	if aY == 0 {
		goto j
	}
	F = ad
	k = ae
	G = af
k:
	aZ = m.G1
	if aZ == 0 {
		goto l
	}
	d = i
	r = F
	s = G
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	t = e
	H = r
	I = k
o:
	a2 = m.G1
	ao = 0
	if base.B2i32(a2 == ao)|base.B2i32(j == ao) != 0 {
		goto p
	}
q:
	J = t
	K = H
	u = I
	f = s
c:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	v = J
	L = K
s:
	a6 = m.G1
	if a6 == 0 {
		goto t
	}
	n = v
	o = u
u:
	a9 = m.G1
	if a9|o == 0 {
		goto v
	}
	O = L
w:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	aB = O
y:
	U = aB
z:
	bL = m.G1
	if bL == 0 {
		goto A
	}
B:
	V = n
	W = U
	X = o
C:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
E:
	bO = m.G1
	if bO == 0 {
		goto F
	}
	Y = d
	Z = V
	aa = W
	aC = X
	ab = f
G:
	bP = m.G1
	if bP == 0 {
		goto H
	}
	ac = Y
I:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(j == 3) != 0 {
		goto J
	}
K:
	bV = m.G1
	if bV == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 24
	aK = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = aL
	q = aQ
	e = aM
	ad = aN
	ae = aO
	af = aP
	goto g
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = E
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = D
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 24
	m.StepsLeft = b
	return 0
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	j = aX
	goto i
j:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+21)))
	F = ah
	k = base.B2i32(ah <= e)
	G = ag
	goto k
l:
	if k != 0 {
		Y = i
		Z = e
		aa = F
		aC = k
		ab = G
		goto G
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = ai
	r = base.B2i32(ai == 0)
	s = 17930200
	goto m
n:
	if r != 0 {
		J = e
		K = r
		u = k
		f = s
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+120))
	a1 = base.B2i32(l == 0)
	if l == 0 {
		am = a1
		goto d
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+144)))
	ak = base.B2i32(uint32(aj) <= uint32(e))
	if uint32(aj) <= uint32(e) {
		am = ak
		goto d
	}
	al = e * 40
	J = al
	K = l
	u = ak
	f = l + al
	goto c
d:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = 25
	t = an
	H = l
	I = am
	goto o
p:
	m.StepsLeft = b - 1
	Fn1732(m, t, 25)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		z = d
		A = t
		B = H
		C = I
		D = s
		E = 0
		goto a
	}
	goto q
r:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	aq = 0
	ar = base.B2i32(ap&8192 == aq)
	if ar == aq {
		goto M
	}
N:
	v = base.B2i32(d == 0)
	L = ar
	goto s
M:
	a5 = ap&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(a5)
	goto N
t:
	if v != 0 {
		V = v
		W = L
		X = u
		goto C
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	n = a8
	o = a7
	goto u
v:
	N = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(n)+83)))
	if ba == N {
		U = N
		goto z
	}
	O = N
	goto w
x:
	P = 0
	bc = m.G1
	if bc == 2 {
		goto O
	}
	c = n
	w = o
P:
	bj = m.G1
	if bj == 2 {
		goto Q
	}
	at = P
R:
	bq = m.G1
	if bq == 0 {
		goto S
	}
	x = P
	au = P
T:
	bs = m.G1
	if bs == 0 {
		goto U
	}
	S = w
V:
	bw = m.G1
	ax = 0
	if base.B2i32(bw == ax)|base.B2i32(at == ax) != 0 {
		goto W
	}
X:
	by = m.G1
	if by == 0 {
		goto Y
	}
	ay = S
Z:
	bz = m.G1
	if bz == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aA = 1
	bK = m.G1
	if bK == aA {
		z = d
		A = n
		B = O
		C = o
		D = f
		E = aA
		goto a
	}
	aB = T
	goto y
O:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(as)))
	bi = *(*int32)(unsafe.Add(a, uint32(as)+4))
	c = bh
	w = bi
	goto P
ab:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(az))) = c
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = S
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 8
	T = 0
	goto b
Q:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	at = bp
	goto R
S:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	x = br
	au = base.B2i32(w == 3082)
	goto T
U:
	if au|x&255 == 0 {
		ay = w
		goto Z
	}
	bt = base.B2i32(x&255 == 0)
	if x&255 == 0 {
		R = bt
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if av != 0 {
		R = av
		goto e
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = y
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(y)
	bu = *(*int32)(unsafe.Add(a, uint32(c)+328))
	aw = bu - 1
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = aw
	if aw == y {
		goto ac
	}
	Q = y
ad:
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(Q)
	R = Q
e:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 7
	S = R
	goto V
ac:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+334)))
	Q = bv
	goto ad
W:
	m.StepsLeft = b - 1
	Fn1732(m, c, 7)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto ab
	}
	goto X
Y:
	T = 7
	goto b
aa:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+72))
	T = ay & bA
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = U
	goto B
D:
	m.StepsLeft = b - 1
	Fn1808(m, q, f)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		z = d
		A = V
		B = W
		C = X
		D = f
		E = 2
		goto a
	}
	goto E
F:
	m.StepsLeft = b
	return 0
H:
	aD = 2
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+5)))
	bS = *(*int32)(unsafe.Add(a, uint32((Z-aa)<<(uint(aD)%32)+Y+base.B2i32(bR&32 == 0)<<(uint(aD)%32))+16))
	ac = bS
	goto I
J:
	aE = -1
	aF = 1
	m.StepsLeft = b - 1
	Fn1800(m, q, ac, aE, aF, aE)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == aF {
		z = ac
		A = Z
		B = aa
		C = aC
		D = ab
		E = 3
		goto a
	}
	goto K
L:
	m.StepsLeft = b
	return 0
}
func Fn2232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, W, X, Y, Z, aa, d, ab, ac, ad, ae, af, ag, g, o, i int32
	var s, y, z, ah, ai, aj, ak, al, am, an, t, ao, A, ap, h, p int32
	var aq, B, ar, as, b, at, u, au, j, e, v, C, av, k, aw, D int32
	var q, l, r, E, w, ax, F, G, H, ay, I, J, az, K, L, N int32
	var aA, aB, O, aC, aD, P, Q, R, S, T, aE, aF, aG, aH, aI, aJ int32
	var f, aK, aL, aM int32
	var aN, U, x, V int64
	_ = aB
	n = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	g = l0
	o = l1
	i = l2
	s = n
	y = n
	z = n
	U = 0
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	t = n
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	h = y
	p = z
	x = U
h:
	aq = m.G1
	B = 0
	if base.B2i32(aq == B)|base.B2i32(t == B) != 0 {
		goto i
	}
	b = s
j:
	at = m.G1
	if at != 0 {
		goto k
	}
	u = base.B2i32(b == 0)
l:
	au = m.G1
	if au == 0 {
		goto m
	}
	K = o
	L = h
	N = u
n:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(t == 1) != 0 {
		goto o
	}
a:
	aD = m.G1
	if aD == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 32
	aa = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = ab
	o = ag
	i = ac
	s = ad
	y = ae
	z = af
	U = aN
	goto d
b:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = T
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = S
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = x
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 32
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
	t = an
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	h = A
	p = ap
	x = base.I64_extend_i32_u(A + 53)
	goto h
i:
	m.StepsLeft = c - 1
	ar = Fn1684(m, p, x)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == 1 {
		P = o
		Q = s
		R = h
		S = p
		T = 0
		goto b
	}
	b = ar
	goto j
k:
	u = p
	goto l
m:
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8388608
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(o)
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(j)
	e = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if h != 0 {
		goto q
	}
r:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(h+e))) = uint8(C)
	av = *(*int32)(unsafe.Add(a, uint32(g)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v - av
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	aw = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[27]))))
	if aw < C {
		goto s
	}
	I = v
	J = k
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+242)))
	if uint32(az) < 2 {
		goto a
	}
	K = I
	L = J
	N = e
	goto n
q:
	base.MemoryCopy(m, e, v, h)
	goto r
s:
	if k == 34 {
		goto u
	}
	D = 75497472
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	if k == 91 {
		goto w
	}
	q = k
x:
	l = e
	r = 1
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r+e))))
	if q == E {
		goto z
	}
	F = r
	G = E
A:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(G)
	H = 1
	l = l + H
	r = F + H
	goto y
u:
	D = 75497600
	goto v
w:
	q = 93
	goto x
B:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ay)
	I = l
	J = w
	goto t
z:
	w = r + 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e+w))))
	if ax != q {
		goto B
	}
	F = w
	G = q
	goto A
o:
	m.StepsLeft = c - 1
	aB = Fn2250(m, g, b, i)
	a = m.M
	c = m.StepsLeft
	O = 1
	aC = m.G1
	if aC == O {
		P = K
		Q = b
		R = L
		S = N
		T = O
		goto b
	}
	goto a
p:
	m.StepsLeft = c
	return b
}
func Fn2451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ae, af, ag, ah, ai, c, aj, ak, al, am, an, ao, ap, aq, s int32
	var t, f, u, K, L, N, O, ar, as, at, au, av, aw, ax, P, ay int32
	var Q, R, az, v, S, g, aA, T, e, U, V, W, aB, X, Y, h int32
	var j, k, aC, Z, w, aa, aD, l, o, x, ab, aE, aF, aG, n, p int32
	var y, ac, aH, aI, aJ, z, A, B, C, D, E, F, G, aK, ad, aL int32
	var aM, q, H, I, J, aN, r, aO, aP, aQ, aR, aS, aT, aU, d, aV int32
	var aW, aX int32
	i = 0
	ae = m.G1
	if ae == 2 {
		goto f
	}
	s = l0
	t = l1
	f = l2
	u = l3
	K = i
	L = i
	N = i
	O = i
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	P = i
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	v = t
	S = L
	g = O
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	T = v
m:
	e = T
	U = K
	V = S
	W = N
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = m.G1
	if aB == 0 {
		goto o
	}
	h = U
	j = V
	k = W
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	D = e
	E = h
	F = j
	G = k
r:
	aK = m.G1
	ad = 0
	if base.B2i32(aK == ad)|base.B2i32(P == ad) != 0 {
		goto s
	}
t:
	aM = m.G1
	if aM == 0 {
		goto u
	}
	q = D
	H = E
	I = F
	J = G
c:
	aN = m.G1
	if aN == 0 {
		goto v
	}
	r = q
a:
	aO = m.G1
	if aO == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 32
	ai = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	s = aj
	t = ak
	f = al
	u = am
	K = aq
	L = an
	N = ao
	O = ap
	goto g
x:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = E
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 32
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
	P = ax
	goto i
j:
	Q = m.G0
	R = Q - 16
	m.G0 = R
	az = int32(*(*uint8)(unsafe.Add(a, uint32(t)+28)))
	v = base.B2i32(az&128 == 0)
	S = Q
	g = R
	goto k
l:
	if v != 0 {
		T = 0
		goto m
	}
	r = 0
	goto a
o:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e+f))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))))
	h = base.B2i32(X != Y)
	j = X
	k = Y
	goto p
q:
	if h == 0 {
		goto y
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[29]))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[29]))))
	aD = base.B2i32(w == aa)
	if w == aa {
		q = e
		H = h
		I = aD
		J = w
		goto c
	}
	l = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l+f))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[30]))))
	ab = base.B2i32(o != x)
	if ab == 0 {
		goto A
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[29]))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[29]))))
	if aF == aG {
		goto d
	}
	n = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(n+f))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[31]))))
	ac = base.B2i32(p != y)
	if ac == 0 {
		goto C
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[29]))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[29]))))
	if aI == aJ {
		goto e
	}
	r = 0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	D = z
	E = A
	F = B
	G = C
	goto r
y:
	Z = base.B2i32(j == 0)
	if j == 0 {
		z = e
		A = h
		B = Z
		C = k
		goto b
	}
	q = e
	H = h
	I = Z
	J = k
	goto c
d:
	l = l + 1
	goto z
A:
	aE = base.B2i32(o == 0)
	if o == 0 {
		z = l
		A = ab
		B = aE
		C = x
		goto b
	}
	goto d
e:
	n = n + 1
	goto B
C:
	aH = base.B2i32(p == 0)
	if p == 0 {
		z = n
		A = ac
		B = aH
		C = y
		goto b
	}
	goto e
s:
	m.StepsLeft = b - 1
	Fn1725(m, s, 16815815, g)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto x
	}
	goto t
u:
	r = 1
	goto a
v:
	e = q + 1
	U = H
	V = I
	W = J
	goto n
w:
	m.G0 = g + 16
	m.StepsLeft = b
	return r
}
func Fn2490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aP, aQ, aR, aS, aT, d, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var n, h, B, ae, af, C, D, E, F, a3, a4, a5, a6, a7, a8, a9 int32
	var s, ba, ag, o, G, bb, bc, ah, H, bd, ai, be, bf, g, bg, bh int32
	var aj, ak, t, bi, al, am, an, i, ao, u, ap, I, bj, aq, ar, J int32
	var p, c, bk, bl, v, bm, w, bn, as, x, bo, K, l, at, au, av int32
	var aw, L, ax, ay, az, N, aA, aB, bp, q, aC, aD, r, j, bq, aE int32
	var br, bs, aF, bt, O, bu, P, bv, bw, bx, aG, y, by, aH, aI, z int32
	var Q, bz, aJ, R, aK, bA, aL, aM, bB, aN, S, bC, T, U, V, W int32
	var X, Y, Z, aa, bD, bE, bF, bG, bH, bI, e, bJ, bK, bL int32
	var bM, aO, A, ab, k, ac, ad int64
	f = 0
	aP = m.G1
	if aP == 2 {
		goto f
	}
	n = l0
	h = l1
	B = f
	ae = f
	af = f
	C = f
	D = f
	E = f
	F = f
	aO = 0
g:
	a3 = m.G1
	if a3 == 2 {
		goto h
	}
	s = f
i:
	ba = m.G1
	if ba == 0 {
		goto j
	}
	o = ae
	G = af
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	H = G
	A = aO
m:
	bd = m.G1
	ai = 0
	if base.B2i32(bd == ai)|base.B2i32(s == ai) != 0 {
		goto n
	}
	g = H
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	ak = B
	t = o
q:
	bi = m.G1
	if bi == 0 {
		goto r
	}
	al = t
	am = D
s:
	an = ak
	i = al
	ao = C
	u = am
	ap = E
	I = F
	ab = A
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = m.G1
	if bj == 0 {
		goto u
	}
	J = an
	p = ao
	c = ap
v:
	bk = m.G1
	if bk == 0 {
		goto w
	}
	r = J
	j = I
	k = ab
x:
	bq = m.G1
	if r != 0 {
		goto y
	}
	aE = 1
z:
	if aE != 0 {
		goto A
	}
	P = r
B:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(s == 2) != 0 {
		goto C
	}
	aG = P
D:
	y = aG
E:
	by = m.G1
	if by == 0 {
		goto F
	}
	aI = p
G:
	z = aI
	Q = j
	ac = k
d:
	bz = m.G1
	if bz == 0 {
		goto H
	}
	aL = i
I:
	aM = aL
J:
	bB = m.G1
	if bB != 0 {
		goto K
	}
	aN = g
L:
	S = aN
e:
	bC = m.G1
	if bC == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 44
	aT = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bM = *(*int64)(unsafe.Add(a, uint32(d)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = aU
	h = a2
	B = aW
	ae = aV
	af = aX
	C = aY
	D = aZ
	E = a0
	F = a1
	aO = bM
	goto g
c:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aa
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = Z
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 44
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
	s = a9
	goto i
j:
	ag = 0
	o = ag
	G = base.B2i32(h == ag)
	goto k
l:
	if G != 0 {
		S = o
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = bc<<2 + 4
	H = ah
	A = base.I64_extend_i32_u(ah)
	goto m
n:
	m.StepsLeft = b - 1
	be = Fn1684(m, n, A)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		T = B
		U = o
		V = H
		W = C
		X = D
		Y = E
		Z = F
		ad = A
		aa = 0
		goto c
	}
	g = be
	goto o
p:
	bh = base.B2i32(g == 0)
	if g == 0 {
		S = o
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	ak = bh
	t = base.B2i32(aj <= 0)
	goto q
r:
	if t != 0 {
		aM = t
		goto J
	}
	al = 4
	am = 0
	goto s
u:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(h+i)))
	J = base.B2i32(ar == aq)
	p = aq
	c = ar
	goto v
w:
	if J != 0 {
		z = p
		Q = I
		ac = ab
		goto d
	}
	if c&3 == 0 {
		l = c
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bl == 0 {
		goto N
	}
	v = c + 1
	if v&3 == 0 {
		l = v
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bm == 0 {
		q = v
		goto b
	}
	w = c + 2
	if w&3 == 0 {
		l = w
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bn == 0 {
		q = w
		goto b
	}
	as = 3
	x = c + as
	if x&as == 0 {
		l = x
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bo == 0 {
		q = x
		goto b
	}
	K = c + 4
	if K&3 != 0 {
		q = K
		goto b
	}
	l = K
a:
	at = l - 5
	au = l - 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 4
	aw = at + av
	L = au + av
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	ay = -2139062144
	if (16843008-ax|ax)&ay == ay {
		at = aw
		au = L
		goto O
	}
	az = aw
	N = L
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 1
	aB = az + aA
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bp != 0 {
		az = aB
		N = N + aA
		goto P
	}
	q = aB
b:
	aC = q - c
Q:
	aD = aC + 1
	r = base.B2i32(n == 0)
	j = aD
	k = base.I64_extend_i32_u(aD)
	goto x
N:
	aC = 0
	goto Q
y:
	aE = bq
	goto z
A:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(s == 1) != 0 {
		goto R
	}
	O = r
S:
	bu = m.G1
	if bu == 0 {
		y = O
		goto E
	}
	P = O
	goto B
R:
	m.StepsLeft = b - 1
	bs = Fn1684(m, n, k)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bt = m.G1
	if bt == aF {
		T = r
		U = i
		V = g
		W = p
		X = u
		Y = c
		Z = j
		ad = k
		aa = aF
		goto c
	}
	O = bs
	goto S
C:
	m.StepsLeft = b - 1
	bw = Fn1669(m, k)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		T = P
		U = i
		V = g
		W = p
		X = u
		Y = c
		Z = j
		ad = k
		aa = 2
		goto c
	}
	aG = bw
	goto D
F:
	aH = 0
	if y == aH {
		z = aH
		Q = j
		ac = k
		goto d
	}
	if j != 0 {
		goto T
	}
U:
	aI = y
	goto G
T:
	base.MemoryCopy(m, y, c, j)
	goto U
H:
	*(*int32)(unsafe.Add(a, uint32(i+g))) = z
	aJ = i + 4
	R = u + 1
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	bA = base.B2i32(R < aK)
	if R < aK {
		an = bA
		i = aJ
		ao = z
		u = R
		ap = c
		I = Q
		ab = ac
		goto t
	}
	aL = aJ
	goto I
K:
	aN = aM
	goto L
M:
	m.StepsLeft = b
	return S
}
func Fn2602(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, aA, aB, aC, aD, aE, e, aF, aG, aH, aI, aJ, aK, b, n, f int32
	var V, W, X, aL, aM, aN, aO, aP, aQ, aR, h, aS, aT, Y, Z, o int32
	var d, p, aU, aV, aW, aX, aa, q, r, s, aY, ab, ac, aZ, a0, a1 int32
	var a2, a3, t, a4, a5, a6, a7, I, J, i, ad, a8, a9, ba, bb, bc int32
	var bd, be, ae, bf, bg, K, L, bh, af, bi, bj, ag, bk, bl, bm, bn int32
	var bo, bp, bq, u, br, bs, bt, ah, bu, N, bv, O, ai, aj, bw, bx int32
	var by, v, w, P, bz, ak, bA, bB, bC, bD, bE, x, bF, bG, bH, bI int32
	var Q, R, j, al, bJ, bK, bL, bM, bN, bO, bP, am, bQ, bR, S, T int32
	var bS, an, bT, bU, ao, bV, bW, bX, bY, bZ, b0, b1, y, b2, b3, b4 int32
	var ap, aq, b5, ar, as, z, A, b6, b7, B, b8, at, b9, au, av, U int32
	var ca, cb, cc, aw, k, cd, ax, C, ce, cf, ay, cg, ch, ci, cj, az int32
	var ck, cl, D, E, F, G, H, cm, cn, co, cp, cq, cr, g, cs, ct int32
	var cu int32
	_ = ch
	l = 0
	aA = m.G1
	if aA == 2 {
		goto d
	}
	b = l0
	n = l1
	f = l2
	V = l
	W = l
	X = l
e:
	aL = m.G1
	if aL == 2 {
		goto f
	}
	h = l
g:
	aS = m.G1
	if aS == 0 {
		goto h
	}
	o = V
	d = W
	p = X
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	q = f
	r = o
	s = p
k:
	aY = m.G1
	ab = 0
	if base.B2i32(aY == ab)|base.B2i32(h == ab) != 0 {
		goto l
	}
	N = r
m:
	bv = m.G1
	if bv == 0 {
		as = q
		z = N
		A = s
		goto n
	}
	O = q
	ai = N
	aj = s
o:
	bw = m.G1
	if bw == 0 {
		goto p
	}
	v = O
	w = ai
	P = aj
q:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	ar = w
s:
	as = v
	z = ar
	A = P
n:
	b6 = m.G1
	if b6 == 0 {
		goto t
	}
	B = as
u:
	b8 = m.G1
	if b8 == 0 {
		goto v
	}
	U = B
w:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	aw = U
y:
	k = aw
z:
	cd = m.G1
	if base.B2i32(cd == 0)&base.B2i32(n == 2) != 0 {
		goto A
	}
	ay = b
B:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	cj = m.G1
	if cj == 0 {
		goto E
	}
F:
	m.StepsLeft = c
	return
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 24
	aE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = aF
	n = aK
	f = aG
	V = aH
	W = aI
	X = aJ
	goto e
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = H
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = G
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 24
	m.StepsLeft = c
	return
f:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	h = aR
	goto g
h:
	aT = m.G0
	Y = aT - 32
	m.G0 = Y
	Z = int32(*(*int16)(unsafe.Add(a, uint32(f)+32)))
	o = base.B2i32(Z < 0)
	d = Y
	p = Z
	goto i
j:
	if o != 0 {
		O = f
		ai = o
		aj = p
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aX+p*12)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	q = aa
	r = aV
	s = 1555
	goto k
l:
	ac = 0
	aZ = m.G1
	if aZ == 2 {
		goto G
	}
	I = r
	J = 16812285
	i = d
	ad = ac
H:
	a8 = m.G1
	if a8 == 2 {
		goto I
	}
	ae = ac
J:
	bf = m.G1
	if bf == 0 {
		goto K
	}
	L = ad
L:
	bh = m.G1
	af = 0
	if base.B2i32(bh == af)|base.B2i32(ae == af) != 0 {
		goto M
	}
	ag = i
N:
	bk = m.G1
	if bk == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bu = m.G1
	if bu == 1 {
		D = b
		E = q
		F = r
		G = s
		H = 0
		goto a
	}
	N = ah
	goto m
G:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 16
	a3 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	I = a4
	J = a5
	i = a6
	ad = a7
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
	u = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = L
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	ah = 0
	goto b
I:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ae = be
	goto J
K:
	bg = m.G0
	K = bg - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = i
	L = K
	goto L
M:
	m.StepsLeft = c - 1
	bi = Fn1740(m, I, J, i)
	a = m.M
	c = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto P
	}
	ag = bi
	goto N
O:
	m.G0 = L + 16
	ah = ag
	goto b
p:
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = by
	v = d + 16
	w = bx
	P = 2579
	goto q
r:
	ak = 0
	bA = m.G1
	if bA == 2 {
		goto Q
	}
	Q = w
	R = 16894782
	j = v
	al = ak
R:
	bJ = m.G1
	if bJ == 2 {
		goto S
	}
	am = ak
T:
	bQ = m.G1
	if bQ == 0 {
		goto U
	}
	T = al
V:
	bS = m.G1
	an = 0
	if base.B2i32(bS == an)|base.B2i32(am == an) != 0 {
		goto W
	}
	ao = j
X:
	bV = m.G1
	if bV == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = 1
	b5 = m.G1
	if b5 == aq {
		D = b
		E = v
		F = w
		G = P
		H = aq
		goto a
	}
	ar = ap
	goto s
Q:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(x)))
	bG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Q = bF
	R = bG
	j = bH
	al = bI
	goto R
Z:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = T
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	ap = 0
	goto c
S:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	am = bP
	goto T
U:
	bR = m.G0
	S = bR - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = j
	T = S
	goto V
W:
	m.StepsLeft = c - 1
	bT = Fn1740(m, Q, R, j)
	a = m.M
	c = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto Z
	}
	ao = bT
	goto X
Y:
	m.G0 = T + 16
	ap = ao
	goto c
t:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = b7
	goto u
v:
	if B != 0 {
		k = B
		goto z
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at == 0 {
		goto aa
	}
	av = at
ab:
	U = av
	goto w
aa:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+27)))
	au = b9 | 128
	*(*uint16)(unsafe.Add(a, uint32(b)+27)) = uint16(au)
	av = au
	goto ab
x:
	m.StepsLeft = c - 1
	cb = Fn1845(m, b)
	a = m.M
	c = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		D = b
		E = U
		F = z
		G = A
		H = 2
		goto a
	}
	aw = cb
	goto y
A:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ax != 0 {
		goto ac
	}
	C = b
ad:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(C)+27)))
	cf = ce | 2
	*(*uint16)(unsafe.Add(a, uint32(C)+27)) = uint16(cf)
	ay = C
	goto B
ac:
	C = ax
	goto ad
C:
	m.StepsLeft = c - 1
	ch = Fn2289(m, k, 71, A, n, 0, z, -7)
	a = m.M
	c = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		D = ay
		E = k
		F = z
		G = A
		H = 3
		goto a
	}
	goto D
E:
	az = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if 0 < az {
		goto ae
	}
af:
	m.G0 = d + 32
	goto F
ae:
	ck = *(*int32)(unsafe.Add(a, uint32(k)+104))
	cl = 2
	*(*uint16)(unsafe.Add(a, uint32(ck+az*20-18))) = uint16(cl)
	goto af
}
func Fn2612(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bj, bk, bl, bm, bn, g, bo, bp, bq, br, bs, bt, U, aq, V int32
	var W, X, Y, bu, bv, bw, bx, by, bz, bA, k, bB, bC, ar, bD, d int32
	var s, bE, as, l, bF, bG, bH, bI, bJ, n, bK, bL, bM, bN, bO, c int32
	var at, au, Z, t, bP, bQ, bR, bS, bT, bU, bV, aa, bW, av, f, u int32
	var bX, bY, h, v, bZ, ab, b0, aw, ax, ay, w, x, b1, az, aA, b2 int32
	var b3, ac, b4, aB, b5, b6, b7, b8, aC, b9, aD, aE, y, z, ad, ae int32
	var ca, cb, cc, A, aF, aG, af, cd, aH, ce, cf, cg, ag, ch, ci, aI int32
	var aJ, cj, aK, aL, aM, aN, aO, ck, cl, cm, cn, co, cp, o, cq, cr int32
	var cs, i, ct, e, cu, B, cv, aP, cw, aQ, C, p, D, cx, aR, cy int32
	var cz, cA, cB, cC, E, cD, cE, cF, cG, ah, ai, F, aS, cH, cI, cJ int32
	var cK, cL, cM, cN, aT, cO, cP, aj, ak, cQ, aU, cR, cS, cT, cU, cV int32
	var cW, cX, cY, G, cZ, c0, c1, aV, c2, c3, c4, H, c5, aW, I, aX int32
	var q, c6, c7, J, c8, aY, c9, da, db, dc, dd, K, de, df, dg, dh int32
	var al, am, L, aZ, di, dj, dk, dl, dm, dn, do, a0, dp, dq, an, ao int32
	var dr, a1, ds, dt, du, dv, dw, dx, dy, dz, N, dA, dB, dC, dD, dE int32
	var a2, O, a3, a4, a5, a6, a7, a8, a9, ba, dF, ap, dG, bb, dH, dI int32
	var P, Q, R, S, T, dJ, dK, dL, dM, dN, dO, j, dP, dQ, dR int32
	var dS, bc, bd, be, bf, bg, bh, bi int64
	r = 0
	bj = m.G1
	if bj == 2 {
		goto g
	}
	U = l0
	aq = l1
	V = l2
	W = r
	X = r
	Y = r
h:
	bu = m.G1
	if bu == 2 {
		goto i
	}
	k = r
j:
	bB = m.G1
	if bB == 0 {
		goto k
	}
	d = aq
	s = V
l:
	bE = m.G1
	as = 0
	if base.B2i32(bE == as)|base.B2i32(k == as) != 0 {
		goto m
	}
	e = s
n:
	cu = m.G1
	if cu == 0 {
		goto o
	}
	C = W
	p = X
	D = Y
p:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
r:
	c3 = m.G1
	if c3 == 0 {
		goto s
	}
	H = C
t:
	c5 = m.G1
	if c5 == 0 {
		goto u
	}
	aW = H
v:
	I = aW
	aX = p
	q = D
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = m.G1
	if c6 == 0 {
		goto x
	}
	J = aX
y:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
A:
	dE = m.G1
	if dE == 0 {
		goto B
	}
	a5 = I
	a6 = J
	a7 = q
C:
	a8 = a5
	a9 = a6
	ba = a7
D:
	dF = m.G1
	if dF != 0 {
		goto E
	}
	ap = d + 24
F:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
H:
	dI = m.G1
	if dI == 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return
g:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 24
	bn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	br = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = bo
	aq = bt
	V = bp
	W = bq
	X = br
	Y = bs
	goto h
b:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = T
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = S
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 24
	m.StepsLeft = b
	return
i:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	k = bA
	goto j
k:
	bC = m.G0
	ar = bC - 48
	m.G0 = ar
	bD = *(*int32)(unsafe.Add(a, uint32(V)))
	d = ar
	s = bD
	goto l
m:
	l = 0
	bF = m.G1
	if bF == 2 {
		goto K
	}
	c = s
	at = l
	au = l
	Z = l
	t = l
L:
	bP = m.G1
	if bP == 2 {
		goto M
	}
	aa = l
N:
	bW = m.G1
	if bW == 0 {
		goto O
	}
	f = at
	u = au
P:
	bX = m.G1
	if bX == 0 {
		goto Q
	}
	h = u
	v = Z
R:
	bZ = m.G1
	if bZ == 0 {
		goto S
	}
	w = v
	x = t
T:
	b1 = m.G1
	az = 0
	if base.B2i32(b1 == az)|base.B2i32(aa == az) != 0 {
		goto U
	}
	ac = f
V:
	b4 = m.G1
	if b4 == 0 {
		goto W
	}
	aD = ac
	aE = h
X:
	y = aD
	z = aE
	ad = w
	ae = x
c:
	ca = m.G1
	if ca == 0 {
		goto Y
	}
	A = y
	aF = z
	aG = ad
	af = ae
Z:
	cd = m.G1
	if cd == 0 {
		goto aa
	}
ab:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(aa == 1) != 0 {
		goto ac
	}
	aI = af
ad:
	aJ = aI
ae:
	cj = m.G1
	if cj == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ct = m.G1
	if ct == 1 {
		P = s
		Q = W
		R = X
		S = Y
		T = 0
		goto b
	}
	e = i
	goto n
K:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	bL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = bK
	at = bO
	au = bL
	Z = bM
	t = bN
	goto L
d:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aO
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aN
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
	i = 0
	goto a
M:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aa = bV
	goto N
O:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	f = av
	u = base.B2i32(av&18 == 0)
	goto P
Q:
	if u != 0 {
		A = f
		aF = u
		aG = Z
		af = t
		goto Z
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = bY
	v = base.B2i32(f&1024 == 0)
	goto R
S:
	if v != 0 {
		y = f
		z = h
		ad = v
		ae = t
		goto c
	}
	ab = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = b0 + h
	if aw <= ab {
		goto ag
	}
	ay = aw
ah:
	w = ay
	x = ab
	goto T
ag:
	ax = 1
	if f&16 == 0 {
		y = f
		z = h
		ad = ax
		ae = ab
		goto c
	}
	ay = ax
	goto ah
U:
	aA = 1
	m.StepsLeft = b - 1
	b2 = Fn1726(m, c, w, aA)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == aA {
		aK = f
		aL = h
		aM = w
		aN = x
		aO = 0
		goto d
	}
	ac = b2
	goto V
W:
	if ac != 0 {
		aJ = x
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB != 0 {
		goto ai
	}
aj:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = b7 + b8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	aD = b9 & -1537
	aE = aC
	goto X
ai:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, b5+b6, int32(0), aB)
	goto aj
Y:
	cb = y | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(cb)
	if z != 0 {
		cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
		i = cc
		goto a
	}
	i = 0
	goto a
aa:
	aH = 514
	if A&aH != aH {
		goto ak
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if ce == 1 {
		cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
		i = cf
		goto a
	}
ak:
	if A&1 == 0 {
		goto ab
	}
	i = 0
	goto a
ac:
	ag = 1
	m.StepsLeft = b - 1
	ch = Fn1677(m, c, ag)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == ag {
		aK = A
		aL = aF
		aM = aG
		aN = af
		aO = ag
		goto d
	}
	aI = ch
	goto ad
af:
	i = aJ
	goto a
o:
	B = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aP = 100
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cv*aP + aP
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if cw != 0 {
		goto al
	}
	aQ = 16
am:
	dS = *(*int64)(unsafe.Add(a, uint32(aQ+e)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dS
	C = d + 24
	p = d + 16
	D = B
	goto p
al:
	aQ = 8
	goto am
q:
	aR = 0
	cy = m.G1
	if cy == 2 {
		goto an
	}
	ah = C
	ai = 16784366
	F = p
	aS = aR
ao:
	cH = m.G1
	if cH == 2 {
		goto ap
	}
	aT = aR
aq:
	cO = m.G1
	if cO == 0 {
		goto ar
	}
	ak = aS
as:
	cQ = m.G1
	aU = 0
	if base.B2i32(cQ == aU)|base.B2i32(aT == aU) != 0 {
		goto at
	}
au:
	cS = m.G1
	if cS == 0 {
		goto av
	}
e:
	aV = 1
	c2 = m.G1
	if c2 == aV {
		P = e
		Q = C
		R = p
		S = D
		T = aV
		goto b
	}
	goto r
an:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 16
	cC = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	cE = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ah = cD
	ai = cE
	F = cF
	aS = cG
	goto ao
aw:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ah
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ak
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 16
	goto e
ap:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aT = cN
	goto aq
ar:
	cP = m.G0
	aj = cP - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = F
	ak = aj
	goto as
at:
	m.StepsLeft = b - 1
	Fn1673(m, ah, ai, F)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aw
	}
	goto au
av:
	m.G0 = ak + 16
	goto e
s:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	H = base.B2i32(c4 <= 0)
	goto t
u:
	if H != 0 {
		a8 = H
		a9 = p
		ba = D
		goto D
	}
	aW = 0
	goto v
x:
	bc = 1
	bd = *(*int64)(unsafe.Add(a, uint32(e)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	be = *(*int64)(unsafe.Add(a, uint32(q+c7)))
	bf = be + bc
	if uint64(bf*11) < uint64(bd*10) {
		goto ax
	}
	bg = bc
ay:
	bh = base.I64_div_u_s(bd+be, bf)
	if bh == 2 {
		goto az
	}
	bi = bh
aA:
	*(*int64)(unsafe.Add(a, uint32(d))) = bi
	J = d + 24
	goto y
ax:
	bg = 2
	goto ay
az:
	bi = bg
	goto aA
z:
	aY = 0
	c9 = m.G1
	if c9 == 2 {
		goto aB
	}
	al = J
	am = 16784365
	L = d
	aZ = aY
aC:
	di = m.G1
	if di == 2 {
		goto aD
	}
	a0 = aY
aE:
	dp = m.G1
	if dp == 0 {
		goto aF
	}
	ao = aZ
aG:
	dr = m.G1
	a1 = 0
	if base.B2i32(dr == a1)|base.B2i32(a0 == a1) != 0 {
		goto aH
	}
aI:
	dt = m.G1
	if dt == 0 {
		goto aJ
	}
f:
	dD = m.G1
	if dD == 1 {
		P = e
		Q = I
		R = J
		S = q
		T = 2
		goto b
	}
	goto A
aB:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(K)))
	df = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(K)+12))
	al = de
	am = df
	L = dg
	aZ = dh
	goto aC
aK:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(N))) = al
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ao
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 16
	goto f
aD:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	a0 = do
	goto aE
aF:
	dq = m.G0
	an = dq - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = L
	ao = an
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn1673(m, al, am, L)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aK
	}
	goto aI
aJ:
	m.G0 = ao + 16
	goto f
B:
	a2 = q + 8
	O = I + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a4 = base.B2i32(O < a3)
	if O < a3 {
		I = O
		aX = a4
		q = a2
		goto w
	}
	a5 = O
	a6 = a4
	a7 = a2
	goto C
E:
	ap = e
	goto F
G:
	bb = 1
	m.StepsLeft = b - 1
	Fn1810(m, U, ap, bb)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == bb {
		P = ap
		Q = a8
		R = a9
		S = ba
		T = 3
		goto b
	}
	goto H
I:
	m.G0 = d + 48
	goto J
}
func Fn2739(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, am, an, ao, ap, aq, u, ar, as, at, au, c, L, p, B, av int32
	var aw, ax, ay, az, aA, aB, g, aC, aD, v, aE, N, O, aF, aG, d int32
	var aH, aI, aJ, w, C, aK, aL, P, aM, e, aN, aO, q, Q, aP, D int32
	var aQ, aR, n, aS, aT, aU, aV, aW, R, aX, aY, aZ, a0, a1, S, a2 int32
	var a3, o, E, a4, a5, a6, a7, a8, a9, ba, F, bb, bc, T, bd, r int32
	var U, V, be, W, bf, bg, bh, bi, bj, G, bk, X, bl, f, H, bm int32
	var bn, bo, bp, Y, bq, Z, I, br, aa, bs, bt, ab, ac, s, bu, ad int32
	var ae, af, ag, bv, bw, bx, by, bz, bA, ah, bB, bC, bD, bE, bF, bG int32
	var bH, x, bI, ai, bJ, bK, J, bL, y, bM, bN, z, bO, aj, bP, bQ int32
	var t, bR, bS, ak, al, bT, bU, h, i, j, k, l, bV, bW, bX, bY int32
	var bZ, b0, A, b1, b2, b3 int32
	_ = bP
	K = 0
	am = m.G1
	if am == 2 {
		goto f
	}
	c = l0
	L = l1
	p = l2
	B = K
g:
	av = m.G1
	if av == 2 {
		goto h
	}
	g = K
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	v = L
k:
	aE = m.G1
	N = 0
	if base.B2i32(aE == N)|base.B2i32(g == N) != 0 {
		goto l
	}
	d = v
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	w = p
	C = B
o:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
	e = w
q:
	aN = m.G1
	aO = m.G1
	if aO != 0 {
		goto r
	}
	q = base.B2i32(e == 0)
s:
	if q != 0 {
		goto t
	}
	Q = 1
u:
	if Q != 0 {
		goto v
	}
	ak = c
	al = q
w:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 8) != 0 {
		goto x
	}
c:
	m.StepsLeft = b
	return
f:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	as = *(*int32)(unsafe.Add(a, uint32(u)+8))
	at = *(*int32)(unsafe.Add(a, uint32(u)+12))
	au = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = ar
	L = au
	p = as
	B = at
	goto g
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = l
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	m.StepsLeft = b
	return
h:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	g = aB
	goto i
j:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	v = aD
	goto k
l:
	O = 1
	m.StepsLeft = b - 1
	aF = Fn2729(m, c, v, O)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == O {
		h = c
		i = v
		j = p
		k = B
		l = 0
		goto a
	}
	d = aF
	goto m
n:
	aI = base.B2i32(d == 0)
	if d == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	w = aJ
	C = aI
	goto o
p:
	m.StepsLeft = b - 1
	aL = Fn2729(m, c, w, 0)
	a = m.M
	b = m.StepsLeft
	P = 1
	aM = m.G1
	if aM == P {
		h = c
		i = d
		j = w
		k = C
		l = P
		goto a
	}
	e = aL
	goto q
r:
	q = C
	goto s
t:
	Q = aN
	goto u
v:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	n = q
z:
	aS = m.G1
	if aS == 0 {
		goto A
	}
B:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	aV = m.G1
	if aV == 0 {
		t = c
		goto d
	}
E:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	bF = m.G1
	if bF == 0 {
		t = c
		goto d
	}
H:
	bG = m.G1
	if bG == 0 {
		goto I
	}
	x = c
J:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 5) != 0 {
		goto K
	}
	J = x
L:
	bL = m.G1
	if bL == 0 {
		t = J
		goto d
	}
	y = J
M:
	bM = m.G1
	if bM == 0 {
		goto N
	}
	z = y
O:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 6) != 0 {
		goto P
	}
Q:
	t = z
d:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 7) != 0 {
		goto R
	}
S:
	ak = t
	al = n
	goto w
y:
	D = 0
	m.StepsLeft = b - 1
	aQ = Fn2740(m, d, D, e, D, D)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		h = c
		i = d
		j = e
		k = q
		l = 2
		goto a
	}
	n = aQ
	goto z
A:
	switch n {
	case 0:
	default:
		y = c
		goto M
	case 3:
		goto E
	case 4:
		goto H
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn2730(m, c, d)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		h = c
		i = d
		j = e
		k = n
		l = 3
		goto a
	}
	goto D
F:
	R = 0
	aX = m.G1
	if aX == 2 {
		goto T
	}
	o = c
	E = R
U:
	a4 = m.G1
	if a4 == 2 {
		goto V
	}
	F = R
W:
	bb = m.G1
	bc = m.G1
	if bc != 0 {
		goto X
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(T)+17)))
	r = T
	U = base.B2i32(bd&144 == 0)
Y:
	if U != 0 {
		goto Z
	}
	V = 1
aa:
	if V != 0 {
		goto ab
	}
ac:
	bi = m.G1
	if bi == 0 {
		goto ad
	}
ae:
	G = r
af:
	bk = m.G1
	if bk == 0 {
		goto ag
	}
	f = o
	H = G
ah:
	bm = m.G1
	if bm == 0 {
		goto ai
	}
	I = H
aj:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(F == 1) != 0 {
		goto ak
	}
al:
	bt = m.G1
	if bt == 0 {
		goto am
	}
b:
	bE = m.G1
	if bE == 1 {
		h = c
		i = d
		j = e
		k = n
		l = 4
		goto a
	}
	goto G
T:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	o = a2
	E = a3
	goto U
e:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ag
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	goto b
V:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	F = ba
	goto W
X:
	r = E
	U = E
	goto Y
Z:
	V = bb
	goto aa
ab:
	be = m.G1
	W = 0
	if base.B2i32(be == W)|base.B2i32(F == W) != 0 {
		goto an
	}
ao:
	bg = m.G1
	if bg == 0 {
		goto ap
	}
	goto ac
an:
	m.StepsLeft = b - 1
	Fn1730(m, r)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		ae = o
		af = r
		ag = 0
		goto e
	}
	goto ao
ap:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	G = bh
	goto af
ad:
	bj = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(bj)
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 7
	X = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(X)+83)))
	f = X
	H = bl
	goto ah
ai:
	if H != 0 {
		goto b
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+84)))
	if bn != 0 {
		goto b
	}
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+83)) = uint8(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if 0 < bp {
		goto aq
	}
ar:
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+332)) = uint16(Y)
	bq = *(*int32)(unsafe.Add(a, uint32(f)+328))
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = bq + 1
	Z = *(*int32)(unsafe.Add(a, uint32(f)+288))
	if Z == Y {
		goto b
	}
	I = Z
	goto aj
aq:
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = 1
	goto ar
ak:
	m.StepsLeft = b - 1
	Fn1725(m, I, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bs = m.G1
	if bs == aa {
		ae = f
		af = I
		ag = aa
		goto e
	}
	goto al
am:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+288))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 7
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+164))
	if ac == 0 {
		goto b
	}
	s = ac
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 7
	bu = *(*int32)(unsafe.Add(a, uint32(s)+40))
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = bu + 1
	ad = *(*int32)(unsafe.Add(a, uint32(s)+164))
	if ad != 0 {
		s = ad
		goto as
	}
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	x = bH
	goto J
K:
	ai = 1
	m.StepsLeft = b - 1
	bJ = Fn1729(m, x, 16834234, -1, ai, -1)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == ai {
		h = x
		i = d
		j = e
		k = n
		l = 5
		goto a
	}
	J = bJ
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = 1
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	z = bN
	goto O
P:
	aj = 1
	m.StepsLeft = b - 1
	bP = Fn1729(m, z, 16923905, -1, aj, -1)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == aj {
		h = z
		i = d
		j = e
		k = n
		l = 6
		goto a
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2222(m, e)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		h = t
		i = d
		j = e
		k = n
		l = 7
		goto a
	}
	goto S
x:
	m.StepsLeft = b - 1
	Fn2222(m, d)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		h = ak
		i = d
		j = e
		k = al
		l = 8
		goto a
	}
	goto c
	goto c
}
func Fn2893(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aq, ar, as, at, au, d, av, aw, ax, ay, az, aA, aB, j, v int32
	var w, J, K, h, L, aC, aD, aE, aF, aG, aH, aI, o, aJ, aK, N int32
	var p, k, q, aL, n, O, P, aM, Q, aN, r, c, aO, x, aP, aQ int32
	var R, S, T, U, s, aR, V, W, aS, aT, X, Y, t, aU, aV, aW int32
	var Z, y, aX, z, aY, aa, aZ, e, a0, ab, ac, ad, ae, af, a1, a2 int32
	var a3, ag, ah, a4, a5, A, B, C, D, a6, a7, a8, a9, ba, bb, f int32
	var bc, bd, be int32
	var ai, bf, bg, g, E, aj, ak, al, l, am, an, bh, F, G, H, u int64
	var ao, ap, I int64
	i = 0
	ai = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	j = l0
	g = l1
	v = i
	w = i
	J = i
	K = i
	h = 1
	L = i
	E = ai
f:
	aC = m.G1
	if aC == 2 {
		goto g
	}
	o = i
h:
	aJ = m.G1
	if aJ == 0 {
		goto i
	}
	p = J
	k = K
	q = L
	ak = ai
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	n = w
	al = E
l:
	O = v
	P = p
	l = al
	am = ak
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = m.G1
	if aM == 0 {
		goto n
	}
	r = O
	c = P
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
	x = r
	F = am
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	U = x
s:
	s = U
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = m.G1
	V = 0
	if base.B2i32(aR == V)|base.B2i32(o == V) != 0 {
		goto t
	}
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	y = s
w:
	aX = m.G1
	if aX == 0 {
		e = y
		goto a
	}
	z = y
x:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(o == 1) != 0 {
		goto y
	}
z:
	e = z
a:
	a0 = m.G1
	if a0 == 0 {
		goto A
	}
	ac = c
	ao = l
B:
	ad = e
	ae = n
	af = ac
	ap = ao
C:
	a1 = m.G1
	a2 = m.G1
	if a2 != 0 {
		goto D
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	ag = a3
E:
	if ag != 0 {
		goto F
	}
	ah = 1
G:
	if ah != 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 44
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bg = *(*int64)(unsafe.Add(a, uint32(d)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+40))
	j = av
	g = bf
	v = ax
	w = aB
	J = ay
	K = az
	h = aw
	L = aA
	E = bg
	goto f
b:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = D
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = B
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 44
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
	o = aI
	goto h
i:
	aK = *(*int32)(unsafe.Add(a, uint32(j)+28))
	N = *(*int32)(unsafe.Add(a, uint32(j)+24))
	aj = *(*int64)(unsafe.Add(a, uint32(N)+32))
	p = base.B2i32(aj <= 0)
	k = aK
	q = N
	ak = aj
	goto j
k:
	if p != 0 {
		ad = v
		ae = w
		af = p
		ap = E
		goto C
	}
	n = q + 56
	al = 0
	goto l
n:
	Q = *(*int32)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(l)<<2)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	r = aN
	c = Q
	goto o
p:
	if r != 0 {
		e = r
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(c)))
	bh = *(*int64)(unsafe.Add(a, uint32(j)))
	x = base.B2i32(an == bh)
	F = an
	goto q
r:
	if x == 0 {
		goto J
	}
	S = base.B2i32(h == 0)
	if h == 0 {
		z = S
		goto x
	}
	T = S
K:
	U = T
	goto s
J:
	aQ = base.B2i32(h == 0)
	if h == 0 {
		e = aQ
		goto a
	}
	R = base.B2i32(F < g)
	if F < g {
		T = R
		goto K
	}
	e = R
	goto a
t:
	W = 1
	m.StepsLeft = b - 1
	Fn2894(m, k, c, W, g)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == W {
		A = s
		B = n
		C = c
		I = l
		D = 0
		goto b
	}
	goto u
v:
	X = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if X != 0 {
		e = X
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Y != 0 {
		e = Y
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU)+4)))
	G = *(*int64)(unsafe.Add(a, uint32(c+aV*104)+168))
	if base.B2i32(t == 0)&base.B2i32(g <= G) != 0 {
		e = t
		goto a
	}
	aW = base.B2i32(t == 0)
	if t == 0 {
		s = aW
		goto c
	}
	Z = base.B2i32(g < G)
	if g < G {
		s = Z
		goto c
	}
	y = Z
	goto w
y:
	m.StepsLeft = b - 1
	Fn2894(m, k, c, 0, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aZ = m.G1
	if aZ == aa {
		A = z
		B = n
		C = c
		I = l
		D = aa
		goto b
	}
	goto z
A:
	H = *(*int64)(unsafe.Add(a, uint32(q)+32))
	u = l + 1
	ab = base.B2i32(u < H)
	if u < H {
		O = e
		P = ab
		l = u
		am = H
		goto m
	}
	ac = ab
	ao = u
	goto B
D:
	ag = h
	goto E
F:
	ah = a1
	goto G
H:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(o == 2) != 0 {
		goto L
	}
d:
	goto I
L:
	m.StepsLeft = b - 1
	Fn2899(m, j)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		A = ad
		B = ae
		C = af
		I = ap
		D = 2
		goto b
	}
	goto d
	goto d
}
func Fn2943(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, at, au, av, aw, ax, g, ay, az, aA, aB, d, h, b, O, aC int32
	var aD, aE, aF, aG, aH, aI, i, aJ, aK, P, aL, Q, aM, aN, z, R int32
	var S, A, B, aO, T, aP, aQ, aR, q, U, V, C, D, aS, aT, W int32
	var E, aU, X, aV, aW, aX, r, aY, e, aZ, a0, a1, Y, Z, aa, F int32
	var ab, a2, ac, G, a3, a4, a5, s, ad, H, ae, af, ag, a6, a7, I int32
	var J, K, ah, ai, a8, j, a9, aj, ba, bb, k, l, bc, ak, bd, be int32
	var bf, t, bg, al, am, bh, an, L, bi, bj, bk, u, bl, ao, ap, bm int32
	var n, bn, aq, v, w, x, bo, bp, bq, br, bs, bt, o, bu, bv, bw int32
	var bx, f, p, ar, as, y int64
	N = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	d = l0
	h = l1
	b = l2
	O = N
	f = 0
g:
	aC = m.G1
	if aC == 2 {
		goto h
	}
	i = N
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	R = h
	S = O
k:
	A = R
	B = S
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aO = m.G1
	T = 0
	if base.B2i32(aO == T)|base.B2i32(i == T) != 0 {
		goto m
	}
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	C = A
	D = B
p:
	aS = m.G1
	if aS == 0 {
		goto q
	}
	E = C
r:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
t:
	aW = m.G1
	if aW == 0 {
		goto u
	}
	k = E
	l = D
v:
	bc = m.G1
	if l != 0 {
		goto w
	}
	ak = 1
x:
	if ak != 0 {
		goto y
	}
	am = l
z:
	bh = m.G1
	if bh == 0 {
		goto A
	}
	L = am
	p = f
B:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
	u = L
D:
	bl = m.G1
	if u != 0 {
		goto E
	}
	ao = 1
F:
	if ao == 0 {
		n = u
		as = p
		goto G
	}
	ap = u
	ar = p
H:
	bm = m.G1
	if bm == 0 {
		goto I
	}
	n = ap
	as = ar
G:
	bn = m.G1
	if bn == 0 {
		goto J
	}
a:
	m.StepsLeft = c
	return
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bx = *(*int64)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ay
	h = aB
	b = az
	O = aA
	f = bx
	goto g
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = x
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = y
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 24
	m.StepsLeft = c
	return
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	i = aI
	goto i
j:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aK == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if P != 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), int32(104))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL - Q
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	if aN == Q {
		goto K
	}
	z = 1292
L:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	R = z
	S = P
	goto k
K:
	z = 1291
	goto L
m:
	m.StepsLeft = c - 1
	Fn2901(m, d, b)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		v = A
		w = B
		y = f
		x = 0
		goto b
	}
	goto n
o:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if aR != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = base.B2i32(U == 4)
	if U == 4 {
		A = q
		B = V
		goto l
	}
	C = q
	D = V
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4
	aT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	W = aT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	E = W
	goto r
s:
	m.StepsLeft = c - 1
	Fn2921(m, d, b, 0)
	a = m.M
	c = m.StepsLeft
	X = 1
	aV = m.G1
	if aV == X {
		v = E
		w = D
		y = f
		x = X
		goto b
	}
	goto t
u:
	aX = m.G0
	r = aX - 16
	m.G0 = r
	aY = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if aY == 0 {
		goto M
	}
N:
	m.G0 = r + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	if aj <= 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, _consts[32]))
	k = aj
	l = bb
	goto v
M:
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+68))
	if a0 == 1 {
		goto O
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	s = a5 + e
	ad = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	H = ad & 255
	if 0 <= ad {
		goto P
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	af = ae & 255
	if 0 <= ae {
		goto Q
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(s)+2)))
	if 0 <= ag {
		goto R
	}
	m.StepsLeft = c - 1
	a6 = Fn2902(m, s, r+8)
	a = m.M
	c = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	I = a6
	J = a7 & 2147483647
d:
	K = J
	ah = I + e
S:
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = int32(uint32(K) >> (uint(ai) % 32))
	a8 = K & ai
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(a8)
	j = ah
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(j)
	goto N
O:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if Y < aa {
		goto T
	}
	F = aa
U:
	if F <= e {
		goto V
	}
	ab = *(*int32)(unsafe.Add(a, uint32(Z)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+e))))
	if a2 != 0 {
		goto W
	}
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(ac)
	G = e + ac
	if F <= G {
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(G+ab))))
	if a3 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	j = e + 2
	goto c
T:
	F = Y
	goto U
V:
	j = e
	goto c
W:
	j = e
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	j = G
	goto c
P:
	K = H
	ah = e + 1
	goto S
Q:
	I = 2
	J = H<<7&16256 | af
	goto d
R:
	I = 3
	J = af<<7&16256 | H<<14&2080768 | ag
	goto d
w:
	ak = bc
	goto x
y:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 2) != 0 {
		goto X
	}
	t = l
Y:
	bg = m.G1
	if t != 0 {
		goto Z
	}
	al = 1
aa:
	if al == 0 {
		ap = t
		ar = f
		goto H
	}
	am = t
	goto z
X:
	m.StepsLeft = c - 1
	be = Fn1668(m)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		v = k
		w = l
		y = f
		x = 2
		goto b
	}
	t = be
	goto Y
Z:
	al = bg
	goto aa
A:
	an = k + 1
	L = an
	p = base.I64_extend_i32_u(an)<<2 + 8
	goto B
C:
	m.StepsLeft = c - 1
	bj = Fn1669(m, p)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		v = k
		w = L
		y = p
		x = 3
		goto b
	}
	u = bj
	goto D
E:
	ao = bl
	goto F
I:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 7
	m.StepsLeft = c
	return
J:
	aq = base.I32_wrap_i64(as)
	if aq != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	goto a
ab:
	base.MemoryFill(m, n, int32(0), aq)
	goto ac
}
func Fn3063(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bt, bu, bv, bw, bx, p, by, bz, bA, bB, bC, d, c, ar, q int32
	var as, bD, bE, bF, bG, bH, bI, bJ, g, bK, bL, at, r, C, bM, D int32
	var bN, au, av, aw, E, ax, s, F, bO, ay, G, bP, bQ, bR, bS, bT int32
	var h, bU, bV, bW, bX, bY, bZ, i, H, I, az, aA, aB, b0, b1, b2 int32
	var b3, b4, b5, b6, Z, b7, b8, J, aC, aD, b9, ca, cb, K, t, aa int32
	var cc, aE, aF, cd, ce, e, cf, cg, aG, j, ab, L, ac, ch, aH, aI int32
	var aJ, aK, ci, aL, aM, aN, aO, aP, cj, aQ, ck, cl, aR, aS, aT, aU int32
	var aV, cm, cn, co, cp, cq, cr, k, cs, ct, cu, aW, cv, ad, cw, u int32
	var ae, N, cx, aX, O, cy, af, cz, cA, cB, cC, cD, l, cE, cF, cG int32
	var cH, cI, cJ, ag, P, Q, R, aY, aZ, cK, cL, cM, cN, cO, cP, cQ int32
	var ah, cR, cS, ai, a0, cT, cU, cV, S, T, aj, cW, a1, a2, cX, cY int32
	var f, cZ, c0, a3, U, V, ak, c1, a4, a5, a6, c2, a7, a8, a9, ba int32
	var c3, bb, c4, c5, bc, bd, be, bf, c6, c7, c8, c9, da, db, n, dc int32
	var dd, de, bg, bh, df, o, dg, bi, bj, bk, W, X, dh, di, dj, al int32
	var dk, am, bl, bm, bn, dl, bo, an, ao, ap, dm, dn, Y, do, dp, dq int32
	var bp, bq, br, bs, dr, ds, aq, dt, du, dv, v, w, x, y, z, dw int32
	var dx, dy, dz, dA, dB, A, dC, dD, dE int32
	B = 0
	bt = m.G1
	if bt == 2 {
		goto i
	}
	d = l0
	c = l1
	ar = B
	q = B
	as = B
j:
	bD = m.G1
	if bD == 2 {
		goto k
	}
	g = B
l:
	bK = m.G1
	if bK == 0 {
		goto m
	}
	r = ar
	C = as
n:
	bM = m.G1
	if bM == 0 {
		goto o
	}
	D = r
p:
	bN = m.G1
	if bN == 0 {
		goto q
	}
	s = D
	F = q
r:
	bO = m.G1
	ay = 0
	if base.B2i32(bO == ay)|base.B2i32(g == ay) != 0 {
		goto s
	}
	ad = d
t:
	cw = m.G1
	if cw == 0 {
		am = ad
		bl = c
		bm = s
		bn = F
		goto u
	}
	u = ad
	ae = s
	N = F
d:
	cx = m.G1
	if cx == 0 {
		goto v
	}
	O = ae
w:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	o = u
y:
	dg = m.G1
	if dg == 0 {
		goto z
	}
	W = O
	X = N
A:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	al = c
C:
	dk = m.G1
	if dk == 0 {
		goto D
	}
E:
	am = o
	bl = al
	bm = W
	bn = X
u:
	dl = m.G1
	if dl == 0 {
		goto F
	}
	bo = am
	an = bl
	ao = bm
	ap = bn
G:
	dm = m.G1
	if dm == 0 {
		goto H
	}
	Y = bo
I:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
K:
	dq = m.G1
	if dq == 0 {
		goto L
	}
	bp = Y
	bq = an
	br = ao
	bs = ap
M:
	dr = m.G1
	if dr == 0 {
		goto N
	}
	aq = bp
O:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
Q:
	dv = m.G1
	if dv == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	bz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = by
	c = bC
	ar = bz
	q = bA
	as = bB
	goto j
a:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = z
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = C
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 20
	m.StepsLeft = b
	return 0
k:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	g = bJ
	goto l
m:
	bL = m.G0
	at = bL - 16
	m.G0 = at
	r = base.B2i32(c < 0)
	C = at
	goto n
o:
	if r != 0 {
		bo = d
		an = c
		ao = r
		ap = q
		goto G
	}
	if 536870912 <= uint32(c) {
		bp = d
		bq = c
		br = r
		bs = q
		goto M
	}
	D = base.B2i32(127 < uint32(c))
	goto p
q:
	if D != 0 {
		u = d
		ae = D
		N = q
		goto d
	}
	au = c << 2
	av = 12
	if uint32(av) < uint32(au) {
		goto S
	}
	aw = av
T:
	E = aw + 12
	ax = base.B2i32(base.B2i32(uint32(E) < 513) == 0)
	if base.B2i32(uint32(E) < 513) == 0 {
		u = d
		ae = E
		N = ax
		goto d
	}
	s = E
	F = ax
	goto r
S:
	aw = au
	goto T
s:
	G = 0
	bP = m.G1
	if bP == 2 {
		goto U
	}
	i = d
	H = 8199
	I = s
	az = G
	aA = G
	aB = G
V:
	b0 = m.G1
	if b0 == 2 {
		goto W
	}
	Z = G
X:
	b7 = m.G1
	if b7 == 0 {
		goto Y
	}
	K = az
	t = aA
	aa = aB
Z:
	cc = m.G1
	aE = 0
	if base.B2i32(cc == aE)|base.B2i32(Z == aE) != 0 {
		goto aa
	}
	e = I
ab:
	cf = m.G1
	cg = m.G1
	if cg != 0 {
		goto ac
	}
	aG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if e&3 != 0 {
		ab = i
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j&31 != 26 {
		ab = j
		goto b
	}
	if j&127002 == 53274 {
		ab = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j & -131078
	aI = j
	aJ = aG
	aK = t
ad:
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	aL = aI
	aM = aJ
	aN = aK
	aO = base.B2i32(ci&64 == 0)
ae:
	if aO != 0 {
		goto af
	}
	aP = 1
ag:
	if aP != 0 {
		goto ah
	}
ai:
	cl = m.G1
	if cl == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cv = m.G1
	if cv == 1 {
		v = d
		w = c
		x = s
		y = F
		z = 0
		goto a
	}
	ad = aW
	goto t
U:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 24
	bT = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = bU
	H = bZ
	I = bV
	az = bW
	aA = bX
	aB = bY
	goto V
f:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aV
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aa
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 24
	aW = 0
	goto e
W:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	Z = b6
	goto X
Y:
	b8 = m.G0
	J = b8 - 16
	m.G0 = J
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aC
	aD = 12
	b9 = *(*int32)(unsafe.Add(a, uint32(aC+28)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+aD)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+328)))
	K = J
	t = cb
	aa = J + aD
	goto Z
aa:
	aF = 1
	m.StepsLeft = b - 1
	cd = Fn4460(m, t, i, H, aF, I, aa)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == aF {
		aR = i
		aS = H
		aT = I
		aU = t
		aV = 0
		goto f
	}
	e = cd
	goto ab
ac:
	aL = i
	aM = H
	aN = t
	aO = i
	goto ae
b:
	L = int32(uint32(aG-12) >> 2)
	ac = 127
	ch = base.B2i32(uint32(L) < uint32(ac))
	if uint32(L) < uint32(ac) {
		goto ak
	}
	aH = ac
al:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aH<<19 | 1610612736
	aI = ab
	aJ = L
	aK = ch
	goto ad
ak:
	aH = L
	goto al
af:
	aP = cf
	goto ag
ah:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(Z == 1) != 0 {
		goto am
	}
an:
	goto ai
am:
	m.StepsLeft = b - 1
	Fn4461(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	ck = m.G1
	if ck == aQ {
		aR = aL
		aS = aM
		aT = e
		aU = aN
		aV = aQ
		goto f
	}
	goto an
aj:
	m.G0 = K + 16
	aW = e
	goto e
v:
	aX = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aX
	O = aX
	goto w
x:
	af = 0
	cz = m.G1
	if cz == 2 {
		goto ao
	}
	ag = O
	P = u
	Q = 7
	R = 24
	aY = af
	aZ = af
ap:
	cK = m.G1
	if cK == 2 {
		goto aq
	}
	ah = af
ar:
	cR = m.G1
	if cR == 0 {
		goto as
	}
	S = ag
	T = aY
	aj = aZ
at:
	cW = m.G1
	a1 = 0
	if base.B2i32(cW == a1)|base.B2i32(ah == a1) != 0 {
		goto au
	}
	f = S
av:
	cZ = m.G1
	c0 = m.G1
	if c0 != 0 {
		goto aw
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if f&3 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if U&31 != 26 {
		goto c
	}
	if U&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = U & -131078
	a5 = U
	a6 = a3
ax:
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	a7 = a5
	a8 = a6
	a9 = base.B2i32(c2&64 == 0)
ay:
	if a9 != 0 {
		goto az
	}
	ba = 1
aA:
	if ba != 0 {
		goto aB
	}
aC:
	c5 = m.G1
	if c5 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bh = 1
	df = m.G1
	if df == bh {
		v = u
		w = c
		x = O
		y = N
		z = bh
		goto a
	}
	o = bg
	goto y
ao:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 24
	cD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	cF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ag = cE
	P = cJ
	Q = cF
	R = cG
	aY = cH
	aZ = cI
	goto ap
h:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = bf
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aj
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 24
	bg = 0
	goto g
aq:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ah = cQ
	goto ar
as:
	cS = m.G0
	ai = cS - 16
	m.G0 = ai
	a0 = 12
	cT = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+a0)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+328)))
	S = cV
	T = ai
	aj = ai + a0
	goto at
au:
	a2 = 1
	m.StepsLeft = b - 1
	cX = Fn4460(m, S, P, Q, a2, R, aj)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == a2 {
		bc = S
		bd = Q
		be = R
		bf = 0
		goto h
	}
	f = cX
	goto av
aw:
	a7 = Q
	a8 = R
	a9 = P
	goto ay
c:
	V = int32(uint32(a3-12) >> 2)
	ak = 127
	c1 = base.B2i32(uint32(V) < uint32(ak))
	if uint32(V) < uint32(ak) {
		goto aE
	}
	a4 = ak
aF:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = a4<<19 | 1610612736
	a5 = c1
	a6 = V
	goto ax
aE:
	a4 = V
	goto aF
az:
	ba = cZ
	goto aA
aB:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(ah == 1) != 0 {
		goto aG
	}
aH:
	goto aC
aG:
	m.StepsLeft = b - 1
	Fn4461(m, f)
	a = m.M
	b = m.StepsLeft
	bb = 1
	c4 = m.G1
	if c4 == bb {
		bc = f
		bd = a7
		be = a8
		bf = bb
		goto h
	}
	goto aH
aD:
	m.G0 = T + 16
	bg = f
	goto g
z:
	bi = o + 20
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	bk = o + 12
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj
	*(*int32)(unsafe.Add(a, uint32(o+16))) = c
	W = bi
	X = bk
	goto A
B:
	m.StepsLeft = b - 1
	di = Fn4537(m, c, 4)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		v = o
		w = c
		x = W
		y = X
		z = 2
		goto a
	}
	al = di
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = al
	goto E
F:
	m.G0 = C + 16
	m.StepsLeft = b
	return am
H:
	dn = *(*int32)(unsafe.Add(a, _consts[13]))
	Y = dn
	goto I
J:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16966482, 0)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		v = Y
		w = an
		x = ao
		y = ap
		z = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ds = *(*int32)(unsafe.Add(a, _consts[13]))
	aq = ds
	goto O
P:
	m.StepsLeft = b - 1
	Fn3993(m, aq, 16862645, 0)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		v = aq
		w = bq
		x = br
		y = bs
		z = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ay, az, aA, aB, aC, g, aD, aE, aF, aG, aH, aI, aJ, c, f int32
	var d, h, o, O, P, aK, aL, aM, aN, aO, aP, aQ, p, aR, aS, Q int32
	var j, e, aT, R, aU, S, aV, aW, aX, aY, q, y, aZ, a0, a1, T int32
	var r, s, a2, U, V, l, t, n, W, a3, z, k, u, a4, A, B int32
	var a5, X, a6, v, a7, Y, Z, aa, C, ab, ac, ad, ae, af, ag, ah int32
	var ai, a8, aj, ak, al, am, an, a9, ao, ap, D, aq, ar, ba, as, bb int32
	var bc, bd, be, bf, at, bg, bh, E, au, bi, bj, bk, bl, bm, bn, bo int32
	var av, bp, bq, w, br, F, G, bs, aw, bt, bu, bv, bw, bx, by, bz int32
	var bA, ax, bB, bC, bD, bE, bF, H, I, J, K, L, N, bG, bH, bI int32
	var bJ, bK, bL, i, bM, bN, bO int32
	x = 0
	ay = m.G1
	if ay == 2 {
		goto c
	}
	c = l0
	f = l1
	d = l2
	h = l3
	o = l4
	O = x
	P = x
d:
	aK = m.G1
	if aK == 2 {
		goto e
	}
	p = x
f:
	aR = m.G1
	if aR == 0 {
		goto g
	}
	j = O
	e = P
h:
	aT = m.G1
	if j != 0 {
		goto i
	}
	R = 1
j:
	if R != 0 {
		goto k
	}
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	r = c
	s = j
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
	}
	U = f
p:
	V = r
	l = U
	t = d
	n = h
	W = s
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = m.G1
	if a3 == 0 {
		goto r
	}
	k = V
	u = W
s:
	a4 = m.G1
	if a4 == 0 {
		goto t
	}
	B = u
u:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
w:
	v = B
b:
	a7 = m.G1
	if a7 == 0 {
		goto x
	}
	ab = l
	ac = t
	ad = n
y:
	ae = k
	af = ab
	ag = ac
	ah = ad
	ai = v
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
B:
	aj = ae
	ak = af
	al = ag
	am = ah
	an = ai
C:
	a9 = m.G1
	if a9 == 0 {
		goto D
	}
	ao = aj
	ap = ak
	D = al
	aq = am
	ar = an
E:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(p == 2) != 0 {
		goto F
	}
G:
	bF = m.G1
	if bF == 0 {
		goto H
	}
	m.StepsLeft = b
	return
c:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 28
	aC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	c = aD
	f = aE
	d = aF
	h = aG
	o = aH
	O = aJ
	P = aI
	goto d
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = N
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = L
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 28
	m.StepsLeft = b
	return
e:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	p = aQ
	goto f
g:
	aS = m.G0
	Q = aS - 16
	m.G0 = Q
	j = base.B2i32(d < 33)
	e = Q
	goto h
i:
	R = aT
	goto j
k:
	aU = m.G1
	S = 0
	if base.B2i32(aU == S)|base.B2i32(p == S) != 0 {
		goto I
	}
J:
	aW = m.G1
	if aW == 0 {
		goto K
	}
	goto l
I:
	m.StepsLeft = b - 1
	Fn4544(m, o)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		H = c
		I = f
		J = d
		K = h
		L = j
		N = 0
		goto a
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aX&32 != 0 {
		goto L
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+20)))
	q = aY
M:
	if 1073741824 <= uint32(d) {
		ao = q
		ap = f
		D = d
		aq = h
		ar = j
		goto E
	}
	y = d << 2
	if y != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	aj = q
	ak = f
	al = y
	am = h
	an = j
	goto C
L:
	q = c + 12
	goto M
N:
	base.MemoryCopy(m, f<<2+q, h, y)
	goto O
m:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if a0&32 != 0 {
		goto P
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	T = a1
Q:
	r = T
	s = base.B2i32(d <= 0)
	goto n
P:
	T = c + 12
	goto Q
o:
	if s != 0 {
		ae = r
		af = f
		ag = d
		ah = h
		ai = s
		goto z
	}
	U = f<<2 + r
	goto p
r:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	k = z
	u = base.B2i32(z == 0)
	goto s
t:
	if u != 0 {
		v = u
		goto b
	}
	A = k & 3
	if A != 0 {
		v = A
		goto b
	}
	B = A
	goto u
v:
	m.StepsLeft = b - 1
	Fn4467(m, o, k)
	a = m.M
	b = m.StepsLeft
	X = 1
	a6 = m.G1
	if a6 == X {
		H = k
		I = l
		J = t
		K = n
		L = B
		N = X
		goto a
	}
	goto w
x:
	Y = 4
	Z = l + Y
	aa = n + Y
	C = t - 1
	if C != 0 {
		V = k
		l = Z
		t = C
		n = aa
		W = v
		goto q
	}
	ab = Z
	ac = C
	ad = aa
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	goto B
D:
	m.G0 = e + 16
	m.StepsLeft = b
	return
F:
	as = 0
	bb = m.G1
	if bb == 2 {
		goto R
	}
	E = 4
	au = as
S:
	bi = m.G1
	if bi == 2 {
		goto T
	}
	av = as
U:
	bp = m.G1
	if bp == 0 {
		goto V
	}
	F = E
	G = au
W:
	bs = m.G1
	aw = 0
	if base.B2i32(bs == aw)|base.B2i32(av == aw) != 0 {
		goto X
	}
Y:
	bu = m.G1
	if bu == 0 {
		goto Z
	}
aa:
	bE = m.G1
	if bE == 1 {
		H = ao
		I = ap
		J = D
		K = aq
		L = ar
		N = 2
		goto a
	}
	goto G
R:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 8
	bf = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(at)))
	bh = *(*int32)(unsafe.Add(a, uint32(at)+4))
	E = bg
	au = bh
	goto S
ab:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = F
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = G
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	goto aa
T:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	av = bo
	goto U
V:
	bq = m.G0
	w = bq - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w))) = E
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = D
	br = *(*int32)(unsafe.Add(a, _consts[13]))
	F = br
	G = w
	goto W
X:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16959708, G)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3174(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ax, ay, az, aA, aB, e, aC, aD, aE, aF, aG, aH, aI, c, I int32
	var J, X, o, K, p, aJ, aK, aL, aM, aN, aO, aP, l, aQ, aR, Y int32
	var L, Z, aS, aT, q, aU, aV, N, aa, aW, ab, aX, aY, r, ac, ad int32
	var ae, aZ, af, ag, s, O, a0, ah, t, a1, a2, a3, a4, a5, h, a6 int32
	var a7, a8, a9, ba, bb, u, P, Q, R, S, ai, bc, bd, be, bf, bg int32
	var bh, bi, aj, bj, bk, T, bl, ak, bm, bn, al, bo, bp, bq, br, bs int32
	var bt, bu, i, bv, bw, bx, am, by, U, bz, an, ao, V, bA, ap, bB int32
	var aq, bC, v, w, j, W, bD, bE, ar, bF, f, bG, as, x, k, at int32
	var n, bH, au, bI, bJ, av, bK, y, bL, bM, bN, z, bO, bP, bQ, aw int32
	var bR, A, bS, B, C, D, E, F, G, H, bT, bU, bV, bW, bX, bY int32
	var g, bZ, b0, b1 int32
	d = 0
	ax = m.G1
	if ax == 2 {
		goto d
	}
	c = l0
	I = d
	J = d
	X = d
	o = d
	K = d
	p = d
e:
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	l = d
g:
	aQ = m.G1
	if aQ == 0 {
		goto h
	}
	q = X
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	s = I
	O = q
k:
	a0 = m.G1
	ah = 0
	if base.B2i32(a0 == ah)|base.B2i32(l == ah) != 0 {
		goto l
	}
	U = o
m:
	bz = m.G1
	if bz == 0 {
		A = U
		goto b
	}
	an = s
	ao = O
	V = U
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	v = an
	w = J
	j = ao
	W = K
p:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	f = V
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	as = v
	x = p
t:
	k = as
	at = w
	n = W
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = m.G1
	if bH == 0 {
		goto v
	}
	y = at
w:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
	z = y
y:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(l == 3) != 0 {
		goto z
	}
	aw = z
A:
	bR = m.G1
	if bR == 0 {
		goto B
	}
	A = f
b:
	bS = m.G1
	if bS == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 28
	aB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = aC
	I = aD
	J = aI
	X = aE
	o = aF
	K = aG
	p = aH
	goto e
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = H
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = G
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 28
	m.StepsLeft = b
	return 0
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	l = aP
	goto g
h:
	aR = m.G0
	Y = 16
	L = aR - Y
	m.G0 = L
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = Z
	aS = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	m.StepsLeft = b - 1
	aT = Fn8588(m, aS)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + Y
	q = base.B2i32(aT != 0)
	goto i
j:
	if q != 0 {
		an = I
		ao = q
		V = o
		goto n
	}
	aV = m.G0
	N = aV - 16
	m.G0 = N
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aa
	aW = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	ab = Fn8605(m, aW)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto D
	}
	r = 0
E:
	m.G0 = N + 16
	ac = 0
	ad = base.B2i32(r&1 == ac)
	if ad == ac {
		goto F
	}
	m.StepsLeft = b - 1
	aZ = Fn7945(m, r)
	a = m.M
	b = m.StepsLeft
	af = ad
	ag = aZ
G:
	s = ag
	O = af
	goto k
D:
	aX = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+32)))
	r = aY
	goto E
F:
	ae = r << 8
	af = ae
	ag = ae | 14
	goto G
l:
	t = 0
	a1 = m.G1
	if a1 == 2 {
		goto H
	}
	u = c
	P = s
	Q = t
	R = t
	S = 1637
	ai = t
I:
	bc = m.G1
	if bc == 2 {
		goto J
	}
	aj = t
K:
	bj = m.G1
	if bj == 0 {
		goto L
	}
	T = ai
M:
	bl = m.G1
	ak = 0
	if base.B2i32(bl == ak)|base.B2i32(aj == ak) != 0 {
		goto N
	}
	al = u
O:
	bo = m.G1
	if bo == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	by = m.G1
	if by == 1 {
		B = s
		C = J
		D = O
		E = o
		F = K
		G = p
		H = 0
		goto a
	}
	U = am
	goto m
H:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 24
	a5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = a6
	P = a7
	Q = a8
	R = a9
	S = ba
	ai = bb
	goto I
Q:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = T
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 24
	am = 0
	goto c
J:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	aj = bi
	goto K
L:
	m.StepsLeft = b - 1
	bk = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	T = bk
	goto M
N:
	m.StepsLeft = b - 1
	bm = Fn3843(m, u, P, Q, R, S, T)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto Q
	}
	al = bm
	goto O
P:
	am = al
	goto c
o:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap&8192 != 0 {
		goto R
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aq = bB
S:
	bC = *(*int32)(unsafe.Add(a, _consts[34]))
	v = aq
	w = bC
	j = c + 12
	W = 0
	goto p
R:
	aq = int32(uint32(ap)>>15) & 127
	goto S
q:
	m.StepsLeft = b - 1
	bE = Fn3063(m, w, v)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bF = m.G1
	if bF == ar {
		B = v
		C = w
		D = j
		E = V
		F = W
		G = p
		H = ar
		goto a
	}
	f = bE
	goto r
s:
	as = 0
	x = c + 20
	goto t
v:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au&8192 == 0 {
		goto T
	}
	if uint32(int32(uint32(au)>>15)&127) <= uint32(k) {
		A = f
		goto b
	}
	av = j
U:
	bK = *(*int32)(unsafe.Add(a, uint32(av+n)))
	y = bK
	goto w
T:
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if bI <= k {
		A = f
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	av = bJ
	goto U
x:
	m.StepsLeft = b - 1
	bM = Fn8777(m, y)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		B = k
		C = y
		D = j
		E = f
		F = n
		G = x
		H = 2
		goto a
	}
	z = bM
	goto y
z:
	m.StepsLeft = b - 1
	bP = Fn3077(m, f, z)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		B = k
		C = z
		D = j
		E = f
		F = n
		G = x
		H = 3
		goto a
	}
	aw = bP
	goto A
B:
	k = k + 1
	at = aw
	n = n + 4
	goto u
C:
	m.StepsLeft = b
	return A
}
func Fn3590(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aq, ar, as, at, au, g, av, aw, ax, ay, az, d, aa, h, ab int32
	var I, aA, aB, aC, aD, aE, aF, aG, i, aH, aI, ac, s, c, aJ, t int32
	var ad, aK, j, aL, ae, aM, aN, e, k, l, aO, af, aP, ag, aQ, aR int32
	var u, aS, J, aT, ah, n, o, p, aU, aV, v, aW, ai, aX, aY, aj int32
	var w, K, L, aZ, a0, x, a1, ak, a2, a3, a4, a5, a6, N, a7, a8 int32
	var a9, q, y, al, ba, bb, bc, bd, be, bf, bg, z, bh, bi, O, A int32
	var bj, am, bk, bl, B, bm, bn, C, bo, bp, an, bq, P, br, ao, bs int32
	var bt, Q, R, S, T, bu, bv, bw, bx, by, bz, U, bA, bB, bC, bD int32
	var bE, V, W, ap, X, bF, bG, bH, Y, Z, bI, bJ, bK, D, E, F int32
	var G, H, bL, bM, bN, bO, bP, bQ, r, bR, bS, bT int32
	f = 0
	aq = m.G1
	if aq == 2 {
		goto d
	}
	d = l0
	aa = f
	h = f
	ab = f
	I = f
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	i = f
g:
	aH = m.G1
	if aH == 0 {
		goto h
	}
	s = aa
	c = ab
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	e = s
	k = h
	l = I
k:
	aO = m.G1
	if k != 0 {
		goto l
	}
	af = 1
m:
	if af != 0 {
		goto n
	}
	J = k
o:
	aT = m.G1
	if aT == 0 {
		goto p
	}
	n = e
	o = J
	p = l
b:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	v = d
r:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
t:
	aY = m.G1
	if aY == 0 {
		goto u
	}
	aj = v
	w = n
	K = o
	L = p
v:
	aZ = m.G1
	if aZ == 0 {
		goto w
	}
	x = aj
x:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
z:
	bE = m.G1
	if bE == 0 {
		goto A
	}
	V = x
	W = w
	ap = K
	X = L
B:
	bF = m.G1
	if bF == 0 {
		goto C
	}
	Y = V
	Z = W
D:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
F:
	bK = m.G1
	if bK == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = av
	aa = aw
	h = az
	ab = ax
	I = ay
	goto e
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = H
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = F
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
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
	i = aG
	goto g
h:
	aI = m.G0
	ac = aI - 48
	m.G0 = ac
	s = base.B2i32(d < 0)
	c = ac
	goto i
j:
	if s != 0 {
		n = s
		o = h
		p = I
		goto b
	}
	t = d & 16777215
	ad = *(*int32)(unsafe.Add(a, _consts[36]))
	aK = base.B2i32(ad <= t)
	if ad <= t {
		n = t
		o = h
		p = aK
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(t<<4)+uint32(_consts[37])))
	aL = base.B2i32(j == 0)
	if j == 0 {
		n = j
		o = h
		p = aL
		goto b
	}
	ae = j + 68
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM&16777215<<4)+uint32(_consts[38])))
	e = j
	k = aN
	l = ae
	goto k
l:
	af = aO
	goto m
n:
	aP = m.G1
	ag = 0
	if base.B2i32(aP == ag)|base.B2i32(i == ag) != 0 {
		goto H
	}
	u = k
I:
	aS = m.G1
	if base.B2i32(aS == 0)&base.B2i32(u == -1) != 0 {
		aj = d
		w = e
		K = u
		L = l
		goto v
	}
	J = u
	goto o
H:
	m.StepsLeft = b - 1
	aQ = Fn3567(m, e)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		D = d
		E = e
		F = k
		G = l
		H = 0
		goto a
	}
	u = aQ
	goto I
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if (ah^d)&16777215 != 0 {
		V = d
		W = e
		ap = J
		X = ah
		goto B
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return e
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	aV = *(*int32)(unsafe.Add(a, _consts[35]))
	v = aV
	goto r
s:
	m.StepsLeft = b - 1
	Fn3993(m, v, 16907080, c)
	a = m.M
	b = m.StepsLeft
	ai = 1
	aX = m.G1
	if aX == ai {
		D = v
		E = n
		F = o
		G = p
		H = ai
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a0
	x = c + 16
	goto x
y:
	ak = 0
	a2 = m.G1
	if a2 == 2 {
		goto J
	}
	q = 16962729
	y = x
	al = ak
K:
	ba = m.G1
	if ba == 2 {
		goto L
	}
	z = ak
M:
	bh = m.G1
	if bh == 0 {
		goto N
	}
	A = al
O:
	bj = m.G1
	am = 0
	if base.B2i32(bj == am)|base.B2i32(z == am) != 0 {
		goto P
	}
	B = y
Q:
	bm = m.G1
	if bm == 0 {
		goto R
	}
	C = A
S:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(z == 1) != 0 {
		goto T
	}
	P = q
U:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(z == 2) != 0 {
		goto V
	}
W:
	bt = m.G1
	if bt == 0 {
		goto X
	}
Y:
	bD = m.G1
	if bD == 1 {
		D = x
		E = w
		F = K
		G = L
		H = 2
		goto a
	}
	goto z
J:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(N)))
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	q = a7
	y = a9
	al = a8
	goto K
c:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = T
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(U))) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 12
	goto Y
L:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	z = bg
	goto M
N:
	bi = m.G0
	O = bi - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = y
	A = O
	goto O
P:
	m.StepsLeft = b - 1
	bk = Fn3615(m)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		Q = q
		R = y
		S = A
		T = 0
		goto c
	}
	B = bk
	goto Q
R:
	bn = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = bn
	goto S
T:
	m.StepsLeft = b - 1
	bp = Fn7439(m, B, q, C)
	a = m.M
	b = m.StepsLeft
	an = 1
	bq = m.G1
	if bq == an {
		Q = q
		R = B
		S = C
		T = an
		goto c
	}
	P = bp
	goto U
V:
	ao = 2
	m.StepsLeft = b - 1
	Fn4089(m, ao, P)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		Q = P
		R = B
		S = C
		T = ao
		goto c
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bG = *(*int32)(unsafe.Add(a, uint32(W+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = X & 16777215
	bH = *(*int32)(unsafe.Add(a, _consts[35]))
	Y = bH
	Z = c + 32
	goto D
E:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16970102, Z)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		D = Y
		E = Z
		F = ap
		G = X
		H = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3596(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aB, aC, aD, aE, aF, y, aG, aH, aI, aJ, c, d, ad, j, aK int32
	var aL, aM, aN, aO, aP, aQ, g, aR, z, aS, aT, h, k, aU, L, aV int32
	var aW, aX, l, N, aY, ae, aZ, af, a0, a1, O, a2, e, a3, i, a4 int32
	var ag, A, a5, a6, a7, a8, a9, ba, P, bb, bc, bd, B, Q, C, be int32
	var bf, bg, bh, bi, bj, bk, R, bl, ah, bm, bn, bo, ai, bp, bq, aj int32
	var br, bs, bt, bu, bv, bw, S, bx, by, bz, ak, al, bA, am, bB, n int32
	var D, bC, T, bD, bE, bF, bG, bH, U, bI, bJ, bK, o, an, ao, bL int32
	var bM, bN, bO, bP, bQ, bR, ap, bS, aq, bT, E, F, bU, ar, V, bV int32
	var bW, f, bX, W, as, bY, at, au, bZ, b0, b1, b2, b3, b4, X, b5 int32
	var b6, b7, av, b8, G, b9, ca, cb, cc, cd, ce, Y, cf, cg, ch, H int32
	var Z, I, ci, cj, ck, cl, cm, cn, co, aa, cp, aw, cq, cr, cs, ax int32
	var ct, cu, ay, cv, cw, cx, cy, cz, cA, ab, cB, cC, cD, az, cE, aA int32
	var cF, p, q, r, s, cG, cH, ac, cI, cJ, cK, t, u, v, w, x int32
	var cL, cM, cN, cO, cP, cQ, J, cR, cS, cT int32
	_, _ = bo, cs
	K = 0
	aB = m.G1
	if aB == 2 {
		goto j
	}
	c = l0
	d = l1
	ad = K
	j = K
k:
	aK = m.G1
	if aK == 2 {
		goto l
	}
	g = K
m:
	aR = m.G1
	if aR != 0 {
		goto n
	}
	z = base.B2i32(c == 0)
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	l = z
	N = j
q:
	aY = m.G1
	if l != 0 {
		goto r
	}
	ae = 1
s:
	if ae != 0 {
		goto t
	}
	e = l
u:
	a3 = m.G1
	if a3 != 0 {
		goto v
	}
	i = base.B2i32(1073741823 < uint32(d))
w:
	a4 = m.G1
	if a4 == 0 {
		goto x
	}
	A = d
y:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	am = c
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
	n = am
	D = A
C:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	G = D
E:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
	aA = n
G:
	cF = m.G1
	if cF == 0 {
		goto H
	}
	p = aA
	q = G
	r = e
	s = i
b:
	cG = m.G1
	if cG == 0 {
		goto I
	}
	ac = p
J:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
L:
	cK = m.G1
	if cK == 0 {
		goto M
	}
	m.StepsLeft = b
	return
j:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	aH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = aG
	d = aJ
	ad = aH
	j = aI
	goto k
a:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = x
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = w
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 16
	m.StepsLeft = b
	return
l:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	g = aQ
	goto m
n:
	z = ad
	goto o
p:
	if z != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	h = aT & 31
	if 20 < uint32(h) {
		p = c
		q = d
		r = h
		s = j
		goto b
	}
	k = int32(1) << (uint(h) % 32) & 1050720
	if k != 0 {
		L = k
		goto c
	}
	if h != 12 {
		p = c
		q = d
		r = h
		s = k
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aU&-2 == 17965872 {
		L = k
		goto c
	}
	p = c
	q = d
	r = h
	s = k
	goto b
c:
	if d <= 126 {
		goto N
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aW | 532676608
	aX = *(*int32)(unsafe.Add(a, _consts[39]))
	l = aX
	N = L
	goto q
d:
	if c&255 != 14 {
		p = c
		q = d
		r = z
		s = j
		goto b
	}
	L = j
	goto c
N:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aV&-532676609 | d<<22
	m.StepsLeft = b
	return
r:
	ae = aY
	goto s
t:
	aZ = m.G1
	af = 0
	if base.B2i32(aZ == af)|base.B2i32(g == af) != 0 {
		goto O
	}
	O = l
P:
	a2 = m.G1
	if a2 == 0 {
		goto Q
	}
R:
	e = O
	goto u
O:
	m.StepsLeft = b - 1
	a0 = Fn7939(m, 16862160, 8)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		t = c
		u = d
		v = l
		w = N
		x = 0
		goto a
	}
	O = a0
	goto P
Q:
	*(*int32)(unsafe.Add(a, _consts[39])) = O
	goto R
v:
	i = N
	goto w
x:
	if i != 0 {
		n = c
		D = d
		goto C
	}
	ag = 1
	A = d<<(uint(ag)%32) | ag
	goto y
z:
	a6 = m.G1
	if a6 == 2 {
		goto S
	}
	B = c
	Q = e
	C = A
T:
	be = m.G1
	if be == 2 {
		goto U
	}
	R = 0
V:
	bl = m.G1
	ah = 0
	if base.B2i32(bl == ah)|base.B2i32(R == ah) != 0 {
		goto W
	}
X:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(R == 1) != 0 {
		goto Y
	}
Z:
	bq = m.G1
	if bq == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = 1
	bA = m.G1
	if bA == al {
		t = c
		u = A
		v = e
		w = i
		x = al
		goto a
	}
	am = ak
	goto A
S:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(P)+8))
	B = bb
	Q = bc
	C = bd
	goto T
f:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = aj
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(S))) = B
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = C
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	ak = 0
	goto e
U:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	R = bk
	goto V
W:
	m.StepsLeft = b - 1
	Fn8498(m, B)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		aj = 0
		goto f
	}
	goto X
Y:
	m.StepsLeft = b - 1
	bo = Fn8501(m, B, Q, C)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bp = m.G1
	if bp == ai {
		aj = ai
		goto f
	}
	goto Z
aa:
	ak = C
	goto e
B:
	m.StepsLeft = b
	return
D:
	T = 0
	bD = m.G1
	if bD == 2 {
		goto ab
	}
	o = D
	an = T
	ao = T
ac:
	bL = m.G1
	if bL == 2 {
		goto ad
	}
	ap = T
ae:
	bS = m.G1
	if bS == 0 {
		goto af
	}
	E = an
	F = ao
ag:
	bU = m.G1
	ar = 0
	if base.B2i32(bU == ar)|base.B2i32(ap == ar) != 0 {
		goto ah
	}
	f = E
ai:
	bX = m.G1
	if bX == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b8 = m.G1
	if b8 == 1 {
		t = n
		u = D
		v = e
		w = i
		x = 2
		goto a
	}
	G = av
	goto E
ab:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 12
	bH = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	bJ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(U)+8))
	o = bI
	an = bJ
	ao = bK
	goto ac
ak:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(X))) = o
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = F
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 12
	av = 0
	goto g
ad:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ap = bR
	goto ae
af:
	aq = o >> 31
	bT = *(*int32)(unsafe.Add(a, _consts[5]))
	E = bT
	F = aq ^ o - aq
	goto ag
ah:
	V = 1
	m.StepsLeft = b - 1
	bV = Fn3252(m, E, V, V)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == V {
		goto ak
	}
	f = bV
	goto ai
aj:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if W&16384 != 0 {
		goto al
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = F
	at = W
	au = 1
am:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = au
	if o < 0 {
		goto an
	}
ao:
	av = f
	goto g
al:
	as = W&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	at = as
	au = F
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(f))) = at & -8193
	goto ao
F:
	ca = m.G1
	if ca == 2 {
		goto ap
	}
	H = n
	Z = e
	I = G
aq:
	ci = m.G1
	if ci == 2 {
		goto ar
	}
	aa = 0
as:
	cp = m.G1
	aw = 0
	if base.B2i32(cp == aw)|base.B2i32(aa == aw) != 0 {
		goto at
	}
au:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(aa == 1) != 0 {
		goto av
	}
aw:
	cu = m.G1
	if cu == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cE = m.G1
	if cE == 1 {
		t = n
		u = G
		v = e
		w = i
		x = 3
		goto a
	}
	aA = az
	goto G
ap:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(Y)))
	cg = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	H = cf
	Z = cg
	I = ch
	goto aq
i:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = ay
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = H
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = I
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 12
	az = 0
	goto h
ar:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aa = co
	goto as
at:
	m.StepsLeft = b - 1
	Fn8498(m, H)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		ay = 0
		goto i
	}
	goto au
av:
	m.StepsLeft = b - 1
	cs = Fn8501(m, H, Z, I)
	a = m.M
	b = m.StepsLeft
	ax = 1
	ct = m.G1
	if ct == ax {
		ay = ax
		goto i
	}
	goto aw
ax:
	az = I
	goto h
H:
	m.StepsLeft = b
	return
I:
	cH = *(*int32)(unsafe.Add(a, _consts[13]))
	ac = cH
	goto J
K:
	m.StepsLeft = b - 1
	Fn3993(m, ac, 16798038, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		t = ac
		u = q
		v = r
		w = s
		x = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3597(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aa, ab, ac, ad, ae, g, af, ag, ah, ai, aj, ak, c, q, O int32
	var y, d, e, al, am, an, ao, ap, aq, ar, f, as, r, at, F, G int32
	var s, z, au, P, H, av, Q, aw, ax, ay, R, az, h, aA, aB, t int32
	var S, aC, aD, aE, A, aF, I, J, K, aG, L, T, N, U, aH, V int32
	var u, v, w, x, aI, aJ, aK, aL, aM, W, X, Y, Z, aN, B, C int32
	var D, E, aO, aP, aQ, i, j, k, l, n, aR, aS, aT, aU, aV, aW int32
	var o, aX, aY, aZ int32
	p = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	c = l0
	q = l1
	O = p
	y = p
	d = p
	e = p
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	f = p
h:
	as = m.G1
	if as != 0 {
		goto i
	}
	r = base.B2i32(c == 0)
j:
	at = m.G1
	if at == 0 {
		goto k
	}
	s = r
	z = y
l:
	au = m.G1
	if s != 0 {
		goto m
	}
	P = 1
n:
	H = 0
	av = m.G1
	if base.B2i32(av == H)|base.B2i32(f == H) != 0 {
		goto o
	}
	Q = H
p:
	if Q != 0 {
		goto q
	}
r:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	h = z
t:
	aA = m.G1
	aB = m.G1
	if aB != 0 {
		goto u
	}
	t = base.B2i32(q == h)
v:
	if t != 0 {
		goto w
	}
	S = 1
x:
	if S != 0 {
		goto y
	}
	W = t
	X = h
	Y = d
	Z = e
z:
	aN = m.G1
	if aN == 0 {
		goto A
	}
	B = W
	C = X
	D = Y
	E = Z
b:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 5) != 0 {
		goto B
	}
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	c = af
	q = ak
	O = ag
	y = ah
	d = ai
	e = aj
	goto f
a:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = n
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = l
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 24
	m.StepsLeft = b
	return 0
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	f = ar
	goto h
i:
	r = O
	goto j
k:
	if r != 0 {
		B = r
		C = y
		D = d
		E = e
		goto b
	}
	if c&3 != 0 {
		B = r
		C = y
		D = d
		E = e
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = F & 2048
	if G != 0 {
		B = F
		C = G
		D = d
		E = e
		goto b
	}
	s = base.B2i32(F&16415 != 16389)
	z = G
	goto l
m:
	P = au
	goto n
o:
	Q = P
	goto p
q:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		i = s
		j = z
		k = d
		l = e
		n = 0
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	ay = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	R = 1
	az = m.G1
	if az == R {
		i = s
		j = z
		k = d
		l = e
		n = R
		goto a
	}
	h = ay
	goto t
u:
	t = s
	goto v
w:
	S = aA
	goto x
y:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	A = d
F:
	aF = m.G1
	if aF == 0 {
		goto G
	}
	u = t
	v = h
	w = A
	x = e
H:
	aI = m.G1
	if aI == 0 {
		goto I
	}
J:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
c:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	W = u
	X = v
	Y = w
	Z = x
	goto z
E:
	m.StepsLeft = b - 1
	aD = Fn3590(m, q)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		i = t
		j = h
		k = d
		l = e
		n = 2
		goto a
	}
	A = aD
	goto F
G:
	I = *(*int32)(unsafe.Add(a, uint32(A+12)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J&3145728 != 1048576 {
		L = I
		goto d
	}
	if I != 1 {
		L = I
		goto d
	}
	K = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(A+71))))
	if aG&K != 0 {
		L = K
		goto d
	}
	N = K
	U = J
N:
	aH = *(*int32)(unsafe.Add(a, uint32(h&16777215<<4)+uint32(_consts[37])))
	V = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	u = N
	v = V
	w = base.B2i32(V == N)
	x = U
	goto H
d:
	T = J & -3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	N = L
	U = T
	goto N
I:
	if w != 0 {
		goto c
	}
	if x&31 != 5 {
		goto c
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn7612(m, c, v, u)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		i = u
		j = v
		k = w
		l = x
		n = 3
		goto a
	}
	goto c
L:
	m.StepsLeft = b - 1
	Fn3596(m, c, q)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		i = u
		j = v
		k = w
		l = x
		n = 4
		goto a
	}
	goto M
A:
	m.StepsLeft = b
	return c
B:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		i = B
		j = C
		k = D
		l = E
		n = 5
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aK, aL, aM, aN, aO, l, aP, aQ, aR, aS, aT, c, x, G, U int32
	var V, aU, aV, aW, aX, aY, aZ, a0, i, a1, a2, H, W, a3, I, X int32
	var a4, a5, d, j, a6, a7, Y, a8, e, n, Z, aa, ab, y, J, a9 int32
	var ac, K, ba, bb, bc, bd, be, ad, bf, bg, k, ae, bh, bi, bj, bk int32
	var bl, bm, bn, L, bo, af, z, ag, bp, A, bq, ah, br, bs, N, bt int32
	var o, ai, bu, bv, O, bw, bx, aj, by, ak, bz, al, am, an, bA, bB int32
	var bC, bD, bE, bF, ao, bG, bH, bI, P, bJ, B, bK, C, ap, aq, ar int32
	var bL, as, at, au, av, Q, D, R, bM, bN, aw, bO, ax, bP, ay, bQ int32
	var az, aA, p, S, q, bR, aB, bS, bT, bU, bV, bW, bX, bY, aC, bZ int32
	var b0, b1, b2, b3, b4, b5, aD, b6, b7, E, b8, aE, aF, b9, ca, aG int32
	var cb, cc, cd, ce, cf, cg, aH, ch, ci, cj, ck, cl, aI, cm, F, cn int32
	var co, cp, T, cq, f, g, h, cr, aJ, cs, ct, r, s, t, u, cu int32
	var cv, cw, cx, cy, cz, v, cA, cB, cC int32
	var cD int64
	w = 0
	aK = m.G1
	if aK == 2 {
		goto f
	}
	c = l0
	x = l1
	G = l2
	U = w
	V = w
g:
	aU = m.G1
	if aU == 2 {
		goto h
	}
	i = w
i:
	a1 = m.G1
	if a1 == 0 {
		goto j
	}
	d = U
	j = V
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	Y = w
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	y = x
	J = j
o:
	a9 = m.G1
	ac = 0
	if base.B2i32(a9 == ac)|base.B2i32(i == ac) != 0 {
		goto p
	}
	B = y
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
	aq = B
	ar = J
s:
	bL = m.G1
	if bL == 0 {
		goto t
	}
	au = aq
	av = ar
u:
	Q = c
	D = au
	R = av
v:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	ax = Q
x:
	bP = m.G1
	if bP != 0 {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	az = base.B2i32(ay != 10) & base.B2i32(ay&-3 != 0)
	aA = bQ
z:
	p = az
	S = R
	q = aA
A:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	F = S
C:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
	T = q
E:
	cq = m.G1
	if cq == 0 {
		goto F
	}
	f = T
	g = p
	h = F
a:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
H:
	ct = m.G1
	if ct == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 20
	aO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c = aP
	x = aQ
	G = aR
	U = aT
	V = aS
	goto g
b:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = u
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
	m.StepsLeft = b
	return 0
h:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	i = a0
	goto i
j:
	a2 = m.G0
	H = 16
	W = a2 - H
	m.G0 = W
	a3 = m.G0
	I = a3 - H
	m.G0 = I
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = X
	a4 = *(*int32)(unsafe.Add(a, uint32(X+8)))
	m.StepsLeft = b - 1
	a5 = Fn8587(m, a4)
	a = m.M
	b = m.StepsLeft
	m.G0 = I + H
	d = W
	j = a5
	goto k
l:
	if j != 0 {
		a7 = *(*int32)(unsafe.Add(a, _consts[41]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = a7
		cD = *(*int64)(unsafe.Add(a, _consts[42]))
		*(*int64)(unsafe.Add(a, uint32(d))) = cD
		Y = base.B2i32(c <= 0)
		goto m
	}
	p = 0
	S = j
	q = 10
	goto A
n:
	if Y != 0 {
		aq = x
		ar = j
		goto s
	}
	e = *(*int32)(unsafe.Add(a, uint32(c<<2+x-4)))
	n = j - 1
	switch n {
	case 0:
		ab = n
	default:
		f = c
		g = e
		h = n
		goto a
	case 2:
		goto J
	}
K:
	y = e
	J = ab
	goto o
J:
	if e == 0 {
		f = c
		g = e
		h = n
		goto a
	}
	if e&3 != 0 {
		f = c
		g = e
		h = n
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = base.B2i32(Z&31 != 8)
	if Z&31 != 8 {
		f = c
		g = e
		h = aa
		goto a
	}
	ab = aa
	goto K
p:
	K = 0
	ba = m.G1
	if ba == 2 {
		goto L
	}
	k = y
	ae = K
M:
	bh = m.G1
	if bh == 2 {
		goto N
	}
	L = K
O:
	bo = m.G1
	if bo == 0 {
		goto P
	}
	z = ae
	ag = K
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
	A = z
S:
	bq = m.G1
	ah = 0
	if base.B2i32(bq == ah)|base.B2i32(L == ah) != 0 {
		goto T
	}
	N = k
U:
	bt = m.G1
	if bt == 0 {
		goto V
	}
	o = N
	ai = A
W:
	bu = m.G1
	if bu == 0 {
		goto X
	}
	O = ai
Y:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(L == 1) != 0 {
		goto Z
	}
	ak = o
aa:
	bz = m.G1
	if bz == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bJ = m.G1
	if bJ == 1 {
		r = c
		s = y
		t = J
		u = 0
		goto b
	}
	B = P
	goto q
L:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	bg = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	k = bf
	ae = bg
	goto M
d:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = an
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = al
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	P = 0
	goto c
N:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	L = bn
	goto O
P:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	z = af
	ag = af & 32768
	goto Q
R:
	if ag != 0 {
		o = k
		ai = z
		goto W
	}
	A = int32(uint32(z)>>16) & 15
	goto S
T:
	m.StepsLeft = b - 1
	br = Fn4745(m, k, A)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		al = k
		am = A
		an = 0
		goto d
	}
	N = br
	goto U
V:
	P = N
	goto c
X:
	bv = *(*int32)(unsafe.Add(a, uint32(o+28)))
	O = bv
	goto Y
Z:
	m.StepsLeft = b - 1
	bx = Fn4745(m, o, O)
	a = m.M
	b = m.StepsLeft
	aj = 1
	by = m.G1
	if by == aj {
		al = o
		am = O
		an = aj
		goto d
	}
	ak = bx
	goto aa
ab:
	P = ak
	goto c
r:
	C = c - 1
	ap = base.B2i32(C == 0)
	if C == 0 {
		Q = C
		D = B
		R = ap
		goto v
	}
	f = C
	g = B
	h = ap
	goto a
t:
	as = 2
	at = base.B2i32(c < 0)
	if c < 0 {
		f = c
		g = as
		h = at
		goto a
	}
	au = as
	av = at
	goto u
w:
	m.StepsLeft = b - 1
	bN = Fn3477(m, D, 18717832, 3, d)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bO = m.G1
	if bO == aw {
		r = Q
		s = D
		t = R
		u = aw
		goto b
	}
	ax = bN
	goto x
y:
	az = D
	aA = ax
	goto z
B:
	aB = 0
	bS = m.G1
	if bS == 2 {
		goto ac
	}
	aC = aB
ad:
	bZ = m.G1
	if bZ == 2 {
		goto ae
	}
	aD = aB
af:
	b6 = m.G1
	if b6 == 0 {
		goto ag
	}
	E = aC
ah:
	b8 = m.G1
	aE = 0
	if base.B2i32(b8 == aE)|base.B2i32(aD == aE) != 0 {
		goto ai
	}
	aG = E
aj:
	cb = m.G1
	if cb == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cm = m.G1
	if cm == 1 {
		r = q
		s = p
		t = S
		u = 2
		goto b
	}
	F = aI
	goto C
ac:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aC = bY
	goto ad
al:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aF
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + aH
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = E
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + aH
	aI = 0
	goto e
ae:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aD = b5
	goto af
ag:
	b7 = *(*int32)(unsafe.Add(a, _consts[40]))
	E = b7
	goto ah
ai:
	aF = 0
	m.StepsLeft = b - 1
	b9 = Fn6416(m, E, aF)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto al
	}
	aG = b9
	goto aj
ak:
	aI = aG
	goto e
D:
	m.StepsLeft = b - 1
	co = Fn3798(m, G, F, p, q)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		r = q
		s = p
		t = F
		u = 3
		goto b
	}
	T = co
	goto E
F:
	m.G0 = d + 16
	m.StepsLeft = b
	return T
G:
	aJ = 0
	m.StepsLeft = b - 1
	Fn8601(m, f, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		r = f
		s = g
		t = h
		u = 4
		goto b
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, a6, a7, a8, a9, ba, f, bb, bc, bd, be, bf, bg, bh, c, H int32
	var I, J, ax, w, x, bi, bj, bk, bl, bm, bn, bo, g, bp, j, bq int32
	var br, ay, az, K, ai, e, bs, L, aj, ak, bt, aA, bu, bv, al, bw int32
	var aB, bx, aC, by, N, O, bz, aD, bA, bB, bC, bD, bE, P, bF, bG int32
	var bH, bI, Q, am, an, ao, bJ, bK, bL, bM, bN, bO, bP, bQ, aE, aF int32
	var bR, bS, aG, bT, bU, bV, bW, bX, bY, bZ, R, b0, b1, b2, aH, aI int32
	var b3, k, b4, aJ, S, l, b5, aK, b6, ap, b7, b8, b9, ca, cb, aL int32
	var cc, cd, aM, aq, ce, cf, cg, ch, ci, cj, ck, ar, cl, cm, T, cn int32
	var aN, co, cp, y, cq, aO, cr, cs, aP, as, ct, cu, aQ, cv, cw, aR int32
	var aS, aT, cx, cy, cz, cA, cB, cC, aU, cD, cE, cF, aV, cG, h, cH int32
	var cI, cJ, U, cK, V, cL, cM, cN, cO, cP, z, cQ, cR, cS, cT, cU int32
	var d, n, A, aW, B, cV, cW, cX, cY, cZ, c0, c1, C, c2, o, c3 int32
	var c4, aX, aY, at, p, q, c5, W, au, av, c6, aZ, c7, c8, a0, c9 int32
	var a1, da, a2, X, db, dc, a3, dd, D, de, df, dg, dh, Y, Z, aa int32
	var di, dj, dk, ab, ac, ad, ae, dl, dm, dn, do, dp, dq, E, dr, ds int32
	var dt, a4, du, aw, dv, a5, F, af, ag, ah, dw, dx, dy, r, s, t int32
	var u, v, dz, dA, dB, dC, dD, dE, i, dF, dG, dH int32
	_ = cu
	G = 0
	a6 = m.G1
	if a6 == 2 {
		goto k
	}
	c = l0
	H = l1
	I = l2
	J = l3
	ax = G
	w = G
	x = G
l:
	bi = m.G1
	if bi == 2 {
		goto m
	}
	g = G
n:
	bp = m.G1
	if bp != 0 {
		goto o
	}
	j = base.B2i32(c == 0)
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	K = j
	ai = w
	e = x
r:
	bs = m.G1
	if bs == 0 {
		goto s
	}
	ak = ai
t:
	bt = m.G1
	aA = 0
	if base.B2i32(bt == aA)|base.B2i32(g == aA) != 0 {
		goto u
	}
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	al = ak
x:
	bw = m.G1
	if bw == 0 {
		goto y
	}
	N = c
	O = K
z:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	k = al
B:
	b4 = m.G1
	if b4 == 0 {
		goto C
	}
	S = N
	l = O
D:
	b5 = m.G1
	if l != 0 {
		goto E
	}
	aK = 1
F:
	if aK != 0 {
		goto G
	}
	U = S
H:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	aw = U
J:
	dv = m.G1
	if dv == 0 {
		goto K
	}
	F = aw
	af = l
	ag = k
	ah = e
d:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
M:
	dy = m.G1
	if dy == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 28
	ba = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bb
	H = bh
	I = bc
	J = bd
	ax = be
	w = bf
	x = bg
	goto l
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = v
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = u
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 28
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
	g = bo
	goto n
o:
	j = ax
	goto p
q:
	if j != 0 {
		F = c
		af = j
		ag = w
		ah = x
		goto d
	}
	if c&3 != 0 {
		F = c
		af = j
		ag = w
		ah = x
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if br&31 != 12 {
		F = c
		af = j
		ag = w
		ah = x
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+16)))
	az = ay & -2
	K = az
	ai = az
	e = ay
	goto r
s:
	L = ai
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 17966328 {
		al = L
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if aj != 0 {
		L = aj
		goto O
	}
	ak = aj
	goto t
u:
	m.StepsLeft = b - 1
	Fn4019(m, K, 17966328)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		r = c
		s = K
		t = ak
		u = e
		v = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aB = c + 20
	if e&1 != 0 {
		goto P
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bx
Q:
	by = *(*int32)(unsafe.Add(a, uint32(aC)))
	N = H + 8
	O = by
	goto z
P:
	aC = aB
	goto Q
A:
	aD = 2
	bA = m.G1
	if bA == aD {
		goto R
	}
	Q = O
	am = 1
	an = N
	ao = aD
S:
	bJ = m.G1
	bK = m.G1
	if bK == 2 {
		goto T
	}
	aE = 0
U:
	if base.B2i32(bJ == 0)|base.B2i32(aE == 0) != 0 {
		goto V
	}
	aG = Q
W:
	bT = m.G1
	if bT == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aI = 1
	b3 = m.G1
	if b3 == aI {
		r = N
		s = O
		t = al
		u = e
		v = aI
		goto a
	}
	k = aH
	goto B
R:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	bG = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = bF
	am = bG
	an = bH
	ao = bI
	goto S
Y:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aF
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ao
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	aH = 0
	goto f
T:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aE = bQ
	goto U
V:
	aF = 0
	m.StepsLeft = b - 1
	bR = Fn6421(m, Q, am, an, ao, aF)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto Y
	}
	aG = bR
	goto W
X:
	aH = aG
	goto f
C:
	m.StepsLeft = b - 1
	aJ = Fn3087(m, I, J)
	a = m.M
	b = m.StepsLeft
	S = aJ
	l = base.B2i32(aJ != 2)
	goto D
E:
	aK = b5
	goto F
G:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 2) != 0 {
		goto Z
	}
	h = S
aa:
	cH = m.G1
	if cH == 0 {
		goto ab
	}
ac:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 3) != 0 {
		goto ad
	}
ae:
	U = h
	goto H
Z:
	ap = 0
	b7 = m.G1
	if b7 == 2 {
		goto af
	}
	aM = ap
	aq = ap
ag:
	ce = m.G1
	if ce == 2 {
		goto ah
	}
	ar = ap
ai:
	cl = m.G1
	if cl == 0 {
		goto aj
	}
	T = aM
ak:
	cn = m.G1
	aN = 0
	if base.B2i32(cn == aN)|base.B2i32(ar == aN) != 0 {
		goto al
	}
	y = T
am:
	cq = m.G1
	if cq == 0 {
		goto an
	}
	as = aq
ao:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(ar == 1) != 0 {
		goto ap
	}
aq:
	cw = m.G1
	if cw == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cG = m.G1
	if cG == 1 {
		r = S
		s = l
		t = k
		u = e
		v = 2
		goto a
	}
	h = aV
	goto aa
af:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 8
	cb = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(aL)))
	cd = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aM = cc
	aq = cd
	goto ag
h:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aT
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aR
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aS
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 8
	aV = 0
	goto g
ah:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	ar = ck
	goto ai
aj:
	cm = *(*int32)(unsafe.Add(a, _consts[43]))
	T = cm
	goto ak
al:
	m.StepsLeft = b - 1
	co = Fn4473(m, T, 24, 18081180)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		aR = T
		aS = aq
		aT = 0
		goto h
	}
	y = co
	goto am
an:
	aO = y + 20
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if cr&1 != 0 {
		goto as
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cs
at:
	as = aP
	goto ao
as:
	aP = aO
	goto at
ap:
	m.StepsLeft = b - 1
	cu = Fn7492(m, as, 18081252, 0)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cv = m.G1
	if cv == aQ {
		aR = y
		aS = as
		aT = aQ
		goto h
	}
	goto aq
ar:
	aV = y
	goto g
ab:
	if h == 0 {
		goto i
	}
	if h&3 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 0
i:
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3075(m, I, J, h)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		r = h
		s = l
		t = k
		u = e
		v = 3
		goto a
	}
	goto ae
I:
	V = 0
	cL = m.G1
	if cL == 2 {
		goto au
	}
	d = U
	n = k
	A = V
	aW = V
	B = V
av:
	cV = m.G1
	if cV == 2 {
		goto aw
	}
	C = V
ax:
	c2 = m.G1
	if c2 != 0 {
		goto ay
	}
	o = base.B2i32(d == 0)
az:
	c3 = m.G1
	if c3 == 0 {
		goto aA
	}
	at = A
	p = o
	q = B
aB:
	c5 = m.G1
	if c5 == 0 {
		goto aC
	}
	av = at
aD:
	c6 = m.G1
	aZ = 0
	if base.B2i32(c6 == aZ)|base.B2i32(C == aZ) != 0 {
		goto aE
	}
aF:
	c8 = m.G1
	if c8 == 0 {
		goto aG
	}
	a0 = av
aH:
	c9 = m.G1
	if c9 == 0 {
		goto aI
	}
	X = a0
aJ:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(C == 1) != 0 {
		goto aK
	}
	D = X
aL:
	de = m.G1
	if de == 0 {
		goto aM
	}
aN:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(C == 2) != 0 {
		goto aO
	}
b:
	dh = m.G1
	if dh == 0 {
		goto aP
	}
	Y = D
	Z = p
	aa = q
e:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(C == 3) != 0 {
		goto aQ
	}
aR:
	dk = m.G1
	if dk == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	du = m.G1
	if du == 1 {
		r = U
		s = l
		t = k
		u = e
		v = 4
		goto a
	}
	aw = a4
	goto J
au:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 20
	cP = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(z)))
	cR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = cQ
	n = cU
	A = cR
	aW = cS
	B = cT
	goto av
c:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = ae
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ad
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 20
	a4 = 0
	goto j
aw:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	C = c1
	goto ax
ay:
	o = aW
	goto az
aA:
	if o != 0 {
		Y = A
		Z = o
		aa = B
		goto e
	}
	if d&3 != 0 {
		Y = A
		Z = o
		aa = B
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c4&31 != 12 {
		Y = A
		Z = o
		aa = B
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aY = aX & -2
	at = aY
	p = aY
	q = aX
	goto aB
aC:
	W = at
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 18081180 {
		a0 = W
		goto aH
	}
	au = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if au != 0 {
		W = au
		goto aT
	}
	av = au
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4019(m, p, 18081180)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		ab = av
		ac = p
		ad = q
		ae = 0
		goto c
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	a1 = d + 20
	if q&1 != 0 {
		goto aU
	}
	da = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = da
aV:
	X = a2
	goto aJ
aU:
	a2 = a1
	goto aV
aK:
	m.StepsLeft = b - 1
	dc = Fn7500(m, X, n)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	dd = m.G1
	if dd == a3 {
		ab = X
		ac = p
		ad = q
		ae = a3
		goto c
	}
	D = dc
	goto aL
aM:
	if D != 0 {
		goto b
	}
	if n == 0 {
		goto b
	}
	if n&3 != 0 {
		goto b
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4467(m, d, n)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		ab = D
		ac = p
		ad = q
		ae = 2
		goto c
	}
	goto b
aP:
	a4 = base.B2i32(D == 0)
	goto j
aQ:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16796388)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		ab = Y
		ac = Z
		ad = aa
		ae = 3
		goto c
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if aw != 0 {
		goto aW
	}
	a5 = 0
aX:
	m.StepsLeft = b
	return a5
aW:
	a5 = H
	goto aX
L:
	m.StepsLeft = b - 1
	Fn4020(m, F, 16778307)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		r = F
		s = af
		t = ag
		u = ah
		v = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4008(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aF, aG, aH, aI, aJ, n, aK, aL, aM, aN, aO, aP, s, A, o int32
	var Y, Z, K, aQ, aR, aS, aT, aU, aV, aW, d, aX, aY, aa, ab, aZ int32
	var ac, ad, ae, af, a0, L, a1, N, e, a2, a3, B, a4, ag, p, a5 int32
	var a6, a7, a8, a9, t, ba, bb, bc, bd, be, q, ah, ai, aj, ak, bf int32
	var bg, bh, bi, bj, bk, bl, al, bm, bn, O, C, bo, bp, am, an, P int32
	var Q, u, R, ao, bq, D, br, bs, ap, aq, E, F, bt, ar, bu, as int32
	var bv, bw, at, bx, by, bz, S, au, bA, bB, av, v, bC, bD, bE, bF int32
	var bG, bH, bI, w, bJ, bK, bL, aw, bM, G, bN, bO, f, bP, bQ, ax int32
	var bR, c, bS, T, bT, ay, bU, g, x, bV, bW, bX, bY, bZ, az, b0 int32
	var y, b1, b2, aA, b3, b4, b5, b6, b7, H, b8, b9, ca, cb, U, V int32
	var I, aB, cc, cd, ce, cf, cg, ch, ci, aC, cj, ck, W, X, cl, aD int32
	var cm, cn, co, cp, cq, cr, cs, ct, cu, J, cv, cw, cx, cy, cz, aE int32
	var cA, cB, cC, cD, cE, h, i, j, k, l, cF, cG, cH, cI, cJ, cK int32
	var r, cL, cM, cN int32
	_, _ = cm, cA
	z = 0
	aF = m.G1
	if aF == 2 {
		goto h
	}
	s = l0
	A = l1
	o = l2
	Y = z
	Z = z
	K = z
i:
	aQ = m.G1
	if aQ == 2 {
		goto j
	}
	d = z
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	N = Y
	e = Z
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	B = N
o:
	a4 = m.G1
	ag = 0
	if base.B2i32(a4 == ag)|base.B2i32(d == ag) != 0 {
		goto p
	}
	G = B
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	f = K
s:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	c = o
u:
	bS = m.G1
	if bS == 0 {
		goto v
	}
	g = s
	x = G
w:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
y:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(d == 3) != 0 {
		goto z
	}
	az = x
A:
	b0 = m.G1
	if b0 != 0 {
		goto B
	}
	y = base.B2i32(A == 0)
C:
	b1 = m.G1
	if b1 == 0 {
		goto D
	}
E:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(d == 4) != 0 {
		goto F
	}
d:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(d == 5) != 0 {
		goto G
	}
H:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 6) != 0 {
		goto I
	}
c:
	cE = m.G1
	if cE == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 24
	aJ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	s = aK
	A = aP
	o = aL
	Y = aM
	Z = aN
	K = aO
	goto i
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = l
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = k
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 24
	m.StepsLeft = b
	return
j:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	d = aW
	goto k
l:
	aY = m.G0
	aa = 16
	ab = aY - aa
	m.G0 = ab
	aZ = m.G0
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	if ac != 0 {
		L = ac
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(aZ-aa)+12)) = ad
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	if af == ae {
		L = ae
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(af+12)))
	L = a0
e:
	a1 = *(*int32)(unsafe.Add(a, uint32(L+312)))
	N = base.B2i32(a1 == 2)
	e = ab
	goto m
n:
	if N != 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[44]))
	if a3&2 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	B = e + 12
	goto o
p:
	p = 0
	a5 = m.G1
	if a5 == 2 {
		goto L
	}
	q = B
	ah = p
	ai = p
	aj = p
	ak = p
M:
	bf = m.G1
	if bf == 2 {
		goto N
	}
	al = p
O:
	bm = m.G1
	if bm == 0 {
		goto P
	}
	P = ah
	Q = ai
	u = aj
	R = ak
	ao = p
Q:
	bq = m.G1
	if bq == 0 {
		goto R
	}
	E = P
	F = Q
S:
	bt = m.G1
	if F != 0 {
		goto T
	}
	ar = 1
U:
	if ar != 0 {
		goto V
	}
W:
	by = m.G1
	if by == 0 {
		goto X
	}
	av = u
Y:
	v = av
b:
	bC = m.G1
	if bC == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bM = m.G1
	if bM == 1 {
		h = s
		i = o
		j = B
		k = K
		l = 0
		goto a
	}
	G = aw
	goto q
L:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 20
	a9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+16))
	be = *(*int32)(unsafe.Add(a, uint32(t)+8))
	q = ba
	ah = bb
	ai = be
	aj = bc
	ak = bd
	goto M
aa:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = R
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 20
	aw = 0
	goto f
N:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	al = bl
	goto O
P:
	bn = m.G0
	O = bn - 16
	m.G0 = O
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = C
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	bp = *(*int32)(unsafe.Add(a, uint32(C+4)))
	am = bo + bp<<2
	an = *(*int32)(unsafe.Add(a, uint32(C+8)))
	P = an
	Q = am
	u = 0
	R = O
	ao = base.B2i32(uint32(am) <= uint32(an))
	goto Q
R:
	if ao == 0 {
		goto ab
	}
ac:
	if q == 0 {
		v = u
		goto b
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	v = aq
	goto b
ad:
	E = D
	F = base.B2i32(q == 0)
	goto S
ab:
	D = P
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(D+16)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if bs&128 == 0 {
		goto ad
	}
	ap = D + 28
	if uint32(ap) < uint32(Q) {
		D = ap
		goto ae
	}
	goto ac
T:
	ar = bt
	goto U
V:
	bu = m.G1
	as = 0
	if base.B2i32(bu == as)|base.B2i32(al == as) != 0 {
		goto af
	}
	at = F
ag:
	bx = m.G1
	if bx == 0 {
		goto ah
	}
ai:
	goto W
af:
	m.StepsLeft = b - 1
	bv = Fn9045(m, E)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto aa
	}
	at = bv
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	goto ai
X:
	bz = *(*int32)(unsafe.Add(a, uint32(E+8)))
	m.StepsLeft = b - 1
	S = Fn5667(m, bz)
	a = m.M
	b = m.StepsLeft
	if S == 2 {
		v = u
		goto b
	}
	au = S + 16
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if bA&32 == 0 {
		v = au
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bB
	goto Y
Z:
	m.G0 = R + 16
	aw = v
	goto f
r:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = bO
	goto s
t:
	m.StepsLeft = b - 1
	bQ = Fn4000(m, 0, G, f, s, o)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bR = m.G1
	if bR == ax {
		h = s
		i = o
		j = G
		k = f
		l = ax
		goto a
	}
	c = bQ
	goto u
v:
	T = *(*int32)(unsafe.Add(a, _consts[45]))
	if T&1 != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	bT = Fn7945(m, T)
	a = m.M
	b = m.StepsLeft
	ay = bT
ak:
	bU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	g = ay
	x = bU - 1
	goto w
aj:
	ay = T<<8 | 14
	goto ak
x:
	m.StepsLeft = b - 1
	Fn7561(m, c, x)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		h = g
		i = c
		j = x
		k = f
		l = 2
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	bY = Fn7565(m, c, 16898532, 14)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		h = g
		i = c
		j = x
		k = f
		l = 3
		goto a
	}
	az = bY
	goto A
B:
	y = az
	goto C
D:
	if y != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	goto E
F:
	aA = 0
	b3 = m.G1
	if b3 == 2 {
		goto al
	}
	U = c
	V = 16903283
	I = e
	aB = aA
am:
	cc = m.G1
	if cc == 2 {
		goto an
	}
	aC = aA
ao:
	cj = m.G1
	if cj == 0 {
		goto ap
	}
	X = aB
aq:
	cl = m.G1
	aD = 0
	if base.B2i32(cl == aD)|base.B2i32(aC == aD) != 0 {
		goto ar
	}
as:
	co = m.G1
	if co == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cy = m.G1
	if cy == 1 {
		h = g
		i = c
		j = y
		k = f
		l = 4
		goto a
	}
	goto d
al:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 16
	b7 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(H)))
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(H)+12))
	U = b8
	V = b9
	I = ca
	aB = cb
	goto am
au:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(J))) = U
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = X
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	goto g
an:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aC = ci
	goto ao
ap:
	ck = m.G0
	W = ck - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = I
	X = W
	goto aq
ar:
	m.StepsLeft = b - 1
	cm = Fn7440(m, U, V, I)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto au
	}
	goto as
at:
	m.G0 = X + 16
	goto g
G:
	aE = 1
	m.StepsLeft = b - 1
	cA = Fn7565(m, c, 17013873, aE)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == aE {
		h = g
		i = c
		j = y
		k = f
		l = 5
		goto a
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn4002(m, c, g)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		h = g
		i = c
		j = y
		k = f
		l = 6
		goto a
	}
	goto c
J:
	m.G0 = e + 16
	goto K
}
func Fn4027(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, ab, ac, ad, ae, af, p, ag, ah, ai, b, H, I, aj, ak, al int32
	var am, an, ao, ap, k, aq, ar, J, K, q, L, i, as, l, at, N int32
	var au, j, av, aw, O, P, ax, ay, r, az, Q, aA, aB, aC, s, R int32
	var S, n, T, f, t, aD, aE, U, u, V, aF, v, aG, o, w, aH int32
	var W, aI, aJ, d, x, aK, aL, aM, y, X, z, Y, Z, aa, g, e int32
	var aN, A, B, aO, aP, C, aQ, aR, aS, D, E, F, aT, aU, aV, aW int32
	var aX, aY, G, aZ, a0, a1 int32
	h = 0
	ab = m.G1
	if ab == 2 {
		goto i
	}
	b = l0
	H = h
	I = h
j:
	aj = m.G1
	if aj == 2 {
		goto k
	}
	k = h
l:
	aq = m.G1
	if aq == 0 {
		goto m
	}
	q = H
	L = h
	i = I
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	l = q
p:
	at = m.G1
	if at == 0 {
		goto q
	}
	j = l
r:
	av = m.G1
	if av == 0 {
		goto s
	}
t:
	aw = m.G1
	O = 0
	if base.B2i32(aw == O)|base.B2i32(k == O) != 0 {
		goto u
	}
	r = j
v:
	az = m.G1
	if az == 0 {
		g = b
		e = r
		goto a
	}
	Q = r
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	o = b
	w = Q
y:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
A:
	aJ = m.G1
	if aJ == 0 {
		goto B
	}
	d = o
	x = w
f:
	aK = m.G1
	if aK == 0 {
		goto C
	}
	Z = d
	aa = x
D:
	g = Z
	e = aa
a:
	aN = m.G1
	if aN == 0 {
		goto E
	}
	A = g
	B = e
g:
	aO = m.G1
	if aO == 0 {
		goto F
	}
	C = A
G:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(k == 2) != 0 {
		goto H
	}
I:
	aS = m.G1
	if aS == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b = ag
	H = ah
	I = ai
	goto j
b:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = F
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(G))) = D
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = i
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 12
	m.StepsLeft = c
	return 0
k:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	k = ap
	goto l
m:
	ar = m.G0
	J = ar - 16
	m.G0 = J
	K = 2
	q = K
	L = base.B2i32(b == K)
	i = J
	goto n
o:
	if L != 0 {
		g = b
		e = q
		goto a
	}
	l = base.B2i32(b == 0)
	goto p
q:
	if l != 0 {
		d = b
		x = l
		goto f
	}
	N = b & 3
	if N != 0 {
		d = b
		x = N
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	j = base.B2i32(au&31 != 5)
	goto r
s:
	if j != 0 {
		Q = j
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	goto t
u:
	P = 1
	m.StepsLeft = c - 1
	ax = Fn3065(m, P, i)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == P {
		D = b
		E = j
		F = 0
		goto b
	}
	r = ax
	goto v
x:
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if aB&31 != 12 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+16)))
	s = aC & -2
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if s == 18091032 {
		S = 1
		goto L
	}
	R = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if R != 0 {
		s = R
		goto K
	}
c:
	S = 0
L:
	if S != 0 {
		goto M
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n&31 != 7 {
		A = b
		B = n
		goto g
	}
	T = b + 12
	f = 0
	t = h
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n&8192 == 0 {
		goto O
	}
	if uint32(f) < uint32(int32(uint32(n)>>15)&127) {
		U = T
		goto h
	}
	g = b
	e = b
	goto a
M:
	g = b
	e = b
	goto a
P:
	aG = *(*int32)(unsafe.Add(a, _consts[46]))
	o = aG
	w = v
	goto y
d:
	goto P
h:
	u = *(*int32)(unsafe.Add(a, uint32(U+t)))
	if u == 0 {
		v = f
		goto d
	}
	if u&3 != 0 {
		v = f
		goto d
	}
	V = f + 1
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if aF&31 == 5 {
		f = V
		t = t + 4
		goto N
	}
	v = V
	goto d
Q:
	aE = *(*int32)(unsafe.Add(a, uint32(b+20)))
	U = aE
	goto h
O:
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	if f < aD {
		goto Q
	}
	g = b
	e = b
	goto a
z:
	m.StepsLeft = c - 1
	Fn3993(m, o, 17967296, 0)
	a = m.M
	c = m.StepsLeft
	W = 1
	aI = m.G1
	if aI == W {
		D = o
		E = w
		F = W
		goto b
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL&31 != 12 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+16)))
	y = aM & -2
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if y == 18091032 {
		z = 1
		goto S
	}
	X = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if X != 0 {
		y = X
		goto R
	}
e:
	z = 0
S:
	Y = base.B2i32(z == 0)
	if z == 0 {
		A = Y
		B = d
		goto g
	}
	Z = Y
	aa = d
	goto D
E:
	m.G0 = i + 16
	m.StepsLeft = c
	return e
F:
	aP = *(*int32)(unsafe.Add(a, _consts[46]))
	C = aP
	goto G
H:
	m.StepsLeft = c - 1
	Fn3993(m, C, 17967296, 0)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		D = C
		E = B
		F = 2
		goto b
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4139(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, a5, a6, a7, a8, a9, l, ba, bb, bc, bd, be, d, f, ay, az int32
	var n, bf, bg, bh, bi, bj, bk, bl, h, bm, bn, ae, bo, o, i, bp int32
	var aA, bq, aB, br, bs, af, bt, g, bu, bv, bw, ag, aC, aD, I, bx int32
	var aE, p, by, J, bz, aF, bA, bB, bC, bD, bE, ah, bF, bG, bH, q int32
	var ai, aG, bI, bJ, bK, bL, bM, bN, bO, aH, bP, r, bQ, aI, aJ, bR int32
	var bS, K, bT, aK, bU, bV, L, bW, bX, bY, bZ, b0, b1, aj, b2, b3 int32
	var b4, ak, aL, b5, al, b6, b7, s, j, b8, aM, b9, ca, cb, aN, cc int32
	var am, cd, N, ce, cf, cg, ch, ci, O, cj, ck, cl, cm, c, t, aO int32
	var u, cn, co, cp, cq, cr, cs, ct, v, cu, k, cv, cw, aP, aQ, an int32
	var P, Q, cx, R, ao, ap, cy, aR, cz, cA, aS, cB, aT, cC, aq, aU int32
	var cD, w, x, y, cE, aV, cF, cG, aW, cH, e, cI, cJ, cK, cL, aX int32
	var cM, aY, aZ, S, z, cN, A, T, U, V, cO, cP, cQ, W, X, Y int32
	var Z, aa, cR, cS, cT, cU, cV, cW, ab, cX, cY, cZ, a0, c0, ar, c1 int32
	var as, a1, a2, c2, at, c3, c4, c5, c6, c7, c8, ac, c9, da, db, dc int32
	var au, av, aw, ax, dd, de, df, dg, dh, di, dj, dk, a3, a4, dl, dm int32
	var dn, do, dp, dq, dr, ds, dt, ad, du, dv, dw, dx, dy, B, C, D int32
	var E, F, dz, dA, dB, dC, dD, dE, G, dF, dG, dH int32
	_ = dl
	H = 0
	a5 = m.G1
	if a5 == 2 {
		goto m
	}
	d = l0
	f = l1
	ay = H
	az = H
	n = H
n:
	bf = m.G1
	if bf == 2 {
		goto o
	}
	h = H
p:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	o = ay
	i = az
r:
	bp = m.G1
	if o != 0 {
		goto s
	}
	aA = 1
t:
	if aA != 0 {
		goto u
	}
	g = o
v:
	bu = m.G1
	if bu == 0 {
		goto w
	}
	I = f
x:
	bx = m.G1
	if bx == 0 {
		goto y
	}
	J = I
z:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	al = J
B:
	b6 = m.G1
	if b6 == 0 {
		goto C
	}
	s = al
	j = n
D:
	b8 = m.G1
	if s != 0 {
		goto E
	}
	aM = 1
F:
	if aM != 0 {
		goto G
	}
	am = d
H:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	ar = s
J:
	c1 = m.G1
	if c1 == 0 {
		goto K
	}
L:
	as = am
	a1 = ar
	a2 = j
M:
	c2 = m.G1
	if c2 != 0 {
		goto N
	}
	at = i + 12
O:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
i:
	dy = m.G1
	if dy == 0 {
		goto Q
	}
R:
	m.StepsLeft = b
	return
m:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 20
	a9 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	be = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = ba
	f = be
	ay = bc
	az = bb
	n = bd
	goto n
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = F
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = E
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 20
	m.StepsLeft = b
	return
o:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	h = bl
	goto p
q:
	bn = m.G0
	ae = bn - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = f
	bo = *(*int32)(unsafe.Add(a, _consts[47]))
	o = bo
	i = ae
	goto r
s:
	aA = bp
	goto t
u:
	bq = m.G1
	aB = 0
	if base.B2i32(bq == aB)|base.B2i32(h == aB) != 0 {
		goto S
	}
	af = o
T:
	bt = m.G1
	if bt == 0 {
		goto U
	}
V:
	g = af
	goto v
S:
	m.StepsLeft = b - 1
	br = Fn7939(m, 16890613, 13)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		B = d
		C = f
		D = o
		E = n
		F = 0
		goto a
	}
	af = br
	goto T
U:
	*(*int32)(unsafe.Add(a, _consts[47])) = af
	goto V
w:
	if f == 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if bv&31 != 12 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ag = bw & -2
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 18091032 {
		aD = 1
		goto X
	}
	aC = *(*int32)(unsafe.Add(a, uint32(ag+52)))
	if aC != 0 {
		ag = aC
		goto W
	}
d:
	aD = 0
X:
	I = base.B2i32(aD == 0)
	goto x
y:
	if I != 0 {
		as = d
		a1 = I
		a2 = n
		goto M
	}
	if d == 0 {
		goto j
	}
	if d&3 != 0 {
		goto j
	}
	p = d + 4
b:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	J = by
	goto z
j:
	switch d {
	case 0:
		p = 18725124
		goto b
	default:
	case 2:
		goto Y
	case 6:
		goto Z
	}
	if d&1 != 0 {
		goto aa
	}
	aE = 18726620
ab:
	p = aE
	goto b
Z:
	p = 18725120
	goto b
Y:
	p = 18725116
	goto b
aa:
	aE = 18725052
	goto ab
A:
	aF = 0
	bA = m.G1
	if bA == 2 {
		goto ac
	}
	q = J
	ai = g
	aG = aF
ad:
	bI = m.G1
	if bI == 2 {
		goto ae
	}
	aH = aF
af:
	bP = m.G1
	if bP == 0 {
		goto ag
	}
	r = aG
ah:
	bQ = m.G1
	aI = 0
	if base.B2i32(bQ == aI)|base.B2i32(aH == aI) != 0 {
		goto ai
	}
	K = q
aj:
	bT = m.G1
	if bT == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = 1
	b5 = m.G1
	if b5 == aL {
		B = d
		C = J
		D = g
		E = n
		F = aL
		goto a
	}
	al = ak
	goto B
ac:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ah)))
	bG = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	q = bF
	ai = bG
	aG = bH
	goto ad
al:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aJ
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = q
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = r
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	ak = 0
	goto e
ae:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aH = bO
	goto af
ag:
	if q != 0 {
		r = 0
		goto ah
	}
	ak = 1
	goto e
ai:
	aJ = 0
	m.StepsLeft = b - 1
	bR = Fn8618(m, q, ai, aJ)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto al
	}
	K = bR
	goto aj
ak:
	if K == 0 {
		L = r
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if aK == 0 {
		L = r
		goto f
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if bU&15 == 7 {
		L = r
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	L = int32(uint32(bV)>>20) & 1
f:
	ak = L
	goto e
C:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = base.B2i32(al == 0)
	j = b7
	goto D
E:
	aM = b8
	goto F
G:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(h == 2) != 0 {
		goto am
	}
	aN = d
an:
	cc = m.G1
	if cc == 0 {
		goto i
	}
	am = aN
	goto H
am:
	m.StepsLeft = b - 1
	ca = Fn4029(m, d, j)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		B = d
		C = s
		D = g
		E = j
		F = 2
		goto a
	}
	aN = ca
	goto an
I:
	N = 0
	ce = m.G1
	if ce == 2 {
		goto ao
	}
	c = j
	t = N
	aO = N
	u = N
ap:
	cn = m.G1
	if cn == 2 {
		goto aq
	}
	v = N
ar:
	cu = m.G1
	if cu != 0 {
		goto as
	}
	k = base.B2i32(c == 0)
at:
	cv = m.G1
	if cv == 0 {
		goto au
	}
	an = t
	P = k
	Q = u
av:
	cx = m.G1
	if cx == 0 {
		goto aw
	}
	ap = an
ax:
	cy = m.G1
	aR = 0
	if base.B2i32(cy == aR)|base.B2i32(v == aR) != 0 {
		goto ay
	}
az:
	cA = m.G1
	if cA == 0 {
		goto aA
	}
	aS = ap
aB:
	cB = m.G1
	if cB == 0 {
		goto aC
	}
	w = aS
	x = P
	y = Q
aD:
	cE = m.G1
	if w != 0 {
		goto aE
	}
	aV = 1
aF:
	if aV == 0 {
		S = c
		z = w
		goto g
	}
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(v == 1) != 0 {
		goto aG
	}
	e = w
aH:
	cI = m.G1
	if cI == 0 {
		goto aI
	}
aJ:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(v == 2) != 0 {
		goto aK
	}
aL:
	cL = m.G1
	if cL == 0 {
		goto aM
	}
	aY = c
	aZ = e
aN:
	S = aY
	z = aZ
g:
	cN = m.G1
	if cN == 0 {
		goto aO
	}
	A = S
	T = z
	U = x
	V = y
h:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(v == 3) != 0 {
		goto aP
	}
aQ:
	cQ = m.G1
	if cQ == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c0 = m.G1
	if c0 == 1 {
		B = am
		C = s
		D = g
		E = j
		F = 3
		goto a
	}
	ar = a0
	goto J
ao:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(O)))
	ck = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c = cj
	t = cm
	aO = ck
	u = cl
	goto ap
c:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aa
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = W
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Z
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 16
	a0 = 0
	goto k
aq:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	v = ct
	goto ar
as:
	k = aO
	goto at
au:
	if k != 0 {
		A = c
		T = t
		U = k
		V = u
		goto h
	}
	if c&3 != 0 {
		A = c
		T = t
		U = k
		V = u
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if cw&31 != 12 {
		A = c
		T = t
		U = k
		V = u
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aQ = aP & -2
	an = aQ
	P = aQ
	Q = aP
	goto av
aw:
	R = an
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 18091032 {
		aS = R
		goto aB
	}
	ao = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if ao != 0 {
		R = ao
		goto aS
	}
	ap = ao
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4019(m, P, 18091032)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		W = c
		X = ap
		Y = P
		Z = Q
		aa = 0
		goto c
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	aT = c + 20
	if Q&1 == 0 {
		goto aT
	}
	aq = aT
aU:
	aU = aq + 4
	cD = *(*int32)(unsafe.Add(a, uint32(aU)))
	w = cD
	x = aq
	y = aU
	goto aD
aT:
	cC = *(*int32)(unsafe.Add(a, uint32(aT)))
	aq = cC
	goto aU
aE:
	aV = cE
	goto aF
aG:
	m.StepsLeft = b - 1
	cG = Fn9054(m, c)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cH = m.G1
	if cH == aW {
		W = c
		X = w
		Y = x
		Z = y
		aa = aW
		goto c
	}
	e = cG
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	if e == 0 {
		S = c
		z = e
		goto g
	}
	if e&3 != 0 {
		S = c
		z = e
		goto g
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4467(m, c, e)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		W = c
		X = e
		Y = x
		Z = y
		aa = 2
		goto c
	}
	goto aL
aM:
	aX = x + 4
	cM = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = aX
	aZ = cM
	goto aN
aO:
	a0 = z
	goto k
aP:
	m.StepsLeft = b - 1
	Fn4020(m, A, 16890617)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		W = A
		X = T
		Y = U
		Z = V
		aa = 3
		goto c
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ar
	goto L
N:
	at = a1
	goto O
P:
	c4 = m.G1
	if c4 == 2 {
		goto aV
	}
	au = as
	av = g
	aw = 1
	ax = at
aW:
	dd = m.G1
	de = m.G1
	if de == 2 {
		goto aX
	}
	a3 = 0
aY:
	if base.B2i32(dd == 0)|base.B2i32(a3 == 0) != 0 {
		goto aZ
	}
a0:
	dn = m.G1
	if dn == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dx = m.G1
	if dx == 1 {
		B = as
		C = at
		D = g
		E = a2
		F = 4
		goto a
	}
	goto i
aV:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 16
	c8 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	da = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	db = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	au = c9
	av = da
	aw = db
	ax = dc
	goto aW
a1:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = a4
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = au
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ax
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 16
	goto l
aX:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	a3 = dk
	goto aY
aZ:
	a4 = 0
	m.StepsLeft = b - 1
	dl = Fn8637(m, au, av, aw, ax, 10, a4)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto a1
	}
	goto a0
Q:
	m.G0 = i + 16
	goto R
}
func Fn4240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aG, aH, aI, aJ, aK, d, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var c, g, h, ac, L, t, ad, ae, k, aU, aV, aW, aX, aY, aZ, a0 int32
	var r, a1, a2, af, ag, a3, N, l, n, a4, ah, ai, a5, a6, a7, a8 int32
	var a9, aj, ba, bb, u, ak, bc, O, bd, be, bf, bg, bh, bi, bj, bk int32
	var al, bl, bm, P, bn, am, bo, bp, Q, bq, br, bs, bt, bu, bv, an int32
	var bw, bx, by, ao, bz, o, bA, v, bB, p, bC, bD, ap, bE, bF, aq int32
	var i, R, w, bG, bH, ar, bI, x, bJ, bK, y, bL, z, bM, as, A int32
	var bN, S, q, at, au, av, aw, T, ax, ay, az, U, aA, aB, bO, s int32
	var V, B, C, D, bP, bQ, bR, W, bS, bT, X, Y, Z, aa, bU, aC int32
	var bV, bW, aD, bX, ab, E, bY, bZ, b0, aE, b1, aF, j, b2, F, G int32
	var H, I, J, K, b3, b4, b5, b6, b7, b8, e, b9, ca, cb int32
	f = 0
	aG = m.G1
	if aG == 2 {
		goto h
	}
	c = l0
	g = l1
	h = l2
	ac = f
	L = f
	t = f
	ad = f
	ae = f
	k = f
i:
	aU = m.G1
	if aU == 2 {
		goto j
	}
	r = f
k:
	a1 = m.G1
	if a1 == 0 {
		goto l
	}
	N = ac
	l = ad
	n = ae
m:
	a4 = m.G1
	ah = 0
	if base.B2i32(a4 == ah)|base.B2i32(r == ah) != 0 {
		goto n
	}
	o = L
o:
	bA = m.G1
	if bA != 0 {
		goto p
	}
	v = base.B2i32(h == o)
q:
	bB = m.G1
	if bB == 0 {
		goto r
	}
	i = v
	R = o
	w = t
s:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(r == 1) != 0 {
		goto t
	}
	x = R
u:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	B = x
	C = w
	D = k
w:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(r == 2) != 0 {
		goto x
	}
	W = C
y:
	bS = m.G1
	if bS == 0 {
		goto z
	}
A:
	X = i
	Y = B
	Z = W
	aa = D
e:
	bU = m.G1
	if bU == 0 {
		goto B
	}
	ab = g
	E = X
C:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(r == 3) != 0 {
		goto D
	}
	aE = c
E:
	b1 = m.G1
	if b1 != 0 {
		goto F
	}
	aF = aE ^ 1
G:
	j = aF
a:
	b2 = m.G1
	if b2 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 36
	aK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aL
	g = aT
	h = aM
	ac = aN
	L = aO
	t = aQ
	ad = aP
	ae = aR
	k = aS
	goto i
b:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = K
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = J
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 36
	m.StepsLeft = b
	return 0
j:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	r = a0
	goto k
l:
	a2 = m.G0
	af = a2 - 16
	m.G0 = af
	ag = g + 8
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	N = ag
	l = a3
	n = af
	goto m
n:
	ai = 0
	a5 = m.G1
	if a5 == 2 {
		goto I
	}
	u = l
	ak = ai
J:
	bc = m.G1
	if bc != 0 {
		goto K
	}
	O = 0
L:
	bd = m.G1
	be = m.G1
	if be == 2 {
		goto M
	}
	al = ai
N:
	if base.B2i32(bd == 0)|base.B2i32(al == 0) != 0 {
		goto O
	}
	P = u
P:
	bn = m.G1
	if bn == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bz = m.G1
	if bz == 1 {
		F = g
		G = N
		H = L
		I = t
		J = k
		K = 0
		goto b
	}
	o = ao
	goto o
R:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(an))) = u
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = O
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 8
	ao = 0
	goto f
I:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 8
	a9 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(aj)))
	bb = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	u = ba
	ak = bb
	goto J
K:
	O = ak
	goto L
M:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	al = bk
	goto N
O:
	m.StepsLeft = b - 1
	bl = Fn3568(m, u)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto R
	}
	P = bl
	goto P
Q:
	if P < 0 {
		Q = O
		goto g
	}
	am = P & 16777215
	bo = *(*int32)(unsafe.Add(a, _consts[36]))
	if bo <= am {
		Q = 0
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(am<<4)+uint32(_consts[37])))
	Q = bp
g:
	ao = Q
	goto f
p:
	v = N
	goto q
r:
	if v != 0 {
		X = v
		Y = o
		Z = t
		aa = k
		goto e
	}
	p = 1
	bC = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bC != p {
		j = p
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h+71))))
	if bD&1 != 0 {
		j = p
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o+12)))
	bE = base.B2i32(ap != 1)
	if ap != 1 {
		j = p
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(o+71))))
	aq = bF & 1
	if aq != 0 {
		j = p
		goto a
	}
	i = p
	R = aq
	w = bE
	goto s
t:
	m.StepsLeft = b - 1
	bH = Fn7542(m, l)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bI = m.G1
	if bI == ar {
		F = g
		G = i
		H = R
		I = w
		J = k
		K = ar
		goto b
	}
	x = bH
	goto u
v:
	if x != 0 {
		X = i
		Y = x
		Z = w
		aa = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1048576
	if c&3 == 0 {
		q = c
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bK == 0 {
		goto S
	}
	y = c + 1
	if y&3 == 0 {
		q = y
		goto c
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bL == 0 {
		s = y
		goto d
	}
	z = c + 2
	if z&3 == 0 {
		q = z
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bM == 0 {
		s = z
		goto d
	}
	as = 3
	A = c + as
	if A&as == 0 {
		q = A
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bN == 0 {
		s = A
		goto d
	}
	S = c + 4
	if S&3 != 0 {
		s = S
		goto d
	}
	q = S
c:
	at = q - 5
	au = q - 4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 4
	aw = at + av
	T = au + av
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	ay = -2139062144
	if (16843008-ax|ax)&ay == ay {
		at = aw
		au = T
		goto T
	}
	az = aw
	U = T
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 1
	aB = az + aA
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bO != 0 {
		az = aB
		U = U + aA
		goto U
	}
	s = aB
d:
	V = s - c
V:
	B = V
	C = V + c
	D = n + 12
	goto w
S:
	V = 0
	goto V
x:
	m.StepsLeft = b - 1
	bQ = Fn7539(m, c, C, h, D)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		F = g
		G = i
		H = B
		I = C
		J = D
		K = 2
		goto b
	}
	W = bQ
	goto y
z:
	if B != W {
		j = i
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bT != 1048576 {
		j = i
		goto a
	}
	goto A
B:
	aC = l + 16
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if bV&32 != 0 {
		goto W
	}
	aD = aC
X:
	bX = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ab = bX
	E = aD
	goto C
W:
	bW = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bW
	goto X
D:
	m.StepsLeft = b - 1
	bZ = Fn4241(m, c, h, E, ab)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		F = ab
		G = E
		H = Y
		I = Z
		J = aa
		K = 3
		goto b
	}
	aE = bZ
	goto E
F:
	aF = E
	goto G
H:
	m.G0 = n + 16
	m.StepsLeft = b
	return j
}
func Fn4337(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, bn, bo, bp, bq, br, ah, bs, bt, bu, aE, e, aF, bv, bw, bx int32
	var by, bz, bA, bB, g, bC, bD, ai, c, I, bE, bF, bG, s, bH, aG int32
	var bI, aH, bJ, bK, aj, bL, t, bM, ak, bN, bO, bP, bQ, bR, u, bS int32
	var bT, bU, bV, bW, J, al, am, an, ao, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, aI, aJ, b5, b6, aK, b7, b8, b9, ca, cb, cc, cd, v, ce, cf int32
	var cg, aL, aM, ch, K, ci, cj, ap, ck, cl, cm, cn, co, aN, cp, cq int32
	var L, aO, cr, cs, ct, cu, cv, cw, cx, aP, cy, aQ, h, aR, cz, cA int32
	var cB, aS, cC, cD, aq, cE, aT, cF, cG, cH, cI, cJ, cK, cL, aU, cM int32
	var cN, cO, aV, cP, aW, cQ, cR, aX, N, O, cS, P, cT, cU, cV, cW int32
	var cX, Q, cY, cZ, c0, c1, d, aY, aZ, w, c2, c3, c4, c5, c6, c7 int32
	var c8, k, c9, da, a0, a1, R, ar, db, a2, as, dc, a3, dd, de, f int32
	var df, S, dg, T, a4, a5, x, at, dh, di, a6, dj, y, dk, dl, dm int32
	var U, V, dn, do, dp, a7, i, l, n, o, dq, dr, ds, W, dt, du int32
	var dv, a8, dw, z, A, B, C, D, dx, dy, dz, dA, dB, dC, X, dD int32
	var dE, dF, a9, dG, au, dH, av, Y, dI, Z, dJ, dK, dL, dM, dN, aw int32
	var dO, dP, dQ, E, ba, bb, dR, dS, dT, dU, dV, dW, dX, F, dY, dZ int32
	var bc, bd, j, be, G, d0, d1, d2, bf, d3, d4, ax, d5, aa, d6, H int32
	var d7, d8, bg, d9, ab, ea, bh, eb, ac, ec, ed, ee, ay, ef, az, eg int32
	var eh, ei, ad, ae, af, ej, ek, el, em, en, eo, aA, ep, eq, er, bi int32
	var es, aB, et, ag, eu, ev, ew, bj, ex, ey, bk, bl, bm, p, q, r int32
	var ez, eA, eB, eC, eD, eE, aC, eF, eG, eH int32
	aD = 0
	bn = m.G1
	if bn == 2 {
		goto l
	}
	aE = l0
	e = l1
	aF = aD
m:
	bv = m.G1
	if bv == 2 {
		goto n
	}
	g = aD
o:
	bC = m.G1
	if bC == 0 {
		goto p
	}
	c = aE
	I = aF
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	s = I
s:
	bH = m.G1
	if s != 0 {
		goto t
	}
	aG = 1
u:
	if aG != 0 {
		goto v
	}
	t = s
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	K = e
y:
	ci = m.G1
	if ci == 0 {
		goto z
	}
A:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	aW = K
C:
	cQ = m.G1
	if cQ == 0 {
		goto D
	}
	aX = aW
E:
	N = aX
	O = t
F:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	au = N
H:
	dH = m.G1
	if dH == 0 {
		goto I
	}
	Y = au
J:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	aB = Y
L:
	et = m.G1
	if et == 0 {
		goto M
	}
	ag = aB
N:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
	bj = ag
P:
	ex = m.G1
	if ex == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 12
	br = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(ah)))
	bt = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aE = bs
	e = bu
	aF = bt
	goto m
a:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = r
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = c
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = q
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 12
	m.StepsLeft = b
	return 0
n:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	g = bB
	goto o
p:
	bD = m.G0
	ai = bD - 160
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+148)) = e
	c = ai
	I = base.B2i32(e == 0)
	goto q
r:
	if I != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if bF&31 == 5 {
		N = e
		O = I
		goto F
	}
e:
	bG = *(*int32)(unsafe.Add(a, _consts[48]))
	s = bG
	goto s
t:
	aG = bH
	goto u
v:
	bI = m.G1
	aH = 0
	if base.B2i32(bI == aH)|base.B2i32(g == aH) != 0 {
		goto R
	}
	aj = s
S:
	bL = m.G1
	if bL == 0 {
		goto T
	}
U:
	t = aj
	goto w
R:
	m.StepsLeft = b - 1
	bJ = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		p = e
		q = s
		r = 0
		goto a
	}
	aj = bJ
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[48])) = aj
	goto U
x:
	ak = 0
	bN = m.G1
	if bN == 2 {
		goto V
	}
	J = e
	al = t
	am = ak
	an = ak
	ao = e
W:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto X
	}
	aI = ak
Y:
	if base.B2i32(bX == 0)|base.B2i32(aI == 0) != 0 {
		goto Z
	}
	aK = J
aa:
	b7 = m.G1
	if b7 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aM = 1
	ch = m.G1
	if ch == aM {
		p = e
		q = t
		r = aM
		goto a
	}
	K = aL
	goto y
V:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	J = bS
	al = bT
	am = bU
	an = bV
	ao = bW
	goto W
ac:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aJ
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ao
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	aL = 0
	goto f
X:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aI = b4
	goto Y
Z:
	aJ = 0
	m.StepsLeft = b - 1
	b5 = Fn8637(m, J, al, am, an, ao, aJ)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ac
	}
	aK = b5
	goto aa
ab:
	aL = aK
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	goto A
B:
	ap = 0
	ck = m.G1
	if ck == 2 {
		goto ad
	}
	L = c
	aO = ap
ae:
	cr = m.G1
	if cr == 2 {
		goto af
	}
	aP = ap
ag:
	cy = m.G1
	if cy == 0 {
		goto ah
	}
	h = aO
	aR = ap
ai:
	cz = m.G1
	if cz == 0 {
		goto aj
	}
ak:
	cB = m.G1
	aS = 0
	if base.B2i32(cB == aS)|base.B2i32(aP == aS) != 0 {
		goto al
	}
	aq = h
am:
	cE = m.G1
	if cE == 0 {
		goto an
	}
ao:
	aT = aq
ap:
	cF = m.G1
	if cF == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cP = m.G1
	if cP == 1 {
		p = K
		q = t
		r = 2
		goto a
	}
	aW = aV
	goto C
ad:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aN)))
	cq = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	L = cp
	aO = cq
	goto ae
ar:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = L
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = h
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	aV = 0
	goto g
af:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aP = cx
	goto ag
ah:
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	h = aQ
	aR = base.B2i32(aQ == 0)
	goto ai
aj:
	if aR != 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	if cA&31 == 5 {
		aT = h
		goto ap
	}
h:
	goto ak
al:
	m.StepsLeft = b - 1
	cC = Fn6094(m, h, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ar
	}
	aq = cC
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(L))) = aq
	goto ao
aq:
	aV = aT
	goto g
D:
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = cR
	goto E
G:
	P = 0
	cT = m.G1
	if cT == 2 {
		goto as
	}
	d = N
	aY = P
	aZ = P
	w = P
at:
	c2 = m.G1
	if c2 == 2 {
		goto au
	}
	k = P
av:
	c9 = m.G1
	if c9 == 0 {
		goto aw
	}
	R = aY
	ar = aZ
ax:
	db = m.G1
	if R != 0 {
		goto ay
	}
	a2 = 1
az:
	as = 0
	dc = m.G1
	if base.B2i32(dc == as)|base.B2i32(k == as) != 0 {
		goto aA
	}
	a3 = as
aB:
	if a3 != 0 {
		goto aC
	}
	f = ar
aD:
	df = m.G1
	if df != 0 {
		goto aE
	}
	S = base.B2i32(f&-3 == 0)
aF:
	dg = m.G1
	if dg == 0 {
		goto aG
	}
	x = S
	at = w
aH:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 1) != 0 {
		goto aI
	}
	y = at
aJ:
	dk = m.G1
	if dk == 0 {
		goto aK
	}
	U = x
	V = f
aL:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(k == 2) != 0 {
		goto aM
	}
	a7 = d
aN:
	i = a7
	l = U
	n = V
	o = y
c:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(k == 3) != 0 {
		goto aO
	}
	W = i
aP:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(k == 4) != 0 {
		goto aQ
	}
	a8 = W
aR:
	dw = m.G1
	if dw == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dG = m.G1
	if dG == 1 {
		p = N
		q = O
		r = 3
		goto a
	}
	au = a9
	goto H
as:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(Q)))
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	d = cY
	aY = cZ
	aZ = c1
	w = c0
	goto at
b:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = D
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(X))) = z
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = C
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	a9 = 0
	goto i
au:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	k = c8
	goto av
aw:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = 127
	a1 = int32(uint32(da)>>22) & a0
	R = base.B2i32(a1 != a0)
	ar = a1
	goto ax
ay:
	a2 = db
	goto az
aA:
	a3 = a2
	goto aB
aC:
	m.StepsLeft = b - 1
	dd = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		z = d
		A = R
		B = ar
		C = w
		D = 0
		goto b
	}
	f = dd
	goto aD
aE:
	S = R
	goto aF
aG:
	if S != 0 {
		i = d
		l = S
		n = f
		o = w
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[49]))
	if T == f {
		i = d
		l = T
		n = f
		o = w
		goto c
	}
	m.StepsLeft = b - 1
	a4 = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	a5 = base.B2i32(a4 == 0)
	if a4 == 0 {
		i = d
		l = T
		n = f
		o = a5
		goto c
	}
	x = T
	at = a5
	goto aH
aI:
	m.StepsLeft = b - 1
	di = Fn7542(m, d)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	dj = m.G1
	if dj == a6 {
		z = d
		A = x
		B = f
		C = at
		D = a6
		goto b
	}
	y = di
	goto aJ
aK:
	if y != 0 {
		i = d
		l = x
		n = f
		o = y
		goto c
	}
	m.StepsLeft = b - 1
	dl = Fn3575(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dm = Fn3575(m, x)
	a = m.M
	b = m.StepsLeft
	U = dm
	V = dl
	goto aL
aM:
	m.StepsLeft = b - 1
	do = Fn7566(m, d, V, U)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		z = d
		A = U
		B = V
		C = y
		D = 2
		goto b
	}
	a7 = do
	goto aN
aO:
	m.StepsLeft = b - 1
	dr = Fn4284(m, i)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		z = i
		A = l
		B = n
		C = o
		D = 3
		goto b
	}
	W = dr
	goto aP
aQ:
	m.StepsLeft = b - 1
	du = Fn7572(m, W)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		z = W
		A = l
		B = n
		C = o
		D = 4
		goto b
	}
	a8 = du
	goto aR
aS:
	a9 = a8
	goto i
I:
	av = c + 148
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	*(*int32)(unsafe.Add(a, uint32(av))) = au
	Y = av
	goto J
K:
	Z = 0
	dJ = m.G1
	if dJ == 2 {
		goto aT
	}
	E = Y
	ba = Z
	bb = Z
aU:
	dR = m.G1
	if dR == 2 {
		goto aV
	}
	F = Z
aW:
	dY = m.G1
	if dY == 0 {
		goto aX
	}
	j = ba
	be = Z
	G = bb
aY:
	d0 = m.G1
	if d0 == 0 {
		goto aZ
	}
a0:
	d2 = m.G1
	bf = 0
	if base.B2i32(d2 == bf)|base.B2i32(F == bf) != 0 {
		goto a1
	}
	ax = j
a2:
	d5 = m.G1
	if d5 == 0 {
		goto a3
	}
a4:
	aa = ax
a5:
	d6 = m.G1
	if d6 != 0 {
		goto a6
	}
	H = G + 12
a7:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(F == 1) != 0 {
		goto a8
	}
	ab = aa
a9:
	ea = m.G1
	if ea == 0 {
		goto ba
	}
	ac = ab
bb:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(F == 2) != 0 {
		goto bc
	}
bd:
	ee = m.G1
	if ee == 0 {
		goto be
	}
	ay = ac
bf:
	ef = m.G1
	if ef == 0 {
		goto bg
	}
	az = ay
bh:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(F == 3) != 0 {
		goto bi
	}
bj:
	ei = m.G1
	if ei == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	es = m.G1
	if es == 1 {
		p = Y
		q = O
		r = 4
		goto a
	}
	aB = bi
	goto L
aT:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 12
	dN = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(aw)))
	dP = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	E = dO
	ba = dP
	bb = dQ
	goto aU
d:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = af
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ad
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = G
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	bi = 0
	goto j
aV:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	F = dX
	goto aW
aX:
	dZ = m.G0
	bc = dZ - 16
	m.G0 = bc
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	j = bd
	be = base.B2i32(bd == 0)
	G = bc
	goto aY
aZ:
	if be != 0 {
		goto k
	}
	if j&3 != 0 {
		goto k
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d1&31 == 5 {
		aa = j
		goto a5
	}
k:
	goto a0
a1:
	m.StepsLeft = b - 1
	d3 = Fn6094(m, j, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		ad = E
		ae = j
		af = 0
		goto d
	}
	ax = d3
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(E))) = ax
	goto a4
a6:
	H = E
	goto a7
a8:
	m.StepsLeft = b - 1
	d8 = Fn7614(m, aa, H)
	a = m.M
	b = m.StepsLeft
	bg = 1
	d9 = m.G1
	if d9 == bg {
		ad = H
		ae = aa
		af = bg
		goto d
	}
	ab = d8
	goto a9
ba:
	if ab != 0 {
		ay = ab
		goto bf
	}
	bh = *(*int32)(unsafe.Add(a, _consts[13]))
	eb = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if eb != 0 {
		az = bh
		goto bh
	}
	ac = bh
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn3993(m, ac, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		ad = H
		ae = ac
		af = 2
		goto d
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.G0 = G + 16
	bi = ay
	goto j
bi:
	m.StepsLeft = b - 1
	Fn3993(m, az, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		ad = H
		ae = az
		af = 3
		goto d
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c
	ag = c + 152
	goto N
O:
	m.StepsLeft = b - 1
	ev = Fn8092(m, 2504, ag, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		p = ag
		q = O
		r = 5
		goto a
	}
	bj = ev
	goto P
Q:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 160
	if ey&61440 == 40960 {
		goto bl
	}
	bk = 0
bm:
	bl = 0
	if bl <= bj {
		goto bn
	}
	bm = bl
bo:
	m.StepsLeft = b
	return bm
bl:
	bk = 6
	goto bm
bn:
	bm = bk
	goto bo
}
func Fn4434(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aA, aB, aC, aD, aE, E, aF, aG, l, Y, aH, aI, aJ, aK, aL int32
	var aM, aN, Z, aO, aP, aa, F, G, aQ, ab, aR, aS, aT, aU, aV, n int32
	var aW, aX, aY, o, ac, H, aZ, e, a0, a1, a2, a3, a4, a5, a6, f int32
	var a7, ad, p, a8, a9, ba, bb, bc, g, bd, be, bf, bg, bh, h, I int32
	var ae, af, q, bi, bj, bk, bl, bm, bn, bo, r, bp, bq, ag, s, i int32
	var br, j, bs, ah, ai, bt, bu, J, bv, t, aj, bw, bx, u, v, by int32
	var bz, ak, bA, al, w, am, an, bB, ao, K, L, bC, bD, x, bE, bF int32
	var bG, ap, aq, bH, N, O, P, Q, bI, bJ, bK, bL, bM, bN, k, bO int32
	var bP, bQ, ar, bR, c, bS, bT, as, at, bU, bV, au, bW, R, bX, y int32
	var bY, bZ, z, b0, b1, b2, av, b3, S, T, b4, b5, b6, aw, ax, b7 int32
	var A, B, C, b8, b9, ca, cb, cc, cd, D, ce, cf, cg, U, ch, ay int32
	var ci, cj, ck, cl, cm, cn, co, V, cp, cq, cr int32
	var cs, az, ct, W, cu, X int64
	d = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	l = l0
	Y = d
	az = 0
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	Z = d
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	F = l
	G = Y
	W = az
j:
	aQ = m.G1
	ab = 0
	if base.B2i32(aQ == ab)|base.B2i32(Z == ab) != 0 {
		goto k
	}
	ay = F
l:
	ci = m.G1
	if ci == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	cs = *(*int64)(unsafe.Add(a, uint32(E)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(E)+12))
	l = aF
	Y = aG
	az = cs
	goto f
n:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(V))) = F
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = G
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	m.StepsLeft = b
	return 0
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	Z = aN
	goto h
i:
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = l + 8
	ct = *(*int64)(unsafe.Add(a, uint32(aa)))
	F = aa
	G = aP
	W = ct
	goto j
k:
	aR = m.G1
	if aR == 2 {
		goto o
	}
	o = G
	ac = d
	H = d
	X = W
p:
	aZ = m.G1
	if aZ != 0 {
		goto q
	}
	e = -1
r:
	a0 = m.G1
	if a0 == 2 {
		goto s
	}
	f = d
t:
	a7 = m.G1
	ad = 0
	if base.B2i32(a7 == ad)|base.B2i32(f == ad) != 0 {
		goto u
	}
	c = o
v:
	bS = m.G1
	bT = m.G1
	if bT != 0 {
		goto w
	}
	as = base.B2i32(c < 0)
x:
	if as != 0 {
		goto y
	}
	at = 1
z:
	if at != 0 {
		goto A
	}
	ax = e
B:
	b7 = m.G1
	if b7 == 0 {
		U = ax
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ch = m.G1
	if ch == 1 {
		goto n
	}
	ay = U
	goto l
o:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 20
	aV = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cu = *(*int64)(unsafe.Add(a, uint32(n)+4))
	o = aW
	ac = aX
	H = aY
	X = cu
	goto p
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
	*(*int32)(unsafe.Add(a, uint32(D))) = A
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = H
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	U = 0
	goto b
q:
	e = ac
	goto r
s:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	f = a6
	goto t
u:
	p = 0
	a8 = m.G1
	if a8 == 2 {
		goto C
	}
	h = o
	I = 268435456
	ae = p
	af = p
	q = p
D:
	bi = m.G1
	if bi == 2 {
		goto E
	}
	r = p
F:
	bp = m.G1
	if bp == 0 {
		goto G
	}
	s = ae
	i = af
H:
	br = m.G1
	if br == 0 {
		goto I
	}
	j = s
J:
	bs = m.G1
	ah = 0
	if base.B2i32(bs == ah)|base.B2i32(r == ah) != 0 {
		goto K
	}
	J = h
L:
	bv = m.G1
	if bv == 0 {
		w = J
		am = j
		an = q
		goto M
	}
	t = J
	aj = j
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	u = aj
	v = q
P:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(r == 1) != 0 {
		goto Q
	}
	al = t
R:
	w = al
	am = u
	an = v
M:
	bB = m.G1
	if bB == 0 {
		goto S
	}
	K = am
	L = an
T:
	bC = m.G1
	if bC == 0 {
		goto U
	}
	x = K
V:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(r == 2) != 0 {
		goto W
	}
	ap = x
X:
	aq = ap
Y:
	bH = m.G1
	if bH == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bR = m.G1
	if bR == 1 {
		A = o
		B = e
		C = 0
		goto a
	}
	c = ar
	goto v
C:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = bd
	I = bh
	ae = be
	af = bf
	q = bg
	goto D
c:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Q
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = P
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	ar = 0
	goto d
E:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	r = bo
	goto F
G:
	bq = m.G0
	ag = bq - 16
	m.G0 = ag
	s = 0
	i = ag
	goto H
I:
	if s != 0 {
		t = h
		aj = s
		goto N
	}
	j = i + 12
	goto J
K:
	ai = 1
	m.StepsLeft = b - 1
	bt = Fn9729(m, h, j, 18890516, 18890520, ai)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == ai {
		N = h
		O = j
		P = q
		Q = 0
		goto c
	}
	J = bt
	goto L
O:
	bx = *(*int32)(unsafe.Add(a, _consts[50]))
	u = i + 12
	v = bx
	goto P
Q:
	m.StepsLeft = b - 1
	bz = Fn9748(m, t, u, 18890516, v)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bA = m.G1
	if bA == ak {
		N = t
		O = u
		P = v
		Q = ak
		goto c
	}
	al = bz
	goto R
S:
	ao = -1
	K = ao
	L = base.B2i32(w != ao)
	goto T
U:
	if L != 0 {
		bD = *(*int32)(unsafe.Add(a, _consts[51]))
		x = bD
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 44
	aq = K
	goto Y
W:
	m.StepsLeft = b - 1
	bF = Fn9719(m, w, x, I)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		N = w
		O = x
		P = L
		Q = 2
		goto c
	}
	ap = bF
	goto X
Z:
	m.G0 = i + 16
	ar = aq
	goto d
w:
	as = H
	goto x
y:
	at = bS
	goto z
A:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 1) != 0 {
		goto aa
	}
	R = e
ab:
	bX = m.G1
	if bX != 0 {
		goto ac
	}
	y = base.B2i32(R == 0)
ad:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
	z = y
af:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 2) != 0 {
		goto ag
	}
	av = c
ah:
	b3 = m.G1
	if b3 == 0 {
		goto ai
	}
	S = av
	T = z
aj:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 3) != 0 {
		goto ak
	}
	aw = T
al:
	ax = aw
	goto B
aa:
	m.StepsLeft = b - 1
	bV = Fn9700(m, c, X)
	a = m.M
	b = m.StepsLeft
	au = 1
	bW = m.G1
	if bW == au {
		A = c
		B = e
		C = au
		goto a
	}
	R = bV
	goto ab
ac:
	y = R
	goto ad
ae:
	if y != 0 {
		S = c
		T = y
		goto aj
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[52]))
	z = bZ
	goto af
ag:
	m.StepsLeft = b - 1
	b1 = Fn9709(m, c)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		A = c
		B = z
		C = 2
		goto a
	}
	av = b1
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[52])) = z
	U = -1
	goto b
ak:
	m.StepsLeft = b - 1
	b5 = Fn9709(m, S)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		A = S
		B = T
		C = 3
		goto a
	}
	aw = b5
	goto al
m:
	m.StepsLeft = b
	return ay
}
func Fn4439(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, bf, bg, bh, bi, bj, s, bk, bl, bm, bn, bo, k, l, t, az int32
	var aA, bp, bq, br, bs, bt, bu, bv, n, bw, bx, aB, aC, g, u, by int32
	var aD, h, aE, aF, d, bz, aG, e, af, bA, bB, Q, bC, bD, v, bE int32
	var aH, bF, aI, bG, bH, ag, bI, w, bJ, ah, bK, bL, bM, bN, bO, x int32
	var bP, bQ, bR, bS, bT, R, ai, aj, ak, al, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, aJ, aK, b2, b3, aL, b4, b5, b6, b7, b8, b9, ca, y, cb int32
	var cc, cd, aM, aN, ce, am, cf, S, cg, an, ch, ci, cj, ck, cl, aO int32
	var cm, cn, T, aP, co, cp, cq, cr, cs, ct, cu, aQ, cv, aR, i, aS int32
	var cw, cx, cy, aT, cz, cA, ao, cB, aU, cC, cD, cE, cF, cG, cH, cI int32
	var aV, cJ, cK, cL, aW, cM, aX, cN, cO, aY, U, ap, cP, V, cQ, cR int32
	var cS, cT, cU, W, cV, cW, cX, cY, c, aZ, a0, z, cZ, c0, c1, c2 int32
	var c3, c4, c5, o, c6, c7, a1, a2, X, aq, c8, a3, ar, c9, a4, da int32
	var db, f, dc, Y, dd, Z, a5, a6, A, as, de, df, a7, dg, B, dh int32
	var di, dj, aa, ab, dk, dl, dm, a8, j, p, q, r, dn, do, dp, ac int32
	var dq, dr, ds, a9, dt, C, D, E, F, G, du, dv, dw, dx, dy, dz int32
	var ad, dA, dB, dC, ba, dD, at, dE, bb, au, av, dF, bc, aw, bd, be int32
	var dG, ax, ae, ay, H, dH, dI, dJ, I, J, K, L, N, dK, dL, dM int32
	var dN, dO, dP, O, dQ, dR, dS int32
	P = 0
	bf = m.G1
	if bf == 2 {
		goto j
	}
	k = l0
	l = l1
	t = l2
	az = P
	aA = P
k:
	bp = m.G1
	if bp == 2 {
		goto l
	}
	n = P
m:
	bw = m.G1
	if bw == 0 {
		goto n
	}
	aC = P
	g = az
	u = aA
o:
	by = m.G1
	if by == 0 {
		goto p
	}
	aD = u
q:
	h = k
	aE = l
	aF = t
	d = aD
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = m.G1
	if bz == 0 {
		goto s
	}
	e = aE
	af = aF
t:
	bA = m.G1
	if bA == 0 {
		goto u
	}
	v = af
v:
	bE = m.G1
	if v != 0 {
		goto w
	}
	aH = 1
x:
	if aH != 0 {
		goto y
	}
	w = v
z:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(n == 1) != 0 {
		goto A
	}
	am = e
B:
	cf = m.G1
	if cf == 0 {
		goto C
	}
	S = am
D:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(n == 2) != 0 {
		goto E
	}
	aX = S
F:
	cN = m.G1
	if cN == 0 {
		goto G
	}
	aY = aX
H:
	U = aY
	ap = w
I:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(n == 3) != 0 {
		goto J
	}
	at = U
K:
	dE = m.G1
	if dE == 0 {
		goto L
	}
	bb = ap
M:
	au = at
	av = bb
N:
	dF = m.G1
	if dF == 0 {
		goto O
	}
	bd = h
	be = d
P:
	dG = m.G1
	if dG == 0 {
		goto Q
	}
	ax = bd
	ae = au
	ay = av
	H = be
d:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(n == 4) != 0 {
		goto R
	}
S:
	dJ = m.G1
	if dJ == 0 {
		goto T
	}
	m.StepsLeft = b
	return
j:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 20
	bj = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+16))
	k = bk
	l = bl
	t = bm
	az = bo
	aA = bn
	goto k
a:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = N
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(O))) = I
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = g
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 20
	m.StepsLeft = b
	return
l:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	n = bv
	goto m
n:
	bx = m.G0
	aB = bx - 16
	m.G0 = aB
	aC = base.B2i32(l <= k)
	g = aB
	u = k + 1
	goto o
p:
	if aC != 0 {
		ax = k
		ae = l
		ay = t
		H = u
		goto d
	}
	if uint32(u) < uint32(l) {
		ax = k
		ae = l
		ay = t
		H = u
		goto d
	}
	aD = t + 4
	goto q
s:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	e = aG
	af = base.B2i32(aG == 0)
	goto t
u:
	if af != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = bB & 31
	if Q == 11 {
		au = e
		av = Q
		goto N
	}
	bC = base.B2i32(Q == 5)
	if Q == 5 {
		U = e
		ap = bC
		goto I
	}
e:
	bD = *(*int32)(unsafe.Add(a, _consts[48]))
	v = bD
	goto v
w:
	aH = bE
	goto x
y:
	bF = m.G1
	aI = 0
	if base.B2i32(bF == aI)|base.B2i32(n == aI) != 0 {
		goto U
	}
	ag = v
V:
	bI = m.G1
	if bI == 0 {
		goto W
	}
X:
	w = ag
	goto z
U:
	m.StepsLeft = b - 1
	bG = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		I = h
		J = e
		K = v
		L = d
		N = 0
		goto a
	}
	ag = bG
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[48])) = ag
	goto X
A:
	ah = 0
	bK = m.G1
	if bK == 2 {
		goto Y
	}
	R = e
	ai = w
	aj = ah
	ak = ah
	al = e
Z:
	bU = m.G1
	bV = m.G1
	if bV == 2 {
		goto aa
	}
	aJ = ah
ab:
	if base.B2i32(bU == 0)|base.B2i32(aJ == 0) != 0 {
		goto ac
	}
	aL = R
ad:
	b4 = m.G1
	if b4 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = 1
	ce = m.G1
	if ce == aN {
		I = h
		J = e
		K = w
		L = d
		N = aN
		goto a
	}
	am = aM
	goto B
Y:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 20
	bO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(x)+16))
	R = bP
	ai = bQ
	aj = bR
	ak = bS
	al = bT
	goto Z
af:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aK
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(y))) = R
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = al
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	aM = 0
	goto f
aa:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aJ = b1
	goto ab
ac:
	aK = 0
	m.StepsLeft = b - 1
	b2 = Fn8637(m, R, ai, aj, ak, al, aK)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto af
	}
	aL = b2
	goto ad
ae:
	aM = aL
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	S = g + 12
	goto D
E:
	an = 0
	ch = m.G1
	if ch == 2 {
		goto ag
	}
	T = S
	aP = an
ah:
	co = m.G1
	if co == 2 {
		goto ai
	}
	aQ = an
aj:
	cv = m.G1
	if cv == 0 {
		goto ak
	}
	i = aP
	aS = an
al:
	cw = m.G1
	if cw == 0 {
		goto am
	}
an:
	cy = m.G1
	aT = 0
	if base.B2i32(cy == aT)|base.B2i32(aQ == aT) != 0 {
		goto ao
	}
	ao = i
ap:
	cB = m.G1
	if cB == 0 {
		goto aq
	}
ar:
	aU = ao
as:
	cC = m.G1
	if cC == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cM = m.G1
	if cM == 1 {
		I = h
		J = S
		K = w
		L = d
		N = 2
		goto a
	}
	aX = aW
	goto F
ag:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 8
	cl = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aO)))
	cn = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	T = cm
	aP = cn
	goto ah
au:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = T
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = i
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	aW = 0
	goto g
ai:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aQ = cu
	goto aj
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	i = aR
	aS = base.B2i32(aR == 0)
	goto al
am:
	if aS != 0 {
		goto h
	}
	if i&3 != 0 {
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	if cx&31 == 5 {
		aU = i
		goto as
	}
h:
	goto an
ao:
	m.StepsLeft = b - 1
	cz = Fn6094(m, i, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto au
	}
	ao = cz
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(T))) = ao
	goto ar
at:
	aW = aU
	goto g
G:
	cO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = cO
	goto H
J:
	V = 0
	cQ = m.G1
	if cQ == 2 {
		goto av
	}
	c = U
	aZ = V
	a0 = V
	z = V
aw:
	cZ = m.G1
	if cZ == 2 {
		goto ax
	}
	o = V
ay:
	c6 = m.G1
	if c6 == 0 {
		goto az
	}
	X = aZ
	aq = a0
aA:
	c8 = m.G1
	if X != 0 {
		goto aB
	}
	a3 = 1
aC:
	ar = 0
	c9 = m.G1
	if base.B2i32(c9 == ar)|base.B2i32(o == ar) != 0 {
		goto aD
	}
	a4 = ar
aE:
	if a4 != 0 {
		goto aF
	}
	f = aq
aG:
	dc = m.G1
	if dc != 0 {
		goto aH
	}
	Y = base.B2i32(f&-3 == 0)
aI:
	dd = m.G1
	if dd == 0 {
		goto aJ
	}
	A = Y
	as = z
aK:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(o == 1) != 0 {
		goto aL
	}
	B = as
aM:
	dh = m.G1
	if dh == 0 {
		goto aN
	}
	aa = A
	ab = f
aO:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(o == 2) != 0 {
		goto aP
	}
	a8 = c
aQ:
	j = a8
	p = aa
	q = ab
	r = B
c:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(o == 3) != 0 {
		goto aR
	}
	ac = j
aS:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(o == 4) != 0 {
		goto aT
	}
	a9 = ac
aU:
	dt = m.G1
	if dt == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dD = m.G1
	if dD == 1 {
		I = h
		J = U
		K = ap
		L = d
		N = 3
		goto a
	}
	at = ba
	goto K
av:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(W)))
	cW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(W)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(W)+8))
	c = cV
	aZ = cW
	a0 = cY
	z = cX
	goto aw
b:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = G
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = C
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = F
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 16
	ba = 0
	goto i
ax:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	o = c5
	goto ay
az:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = 127
	a2 = int32(uint32(c7)>>22) & a1
	X = base.B2i32(a2 != a1)
	aq = a2
	goto aA
aB:
	a3 = c8
	goto aC
aD:
	a4 = a3
	goto aE
aF:
	m.StepsLeft = b - 1
	da = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		C = c
		D = X
		E = aq
		F = z
		G = 0
		goto b
	}
	f = da
	goto aG
aH:
	Y = X
	goto aI
aJ:
	if Y != 0 {
		j = c
		p = Y
		q = f
		r = z
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[49]))
	if Z == f {
		j = c
		p = Z
		q = f
		r = z
		goto c
	}
	m.StepsLeft = b - 1
	a5 = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	a6 = base.B2i32(a5 == 0)
	if a5 == 0 {
		j = c
		p = Z
		q = f
		r = a6
		goto c
	}
	A = Z
	as = a6
	goto aK
aL:
	m.StepsLeft = b - 1
	df = Fn7542(m, c)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dg = m.G1
	if dg == a7 {
		C = c
		D = A
		E = f
		F = as
		G = a7
		goto b
	}
	B = df
	goto aM
aN:
	if B != 0 {
		j = c
		p = A
		q = f
		r = B
		goto c
	}
	m.StepsLeft = b - 1
	di = Fn3575(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dj = Fn3575(m, A)
	a = m.M
	b = m.StepsLeft
	aa = dj
	ab = di
	goto aO
aP:
	m.StepsLeft = b - 1
	dl = Fn7566(m, c, ab, aa)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		C = c
		D = aa
		E = ab
		F = B
		G = 2
		goto b
	}
	a8 = dl
	goto aQ
aR:
	m.StepsLeft = b - 1
	do = Fn4284(m, j)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		C = j
		D = p
		E = q
		F = r
		G = 3
		goto b
	}
	ac = do
	goto aS
aT:
	m.StepsLeft = b - 1
	dr = Fn7572(m, ac)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		C = ac
		D = p
		E = q
		F = r
		G = 4
		goto b
	}
	a9 = dr
	goto aU
aV:
	ba = a9
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	bb = d
	goto M
O:
	bc = d + 4
	aw = h - 1
	if aw != 0 {
		h = aw
		aE = au
		aF = av
		d = bc
		goto r
	}
	bd = aw
	be = bc
	goto P
Q:
	m.G0 = g + 16
	m.StepsLeft = b
	return
R:
	m.StepsLeft = b - 1
	Fn8601(m, ae, H, H)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		I = ax
		J = ae
		K = ay
		L = H
		N = 4
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4520(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, an, f, D, E int32
	var F, G, H, ao, ap, aq, ar, as, at, au, p, av, aw, I, J, q int32
	var r, k, ax, s, K, t, L, N, ay, i, O, az, l, u, aA, aB int32
	var P, aC, aD, aE, aF, Q, aG, R, aH, v, S, w, aI, c, g, x int32
	var n, aJ, y, T, U, aK, aL, aM, aN, V, z, A, aO, W, aP, aQ int32
	var o, j, aR, aS, aT, B, C, aU, X, aV, aW, aX, Y, Z, aa, ab int32
	var ac, aY, aZ, a0, a1, a2, a3, h, a4, a5, a6 int32
	d = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	f = l0
	D = d
	E = d
	F = d
	G = d
	H = d
f:
	ao = m.G1
	if ao == 2 {
		goto g
	}
	p = d
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	q = D
	r = E
	k = F
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	c = q
	g = r
	x = G
	n = H
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	z = x
	A = n
n:
	aO = m.G1
	W = 0
	if base.B2i32(aO == W)|base.B2i32(p == W) != 0 {
		goto o
	}
p:
	aQ = m.G1
	if aQ == 0 {
		goto a
	}
	o = z
	j = A
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	B = f
	C = g
s:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
u:
	aW = m.G1
	if aW == 0 {
		goto v
	}
a:
	aX = m.G1
	if aX == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f = ai
	D = aj
	E = ak
	F = an
	G = al
	H = am
	goto f
b:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ac
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 24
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
	p = au
	goto h
i:
	aw = m.G0
	I = aw - 16
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	q = J
	r = base.B2i32(J == 0)
	k = I
	goto j
k:
	if r != 0 {
		goto a
	}
	if q&3 != 0 {
		goto a
	}
	s = 0
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	if K == s {
		goto y
	}
	i = K
z:
	O = i + 156
	if i != 0 {
		goto A
	}
B:
	l = i
	u = O
c:
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if aA == 1 {
		goto C
	}
D:
	if l == 0 {
		goto E
	}
	Q = l + 328
F:
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aG
G:
	v = u
	S = R
H:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w == 0 {
		goto a
	}
	if w&3 != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	c = w
	g = S
	x = v
	n = aI
	goto l
I:
	aH = *(*int32)(unsafe.Add(a, uint32(i+328)))
	v = O
	S = aH
	goto H
y:
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	L = 156
	if t == 0 {
		l = s
		u = L
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(t+28)))
	if N == 0 {
		l = s
		u = L
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(N+12)))
	i = ay
	goto z
A:
	az = *(*int32)(unsafe.Add(a, _consts[9]))
	if az == 0 {
		goto I
	}
	goto B
C:
	aB = *(*int32)(unsafe.Add(a, _consts[7]))
	P = aB + 616
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if aC != 0 {
		Q = P
		goto F
	}
	goto D
E:
	aD = *(*int32)(unsafe.Add(a, _consts[7]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+32)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+328)))
	R = aF
	goto G
m:
	if n != 0 {
		o = x
		j = n
		goto q
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(g+16))))
	T = 0
	U = base.B2i32(y&1024 == T)
	if U != T {
		z = y
		A = U
		goto n
	}
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if aK == 0 {
		goto d
	}
	if y&128 != 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+36)))
	if aM != g {
		goto a
	}
d:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN&31 != 30 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if c == V {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	goto a
o:
	m.StepsLeft = b - 1
	Fn4512(m, g, c)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		Y = f
		Z = g
		aa = z
		ab = A
		ac = 0
		goto b
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	aT = *(*int32)(unsafe.Add(a, uint32(j+4)))
	B = aT
	C = aS
	goto s
t:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, c, C)
	a = m.M
	b = m.StepsLeft
	X = 1
	aV = m.G1
	if aV == X {
		Y = B
		Z = C
		aa = o
		ab = j
		ac = X
		goto b
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	goto a
w:
	m.G0 = k + 16
	goto x
}
func Fn4669(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, U, V, W, X, Y, e, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, c, v, w, x, y, z, A, B, C, D, aj, ak, al, am, an int32
	var ao, ap, E, aq, i, j, k, l, o, p, q, F, G, ar, as, r int32
	var at, g, H, I, J, au, av, aw, ax, K, ay, L, h, N, az, O int32
	var s, n, aA, P, aB, aC, aD, Q, aE, t, u, R, S, aF, aG, T int32
	var aH, aI, aJ, aK, aL, aM, f, aN, aO, aP int32
	d = 0
	U = m.G1
	if U == 2 {
		goto a
	}
	c = l0
	v = d
	w = d
	x = d
	y = d
	z = d
	A = d
	B = d
	C = d
	D = d
b:
	aj = m.G1
	if aj == 2 {
		goto c
	}
	E = d
d:
	aq = m.G1
	if aq == 0 {
		goto e
	}
	i = x
	j = y
	k = z
	l = A
	o = B
	p = C
	q = D
f:
	F = v
	G = w
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = m.G1
	if ar == 0 {
		goto h
	}
	r = F
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	s = r
	n = G
k:
	aA = m.G1
	P = 0
	if base.B2i32(aA == P)|base.B2i32(E == P) != 0 {
		goto l
	}
m:
	aC = m.G1
	if aC == 0 {
		F = s
		G = n
		goto g
	}
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
a:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 40
	Y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+24))
	af = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = Z
	v = ai
	w = aa
	x = ab
	y = ac
	z = ad
	A = ae
	B = ah
	C = af
	D = ag
	goto b
q:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = o
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 40
	m.StepsLeft = b
	return
c:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	E = ap
	goto d
e:
	i = c + 488
	j = c + 480
	k = c + 484
	l = c + 496
	o = c + 780
	p = c + 776
	q = c + 492
	goto f
h:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	r = as
	goto i
j:
	g = r
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if H == 1 {
		goto s
	}
	K = H - 1
	ay = *(*int32)(unsafe.Add(a, uint32(K<<2+g)))
	L = g
	h = ay
	N = K
t:
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if h == 10 {
		g = L
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	O = int32(uint32(az)>>5) & 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(O)
	s = O
	n = h
	goto k
s:
	I = g + 2000
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(I))) = au
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aw + 1
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	L = J
	h = av
	N = ax
	goto t
l:
	m.StepsLeft = b - 1
	Fn4593(m, n)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto q
	}
	goto m
o:
	Q = c + 500
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	t = c + 496
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(int32(uint32(u)>>1)) < uint32(aE) {
		goto u
	}
	T = u
v:
	*(*int32)(unsafe.Add(a, uint32(Q))) = T
	goto p
u:
	*(*int32)(unsafe.Add(a, uint32(t))) = u - 1
	R = c + 484
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	aF = *(*int32)(unsafe.Add(a, uint32(S+2000)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aF
	m.StepsLeft = b - 1
	Fn9849(m, S)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	T = aG
	goto v
}
func Fn4764(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aB, aC, aD, aE, aF, w, aG, aH, aI, i, x, y, aJ, aK, aL int32
	var aM, aN, aO, aP, z, aQ, Z, aR, aS, aT, aU, aV, j, aW, aX, aY int32
	var aZ, e, aa, A, B, a0, a1, a2, a3, a4, a5, a6, d, a7, a8, k int32
	var a9, ab, ba, bb, c, bc, bd, be, bf, bg, bh, C, bi, bj, bk, l int32
	var D, n, bl, bm, bn, bo, bp, bq, br, E, bs, ac, bt, bu, bv, ad int32
	var bw, bx, ae, by, bz, bA, bB, bC, bD, F, bE, bF, bG, af, ag, bH int32
	var G, bI, ah, bJ, bK, bL, bM, bN, H, bO, bP, bQ, o, I, p, bR int32
	var bS, bT, bU, bV, bW, bX, J, bY, ai, bZ, b0, b1, aj, b2, b3, ak int32
	var b4, b5, b6, b7, b8, b9, K, ca, cb, cc, al, cd, am, ce, cf, q int32
	var cg, ch, ci, cj, ck, cl, L, cm, cn, co, r, N, s, cp, cq, cr int32
	var cs, ct, cu, cv, O, cw, an, cx, cy, cz, ao, cA, cB, ap, cC, cD int32
	var cE, cF, cG, cH, P, cI, cJ, cK, aq, cL, ar, cM, cN, Q, cO, cP int32
	var cQ, cR, cS, cT, R, cU, cV, cW, t, S, T, cX, cY, cZ, c0, c1 int32
	var c2, c3, U, c4, as, c5, c6, c7, at, c8, c9, au, da, db, dc, dd int32
	var de, df, V, dg, dh, di, dj, dk, f, g, h, dl, dm, dn, do, dp int32
	var dq, u, dr, ds, dt, av, du, W, dv, dw, dx, dy, dz, dA, dB, dC int32
	var X, dD, dE, dF, dG, dH, dI, dJ, dK, aw, dL, dM, dN, dO, dP, dQ int32
	var dR, ax, dS, dT, dU, dV, dW, ay, dX, dY, az, aA, dZ, d0, d1, d2 int32
	var d3, d4, Y, d5, d6, d7 int32
	_, _, _, _ = bv, b1, cz, c7
	v = 0
	aB = m.G1
	if aB == 2 {
		goto l
	}
	i = l0
	x = l1
	y = l2
m:
	aJ = m.G1
	if aJ == 2 {
		goto n
	}
	z = v
o:
	aQ = m.G1
	Z = 0
	if base.B2i32(aQ == Z)|base.B2i32(z == Z) != 0 {
		goto p
	}
	W = i
q:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(z == 1) != 0 {
		goto r
	}
s:
	dY = m.G1
	if dY == 0 {
		goto t
	}
	m.StepsLeft = b
	return
l:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 12
	aF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = aG
	x = aH
	y = aI
	goto m
b:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = aA
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = az
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = y
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 12
	m.StepsLeft = b
	return
n:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	z = aP
	goto o
p:
	aR = m.G1
	if aR == 2 {
		goto u
	}
	e = i
	aa = v
	A = y
	B = x
v:
	a0 = m.G1
	if a0 == 2 {
		goto w
	}
	d = v
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	k = aa
z:
	a9 = m.G1
	ab = 0
	if base.B2i32(a9 == ab)|base.B2i32(d == ab) != 0 {
		goto A
	}
	c = k
B:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 1) != 0 {
		goto C
	}
	G = e
D:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 2) != 0 {
		goto E
	}
	am = G
F:
	ce = m.G1
	if ce == 0 {
		goto G
	}
	q = am
H:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
	ar = q
J:
	cM = m.G1
	if cM == 0 {
		goto K
	}
	Q = ar
L:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(d == 4) != 0 {
		goto M
	}
N:
	dk = m.G1
	if dk == 0 {
		av = c
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	du = m.G1
	if du == 1 {
		az = i
		aA = 0
		goto b
	}
	W = av
	goto q
u:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = aW
	aa = aX
	A = aZ
	B = aY
	goto v
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = h
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 16
	av = 0
	goto c
w:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	d = a6
	goto x
y:
	a8 = *(*int32)(unsafe.Add(a, _consts[55]))
	k = a8
	goto z
A:
	m.StepsLeft = b - 1
	ba = Fn6068(m, k)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		f = e
		g = k
		h = 0
		goto a
	}
	c = ba
	goto B
C:
	bd = m.G1
	if bd == 2 {
		goto O
	}
	l = c
	D = 3601
	n = e
P:
	bl = m.G1
	if bl == 2 {
		goto Q
	}
	E = 0
R:
	bs = m.G1
	ac = 0
	if base.B2i32(bs == ac)|base.B2i32(E == ac) != 0 {
		goto S
	}
T:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(E == 1) != 0 {
		goto U
	}
V:
	bx = m.G1
	if bx == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bH = m.G1
	if bH == ag {
		f = e
		g = c
		h = ag
		goto a
	}
	G = af
	goto D
O:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 12
	bh = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	bj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(C)+8))
	l = bi
	D = bj
	n = bk
	goto P
e:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ae
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(F))) = l
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = n
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	af = 0
	goto d
Q:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	E = br
	goto R
S:
	m.StepsLeft = b - 1
	Fn8498(m, l)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		ae = 0
		goto e
	}
	goto T
U:
	m.StepsLeft = b - 1
	bv = Fn8501(m, l, D, n)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bw = m.G1
	if bw == ad {
		ae = ad
		goto e
	}
	goto V
W:
	af = n
	goto d
E:
	ah = 2
	bJ = m.G1
	if bJ == ah {
		goto X
	}
	o = c
	I = 3537
	p = ah
Y:
	bR = m.G1
	if bR == 2 {
		goto Z
	}
	J = 0
aa:
	bY = m.G1
	ai = 0
	if base.B2i32(bY == ai)|base.B2i32(J == ai) != 0 {
		goto ab
	}
ac:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(J == 1) != 0 {
		goto ad
	}
ae:
	b3 = m.G1
	if b3 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cd = m.G1
	if cd == 1 {
		f = G
		g = c
		h = 2
		goto a
	}
	am = al
	goto F
X:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 12
	bN = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	bP = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	o = bO
	I = bP
	p = bQ
	goto Y
g:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ak
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(K))) = o
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = p
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	al = 0
	goto f
Z:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	J = bX
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn8498(m, o)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		ak = 0
		goto g
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	b1 = Fn8501(m, o, I, p)
	a = m.M
	b = m.StepsLeft
	aj = 1
	b2 = m.G1
	if b2 == aj {
		ak = aj
		goto g
	}
	goto ae
af:
	al = p
	goto f
G:
	cf = *(*int32)(unsafe.Add(a, _consts[56]))
	q = cf
	goto H
I:
	ch = m.G1
	if ch == 2 {
		goto ag
	}
	r = c
	N = q
	s = A
ah:
	cp = m.G1
	if cp == 2 {
		goto ai
	}
	O = 0
aj:
	cw = m.G1
	an = 0
	if base.B2i32(cw == an)|base.B2i32(O == an) != 0 {
		goto ak
	}
al:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(O == 1) != 0 {
		goto am
	}
an:
	cB = m.G1
	if cB == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cL = m.G1
	if cL == 1 {
		f = q
		g = c
		h = 3
		goto a
	}
	ar = aq
	goto J
ag:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 12
	cl = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(L)))
	cn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	co = *(*int32)(unsafe.Add(a, uint32(L)+8))
	r = cm
	N = cn
	s = co
	goto ah
i:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = ap
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(P))) = r
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = s
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 12
	aq = 0
	goto h
ai:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	O = cv
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn8498(m, r)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		ap = 0
		goto i
	}
	goto al
am:
	m.StepsLeft = b - 1
	cz = Fn8501(m, r, N, s)
	a = m.M
	b = m.StepsLeft
	ao = 1
	cA = m.G1
	if cA == ao {
		ap = ao
		goto i
	}
	goto an
ao:
	aq = s
	goto h
K:
	cN = *(*int32)(unsafe.Add(a, _consts[57]))
	Q = cN
	goto L
M:
	cP = m.G1
	if cP == 2 {
		goto ap
	}
	t = c
	S = Q
	T = B
aq:
	cX = m.G1
	if cX == 2 {
		goto ar
	}
	U = 0
as:
	c4 = m.G1
	as = 0
	if base.B2i32(c4 == as)|base.B2i32(U == as) != 0 {
		goto at
	}
au:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(U == 1) != 0 {
		goto av
	}
aw:
	c9 = m.G1
	if c9 == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dj = m.G1
	if dj == 1 {
		f = Q
		g = c
		h = 4
		goto a
	}
	goto N
ap:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 12
	cT = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(R)))
	cV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(R)+8))
	t = cU
	S = cV
	T = cW
	goto aq
k:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = au
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(V))) = t
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = T
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 12
	goto j
ar:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	U = c3
	goto as
at:
	m.StepsLeft = b - 1
	Fn8498(m, t)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		au = 0
		goto k
	}
	goto au
av:
	m.StepsLeft = b - 1
	c7 = Fn8501(m, t, S, T)
	a = m.M
	b = m.StepsLeft
	at = 1
	c8 = m.G1
	if c8 == at {
		au = at
		goto k
	}
	goto aw
r:
	dw = m.G1
	if dw == 2 {
		goto ax
	}
	X = W
ay:
	dD = m.G1
	dE = m.G1
	if dE == 2 {
		goto az
	}
	aw = 0
aA:
	if base.B2i32(dD == 0)|base.B2i32(aw == 0) != 0 {
		goto aB
	}
aC:
	dM = m.G1
	if dM == 0 {
		goto aD
	}
aE:
	ay = 1
	dX = m.G1
	if dX == ay {
		az = W
		aA = ay
		goto b
	}
	goto s
ax:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	X = dC
	goto ay
aF:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + ax
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = X
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + ax
	goto aE
az:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aw = dK
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4134(m, X, 6, 10)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		goto aF
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4999(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, au, av, aw, ax, ay, h, az, aA, aB, aC, aD, aE, H, d, Z int32
	var aa, e, f, aF, aG, aH, aI, aJ, aK, aL, k, aM, l, n, aN, aO int32
	var g, aP, ab, I, aQ, aR, aS, aT, aU, o, aV, aW, aX, aY, aZ, J int32
	var K, t, ac, ad, a0, a1, a2, a3, a4, a5, a6, ae, a7, a8, L, af int32
	var a9, ba, bb, N, O, bc, ag, bd, be, ah, bf, bg, bh, bi, bj, bk int32
	var bl, p, bm, bn, bo, ai, bp, c, bq, br, aj, ak, P, u, v, bs int32
	var w, Q, R, bt, al, bu, bv, am, bw, an, bx, S, T, U, V, W int32
	var by, bz, q, bA, ao, bB, bC, bD, X, bE, r, bF, bG, ap, aq, ar int32
	var Y, as, at, bH, x, y, s, z, A, bI, bJ, bK, B, C, D, E int32
	var F, G, bL, bM, bN, bO, bP, bQ, i, bR, bS, bT int32
	j = 0
	au = m.G1
	if au == 2 {
		goto d
	}
	H = l0
	d = l1
	Z = j
	aa = j
	e = j
	f = j
e:
	aF = m.G1
	if aF == 2 {
		goto f
	}
	k = j
g:
	aM = m.G1
	if aM == 0 {
		goto h
	}
	l = Z
	n = aa
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	g = l
k:
	aP = m.G1
	ab = 0
	if base.B2i32(aP == ab)|base.B2i32(k == ab) != 0 {
		goto l
	}
	c = n
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	P = g
	u = e
	v = f
o:
	bs = m.G1
	if bs == 0 {
		goto p
	}
	R = P
q:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
	am = R
u:
	bw = m.G1
	if bw == 0 {
		goto v
	}
	T = am
	U = c
	V = u
	W = v
w:
	by = m.G1
	if by == 0 {
		goto x
	}
	q = d
y:
	bA = m.G1
	if q != 0 {
		goto z
	}
	ao = 1
A:
	if ao != 0 {
		goto B
	}
	r = q
C:
	bF = m.G1
	if bF == 0 {
		goto D
	}
	ap = U
E:
	aq = r
	ar = T
	Y = ap
	as = V
	at = W
F:
	bH = m.G1
	if bH == 0 {
		goto G
	}
	x = aq
	y = ar
	s = Y
	z = as
	A = at
b:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
I:
	bK = m.G1
	if bK == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = az
	d = aE
	Z = aA
	aa = aB
	e = aC
	f = aD
	goto e
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = G
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = F
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 24
	m.StepsLeft = b
	return 0
f:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	k = aL
	goto g
h:
	l = d + 1
	n = 2
	goto i
j:
	switch l {
	case 0:
		T = l
		U = n
		V = e
		W = f
		goto w
	case 1:
		aq = d
		ar = l
		Y = n
		as = e
		at = f
		goto F
	default:
	}
	aO = *(*int32)(unsafe.Add(a, _consts[58]))
	g = aO
	goto k
l:
	I = 0
	aQ = m.G1
	if aQ == 2 {
		goto K
	}
	J = g
	K = 8
	t = 17968780
	ac = I
	ad = I
L:
	a0 = m.G1
	if a0 == 2 {
		goto M
	}
	ae = I
N:
	a7 = m.G1
	if a7 == 0 {
		goto O
	}
	N = ac
	O = ad
P:
	bc = m.G1
	ag = 0
	if base.B2i32(bc == ag)|base.B2i32(ae == ag) != 0 {
		goto Q
	}
	ah = t
R:
	bf = m.G1
	if bf == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bp = m.G1
	if bp == 1 {
		B = d
		C = g
		D = n
		E = e
		F = f
		G = 0
		goto a
	}
	c = ai
	goto m
K:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	J = aV
	K = aW
	t = aX
	ac = aZ
	ad = aY
	goto L
T:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = N
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	ai = 0
	goto c
M:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ae = a6
	goto N
O:
	a8 = m.G0
	L = a8 - 16
	m.G0 = L
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = af
	a9 = *(*int32)(unsafe.Add(a, uint32(af+28)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+328)))
	N = bb
	O = L
	goto P
Q:
	m.StepsLeft = b - 1
	bd = Fn4474(m, N, J, K, t)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto T
	}
	ah = bd
	goto R
S:
	m.G0 = O + 16
	ai = ah
	goto c
n:
	if c == 0 {
		x = d
		y = g
		s = c
		z = e
		A = f
		goto b
	}
	if c&3 != 0 {
		x = d
		y = g
		s = c
		z = e
		A = f
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if br&31 != 12 {
		x = d
		y = g
		s = c
		z = e
		A = f
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ak = aj & -2
	P = ak
	u = aj
	v = ak
	goto o
p:
	w = P
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 17968780 {
		am = w
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if Q != 0 {
		w = Q
		goto U
	}
	R = Q
	goto q
r:
	m.StepsLeft = b - 1
	Fn4019(m, v, 17968780)
	a = m.M
	b = m.StepsLeft
	al = 1
	bu = m.G1
	if bu == al {
		B = d
		C = R
		D = c
		E = u
		F = v
		G = al
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	an = c + 20
	if u&1 == 0 {
		goto V
	}
	S = an
W:
	*(*int32)(unsafe.Add(a, uint32(S))) = H
	*(*int32)(unsafe.Add(a, uint32(S+4))) = d
	m.StepsLeft = b
	return c
V:
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	S = bx
	goto W
x:
	bz = *(*int32)(unsafe.Add(a, _consts[59]))
	q = bz
	goto y
z:
	ao = bA
	goto A
B:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 2) != 0 {
		goto X
	}
	X = q
Y:
	bE = m.G1
	if bE == 0 {
		goto Z
	}
aa:
	r = X
	goto C
X:
	m.StepsLeft = b - 1
	bC = Fn7939(m, 16916225, 25)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		B = q
		C = T
		D = U
		E = V
		F = W
		G = 2
		goto a
	}
	X = bC
	goto Y
Z:
	*(*int32)(unsafe.Add(a, _consts[59])) = X
	goto aa
D:
	if r&1 == 0 {
		m.StepsLeft = b - 1
		bG = Fn7945(m, r)
		a = m.M
		b = m.StepsLeft
		ap = bG
		goto E
	}
	m.StepsLeft = b
	return r<<8 | 14
G:
	m.StepsLeft = b
	return Y
H:
	m.StepsLeft = b - 1
	Fn4020(m, s, 16885251)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		B = x
		C = y
		D = s
		E = z
		F = A
		G = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5038(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ay, az, aA, aB, aC, q, aD, aE, aF, aG, d, X, Y, f, aH int32
	var aI, aJ, aK, aL, aM, aN, g, aO, aP, Z, r, n, aQ, aa, ab, ac int32
	var F, s, ad, G, t, aR, ae, H, aS, aT, aU, aV, aW, af, aX, aY int32
	var ag, ah, aZ, a0, a1, a2, a3, a4, a5, ai, a6, a7, I, aj, J, K int32
	var a8, ak, a9, ba, bb, bc, bd, be, bf, bg, al, bh, bi, bj, bk, bl int32
	var bm, u, bn, am, bo, bp, c, v, bq, br, w, bs, L, bt, bu, bv int32
	var bw, bx, x, by, bz, bA, bB, y, N, O, P, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, an, ao, bK, bL, ap, bM, bN, bO, bP, bQ, bR, bS, z int32
	var bT, bU, bV, aq, bW, e, bX, h, bY, bZ, b0, ar, o, A, b1, as int32
	var Q, b2, at, R, S, B, b3, b4, b5, T, C, b6, b7, b8, au, D int32
	var U, V, b9, av, aw, ax, ca, cb, W, cc, cd, ce, i, j, k, l int32
	var cf, cg, ch, ci, cj, ck, E, cl, cm, cn int32
	p = 0
	ay = m.G1
	if ay == 2 {
		goto h
	}
	d = l0
	X = p
	Y = p
	f = p
i:
	aH = m.G1
	if aH == 2 {
		goto j
	}
	g = p
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	r = X
	n = Y
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	G = d
	t = r
o:
	aR = m.G1
	ae = 0
	if base.B2i32(aR == ae)|base.B2i32(g == ae) != 0 {
		goto p
	}
q:
	bl = m.G1
	if bl == 0 {
		goto r
	}
	u = G
s:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
u:
	bp = m.G1
	if bp == 0 {
		goto v
	}
	c = u
	v = t
c:
	bq = m.G1
	if bq == 0 {
		goto w
	}
	w = v
x:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	e = w
z:
	bX = m.G1
	if bX != 0 {
		goto A
	}
	h = base.B2i32(e == 10)
B:
	bY = m.G1
	if bY == 0 {
		goto C
	}
	S = c
	B = e
D:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
F:
	b5 = m.G1
	if b5 == 0 {
		goto G
	}
	T = S
	C = B
H:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	au = T
J:
	D = au
	U = C
	V = h
d:
	b9 = m.G1
	if b9 == 0 {
		goto K
	}
	av = D
	aw = U
	ax = V
L:
	ca = m.G1
	if ca == 0 {
		goto M
	}
	W = av
N:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
P:
	ce = m.G1
	if ce == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = aD
	X = aG
	Y = aE
	f = aF
	goto i
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = l
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	m.StepsLeft = b
	return 0
j:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	g = aN
	goto k
l:
	aP = m.G0
	Z = aP - 16
	m.G0 = Z
	r = base.B2i32(d == 0)
	n = Z
	goto m
n:
	if r != 0 {
		c = d
		v = r
		goto c
	}
	aa = d & 3
	if aa != 0 {
		c = d
		v = aa
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = base.B2i32(ab&31 != 11)
	if ab&31 != 11 {
		c = d
		v = ac
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if F == 0 {
		av = F
		aw = ac
		ax = f
		goto L
	}
	s = *(*int32)(unsafe.Add(a, uint32(F+8)))
	ad = base.B2i32(0 <= s)
	if 0 <= s {
		D = s
		U = ad
		V = f
		goto d
	}
	G = s
	t = ad
	goto o
p:
	H = 0
	aS = m.G1
	if aS == 2 {
		goto R
	}
	ag = H
	ah = H
S:
	aZ = m.G1
	if aZ == 2 {
		goto T
	}
	ai = H
U:
	a6 = m.G1
	if a6 == 0 {
		goto V
	}
	J = ag
	K = ah
W:
	a8 = m.G1
	ak = 0
	if base.B2i32(a8 == ak)|base.B2i32(ai == ak) != 0 {
		goto X
	}
Y:
	ba = m.G1
	if ba == 0 {
		goto Z
	}
e:
	bk = m.G1
	if bk == 1 {
		i = G
		j = t
		k = f
		l = 0
		goto a
	}
	goto q
R:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 8
	aW = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	aY = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = aY
	ah = aX
	goto S
aa:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(al))) = K
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = J
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 8
	goto e
T:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	ai = a5
	goto U
V:
	a7 = m.G0
	I = a7 - 16
	m.G0 = I
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aj
	J = aj
	K = I
	goto W
X:
	m.StepsLeft = b - 1
	Fn8087(m, J)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto aa
	}
	goto Y
Z:
	m.G0 = K + 16
	goto e
r:
	bm = *(*int32)(unsafe.Add(a, _consts[11]))
	u = bm
	goto s
t:
	m.StepsLeft = b - 1
	Fn3993(m, u, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	am = 1
	bo = m.G1
	if bo == am {
		i = u
		j = t
		k = f
		l = am
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	br = *(*int32)(unsafe.Add(a, _consts[60]))
	w = br
	goto x
y:
	L = 0
	bt = m.G1
	if bt == 2 {
		goto ab
	}
	y = c
	N = w
	O = L
	P = L
ac:
	bC = m.G1
	bD = m.G1
	if bD == 2 {
		goto ad
	}
	an = L
ae:
	if base.B2i32(bC == 0)|base.B2i32(an == 0) != 0 {
		goto af
	}
	ap = y
ag:
	bM = m.G1
	if bM == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bW = m.G1
	if bW == 1 {
		i = c
		j = w
		k = f
		l = 2
		goto a
	}
	e = aq
	goto z
ab:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	bz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = by
	N = bz
	O = bA
	P = bB
	goto ac
ai:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ao
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = P
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	aq = 0
	goto f
ad:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	an = bJ
	goto ae
af:
	ao = 0
	m.StepsLeft = b - 1
	bK = Fn8637(m, y, N, O, P, 10, ao)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto ai
	}
	ap = bK
	goto ag
ah:
	aq = ap
	goto f
A:
	h = f
	goto B
C:
	if h == 0 {
		goto aj
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[46]))
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	o = c + 4
b:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if A == 0 {
		goto ak
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if b1&8220 != 0 {
		goto al
	}
	at = A
am:
	R = at
an:
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	S = R
	B = b0
	goto D
aj:
	bZ = base.B2i32(e&1 == 0)
	if e&1 == 0 {
		T = bZ
		C = e
		goto H
	}
	D = e >> 1
	U = e
	V = h
	goto d
g:
	switch c {
	case 0:
		o = 18725124
		goto b
	default:
	case 2:
		goto ao
	case 6:
		goto ap
	}
	if c&1 != 0 {
		goto aq
	}
	ar = 18726620
ar:
	o = ar
	goto b
ap:
	o = 18725120
	goto b
ao:
	o = 18725116
	goto b
aq:
	ar = 18725052
	goto ar
ak:
	R = 0
	goto an
al:
	as = A
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(as+20)))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if b2&8220 != 0 {
		as = Q
		goto as
	}
	at = Q
	goto am
E:
	m.StepsLeft = b - 1
	Fn3993(m, B, 16845973, n)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		i = S
		j = B
		k = h
		l = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	b7 = Fn5901(m, C)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		i = T
		j = C
		k = h
		l = 4
		goto a
	}
	au = b7
	goto J
K:
	m.G0 = n + 16
	m.StepsLeft = b
	return D
M:
	cb = *(*int32)(unsafe.Add(a, _consts[11]))
	W = cb
	goto N
O:
	m.StepsLeft = b - 1
	Fn3993(m, W, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		i = W
		j = aw
		k = ax
		l = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5206(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, az, aA, aB, aC, aD, q, aE, aF, aG, aH, aI, h, B, C, D int32
	var E, aJ, aK, aL, aM, aN, aO, aP, g, aQ, ac, aR, aS, F, aT, c int32
	var ad, ae, w, aU, aV, af, G, d, aW, ag, aX, aY, r, aZ, ah, a0 int32
	var a1, ai, a2, H, a3, s, a4, a5, aj, I, ak, a6, a7, t, a8, i int32
	var a9, ba, bb, bc, bd, e, be, bf, bg, bh, bi, bj, bk, bl, J, K int32
	var L, N, O, al, am, an, bm, bn, bo, bp, bq, br, bs, ao, bt, bu int32
	var P, Q, bv, bw, ap, x, R, S, T, bx, aq, by, bz, ar, bA, bB int32
	var bC, bD, bE, bF, bG, f, bH, bI, bJ, as, bK, U, bL, V, y, W int32
	var bM, bN, bO, at, au, z, A, bP, X, bQ, av, bR, aw, bS, Y, u int32
	var bT, bU, bV, bW, ax, bX, Z, bY, bZ, b0, aa, b1, ay, ab, b2, j int32
	var k, l, n, o, b3, b4, b5, b6, b7, b8, v, b9, ca, cb int32
	p = 0
	az = m.G1
	if az == 2 {
		goto e
	}
	h = l0
	B = p
	C = p
	D = p
	E = p
f:
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	g = p
h:
	aQ = m.G1
	ac = 0
	if base.B2i32(aQ == ac)|base.B2i32(g == ac) != 0 {
		goto i
	}
	F = C
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	c = D
l:
	ad = B
	ae = F
	w = E
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = m.G1
	if aU == 0 {
		goto n
	}
	G = ad
	d = ae
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	r = G
q:
	aZ = m.G1
	if r != 0 {
		goto r
	}
	ah = 1
s:
	if ah != 0 {
		goto t
	}
	s = r
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	t = w
w:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	U = d
y:
	bL = m.G1
	if bL == 0 {
		au = s
		z = U
		A = t
		goto z
	}
	V = s
	y = U
	W = t
A:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
	at = y
C:
	au = V
	z = at
	A = W
z:
	bP = m.G1
	if bP != 0 {
		goto D
	}
	X = base.B2i32(z != 2)
E:
	bQ = m.G1
	if bQ == 0 {
		goto F
	}
	Y = X
	u = z
G:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
I:
	bV = m.G1
	if bV == 0 {
		goto J
	}
	Z = Y
K:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
	aa = Z
M:
	b1 = m.G1
	if aa != 0 {
		goto N
	}
	ay = 1
O:
	if ay == 0 {
		ad = aa
		ae = u
		w = A
		goto m
	}
	ab = u
b:
	b2 = m.G1
	if b2 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	h = aE
	B = aF
	C = aI
	D = aG
	E = aH
	goto f
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = o
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 20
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
	g = aP
	goto h
i:
	m.StepsLeft = b - 1
	aR = Fn5093(m, h)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		j = B
		k = C
		l = D
		n = E
		o = 0
		goto a
	}
	F = aR
	goto j
k:
	if F != 0 {
		c = h + 20
		goto l
	}
	m.StepsLeft = b
	return 2
n:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	G = base.B2i32(af == 0)
	d = af
	goto o
p:
	if G != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = base.B2i32(ag&31 == 11)
	if ag&31 == 11 {
		V = aX
		y = d
		W = w
		goto A
	}
c:
	aY = *(*int32)(unsafe.Add(a, _consts[61]))
	r = aY
	goto q
r:
	ah = aZ
	goto s
t:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 1) != 0 {
		goto Q
	}
	H = r
R:
	a3 = m.G1
	if a3 == 0 {
		goto S
	}
T:
	s = H
	goto u
Q:
	m.StepsLeft = b - 1
	a1 = Fn7939(m, 16907188, 4)
	a = m.M
	b = m.StepsLeft
	ai = 1
	a2 = m.G1
	if a2 == ai {
		j = r
		k = d
		l = c
		n = w
		o = ai
		goto a
	}
	H = a1
	goto R
S:
	*(*int32)(unsafe.Add(a, _consts[61])) = H
	goto T
v:
	a5 = m.G0
	aj = 16
	I = a5 - aj
	m.G0 = I
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ak
	a6 = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	m.StepsLeft = b - 1
	a7 = Fn8587(m, a6)
	a = m.M
	b = m.StepsLeft
	m.G0 = I + aj
	t = base.B2i32(a7 != 0)
	goto w
x:
	i = 0
	a9 = m.G1
	if a9 == 2 {
		goto U
	}
	J = d
	K = s
	L = i
	N = i
	O = t
	al = i
	am = i
	an = i
V:
	bm = m.G1
	if bm == 2 {
		goto W
	}
	ao = i
X:
	bt = m.G1
	if bt == 0 {
		goto Y
	}
	x = O
	R = al
	S = am
	T = an
Z:
	bx = m.G1
	aq = 0
	if base.B2i32(bx == aq)|base.B2i32(ao == aq) != 0 {
		goto aa
	}
	ar = x
ab:
	bA = m.G1
	if bA == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bK = m.G1
	if bK == 1 {
		j = s
		k = d
		l = c
		n = t
		o = 2
		goto a
	}
	U = as
	goto y
U:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 32
	bd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+28))
	J = be
	K = bf
	L = bg
	N = bh
	O = bi
	al = bl
	am = bj
	an = bk
	goto V
ad:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = R
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 32
	as = 0
	goto d
W:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ao = bs
	goto X
Y:
	bu = m.G0
	P = bu - 16
	m.G0 = P
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = Q
	bv = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	if O != 0 {
		goto ae
	}
	ap = 0
af:
	x = ap
	R = bw
	S = P
	T = Q
	goto Z
ae:
	ap = 3
	goto af
aa:
	m.StepsLeft = b - 1
	by = Fn8768(m, T, J, K, L, N, x, R)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto ad
	}
	ar = by
	goto ab
ac:
	m.G0 = S + 16
	as = ar
	goto d
B:
	m.StepsLeft = b - 1
	bN = Fn5153(m, y)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		j = V
		k = y
		l = c
		n = W
		o = 3
		goto a
	}
	at = bN
	goto C
D:
	X = au
	goto E
F:
	if X != 0 {
		ab = z
		goto b
	}
	av = 2
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bR+41))))
	bS = base.B2i32(aw == 255)
	if aw == 255 {
		ab = av
		goto b
	}
	Y = bS
	u = av
	goto G
H:
	m.StepsLeft = b - 1
	Fn5096(m, h)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		j = Y
		k = u
		l = c
		n = A
		o = 4
		goto a
	}
	goto I
J:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = bW + 41
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bX)
	Z = ax
	goto K
L:
	m.StepsLeft = b - 1
	bZ = Fn5093(m, h)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		j = Z
		k = u
		l = c
		n = A
		o = 5
		goto a
	}
	aa = bZ
	goto M
N:
	ay = b1
	goto O
P:
	m.StepsLeft = b
	return ab
}
func Fn5207(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aV, aW, aX, aY, aZ, v, a0, a1, a2, a3, a4, j, J, K, L int32
	var N, a5, a6, a7, a8, a9, ba, bb, h, bc, ap, bd, be, O, bf, d int32
	var aq, ar, C, bg, bh, as, P, e, bi, at, bj, bk, w, bl, au, bm int32
	var bn, av, bo, Q, bp, x, bq, br, aw, R, ax, bs, bt, y, bu, k int32
	var bv, bw, bx, by, bz, f, bA, bB, bC, bD, bE, bF, bG, bH, S, T int32
	var U, V, W, ay, az, aA, bI, bJ, bK, bL, bM, bN, bO, aB, bP, bQ int32
	var X, Y, bR, bS, aC, D, Z, aa, ab, bT, aD, bU, bV, aE, bW, bX int32
	var bY, bZ, b0, b1, b2, g, b3, b4, b5, aF, b6, ac, b7, ad, E, ae int32
	var b8, aG, b9, ca, cb, cc, cd, ce, cf, c, cg, ch, ci, cj, ck, cl int32
	var cm, i, cn, af, co, cp, aH, aI, aJ, ag, cq, aK, cr, cs, z, ct int32
	var F, cu, cv, aL, cw, ah, cx, l, cy, cz, cA, aM, cB, cC, G, cD int32
	var cE, cF, ai, cG, cH, cI, cJ, aj, cK, cL, cM, n, o, cN, cO, cP int32
	var cQ, cR, aN, cS, cT, cU, cV, cW, aO, cX, aP, aQ, H, I, cY, ak int32
	var cZ, aR, c0, aS, c1, al, A, c2, c3, c4, c5, aT, c6, am, c7, c8 int32
	var c9, an, da, aU, ao, db, p, q, r, s, t, dc, dd, de, df, dg int32
	var dh, B, di, dj, dk int32
	u = 0
	aV = m.G1
	if aV == 2 {
		goto h
	}
	j = l0
	J = u
	K = u
	L = u
	N = u
i:
	a5 = m.G1
	if a5 == 2 {
		goto j
	}
	h = u
k:
	bc = m.G1
	ap = 0
	if base.B2i32(bc == ap)|base.B2i32(h == ap) != 0 {
		goto l
	}
	O = K
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	d = L
o:
	aq = J
	ar = O
	C = N
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = m.G1
	if bg == 0 {
		goto q
	}
	P = aq
	e = ar
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	w = P
t:
	bl = m.G1
	if w != 0 {
		goto u
	}
	au = 1
v:
	if au != 0 {
		goto w
	}
	x = w
x:
	bq = m.G1
	if bq == 0 {
		goto y
	}
	y = C
z:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	ac = e
B:
	b7 = m.G1
	if b7 == 0 {
		aQ = x
		H = ac
		I = y
		goto C
	}
	ad = x
	E = ac
	ae = y
D:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
	aP = E
F:
	aQ = ad
	H = aP
	I = ae
C:
	cY = m.G1
	if cY != 0 {
		goto G
	}
	ak = base.B2i32(H != 2)
H:
	cZ = m.G1
	if cZ == 0 {
		goto I
	}
	al = ak
	A = H
J:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
L:
	c4 = m.G1
	if c4 == 0 {
		goto M
	}
	am = al
N:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
	an = am
P:
	da = m.G1
	if an != 0 {
		goto Q
	}
	aU = 1
R:
	if aU == 0 {
		aq = an
		ar = A
		C = I
		goto p
	}
	ao = A
d:
	db = m.G1
	if db == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	j = a0
	J = a1
	K = a4
	L = a2
	N = a3
	goto i
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = t
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = s
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 20
	m.StepsLeft = b
	return 0
j:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	h = bb
	goto k
l:
	m.StepsLeft = b - 1
	bd = Fn5093(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		p = J
		q = K
		r = L
		s = N
		t = 0
		goto a
	}
	O = bd
	goto m
n:
	if O != 0 {
		d = j + 20
		goto o
	}
	m.StepsLeft = b
	return 2
q:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	P = base.B2i32(as == 0)
	e = as
	goto r
s:
	if P != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	bj = base.B2i32(at&31 == 11)
	if at&31 == 11 {
		ad = bj
		E = e
		ae = C
		goto D
	}
e:
	bk = *(*int32)(unsafe.Add(a, _consts[62]))
	w = bk
	goto t
u:
	au = bl
	goto v
w:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 1) != 0 {
		goto T
	}
	Q = w
U:
	bp = m.G1
	if bp == 0 {
		goto V
	}
W:
	x = Q
	goto x
T:
	m.StepsLeft = b - 1
	bn = Fn7939(m, 16867947, 7)
	a = m.M
	b = m.StepsLeft
	av = 1
	bo = m.G1
	if bo == av {
		p = w
		q = e
		r = d
		s = C
		t = av
		goto a
	}
	Q = bn
	goto U
V:
	*(*int32)(unsafe.Add(a, _consts[62])) = Q
	goto W
y:
	br = m.G0
	aw = 16
	R = br - aw
	m.G0 = R
	ax = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ax
	bs = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	m.StepsLeft = b - 1
	bt = Fn8587(m, bs)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + aw
	y = base.B2i32(bt != 0)
	goto z
A:
	k = 0
	bv = m.G1
	if bv == 2 {
		goto X
	}
	S = e
	T = x
	U = k
	V = k
	W = y
	ay = k
	az = k
	aA = k
Y:
	bI = m.G1
	if bI == 2 {
		goto Z
	}
	aB = k
aa:
	bP = m.G1
	if bP == 0 {
		goto ab
	}
	D = W
	Z = ay
	aa = az
	ab = aA
ac:
	bT = m.G1
	aD = 0
	if base.B2i32(bT == aD)|base.B2i32(aB == aD) != 0 {
		goto ad
	}
	aE = D
ae:
	bW = m.G1
	if bW == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b6 = m.G1
	if b6 == 1 {
		p = x
		q = e
		r = d
		s = y
		t = 2
		goto a
	}
	ac = aF
	goto B
X:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 32
	bz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+28))
	S = bA
	T = bB
	U = bC
	V = bD
	W = bE
	ay = bH
	az = bF
	aA = bG
	goto Y
ag:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = Z
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 32
	aF = 0
	goto f
Z:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aB = bO
	goto aa
ab:
	bQ = m.G0
	X = bQ - 16
	m.G0 = X
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = Y
	bR = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	if W != 0 {
		goto ah
	}
	aC = 0
ai:
	D = aC
	Z = bS
	aa = X
	ab = Y
	goto ac
ah:
	aC = 3
	goto ai
ad:
	m.StepsLeft = b - 1
	bU = Fn8768(m, ab, S, T, U, V, D, Z)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto ag
	}
	aE = bU
	goto ae
af:
	m.G0 = aa + 16
	aF = aE
	goto f
E:
	aG = 0
	b9 = m.G1
	if b9 == 2 {
		goto aj
	}
	c = E
ak:
	cg = m.G1
	if cg == 2 {
		goto al
	}
	i = aG
am:
	cn = m.G1
	if cn != 0 {
		goto an
	}
	af = base.B2i32(c == 0)
ao:
	co = m.G1
	cp = m.G1
	if cp != 0 {
		goto ap
	}
	if af != 0 {
		l = c
		goto c
	}
	if c&3 != 0 {
		l = c
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH&2048 != 0 {
		l = c
		goto c
	}
	aI = base.B2i32(aH&16415 != 16389)
aq:
	if aI != 0 {
		goto ar
	}
	aJ = 1
as:
	ag = 0
	cq = m.G1
	if base.B2i32(cq == ag)|base.B2i32(i == ag) != 0 {
		goto at
	}
	aK = ag
au:
	if aK != 0 {
		goto av
	}
aw:
	cs = m.G1
	if cs == 0 {
		goto ax
	}
	F = c
ay:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(i == 1) != 0 {
		goto az
	}
	ah = F
aA:
	cx = m.G1
	if cx == 0 {
		goto aB
	}
	l = ah
c:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 2) != 0 {
		goto aC
	}
aD:
	cA = m.G1
	if cA == 0 {
		goto aE
	}
	aM = l
aF:
	cB = m.G1
	if cB == 0 {
		goto aG
	}
	G = aM
aH:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 3) != 0 {
		goto aI
	}
aJ:
	cF = m.G1
	if cF == 0 {
		goto aK
	}
	ai = G
aL:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(i == 4) != 0 {
		goto aM
	}
aN:
	cI = m.G1
	if cI == 0 {
		goto aO
	}
	aj = ai
aP:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 5) != 0 {
		goto aQ
	}
aR:
	cM = m.G1
	if cM == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cX = m.G1
	if cX == 1 {
		p = ad
		q = E
		r = d
		s = ae
		t = 3
		goto a
	}
	aP = aO
	goto F
aj:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	c = cf
	goto ak
b:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = o
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + aN
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = n
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + aN
	aO = 0
	goto g
al:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	i = cm
	goto am
an:
	af = aG
	goto ao
ap:
	aI = af
	goto aq
ar:
	aJ = co
	goto as
at:
	aK = aJ
	goto au
av:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		n = c
		o = 0
		goto b
	}
	goto aw
ax:
	z = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if z == 0 {
		aM = z
		goto aF
	}
	ct = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if ct < 0 {
		ai = z
		goto aL
	}
	F = z
	goto ay
az:
	m.StepsLeft = b - 1
	cv = Fn5049(m, F)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cw = m.G1
	if cw == aL {
		n = F
		o = aL
		goto b
	}
	ah = cv
	goto aA
aB:
	aO = ah
	goto g
aC:
	m.StepsLeft = b - 1
	Fn4103(m, l)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		n = l
		o = 2
		goto b
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	cC = *(*int32)(unsafe.Add(a, _consts[11]))
	G = cC
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn3993(m, G, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		n = G
		o = 3
		goto b
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		n = ai
		o = 4
		goto b
	}
	goto aN
aO:
	cJ = *(*int32)(unsafe.Add(a, _consts[11]))
	aj = cJ
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn3993(m, aj, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		n = aj
		o = 5
		goto b
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ak = aQ
	goto H
I:
	if ak != 0 {
		ao = H
		goto d
	}
	aR = 2
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c0+41))))
	c1 = base.B2i32(aS == 255)
	if aS == 255 {
		ao = aR
		goto d
	}
	al = c1
	A = aR
	goto J
K:
	m.StepsLeft = b - 1
	Fn5096(m, j)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		p = al
		q = A
		r = d
		s = I
		t = 4
		goto a
	}
	goto L
M:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = c5 + 41
	c6 = 1
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(c6)
	am = aT
	goto N
O:
	m.StepsLeft = b - 1
	c8 = Fn5093(m, j)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		p = am
		q = A
		r = d
		s = I
		t = 5
		goto a
	}
	an = c8
	goto P
Q:
	aU = da
	goto R
S:
	m.StepsLeft = b
	return ao
}
func Fn5438(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ac, ad, ae, af, ag, ah, ai, j, aj, ak, al, am, an, ao, ap int32
	var k, aq, l, w, ar, f, x, y, as, at, n, z, d, o, p, c int32
	var g, A, B, C, D, E, F, G, q, r, h, au, av, H, aw, ax int32
	var I, J, K, s, L, N, ay, O, P, Q, R, t, S, T, U, V int32
	var az, aA, i, aB, W, X, aC, aD, u, aE, aF, v, aG, Y, aH, aI int32
	var Z, aa, aJ, aK, aL, aM, aN, ab, aO, aP, aQ, aR, aS int32
	e = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	j = l0
d:
	aj = m.G1
	if aj == 2 {
		goto e
	}
	k = e
f:
	aq = m.G1
	if aq == 0 {
		goto g
	}
	f = j
	x = e
	y = e
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	i = f
j:
	aB = m.G1
	W = 0
	if base.B2i32(aB == W)|base.B2i32(k == W) != 0 {
		goto k
	}
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	u = i
a:
	aE = m.G1
	if aE == 0 {
		goto n
	}
	v = u
o:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
q:
	aI = m.G1
	if aI == 0 {
		goto r
	}
	m.StepsLeft = b
	return
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	j = ai
	goto d
b:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aa
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + ab
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = Z
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + ab
	m.StepsLeft = b
	return
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	k = ap
	goto f
g:
	l = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	*(*int32)(unsafe.Add(a, uint32(l+20))) = l1
	w = l + 12
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	f = l
	x = base.B2i32(ar == 0)
	y = w
	goto h
i:
	if x == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
u:
	aA = *(*int32)(unsafe.Add(a, _consts[63]))
	i = aA
	goto j
s:
	at = *(*int32)(unsafe.Add(a, uint32(f+16)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	z = f + 4
	d = at
	o = e
	p = e
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(d+n))))
	if c&1 == 0 {
		goto w
	}
	C = d + 1
	D = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(D) < uint32(C) {
		u = c
		goto a
	}
	t = int32(uint32(c) >> 1)
	S = C
	T = D
x:
	if uint32(T-o) <= uint32(t) {
		goto u
	}
	U = t + o
	*(*int32)(unsafe.Add(a, uint32(l1+p<<2))) = U
	V = p + 1
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(V) < uint32(az) {
		d = S
		o = U
		p = V
		goto v
	}
	goto t
y:
	E = g - 1
	F = 3
	G = E & F
	if uint32(g-2) < uint32(F) {
		goto z
	}
	q = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = q + 4
	if E&-4 != r {
		q = r
		goto A
	}
	h = d + (n - 3) + r
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	H = 8
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	I = (au<<16|av<<(uint(H)%32)|aw)<<(uint(H)%32) | ax
	if G == 0 {
		R = I
		goto B
	}
	J = I
	K = q + 5
C:
	s = n + (K + d)
	L = J
	N = G
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	O = ay | L<<8
	P = 1
	Q = N - P
	if Q != 0 {
		s = s + P
		L = O
		N = Q
		goto D
	}
	R = O
B:
	t = R
	S = A
	T = B
	goto x
w:
	if c != 0 {
		goto E
	}
	g = 9
F:
	A = d + g
	B = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(A) <= uint32(B) {
		goto y
	}
	u = c
	goto a
E:
	g = base.I32_ctz(c) + 1
	goto F
z:
	J = int32(uint32(c) >> (uint(g) % 32))
	K = 1
	goto C
k:
	X = 0
	m.StepsLeft = b - 1
	Fn3993(m, i, 16884105, X)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		Z = i
		aa = X
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aF = *(*int32)(unsafe.Add(a, _consts[64]))
	v = aF
	goto o
p:
	m.StepsLeft = b - 1
	Fn3993(m, v, 16889301, 0)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aH = m.G1
	if aH == Y {
		Z = v
		aa = Y
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, Y, Z, aa, ab, ac, d, ad, ae, af, ag, ah, ai, g, h, e int32
	var i, j, F, aj, ak, al, am, an, ao, ap, o, aq, ar, G, as, x int32
	var c, at, au, H, k, I, J, av, K, L, aw, ax, y, N, O, P int32
	var ay, az, aA, aB, p, q, r, aC, z, aD, aE, l, aF, Q, R, S int32
	var s, T, aG, aH, aI, t, u, A, aJ, U, aK, aL, v, aM, V, W int32
	var X, n, aN, B, C, D, E, aO, aP, aQ, aR, aS, aT, f, aU, aV int32
	var aW int32
	w = 0
	Y = m.G1
	if Y == 2 {
		goto c
	}
	g = l0
	h = l1
	e = l2
	i = l3
	j = l4
	F = w
d:
	aj = m.G1
	if aj == 2 {
		goto e
	}
	o = w
f:
	aq = m.G1
	if aq == 0 {
		goto g
	}
	x = w
	c = F
h:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto i
	}
	if x != 0 {
		S = h
		s = e
		T = j
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(h+16)))
	k = H
	I = base.B2i32(H == 0)
k:
	if I != 0 {
		goto l
	}
	J = 1
m:
	if J != 0 {
		goto n
	}
o:
	ay = m.G1
	if ay == 0 {
		goto p
	}
	p = k
	q = e
	r = j
q:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
	l = p
s:
	aF = m.G1
	if aF == 0 {
		goto t
	}
	S = l
	s = q
	T = r
j:
	aG = m.G1
	if aG == 0 {
		goto u
	}
	t = S
	u = s
	A = T
v:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(o == 2) != 0 {
		goto w
	}
	v = t
x:
	aM = m.G1
	if aM == 0 {
		goto y
	}
	X = u
z:
	n = X
a:
	aN = m.G1
	if aN == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 24
	ac = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = ad
	h = ae
	e = af
	i = ag
	j = ah
	F = ai
	goto d
b:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = E
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 24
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
	o = ap
	goto f
g:
	ar = m.G0
	G = ar - 32
	m.G0 = G
	as = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	x = base.B2i32(as != 37)
	c = G
	goto h
i:
	k = h
	I = x
	goto k
l:
	J = at
	goto m
n:
	av = m.G1
	K = 0
	if base.B2i32(av == K)|base.B2i32(o == K) != 0 {
		goto B
	}
C:
	ax = m.G1
	if ax == 0 {
		goto D
	}
	goto o
B:
	L = 0
	m.StepsLeft = b - 1
	Fn5444(m, g, k, i, L, j)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		B = k
		C = e
		D = j
		E = L
		goto b
	}
	goto C
D:
	y = k
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 8
	O = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if O != 37 {
		goto F
	}
	P = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if P != 0 {
		y = P
		goto E
	}
	n = N
	goto a
F:
	if O == 42 {
		n = N
		goto a
	}
	n = 40
	goto a
p:
	az = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	p = az
	q = 8
	r = aA
	goto q
r:
	z = 1
	m.StepsLeft = b - 1
	aD = Fn5417(m, g, r, p, 7, z, c)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == z {
		B = p
		C = q
		D = r
		E = z
		goto b
	}
	l = aD
	goto s
t:
	Q = i + 12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l+8))) = R
	*(*int32)(unsafe.Add(a, uint32(Q))) = l
	*(*int32)(unsafe.Add(a, uint32(R+4))) = l
	n = q
	goto a
u:
	aH = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 7
	t = aH
	u = aI
	A = c + 16
	goto v
w:
	U = 1
	m.StepsLeft = b - 1
	aK = Fn5417(m, g, u, t, 16, U, A)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == U {
		B = t
		C = u
		D = A
		E = 2
		goto b
	}
	v = aK
	goto x
y:
	V = i + 12
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(v+8))) = W
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	*(*int32)(unsafe.Add(a, uint32(W+4))) = v
	X = 0
	goto z
A:
	m.G0 = c + 32
	m.StepsLeft = b
	return n
}
func Fn5986(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, av, aw, ax, ay, az, q, aA, aB, aC, aD, z, r, f, g, aE int32
	var aF, aG, aH, aI, aJ, aK, d, aL, R, aM, aN, c, aO, A, aP, aQ int32
	var B, S, C, T, aR, U, V, aS, W, h, i, j, aT, aU, X, Y int32
	var D, Z, E, aa, ab, F, s, G, aV, ac, aW, aX, aY, aZ, a0, ad int32
	var a1, a2, t, ae, a3, a4, a5, a6, a7, a8, a9, af, ba, bb, u, bc int32
	var ag, H, bd, be, e, bf, ah, bg, ai, bh, bi, bj, bk, bl, bm, aj int32
	var bn, bo, bp, ak, al, bq, I, br, J, v, K, bs, bt, bu, am, an int32
	var ao, ap, L, bv, aq, N, O, P, bw, bx, w, by, bz, bA, ar, as int32
	var at, au, bB, bC, Q, bD, bE, bF, k, l, n, o, p, bG, bH, bI int32
	var bJ, bK, bL, x, bM, bN, bO int32
	y = 0
	av = m.G1
	if av == 2 {
		goto c
	}
	z = l0
	r = l1
	f = y
	g = y
d:
	aE = m.G1
	if aE == 2 {
		goto e
	}
	d = y
f:
	aL = m.G1
	R = 0
	if base.B2i32(aL == R)|base.B2i32(d == R) != 0 {
		goto g
	}
	c = r
h:
	aO = m.G1
	if aO != 0 {
		goto i
	}
	A = base.B2i32(c&1 == 0)
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	h = A
	i = f
	j = g
l:
	aT = m.G1
	if aT == 0 {
		goto m
	}
	F = h
	s = c
	G = i
n:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
	I = F
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	J = I
	v = s
	K = G
r:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
	am = j
t:
	an = J
	ao = v
	ap = K
	L = am
u:
	bv = m.G1
	if bv == 0 {
		goto v
	}
	aq = an
	N = ao
	O = ap
	P = L
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
	w = aq
y:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(d == 3) != 0 {
		goto z
	}
A:
	bA = m.G1
	if bA == 0 {
		goto B
	}
	ar = w
	as = N
	at = O
	au = P
C:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	Q = ar
E:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(d == 4) != 0 {
		goto F
	}
G:
	bF = m.G1
	if bF == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	z = aA
	r = aD
	f = aB
	g = aC
	goto d
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = p
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	m.StepsLeft = b
	return 0
e:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	d = aK
	goto f
g:
	m.StepsLeft = b - 1
	aM = Fn6098(m, r)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		k = z
		l = r
		n = f
		o = g
		p = 0
		goto a
	}
	c = aM
	goto h
i:
	A = z
	goto j
k:
	if A == 0 {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = base.B2i32(int32(uint32(T)>>13)&1 == 0)
	if int32(uint32(T)>>13)&1 == 0 {
		ar = aR
		as = c
		at = f
		au = g
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = U & 16384
	if V == 0 {
		goto J
	}
	W = int32(uint32(U)>>15) & 511
K:
	h = W
	i = V
	j = 1
	goto l
I:
	aQ = base.B2i32(c < 0)
	if c < 0 {
		aq = aQ
		N = c
		O = f
		P = g
		goto w
	}
	B = 1
	S = int32(uint32(c) >> (uint(B) % 32))
	C = base.I32_trunc_sat_f64_u(base.F64_sqrt(base.F64_convert_i32_u(S)))
	m.StepsLeft = b
	return (C-base.B2i32(uint32(S) < uint32(C*C)))<<(uint(B)%32) | B
J:
	aS = *(*int32)(unsafe.Add(a, uint32(c+12)))
	W = aS
	goto K
m:
	switch h {
	case 0:
		an = h
		ao = c
		ap = i
		L = j
		goto u
	case 1:
	default:
		J = h
		v = c
		K = i
		goto r
	}
	if i != 0 {
		goto L
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	X = aU
M:
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	D = base.I32_trunc_sat_f64_u(base.F64_sqrt(base.F64_convert_i32_u(Y)))
	Z = D * D
	E = D - base.B2i32(uint32(Y) < uint32(Z))
	aa = base.B2i32(1073741823 < uint32(E))
	if aa == 0 {
		goto N
	}
	F = aa
	s = E
	G = Z
	goto n
L:
	X = c + 12
	goto M
N:
	ab = 1
	m.StepsLeft = b
	return E<<(uint(ab)%32) | ab
o:
	ac = 0
	aW = m.G1
	if aW == 2 {
		goto O
	}
	t = s
	ae = ac
P:
	a3 = m.G1
	if a3 == 2 {
		goto Q
	}
	af = ac
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
	u = ae
T:
	bc = m.G1
	ag = 0
	if base.B2i32(bc == ag)|base.B2i32(af == ag) != 0 {
		goto U
	}
	e = u
V:
	bf = m.G1
	if bf == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	al = 1
	bq = m.G1
	if bq == al {
		k = F
		l = s
		n = G
		o = j
		p = al
		goto a
	}
	I = ak
	goto p
O:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 8
	a0 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	t = a1
	ae = a2
	goto P
X:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = t
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = u
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 8
	ak = 0
	goto b
Q:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	af = a9
	goto R
S:
	bb = *(*int32)(unsafe.Add(a, _consts[5]))
	u = bb
	goto T
U:
	H = 1
	m.StepsLeft = b - 1
	bd = Fn3252(m, u, H, H)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == H {
		goto X
	}
	e = bd
	goto V
W:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if ah&16384 != 0 {
		goto Y
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = t
	ai = 1
Z:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ai
	ak = e
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = ah&-16744449 | 32768
	ai = t
	goto Z
q:
	m.StepsLeft = b
	return I
s:
	m.StepsLeft = b - 1
	bt = Fn3346(m, v)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		k = J
		l = v
		n = K
		o = j
		p = 2
		goto a
	}
	am = bt
	goto t
v:
	m.StepsLeft = b
	return L
x:
	bx = *(*int32)(unsafe.Add(a, _consts[66]))
	w = bx
	goto y
z:
	m.StepsLeft = b - 1
	Fn3993(m, w, 16981335, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		k = w
		l = N
		n = O
		o = P
		p = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bC = *(*int32)(unsafe.Add(a, _consts[66]))
	Q = bC
	goto E
F:
	m.StepsLeft = b - 1
	Fn3993(m, Q, 16981335, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		k = Q
		l = as
		n = at
		o = au
		p = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6112(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, br, bs, bt, bu, bv, i, bw, bx, by, bz, bA, j, w, aw, ax int32
	var x, bB, bC, bD, bE, bF, bG, bH, g, bI, ay, V, c, bJ, bK, u int32
	var bL, az, W, bM, aA, y, bN, bO, bP, bQ, bR, z, bS, bT, bU, aB int32
	var aC, aD, bV, bW, bX, bY, bZ, b0, b1, X, b2, b3, Y, aE, b4, A int32
	var B, Z, b5, aF, b6, b7, d, b8, aa, b9, ca, cb, aG, cc, cd, aH int32
	var aI, aJ, ce, cf, cg, ch, ci, cj, C, ck, cl, cm, aK, cn, ab, co int32
	var D, cp, cq, cr, cs, ct, cu, cv, aL, cw, cx, ac, ad, cy, cz, cA int32
	var cB, cC, cD, cE, cF, aM, cG, cH, cI, cJ, cK, cL, cM, cN, aN, cO int32
	var cP, cQ, aO, cR, cS, aP, aQ, cT, cU, aR, h, k, l, cV, cW, cX int32
	var cY, cZ, c0, c1, aS, c2, E, c3, c4, c5, c6, c7, c8, c9, ae, da int32
	var aT, db, dc, dd, aU, aV, de, aW, df, dg, dh, aX, di, dj, dk, dl int32
	var dm, dn, aY, do, dp, dq, dr, ds, F, dt, du, dv, dw, dx, G, dy int32
	var dz, dA, aZ, a0, a1, dB, dC, dD, dE, dF, dG, dH, af, dI, dJ, ag int32
	var a2, dK, H, I, ah, dL, a3, dM, dN, e, dO, ai, dP, dQ, dR, a4 int32
	var dS, dT, a5, a6, a7, dU, dV, dW, dX, dY, dZ, J, d0, d1, d2, a8 int32
	var d3, aj, d4, K, d5, d6, d7, L, d8, d9, ea, eb, ec, N, ed, ee int32
	var ef, a9, ba, bb, eg, eh, ei, ej, ek, el, em, ak, en, eo, al, bc int32
	var ep, O, P, am, eq, bd, er, es, f, et, an, eu, ev, ew, be, ex int32
	var ey, bf, bg, bh, ez, eA, eB, eC, eD, eE, Q, eF, eG, eH, bi, eI int32
	var ao, eJ, bj, eK, bk, bl, eL, n, o, p, q, eM, eN, eO, eP, eQ int32
	var eR, r, eS, eT, eU int32
	var eV, R, S, eW, ap, aq, T, eX, ar, eY, s, bm, bn, bo, bp, bq float64
	var U, eZ, as, at, e0, au, e1, av, t float64
	v = 0
	br = m.G1
	if br == 2 {
		goto m
	}
	j = l0
	w = l1
	aw = v
	ax = v
	x = v
	R = float64(0)
n:
	bB = m.G1
	if bB == 2 {
		goto o
	}
	g = v
p:
	bI = m.G1
	if bI == 0 {
		goto q
	}
	V = aw
	c = ax
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	u = V
t:
	bL = m.G1
	if bL == 0 {
		goto u
	}
	W = w
	S = R
v:
	bM = m.G1
	aA = 0
	if base.B2i32(bM == aA)|base.B2i32(g == aA) != 0 {
		goto w
	}
	ab = W
x:
	co = m.G1
	if co == 0 {
		goto y
	}
	D = ab
	aq = S
z:
	cp = m.G1
	if cp|D == 0 {
		goto A
	}
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
C:
	cS = m.G1
	if cS == 0 {
		goto D
	}
	aP = D
	aQ = u
	T = aq
E:
	cT = m.G1
	if cT == 0 {
		goto F
	}
	h = aP
	k = aQ
	l = x
G:
	cV = m.G1
	if cV == 0 {
		goto H
	}
I:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	U = T
K:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
	aj = h
M:
	d4 = m.G1
	if d4 == 0 {
		goto N
	}
	K = aj
	at = U
O:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
	au = at
Q:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	ao = K
S:
	eJ = m.G1
	if eJ == 0 {
		goto T
	}
	bj = ao
U:
	eK = m.G1
	if eK != 0 {
		goto V
	}
	bk = k
W:
	bl = bk
X:
	eL = m.G1
	if eL == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 28
	bv = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	by = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eV = *(*float64)(unsafe.Add(a, uint32(i)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = bw
	w = bA
	aw = bx
	ax = by
	x = bz
	R = eV
	goto n
a:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = q
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 28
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
	g = bH
	goto p
q:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	V = base.B2i32(ay == 0)
	c = ay
	goto r
s:
	if V == 0 {
		goto Z
	}
aa:
	u = base.B2i32(c&1 == 0)
	goto t
Z:
	bK = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		aP = w
		aQ = bK
		T = R
		goto E
	}
	goto aa
u:
	if u != 0 {
		D = w
		aq = R
		goto z
	}
	az = c >> 1
	W = az
	S = base.F64_convert_i32_s(az)
	goto v
w:
	y = 0
	bN = m.G1
	if bN == 2 {
		goto ab
	}
	ap = S
	aB = y
	aC = y
	aD = y
ac:
	bV = m.G1
	if bV == 2 {
		goto ad
	}
	X = y
ae:
	b2 = m.G1
	if b2 == 0 {
		goto af
	}
	A = aB
	B = aC
	Z = aD
ag:
	b5 = m.G1
	aF = 0
	if base.B2i32(b5 == aF)|base.B2i32(X == aF) != 0 {
		goto ah
	}
	d = A
ai:
	b8 = m.G1
	if b8 == 0 {
		goto aj
	}
	aa = B
ak:
	b9 = m.G1
	if b9 == 0 {
		goto al
	}
am:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(X == 1) != 0 {
		goto an
	}
b:
	cd = m.G1
	if cd == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cn = m.G1
	if cn == 1 {
		n = W
		o = u
		p = x
		t = S
		q = 0
		goto a
	}
	ab = aK
	goto x
ab:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bR)))
	eW = *(*float64)(unsafe.Add(a, uint32(z)))
	bS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ap = eW
	aB = bU
	aC = bS
	aD = bT
	goto ac
f:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aJ
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*float64)(unsafe.Add(a, uint32(C))) = ap
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = Z
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
	aK = 0
	goto e
ad:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	X = b1
	goto ae
af:
	b3 = m.G0
	Y = b3 - 16
	m.G0 = Y
	aE = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aE
	b4 = *(*int32)(unsafe.Add(a, _consts[67]))
	A = aE
	B = b4
	Z = Y
	goto ag
ah:
	m.StepsLeft = b - 1
	b6 = Fn4462(m, A, B, 4, 20)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		aH = A
		aI = B
		aJ = 0
		goto f
	}
	d = b6
	goto ai
aj:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = ap
	aa = base.B2i32(d == 0)
	goto ak
al:
	if aa != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ca&8 != 0 {
		goto b
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cc = m.G1
	if cc == aG {
		aH = d
		aI = aa
		aJ = aG
		goto f
	}
	goto b
ao:
	m.G0 = Z + 16
	aK = d
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	m.StepsLeft = b
	return 4
A:
	m.StepsLeft = b
	return 0
B:
	cr = m.G1
	if cr == 2 {
		goto ap
	}
	ac = c
	ad = 16798879
aq:
	cy = m.G1
	cz = m.G1
	if cz == 2 {
		goto ar
	}
	aM = 0
as:
	if base.B2i32(cy == 0)|base.B2i32(aM == 0) != 0 {
		goto at
	}
au:
	cH = m.G1
	if cH == 0 {
		goto av
	}
aw:
	aO = 1
	cR = m.G1
	if cR == aO {
		n = D
		o = u
		p = x
		t = aq
		q = aO
		goto a
	}
	goto C
ap:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 8
	cv = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(aL)))
	cx = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ac = cw
	ad = cx
	goto aq
ax:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ac
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = ad
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 8
	goto aw
ar:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aM = cF
	goto as
at:
	m.StepsLeft = b - 1
	Fn4037(m, ac, ad, 16787813)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto ax
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = cU & 31
	h = 0
	k = aR
	l = aR - 4
	goto G
H:
	switch l {
	case 0, 1:
		bj = h
		goto U
	default:
		bl = h
		goto X
	case 6:
	case 11:
		K = h
		at = T
		goto O
	}
	goto I
J:
	cX = m.G1
	if cX == 2 {
		goto ay
	}
	E = c
	ar = float64(0)
az:
	c3 = m.G1
	if c3 == 2 {
		goto aA
	}
	ae = 0
aB:
	da = m.G1
	aT = 0
	if base.B2i32(da == aT)|base.B2i32(ae == aT) != 0 {
		goto aC
	}
	s = ar
aD:
	dc = m.G1
	dd = m.G1
	if dd != 0 {
		goto aE
	}
	aU = base.F64_ne(base.F64_abs(s), math.Float64frombits(uint64(0x7ff0000000000000)))
aF:
	if aU != 0 {
		goto aG
	}
	aV = 1
aH:
	if aV != 0 {
		goto aI
	}
	bo = s
aJ:
	dh = m.G1
	if dh == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dr = m.G1
	if dr == 1 {
		n = h
		o = k
		p = l
		t = T
		q = 2
		goto a
	}
	U = bq
	goto K
ay:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 12
	c1 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	eX = *(*float64)(unsafe.Add(a, uint32(aS)+4))
	E = c2
	ar = eX
	goto az
h:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aX
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = E
	*(*float64)(unsafe.Add(a, uint32(aY)+4)) = bp
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	bq = float64(0)
	goto g
aA:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	ae = c9
	goto aB
aC:
	m.StepsLeft = b - 1
	eY = Fn3301(m, E)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		bp = ar
		aX = 0
		goto h
	}
	s = eY
	goto aD
aE:
	aU = E
	goto aF
aG:
	aV = dc
	goto aH
aI:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(ae == 1) != 0 {
		goto aL
	}
aM:
	dg = m.G1
	if dg != 0 {
		goto aN
	}
	if base.F64_lt(s, float64(0)) != 0 {
		goto aO
	}
	bm = math.Float64frombits(uint64(0x7ff0000000000000))
aP:
	bn = bm
aQ:
	bo = bn
	goto aJ
aL:
	m.StepsLeft = b - 1
	Fn4006(m, 16883574, 0)
	a = m.M
	b = m.StepsLeft
	aW = 1
	df = m.G1
	if df == aW {
		bp = s
		aX = aW
		goto h
	}
	goto aM
aN:
	bn = s
	goto aQ
aO:
	bm = math.Float64frombits(uint64(0xfff0000000000000))
	goto aP
aK:
	bq = bo
	goto g
L:
	F = 0
	dt = m.G1
	if dt == 2 {
		goto aR
	}
	as = U
	aZ = F
	a0 = F
	a1 = F
aS:
	dB = m.G1
	if dB == 2 {
		goto aT
	}
	af = F
aU:
	dI = m.G1
	if dI == 0 {
		goto aV
	}
	H = aZ
	I = a0
	ah = a1
aW:
	dL = m.G1
	a3 = 0
	if base.B2i32(dL == a3)|base.B2i32(af == a3) != 0 {
		goto aX
	}
	e = H
aY:
	dO = m.G1
	if dO == 0 {
		goto aZ
	}
	ai = I
a0:
	dP = m.G1
	if dP == 0 {
		goto a1
	}
a2:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(af == 1) != 0 {
		goto a3
	}
c:
	dT = m.G1
	if dT == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d3 = m.G1
	if d3 == 1 {
		n = h
		o = k
		p = l
		t = U
		q = 3
		goto a
	}
	aj = a8
	goto M
aR:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 20
	dx = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dx)))
	eZ = *(*float64)(unsafe.Add(a, uint32(G)))
	dy = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(G)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	as = eZ
	aZ = dA
	a0 = dy
	a1 = dz
	goto aS
j:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = a7
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*float64)(unsafe.Add(a, uint32(J))) = as
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ah
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 20
	a8 = 0
	goto i
aT:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	af = dH
	goto aU
aV:
	dJ = m.G0
	ag = dJ - 16
	m.G0 = ag
	a2 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = a2
	dK = *(*int32)(unsafe.Add(a, _consts[67]))
	H = a2
	I = dK
	ah = ag
	goto aW
aX:
	m.StepsLeft = b - 1
	dM = Fn4462(m, H, I, 4, 20)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		a5 = H
		a6 = I
		a7 = 0
		goto j
	}
	e = dM
	goto aY
aZ:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = as
	ai = base.B2i32(e == 0)
	goto a0
a1:
	if ai != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dQ&8 != 0 {
		goto c
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn8431(m, e)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	dS = m.G1
	if dS == a4 {
		a5 = e
		a6 = ai
		a7 = a4
		goto j
	}
	goto c
a4:
	m.G0 = ah + 16
	a8 = e
	goto i
N:
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	m.StepsLeft = b
	return 4
P:
	m.StepsLeft = b - 1
	e0 = Fn6115(m, c)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		n = K
		o = k
		p = l
		t = at
		q = 4
		goto a
	}
	au = e0
	goto Q
R:
	L = 0
	d8 = m.G1
	if d8 == 2 {
		goto a5
	}
	av = au
	a9 = L
	ba = L
	bb = L
a6:
	eg = m.G1
	if eg == 2 {
		goto a7
	}
	ak = L
a8:
	en = m.G1
	if en == 0 {
		goto a9
	}
	O = a9
	P = ba
	am = bb
ba:
	eq = m.G1
	bd = 0
	if base.B2i32(eq == bd)|base.B2i32(ak == bd) != 0 {
		goto bb
	}
	f = O
bc:
	et = m.G1
	if et == 0 {
		goto bd
	}
	an = P
be:
	eu = m.G1
	if eu == 0 {
		goto bf
	}
bg:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(ak == 1) != 0 {
		goto bh
	}
d:
	ey = m.G1
	if ey == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eI = m.G1
	if eI == 1 {
		n = K
		o = k
		p = l
		t = au
		q = 5
		goto a
	}
	ao = bi
	goto S
a5:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 20
	ec = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ec)))
	e1 = *(*float64)(unsafe.Add(a, uint32(N)))
	ed = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(N)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(N)+8))
	av = e1
	a9 = ef
	ba = ed
	bb = ee
	goto a6
l:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = bh
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*float64)(unsafe.Add(a, uint32(Q))) = av
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = am
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 20
	bi = 0
	goto k
a7:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	ak = em
	goto a8
a9:
	eo = m.G0
	al = eo - 16
	m.G0 = al
	bc = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bc
	ep = *(*int32)(unsafe.Add(a, _consts[67]))
	O = bc
	P = ep
	am = al
	goto ba
bb:
	m.StepsLeft = b - 1
	er = Fn4462(m, O, P, 4, 20)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		bf = O
		bg = P
		bh = 0
		goto l
	}
	f = er
	goto bc
bd:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = av
	an = base.B2i32(f == 0)
	goto be
bf:
	if an != 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ev&8 != 0 {
		goto d
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn8431(m, f)
	a = m.M
	b = m.StepsLeft
	be = 1
	ex = m.G1
	if ex == be {
		bf = f
		bg = an
		bh = be
		goto l
	}
	goto d
bi:
	m.G0 = am + 16
	bi = f
	goto k
T:
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	m.StepsLeft = b
	return 4
V:
	bk = bj
	goto W
Y:
	m.StepsLeft = b
	return bl
}
func Fn6182(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, t, u, v, w, x, y, z, c, A, B, C, D, E, F, G int32
	var l, H, I, J, n, o, K, L, N, i, j, O, P, Q, R, g int32
	var h, S, T, U, V, W, e, f, X, Y, p, Z, aa, ab, ac, ad int32
	var k, ae, q, r, af, ag, ah, ai, aj, ak, al, s, am, an, ao, ap int32
	var aq int32
	b = l1
	t = m.G1
	if t == 2 {
		goto a
	}
	c = l0
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	l = 0
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	k = c
f:
	ae = m.G1
	q = 0
	if base.B2i32(ae == q)|base.B2i32(l == q) != 0 {
		goto g
	}
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	c = z
	goto b
j:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = r
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + s
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = k
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + s
	m.StepsLeft = d
	return 0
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
e:
	if uint32(b) <= 127 {
		goto k
	}
	if uint32(b) <= 2047 {
		goto l
	}
	if uint32(b) <= 65535 {
		goto m
	}
	if uint32(b) <= 2097151 {
		goto n
	}
	if uint32(b) <= 67108863 {
		goto o
	}
	if 0 <= b {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, _consts[68]))
	k = ad
	goto f
k:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	m.StepsLeft = d
	return 1
l:
	I = b&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(I)
	J = int32(uint32(b)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(J)
	m.StepsLeft = d
	return 2
m:
	n = 63
	o = 128
	K = b&n | o
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(K)
	L = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(L)
	N = int32(uint32(b)>>6)&n | o
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(N)
	m.StepsLeft = d
	return 3
n:
	i = 63
	j = 128
	O = b&i | j
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(O)
	P = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(P)
	Q = int32(uint32(b)>>6)&i | j
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(Q)
	R = int32(uint32(b)>>12)&i | j
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(R)
	m.StepsLeft = d
	return 4
o:
	g = 63
	h = 128
	S = b&g | h
	*(*uint8)(unsafe.Add(a, uint32(c+4))) = uint8(S)
	T = int32(uint32(b)>>24) | 248
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(T)
	U = int32(uint32(b)>>6)&g | h
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(U)
	V = int32(uint32(b)>>12)&g | h
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(V)
	W = int32(uint32(b)>>18)&g | h
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(W)
	m.StepsLeft = d
	return 5
p:
	e = 63
	f = 128
	X = b&e | f
	*(*uint8)(unsafe.Add(a, uint32(c+5))) = uint8(X)
	Y = int32(uint32(b)>>30) | 252
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Y)
	p = 6
	Z = int32(uint32(b)>>(uint(p)%32))&e | f
	*(*uint8)(unsafe.Add(a, uint32(c+4))) = uint8(Z)
	aa = int32(uint32(b)>>12)&e | f
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(aa)
	ab = int32(uint32(b)>>18)&e | f
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(ab)
	ac = int32(uint32(b)>>24)&e | f
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(ac)
	m.StepsLeft = d
	return p
g:
	r = 0
	m.StepsLeft = d - 1
	Fn3993(m, k, 16884232, r)
	a = m.M
	d = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6199(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bh, bi, bj, bk, bl, e, bm, bn, bo, bp, bq, br, bs, bt, aC int32
	var c, aD, p, f, g, h, i, bu, bv, bw, bx, by, bz, bA, w, bB int32
	var bC, aE, x, j, bD, aF, aG, aq, bE, aH, K, bF, bG, bH, bI, bJ int32
	var L, bK, bL, bM, bN, d, aI, aJ, N, bO, bP, bQ, bR, bS, bT, bU int32
	var q, bV, bW, aK, bX, y, r, bY, aL, bZ, aM, b0, b1, s, b2, aN int32
	var b3, ar, aO, as, O, b4, b5, aP, b6, P, b7, Q, at, b8, b9, ca int32
	var z, A, cb, cc, cd, R, ce, cf, cg, ch, aQ, aR, aS, ci, cj, au int32
	var ck, cl, cm, B, C, D, E, cn, co, cp, cq, cr, cs, S, ct, cu int32
	var cv, aT, cw, aU, cx, aV, aW, F, n, cy, aX, cz, aY, cA, cB, cC int32
	var cD, cE, aZ, cF, cG, T, a0, cH, av, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, a1, cQ, cR, aw, cS, a2, cT, cU, ax, cV, cW, cX, cY, cZ, c0 int32
	var a3, c1, c2, c3, a4, a5, c4, U, c5, ay, c6, c7, a6, V, o, t int32
	var u, c8, a7, c9, da, db, dc, dd, G, de, df, dg, dh, di, W, az int32
	var aA, X, a8, dj, dk, dl, dm, dn, do, dp, a9, dq, dr, aB, ds, ba int32
	var dt, du, bb, dv, dw, dx, dy, dz, dA, dB, H, dC, dD, dE, bc, dF int32
	var v, dG, I, dH, dI, dJ, dK, bd, dL, be, bf, bg, Y, J, Z, aa int32
	var ab, ac, dM, ad, ae, af, ag, ah, ai, dN, dO, dP, aj, ak, al, am int32
	var an, ao, ap, dQ, dR, dS, dT, dU, dV, k, dW, dX, dY int32
	l = 0
	bh = m.G1
	if bh == 2 {
		goto j
	}
	aC = l0
	c = l1
	aD = l
	p = l
	f = l
	g = l
	h = l
	i = l
k:
	bu = m.G1
	if bu == 2 {
		goto l
	}
	w = l
m:
	bB = m.G1
	if bB == 0 {
		goto n
	}
	x = aC
	j = aD
o:
	bD = m.G1
	if bD == 0 {
		goto p
	}
	aq = x
q:
	bE = m.G1
	aH = 0
	if base.B2i32(bE == aH)|base.B2i32(w == aH) != 0 {
		goto r
	}
	aU = aq
s:
	cx = m.G1
	if cx == 0 {
		goto t
	}
	F = aU
	n = p
u:
	cy = m.G1
	if F != 0 {
		goto v
	}
	aX = 1
w:
	if aX == 0 {
		Y = F
		J = n
		Z = f
		aa = g
		ab = h
		ac = i
		goto c
	}
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(w == 1) != 0 {
		goto x
	}
	U = f
y:
	c5 = m.G1
	if c5 == 0 {
		goto z
	}
	V = F
	o = g
	t = h
	u = i
A:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(w == 2) != 0 {
		goto B
	}
	v = V
C:
	dG = m.G1
	if dG == 0 {
		goto D
	}
	bf = n
	bg = U
E:
	Y = v
	J = bf
	Z = bg
	aa = o
	ab = t
	ac = u
c:
	dM = m.G1
	if dM == 0 {
		goto F
	}
	ad = Y
	ae = J
	af = Z
	ag = aa
	ah = ab
	ai = ac
d:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(w == 3) != 0 {
		goto G
	}
H:
	dP = m.G1
	if dP == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 32
	bl = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	br = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = bm
	c = bt
	aD = bn
	p = bo
	f = bp
	g = bq
	h = br
	i = bs
	goto k
b:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = ap
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ao
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 32
	m.StepsLeft = b
	return 0
l:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	w = bA
	goto m
n:
	bC = m.G0
	aE = bC - 16
	m.G0 = aE
	x = base.B2i32(c == 0)
	j = aE
	goto o
p:
	if x != 0 {
		ad = x
		ae = p
		af = f
		ag = g
		ah = h
		ai = i
		goto d
	}
	if c&3 != 0 {
		ad = x
		ae = p
		af = f
		ag = g
		ah = h
		ai = i
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = base.B2i32(aF&31 != 5)
	if aF&31 != 5 {
		ad = aG
		ae = p
		af = f
		ag = g
		ah = h
		ai = i
		goto d
	}
	aq = aG
	goto q
r:
	K = 0
	bF = m.G1
	if bF == 2 {
		goto J
	}
	d = c
	aI = K
	aJ = K
	N = K
K:
	bO = m.G1
	if bO == 2 {
		goto L
	}
	q = K
M:
	bV = m.G1
	if bV == 0 {
		goto N
	}
	y = aI
	r = aJ
O:
	bY = m.G1
	if y != 0 {
		goto P
	}
	aL = 1
Q:
	if aL != 0 {
		goto R
	}
	as = y
	O = N
S:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(q == 1) != 0 {
		goto T
	}
	P = as
U:
	b7 = m.G1
	if b7 == 0 {
		goto V
	}
	Q = P
	at = O
e:
	b8 = m.G1
	if b8 == 0 {
		goto W
	}
	z = Q
	A = at
X:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(q == 2) != 0 {
		goto Y
	}
	R = d
Z:
	ce = m.G1
	if ce == 0 {
		goto aa
	}
ab:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(q == 3) != 0 {
		goto ac
	}
ad:
	ch = m.G1
	if ch == 0 {
		goto ae
	}
	aQ = R
	aR = z
	aS = A
af:
	ci = m.G1
	if ci == 0 {
		goto ag
	}
	au = aQ
ah:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(q == 4) != 0 {
		goto ai
	}
aj:
	cm = m.G1
	if cm == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cw = m.G1
	if cw == 1 {
		aj = aq
		ak = p
		al = f
		am = g
		an = h
		ao = i
		ap = 0
		goto b
	}
	aU = aT
	goto s
J:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	bL = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d = bK
	aI = bN
	aJ = bL
	N = bM
	goto K
a:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = E
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(S))) = B
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = D
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	aT = 0
	goto f
L:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	q = bU
	goto M
N:
	bW = m.G0
	aK = bW - 16
	m.G0 = aK
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	y = base.B2i32(uint32(bX&532676608) < 12582912)
	r = aK
	goto O
P:
	aL = bY
	goto Q
R:
	bZ = m.G1
	aM = 0
	if base.B2i32(bZ == aM)|base.B2i32(q == aM) != 0 {
		goto al
	}
	s = y
am:
	b2 = m.G1
	if b2 == 0 {
		goto an
	}
	aO = N
ao:
	as = s
	O = aO
	goto S
al:
	m.StepsLeft = b - 1
	b0 = Fn4285(m, d)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		B = d
		C = y
		D = N
		E = 0
		goto a
	}
	s = b0
	goto am
an:
	aN = *(*int32)(unsafe.Add(a, uint32(s+12)))
	b3 = base.B2i32(aN != 1)
	if aN != 1 {
		Q = s
		at = b3
		goto e
	}
	m.StepsLeft = b - 1
	ar = Fn3565(m, s)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		Q = s
		at = ar
		goto e
	}
	aO = ar
	goto ao
T:
	m.StepsLeft = b - 1
	b5 = Fn7615(m, d)
	a = m.M
	b = m.StepsLeft
	aP = 1
	b6 = m.G1
	if b6 == aP {
		B = d
		C = as
		D = O
		E = aP
		goto a
	}
	P = b5
	goto U
V:
	if P == 0 {
		aQ = d
		aR = P
		aS = O
		goto af
	}
	m.G0 = r + 16
	aT = d
	goto f
W:
	b9 = *(*int32)(unsafe.Add(a, _consts[69]))
	ca = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	z = ca
	A = b9
	goto X
Y:
	m.StepsLeft = b - 1
	cc = Fn7660(m, d)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		B = d
		C = z
		D = A
		E = 2
		goto a
	}
	R = cc
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(r))) = z
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3993(m, A, 16997357, r)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		B = R
		C = z
		D = A
		E = 3
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	cj = *(*int32)(unsafe.Add(a, _consts[13]))
	au = cj
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3993(m, au, 16868077, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		B = au
		C = aR
		D = aS
		E = 4
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aV
	aW = 0
	F = base.B2i32(aV <= aW)
	n = aW
	goto u
v:
	aX = cy
	goto w
x:
	aY = 0
	cA = m.G1
	if cA == 2 {
		goto ap
	}
	T = c
	a0 = aY
aq:
	cH = m.G1
	if cH != 0 {
		goto ar
	}
	av = 0
as:
	cI = m.G1
	cJ = m.G1
	if cJ == 2 {
		goto at
	}
	a1 = aY
au:
	if base.B2i32(cI == 0)|base.B2i32(a1 == 0) != 0 {
		goto av
	}
	aw = T
aw:
	cS = m.G1
	if cS == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a5 = 1
	c4 = m.G1
	if c4 == a5 {
		aj = F
		ak = n
		al = f
		am = g
		an = h
		ao = i
		ap = a5
		goto b
	}
	U = a4
	goto y
ay:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = T
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = av
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 8
	a4 = 0
	goto g
ap:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 8
	cE = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cG = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	T = cF
	a0 = cG
	goto aq
ar:
	av = a0
	goto as
at:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	a1 = cP
	goto au
av:
	m.StepsLeft = b - 1
	cQ = Fn3568(m, T)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto ay
	}
	aw = cQ
	goto aw
ax:
	if aw < 0 {
		ax = av
		goto h
	}
	a2 = aw & 16777215
	cT = *(*int32)(unsafe.Add(a, _consts[36]))
	if cT <= a2 {
		ax = 0
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(a2<<4)+uint32(_consts[37])))
	ax = cU
h:
	a4 = ax
	goto g
z:
	ay = c + 16
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c6&32 != 0 {
		goto az
	}
	a6 = ay
aA:
	V = a6
	o = ay
	t = j + 12
	u = j + 8
	goto A
az:
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	a6 = c7
	goto aA
B:
	a7 = 0
	c9 = m.G1
	if c9 == 2 {
		goto aB
	}
	W = V
	az = t
	aA = u
	X = U
	a8 = a7
aC:
	dj = m.G1
	if dj == 2 {
		goto aD
	}
	a9 = a7
aE:
	dq = m.G1
	if dq == 0 {
		goto aF
	}
	aB = a8
aG:
	ds = m.G1
	ba = 0
	if base.B2i32(ds == ba)|base.B2i32(a9 == ba) != 0 {
		goto aH
	}
	bb = W
aI:
	dv = m.G1
	if dv == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dF = m.G1
	if dF == 1 {
		aj = V
		ak = n
		al = U
		am = o
		an = t
		ao = u
		ap = 2
		goto b
	}
	v = bc
	goto C
aB:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 20
	dd = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(G)))
	df = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(G)+12))
	di = *(*int32)(unsafe.Add(a, uint32(G)+16))
	W = de
	az = df
	aA = dg
	X = dh
	a8 = di
	goto aC
aK:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(H))) = W
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aB
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 20
	bc = 0
	goto i
aD:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	a9 = dp
	goto aE
aF:
	m.StepsLeft = b - 1
	dr = Fn3564(m, X)
	a = m.M
	b = m.StepsLeft
	aB = base.B2i32(2 < uint32(dr))
	goto aG
aH:
	m.StepsLeft = b - 1
	dt = Fn4312(m, W, az, aA, aB, X)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto aK
	}
	bb = dt
	goto aI
aJ:
	bc = bb
	goto i
D:
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if I <= 0 {
		Y = v
		J = n
		Z = I
		aa = o
		ab = t
		ac = u
		goto c
	}
	if I == 1 {
		goto aL
	}
aM:
	dI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dJ&32 != 0 {
		goto aN
	}
	bd = o
aO:
	dL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(dI+v) < uint32(bd+dL) {
		goto aP
	}
	be = 0
aQ:
	bf = be
	bg = I
	goto E
aL:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if dH == 47 {
		Y = v
		J = n
		Z = I
		aa = o
		ab = t
		ac = u
		goto c
	}
	goto aM
aN:
	dK = *(*int32)(unsafe.Add(a, uint32(o)))
	bd = dK
	goto aO
aP:
	be = 6
	goto aQ
F:
	m.G0 = j + 16
	m.StepsLeft = b
	return J
G:
	m.StepsLeft = b - 1
	Fn3996(m, c, 5)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		aj = ad
		ak = ae
		al = af
		am = ag
		an = ah
		ao = ai
		ap = 3
		goto b
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, J, K, L, N, O, d, P, Q, R, S, T, U, V, W, X int32
	var g, h, q, i, f, k, l, n, v, Y, Z, aa, ab, ac, ad, ae int32
	var r, af, ag, o, w, ah, x, s, ai, aj, t, ak, al, p, am, an int32
	var y, ao, b, ap, z, A, aq, ar, j, B, C, D, E, as, F, G int32
	var H, at, au, av, aw, ax, ay, e, az, aA, aB int32
	var I, aC, aD, aE, aF, aG, aH, aI, aJ int64
	u = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	g = l0
	h = l1
	q = l2
	i = l3
	f = l4
	k = l5
	l = l6
	n = l7
	v = u
c:
	Y = m.G1
	if Y == 2 {
		goto d
	}
	r = u
e:
	af = m.G1
	ag = m.G1
	if ag != 0 {
		goto f
	}
	o = base.B2i32(h == 0)
g:
	if o != 0 {
		goto h
	}
	w = 1
i:
	if w != 0 {
		goto j
	}
	E = i
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 36
	O = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = *(*int32)(unsafe.Add(a, uint32(d)+20))
	U = *(*int32)(unsafe.Add(a, uint32(d)+24))
	V = *(*int32)(unsafe.Add(a, uint32(d)+28))
	W = *(*int32)(unsafe.Add(a, uint32(d)+32))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = P
	h = X
	q = Q
	i = R
	f = S
	k = T
	l = U
	n = V
	v = W
	goto c
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = H
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 36
	m.StepsLeft = c
	return 0
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	r = ae
	goto e
f:
	o = v
	goto g
h:
	w = af
	goto i
j:
	ah = m.G1
	x = 0
	if base.B2i32(ah == x)|base.B2i32(r == x) != 0 {
		goto m
	}
	t = o
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
	p = h
p:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(r == 1) != 0 {
		goto q
	}
	b = p
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
	D = i
t:
	E = D
	goto k
m:
	s = 1
	m.StepsLeft = c - 1
	ai = Fn6225(m, g, h, s, f, s)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == s {
		F = h
		G = o
		H = 0
		goto a
	}
	t = ai
	goto n
o:
	al = *(*int32)(unsafe.Add(a, uint32(g+204)))
	p = al
	goto p
q:
	m.StepsLeft = c - 1
	an = Fn5868(m, p, 2, 84)
	a = m.M
	c = m.StepsLeft
	y = 1
	ao = m.G1
	if ao == y {
		F = p
		G = t
		H = y
		goto a
	}
	b = an
	goto r
s:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = I
	*(*int64)(unsafe.Add(a, uint32(b+12))) = I
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 512
	aC = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = aD
	*(*int32)(unsafe.Add(a, uint32(b+32))) = i
	*(*int32)(unsafe.Add(a, uint32(b+28))) = q
	*(*int32)(unsafe.Add(a, uint32(b+24))) = t
	z = g + 208
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = A
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq&32767 | ar<<15
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b+44))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b+52))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b+60))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b+68))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b+76))) = aJ
	j = b
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B&32512 != 4608 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if C != 0 {
		j = C
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(j))) = B | 128
	D = j
	goto t
l:
	m.StepsLeft = c
	return E
}
func Fn6224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, J, K, L, N, O, d, P, Q, R, S, T, U, V, W, X int32
	var g, h, q, i, f, k, l, n, v, Y, Z, aa, ab, ac, ad, ae int32
	var r, af, ag, o, w, ah, x, s, ai, aj, t, ak, al, p, am, an int32
	var y, ao, b, ap, z, A, aq, ar, j, B, C, D, E, as, F, G int32
	var H, at, au, av, aw, ax, ay, e, az, aA, aB int32
	var I, aC, aD, aE, aF, aG, aH, aI, aJ int64
	u = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	g = l0
	h = l1
	q = l2
	i = l3
	f = l4
	k = l5
	l = l6
	n = l7
	v = u
c:
	Y = m.G1
	if Y == 2 {
		goto d
	}
	r = u
e:
	af = m.G1
	ag = m.G1
	if ag != 0 {
		goto f
	}
	o = base.B2i32(h == 0)
g:
	if o != 0 {
		goto h
	}
	w = 1
i:
	if w != 0 {
		goto j
	}
	E = i
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 36
	O = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = *(*int32)(unsafe.Add(a, uint32(d)+20))
	U = *(*int32)(unsafe.Add(a, uint32(d)+24))
	V = *(*int32)(unsafe.Add(a, uint32(d)+28))
	W = *(*int32)(unsafe.Add(a, uint32(d)+32))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = P
	h = X
	q = Q
	i = R
	f = S
	k = T
	l = U
	n = V
	v = W
	goto c
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = H
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 36
	m.StepsLeft = c
	return 0
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	r = ae
	goto e
f:
	o = v
	goto g
h:
	w = af
	goto i
j:
	ah = m.G1
	x = 0
	if base.B2i32(ah == x)|base.B2i32(r == x) != 0 {
		goto m
	}
	t = o
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
	p = h
p:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(r == 1) != 0 {
		goto q
	}
	b = p
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
	D = i
t:
	E = D
	goto k
m:
	s = 1
	m.StepsLeft = c - 1
	ai = Fn6225(m, g, h, s, f, s)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == s {
		F = h
		G = o
		H = 0
		goto a
	}
	t = ai
	goto n
o:
	al = *(*int32)(unsafe.Add(a, uint32(g+204)))
	p = al
	goto p
q:
	m.StepsLeft = c - 1
	an = Fn5868(m, p, 3, 84)
	a = m.M
	c = m.StepsLeft
	y = 1
	ao = m.G1
	if ao == y {
		F = p
		G = t
		H = y
		goto a
	}
	b = an
	goto r
s:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = I
	*(*int64)(unsafe.Add(a, uint32(b+12))) = I
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 768
	aC = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = aD
	*(*int32)(unsafe.Add(a, uint32(b+32))) = i
	*(*int32)(unsafe.Add(a, uint32(b+28))) = q
	*(*int32)(unsafe.Add(a, uint32(b+24))) = t
	z = g + 208
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = A
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq&32767 | ar<<15
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b+44))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b+52))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b+60))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b+68))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b+76))) = aJ
	j = b
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B&32512 != 4608 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if C != 0 {
		j = C
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(j))) = B | 128
	D = j
	goto t
l:
	m.StepsLeft = c
	return E
}
func Fn6242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var z, S, T, A, B, U, V, g, j, C, W, k, D, E int64
	var X, Y, Z, aa, ab, e, ac, ad, ae, af, ag, ah, h, q, r, l int32
	var s, t, ai, aj, ak, al, am, an, ao, u, ap, i, aq, F, G, ar int32
	var n, v, o, as, H, at, au, b, av, w, I, aw, J, ax, p, x int32
	var y, ay, az, K, aA, c, aB, L, aC, N, O, P, Q, R, aD, aE int32
	var aF, aG, aH, aI, f, aJ, aK, aL int32
	z = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	h = l0
	q = l1
	r = l2
	l = l3
	s = l4
	t = l5
	A = z
	B = z
d:
	ai = m.G1
	if ai == 2 {
		goto e
	}
	u = 0
f:
	ap = m.G1
	if ap == 0 {
		goto g
	}
	n = r
	v = s
	o = t
	g = A
	j = B
h:
	as = m.G1
	H = 0
	if base.B2i32(as == H)|base.B2i32(u == H) != 0 {
		goto i
	}
	b = n
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	p = h
	x = l
	y = o
	k = g
l:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(u == 1) != 0 {
		goto m
	}
	c = y
n:
	aB = m.G1
	if aB == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 40
	ab = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+20))
	S = *(*int64)(unsafe.Add(a, uint32(e)+24))
	T = *(*int64)(unsafe.Add(a, uint32(e)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = ac
	q = ah
	r = ad
	l = ae
	s = af
	t = ag
	A = S
	B = T
	goto d
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = R
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = j
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 40
	m.StepsLeft = d
	return 0
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	u = ao
	goto f
g:
	U = *(*int64)(unsafe.Add(a, uint32(t+8)))
	V = *(*int64)(unsafe.Add(a, uint32(s)))
	i = r
p:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if i == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if aq&32512 != 4608 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if F != 0 {
		i = F
		goto p
	}
b:
	G = h + 204
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	n = ar
	v = G
	o = i
	g = V
	j = U
	goto h
i:
	m.StepsLeft = d - 1
	at = Fn5868(m, n, 20, 40)
	a = m.M
	d = m.StepsLeft
	au = m.G1
	if au == 1 {
		N = h
		O = n
		P = l
		Q = o
		E = g
		R = 0
		goto a
	}
	b = at
	goto j
k:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = C
	*(*int64)(unsafe.Add(a, uint32(b+12))) = C
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 5120
	*(*int64)(unsafe.Add(a, uint32(b+12))) = j
	*(*int64)(unsafe.Add(a, uint32(b+4))) = g
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+32))) = o
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 0
	w = h + 208
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = I
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw&32767 | base.I32_wrap_i64(g)<<15
	J = I + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = J
	W = *(*int64)(unsafe.Add(a, uint32(l)))
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	p = w
	x = ax
	y = J
	k = W
	goto l
m:
	m.StepsLeft = d - 1
	az = Fn5868(m, x, 19, 36)
	a = m.M
	d = m.StepsLeft
	K = 1
	aA = m.G1
	if aA == K {
		N = p
		O = b
		P = x
		Q = y
		E = k
		R = K
		goto a
	}
	c = az
	goto n
o:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = D
	*(*int64)(unsafe.Add(a, uint32(c+12))) = D
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 4864
	*(*int64)(unsafe.Add(a, uint32(c+12))) = j
	*(*int64)(unsafe.Add(a, uint32(c+4))) = k
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = b
	*(*int32)(unsafe.Add(a, uint32(c+24))) = q
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = L
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aC&32767 | base.I32_wrap_i64(k)<<15
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 1
	m.StepsLeft = d
	return c
}
func Fn6252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var z, av, aw, ax, ay, az, e, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, l, n, o, A, p, g, B, k, C, R, aK, aL, aM, aN, aO int32
	var aP, aQ, D, aR, r, aS, aT, S, T, E, aU, U, j, aV, aW, aX int32
	var aY, aZ, h, a0, a1, a2, a3, a4, a5, a6, a7, a8, c, q, F, s int32
	var G, V, W, X, H, a9, ba, bb, bc, bd, be, bf, I, bg, bh, Y int32
	var bi, bj, bk, Z, aa, bl, bm, t, u, J, K, bn, ab, bo, bp, ac int32
	var bq, ad, br, bs, ae, bt, bu, bv, v, L, N, O, bw, bx, af, by int32
	var ag, bz, ah, ai, aj, ak, al, bA, bB, bC, bD, bE, bF, i, bG, bH int32
	var bI, bJ, w, bK, bL, am, bM, P, Q, x, bN, bO, an, bP, b, bQ int32
	var ao, ap, bR, bS, y, bT, bU, aq, ar, as, at, bV, bW, bX, bY, bZ int32
	var b0, f, b1, b2, b3 int32
	var au, b4, b5, b6, b7 int64
	z = 0
	av = m.G1
	if av == 2 {
		goto e
	}
	l = l0
	n = l1
	o = l2
	A = l3
	p = l4
	g = l5
	B = l6
	k = l7
	C = z
	R = z
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	D = z
h:
	aR = m.G1
	if aR != 0 {
		goto i
	}
	r = base.B2i32(p == 0)
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	E = r
l:
	aU = m.G1
	U = 0
	if base.B2i32(aU == U)|base.B2i32(D == U) != 0 {
		goto m
	}
n:
	w = E
a:
	bK = m.G1
	if bK == 0 {
		goto o
	}
	P = n
	Q = C
	x = w
p:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(D == 1) != 0 {
		goto q
	}
	b = P
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 40
	az = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	l = aA
	n = aB
	o = aC
	A = aD
	p = aE
	g = aF
	B = aG
	k = aH
	C = aJ
	R = aI
	goto f
b:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = at
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ar
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 40
	m.StepsLeft = d
	return 0
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	D = aQ
	goto h
i:
	r = R
	goto j
k:
	if r != 0 {
		w = r
		goto a
	}
	aT = base.B2i32(g == 0)
	if g == 0 {
		w = aT
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	T = base.B2i32(S&32512 != 20224)
	if S&32512 != 20224 {
		w = T
		goto a
	}
	E = T
	goto l
m:
	j = 0
	aV = m.G1
	if aV == 2 {
		goto t
	}
	c = l
	q = j
	F = 16845512
	s = j
	G = j
	V = j
	W = j
	X = j
	H = j
u:
	a9 = m.G1
	if a9 == 2 {
		goto v
	}
	I = j
w:
	bg = m.G1
	if bg == 0 {
		goto x
	}
	t = q
	u = V
	J = W
	K = X
y:
	bn = m.G1
	ab = 0
	if base.B2i32(bn == ab)|base.B2i32(I == ab) != 0 {
		goto z
	}
	ac = t
A:
	bq = m.G1
	if bq == 0 {
		goto B
	}
	v = c
	L = ac
	N = G
	O = H
C:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(I == 1) != 0 {
		goto D
	}
	ag = v
E:
	bz = m.G1
	if bz == 0 {
		goto F
	}
c:
	bJ = m.G1
	if bJ == 1 {
		aq = n
		ar = C
		as = E
		at = 0
		goto b
	}
	goto n
t:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 36
	aZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = a0
	q = a8
	F = a1
	s = a2
	G = a3
	V = a4
	W = a5
	X = a6
	H = a7
	goto u
d:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = al
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ak
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 36
	goto c
v:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	I = bf
	goto w
x:
	bh = m.G0
	Y = bh - 16
	m.G0 = Y
	if q != 0 {
		goto G
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bk = *(*int32)(unsafe.Add(a, uint32(c+36)))
	Z = bj - bk
	aa = c + 144
H:
	bl = *(*int32)(unsafe.Add(a, uint32(aa)))
	bm = *(*int32)(unsafe.Add(a, uint32(c+180)))
	t = bm
	u = Y
	J = Z
	K = bl
	goto y
G:
	bi = *(*int32)(unsafe.Add(a, uint32(q+12)))
	Z = bi
	aa = q + 8
	goto H
z:
	m.StepsLeft = d - 1
	bo = Fn5032(m, t)
	a = m.M
	d = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		ah = c
		ai = t
		aj = G
		ak = H
		al = 0
		goto d
	}
	ac = bo
	goto A
B:
	ad = c + 240
	br = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	bs = br | 4096
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	ae = c + 260
	bt = *(*int32)(unsafe.Add(a, uint32(ae)))
	bu = *(*int32)(unsafe.Add(a, uint32(c+152)))
	bv = *(*int32)(unsafe.Add(a, uint32(c+156)))
	v = bv
	L = ae
	N = bt
	O = bu
	goto C
D:
	m.StepsLeft = d - 1
	bx = Fn3992(m, N, O, K, J, v, F, s)
	a = m.M
	d = m.StepsLeft
	af = 1
	by = m.G1
	if by == af {
		ah = v
		ai = L
		aj = N
		ak = O
		al = af
		goto d
	}
	ag = bx
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(L))) = ag
	m.G0 = u + 16
	goto c
o:
	bL = base.B2i32(n == 150)
	if n == 150 {
		goto I
	}
	am = 36
J:
	bM = *(*int32)(unsafe.Add(a, uint32(l+204)))
	P = bL
	Q = bM
	x = am
	goto p
I:
	am = 40
	goto J
q:
	m.StepsLeft = d - 1
	bO = Fn5868(m, Q, x, 36)
	a = m.M
	d = m.StepsLeft
	an = 1
	bP = m.G1
	if bP == an {
		aq = P
		ar = Q
		as = x
		at = an
		goto b
	}
	b = bO
	goto r
s:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = au
	*(*int64)(unsafe.Add(a, uint32(b+12))) = au
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x << 8 & 32512
	b4 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = b5
	*(*int32)(unsafe.Add(a, uint32(b+32))) = p
	*(*int32)(unsafe.Add(a, uint32(b+28))) = A
	*(*int32)(unsafe.Add(a, uint32(b+24))) = o
	ao = l + 208
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ap
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + 1
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bR&32767 | bS<<15
	if g == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g+28))) = b
	b6 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(g+4))) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(g+12))) = b7
	y = g
L:
	if o != 0 {
		goto M
	}
N:
	m.StepsLeft = d
	return y
K:
	y = b
	goto L
M:
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	bU = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bT&32767 | bU&-32768
	goto N
}
func Fn6351(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bW, bX, bY, bZ, b0, l, b1, b2, b3, b4, b5, b6, b7, n, i int32
	var o, ab, aQ, ac, aR, b8, b9, ca, cb, cc, cd, ce, j, cf, cg, aS int32
	var ch, aT, ad, aU, ci, k, ae, cj, aV, ck, cl, C, cm, H, cn, aW int32
	var co, aX, I, af, cp, p, cq, cr, cs, ct, cu, e, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, c, D, ag, J, ah, aY, aZ, a0, ai, cE, cF int32
	var cG, cH, cI, cJ, cK, aj, cL, cM, a1, cN, cO, cP, a2, a3, cQ, cR int32
	var K, L, ak, al, cS, a4, cT, cU, a5, cV, a6, cW, cX, a7, cY, cZ int32
	var c0, N, am, an, ao, c1, c2, a8, c3, a9, c4, ba, bb, bc, bd, be int32
	var c5, c6, c7, c8, c9, da, f, db, dc, dd, bf, de, ap, aq, df, ar int32
	var dg, dh, di, dj, dk, as, dl, dm, dn, E, bg, bh, do, dp, dq, dr int32
	var ds, dt, du, at, dv, dw, dx, dy, O, P, au, dz, bi, dA, dB, F int32
	var dC, dD, dE, bj, bk, dF, dG, bl, dH, dI, bm, bn, dJ, dK, dL, dM int32
	var dN, dO, av, dP, dQ, dR, bo, dS, Q, dT, dU, dV, y, z, A, dW int32
	var dX, dY, aw, dZ, ax, d0, d1, bp, ay, bq, d2, R, d3, d4, d5, d6 int32
	var d7, d8, br, d9, ea, S, az, eb, ec, ed, ee, ef, eg, eh, ei, bs int32
	var ej, ek, bt, el, em, en, eo, ep, eq, er, bu, es, et, eu, bv, ev int32
	var T, ew, aA, ex, ey, ez, eA, eB, aB, eC, eD, eE, q, bw, bx, eF int32
	var eG, eH, eI, eJ, eK, eL, aC, eM, eN, by, aD, U, eO, eP, V, eQ int32
	var bz, eR, eS, aE, eT, eU, W, eV, bA, eW, eX, aF, eY, bB, bC, bD int32
	var bE, eZ, e0, e1, e2, e3, e4, aG, e5, e6, e7, e8, e9, fa, r, fb int32
	var fc, fd, fe, ff, g, fg, fh, fi, fj, fk, fl, fm, fn, fo, d, G int32
	var aH, X, aI, bF, bG, bH, aJ, fp, fq, fr, fs, ft, fu, fv, aK, fw int32
	var fx, bI, fy, fz, fA, bJ, bK, fB, fC, Y, Z, aL, aM, fD, bL, fE int32
	var fF, bM, fG, bN, fH, fI, bO, fJ, fK, fL, aa, aN, aO, aP, fM, fN int32
	var bP, fO, bQ, fP, bR, bS, bT, bU, bV, fQ, fR, fS, fT, fU, fV, h int32
	var fW, fX, fY, fZ, f0, s, t, u, v, w, f1, f2, f3, f4, f5, f6 int32
	var x, f7, f8, f9 int32
	_ = dG
	B = 0
	bW = m.G1
	if bW == 2 {
		goto m
	}
	n = l0
	i = l1
	o = l2
	ab = B
	aQ = B
	ac = B
	aR = B
n:
	b8 = m.G1
	if b8 == 2 {
		goto o
	}
	j = B
p:
	cf = m.G1
	if cf == 0 {
		goto q
	}
	k = aQ
	ae = aR
r:
	cj = m.G1
	aV = 0
	if base.B2i32(cj == aV)|base.B2i32(j == aV) != 0 {
		goto s
	}
	C = ab
t:
	cm = m.G1
	if cm != 0 {
		goto u
	}
	H = base.B2i32(C == 0)
v:
	cn = m.G1
	if cn == 0 {
		goto w
	}
	I = C
	af = H
x:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
z:
	ap = I
	aq = af
A:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	Q = i
C:
	dT = m.G1
	if dT == 0 {
		goto D
	}
	y = o
	z = ap
	A = aq
E:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
	aw = Q
G:
	dZ = m.G1
	if dZ != 0 {
		goto H
	}
	ax = base.B2i32(aw != 2)
I:
	d0 = m.G1
	if d0 == 0 {
		goto J
	}
	R = ax
K:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(j == 4) != 0 {
		goto L
	}
	T = R
M:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(j == 5) != 0 {
		goto N
	}
O:
	e9 = m.G1
	if e9 == 0 {
		goto P
	}
Q:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
b:
	f0 = m.G1
	if f0 == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
m:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 28
	b0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = b1
	i = b7
	o = b2
	ab = b3
	aQ = b4
	ac = b5
	aR = b6
	goto n
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = w
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = ae
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 28
	m.StepsLeft = b
	return
o:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	j = ce
	goto p
q:
	cg = m.G0
	aS = cg - 32
	m.G0 = aS
	ch = m.G0
	aT = 16
	ad = ch - aT
	m.G0 = ad
	aU = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aU
	ci = *(*int32)(unsafe.Add(a, uint32(aU+76)))
	m.G0 = ad + aT
	k = aS
	ae = ci
	goto r
s:
	m.StepsLeft = b - 1
	ck = Fn6357(m, n, i, o)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		s = i
		t = o
		u = ab
		v = ac
		w = 0
		goto a
	}
	C = ck
	goto t
u:
	H = ac
	goto v
w:
	if H != 0 {
		ap = C
		aq = H
		goto A
	}
	aW = 4
	co = *(*int32)(unsafe.Add(a, uint32(i+aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(co+aW)))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	I = k + 16
	af = aX
	goto x
y:
	p = 0
	cq = m.G1
	if cq == 2 {
		goto U
	}
	c = n
	D = p
	ag = 16977622
	J = I
	ah = p
	aY = p
	aZ = p
	a0 = p
	ai = p
V:
	cE = m.G1
	if cE == 2 {
		goto W
	}
	aj = p
X:
	cL = m.G1
	if cL == 0 {
		goto Y
	}
	K = D
	L = aY
	ak = aZ
	al = a0
Z:
	cS = m.G1
	a4 = 0
	if base.B2i32(cS == a4)|base.B2i32(aj == a4) != 0 {
		goto aa
	}
	a5 = K
ab:
	cV = m.G1
	if cV == 0 {
		goto ac
	}
	N = c
	am = a5
	an = ah
	ao = ai
ad:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(aj == 1) != 0 {
		goto ae
	}
	a9 = N
af:
	c4 = m.G1
	if c4 == 0 {
		goto ag
	}
c:
	bf = 1
	de = m.G1
	if de == bf {
		s = i
		t = o
		u = I
		v = af
		w = bf
		goto a
	}
	goto z
U:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 36
	cu = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = cv
	D = cD
	ag = cw
	J = cx
	ah = cy
	aY = cz
	aZ = cA
	a0 = cB
	ai = cC
	goto V
d:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = be
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bd
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 36
	goto c
W:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aj = cK
	goto X
Y:
	cM = m.G0
	a1 = cM - 16
	m.G0 = a1
	if D != 0 {
		goto ah
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c+40)))
	cP = *(*int32)(unsafe.Add(a, uint32(c+36)))
	a2 = cO - cP
	a3 = c + 144
ai:
	cQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	cR = *(*int32)(unsafe.Add(a, uint32(c+180)))
	K = cR
	L = a1
	ak = a2
	al = cQ
	goto Z
ah:
	cN = *(*int32)(unsafe.Add(a, uint32(D+12)))
	a2 = cN
	a3 = D + 8
	goto ai
aa:
	m.StepsLeft = b - 1
	cT = Fn5032(m, K)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		ba = c
		bb = K
		bc = ah
		bd = ai
		be = 0
		goto d
	}
	a5 = cT
	goto ab
ac:
	a6 = c + 240
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	cX = cW | 4096
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(cX)
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = J
	a7 = c + 260
	cY = *(*int32)(unsafe.Add(a, uint32(a7)))
	cZ = *(*int32)(unsafe.Add(a, uint32(c+152)))
	c0 = *(*int32)(unsafe.Add(a, uint32(c+156)))
	N = c0
	am = a7
	an = cY
	ao = cZ
	goto ad
ae:
	m.StepsLeft = b - 1
	c2 = Fn3992(m, an, ao, al, ak, N, ag, J)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	c3 = m.G1
	if c3 == a8 {
		ba = N
		bb = am
		bc = an
		bd = ao
		be = a8
		goto d
	}
	a9 = c2
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(am))) = a9
	m.G0 = L + 16
	goto c
B:
	ar = 0
	dg = m.G1
	if dg == 2 {
		goto aj
	}
	E = i
	bg = ar
	bh = ar
ak:
	do = m.G1
	if do == 2 {
		goto al
	}
	at = ar
am:
	dv = m.G1
	if dv == 0 {
		goto an
	}
	O = E
	P = bg
	au = bh
ao:
	dz = m.G1
	bi = 0
	if base.B2i32(dz == bi)|base.B2i32(at == bi) != 0 {
		goto ap
	}
	F = O
aq:
	dC = m.G1
	dD = m.G1
	if dD != 0 {
		goto ar
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	bj = dE & 48
as:
	if bj != 0 {
		goto at
	}
	bk = 1
au:
	if bk != 0 {
		goto av
	}
aw:
	dI = m.G1
	if dI == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dS = m.G1
	if dS == 1 {
		s = i
		t = o
		u = ap
		v = aq
		w = 2
		goto a
	}
	Q = bo
	goto C
aj:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(as)))
	dm = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(as)+4))
	E = dl
	bg = dn
	bh = dm
	goto ak
f:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = bn
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bm
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 12
	bo = 0
	goto e
al:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	at = du
	goto am
an:
	dw = *(*int32)(unsafe.Add(a, uint32(E+12)))
	dx = *(*int32)(unsafe.Add(a, uint32(E+8)))
	dy = *(*int32)(unsafe.Add(a, uint32(E+4)))
	O = dy
	P = dw
	au = dx
	goto ao
ap:
	m.StepsLeft = b - 1
	dA = Fn7682(m, P, au, O)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		bm = O
		bn = 0
		goto f
	}
	F = dA
	goto aq
ar:
	bj = P
	goto as
at:
	bk = dC
	goto au
av:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(at == 1) != 0 {
		goto ay
	}
az:
	goto aw
ay:
	m.StepsLeft = b - 1
	dG = Fn7541(m, F)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dH = m.G1
	if dH == bl {
		bm = F
		bn = bl
		goto f
	}
	goto az
ax:
	bo = F
	goto e
D:
	dU = *(*int32)(unsafe.Add(a, uint32(n+148)))
	dV = *(*int32)(unsafe.Add(a, uint32(n+144)))
	y = o & 255
	z = dU
	A = dV
	goto E
F:
	m.StepsLeft = b - 1
	dX = Fn6974(m, Q, y, z, A)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		s = Q
		t = y
		u = z
		v = A
		w = 3
		goto a
	}
	aw = dX
	goto G
H:
	ax = aw
	goto I
J:
	if ax != 0 {
		goto b
	}
	d1 = m.G0
	bp = 16
	ay = d1 - bp
	m.G0 = ay
	bq = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bq
	d2 = *(*int32)(unsafe.Add(a, uint32(bq+76)))
	m.G0 = ay + bp
	R = d2
	goto K
L:
	d4 = m.G1
	if d4 == 2 {
		goto aA
	}
	S = R
	az = 3601
aB:
	eb = m.G1
	ec = m.G1
	if ec == 2 {
		goto aC
	}
	bs = 0
aD:
	if base.B2i32(eb == 0)|base.B2i32(bs == 0) != 0 {
		goto aE
	}
	bt = S
aF:
	el = m.G1
	if el == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ev = m.G1
	if ev == 1 {
		s = R
		t = y
		u = z
		v = A
		w = 4
		goto a
	}
	T = bv
	goto M
aA:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 8
	d8 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(br)))
	ea = *(*int32)(unsafe.Add(a, uint32(br)+4))
	S = d9
	az = ea
	goto aB
aH:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = 0
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = S
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = az
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 8
	bv = 0
	goto g
aC:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bs = ei
	goto aD
aE:
	m.StepsLeft = b - 1
	ej = Fn8485(m, S, az, 2)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto aH
	}
	bt = ej
	goto aF
aG:
	bv = bt
	goto g
N:
	aA = 0
	ex = m.G1
	if ex == 2 {
		goto aI
	}
	q = ae
	bw = aA
	bx = aA
aJ:
	eF = m.G1
	if eF == 2 {
		goto aK
	}
	aC = aA
aL:
	eM = m.G1
	if eM == 0 {
		goto aM
	}
	aD = bw
	U = bx
aN:
	eO = m.G1
	if eO == 0 {
		goto aO
	}
	V = aD
aP:
	eQ = m.G1
	bz = 0
	if base.B2i32(eQ == bz)|base.B2i32(aC == bz) != 0 {
		goto aQ
	}
	aE = V
aR:
	eT = m.G1
	if eT == 0 {
		goto aS
	}
	W = q
aT:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(aC == 1) != 0 {
		goto aU
	}
aV:
	eX = m.G1
	if eX == 0 {
		goto aW
	}
	aF = W
h:
	eY = m.G1
	if eY == 0 {
		goto aX
	}
i:
	e8 = m.G1
	if e8 == 1 {
		s = T
		t = y
		u = z
		v = A
		w = 5
		goto a
	}
	goto O
aI:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 12
	eB = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(aB)))
	eD = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	q = eC
	bw = eE
	bx = eD
	goto aJ
j:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = bE
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bC
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = U
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 12
	goto i
aK:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aC = eL
	goto aL
aM:
	eN = m.G0
	by = eN - 16
	m.G0 = by
	aD = base.B2i32(q == 2)
	U = by
	goto aN
aO:
	if aD != 0 {
		aF = q
		goto h
	}
	eP = *(*int32)(unsafe.Add(a, _consts[70]))
	V = eP
	goto aP
aQ:
	m.StepsLeft = b - 1
	eR = Fn6075(m, q, V)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		bC = q
		bD = V
		bE = 0
		goto j
	}
	aE = eR
	goto aR
aS:
	if aE != 0 {
		aF = q
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, _consts[46]))
	W = eU
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn3993(m, W, 16986983, 0)
	a = m.M
	b = m.StepsLeft
	bA = 1
	eW = m.G1
	if eW == bA {
		bC = W
		bD = aE
		bE = bA
		goto j
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	bB = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(bB+76))) = aF
	m.G0 = U + 16
	goto i
P:
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	goto Q
R:
	r = 0
	fb = m.G1
	if fb == 2 {
		goto aY
	}
	d = n
	G = r
	aH = 16997743
	X = k
	aI = r
	bF = r
	bG = r
	bH = r
	aJ = r
aZ:
	fp = m.G1
	if fp == 2 {
		goto a0
	}
	aK = r
a1:
	fw = m.G1
	if fw == 0 {
		goto a2
	}
	Y = G
	Z = bF
	aL = bG
	aM = bH
a3:
	fD = m.G1
	bL = 0
	if base.B2i32(fD == bL)|base.B2i32(aK == bL) != 0 {
		goto a4
	}
	bM = Y
a5:
	fG = m.G1
	if fG == 0 {
		goto a6
	}
	aa = d
	aN = bM
	aO = aI
	aP = aJ
a7:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(aK == 1) != 0 {
		goto a8
	}
	bQ = aa
a9:
	fP = m.G1
	if fP == 0 {
		goto ba
	}
k:
	fZ = m.G1
	if fZ == 1 {
		s = T
		t = y
		u = z
		v = A
		w = 6
		goto a
	}
	goto b
aY:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 36
	ff = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(g)))
	fh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fl = *(*int32)(unsafe.Add(a, uint32(g)+24))
	fm = *(*int32)(unsafe.Add(a, uint32(g)+28))
	fn = *(*int32)(unsafe.Add(a, uint32(g)+32))
	fo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = fg
	G = fo
	aH = fh
	X = fi
	aI = fj
	bF = fk
	bG = fl
	bH = fm
	aJ = fn
	goto aZ
l:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = bV
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bR
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bT
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aM
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bU
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 36
	goto k
a0:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	aK = fv
	goto a1
a2:
	fx = m.G0
	bI = fx - 16
	m.G0 = bI
	if G != 0 {
		goto bb
	}
	fz = *(*int32)(unsafe.Add(a, uint32(d+40)))
	fA = *(*int32)(unsafe.Add(a, uint32(d+36)))
	bJ = fz - fA
	bK = d + 144
bc:
	fB = *(*int32)(unsafe.Add(a, uint32(bK)))
	fC = *(*int32)(unsafe.Add(a, uint32(d+180)))
	Y = fC
	Z = bI
	aL = bJ
	aM = fB
	goto a3
bb:
	fy = *(*int32)(unsafe.Add(a, uint32(G+12)))
	bJ = fy
	bK = G + 8
	goto bc
a4:
	m.StepsLeft = b - 1
	fE = Fn5032(m, Y)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		bR = d
		bS = Y
		bT = aI
		bU = aJ
		bV = 0
		goto l
	}
	bM = fE
	goto a5
a6:
	bN = d + 240
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	fI = fH | 4096
	*(*uint16)(unsafe.Add(a, uint32(bN))) = uint16(fI)
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = X
	bO = d + 260
	fJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	fK = *(*int32)(unsafe.Add(a, uint32(d+152)))
	fL = *(*int32)(unsafe.Add(a, uint32(d+156)))
	aa = fL
	aN = bO
	aO = fJ
	aP = fK
	goto a7
a8:
	m.StepsLeft = b - 1
	fN = Fn3992(m, aO, aP, aM, aL, aa, aH, X)
	a = m.M
	b = m.StepsLeft
	bP = 1
	fO = m.G1
	if fO == bP {
		bR = aa
		bS = aN
		bT = aO
		bU = aP
		bV = bP
		goto l
	}
	bQ = fN
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(aN))) = bQ
	m.G0 = Z + 16
	goto k
S:
	m.G0 = k + 32
	goto T
}
func Fn6747(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ag, ah, ai, aj, ak, d, al, am, an, ao, ap, aq, t, h, E int32
	var F, u, v, ar, as, at, au, av, aw, ax, w, ay, az, G, H, I int32
	var aA, aB, x, J, K, aC, L, i, j, k, c, aD, N, O, aE, l int32
	var n, o, p, aF, P, aG, aH, y, aI, aJ, aK, Q, z, q, R, aL int32
	var S, aM, aN, aO, aP, T, g, U, A, B, aQ, aR, r, C, aS, aT int32
	var V, aU, W, aV, aW, aX, X, D, aY, Y, aZ, a0, a1, s, a2, Z int32
	var aa, ab, ac, ad, ae, af, a3, a4, a5, a6, a7, a8, e, a9, ba, bb int32
	f = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	t = l0
	h = l1
	E = f
	F = f
	u = f
	v = f
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	w = f
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	i = t
	j = h
	k = E
	c = F
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	l = i
	n = j
	o = k
	p = u
k:
	aF = m.G1
	P = 0
	if base.B2i32(aF == P)|base.B2i32(w == P) != 0 {
		goto l
	}
	y = n
m:
	aI = m.G1
	if aI == 0 {
		goto n
	}
	Q = l
	z = y
	q = o
	R = p
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	g = Q
	U = z
	A = R
	B = v
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	r = q
	C = B
s:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(w == 1) != 0 {
		goto t
	}
	W = r
u:
	aV = m.G1
	if aV == 0 {
		goto v
	}
	X = g
w:
	D = X
b:
	aY = m.G1
	if aY == 0 {
		goto x
	}
y:
	s = D
a:
	a2 = m.G1
	if a2 == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	t = al
	h = aq
	E = am
	F = an
	u = ao
	v = ap
	goto e
c:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = af
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ae
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 24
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
	w = ax
	goto g
h:
	az = m.G0
	G = 16
	H = az - G
	m.G0 = H
	I = h + 20
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(h+G))))
	if aA&1 == 0 {
		goto A
	}
	x = I
B:
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	K = *(*int32)(unsafe.Add(a, uint32(t+28)))
	if K != 0 {
		goto C
	}
	L = 0
D:
	i = base.B2i32(L != J)
	j = J
	k = x
	c = H
	goto i
A:
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	x = aB
	goto B
C:
	aC = *(*int32)(unsafe.Add(a, uint32(K+12)))
	L = aC
	goto D
j:
	if i != 0 {
		Q = i
		z = j
		q = k
		R = u
		goto o
	}
	N = 1
	O = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if O == 0 {
		s = N
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k+4)))
	l = N
	n = O
	o = aE
	p = c + 8
	goto k
l:
	m.StepsLeft = b - 1
	aG = Fn7464(m, n, o, p)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		aa = l
		ab = n
		ac = o
		ad = p
		ae = v
		af = 0
		goto c
	}
	y = aG
	goto m
n:
	if y == 0 {
		s = l
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+8))))
	s = aK
	goto a
p:
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	if S != 0 {
		goto E
	}
F:
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	T = *(*int32)(unsafe.Add(a, uint32(aP+84)))
	g = 1
	U = z - -64
	A = T
	B = base.B2i32(T == 0)
	goto q
E:
	aM = *(*int32)(unsafe.Add(a, uint32(S+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(aN+320))) = uint8(aO)
	goto F
r:
	if B != 0 {
		D = g
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = aR
	C = c + 12
	goto s
t:
	m.StepsLeft = b - 1
	aT = Fn7464(m, A, r, C)
	a = m.M
	b = m.StepsLeft
	V = 1
	aU = m.G1
	if aU == V {
		aa = g
		ab = U
		ac = r
		ad = A
		ae = C
		af = V
		goto c
	}
	W = aT
	goto u
v:
	if W == 0 {
		D = g
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+8))))
	X = aX
	goto w
x:
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	if Y != 0 {
		goto G
	}
H:
	goto y
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(a0+320))) = uint8(a1)
	goto H
z:
	m.G0 = c + 16
	if s&1 != 0 {
		goto I
	}
	Z = 0
J:
	m.StepsLeft = b
	return Z
I:
	Z = 6
	goto J
}
func Fn6771(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ab, ac, ad, ae, af, g, ag, ah, ai, aj, ak, al, l, N, O int32
	var P, n, o, am, an, ao, ap, aq, ar, as, p, at, au, Q, av, aw int32
	var G, R, c, d, h, i, ax, ay, az, S, T, H, e, s, j, aA int32
	var t, I, J, aB, U, aC, aD, V, aE, W, aF, K, X, aG, Y, Z int32
	var L, q, u, aH, aI, aa, aJ, v, aK, aL, aM, r, w, x, y, z int32
	var aN, aO, aP, A, B, C, D, E, F, aQ, aR, aS, aT, aU, aV, k int32
	var aW, aX, aY int32
	f = 0
	ab = m.G1
	if ab == 2 {
		goto c
	}
	l = l0
	N = f
	O = f
	P = f
	n = f
	o = f
d:
	am = m.G1
	if am == 2 {
		goto e
	}
	p = f
f:
	at = m.G1
	if at == 0 {
		goto g
	}
	c = l
	d = N
	h = O
	i = P
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	H = h
	e = i
	s = n
	j = o
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	J = H
l:
	aB = m.G1
	U = 0
	if base.B2i32(aB == U)|base.B2i32(p == U) != 0 {
		goto m
	}
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
	V = J
p:
	aE = m.G1
	if aE == 0 {
		goto q
	}
	L = c
	q = V
	u = s
r:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
	v = L
t:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(p == 2) != 0 {
		goto u
	}
v:
	aM = m.G1
	if aM == 0 {
		goto w
	}
	r = v
	w = q
	x = e
	y = u
	z = j
b:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(p == 3) != 0 {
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
c:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 24
	af = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+20))
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = ag
	N = al
	O = ah
	P = ai
	n = aj
	o = ak
	goto d
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = F
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = E
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 24
	m.StepsLeft = b
	return 0
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	p = as
	goto f
g:
	au = m.G0
	Q = au - 16
	m.G0 = Q
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if av&32 != 0 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l+20)))
	G = aw
B:
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	c = R
	d = Q
	h = base.B2i32(R == 0)
	i = G
	goto h
A:
	G = l + 12
	goto B
i:
	if h != 0 {
		r = c
		w = h
		x = i
		y = n
		z = o
		goto b
	}
	if c&3 != 0 {
		r = c
		w = h
		x = i
		y = n
		z = o
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 != 12 {
		r = c
		w = h
		x = i
		y = n
		z = o
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(i+4)))
	S = *(*int32)(unsafe.Add(a, uint32(c+16)))
	T = S & -2
	H = T
	e = az
	s = S
	j = T
	goto j
k:
	t = H
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 18075296 {
		V = t
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if I != 0 {
		t = I
		goto C
	}
	J = I
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, j, 18075296)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		A = c
		B = J
		C = e
		D = s
		E = j
		F = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	W = c + 20
	if s&1 == 0 {
		goto D
	}
	K = W
E:
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	aG = *(*int32)(unsafe.Add(a, uint32(K)))
	Y = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	Z = *(*int32)(unsafe.Add(a, uint32(K+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	L = Z
	q = X
	u = Y
	goto r
D:
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	K = aF
	goto E
s:
	m.StepsLeft = b - 1
	aI = Fn6637(m, q, e, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aJ = m.G1
	if aJ == aa {
		A = L
		B = q
		C = e
		D = u
		E = j
		F = aa
		goto a
	}
	v = aI
	goto t
u:
	m.StepsLeft = b - 1
	Fn6633(m, d, v, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		A = v
		B = q
		C = e
		D = u
		E = j
		F = 2
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.G0 = d + 16
	m.StepsLeft = b
	return 2
x:
	m.StepsLeft = b - 1
	Fn4020(m, r, 16874355)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		A = r
		B = w
		C = x
		D = y
		E = z
		F = 3
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6889(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bG, bH, bI, bJ, bK, F, bL, bM, bN, bO, G, aB, aC, aD, bP int32
	var bQ, bR, bS, bT, bU, bV, g, bW, bX, aE, e, h, af, bY, ag, aF int32
	var bZ, ah, aG, ai, aj, b0, aH, aI, b1, b2, b3, b4, b5, aJ, b6, b7 int32
	var u, aK, b8, b9, ca, cb, cc, cd, ce, ak, cf, H, cg, aL, aM, aN int32
	var aO, aP, al, I, ch, aQ, ci, cj, am, ck, J, aR, cl, cm, aS, cn int32
	var aT, co, aU, aV, aW, cp, cq, cr, cs, ct, cu, aX, cv, cw, cx, K int32
	var cy, aY, v, f, j, cz, cA, aZ, cB, L, cC, an, cD, cE, cF, cG int32
	var cH, N, cI, cJ, cK, cL, r, k, a0, a1, cM, cN, cO, cP, cQ, cR int32
	var cS, w, cT, cU, a2, c, O, cV, a3, cW, a4, cX, cY, ao, cZ, d int32
	var c0, x, c1, c2, c3, c4, a5, c5, ap, c6, y, c7, P, Q, c8, c9 int32
	var da, db, dc, R, dd, a6, de, df, a7, aq, dg, S, T, U, V, dh int32
	var di, dj, dk, dl, dm, W, dn, do, dp, a8, dq, z, dr, ds, dt, X int32
	var du, dv, dw, A, dx, dy, dz, ar, dA, a9, s, i, Y, dB, ba, as int32
	var at, bb, dC, au, bc, bd, dD, be, bf, bg, av, aw, bh, dE, bi, B int32
	var C, bj, bk, ax, dF, dG, dH, bl, t, Z, dI, dJ, bm, bn, dK, bo int32
	var dL, dM, dN, dO, dP, bp, dQ, dR, D, bq, dS, dT, dU, dV, dW, dX int32
	var dY, ay, dZ, aa, d0, br, bs, bt, bu, bv, az, ab, d1, bw, d2, d3 int32
	var aA, d4, ac, bx, d5, d6, by, d7, bz, d8, bA, bB, bC, d9, ea, eb int32
	var ec, ed, ee, bD, ef, eg, eh, ad, ei, bE, bF, ej, l, n, o, p int32
	var q, ek, el, em, en, eo, ep, ae, eq, er, es int32
	E = 0
	bG = m.G1
	if bG == 2 {
		goto p
	}
	G = l0
	aB = E
	aC = E
	aD = E
q:
	bP = m.G1
	if bP == 2 {
		goto r
	}
	g = E
s:
	bW = m.G1
	if bW == 0 {
		goto t
	}
	e = G
	h = aB
	af = aC
u:
	bY = m.G1
	if bY == 0 {
		goto v
	}
	ai = af
	aj = aD
w:
	b0 = m.G1
	aH = 0
	if base.B2i32(b0 == aH)|base.B2i32(g == aH) != 0 {
		goto x
	}
	aY = e
y:
	v = aY
	f = ai
	j = aj
h:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	L = v
A:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	z = L
C:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	X = h
E:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
	A = z
G:
	dx = m.G1
	if dx == 0 {
		goto H
	}
	s = A
	i = X
	Y = j
I:
	dB = m.G1
	if dB == 0 {
		goto J
	}
	ax = i
K:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
	bl = s
M:
	t = bl
	Z = ax
i:
	dI = m.G1
	dJ = m.G1
	if dJ != 0 {
		goto N
	}
	bm = base.B2i32(f == 0)
O:
	if bm != 0 {
		goto P
	}
	bn = 1
Q:
	if bn != 0 {
		goto R
	}
	bF = t
S:
	ej = m.G1
	if ej == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 16
	bK = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	bM = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = bL
	aB = bO
	aC = bM
	aD = bN
	goto q
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = q
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = l
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = p
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 16
	m.StepsLeft = b
	return 0
r:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	g = bV
	goto s
t:
	bX = *(*int32)(unsafe.Add(a, uint32(G+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(G+12)))
	e = aE
	h = bX
	af = base.B2i32(aE&1 == 0)
	goto u
v:
	if af == 0 {
		goto U
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ah = bZ & 32
	if ah != 0 {
		v = e
		f = 0
		j = ah
		goto h
	}
	aG = ah
V:
	ai = 1
	aj = aG
	goto w
U:
	ag = 0
	aF = base.B2i32(e < ag)
	if e < ag {
		aG = aF
		goto V
	}
	v = e
	f = ag
	j = aF
	goto h
x:
	aI = 0
	b1 = m.G1
	if b1 == 2 {
		goto W
	}
	u = e
	aK = aI
X:
	b8 = m.G1
	if b8 == 2 {
		goto Y
	}
	ak = aI
Z:
	cf = m.G1
	if cf != 0 {
		goto aa
	}
	H = base.B2i32(u&1 == 0)
ab:
	cg = m.G1
	if cg == 0 {
		goto ac
	}
	al = u
	I = H
ad:
	ch = m.G1
	aQ = 0
	if base.B2i32(ch == aQ)|base.B2i32(ak == aQ) != 0 {
		goto ae
	}
	am = al
af:
	ck = m.G1
	if ck == 0 {
		goto ag
	}
	J = am
	aR = I
ah:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(ak == 1) != 0 {
		goto ai
	}
	aT = J
aj:
	co = m.G1
	if co == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cy = m.G1
	if cy == 1 {
		l = e
		n = h
		o = ai
		p = aj
		q = 0
		goto a
	}
	aY = K
	goto y
W:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 8
	b5 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	u = b6
	aK = b7
	goto X
j:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aW
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 8
	K = 0
	goto c
Y:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	ak = ce
	goto Z
aa:
	H = aK
	goto ab
ac:
	if H != 0 {
		J = u
		aR = H
		goto ah
	}
	aL = 0
	aM = u >> 1
	aN = aL - aM
	aO = base.B2i32(aM == -1073741824)
	if aO != aL {
		al = aO
		I = aN
		goto ad
	}
	aP = 1
	K = aN<<(uint(aP)%32) | aP
	goto c
ae:
	m.StepsLeft = b - 1
	ci = Fn3269(m, I)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		aU = al
		aV = I
		aW = 0
		goto j
	}
	am = ci
	goto af
ag:
	K = am
	goto c
ai:
	m.StepsLeft = b - 1
	cm = Fn3308(m, J)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cn = m.G1
	if cn == aS {
		aU = J
		aV = aR
		aW = aS
		goto j
	}
	aT = cm
	goto aj
ak:
	K = aT
	goto c
z:
	m.StepsLeft = b - 1
	cA = Fn5913(m, v, 5)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cB = m.G1
	if cB == aZ {
		l = v
		n = h
		o = f
		p = j
		q = aZ
		goto a
	}
	L = cA
	goto A
B:
	an = 0
	cD = m.G1
	if cD == 2 {
		goto al
	}
	r = L
	k = h
	a0 = an
	a1 = an
am:
	cM = m.G1
	if cM == 2 {
		goto an
	}
	w = an
ao:
	cT = m.G1
	if cT == 0 {
		goto ap
	}
	c = a0
	O = a1
aq:
	cV = m.G1
	if O != 0 {
		goto ar
	}
	a3 = 1
as:
	if a3 != 0 {
		goto at
	}
	d = r
au:
	c0 = m.G1
	if c0 != 0 {
		goto av
	}
	x = base.B2i32(d == 0)
aw:
	c1 = m.G1
	if c1 == 0 {
		goto ax
	}
ay:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(w == 1) != 0 {
		goto az
	}
	ap = d
aA:
	c6 = m.G1
	if c6 == 0 {
		aq = ap
		goto k
	}
	y = ap
f:
	c7 = m.G1
	if c7 == 0 {
		goto aB
	}
	P = y
	Q = k
aC:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(w == 2) != 0 {
		goto aD
	}
aE:
	da = m.G1
	if da == 0 {
		goto aF
	}
	R = P
aG:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(w == 3) != 0 {
		goto aH
	}
	a7 = R
aI:
	aq = a7
k:
	dg = m.G1
	if dg == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dq = m.G1
	if dq == 1 {
		l = L
		n = h
		o = f
		p = j
		q = 2
		goto a
	}
	z = a8
	goto C
al:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(N)))
	cJ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(N)+4))
	r = cI
	k = cL
	a0 = cJ
	a1 = cK
	goto am
d:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = V
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(W))) = S
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = U
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 16
	a8 = 0
	goto l
an:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	w = cS
	goto ao
ap:
	cU = m.G0
	a2 = cU - 16
	m.G0 = a2
	c = a2
	O = base.B2i32(r&1 == 0)
	goto aq
ar:
	a3 = cV
	goto as
at:
	cW = m.G1
	a4 = 0
	if base.B2i32(cW == a4)|base.B2i32(w == a4) != 0 {
		goto aK
	}
	ao = r
aL:
	cZ = m.G1
	if cZ == 0 {
		aq = ao
		goto k
	}
	d = ao
	goto au
aK:
	m.StepsLeft = b - 1
	cX = Fn5918(m, r, k)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		S = r
		T = k
		U = O
		V = 0
		goto d
	}
	ao = cX
	goto aL
av:
	x = O
	goto aw
ax:
	if x != 0 {
		y = d
		goto f
	}
	if d&2 != 0 {
		y = d
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c2&31 != 10 {
		y = d
		goto f
	}
	goto ay
az:
	m.StepsLeft = b - 1
	c4 = Fn3309(m, d, k)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	c5 = m.G1
	if c5 == a5 {
		S = d
		T = k
		U = x
		V = a5
		goto d
	}
	ap = c4
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	P = c + 12
	Q = c + 8
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5883(m, P, Q)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		S = P
		T = Q
		U = x
		V = 2
		goto d
	}
	goto aE
aF:
	db = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = dc
	goto aG
aH:
	a6 = 1
	m.StepsLeft = b - 1
	de = Fn8625(m, R, 43, a6, c)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == a6 {
		S = R
		T = Q
		U = x
		V = 3
		goto d
	}
	a7 = de
	goto aI
aJ:
	m.G0 = c + 16
	a8 = aq
	goto l
D:
	m.StepsLeft = b - 1
	ds = Fn5913(m, h, 5)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		l = z
		n = h
		o = f
		p = j
		q = 3
		goto a
	}
	X = ds
	goto E
F:
	m.StepsLeft = b - 1
	dv = Fn5948(m, z, X)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		l = z
		n = X
		o = f
		p = j
		q = 4
		goto a
	}
	A = dv
	goto G
H:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if dy&32 != 0 {
		goto aM
	}
	dz = *(*int32)(unsafe.Add(a, uint32(A+20)))
	ar = dz
aN:
	dA = *(*int32)(unsafe.Add(a, uint32(ar)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	s = dA
	i = a9
	Y = base.B2i32(a9&1 == 0)
	goto I
aM:
	ar = A + 12
	goto aN
J:
	if Y == 0 {
		goto aO
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if as&16384 == 0 {
		goto aP
	}
	au = 1
	bc = as & 16744448
	if bc == 0 {
		B = au
		goto b
	}
	bd = i + 12
	dD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if dD == 0 {
		goto aQ
	}
	C = 0
g:
	bj = base.B2i32(C == 0)
	if C == 0 {
		t = s
		Z = bj
		goto i
	}
	bk = bj
aR:
	ax = bk
	goto K
aO:
	ba = base.B2i32(i == 1)
	if i == 1 {
		bk = ba
		goto aR
	}
	t = s
	Z = ba
	goto i
b:
	C = B
	goto g
m:
	B = 1
	goto b
n:
	aw = av<<2 + bg - 4
	bh = av
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dE != 0 {
		goto aT
	}
	bi = bh - 1
	if bi != 0 {
		aw = aw - 4
		bh = bi
		goto aS
	}
	goto m
aQ:
	if bc == 32768 {
		B = au
		goto b
	}
	bf = int32(uint32(as)>>15) & 511
	if bf == 0 {
		B = au
		goto b
	}
	bg = bd
	av = bf
	goto n
aU:
	be = 1
	if at != be {
		bg = bb
		av = at
		goto n
	}
	B = be
	goto b
aP:
	at = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if at == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i+16)))
	dC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if dC == 0 {
		goto aU
	}
	C = 0
	goto g
aT:
	C = 0
	goto g
L:
	m.StepsLeft = b - 1
	dG = Fn5960(m, s, -3)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		l = s
		n = ax
		o = f
		p = Y
		q = 5
		goto a
	}
	bl = dG
	goto M
N:
	bm = Z
	goto O
P:
	bn = dI
	goto Q
R:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(g == 6) != 0 {
		goto aV
	}
	bE = t
aW:
	bF = bE
	goto S
aV:
	bo = 0
	dL = m.G1
	if dL == 2 {
		goto aX
	}
	D = t
	bq = bo
aY:
	dS = m.G1
	if dS == 2 {
		goto aZ
	}
	ay = bo
a0:
	dZ = m.G1
	if dZ != 0 {
		goto a1
	}
	aa = base.B2i32(D&1 == 0)
a2:
	d0 = m.G1
	if d0 == 0 {
		goto a3
	}
	az = D
	ab = aa
a4:
	d1 = m.G1
	bw = 0
	if base.B2i32(d1 == bw)|base.B2i32(ay == bw) != 0 {
		goto a5
	}
	aA = az
a6:
	d4 = m.G1
	if d4 == 0 {
		goto a7
	}
	ac = aA
	bx = ab
a8:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(ay == 1) != 0 {
		goto a9
	}
	bz = ac
ba:
	d8 = m.G1
	if d8 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ei = m.G1
	if ei == 1 {
		l = t
		n = Z
		o = f
		p = Y
		q = 6
		goto a
	}
	bE = ad
	goto aW
aX:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 8
	dP = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	dR = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	D = dQ
	bq = dR
	goto aY
o:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bC
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bA
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bB
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 8
	ad = 0
	goto e
aZ:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	ay = dY
	goto a0
a1:
	aa = bq
	goto a2
a3:
	if aa != 0 {
		ac = D
		bx = aa
		goto a8
	}
	br = 0
	bs = D >> 1
	bt = br - bs
	bu = base.B2i32(bs == -1073741824)
	if bu != br {
		az = bu
		ab = bt
		goto a4
	}
	bv = 1
	ad = bt<<(uint(bv)%32) | bv
	goto e
a5:
	m.StepsLeft = b - 1
	d2 = Fn3269(m, ab)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		bA = az
		bB = ab
		bC = 0
		goto o
	}
	aA = d2
	goto a6
a7:
	ad = aA
	goto e
a9:
	m.StepsLeft = b - 1
	d6 = Fn3308(m, ac)
	a = m.M
	b = m.StepsLeft
	by = 1
	d7 = m.G1
	if d7 == by {
		bA = ac
		bB = bx
		bC = by
		goto o
	}
	bz = d6
	goto ba
bb:
	ad = bz
	goto e
T:
	m.StepsLeft = b
	return bF
}
func Fn6922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, bB, bC, bD, bE, bF, X, bG, bH, bI, k, y, l, bJ, bK, bL int32
	var bM, bN, bO, bP, f, bQ, bR, aD, aE, bS, g, aF, bT, Y, aG, z int32
	var Z, bU, aH, aI, bV, bW, bX, bY, bZ, aJ, b0, b1, r, aK, b2, b3 int32
	var b4, b5, b6, b7, b8, aa, b9, A, ca, aL, aM, aN, aO, aP, ab, B int32
	var cb, aQ, cc, cd, ac, ce, C, aR, cf, cg, aS, ch, aT, ci, aU, aV int32
	var aW, cj, ck, cl, cm, cn, co, aX, cp, cq, cr, D, cs, E, ct, cu int32
	var s, cv, aY, cw, cx, cy, cz, cA, ad, cB, cC, cD, n, t, aZ, cE int32
	var cF, cG, cH, cI, cJ, cK, F, cL, a0, cM, G, a1, cN, a2, cO, cP int32
	var ae, cQ, c, cR, H, cS, cT, cU, cV, a3, cW, af, cX, o, cY, cZ int32
	var c0, a4, c1, ag, ah, ai, c2, c3, c4, c5, c6, c7, aj, c8, c9, da int32
	var I, a5, db, J, dc, a6, dd, de, df, dg, dh, a7, di, dj, u, a8 int32
	var dk, dl, dm, dn, do, dp, dq, ak, dr, K, ds, a9, ba, bb, bc, bd int32
	var al, L, dt, be, du, dv, am, dw, N, bf, dx, dy, bg, dz, bh, dA int32
	var bi, bj, bk, dB, dC, dD, dE, dF, dG, bl, dH, dI, dJ, O, dK, an int32
	var dL, bm, ao, dM, e, bn, dN, bo, bp, bq, br, P, ap, dO, dP, dQ int32
	var aq, dR, Q, ar, dS, bs, dT, dU, R, v, dV, dW, S, dX, dY, dZ int32
	var w, as, d0, d1, at, d2, bt, d3, d4, d5, d6, d7, au, d8, d9, ea int32
	var p, x, bu, eb, ec, ed, ee, ef, eg, eh, T, ei, bv, ej, U, bw int32
	var ek, bx, el, em, av, en, d, eo, V, ep, eq, er, es, by, et, aw int32
	var eu, q, ev, ew, ex, bz, ey, ax, ay, az, ez, eA, eB, eC, eD, eE int32
	var aA, eF, eG, eH, W, eI, bA, eJ, h, i, j, eK, eL, eM, eN, eO int32
	var eP, aB, eQ, eR, eS int32
	aC = 0
	bB = m.G1
	if bB == 2 {
		goto n
	}
	k = l0
	y = l1
	l = l2
o:
	bJ = m.G1
	if bJ == 2 {
		goto p
	}
	f = aC
q:
	bQ = m.G1
	bR = m.G1
	if bR != 0 {
		goto r
	}
	aD = base.B2i32(2 <= uint32(k))
s:
	if aD != 0 {
		goto t
	}
	aE = 1
u:
	if aE != 0 {
		goto v
	}
	Q = k
	ar = y
w:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 4) != 0 {
		goto x
	}
y:
	dU = m.G1
	if dU == 0 {
		goto z
	}
	R = Q
	v = ar
f:
	dV = m.G1
	if dV == 0 {
		goto A
	}
	S = R
B:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 5) != 0 {
		goto C
	}
D:
	dZ = m.G1
	if dZ == 0 {
		goto E
	}
	w = S
	as = v
k:
	d0 = m.G1
	if d0 == 0 {
		goto F
	}
	at = as
G:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 6) != 0 {
		goto H
	}
	bA = w
I:
	eJ = m.G1
	if eJ == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 12
	bF = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	bH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(X)+8))
	k = bG
	y = bH
	l = bI
	goto o
a:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = j
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = h
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = l
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 12
	m.StepsLeft = b
	return 0
p:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	f = bP
	goto q
r:
	aD = aC
	goto s
t:
	aE = bQ
	goto u
v:
	bS = m.G1
	if bS == 0 {
		goto K
	}
	z = k
	Z = y
L:
	bU = m.G1
	aH = 0
	if base.B2i32(bU == aH)|base.B2i32(f == aH) != 0 {
		goto M
	}
	E = z
N:
	ct = m.G1
	if ct == 0 {
		goto O
	}
	s = Z
P:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 1) != 0 {
		goto Q
	}
	J = E
R:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 2) != 0 {
		goto S
	}
	an = J
T:
	dL = m.G1
	if dL == 0 {
		goto U
	}
	bm = an
	ao = s
V:
	dM = m.G1
	if dM == 0 {
		goto W
	}
	P = bm
	ap = ao
X:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 3) != 0 {
		goto Y
	}
	aq = P
Z:
	dR = m.G1
	if dR == 0 {
		goto aa
	}
	Q = aq
	ar = ap
	goto w
K:
	if k != 0 {
		bm = k
		ao = y
		goto V
	}
	g = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if g&1 != 0 {
		goto ab
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	Y = bT & 32
	if Y != 0 {
		w = g
		as = Y
		goto k
	}
	aG = Y
ac:
	z = g
	Z = aG
	goto L
ab:
	aF = base.B2i32(g < 0)
	if g < 0 {
		aG = aF
		goto ac
	}
	w = g
	as = aF
	goto k
M:
	aI = 0
	bV = m.G1
	if bV == 2 {
		goto ad
	}
	r = z
	aK = aI
ae:
	b2 = m.G1
	if b2 == 2 {
		goto af
	}
	aa = aI
ag:
	b9 = m.G1
	if b9 != 0 {
		goto ah
	}
	A = base.B2i32(r&1 == 0)
ai:
	ca = m.G1
	if ca == 0 {
		goto aj
	}
	ab = r
	B = A
ak:
	cb = m.G1
	aQ = 0
	if base.B2i32(cb == aQ)|base.B2i32(aa == aQ) != 0 {
		goto al
	}
	ac = ab
am:
	ce = m.G1
	if ce == 0 {
		goto an
	}
	C = ac
	aR = B
ao:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(aa == 1) != 0 {
		goto ap
	}
	aT = C
aq:
	ci = m.G1
	if ci == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cs = m.G1
	if cs == 1 {
		h = z
		i = Z
		j = 0
		goto a
	}
	E = D
	goto N
ad:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	r = b0
	aK = b1
	goto ae
l:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aW
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	D = 0
	goto b
af:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aa = b8
	goto ag
ah:
	A = aK
	goto ai
aj:
	if A != 0 {
		C = r
		aR = A
		goto ao
	}
	aL = 0
	aM = r >> 1
	aN = aL - aM
	aO = base.B2i32(aM == -1073741824)
	if aO != aL {
		ab = aO
		B = aN
		goto ak
	}
	aP = 1
	D = aN<<(uint(aP)%32) | aP
	goto b
al:
	m.StepsLeft = b - 1
	cc = Fn3269(m, B)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		aU = ab
		aV = B
		aW = 0
		goto l
	}
	ac = cc
	goto am
an:
	D = ac
	goto b
ap:
	m.StepsLeft = b - 1
	cg = Fn3308(m, C)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ch = m.G1
	if ch == aS {
		aU = C
		aV = aR
		aW = aS
		goto l
	}
	aT = cg
	goto aq
ar:
	D = aT
	goto b
O:
	cu = *(*int32)(unsafe.Add(a, uint32(l+16)))
	s = cu
	goto P
Q:
	aY = 0
	cw = m.G1
	if cw == 2 {
		goto as
	}
	n = E
	t = s
	aZ = aY
at:
	cE = m.G1
	if cE == 2 {
		goto au
	}
	F = aY
av:
	cL = m.G1
	a0 = 1
	cM = m.G1
	if cM != 0 {
		goto aw
	}
	G = base.B2i32(n&a0 == 0)
ax:
	if G != 0 {
		goto ay
	}
	a1 = a0
az:
	if a1 != 0 {
		goto aA
	}
	c = n
aB:
	cR = m.G1
	if cR != 0 {
		goto aC
	}
	H = base.B2i32(c == 0)
aD:
	cS = m.G1
	if cS == 0 {
		goto aE
	}
aF:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(F == 1) != 0 {
		goto aG
	}
	af = c
aH:
	cX = m.G1
	if cX == 0 {
		goto aI
	}
	o = af
g:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(F == 2) != 0 {
		goto aJ
	}
	a4 = o
aK:
	c1 = m.G1
	if c1 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = 1
	db = m.G1
	if db == a5 {
		h = E
		i = s
		j = a5
		goto a
	}
	J = I
	goto R
as:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	cC = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	n = cB
	t = cD
	aZ = cC
	goto at
h:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = ai
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ah
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 12
	I = 0
	goto c
au:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	F = cK
	goto av
aw:
	G = aZ
	goto ax
ay:
	a1 = cL
	goto az
aA:
	cN = m.G1
	a2 = 0
	if base.B2i32(cN == a2)|base.B2i32(F == a2) != 0 {
		goto aM
	}
	ae = n
aN:
	cQ = m.G1
	if cQ == 0 {
		goto aO
	}
	c = ae
	goto aB
aM:
	m.StepsLeft = b - 1
	cO = Fn5912(m, n, t, 3697)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		ag = n
		ah = G
		ai = 0
		goto h
	}
	ae = cO
	goto aN
aO:
	I = ae
	goto c
aC:
	H = G
	goto aD
aE:
	if H != 0 {
		o = c
		goto g
	}
	if c&2 != 0 {
		o = c
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if cT&31 != 10 {
		o = c
		goto g
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	cV = Fn3321(m, c, t)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cW = m.G1
	if cW == a3 {
		ag = c
		ah = H
		ai = a3
		goto h
	}
	af = cV
	goto aH
aI:
	I = af
	goto c
aJ:
	m.StepsLeft = b - 1
	cZ = Fn5943(m, o, t)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		ag = o
		ah = H
		ai = 2
		goto h
	}
	a4 = cZ
	goto aK
aL:
	I = a4
	goto c
S:
	a6 = 0
	dd = m.G1
	if dd == 2 {
		goto aP
	}
	u = J
	a8 = a6
aQ:
	dk = m.G1
	if dk == 2 {
		goto aR
	}
	ak = a6
aS:
	dr = m.G1
	if dr != 0 {
		goto aT
	}
	K = base.B2i32(u&1 == 0)
aU:
	ds = m.G1
	if ds == 0 {
		goto aV
	}
	al = u
	L = K
aW:
	dt = m.G1
	be = 0
	if base.B2i32(dt == be)|base.B2i32(ak == be) != 0 {
		goto aX
	}
	am = al
aY:
	dw = m.G1
	if dw == 0 {
		goto aZ
	}
	N = am
	bf = L
a0:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(ak == 1) != 0 {
		goto a1
	}
	bh = N
a2:
	dA = m.G1
	if dA == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dK = m.G1
	if dK == 1 {
		h = J
		i = s
		j = 2
		goto a
	}
	an = O
	goto T
aP:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 8
	dh = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(a7)))
	dj = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	u = di
	a8 = dj
	goto aQ
m:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = bk
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bi
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bj
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 8
	O = 0
	goto d
aR:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	ak = dq
	goto aS
aT:
	K = a8
	goto aU
aV:
	if K != 0 {
		N = u
		bf = K
		goto a0
	}
	a9 = 0
	ba = u >> 1
	bb = a9 - ba
	bc = base.B2i32(ba == -1073741824)
	if bc != a9 {
		al = bc
		L = bb
		goto aW
	}
	bd = 1
	O = bb<<(uint(bd)%32) | bd
	goto d
aX:
	m.StepsLeft = b - 1
	du = Fn3269(m, L)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		bi = al
		bj = L
		bk = 0
		goto m
	}
	am = du
	goto aY
aZ:
	O = am
	goto d
a1:
	m.StepsLeft = b - 1
	dy = Fn3308(m, N)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dz = m.G1
	if dz == bg {
		bi = N
		bj = bf
		bk = bg
		goto m
	}
	bh = dy
	goto a2
a3:
	O = bh
	goto d
U:
	m.StepsLeft = b
	return an
W:
	e = *(*int32)(unsafe.Add(a, uint32(ao)))
	bn = e & 1
	if bn == 0 {
		goto a4
	}
	br = bn
a5:
	P = e
	ap = br
	goto X
a4:
	dN = base.B2i32(e == 0)
	if e == 0 {
		R = e
		v = dN
		goto f
	}
	bo = e & 2
	if bo != 0 {
		R = e
		v = bo
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	bq = base.B2i32(bp&31 != 10)
	if bp&31 != 10 {
		R = e
		v = bq
		goto f
	}
	br = bq
	goto a5
Y:
	m.StepsLeft = b - 1
	dP = Fn6887(m, l, P, 3895)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		h = P
		i = ap
		j = 3
		goto a
	}
	aq = dP
	goto Z
aa:
	m.StepsLeft = b
	return aq
x:
	bs = 1
	m.StepsLeft = b - 1
	Fn8601(m, Q, 0, bs)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == bs {
		h = Q
		i = ar
		j = 4
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dW = *(*int32)(unsafe.Add(a, _consts[46]))
	S = dW
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, S, 16829342, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		h = S
		i = v
		j = 5
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	d1 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	at = d1
	goto G
H:
	bt = 0
	d3 = m.G1
	if d3 == 2 {
		goto a6
	}
	p = w
	x = at
	bu = bt
a7:
	eb = m.G1
	if eb == 2 {
		goto a8
	}
	T = bt
a9:
	ei = m.G1
	bv = 1
	ej = m.G1
	if ej != 0 {
		goto ba
	}
	U = base.B2i32(p&bv == 0)
bb:
	if U != 0 {
		goto bc
	}
	bw = bv
bd:
	if bw != 0 {
		goto be
	}
	d = p
bf:
	eo = m.G1
	if eo != 0 {
		goto bg
	}
	V = base.B2i32(d == 0)
bh:
	ep = m.G1
	if ep == 0 {
		goto bi
	}
bj:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(T == 1) != 0 {
		goto bk
	}
	aw = d
bl:
	eu = m.G1
	if eu == 0 {
		goto bm
	}
	q = aw
i:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(T == 2) != 0 {
		goto bn
	}
	bz = q
bo:
	ey = m.G1
	if ey == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eI = m.G1
	if eI == 1 {
		h = w
		i = at
		j = 6
		goto a
	}
	bA = W
	goto I
a6:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(au)))
	d9 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(au)+4))
	p = d8
	x = ea
	bu = d9
	goto a7
j:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = az
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ax
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ay
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 12
	W = 0
	goto e
a8:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	T = eh
	goto a9
ba:
	U = bu
	goto bb
bc:
	bw = ei
	goto bd
be:
	ek = m.G1
	bx = 0
	if base.B2i32(ek == bx)|base.B2i32(T == bx) != 0 {
		goto bq
	}
	av = p
br:
	en = m.G1
	if en == 0 {
		goto bs
	}
	d = av
	goto bf
bq:
	m.StepsLeft = b - 1
	el = Fn5912(m, p, x, 3697)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		ax = p
		ay = U
		az = 0
		goto j
	}
	av = el
	goto br
bs:
	W = av
	goto e
bg:
	V = U
	goto bh
bi:
	if V != 0 {
		q = d
		goto i
	}
	if d&2 != 0 {
		q = d
		goto i
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	if eq&31 != 10 {
		q = d
		goto i
	}
	goto bj
bk:
	m.StepsLeft = b - 1
	es = Fn3321(m, d, x)
	a = m.M
	b = m.StepsLeft
	by = 1
	et = m.G1
	if et == by {
		ax = d
		ay = V
		az = by
		goto j
	}
	aw = es
	goto bl
bm:
	W = aw
	goto e
bn:
	m.StepsLeft = b - 1
	ew = Fn5943(m, q, x)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		ax = q
		ay = V
		az = 2
		goto j
	}
	bz = ew
	goto bo
bp:
	W = bz
	goto e
J:
	m.StepsLeft = b
	return bA
}
func Fn6949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bg, bh, bi, bj, bk, c, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, p, j, e, g, V, W, X, au, av, B, bv, bw, bx, by, bz int32
	var bA, bB, q, bC, aw, Y, h, Z, bD, ax, k, bE, bF, bG, bH, bI int32
	var r, bJ, bK, bL, bM, bN, C, ay, az, aA, aB, bO, bP, bQ, bR, bS int32
	var bT, bU, D, bV, bW, aC, aD, aE, aa, bX, bY, s, t, u, E, bZ int32
	var aF, F, b0, aG, b1, b2, v, b3, aH, l, aI, b4, aJ, G, b5, b6 int32
	var aK, b7, n, b8, ab, b9, aL, ca, cb, ac, cc, cd, aM, ce, ad, ae int32
	var af, ag, cf, cg, ch, ci, cj, ck, w, cl, cm, cn, aN, co, f, cp int32
	var cq, H, cr, cs, ah, aO, ai, ct, cu, cv, cw, cx, cy, aP, cz, cA int32
	var x, y, cB, cC, cD, cE, cF, cG, cH, aj, cI, aQ, cJ, aR, aS, cK int32
	var cL, ak, cM, I, cN, cO, al, cP, cQ, aT, cR, aU, cS, aV, aW, aX int32
	var cT, cU, cV, cW, cX, cY, aY, cZ, c0, c1, am, aZ, c2, a0, a1, c3 int32
	var J, K, L, c4, c5, c6, an, c7, c8, c9, i, ao, da, ap, N, db int32
	var dc, dd, de, df, dg, a2, dh, di, z, A, dj, dk, dl, dm, dn, do int32
	var dp, aq, dq, a3, dr, a4, a5, ds, dt, ar, du, O, dv, dw, as, dx int32
	var dy, a6, dz, a7, dA, a8, a9, ba, dB, dC, dD, dE, dF, dG, bb, dH int32
	var dI, dJ, at, dK, bc, bd, dL, be, bf, dM, P, Q, R, S, T, U int32
	var dN, dO, dP, dQ, dR, dS, d, dT, dU, dV int32
	o = 0
	bg = m.G1
	if bg == 2 {
		goto j
	}
	p = l0
	j = l1
	e = l2
	g = l3
	V = l4
	W = l5
	X = o
	au = o
	av = o
	B = o
k:
	bv = m.G1
	if bv == 2 {
		goto l
	}
	q = o
m:
	bC = m.G1
	if bC == 0 {
		goto n
	}
	h = au
	Z = av
o:
	bD = m.G1
	ax = 0
	if base.B2i32(bD == ax)|base.B2i32(q == ax) != 0 {
		goto p
	}
	f = Z
q:
	cp = m.G1
	if cp == 0 {
		goto r
	}
	H = X
s:
	cr = m.G1
	if cr == 0 {
		goto t
	}
	ai = H
u:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(q == 1) != 0 {
		goto v
	}
	a0 = ai
w:
	a1 = a0
x:
	c3 = m.G1
	if c3 == 0 {
		goto y
	}
	J = p
	K = a1
	L = B
z:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(q == 2) != 0 {
		goto A
	}
	an = j
B:
	c7 = m.G1
	if c7 == 0 {
		goto C
	}
	i = J
	ao = an
D:
	da = m.G1
	if da == 0 {
		goto E
	}
	N = i
F:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(q == 3) != 0 {
		goto G
	}
	bc = N
H:
	bd = bc
I:
	dL = m.G1
	if dL != 0 {
		goto J
	}
	be = f
K:
	bf = be
L:
	dM = m.G1
	if dM == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 40
	bk = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	br = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = bl
	j = bu
	e = bm
	g = bn
	V = bo
	W = bp
	X = br
	au = bq
	av = bs
	B = bt
	goto k
a:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = U
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = T
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 40
	m.StepsLeft = b
	return 0
l:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	q = bB
	goto m
n:
	aw = m.G0
	Y = aw - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 0
	h = Y
	Z = aw
	goto o
p:
	k = 0
	bE = m.G1
	if bE == 2 {
		goto N
	}
	C = k
	ay = k
	az = k
	aA = k
	aB = k
O:
	bO = m.G1
	if bO == 2 {
		goto P
	}
	D = k
Q:
	bV = m.G1
	if bV == 0 {
		goto R
	}
	s = ay
	t = az
	u = aA
	E = aB
S:
	bZ = m.G1
	if bZ == 0 {
		goto T
	}
	F = C
U:
	b0 = m.G1
	aG = 0
	if base.B2i32(b0 == aG)|base.B2i32(D == aG) != 0 {
		goto V
	}
	v = s
W:
	b3 = m.G1
	if b3 == 0 {
		goto X
	}
	l = F
	aI = v
Y:
	b4 = m.G1
	if b4 == 0 {
		goto Z
	}
	G = aI
aa:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(D == 1) != 0 {
		goto ab
	}
	n = G
ac:
	b8 = m.G1
	if b8 == 0 {
		goto ad
	}
	ab = t
ae:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(D == 2) != 0 {
		goto af
	}
	ac = l
ag:
	cc = m.G1
	if cc == 0 {
		goto ah
	}
ai:
	aM = n
aj:
	ce = m.G1
	if ce == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	co = m.G1
	if co == 1 {
		P = p
		Q = j
		R = X
		S = Z
		T = B
		U = 0
		goto a
	}
	f = aN
	goto q
N:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 20
	bI = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	C = bJ
	ay = bN
	az = bK
	aA = bL
	aB = bM
	goto O
b:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ag
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ad
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = E
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 20
	aN = 0
	goto e
P:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	D = bU
	goto Q
R:
	bW = m.G0
	aC = bW - 16
	m.G0 = aC
	aD = C + 17
	aE = 24
	if uint32(aE) < uint32(aD) {
		goto al
	}
	aa = aE
am:
	m.StepsLeft = b - 1
	bX = Fn4579(m, aa)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	s = base.B2i32(bX == 0)
	t = aa
	u = aC
	E = bY
	goto S
al:
	aa = aD
	goto am
T:
	if s != 0 {
		l = C
		aI = s
		goto Y
	}
	aF = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aF
	F = aF
	goto U
V:
	m.StepsLeft = b - 1
	b1 = Fn4462(m, F, E, 5, t)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		ad = F
		ae = s
		af = t
		ag = 0
		goto b
	}
	v = b1
	goto W
X:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(v+16))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(v+12))) = aH
	aM = v
	goto aj
Z:
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aJ
	G = aJ
	goto aa
ab:
	m.StepsLeft = b - 1
	b6 = Fn4462(m, G, E, 8197, 24)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b7 = m.G1
	if b7 == aK {
		ad = l
		ae = G
		af = t
		ag = aK
		goto b
	}
	n = b6
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(n+20))) = l
	*(*int64)(unsafe.Add(a, uint32(n+12))) = 0
	ab = n + 16
	goto ae
af:
	aL = 1
	m.StepsLeft = b - 1
	ca = Fn4617(m, l, aL)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == aL {
		ad = l
		ae = n
		af = ab
		ag = 2
		goto b
	}
	ac = ca
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(cd)
	goto ai
ak:
	m.G0 = u + 16
	aN = aM
	goto e
r:
	cq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	H = base.B2i32(cq != 1)
	goto s
t:
	if H != 0 {
		aO = H
		goto f
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(e+71))))
	ah = cs & 1
	if ah != 0 {
		aO = ah
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	a1 = ah
	goto x
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	ai = aO
	goto u
v:
	cu = m.G1
	if cu == 2 {
		goto an
	}
	x = f
	y = e
ao:
	cB = m.G1
	if cB == 2 {
		goto ap
	}
	aj = 0
aq:
	cI = m.G1
	if y != 0 {
		goto ar
	}
	aQ = 1
as:
	if aQ != 0 {
		goto at
	}
	I = x
au:
	cN = m.G1
	if cN == 0 {
		goto av
	}
	al = y
aw:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(aj == 1) != 0 {
		goto ax
	}
	aU = I
ay:
	cS = m.G1
	if cS == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aZ = 1
	c2 = m.G1
	if c2 == aZ {
		P = p
		Q = j
		R = ai
		S = f
		T = B
		U = aZ
		goto a
	}
	a0 = am
	goto w
an:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 8
	cy = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(aP)))
	cA = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	x = cz
	y = cA
	goto ao
g:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aX
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aV
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aW
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 8
	am = 0
	goto c
ap:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aj = cH
	goto aq
ar:
	aQ = cI
	goto as
at:
	cJ = m.G1
	aR = 0
	if base.B2i32(cJ == aR)|base.B2i32(aj == aR) != 0 {
		goto aA
	}
	ak = x
aB:
	cM = m.G1
	if cM == 0 {
		goto aC
	}
	I = ak
	goto au
aA:
	aS = 0
	m.StepsLeft = b - 1
	cK = Fn3597(m, x, aS)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aV = x
		aW = y
		aX = aS
		goto g
	}
	ak = cK
	goto aB
aC:
	am = ak
	goto c
av:
	cO = *(*int32)(unsafe.Add(a, uint32(y+68)))
	al = cO & 16777215
	goto aw
ax:
	m.StepsLeft = b - 1
	cQ = Fn3597(m, I, al)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cR = m.G1
	if cR == aT {
		aV = I
		aW = al
		aX = aT
		goto g
	}
	aU = cQ
	goto ay
az:
	am = aU
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	J = 2
	K = h + 12
	L = h + 8
	goto z
A:
	m.StepsLeft = b - 1
	c5 = Fn6967(m, K, j, e, f, g, L, V, W, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		P = J
		Q = j
		R = K
		S = f
		T = L
		U = 2
		goto a
	}
	an = c5
	goto B
C:
	if an != 0 {
		bf = J
		goto L
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	i = c9
	ao = base.B2i32(c8 == 0)
	goto D
E:
	if ao == 0 {
		goto aD
	}
	if i == 0 {
		bd = i
		goto I
	}
	ap = i
h:
	N = ap
	goto F
aD:
	if i != 0 {
		ap = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	ap = e
	goto h
G:
	dc = m.G1
	if dc == 2 {
		goto aE
	}
	z = f
	A = N
aF:
	dj = m.G1
	if dj == 2 {
		goto aG
	}
	aq = 0
aH:
	dq = m.G1
	if A != 0 {
		goto aI
	}
	a3 = 1
aJ:
	if a3 != 0 {
		goto aK
	}
	O = z
aL:
	dv = m.G1
	if dv == 0 {
		goto aM
	}
	as = A
aN:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(aq == 1) != 0 {
		goto aO
	}
	a7 = O
aP:
	dA = m.G1
	if dA == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dK = m.G1
	if dK == 1 {
		P = N
		Q = ao
		R = K
		S = f
		T = L
		U = 3
		goto a
	}
	bc = at
	goto H
aE:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 8
	dg = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(a2)))
	di = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	z = dh
	A = di
	goto aF
i:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = ba
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a9
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 8
	at = 0
	goto d
aG:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	aq = dp
	goto aH
aI:
	a3 = dq
	goto aJ
aK:
	dr = m.G1
	a4 = 0
	if base.B2i32(dr == a4)|base.B2i32(aq == a4) != 0 {
		goto aR
	}
	ar = z
aS:
	du = m.G1
	if du == 0 {
		goto aT
	}
	O = ar
	goto aL
aR:
	a5 = 0
	m.StepsLeft = b - 1
	ds = Fn3597(m, z, a5)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		a8 = z
		a9 = A
		ba = a5
		goto i
	}
	ar = ds
	goto aS
aT:
	at = ar
	goto d
aM:
	dw = *(*int32)(unsafe.Add(a, uint32(A+68)))
	as = dw & 16777215
	goto aN
aO:
	m.StepsLeft = b - 1
	dy = Fn3597(m, O, as)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	dz = m.G1
	if dz == a6 {
		a8 = O
		a9 = as
		ba = a6
		goto i
	}
	a7 = dy
	goto aP
aQ:
	at = a7
	goto d
J:
	be = bd
	goto K
M:
	m.G0 = h + 16
	m.StepsLeft = b
	return bf
}
func Fn6965(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aG, aH, aI, aJ, aK, f, aL, aM, aN, aO, aP, aQ, I, J, Z int32
	var u, K, v, aR, aS, aT, aU, aV, aW, aX, g, aY, aZ, i, w, c int32
	var a0, aa, L, a1, a2, a3, a4, a5, ab, a6, a7, x, ac, a8, a9, ba int32
	var bb, bc, bd, be, ad, bf, ae, d, af, bg, bh, bi, ag, bj, bk, N int32
	var bl, ah, bm, bn, bo, bp, bq, br, bs, ai, bt, bu, bv, aj, bw, ak int32
	var bx, y, al, by, bz, O, bA, z, j, k, bB, am, bC, bD, bE, bF int32
	var bG, an, bH, bI, A, ao, bJ, P, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var ap, bS, bT, Q, bU, aq, bV, bW, R, bX, bY, bZ, b0, b1, b2, ar int32
	var b3, b4, b5, as, at, b6, B, b7, l, n, b8, b9, ca, S, cb, au int32
	var T, U, cc, C, av, cd, ce, cf, aw, D, E, F, cg, ax, ch, ci int32
	var cj, ck, cl, ay, cm, cn, G, az, co, V, cp, cq, cr, cs, ct, cu int32
	var cv, cw, aA, cx, cy, W, cz, aB, cA, cB, X, cC, cD, cE, cF, cG int32
	var cH, aC, cI, cJ, cK, aD, cL, H, cM, Y, cN, cO, cP, aE, aF, cQ int32
	var o, p, q, r, s, t, cR, cS, cT, cU, cV, cW, h, cX, cY, cZ int32
	e = 0
	aG = m.G1
	if aG == 2 {
		goto h
	}
	I = l0
	J = e
	Z = e
	u = e
	K = e
	v = e
i:
	aR = m.G1
	if aR == 2 {
		goto j
	}
	g = e
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	w = I
	c = Z
m:
	a0 = m.G1
	aa = 0
	if base.B2i32(a0 == aa)|base.B2i32(g == aa) != 0 {
		goto n
	}
	ak = w
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	z = ak
	j = J
	k = K
q:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	B = z
s:
	b7 = m.G1
	if b7 == 0 {
		goto t
	}
	l = u
	n = v
u:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
	S = j
w:
	cb = m.G1
	if cb == 0 {
		goto x
	}
	T = B
	U = S
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	D = T
	E = U
	F = k
A:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
	H = D
C:
	cM = m.G1
	if cM != 0 {
		goto D
	}
	Y = c + 16
E:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
	aE = H
G:
	aF = aE
H:
	cQ = m.G1
	if cQ == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 24
	aK = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = aL
	J = aQ
	Z = aM
	u = aN
	K = aO
	v = aP
	goto i
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = t
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 24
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
	g = aX
	goto k
l:
	aZ = m.G0
	i = aZ - 128
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+124)) = I
	base.MemoryFill(m, i+16, int32(0), int32(90))
	w = i + 124
	c = i
	goto m
n:
	L = 0
	a1 = m.G1
	if a1 == 2 {
		goto J
	}
	x = w
	ac = L
K:
	a8 = m.G1
	if a8 == 2 {
		goto L
	}
	ad = L
M:
	bf = m.G1
	if bf == 0 {
		goto N
	}
	d = ac
	af = L
O:
	bg = m.G1
	if bg == 0 {
		goto P
	}
Q:
	bi = m.G1
	ag = 0
	if base.B2i32(bi == ag)|base.B2i32(ad == ag) != 0 {
		goto R
	}
	N = d
S:
	bl = m.G1
	if bl == 0 {
		goto T
	}
U:
	ah = N
V:
	bm = m.G1
	if bm == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bw = m.G1
	if bw == 1 {
		o = w
		p = J
		q = u
		r = K
		s = v
		t = 0
		goto a
	}
	ak = aj
	goto o
J:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 8
	a5 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	x = a6
	ac = a7
	goto K
X:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = x
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = d
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 8
	aj = 0
	goto b
L:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ad = be
	goto M
N:
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	d = ae
	af = base.B2i32(ae == 0)
	goto O
P:
	if af != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if bh&31 == 5 {
		ah = d
		goto V
	}
c:
	goto Q
R:
	m.StepsLeft = b - 1
	bj = Fn6094(m, d, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto X
	}
	N = bj
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(x))) = N
	goto U
W:
	aj = ah
	goto b
p:
	y = *(*int32)(unsafe.Add(a, uint32(c)+124))
	al = y + 16
	by = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if by&32 != 0 {
		goto Y
	}
	O = al
Z:
	bA = *(*int32)(unsafe.Add(a, uint32(y+12)))
	z = y
	j = O
	k = O + bA
	goto q
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(al)))
	O = bz
	goto Z
r:
	am = 0
	bC = m.G1
	if bC == 2 {
		goto aa
	}
	A = z
	ao = am
ab:
	bJ = m.G1
	if bJ != 0 {
		goto ac
	}
	P = 0
ad:
	bK = m.G1
	bL = m.G1
	if bL == 2 {
		goto ae
	}
	ap = am
af:
	if base.B2i32(bK == 0)|base.B2i32(ap == 0) != 0 {
		goto ag
	}
	Q = A
ah:
	bU = m.G1
	if bU == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = 1
	b6 = m.G1
	if b6 == at {
		o = z
		p = j
		q = u
		r = k
		s = v
		t = at
		goto a
	}
	B = as
	goto s
aj:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = A
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = P
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	as = 0
	goto d
aa:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 8
	bG = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(an)))
	bI = *(*int32)(unsafe.Add(a, uint32(an)+4))
	A = bH
	ao = bI
	goto ab
ac:
	P = ao
	goto ad
ae:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ap = bR
	goto af
ag:
	m.StepsLeft = b - 1
	bS = Fn3568(m, A)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto aj
	}
	Q = bS
	goto ah
ai:
	if Q < 0 {
		R = P
		goto e
	}
	aq = Q & 16777215
	bV = *(*int32)(unsafe.Add(a, _consts[36]))
	if bV <= aq {
		R = 0
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aq<<4)+uint32(_consts[37])))
	R = bW
e:
	as = R
	goto d
t:
	l = c + 120
	n = c + 16
	goto u
v:
	m.StepsLeft = b - 1
	b9 = Fn6949(m, j, k, B, l, n, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		o = B
		p = j
		q = l
		r = k
		s = n
		t = 2
		goto a
	}
	S = b9
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 124
	au = 2
	T = au
	U = base.B2i32(S != au)
	goto y
z:
	if U != 0 {
		aF = T
		goto H
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+124))
	av = C + 16
	cd = *(*int32)(unsafe.Add(a, uint32(C+12)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if ce&32 != 0 {
		goto ak
	}
	aw = av
al:
	D = C
	E = aw
	F = cd
	goto A
ak:
	cf = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = cf
	goto al
B:
	ax = 0
	ch = m.G1
	if ch == 2 {
		goto am
	}
	G = D
	az = ax
an:
	co = m.G1
	if co != 0 {
		goto ao
	}
	V = 0
ap:
	cp = m.G1
	cq = m.G1
	if cq == 2 {
		goto aq
	}
	aA = ax
ar:
	if base.B2i32(cp == 0)|base.B2i32(aA == 0) != 0 {
		goto as
	}
	W = G
at:
	cz = m.G1
	if cz == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cL = m.G1
	if cL == 1 {
		o = D
		p = E
		q = l
		r = F
		s = n
		t = 3
		goto a
	}
	H = aD
	goto C
av:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = G
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = V
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	aD = 0
	goto f
am:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 8
	cl = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(ay)))
	cn = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	G = cm
	az = cn
	goto an
ao:
	V = az
	goto ap
aq:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aA = cw
	goto ar
as:
	m.StepsLeft = b - 1
	cx = Fn3568(m, G)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto av
	}
	W = cx
	goto at
au:
	if W < 0 {
		X = V
		goto g
	}
	aB = W & 16777215
	cA = *(*int32)(unsafe.Add(a, _consts[36]))
	if cA <= aB {
		X = 0
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aB<<4)+uint32(_consts[37])))
	X = cB
g:
	aD = X
	goto f
D:
	Y = l
	goto E
F:
	m.StepsLeft = b - 1
	cO = Fn6966(m, E, F, H, 0, Y)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		o = H
		p = E
		q = Y
		r = F
		s = n
		t = 4
		goto a
	}
	aE = cO
	goto G
I:
	m.G0 = c + 128
	m.StepsLeft = b
	return aF
}
func Fn6966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bm, bn, bo, bp, bq, h, br, bs, bt, bu, bv, bw, bx, e, N int32
	var d, q, x, au, O, by, bz, bA, bB, bC, bD, bE, f, bF, bG, av int32
	var g, bH, aw, P, bI, bJ, bK, bL, bM, Q, bN, bO, bP, y, R, ax int32
	var bQ, bR, bS, bT, bU, bV, bW, S, bX, bY, z, bZ, ay, b0, b1, A int32
	var b2, b3, az, b4, b5, aA, aB, b6, b7, b8, b9, ca, cb, T, cc, cd int32
	var ce, aC, cf, c, cg, U, aD, aE, ch, ci, V, W, r, cj, aF, ck int32
	var X, cl, cm, cn, co, cp, aG, cq, cr, aH, aI, cs, ct, cu, cv, cw int32
	var cx, cy, aJ, cz, cA, B, cB, Y, aK, cC, cD, Z, aa, C, cE, aL int32
	var cF, cG, ab, cH, aM, cI, cJ, aN, D, cK, cL, cM, cN, cO, cP, cQ int32
	var aO, cR, cS, cT, ac, aP, cU, aQ, i, cV, cW, cX, cY, cZ, c0, aR int32
	var c1, c2, s, t, c3, c4, c5, c6, c7, c8, c9, ad, da, aS, db, aT int32
	var aU, dc, dd, aV, de, ae, df, dg, af, dh, di, aW, dj, dk, aX, aY int32
	var aZ, dl, dm, dn, do, dp, dq, a0, dr, ds, dt, du, dv, a1, dw, dx int32
	var dy, dz, dA, dB, dC, E, dD, u, dE, a2, dF, F, ag, dG, a3, dH int32
	var dI, dJ, dK, dL, ah, dM, dN, dO, ai, v, aj, dP, dQ, dR, dS, dT int32
	var dU, dV, ak, dW, dX, G, dY, a4, a5, dZ, d0, H, d1, d2, al, d3 int32
	var d4, a6, d5, a7, d6, a8, a9, ba, d7, d8, d9, ea, eb, ec, am, ed int32
	var ee, ef, bb, eg, bc, eh, ei, an, ej, bd, ek, el, em, en, eo, ao int32
	var ep, eq, er, ap, aq, be, es, et, eu, ev, ew, ex, ey, ar, ez, eA int32
	var w, eB, I, J, eC, bf, eD, eE, bg, eF, K, eG, as, eH, eI, bh int32
	var eJ, bi, bj, eK, eL, eM, eN, eO, eP, at, eQ, eR, eS, bk, eT, bl int32
	var eU, j, k, l, n, o, eV, eW, eX, eY, eZ, e0, p, e1, e2, e3 int32
	_, _, _ = b3, di, dw
	L = 0
	bm = m.G1
	if bm == 2 {
		goto m
	}
	e = l0
	N = l1
	d = l2
	q = l3
	x = l4
	au = L
	O = L
n:
	by = m.G1
	if by == 2 {
		goto o
	}
	f = L
p:
	bF = m.G1
	if bF == 0 {
		goto q
	}
	g = au
r:
	bH = m.G1
	aw = 0
	if base.B2i32(bH == aw)|base.B2i32(f == aw) != 0 {
		goto s
	}
	c = x
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
	r = O
v:
	cj = m.G1
	if r != 0 {
		goto w
	}
	aF = 1
x:
	if aF != 0 {
		goto y
	}
	i = r
z:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
B:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
F:
	dA = m.G1
	if dA == 0 {
		goto G
	}
	F = e
	ag = d
H:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
	bc = F
J:
	eh = m.G1
	if eh == 0 {
		goto K
	}
	an = bc
L:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(f == 6) != 0 {
		goto M
	}
	bl = c
N:
	eU = m.G1
	if eU == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 28
	bq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = br
	N = bx
	d = bs
	q = bt
	x = bu
	au = bv
	O = bw
	goto n
a:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = o
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = n
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 28
	m.StepsLeft = b
	return 0
o:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	f = bE
	goto p
q:
	bG = m.G0
	av = bG - 16
	m.G0 = av
	g = av
	goto r
s:
	P = 0
	bI = m.G1
	if bI == 2 {
		goto P
	}
	y = x
	R = P
	ax = P
Q:
	bQ = m.G1
	if bQ == 2 {
		goto R
	}
	S = P
S:
	bX = m.G1
	if bX == 0 {
		goto T
	}
	z = ax
U:
	bZ = m.G1
	ay = 0
	if base.B2i32(bZ == ay)|base.B2i32(S == ay) != 0 {
		goto V
	}
	A = R
W:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(S == 1) != 0 {
		goto X
	}
Y:
	b5 = m.G1
	if b5 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cf = m.G1
	if cf == 1 {
		j = e
		k = d
		l = x
		n = O
		o = 0
		goto a
	}
	c = aC
	goto t
P:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	y = bN
	R = bP
	ax = bO
	goto Q
f:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aB
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(T))) = y
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = aA
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	aC = 0
	goto e
R:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	S = bW
	goto S
T:
	m.StepsLeft = b - 1
	bY = Fn9840(m, y)
	a = m.M
	b = m.StepsLeft
	z = bY
	goto U
V:
	m.StepsLeft = b - 1
	b0 = Fn7558(m, z)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aA = R
		aB = 0
		goto f
	}
	A = b0
	goto W
X:
	m.StepsLeft = b - 1
	b3 = Fn7565(m, A, y, z)
	a = m.M
	b = m.StepsLeft
	az = 1
	b4 = m.G1
	if b4 == az {
		aA = A
		aB = az
		goto f
	}
	goto Y
Z:
	aC = A
	goto e
u:
	U = *(*int32)(unsafe.Add(a, _consts[71]))
	if U != 0 {
		W = U
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, _consts[72]))
	if aD < 0 {
		W = U
		goto g
	}
	aE = aD & 16777215
	ch = *(*int32)(unsafe.Add(a, _consts[36]))
	if aE < ch {
		goto aa
	}
	V = 0
ab:
	*(*int32)(unsafe.Add(a, _consts[71])) = V
	W = V
g:
	r = W
	goto v
aa:
	ci = *(*int32)(unsafe.Add(a, uint32(aE<<4)+uint32(_consts[37])))
	V = ci
	goto ab
w:
	aF = cj
	goto x
y:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 1) != 0 {
		goto ac
	}
	aQ = r
ad:
	i = aQ
	goto z
ac:
	X = 0
	cl = m.G1
	if cl == 2 {
		goto ae
	}
	aH = X
	aI = X
af:
	cs = m.G1
	if cs == 2 {
		goto ag
	}
	aJ = X
ah:
	cz = m.G1
	if cz == 0 {
		goto ai
	}
	B = aI
aj:
	cB = m.G1
	if cB == 0 {
		goto ak
	}
	aa = aH
	C = B
al:
	cE = m.G1
	aL = 0
	if base.B2i32(cE == aL)|base.B2i32(aJ == aL) != 0 {
		goto am
	}
	ab = aa
an:
	cH = m.G1
	if cH == 0 {
		goto ao
	}
	aN = C
ap:
	D = aN
b:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aP = 1
	cU = m.G1
	if cU == aP {
		j = e
		k = d
		l = c
		n = r
		o = aP
		goto a
	}
	aQ = ac
	goto ad
ae:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(aG)))
	cr = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = cr
	aI = cq
	goto af
ar:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = C
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aa
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	ac = 0
	goto c
ag:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aJ = cy
	goto ah
ai:
	cA = *(*int32)(unsafe.Add(a, _consts[73]))
	B = cA
	goto aj
ak:
	if B != 0 {
		D = B
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[74]))
	if !(0 <= Y) {
		aa = Y
		C = 0
		goto al
	}
	aK = Y & 16777215
	cC = *(*int32)(unsafe.Add(a, _consts[36]))
	if aK < cC {
		goto as
	}
	Z = 0
at:
	*(*int32)(unsafe.Add(a, _consts[73])) = Z
	ac = Z
	goto c
as:
	cD = *(*int32)(unsafe.Add(a, uint32(aK<<4)+uint32(_consts[37])))
	Z = cD
	goto at
am:
	m.StepsLeft = b - 1
	cF = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto ar
	}
	ab = cF
	goto an
ao:
	if ab < 0 {
		D = C
		goto b
	}
	aM = ab & 16777215
	cI = *(*int32)(unsafe.Add(a, _consts[36]))
	if cI <= aM {
		D = 0
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aM<<4)+uint32(_consts[37])))
	aN = cJ
	goto ap
aq:
	ac = D
	goto c
A:
	cW = m.G1
	if cW == 2 {
		goto au
	}
	s = c
	t = d
av:
	c3 = m.G1
	if c3 == 2 {
		goto aw
	}
	ad = 0
ax:
	da = m.G1
	if t != 0 {
		goto ay
	}
	aS = 1
az:
	if aS != 0 {
		goto aA
	}
	ae = s
aB:
	df = m.G1
	if df == 0 {
		goto aC
	}
	af = t
aD:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(ad == 1) != 0 {
		goto aE
	}
aF:
	dk = m.G1
	if dk == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	du = m.G1
	if du == 1 {
		j = e
		k = d
		l = c
		n = i
		o = 2
		goto a
	}
	goto B
au:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 8
	c0 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	s = c1
	t = c2
	goto av
h:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aZ
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = aX
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aY
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	goto d
aw:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	ad = c9
	goto ax
ay:
	aS = da
	goto az
aA:
	db = m.G1
	aT = 0
	if base.B2i32(db == aT)|base.B2i32(ad == aT) != 0 {
		goto aG
	}
	aV = s
aH:
	de = m.G1
	if de == 0 {
		goto d
	}
	ae = aV
	goto aB
aG:
	aU = 0
	m.StepsLeft = b - 1
	dc = Fn3597(m, s, aU)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aX = s
		aY = t
		aZ = aU
		goto h
	}
	aV = dc
	goto aH
aC:
	dg = *(*int32)(unsafe.Add(a, uint32(t+68)))
	af = dg & 16777215
	goto aD
aE:
	m.StepsLeft = b - 1
	di = Fn3597(m, ae, af)
	a = m.M
	b = m.StepsLeft
	aW = 1
	dj = m.G1
	if dj == aW {
		aX = ae
		aY = af
		aZ = aW
		goto h
	}
	goto aF
C:
	a1 = 3
	m.StepsLeft = b - 1
	dw = Fn7565(m, c, 16952994, a1)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		j = e
		k = d
		l = c
		n = i
		o = a1
		goto a
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn7054(m, c, e, N, d, i, 47)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		j = e
		k = d
		l = c
		n = i
		o = 4
		goto a
	}
	goto F
G:
	dB = 47
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(dB)
	if q&4 != 0 {
		goto aI
	}
	E = g + 12
aJ:
	if q&1 != 0 {
		goto aK
	}
	u = E
aL:
	if q&2 != 0 {
		goto aM
	}
	a2 = u
aN:
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(dF)
	F = g + 11
	ag = u
	goto H
aI:
	dC = 109
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(dC)
	E = g + 13
	goto aJ
aK:
	dD = 105
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dD)
	u = E + 1
	goto aL
aM:
	dE = 120
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(dE)
	a2 = u + 1
	goto aN
I:
	a3 = 0
	dH = m.G1
	if dH == 2 {
		goto aO
	}
	ai = c
	v = F
	aj = a3
aP:
	dP = m.G1
	if dP == 2 {
		goto aQ
	}
	ak = a3
aR:
	dW = m.G1
	if dW == 0 {
		goto aS
	}
	G = ai
aT:
	dY = m.G1
	a4 = 0
	if base.B2i32(dY == a4)|base.B2i32(ak == a4) != 0 {
		goto aU
	}
aV:
	d0 = m.G1
	if d0 == 0 {
		goto aW
	}
	H = G
aX:
	d1 = m.G1
	if d1 == 0 {
		goto aY
	}
	al = aj
aZ:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(ak == 1) != 0 {
		goto a0
	}
	a7 = H
a1:
	d6 = m.G1
	if d6 == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eg = m.G1
	if eg == 1 {
		j = F
		k = ag
		l = c
		n = i
		o = 5
		goto a
	}
	bc = bb
	goto J
aO:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 12
	dL = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(ah)))
	dN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = dM
	v = dN
	aj = dO
	goto aP
j:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ba
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a8
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = a9
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 12
	bb = 0
	goto i
aQ:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	ak = dV
	goto aR
aS:
	if v != 0 {
		H = ai
		goto aX
	}
	dX = *(*int32)(unsafe.Add(a, _consts[13]))
	G = dX
	goto aT
aU:
	a5 = 0
	m.StepsLeft = b - 1
	Fn3993(m, G, 16845420, a5)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		a8 = G
		a9 = aj
		ba = a5
		goto j
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	m.StepsLeft = b - 1
	d2 = Fn9840(m, v)
	a = m.M
	b = m.StepsLeft
	al = d2
	goto aZ
a0:
	m.StepsLeft = b - 1
	d4 = Fn7565(m, H, v, al)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	d5 = m.G1
	if d5 == a6 {
		a8 = H
		a9 = al
		ba = a6
		goto j
	}
	a7 = d4
	goto a1
a2:
	bb = a7
	goto i
K:
	ei = *(*int32)(unsafe.Add(a, _consts[75]))
	an = ei
	goto L
M:
	bd = 0
	ek = m.G1
	if ek == 2 {
		goto a3
	}
	ap = an
	aq = c
	be = bd
a4:
	es = m.G1
	if es == 2 {
		goto a5
	}
	ar = bd
a6:
	ez = m.G1
	if ez == 0 {
		goto a7
	}
	I = aq
	J = be
a8:
	eC = m.G1
	bf = 0
	if base.B2i32(eC == bf)|base.B2i32(ar == bf) != 0 {
		goto a9
	}
	bg = I
ba:
	eF = m.G1
	if eF != 0 {
		goto bb
	}
	K = J + 8
bc:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(ar == 1) != 0 {
		goto bd
	}
	bh = K
be:
	eJ = m.G1
	if eJ == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eT = m.G1
	if eT == 1 {
		j = an
		k = ag
		l = c
		n = i
		o = 6
		goto a
	}
	bl = bk
	goto N
a3:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(ao)))
	eq = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	er = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = ep
	aq = er
	be = eq
	goto a4
l:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = bj
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(at))) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = J
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 12
	bk = 0
	goto k
a5:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ar = ey
	goto a6
a7:
	eA = m.G0
	w = eA - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aq
	eB = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = eB
	I = w + 8
	J = w
	goto a8
a9:
	m.StepsLeft = b - 1
	eD = Fn7606(m, I)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		bi = I
		bj = 0
		goto l
	}
	bg = eD
	goto ba
bb:
	K = bg
	goto bc
bd:
	as = 1
	m.StepsLeft = b - 1
	eH = Fn6087(m, as, K, ap)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == as {
		bi = K
		bj = as
		goto l
	}
	bh = eH
	goto be
bf:
	m.G0 = J + 16
	bk = bh
	goto k
O:
	m.G0 = g + 16
	m.StepsLeft = b
	return bl
}
func Fn7040(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aW, aX, aY, aZ, a0, l, a1, a2, a3, a4, a5, d, c, ai, aj int32
	var ak, a6, a7, a8, a9, ba, bb, bc, n, bd, J, K, be, g, bf, bg int32
	var bh, al, bi, bj, v, j, h, bk, am, w, bl, bm, bn, bo, bp, o int32
	var bq, br, bs, bt, bu, i, e, an, ao, x, bv, bw, bx, by, bz, bA int32
	var bB, y, bC, L, p, bD, z, bE, ap, aq, ar, N, O, bF, as, bG int32
	var bH, A, bI, bJ, bK, at, bL, P, bM, k, au, bN, av, aw, Q, ax int32
	var bO, B, R, S, bP, bQ, bR, ay, bS, az, bT, bU, T, aA, bV, bW int32
	var U, bX, aB, aC, q, bY, V, W, X, Y, Z, bZ, b0, b1, b2, b3 int32
	var b4, r, b5, b6, b7, C, b8, D, b9, ca, aa, cb, cc, aD, cd, s int32
	var ce, cf, cg, ab, ch, ci, cj, aE, ck, aF, E, cl, cm, aG, cn, aH int32
	var co, aI, cp, aJ, F, ac, ad, aK, cq, cr, aL, ae, aM, aN, cs, aO int32
	var ct, aP, af, ag, aQ, cu, cv, aR, ah, aS, aT, aU, aV, f, cw, G int32
	var H, I, cx, cy, cz, cA, cB, cC, t, cD, cE, cF int32
	u = 0
	aW = m.G1
	if aW == 2 {
		goto g
	}
	d = l0
	c = l1
	ai = u
	aj = u
	ak = u
h:
	a6 = m.G1
	if a6 == 2 {
		goto i
	}
	n = u
j:
	bd = m.G1
	if bd == 0 {
		goto k
	}
	J = ai
	K = ak
l:
	be = m.G1
	if be == 0 {
		goto m
	}
	v = J
	j = aj
	h = K
n:
	bk = m.G1
	am = 0
	if base.B2i32(bk == am)|base.B2i32(n == am) != 0 {
		goto o
	}
	D = v
p:
	b9 = m.G1
	if b9 == 0 {
		goto q
	}
	aa = D
r:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	s = aa
t:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
	ab = j
v:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(n == 3) != 0 {
		goto w
	}
	aE = s
x:
	ck = m.G1
	if ck == 0 {
		goto y
	}
	aV = h
z:
	f = aV
a:
	cw = m.G1
	if cw == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 20
	a0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = a1
	c = a5
	ai = a2
	aj = a3
	ak = a4
	goto h
b:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = I
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = h
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 20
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
	n = bc
	goto j
k:
	J = base.B2i32(d == c)
	K = 6
	goto l
m:
	if J != 0 {
		f = K
		goto a
	}
	g = 0
	if c == g {
		f = g
		goto a
	}
	if c&3 != 0 {
		f = g
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf&31 != 13 {
		f = g
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if bg == 0 {
		f = g
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bh == 0 {
		f = g
		goto a
	}
	al = 12
	bi = *(*int32)(unsafe.Add(a, uint32(c+al)))
	bj = *(*int32)(unsafe.Add(a, uint32(d+al)))
	v = bj
	j = bi
	h = g
	goto n
o:
	w = 0
	bl = m.G1
	if bl == 2 {
		goto B
	}
	i = v
	e = j
	an = w
	ao = w
	x = w
C:
	bv = m.G1
	if bv == 2 {
		goto D
	}
	y = w
E:
	bC = m.G1
	if bC == 0 {
		goto F
	}
	L = an
	p = ao
G:
	bD = m.G1
	if bD == 0 {
		goto H
	}
	z = L
I:
	bE = m.G1
	if bE == 0 {
		goto J
	}
	O = z
K:
	bF = m.G1
	as = 0
	if base.B2i32(bF == as)|base.B2i32(y == as) != 0 {
		goto L
	}
	A = O
M:
	bI = m.G1
	if bI|A == 0 {
		goto N
	}
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(y == 1) != 0 {
		goto O
	}
	P = i
P:
	bM = m.G1
	if bM == 0 {
		goto Q
	}
	k = P
	au = A
R:
	bN = m.G1
	if bN == 0 {
		goto S
	}
	B = au
	R = p
	S = x
T:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(y == 2) != 0 {
		goto U
	}
	ay = R
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	aC = B
X:
	q = aC
c:
	bY = m.G1
	if bY == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b8 = m.G1
	if b8 == 1 {
		G = v
		H = j
		I = 0
		goto b
	}
	D = C
	goto p
B:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	br = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = bq
	e = bu
	an = br
	ao = bs
	x = bt
	goto C
e:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = Z
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Y
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 20
	C = 0
	goto d
D:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	y = bB
	goto E
F:
	L = 6
	p = base.B2i32(i == e)
	goto G
H:
	if p != 0 {
		q = L
		goto c
	}
	z = base.B2i32(e == 0)
	goto I
J:
	if z != 0 {
		N = z
		goto f
	}
	ap = e & 3
	if ap != 0 {
		N = ap
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = base.B2i32(aq&31 == 5)
	if aq&31 == 5 {
		k = i
		au = ar
		goto R
	}
	N = ar
f:
	O = N
	goto K
L:
	m.StepsLeft = b - 1
	bG = Fn8734(m, e, 3377)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		V = i
		W = O
		X = p
		Y = x
		Z = 0
		goto e
	}
	A = bG
	goto M
N:
	C = 0
	goto d
O:
	m.StepsLeft = b - 1
	bK = Fn3123(m, e, i)
	a = m.M
	b = m.StepsLeft
	at = 1
	bL = m.G1
	if bL == at {
		V = i
		W = A
		X = p
		Y = x
		Z = at
		goto e
	}
	P = bK
	goto P
Q:
	C = P
	goto d
S:
	av = 0
	aw = 12
	Q = *(*int32)(unsafe.Add(a, uint32(k+aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(e+aw)))
	bO = base.B2i32(Q != ax)
	if Q != ax {
		q = av
		goto c
	}
	B = av
	R = bO
	S = Q
	goto T
U:
	m.StepsLeft = b - 1
	bQ = Fn7639(m, k, e)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		V = k
		W = B
		X = R
		Y = S
		Z = 2
		goto e
	}
	ay = bQ
	goto V
W:
	if ay == 0 {
		q = B
		goto c
	}
	az = k + 16
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if bT&32 != 0 {
		goto Z
	}
	T = az
aa:
	aA = e + 16
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bV&32 != 0 {
		goto ab
	}
	U = aA
ac:
	if U == T {
		q = 6
		goto c
	}
	m.StepsLeft = b - 1
	bX = Fn9657(m, T, U, S)
	a = m.M
	b = m.StepsLeft
	if bX != 0 {
		goto ad
	}
	aB = 6
ae:
	aC = aB
	goto X
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(az)))
	T = bU
	goto aa
ab:
	bW = *(*int32)(unsafe.Add(a, uint32(aA)))
	U = bW
	goto ac
ad:
	aB = 0
	goto ae
Y:
	C = q
	goto d
q:
	ca = base.B2i32(D == 0)
	if D == 0 {
		f = h
		goto a
	}
	aa = ca
	goto r
s:
	m.StepsLeft = b - 1
	cc = Fn7019(m, d)
	a = m.M
	b = m.StepsLeft
	aD = 1
	cd = m.G1
	if cd == aD {
		G = aa
		H = j
		I = aD
		goto b
	}
	s = cc
	goto t
u:
	m.StepsLeft = b - 1
	cf = Fn7019(m, c)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		G = s
		H = j
		I = 2
		goto b
	}
	ab = cf
	goto v
w:
	m.StepsLeft = b - 1
	ci = Fn6977(m, s, ab)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		G = s
		H = ab
		I = 3
		goto b
	}
	aE = ci
	goto x
y:
	if aE == 0 {
		f = h
		goto a
	}
	aF = 28
	E = *(*int32)(unsafe.Add(a, uint32(d+aF)))
	cl = *(*int32)(unsafe.Add(a, uint32(c+aF)))
	if E != cl {
		f = h
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = cm & 8192
	if aG != 0 {
		goto af
	}
	aH = d + 36
ag:
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = co & 8192
	if aI != 0 {
		goto ah
	}
	aJ = c + 36
ai:
	F = E << 2
	if F != 0 {
		goto aj
	}
ak:
	aN = 0
al:
	if aN != 0 {
		f = h
		goto a
	}
	if aG != 0 {
		goto am
	}
	aO = E<<2 + d + 36
an:
	if aI != 0 {
		goto ao
	}
	aP = c + E<<2 + 36
ap:
	if F != 0 {
		goto aq
	}
ar:
	aT = 0
as:
	if aT != 0 {
		goto at
	}
	aU = 6
au:
	aV = aU
	goto z
af:
	cn = *(*int32)(unsafe.Add(a, uint32(d+44)))
	aH = cn
	goto ag
ah:
	cp = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aJ = cp
	goto ai
aj:
	ac = aH
	ad = aJ
	aK = F
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aL = cq - cr
	if aL != 0 {
		aN = aL
		goto al
	}
	ae = 1
	aM = aK - ae
	if aM != 0 {
		ac = ac + ae
		ad = ad + ae
		aK = aM
		goto av
	}
	goto ak
am:
	cs = *(*int32)(unsafe.Add(a, uint32(d+48)))
	aO = cs
	goto an
ao:
	ct = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aP = ct
	goto ap
aq:
	af = aO
	ag = aP
	aQ = F
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	aR = cu - cv
	if aR != 0 {
		aT = aR
		goto as
	}
	ah = 1
	aS = aQ - ah
	if aS != 0 {
		af = af + ah
		ag = ag + ah
		aQ = aS
		goto aw
	}
	goto ar
at:
	aU = 0
	goto au
A:
	m.StepsLeft = b
	return f
}
func Fn7096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, af, ag, ah, ai, aj, f, ak, al, am, an, ao, ap, aq, j, h int32
	var w, k, i, x, D, ar, as, at, au, av, aw, ax, y, ay, d, az int32
	var aA, aB, l, c, E, aC, F, aD, G, z, A, n, aE, H, o, aF int32
	var aG, p, aH, aI, I, q, r, s, aJ, aK, J, t, K, L, aL, B int32
	var aM, aN, aO, aP, aQ, N, aR, aS, e, O, aT, aU, aV, aW, aX, aY int32
	var aZ, C, a0, a1, a2, a3, P, u, Q, a4, R, a5, S, a6, a7, a8 int32
	var T, a9, U, ba, bb, bc, bd, be, bf, V, bg, bh, bi, W, bj, bk int32
	var bl, X, Y, bm, Z, aa, ab, ac, ad, bn, bo, bp, bq, br, bs, g int32
	var bt, bu, bv int32
	var ae int64
	v = 0
	af = m.G1
	if af == 2 {
		goto e
	}
	j = l0
	h = l1
	w = l2
	k = l3
	i = l4
	x = l6
	D = v
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	y = v
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	c = D
	E = v
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	A = k
	n = i
l:
	aE = m.G1
	H = 0
	if base.B2i32(aE == H)|base.B2i32(y == H) != 0 {
		goto m
	}
	p = A
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	I = h
p:
	q = I
	r = p
	s = n
b:
	aJ = m.G1
	aK = m.G1
	if aK != 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	t = J
	K = base.B2i32(J == 0)
r:
	if K != 0 {
		goto s
	}
	L = 1
t:
	if L != 0 {
		goto u
	}
v:
	bl = m.G1
	if bl == 0 {
		goto w
	}
	X = s
x:
	Y = X
y:
	bm = m.G1
	if bm == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 28
	aj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	j = ak
	h = al
	w = am
	k = an
	i = ao
	x = ap
	D = aq
	goto f
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ad
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ac
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 28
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
	y = ax
	goto h
i:
	m.StepsLeft = b - 1
	d = Fn9848(m, 400)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	if d == 0 {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, _consts[76]))
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if aA == 0 {
		goto B
	}
C:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d+392))) = l
	*(*int32)(unsafe.Add(a, uint32(d+100))) = l
	*(*int32)(unsafe.Add(a, uint32(d+68))) = l
	*(*int32)(unsafe.Add(a, uint32(d+56))) = l
	c = d
	E = az
	goto j
A:
	m.StepsLeft = b
	return -5
B:
	aB = 1
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(aB)
	goto C
k:
	if i == 0 {
		goto D
	}
	F = 384
	if k&F == F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c+60))) = i
	*(*int32)(unsafe.Add(a, uint32(c+76))) = 0
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = l5
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c+384))) = ae
	*(*int32)(unsafe.Add(a, uint32(c+72))) = E
	*(*int64)(unsafe.Add(a, uint32(c+4))) = ae
	aD = *(*int32)(unsafe.Add(a, uint32(l5+12)))
	G = aD | k
	if k&64 != 0 {
		goto F
	}
	z = G
G:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = z
	A = z
	n = 0
	goto l
D:
	q = h
	r = -21
	s = i
	goto b
E:
	q = h
	r = -403
	s = i
	goto b
F:
	z = G & -9
	goto G
m:
	o = 0
	m.StepsLeft = b - 1
	aF = Fn7064(m, c, h, w, x, o, o, o)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		Z = h
		aa = A
		ab = n
		ac = c
		ad = o
		goto c
	}
	p = aF
	goto n
o:
	aI = base.B2i32(p == 0)
	if p == 0 {
		Y = n
		goto y
	}
	I = aI
	goto p
q:
	t = c
	K = q
	goto r
s:
	L = aJ
	goto t
u:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(y == 1) != 0 {
		goto H
	}
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
K:
	goto v
H:
	B = 0
	aM = m.G1
	if aM == 2 {
		goto L
	}
	e = t
	O = B
M:
	aT = m.G1
	if aT == 2 {
		goto N
	}
	C = B
O:
	a0 = m.G1
	if a0 == 0 {
		goto P
	}
	u = O
	Q = B
Q:
	a4 = m.G1
	R = 0
	if Q&base.B2i32(a4 == R) == R {
		goto R
	}
S:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(C == 1) != 0 {
		goto T
	}
a:
	W = 1
	bj = m.G1
	if bj == W {
		Z = q
		aa = r
		ab = s
		ac = t
		ad = W
		goto c
	}
	goto I
L:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 8
	aQ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	aS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = aR
	O = aS
	goto M
d:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = U
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(V))) = e
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = u
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 8
	goto a
N:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	C = aZ
	goto O
P:
	if e == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn9849(m, a1)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(e+100)))
	m.StepsLeft = b - 1
	Fn9849(m, a2)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(e+56)))
	m.StepsLeft = b - 1
	Fn9849(m, a3)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(e+392)))
	u = P
	Q = base.B2i32(P == 0)
	goto Q
R:
	a5 = m.G1
	S = 0
	if base.B2i32(a5 == S)|base.B2i32(C == S) != 0 {
		goto U
	}
V:
	a7 = m.G1
	if a7 == 0 {
		goto W
	}
X:
	goto S
U:
	m.StepsLeft = b - 1
	Fn7059(m, u)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		U = 0
		goto d
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn9849(m, u)
	a = m.M
	b = m.StepsLeft
	goto X
T:
	m.StepsLeft = b - 1
	Fn7149(m, e)
	a = m.M
	b = m.StepsLeft
	T = 1
	a9 = m.G1
	if a9 == T {
		U = T
		goto d
	}
	goto a
J:
	m.StepsLeft = b - 1
	Fn9849(m, t)
	a = m.M
	b = m.StepsLeft
	goto K
w:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	X = r
	goto x
z:
	m.StepsLeft = b
	return Y
}
func Fn7124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, Z, aa, ab, ac, ad, c, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, D, f, E, n, F, g, G, H, I, J, ao, ap, aq, ar, as int32
	var at, au, t, av, u, aw, K, v, w, x, e, j, L, y, z, ax int32
	var ay, az, o, aA, N, aB, aC, k, aD, aE, A, aF, O, P, Q, aG int32
	var B, l, aH, aI, p, aJ, aK, R, aL, h, aM, S, T, U, V, q int32
	var r, aN, s, C, aO, aP, W, X, Y, aQ, aR, aS, aT, aU, aV, d int32
	var aW, aX, aY int32
	i = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	D = l0
	f = l1
	E = l2
	n = l3
	F = i
	g = 18108848
	G = i
	H = i
	I = i
	J = i
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	t = i
g:
	av = m.G1
	if av != 0 {
		goto h
	}
	u = base.B2i32(n <= 0)
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	K = G
	v = H
	w = I
	x = J
k:
	e = D
	j = E
	L = n
	y = u
	z = K
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = m.G1
	if ax == 0 {
		goto m
	}
	o = L
n:
	aA = m.G1
	N = 0
	if base.B2i32(aA == N)|base.B2i32(t == N) != 0 {
		goto o
	}
	k = o
p:
	aD = m.G1
	if aD == 0 {
		goto q
	}
	B = k
	l = y
r:
	aH = m.G1
	if aH == 0 {
		goto s
	}
	p = B
t:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(t == 1) != 0 {
		goto u
	}
	h = l
v:
	aM = m.G1
	if aM == 0 {
		goto w
	}
	U = p
	V = h
x:
	q = U
	r = V
a:
	aN = m.G1
	if aN == 0 {
		goto y
	}
b:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 40
	ad = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	am = *(*int32)(unsafe.Add(a, uint32(c)+36))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = an
	f = af
	E = ag
	n = ah
	F = ai
	g = ae
	G = aj
	H = ak
	I = al
	J = am
	goto e
c:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = Y
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = x
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 40
	m.StepsLeft = b
	return 0
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	t = au
	goto g
h:
	u = F
	goto i
j:
	if u != 0 {
		goto b
	}
	K = n + 1
	v = g + 20
	w = g + 12
	x = g + 8
	goto k
m:
	if !(uint32(f) <= uint32(e)) {
		az = *(*int32)(unsafe.Add(a, uint32(v)))
		o = az
		goto n
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	m.StepsLeft = b
	return ay
o:
	m.StepsLeft = b - 1
	aB = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, e, f, g)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		W = o
		X = y
		Y = 0
		goto c
	}
	k = aB
	goto p
q:
	if uint32(k) <= 127 {
		goto A
	}
	A = k
B:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[78]))))
	if A != O {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	B = Q
	l = base.B2i32(Q == aG)
	goto r
A:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[78]))))
	A = aE
	goto B
C:
	if uint32(A) < uint32(O) {
		goto D
	}
	P = -1
E:
	m.StepsLeft = b
	return P
D:
	P = 1
	goto E
s:
	if l != 0 {
		q = B
		r = l
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	p = aI
	goto t
u:
	m.StepsLeft = b - 1
	aK = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, e, f, g)
	a = m.M
	b = m.StepsLeft
	R = 1
	aL = m.G1
	if aL == R {
		W = p
		X = l
		Y = R
		goto c
	}
	h = aK
	goto v
w:
	if 0 < h {
		goto F
	}
	T = base.B2i32(-2 < h)
	if -2 < h {
		q = 1
		r = T
		goto a
	}
	U = f - e
	V = T
	goto x
F:
	if uint32(f) < uint32(e+h) {
		goto G
	}
	S = h
H:
	q = S
	r = h
	goto a
G:
	S = f - e
	goto H
y:
	s = 1
	C = z - s
	aO = base.B2i32(uint32(s) < uint32(C))
	if uint32(s) < uint32(C) {
		e = e + q
		j = j + s
		L = aO
		y = r
		z = C
		goto l
	}
	goto b
z:
	m.StepsLeft = b
	return 0
}
func Fn7167(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, G, j, k, l, n, H, o, p, q, r, I, d, f, J, K int32
	var L, s, t, u, v, w, x, e, N, y, O, z, P, A, Q, B int32
	var C, R, D, c, E, S, g, T, F, h, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad int64
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	G = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if G != 0 {
		goto i
	}
	switch i {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
e:
	d = -1
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	J = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if J != 0 {
		goto l
	}
	switch f {
	case 0:
		s = 3
		t = 4
		goto g
	case 1:
		goto m
	default:
	}
b:
	m.StepsLeft = b
	return
i:
	switch i {
	case 0:
		goto n
	case 1:
	default:
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if H != -1 {
		goto e
	}
	d = 2
	goto c
n:
	j = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if k == j {
		goto o
	}
	l = j
p:
	if k != 1 {
		goto q
	}
	n = 0
r:
	d = n
	goto c
o:
	l = 1
	goto p
q:
	n = l
	goto r
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if I != -1 {
		goto e
	}
	d = 5
	goto c
j:
	o = -1
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if p == o {
		goto s
	}
	q = o
t:
	if p == 1 {
		goto u
	}
	r = q
v:
	d = r
	goto c
s:
	q = 4
	goto t
u:
	r = 3
	goto v
f:
	if d < 0 {
		goto b
	}
	if e < 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e*24+d<<2)+uint32(_consts[79])))
	switch N {
	case 0:
		goto w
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
	default:
	}
d:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = D
	if l1 == D {
		goto h
	}
	c = l1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 <= uint32(E-8) {
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	m.StepsLeft = b - 1
	Fn7158(m, T)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn9849(m, c)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		c = F
		goto C
	}
h:
	goto b
g:
	u = -1
	v = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if v != u {
		goto E
	}
	w = t
F:
	if v == 1 {
		goto G
	}
	x = w
H:
	e = x
	goto f
l:
	switch f {
	case 0:
		s = f
		t = 1
		goto g
	case 1:
	default:
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if K != -1 {
		goto b
	}
	e = 2
	goto f
m:
	L = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if L != -1 {
		goto b
	}
	e = 5
	goto f
E:
	w = u
	goto F
G:
	x = s
	goto H
x:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = R
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l1
	m.StepsLeft = b
	return
B:
	B = 12
	*(*int32)(unsafe.Add(a, uint32(l0+B))) = 0
	C = 16
	*(*int64)(unsafe.Add(a, uint32(l0+C))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1+B))) = 1
	*(*int64)(unsafe.Add(a, uint32(l1+C))) = 8589934591
	m.StepsLeft = b
	return
A:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 4294967296
	A = 8
	Q = *(*int32)(unsafe.Add(a, uint32(l1+A)))
	*(*int32)(unsafe.Add(a, uint32(l0+A))) = Q
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = -4294967296
	z = 8
	P = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	*(*int32)(unsafe.Add(a, uint32(l0+z))) = P
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = -4294967296
	y = 8
	O = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	*(*int32)(unsafe.Add(a, uint32(l0+y))) = O
	goto d
a:
	m.StepsLeft = b - 1
	Fn9849(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
I:
	Y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn7158(m, Y)
	a = m.M
	b = m.StepsLeft
	goto a
J:
	X = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn9849(m, X)
	a = m.M
	b = m.StepsLeft
	goto a
K:
	W = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.StepsLeft = b - 1
	Fn7158(m, W)
	a = m.M
	b = m.StepsLeft
	goto a
L:
	V = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn7158(m, V)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	h = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn9849(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, h)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	switch E {
	case 0:
	case 1:
		goto M
	default:
		goto a
	case 4:
		goto J
	case 5:
		goto L
	case 6:
		goto K
	case 7:
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if S == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if g == 0 {
		goto a
	}
	if g == c+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9849(m, g)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn7240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aw, ax, ay, az, aA, d, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var c, K, u, L, ab, ac, N, g, h, aK, aL, aM, aN, aO, aP, aQ int32
	var l, aR, ad, O, P, n, aS, ae, i, aT, aU, aV, aW, aX, o, aY int32
	var aZ, a0, a1, a2, Q, R, p, af, ag, a3, a4, a5, a6, a7, a8, a9 int32
	var S, ba, bb, T, ah, bc, U, ai, v, bd, be, w, bf, aj, ak, bg int32
	var bh, V, bi, bj, bk, bl, W, bm, bn, al, bo, am, bp, an, ao, ap int32
	var bq, br, bs, bt, bu, bv, q, bw, bx, by, aq, bz, j, bA, k, bB int32
	var bC, ar, as, X, r, s, bD, x, Y, Z, bE, at, bF, bG, au, bH int32
	var av, bI, y, bJ, z, A, bK, bL, bM, aa, bN, t, B, C, D, bO int32
	var bP, bQ, E, F, G, H, I, J, bR, bS, bT, bU, bV, bW, e, bX int32
	var bY, bZ int32
	f = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	c = l0
	K = l1
	u = l2
	L = l3
	ab = f
	ac = f
	N = f
	g = f
	h = f
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	l = f
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	P = ab
	n = ac
j:
	aS = m.G1
	ae = 0
	if base.B2i32(aS == ae)|base.B2i32(l == ae) != 0 {
		goto k
	}
	j = N
l:
	bA = m.G1
	if bA != 0 {
		goto m
	}
	k = base.B2i32(c == 0)
n:
	bB = m.G1
	if bB == 0 {
		goto o
	}
	X = k
	r = g
	s = h
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	Z = X
r:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	bG = m.G1
	if bG == 0 {
		goto u
	}
	au = Z
v:
	bH = m.G1
	if bH == 0 {
		goto w
	}
	z = c
	A = au
x:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	aa = z
z:
	bN = m.G1
	if bN == 0 {
		goto A
	}
	t = aa
	B = A
	C = r
	D = s
b:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(l == 3) != 0 {
		goto B
	}
C:
	bQ = m.G1
	if bQ == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 36
	aA = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aB
	K = aJ
	u = aC
	L = aD
	ab = aE
	ac = aF
	N = aG
	g = aH
	h = aI
	goto f
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = J
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 36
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
	l = aQ
	goto h
i:
	ad = m.G0
	O = ad - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = c
	P = ad
	n = O
	goto j
k:
	i = 0
	aT = m.G1
	if aT == 2 {
		goto E
	}
	Q = i
	R = i
	p = 18080988
	af = i
	ag = i
F:
	a3 = m.G1
	if a3 == 2 {
		goto G
	}
	S = i
H:
	ba = m.G1
	if ba == 0 {
		goto I
	}
	U = af
	ai = i
	v = ag
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	w = Q
L:
	bf = m.G1
	aj = 0
	if base.B2i32(bf == aj)|base.B2i32(S == aj) != 0 {
		goto M
	}
N:
	bh = m.G1
	if bh == 0 {
		goto O
	}
	V = w
P:
	bi = m.G1
	if bi == 0 {
		goto Q
	}
	W = v
R:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(S == 1) != 0 {
		goto S
	}
	am = p
T:
	bp = m.G1
	if bp == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bz = m.G1
	if bz == 1 {
		E = c
		F = P
		G = N
		H = g
		I = h
		J = 0
		goto a
	}
	j = aq
	goto l
E:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Q = aY
	R = aZ
	p = a0
	af = a2
	ag = a1
	goto F
d:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ap
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = U
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
	aq = 0
	goto c
G:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	S = a9
	goto H
I:
	bb = m.G0
	T = bb - 16
	m.G0 = T
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ah
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(p+60))))
	U = T
	ai = base.B2i32(bc&2 == 0)
	v = ah
	goto J
K:
	if ai != 0 {
		V = Q
		goto P
	}
	be = *(*int32)(unsafe.Add(a, _consts[46]))
	w = be
	goto L
M:
	ak = 0
	m.StepsLeft = b - 1
	Fn3993(m, w, 16910086, ak)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		an = w
		ao = v
		ap = ak
		goto d
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(v+28)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+328)))
	W = bl
	goto R
S:
	m.StepsLeft = b - 1
	bn = Fn4471(m, W, V, 0, R, p, 24)
	a = m.M
	b = m.StepsLeft
	al = 1
	bo = m.G1
	if bo == al {
		an = V
		ao = W
		ap = al
		goto d
	}
	am = bn
	goto T
U:
	m.G0 = U + 16
	aq = am
	goto c
m:
	k = P
	goto n
o:
	if k != 0 {
		t = c
		B = k
		C = g
		D = h
		goto b
	}
	if c&3 != 0 {
		t = c
		B = k
		C = g
		D = h
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if bC&31 != 12 {
		t = c
		B = k
		C = g
		D = h
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	as = ar & -2
	X = as
	r = ar
	s = as
	goto p
q:
	x = X
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 18080924 {
		au = x
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if Y != 0 {
		x = Y
		goto V
	}
	Z = Y
	goto r
s:
	m.StepsLeft = b - 1
	Fn4019(m, s, 18080924)
	a = m.M
	b = m.StepsLeft
	at = 1
	bF = m.G1
	if bF == at {
		E = c
		F = Z
		G = j
		H = r
		I = s
		J = at
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	av = c + 20
	if r&1 == 0 {
		goto W
	}
	y = av
X:
	*(*int32)(unsafe.Add(a, uint32(y+8))) = u
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	z = bJ
	A = j + 20
	goto x
W:
	bI = *(*int32)(unsafe.Add(a, uint32(av)))
	y = bI
	goto X
y:
	m.StepsLeft = b - 1
	bL = Fn7242(m, z, 4024, K, u, L)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		E = z
		F = A
		G = j
		H = r
		I = s
		J = 2
		goto a
	}
	aa = bL
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(A))) = aa
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	m.G0 = n + 16
	m.StepsLeft = b
	return j
B:
	m.StepsLeft = b - 1
	Fn4020(m, t, 16828281)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		E = t
		F = B
		G = j
		H = C
		I = D
		J = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7288(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aX, aY, aZ, a0, a1, e, a2, a3, a4, a5, a6, a7, a8, n, u int32
	var J, o, p, X, Y, a9, ba, bb, bc, bd, be, bf, i, bg, bh, Z int32
	var bi, c, v, bj, aa, K, bk, bl, bm, bn, bo, w, bp, bq, br, bs int32
	var L, x, ab, ac, bt, bu, bv, bw, bx, by, bz, ad, bA, bB, N, ae int32
	var O, P, bC, af, ag, bD, bE, ah, bF, bG, bH, bI, bJ, bK, bL, y int32
	var bM, bN, bO, ai, bP, j, bQ, z, bR, bS, aj, bT, bU, bV, bW, bX int32
	var Q, bY, ak, bZ, b0, b1, b2, b3, b4, b5, al, b6, am, b7, A, b8 int32
	var an, ao, b9, ca, d, cb, ap, aq, ar, cc, as, cd, ce, cf, cg, ch int32
	var ci, cj, R, ck, cl, cm, S, at, cn, au, av, T, co, B, cp, cq int32
	var aw, cr, cs, ct, cu, cv, ax, cw, cx, C, ay, cy, cz, cA, cB, cC int32
	var cD, cE, az, cF, cG, D, cH, aA, U, cI, cJ, k, cK, aB, cL, aC int32
	var cM, cN, cO, cP, cQ, cR, aD, cS, cT, cU, aE, cV, aF, aG, V, cW int32
	var E, cX, cY, aH, cZ, c0, c1, c2, c3, aI, c4, c5, F, aJ, c6, c7 int32
	var c8, c9, da, db, dc, aK, dd, de, G, df, aL, W, dg, dh, l, di int32
	var aM, dj, aN, dk, dl, dm, dn, do, dp, aO, dq, dr, ds, aP, dt, aQ int32
	var aR, H, du, dv, aS, dw, dx, aT, aU, dy, q, r, s, dz, dA, dB int32
	var dC, dD, dE, f, dF, dG, dH int32
	var dI, t, dJ, dK, h, aV, aW, g int64
	I = 0
	aX = m.G1
	if aX == 2 {
		goto f
	}
	n = l0
	u = l1
	t = l2
	J = l3
	o = l4
	p = l5
	X = I
	Y = I
g:
	a9 = m.G1
	if a9 == 2 {
		goto h
	}
	i = I
i:
	bg = m.G1
	if bg == 0 {
		goto j
	}
	c = X
	v = Y
k:
	bj = m.G1
	aa = 0
	if base.B2i32(bj == aa)|base.B2i32(i == aa) != 0 {
		goto l
	}
	j = v
m:
	bQ = m.G1
	if bQ == 0 {
		goto n
	}
	z = n
o:
	bR = m.G1
	if bR|z != 0 {
		goto p
	}
	av = 1
	T = base.I32_wrap_i64(t)<<(uint(av)%32) | av
q:
	co = m.G1
	if co == 0 {
		goto r
	}
	B = T
s:
	cp = m.G1
	if cp|B != 0 {
		goto t
	}
	aG = 1
	V = o<<(uint(aG)%32) | aG
u:
	cW = m.G1
	if cW == 0 {
		goto v
	}
	E = V
w:
	cX = m.G1
	if cX|E != 0 {
		goto x
	}
	aR = 1
	H = p<<(uint(aR)%32) | aR
y:
	du = m.G1
	if du == 0 {
		goto z
	}
A:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 4) != 0 {
		goto B
	}
	aT = H
C:
	aU = aT
D:
	dy = m.G1
	if dy == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 36
	a1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	dI = *(*int64)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = a2
	u = a8
	t = dI
	J = a3
	o = a4
	p = a5
	X = a6
	Y = a7
	goto g
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = s
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 36
	m.StepsLeft = b
	return 0
h:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	i = bf
	goto i
j:
	bh = m.G0
	Z = bh - 32
	m.G0 = Z
	bi = *(*int32)(unsafe.Add(a, _consts[80]))
	c = Z
	v = bi
	goto k
l:
	K = 0
	bk = m.G1
	if bk == 2 {
		goto F
	}
	L = n
	x = v
	ab = K
	ac = K
G:
	bt = m.G1
	if bt == 2 {
		goto H
	}
	ad = K
I:
	bA = m.G1
	if bA == 0 {
		goto J
	}
	O = ab
	P = ac
K:
	bC = m.G1
	af = 0
	if base.B2i32(bC == af)|base.B2i32(ad == af) != 0 {
		goto L
	}
	ah = x
M:
	bF = m.G1
	if bF == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bP = m.G1
	if bP == 1 {
		q = n
		r = v
		s = 0
		goto a
	}
	j = ai
	goto m
F:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	br = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+12))
	L = bp
	x = bq
	ab = bs
	ac = br
	goto G
O:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ag
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = O
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	ai = 0
	goto c
H:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ad = bz
	goto I
J:
	bB = m.G0
	N = bB - 16
	m.G0 = N
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ae
	O = ae
	P = N
	goto K
L:
	ag = 0
	m.StepsLeft = b - 1
	bD = Fn8635(m, O, L, x, ag)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto O
	}
	ah = bD
	goto M
N:
	m.G0 = P + 16
	ai = ah
	goto c
n:
	if j == 0 {
		aU = 10
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	z = base.B2i32(2147483647 < uint64(t+1073741824))
	goto o
p:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 1) != 0 {
		goto P
	}
	au = z
Q:
	T = au
	goto q
P:
	aj = 0
	bT = m.G1
	if bT == 2 {
		goto R
	}
	h = t
	ak = aj
	aV = 0
S:
	bZ = m.G1
	if bZ == 2 {
		goto T
	}
	al = aj
U:
	b6 = m.G1
	if b6 == 0 {
		goto V
	}
	A = ak
	g = aV
W:
	b8 = m.G1
	an = 0
	if base.B2i32(b8 == an)|base.B2i32(al == an) != 0 {
		goto X
	}
	d = A
Y:
	cb = m.G1
	if cb == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	at = 1
	cn = m.G1
	if cn == at {
		q = z
		r = j
		s = at
		goto a
	}
	au = S
	goto Q
R:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 20
	bX = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bX)))
	dJ = *(*int64)(unsafe.Add(a, uint32(Q)))
	dK = *(*int64)(unsafe.Add(a, uint32(Q)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	h = dJ
	ak = bY
	aV = dK
	goto S
aa:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int64)(unsafe.Add(a, uint32(R))) = h
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(R)+12)) = g
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
	S = 0
	goto b
T:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	al = b5
	goto U
V:
	if !(uint64(h+1073741824) <= 2147483647) {
		aW = h >> 63
		b7 = *(*int32)(unsafe.Add(a, _consts[5]))
		A = b7
		g = aW ^ h - aW
		goto W
	}
	am = 1
	S = base.I32_wrap_i64(h)<<(uint(am)%32) | am
	goto b
X:
	ao = 1
	m.StepsLeft = b - 1
	b9 = Fn3252(m, A, 2, ao)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == ao {
		goto aa
	}
	d = b9
	goto Y
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap&16384 != 0 {
		goto ab
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(cc))) = g
	if 4294967296 <= uint64(g) {
		goto ac
	}
	as = base.B2i32(base.I32_wrap_i64(g) != 0)
ad:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = as
ae:
	if h < 0 {
		goto af
	}
ag:
	S = d
	goto b
ab:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = g
	if base.I32_wrap_i64(g) != 0 {
		goto ah
	}
	aq = 0
ai:
	if 4294967296 <= uint64(g) {
		goto aj
	}
	ar = aq
ak:
	*(*int32)(unsafe.Add(a, uint32(d))) = ap&-16744449 | ar
	goto ae
ah:
	aq = 32768
	goto ai
aj:
	ar = 65536
	goto ak
ac:
	as = 2
	goto ad
af:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cd & -8193
	goto ag
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	B = base.B2i32(1073741823 < uint32(o))
	goto s
t:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 2) != 0 {
		goto al
	}
	aF = B
am:
	V = aF
	goto u
al:
	aw = 0
	cr = m.G1
	if cr == 2 {
		goto an
	}
	C = o
	ay = aw
ao:
	cy = m.G1
	if cy == 2 {
		goto ap
	}
	az = aw
aq:
	cF = m.G1
	if cF == 0 {
		goto ar
	}
	D = ay
as:
	cH = m.G1
	aA = 0
	if base.B2i32(cH == aA)|base.B2i32(az == aA) != 0 {
		goto at
	}
	k = D
au:
	cK = m.G1
	if cK == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cV = m.G1
	if cV == 1 {
		q = B
		r = j
		s = 2
		goto a
	}
	aF = aE
	goto am
an:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 8
	cv = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(ax)))
	cx = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	C = cw
	ay = cx
	goto ao
aw:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = C
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = D
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	aE = 0
	goto d
ap:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	az = cE
	goto aq
ar:
	cG = *(*int32)(unsafe.Add(a, _consts[5]))
	D = cG
	goto as
at:
	U = 1
	m.StepsLeft = b - 1
	cI = Fn3252(m, D, U, U)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == U {
		goto aw
	}
	k = cI
	goto au
av:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if aB&16384 != 0 {
		goto ax
	}
	cL = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = C
	aC = 1
ay:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = aC
	aE = k
	goto d
ax:
	*(*int32)(unsafe.Add(a, uint32(k))) = aB&-16744449 | 32768
	aC = C
	goto ay
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	E = base.B2i32(1073741823 < uint32(p))
	goto w
x:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 3) != 0 {
		goto az
	}
	aQ = E
aA:
	H = aQ
	goto y
az:
	aH = 0
	cZ = m.G1
	if cZ == 2 {
		goto aB
	}
	F = p
	aJ = aH
aC:
	c6 = m.G1
	if c6 == 2 {
		goto aD
	}
	aK = aH
aE:
	dd = m.G1
	if dd == 0 {
		goto aF
	}
	G = aJ
aG:
	df = m.G1
	aL = 0
	if base.B2i32(df == aL)|base.B2i32(aK == aL) != 0 {
		goto aH
	}
	l = G
aI:
	di = m.G1
	if di == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dt = m.G1
	if dt == 1 {
		q = E
		r = j
		s = 3
		goto a
	}
	aQ = aP
	goto aA
aB:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	F = c4
	aJ = c5
	goto aC
aK:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = F
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = G
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 8
	aP = 0
	goto e
aD:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	aK = dc
	goto aE
aF:
	de = *(*int32)(unsafe.Add(a, _consts[5]))
	G = de
	goto aG
aH:
	W = 1
	m.StepsLeft = b - 1
	dg = Fn3252(m, G, W, W)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == W {
		goto aK
	}
	l = dg
	goto aI
aJ:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if aM&16384 != 0 {
		goto aL
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = F
	aN = 1
aM:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aN
	aP = l
	goto e
aL:
	*(*int32)(unsafe.Add(a, uint32(l))) = aM&-16744449 | 32768
	aN = F
	goto aM
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	goto A
B:
	aS = 1
	m.StepsLeft = b - 1
	dw = Fn8097(m, u, 4040, c, aS)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == aS {
		q = H
		r = j
		s = 4
		goto a
	}
	aT = dw
	goto C
E:
	m.G0 = c + 32
	m.StepsLeft = b
	return aU
}
func Fn7291(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aW, aX, aY, aZ, a0, e, a1, a2, a3, a4, a5, a6, a7, n, u int32
	var J, o, p, X, Y, a8, a9, ba, bb, bc, bd, be, i, bf, bg, Z int32
	var bh, c, v, bi, aa, K, bj, bk, bl, bm, bn, w, bo, bp, bq, br int32
	var L, x, ab, ac, bs, bt, bu, bv, bw, bx, by, ad, bz, bA, N, ae int32
	var O, P, bB, af, ag, bC, bD, ah, bE, bF, bG, bH, bI, bJ, bK, y int32
	var bL, bM, bN, ai, bO, j, bP, z, bQ, bR, aj, bS, bT, bU, bV, bW int32
	var Q, bX, ak, bY, bZ, b0, b1, b2, b3, b4, al, b5, am, b6, A, b7 int32
	var an, ao, b8, b9, d, ca, ap, aq, ar, cb, as, cc, cd, ce, cf, cg int32
	var ch, ci, R, cj, ck, cl, S, at, cm, au, av, T, cn, B, co, cp int32
	var aw, cq, cr, cs, ct, cu, ax, cv, cw, C, ay, cx, cy, cz, cA, cB int32
	var cC, cD, az, cE, cF, D, cG, aA, U, cH, cI, k, cJ, aB, cK, aC int32
	var cL, cM, cN, cO, cP, cQ, aD, cR, cS, cT, aE, cU, aF, aG, V, cV int32
	var E, cW, cX, aH, cY, cZ, c0, c1, c2, aI, c3, c4, F, aJ, c5, c6 int32
	var c7, c8, c9, da, db, aK, dc, dd, G, de, aL, W, df, dg, l, dh int32
	var aM, di, aN, dj, dk, dl, dm, dn, do, aO, dp, dq, dr, aP, ds, aQ int32
	var aR, H, dt, du, dv, dw, aS, aT, dx, q, r, s, dy, dz, dA, dB int32
	var dC, dD, f, dE, dF, dG int32
	var dH, t, dI, dJ, h, aU, aV, g int64
	I = 0
	aW = m.G1
	if aW == 2 {
		goto f
	}
	n = l0
	u = l1
	t = l2
	J = l3
	o = l4
	p = l5
	X = I
	Y = I
g:
	a8 = m.G1
	if a8 == 2 {
		goto h
	}
	i = I
i:
	bf = m.G1
	if bf == 0 {
		goto j
	}
	c = X
	v = Y
k:
	bi = m.G1
	aa = 0
	if base.B2i32(bi == aa)|base.B2i32(i == aa) != 0 {
		goto l
	}
	j = v
m:
	bP = m.G1
	if bP == 0 {
		goto n
	}
	z = n
o:
	bQ = m.G1
	if bQ|z != 0 {
		goto p
	}
	av = 1
	T = base.I32_wrap_i64(t)<<(uint(av)%32) | av
q:
	cn = m.G1
	if cn == 0 {
		goto r
	}
	B = T
s:
	co = m.G1
	if co|B != 0 {
		goto t
	}
	aG = 1
	V = o<<(uint(aG)%32) | aG
u:
	cV = m.G1
	if cV == 0 {
		goto v
	}
	E = V
w:
	cW = m.G1
	if cW|E != 0 {
		goto x
	}
	aR = 1
	H = p<<(uint(aR)%32) | aR
y:
	dt = m.G1
	if dt == 0 {
		goto z
	}
A:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(i == 4) != 0 {
		goto B
	}
	aS = H
C:
	aT = aS
D:
	dx = m.G1
	if dx == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 36
	a0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	dH = *(*int64)(unsafe.Add(a, uint32(e)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = a1
	u = a7
	t = dH
	J = a2
	o = a3
	p = a4
	X = a5
	Y = a6
	goto g
a:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = s
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 36
	m.StepsLeft = b
	return 0
h:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	i = be
	goto i
j:
	bg = m.G0
	Z = bg - 32
	m.G0 = Z
	bh = *(*int32)(unsafe.Add(a, _consts[81]))
	c = Z
	v = bh
	goto k
l:
	K = 0
	bj = m.G1
	if bj == 2 {
		goto F
	}
	L = n
	x = v
	ab = K
	ac = K
G:
	bs = m.G1
	if bs == 2 {
		goto H
	}
	ad = K
I:
	bz = m.G1
	if bz == 0 {
		goto J
	}
	O = ab
	P = ac
K:
	bB = m.G1
	af = 0
	if base.B2i32(bB == af)|base.B2i32(ad == af) != 0 {
		goto L
	}
	ah = x
M:
	bE = m.G1
	if bE == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bO = m.G1
	if bO == 1 {
		q = n
		r = v
		s = 0
		goto a
	}
	j = ai
	goto m
F:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 16
	bn = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	br = *(*int32)(unsafe.Add(a, uint32(w)+12))
	L = bo
	x = bp
	ab = br
	ac = bq
	goto G
O:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ag
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = O
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	ai = 0
	goto c
H:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ad = by
	goto I
J:
	bA = m.G0
	N = bA - 16
	m.G0 = N
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ae
	O = ae
	P = N
	goto K
L:
	ag = 0
	m.StepsLeft = b - 1
	bC = Fn8635(m, O, L, x, ag)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto O
	}
	ah = bC
	goto M
N:
	m.G0 = P + 16
	ai = ah
	goto c
n:
	if j == 0 {
		aT = 10
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	z = base.B2i32(2147483647 < uint64(t+1073741824))
	goto o
p:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(i == 1) != 0 {
		goto P
	}
	au = z
Q:
	T = au
	goto q
P:
	aj = 0
	bS = m.G1
	if bS == 2 {
		goto R
	}
	h = t
	ak = aj
	aU = 0
S:
	bY = m.G1
	if bY == 2 {
		goto T
	}
	al = aj
U:
	b5 = m.G1
	if b5 == 0 {
		goto V
	}
	A = ak
	g = aU
W:
	b7 = m.G1
	an = 0
	if base.B2i32(b7 == an)|base.B2i32(al == an) != 0 {
		goto X
	}
	d = A
Y:
	ca = m.G1
	if ca == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	at = 1
	cm = m.G1
	if cm == at {
		q = z
		r = j
		s = at
		goto a
	}
	au = S
	goto Q
R:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 20
	bW = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bW)))
	dI = *(*int64)(unsafe.Add(a, uint32(Q)))
	dJ = *(*int64)(unsafe.Add(a, uint32(Q)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	h = dI
	ak = bX
	aU = dJ
	goto S
aa:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(R))) = h
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(R)+12)) = g
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 20
	S = 0
	goto b
T:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	al = b4
	goto U
V:
	if !(uint64(h+1073741824) <= 2147483647) {
		aV = h >> 63
		b6 = *(*int32)(unsafe.Add(a, _consts[5]))
		A = b6
		g = aV ^ h - aV
		goto W
	}
	am = 1
	S = base.I32_wrap_i64(h)<<(uint(am)%32) | am
	goto b
X:
	ao = 1
	m.StepsLeft = b - 1
	b8 = Fn3252(m, A, 2, ao)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == ao {
		goto aa
	}
	d = b8
	goto Y
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap&16384 != 0 {
		goto ab
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(cb))) = g
	if 4294967296 <= uint64(g) {
		goto ac
	}
	as = base.B2i32(base.I32_wrap_i64(g) != 0)
ad:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = as
ae:
	if h < 0 {
		goto af
	}
ag:
	S = d
	goto b
ab:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = g
	if base.I32_wrap_i64(g) != 0 {
		goto ah
	}
	aq = 0
ai:
	if 4294967296 <= uint64(g) {
		goto aj
	}
	ar = aq
ak:
	*(*int32)(unsafe.Add(a, uint32(d))) = ap&-16744449 | ar
	goto ae
ah:
	aq = 32768
	goto ai
aj:
	ar = 65536
	goto ak
ac:
	as = 2
	goto ad
af:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cc & -8193
	goto ag
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	B = base.B2i32(1073741823 < uint32(o))
	goto s
t:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(i == 2) != 0 {
		goto al
	}
	aF = B
am:
	V = aF
	goto u
al:
	aw = 0
	cq = m.G1
	if cq == 2 {
		goto an
	}
	C = o
	ay = aw
ao:
	cx = m.G1
	if cx == 2 {
		goto ap
	}
	az = aw
aq:
	cE = m.G1
	if cE == 0 {
		goto ar
	}
	D = ay
as:
	cG = m.G1
	aA = 0
	if base.B2i32(cG == aA)|base.B2i32(az == aA) != 0 {
		goto at
	}
	k = D
au:
	cJ = m.G1
	if cJ == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cU = m.G1
	if cU == 1 {
		q = B
		r = j
		s = 2
		goto a
	}
	aF = aE
	goto am
an:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 8
	cu = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(ax)))
	cw = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	C = cv
	ay = cw
	goto ao
aw:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = C
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = D
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	aE = 0
	goto d
ap:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	az = cD
	goto aq
ar:
	cF = *(*int32)(unsafe.Add(a, _consts[5]))
	D = cF
	goto as
at:
	U = 1
	m.StepsLeft = b - 1
	cH = Fn3252(m, D, U, U)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == U {
		goto aw
	}
	k = cH
	goto au
av:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if aB&16384 != 0 {
		goto ax
	}
	cK = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = C
	aC = 1
ay:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = aC
	aE = k
	goto d
ax:
	*(*int32)(unsafe.Add(a, uint32(k))) = aB&-16744449 | 32768
	aC = C
	goto ay
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	E = base.B2i32(1073741823 < uint32(p))
	goto w
x:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(i == 3) != 0 {
		goto az
	}
	aQ = E
aA:
	H = aQ
	goto y
az:
	aH = 0
	cY = m.G1
	if cY == 2 {
		goto aB
	}
	F = p
	aJ = aH
aC:
	c5 = m.G1
	if c5 == 2 {
		goto aD
	}
	aK = aH
aE:
	dc = m.G1
	if dc == 0 {
		goto aF
	}
	G = aJ
aG:
	de = m.G1
	aL = 0
	if base.B2i32(de == aL)|base.B2i32(aK == aL) != 0 {
		goto aH
	}
	l = G
aI:
	dh = m.G1
	if dh == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ds = m.G1
	if ds == 1 {
		q = E
		r = j
		s = 3
		goto a
	}
	aQ = aP
	goto aA
aB:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 8
	c2 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	F = c3
	aJ = c4
	goto aC
aK:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = F
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = G
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 8
	aP = 0
	goto e
aD:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	aK = db
	goto aE
aF:
	dd = *(*int32)(unsafe.Add(a, _consts[5]))
	G = dd
	goto aG
aH:
	W = 1
	m.StepsLeft = b - 1
	df = Fn3252(m, G, W, W)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == W {
		goto aK
	}
	l = df
	goto aI
aJ:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if aM&16384 != 0 {
		goto aL
	}
	di = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(di))) = F
	aN = 1
aM:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aN
	aP = l
	goto e
aL:
	*(*int32)(unsafe.Add(a, uint32(l))) = aM&-16744449 | 32768
	aN = F
	goto aM
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	goto A
B:
	m.StepsLeft = b - 1
	dv = Fn8097(m, u, 4042, c, 2)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		q = H
		r = j
		s = 4
		goto a
	}
	aS = dv
	goto C
E:
	m.G0 = c + 32
	m.StepsLeft = b
	return aT
}
func Fn7519(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, az, aA, aB, aC, aD, f, aE, aF, aG, aH, aI, aJ, c, J, K int32
	var s, t, u, aK, aL, aM, aN, aO, aP, aQ, v, aR, L, j, d, aS int32
	var aT, w, k, l, n, aU, N, O, o, x, aV, P, y, aW, Q, aX int32
	var aY, p, aZ, R, S, a0, a1, z, T, a2, U, V, W, A, X, a3 int32
	var Y, Z, aa, g, ab, h, ac, ad, ae, a4, B, a5, a6, C, D, E int32
	var F, a7, af, ag, q, r, a8, ah, a9, ba, ai, bb, aj, G, bc, ak int32
	var al, bd, be, H, bf, am, I, bg, an, ao, ap, aq, ar, bh, as, at int32
	var au, av, aw, ax, ay, bi, bj, bk, bl, bm, bn, i, bo, bp, bq int32
	e = 0
	az = m.G1
	if az == 2 {
		goto e
	}
	c = l0
	J = e
	K = e
	s = e
	t = e
	u = e
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	v = e
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	j = J
	d = K
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	w = j
	k = s
	l = t
	n = u
l:
	aU = m.G1
	if aU == 0 {
		goto m
	}
	o = w
	x = d
n:
	aV = m.G1
	if o != 0 {
		goto o
	}
	P = 1
p:
	y = 0
	aW = m.G1
	if base.B2i32(aW == y)|base.B2i32(v == y) != 0 {
		goto q
	}
	Q = y
r:
	if Q != 0 {
		goto s
	}
	p = x
t:
	aZ = m.G1
	if aZ == 0 {
		goto u
	}
	U = c
	V = o
v:
	W = U
	A = V
	X = p
w:
	a3 = m.G1
	if a3 == 0 {
		goto x
	}
	g = W
	ab = A
	h = X
	ac = k
	ad = l
	ae = n
y:
	a4 = m.G1
	if a4 != 0 {
		goto z
	}
	B = base.B2i32(g == 0)
A:
	a5 = m.G1
	if a5 == 0 {
		goto B
	}
	C = B
	D = ac
	E = ad
	F = ae
C:
	a7 = m.G1
	if a7 == 0 {
		goto D
	}
	q = C
	r = h
E:
	a8 = m.G1
	if q != 0 {
		goto F
	}
	ah = 1
G:
	if ah != 0 {
		goto H
	}
	G = r
I:
	bc = m.G1
	if bc == 0 {
		goto J
	}
	am = q
K:
	I = am
L:
	bg = m.G1
	if bg != 0 {
		goto M
	}
	an = I + (D + E) + 16
	ao = 24
	if uint32(ao) < uint32(an) {
		goto N
	}
	ap = ao
O:
	aq = ap
P:
	ar = aq
Q:
	bh = m.G1
	if bh == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = aE
	J = aF
	K = aJ
	s = aG
	t = aH
	u = aI
	goto f
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ay
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ax
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 24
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
	v = aQ
	goto h
i:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	j = L & 8192
	d = L
	goto j
k:
	if j != 0 {
		g = c
		ab = j
		h = d
		ac = s
		ad = t
		ae = u
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+12)))
	w = 1
	k = int32(uint32(d)>>14) & 4
	l = aT
	n = base.B2i32(uint32(d&532676608) < 12582912)
	goto l
m:
	if n != 0 {
		W = c
		A = w
		X = d
		goto w
	}
	N = 127
	O = int32(uint32(d)>>22) & N
	o = base.B2i32(O != N)
	x = O
	goto n
o:
	P = aV
	goto p
q:
	Q = P
	goto r
s:
	m.StepsLeft = b - 1
	aX = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		as = c
		at = o
		au = x
		av = k
		aw = l
		ax = n
		ay = 0
		goto a
	}
	p = aX
	goto t
u:
	R = 0
	if p < R {
		z = R
		goto b
	}
	S = p & 16777215
	a0 = *(*int32)(unsafe.Add(a, _consts[36]))
	if a0 <= S {
		z = 0
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(S<<4)+uint32(_consts[37])))
	z = a1
b:
	T = z + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = T
	V = a2
	goto v
x:
	Y = A + (k + l) + 16
	Z = 24
	if uint32(Z) < uint32(Y) {
		goto S
	}
	aa = Z
T:
	m.StepsLeft = b
	return aa
S:
	aa = Y
	goto T
z:
	B = ab
	goto A
B:
	if B != 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	if h&1073876992 != 0 {
		ar = 24
		goto Q
	}
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	C = 1
	D = int32(uint32(h)>>14) & 4
	E = a6
	F = base.B2i32(uint32(h&532676608) < 12582912)
	goto C
D:
	if F != 0 {
		I = C
		goto L
	}
	af = 127
	ag = int32(uint32(h)>>22) & af
	q = base.B2i32(ag != af)
	r = ag
	goto E
F:
	ah = a8
	goto G
H:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(v == 1) != 0 {
		goto U
	}
	aj = r
V:
	G = aj
	goto I
U:
	m.StepsLeft = b - 1
	ba = Fn3568(m, g)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bb = m.G1
	if bb == ai {
		as = g
		at = q
		au = r
		av = D
		aw = E
		ax = F
		ay = ai
		goto a
	}
	aj = ba
	goto V
J:
	ak = 0
	if G < ak {
		H = ak
		goto d
	}
	al = G & 16777215
	bd = *(*int32)(unsafe.Add(a, _consts[36]))
	if bd <= al {
		H = 0
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(al<<4)+uint32(_consts[37])))
	H = be
d:
	bf = *(*int32)(unsafe.Add(a, uint32(H+12)))
	am = bf
	goto K
M:
	aq = I
	goto P
N:
	ap = an
	goto O
R:
	m.StepsLeft = b
	return ar
}
func Fn8043(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, X, Y, Z, aa, ab, i, ac, ad, ae, af, ag, E, c, g, F int32
	var G, ah, ai, aj, ak, al, am, an, j, ao, ap, H, I, e, f, k int32
	var aq, ar, J, K, z, r, h, as, s, A, B, at, L, au, av, N int32
	var aw, O, ax, d, ay, t, az, u, C, aA, P, aB, Q, R, S, aC int32
	var l, n, o, aD, aE, aF, T, U, V, aG, aH, D, aI, aJ, aK, v int32
	var w, x, y, aL, aM, aN, aO, aP, aQ, p, aR, aS, aT int32
	var W, aU int64
	q = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	E = l0
	c = l1
	g = q
	F = q
	G = q
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	j = q
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	e = E
	f = F
	k = G
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	z = e
	r = g
	h = f
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	B = z
l:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(j == L) != 0 {
		goto m
	}
n:
	av = m.G1
	if av == 0 {
		goto o
	}
	N = B
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
	u = N
	C = r
r:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	Q = u
	R = C
	S = h
u:
	aC = m.G1
	if aC == 0 {
		goto v
	}
	l = Q
	n = R
	o = S
b:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	aF = m.G1
	if aF == 0 {
		goto y
	}
	T = l
	U = n
	V = o
z:
	aG = m.G1
	if aG == 0 {
		goto A
	}
	D = T
B:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	aK = m.G1
	if aK == 0 {
		goto E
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
	i = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+16))
	E = ac
	c = ad
	g = ag
	F = ae
	G = af
	goto d
a:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = y
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = v
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = w
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 20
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
	j = an
	goto f
g:
	ap = m.G0
	H = ap - 16
	m.G0 = H
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	e = I
	f = I & 131072
	k = H
	goto h
i:
	if f != 0 {
		Q = e
		R = g
		S = f
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e | 131072
	if c == 0 {
		l = e
		n = g
		o = f
		goto b
	}
	if c&3 != 0 {
		l = e
		n = g
		o = f
		goto b
	}
	ar = base.B2i32(e&31 != 12)
	if e&31 != 12 {
		l = ar
		n = g
		o = f
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+16)))
	K = J & -2
	z = K
	r = J
	h = K
	goto j
k:
	s = z
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 18085216 {
		N = s
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if A != 0 {
		s = A
		goto F
	}
	B = A
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, h, 18085216)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		v = B
		w = r
		x = h
		y = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	O = c + 20
	if r&1 == 0 {
		goto G
	}
	d = O
H:
	ay = *(*int32)(unsafe.Add(a, _consts[7]))
	W = *(*int64)(unsafe.Add(a, uint32(ay+192)))
	t = d + 8
	aU = *(*int64)(unsafe.Add(a, uint32(t)))
	if W != aU {
		goto I
	}
J:
	az = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if az == 0 {
		T = d
		U = t
		V = h
		goto z
	}
	u = d
	C = t
	goto r
G:
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	d = ax
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(t))) = W
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto J
s:
	m.StepsLeft = b - 1
	Fn8044(m, u, 2147483647)
	a = m.M
	b = m.StepsLeft
	P = 1
	aB = m.G1
	if aB == P {
		v = u
		w = C
		x = h
		y = P
		goto a
	}
	goto t
v:
	m.G0 = k + 16
	m.StepsLeft = b
	return c
w:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16867787)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		v = l
		w = n
		x = o
		y = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	aH = *(*int32)(unsafe.Add(a, _consts[46]))
	D = aH
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, D, 16895963, k)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		v = D
		w = U
		x = V
		y = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8044(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ap, aq, ar, as, at, d, au, av, aw, ax, ay, az, aA, aB, g int32
	var B, C, D, E, F, G, H, aC, aD, aE, aF, aG, aH, aI, t, aJ int32
	var u, aK, I, J, i, c, K, L, N, O, v, aL, w, P, Q, R int32
	var S, T, aM, U, l, h, j, n, aN, V, o, p, aO, x, aP, W int32
	var aQ, aR, q, k, aS, X, aT, aU, Y, aV, y, z, aW, aX, Z, aY int32
	var aa, A, r, aZ, a0, s, a1, ab, a2, ac, a3, a4, ad, a5, ae, af int32
	var ag, a6, ah, ai, aj, ak, al, a7, a8, am, an, ao, a9, ba, bb, bc int32
	var bd, be, e, bf, bg, bh int32
	f = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	g = l0
	B = l1
	C = f
	D = f
	E = f
	F = f
	G = f
	H = f
e:
	aC = m.G1
	if aC == 2 {
		goto f
	}
	t = f
g:
	aJ = m.G1
	if aJ == 0 {
		goto h
	}
	I = C
	J = F
i:
	i = B
	c = I
	K = D
	L = E
	N = J
	O = G
	v = H
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = m.G1
	if aL == 0 {
		goto k
	}
	l = K
	h = L
	j = N
	n = O
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	o = l
	p = v
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	q = c
	k = o
p:
	aS = m.G1
	X = 0
	if base.B2i32(aS == X)|base.B2i32(t == X) != 0 {
		goto q
	}
	Y = q
r:
	aV = m.G1
	if aV == 0 {
		ag = k
		goto s
	}
	y = Y
	z = k
b:
	aW = m.G1
	if aW == 0 {
		goto t
	}
	A = y
	r = z
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	s = r
w:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(t == 1) != 0 {
		goto x
	}
y:
	ac = s
z:
	a3 = m.G1
	if a3 == 0 {
		goto A
	}
	af = ac
B:
	ag = af
s:
	a6 = m.G1
	if a6 == 0 {
		goto C
	}
	ai = i
D:
	aj = ai
	ak = ag
	al = p
E:
	a7 = m.G1
	if a7 == 0 {
		goto F
	}
a:
	m.StepsLeft = b
	return
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 32
	at = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = au
	B = aB
	C = av
	D = aw
	E = ax
	F = ay
	G = az
	H = aA
	goto e
c:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ao
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 32
	m.StepsLeft = b
	return
f:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	t = aI
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	aK = base.B2i32(u == g)
	if u == g {
		goto a
	}
	I = u
	J = aK
	goto i
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	P = 4
	Q = c + P
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(w+P))) = R
	*(*int32)(unsafe.Add(a, uint32(R))) = w
	*(*int32)(unsafe.Add(a, uint32(Q))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	S = c - 8
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(T+160))))
	U = 3
	l = base.B2i32(aM&U == U)
	h = T
	j = w
	n = S
	goto l
m:
	if l != 0 {
		aj = i
		ak = l
		al = v
		goto E
	}
	V = *(*int32)(unsafe.Add(a, uint32(h+244)))
	o = base.B2i32(V == 2)
	p = V
	goto n
o:
	if o != 0 {
		y = c
		z = o
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c-4)))
	aP = base.B2i32(x == 0)
	if x == 0 {
		y = c
		z = aP
		goto b
	}
	W = 12
	aQ = *(*int32)(unsafe.Add(a, uint32(c-W)))
	aR = *(*int32)(unsafe.Add(a, uint32(x+W)))
	q = aR
	k = aQ
	goto p
q:
	m.StepsLeft = b - 1
	aT = Fn7284(m, p, k, q)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		am = q
		an = k
		ao = 0
		goto c
	}
	Y = aT
	goto r
t:
	aX = *(*int32)(unsafe.Add(a, uint32(h+24)))
	Z = aX + 16
	aY = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aY | 2
	aa = *(*int32)(unsafe.Add(a, uint32(h+192)))
	A = aa
	r = base.B2i32(aa == 0)
	goto u
v:
	if r != 0 {
		ac = r
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h+196)))
	s = a0
	goto w
x:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a2 = m.G1
	if a2 == ab {
		am = A
		an = s
		ao = ab
		goto c
	}
	goto y
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = a4 + 160
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ae = a5 & 252
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(ae)
	af = ae
	goto B
C:
	ah = i - 1
	if ah == 0 {
		goto a
	}
	ai = ah
	goto D
F:
	a8 = base.B2i32(j != g)
	if j != g {
		i = aj
		c = j
		K = ak
		L = h
		N = a8
		O = n
		v = al
		goto j
	}
	goto a
	goto a
}
func Fn8117(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, a9, ba, bb, bc, bd, k, be, bf, bg, bh, bi, c, ar, R, y int32
	var as, bj, bk, bl, bm, bn, bo, bp, f, bq, at, au, S, z, br, av int32
	var A, bs, bt, bu, bv, bw, B, bx, by, bz, bA, e, g, l, aw, bB int32
	var bC, bD, bE, bF, bG, bH, T, bI, h, bJ, bK, ax, ay, az, C, D int32
	var bL, U, aA, bM, aB, bN, bO, bP, aC, bQ, aD, E, F, bR, bS, V int32
	var bT, aE, bU, bV, aF, aG, aH, aI, bW, bX, bY, bZ, b0, b1, G, b2 int32
	var b3, b4, aJ, b5, d, b6, b7, aK, H, b8, b9, aL, ca, aM, I, J int32
	var cb, cc, K, cd, aN, ce, n, cf, aO, W, aP, aQ, X, aR, Y, Z int32
	var cg, i, ch, ci, cj, ck, cl, o, cm, cn, co, cp, cq, aa, aS, ab int32
	var aT, ac, cr, cs, ct, cu, cv, cw, cx, aU, cy, cz, ad, aV, aW, ae int32
	var p, aX, cA, af, ag, ah, cB, ai, aY, L, aZ, cC, a0, aj, a1, cD int32
	var a2, a3, q, ak, al, am, cE, a4, cF, cG, cH, cI, a5, a6, cJ, cK int32
	var cL, a7, cM, cN, cO, cP, cQ, cR, cS, cT, r, cU, cV, cW, cX, cY int32
	var N, cZ, c0, O, P, c1, c2, Q, c3, c4, c5, a8, c6, an, ao, ap int32
	var c7, c8, aq, c9, da, db, s, t, u, v, w, dc, dd, de, df, dg int32
	var dh, x, di, dj, dk int32
	_, _ = cF, c4
	j = 0
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	c = l0
	ar = j
	R = j
	y = j
	as = j
j:
	bj = m.G1
	if bj == 2 {
		goto k
	}
	f = j
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	S = ar
	z = as
n:
	br = m.G1
	av = 0
	if base.B2i32(br == av)|base.B2i32(f == av) != 0 {
		goto o
	}
	d = S
p:
	b6 = m.G1
	if b6 == 0 {
		goto q
	}
	H = R
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	I = H
	J = y
t:
	cb = m.G1
	if cb == 0 {
		goto u
	}
	K = J
v:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
x:
	n = K
y:
	cf = m.G1
	if cf == 0 {
		goto z
	}
	Y = d
	Z = I
A:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	cY = m.G1
	if cY == 0 {
		goto D
	}
	O = Y
	P = Z
E:
	c1 = m.G1
	if c1 == 0 {
		goto F
	}
	Q = O
G:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
I:
	a8 = Q
J:
	c6 = m.G1
	if c6 == 0 {
		goto K
	}
	an = a8
	ao = P
	ap = n
d:
	c7 = m.G1
	if c7 == 0 {
		goto L
	}
	aq = c
M:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
O:
	db = m.G1
	if db == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = be
	ar = bi
	R = bf
	y = bg
	as = bh
	goto j
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = w
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(x))) = s
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = z
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 20
	m.StepsLeft = b
	return 0
k:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	f = bp
	goto l
m:
	at = m.G0
	au = at - 16
	m.G0 = au
	S = at
	z = au
	goto n
o:
	A = 0
	bs = m.G1
	if bs == 2 {
		goto Q
	}
	e = c
	g = 18089328
	l = A
	aw = A
R:
	bB = m.G1
	if bB == 2 {
		goto S
	}
	T = A
T:
	bI = m.G1
	if bI != 0 {
		goto U
	}
	h = base.B2i32(e == 0)
V:
	bJ = m.G1
	if bJ == 0 {
		goto W
	}
	az = A
	C = l
	D = h
X:
	bL = m.G1
	if bL == 0 {
		goto Y
	}
Z:
	bM = m.G1
	aB = 0
	if base.B2i32(bM == aB)|base.B2i32(T == aB) != 0 {
		goto aa
	}
ab:
	bO = m.G1
	if bO == 0 {
		goto ac
	}
ad:
	bP = m.G1
	if bP == 0 {
		goto ae
	}
	E = C
	F = D
c:
	bR = m.G1
	if bR == 0 {
		goto af
	}
	V = g
ag:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(T == 1) != 0 {
		goto ah
	}
ai:
	bV = m.G1
	if bV == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b5 = m.G1
	if b5 == 1 {
		s = c
		t = S
		u = R
		v = y
		w = 0
		goto a
	}
	d = aJ
	goto p
Q:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 16
	bw = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	by = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	e = bx
	g = by
	l = bA
	aw = bz
	goto R
f:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aI
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(G))) = e
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aG
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	aJ = 0
	goto e
S:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	T = bH
	goto T
U:
	h = aw
	goto V
W:
	if h != 0 {
		E = l
		F = h
		goto c
	}
	if e&3 != 0 {
		E = l
		F = h
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if bK&31 != 12 {
		E = l
		F = h
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ay = ax & -2
	az = ay
	C = ax
	D = ay
	goto X
Y:
	U = az
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == U {
		goto ad
	}
	aA = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if aA != 0 {
		U = aA
		goto ak
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4019(m, D, g)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		aF = g
		aG = C
		aH = D
		aI = 0
		goto f
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aC = e + 20
	if C&1 != 0 {
		goto al
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bQ
am:
	aJ = aD
	goto e
al:
	aD = aC
	goto am
af:
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	V = bS
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4020(m, e, V)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bU = m.G1
	if bU == aE {
		aF = V
		aG = E
		aH = F
		aI = aE
		goto f
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+160))))
	aK = 3
	H = base.B2i32(b7&aK == aK)
	goto r
s:
	if H != 0 {
		an = d
		ao = H
		ap = y
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aL = b9 + 16
	ca = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ca | 2
	aM = *(*int32)(unsafe.Add(a, uint32(d+192)))
	I = aM
	J = base.B2i32(aM == 0)
	goto t
u:
	if J != 0 {
		n = J
		goto y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d+196)))
	K = cc
	goto v
w:
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	aN = 1
	ce = m.G1
	if ce == aN {
		s = c
		t = d
		u = I
		v = K
		w = aN
		goto a
	}
	goto x
z:
	aO = d + 160
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aP = 1
	if uint32(W&3-aP) <= uint32(aP) {
		goto an
	}
	X = W
ao:
	aR = base.B2i32(c&-3 == 0)
	if c&-3 == 0 {
		an = aR
		ao = X
		ap = n
		goto d
	}
	Y = aR
	Z = X
	goto A
an:
	aQ = W & 252
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(aQ)
	X = aQ
	goto ao
B:
	i = 0
	ch = m.G1
	if ch == 2 {
		goto ap
	}
	aa = i
	aS = i
	ab = i
	aT = i
	ac = i
aq:
	cr = m.G1
	if cr == 2 {
		goto ar
	}
	aU = i
as:
	cy = m.G1
	if cy == 0 {
		goto at
	}
	ai = aS
	aY = ab
	L = aT
	aZ = ac
au:
	cC = m.G1
	if cC == 0 {
		goto av
	}
	q = aa
	ak = ai
	al = aY
	am = aZ
aw:
	cE = m.G1
	a4 = 0
	if base.B2i32(cE == a4)|base.B2i32(aU == a4) != 0 {
		goto ax
	}
ay:
	cH = m.G1
	if cH == 0 {
		goto az
	}
b:
	cN = m.G1
	if cN == 0 {
		goto aA
	}
g:
	cX = m.G1
	if cX == 1 {
		s = c
		t = Y
		u = Z
		v = n
		w = 2
		goto a
	}
	goto C
ap:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 20
	cl = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	co = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aa = cm
	aS = cn
	ab = cq
	aT = co
	ac = cp
	goto aq
aB:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = al
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
	goto g
ar:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aU = cx
	goto as
at:
	cz = m.G0
	ad = cz - 16
	m.G0 = ad
	aV = *(*int32)(unsafe.Add(a, _consts[8]))
	if aV != 0 {
		af = aV
		ag = ab
		ah = ac
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aW
	ae = 0
	p = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	aX = base.B2i32(p == ae)
	if p == ae {
		af = ae
		ag = p
		ah = aX
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p+12)))
	af = cA
	ag = p
	ah = aX
h:
	m.StepsLeft = b - 1
	cB = Fn6639(m, af)
	a = m.M
	b = m.StepsLeft
	ai = base.B2i32(cB == 1)
	aY = ag
	L = ad
	aZ = ah
	goto au
av:
	if ai != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a0
	aj = *(*int32)(unsafe.Add(a, uint32(a0+28)))
	a1 = aj + 164
	cD = *(*int32)(unsafe.Add(a, uint32(a1)))
	if uint32(cD) < uint32(aa) {
		goto b
	}
	a2 = aj + 24
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[82]))) = 0
	q = a2
	ak = aj
	al = a1
	am = a3 + 112
	goto aw
ax:
	m.StepsLeft = b - 1
	cF = Fn9662(m, am)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aB
	}
	goto ay
az:
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn8091(m, cI+104)
	a = m.M
	b = m.StepsLeft
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(a6+228))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(a6+244)))
	if cK == a5 {
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	a7 = cL + 16
	cM = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cM | 4
	goto b
aA:
	m.G0 = L + 16
	goto g
D:
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = N
	cZ = *(*int32)(unsafe.Add(a, uint32(N+20)))
	c0 = *(*int32)(unsafe.Add(a, uint32(N+16)))
	O = N
	P = base.B2i32((cZ^-1)&c0 == 0)
	goto E
F:
	if P != 0 {
		a8 = O
		goto J
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(O+28)))
	Q = c2
	goto G
H:
	m.StepsLeft = b - 1
	c4 = Fn8013(m, Q, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		s = c
		t = Q
		u = P
		v = n
		w = 3
		goto a
	}
	goto I
K:
	m.G0 = z + 16
	m.StepsLeft = b
	return c
L:
	c8 = *(*int32)(unsafe.Add(a, _consts[83]))
	aq = c8
	goto M
N:
	m.StepsLeft = b - 1
	Fn3993(m, aq, 16903783, 0)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		s = aq
		t = an
		u = ao
		v = ap
		w = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bS, bT, bU, bV, bW, w, bX, bY, bZ, b0, b1, b2, c, t, j int32
	var aW, x, y, b3, b4, b5, b6, b7, b8, b9, g, ca, A, cb, cc, ar int32
	var as, cd, aX, at, ce, cf, cg, ch, ci, au, cj, ck, cl, d, aY, aZ int32
	var cm, cn, co, cp, cq, cr, cs, J, ct, cu, a0, K, B, cv, L, cw int32
	var av, cx, a1, cy, aw, ax, cz, a2, cA, cB, N, cC, O, cD, cE, a3 int32
	var cF, a4, P, ay, cG, az, a5, cH, cI, aA, cJ, cK, cL, aB, aC, aD int32
	var cM, cN, cO, cP, cQ, cR, aE, cS, cT, cU, a6, cV, f, cW, cX, a7 int32
	var u, e, h, cY, a8, Q, cZ, a9, c0, c1, c2, c3, c4, ba, c5, c6 int32
	var k, bb, c7, c8, c9, da, db, dc, dd, R, de, df, C, dg, bc, dh int32
	var bd, di, dj, S, dk, dl, be, dm, dn, do, bf, dp, dq, dr, bg, ds int32
	var aF, aG, dt, du, dv, dw, dx, dy, bh, dz, dA, dB, bi, bj, dC, T int32
	var dD, aH, dE, dF, dG, dH, dI, U, dJ, dK, dL, dM, aI, aJ, bk, bl int32
	var dN, dO, dP, dQ, dR, dS, dT, bm, dU, dV, D, V, W, aK, dW, bn int32
	var dX, dY, bo, dZ, d0, aL, bp, d1, d2, d3, d4, d5, d6, X, d7, d8 int32
	var d9, bq, ea, br, eb, i, v, ec, bs, ed, bt, ee, ef, eg, eh, ei int32
	var ej, ek, bu, el, em, en, eo, ep, eq, er, bv, es, et, Y, eu, bw int32
	var ev, ew, aM, ex, ey, ez, eA, eB, eC, bx, eD, eE, eF, eG, eH, by int32
	var eI, Z, eJ, eK, eL, eM, eN, eO, aN, eP, eQ, eR, aa, aO, ab, eS int32
	var eT, eU, eV, eW, eX, eY, aP, eZ, bz, e0, e1, e2, bA, e3, e4, bB int32
	var e5, e6, e7, e8, e9, fa, aQ, fb, fc, fd, bC, fe, bD, ff, fg, bE int32
	var bF, ac, fh, fi, fj, fk, fl, fm, bG, fn, fo, ad, aR, fp, fq, fr int32
	var fs, ft, fu, fv, fw, bH, fx, fy, bI, fz, fA, fB, fC, fD, fE, fF int32
	var bJ, fG, fH, fI, bK, fJ, ae, fK, fL, fM, bL, bM, aS, bN, fN, E int32
	var af, ag, ah, ai, aj, fO, bO, fP, fQ, fR, fS, fT, aT, fU, fV, fW int32
	var aU, F, ak, fX, fY, fZ, f0, f1, f2, f3, G, f4, f5, bP, f6, bQ int32
	var f7, f8, al, f9, ga, am, gb, gc, bR, gd, H, ge, gf, an, gg, gh int32
	var gi, gj, gk, gl, ao, ap, aq, gm, gn, gp, gq, gr, gs, aV, gt, gu int32
	var gv, gw, gx, l, n, o, p, q, r, s, gy, gz, gA, gB, gC, gD int32
	var z, gE, gF, gG int32
	_, _, _ = dl, e2, gh
	I = 0
	bS = m.G1
	if bS == 2 {
		goto o
	}
	c = l0
	t = l1
	j = l2
	aW = I
	x = I
	y = I
p:
	b3 = m.G1
	if b3 == 2 {
		goto q
	}
	g = I
r:
	ca = m.G1
	if ca != 0 {
		goto s
	}
	A = base.B2i32(c == 0)
t:
	cb = m.G1
	if cb == 0 {
		goto u
	}
	as = A
v:
	cd = m.G1
	aX = 0
	if base.B2i32(cd == aX)|base.B2i32(g == aX) != 0 {
		goto w
	}
	f = as
x:
	cW = m.G1
	if cW == 0 {
		goto y
	}
	u = t
	e = x
	h = y
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	Q = j
B:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	T = c
D:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	br = T
F:
	eb = m.G1
	if eb == 0 {
		goto G
	}
	i = br
	v = Q
H:
	ec = m.G1
	if e != 0 {
		goto I
	}
	bs = 1
J:
	if bs != 0 {
		goto K
	}
	ac = u
L:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
	ae = i
N:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(g == 6) != 0 {
		goto O
	}
	bL = ac
P:
	bM = ae
	aS = bL
	bN = v
Q:
	fN = m.G1
	if fN == 0 {
		goto R
	}
	E = bM
	af = aS
	ag = bN
	ah = f
	ai = e
	aj = h
c:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(g == 7) != 0 {
		goto S
	}
T:
	gx = m.G1
	if gx == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 24
	bW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	bY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = bX
	t = b2
	j = bY
	aW = bZ
	x = b0
	y = b1
	goto p
a:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = s
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = r
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 24
	m.StepsLeft = b
	return 0
q:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	g = b9
	goto r
s:
	A = aW
	goto t
u:
	if A != 0 {
		E = c
		af = t
		ag = j
		ah = A
		ai = x
		aj = y
		goto c
	}
	if c&3 != 0 {
		E = c
		af = t
		ag = j
		ah = A
		ai = x
		aj = y
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ar = cc & 8
	if ar != 0 {
		E = c
		af = t
		ag = j
		ah = ar
		ai = x
		aj = y
		goto c
	}
	as = ar
	goto v
w:
	at = 0
	ce = m.G1
	if ce == 2 {
		goto V
	}
	d = t
	aY = at
	aZ = at
W:
	cm = m.G1
	if cm == 2 {
		goto X
	}
	J = at
Y:
	ct = m.G1
	if ct == 0 {
		goto Z
	}
	K = aY
	B = aZ
aa:
	cv = m.G1
	if cv == 0 {
		goto ab
	}
	L = K
ac:
	cw = m.G1
	if cw == 0 {
		goto ad
	}
	ax = L
ae:
	cz = m.G1
	a2 = 0
	if base.B2i32(cz == a2)|base.B2i32(J == a2) != 0 {
		goto af
	}
	N = ax
ag:
	cC = m.G1
	if base.B2i32(cC == 0)&base.B2i32(N == 2) != 0 {
		az = d
		a5 = N
		goto ah
	}
	O = N
ai:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(J == 1) != 0 {
		goto aj
	}
	a4 = d
ak:
	P = a4
	ay = O
g:
	cG = m.G1
	if cG == 0 {
		goto al
	}
	az = P
	a5 = ay
ah:
	cH = m.G1
	if cH == 0 {
		goto am
	}
	aA = az
an:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(J == 2) != 0 {
		goto ao
	}
ap:
	cL = m.G1
	if cL == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cV = m.G1
	if cV == 1 {
		l = c
		n = t
		o = j
		p = as
		q = x
		r = y
		s = 0
		goto a
	}
	f = a6
	goto x
V:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(au)))
	ck = *(*int32)(unsafe.Add(a, uint32(au)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(au)+4))
	d = cj
	aY = cl
	aZ = ck
	goto W
d:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aD
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = B
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	a6 = 0
	goto h
X:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	J = cs
	goto Y
Z:
	cu = m.G0
	a0 = cu - 16
	m.G0 = a0
	K = base.B2i32(d&255 == 14)
	B = a0
	goto aa
ab:
	if K != 0 {
		P = d
		ay = K
		goto g
	}
	L = base.B2i32(d == 0)
	goto ac
ad:
	if L != 0 {
		aw = L
		goto e
	}
	av = d & 3
	if av != 0 {
		aw = av
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if cx&31 == 20 {
		P = d
		ay = av
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	cy = base.B2i32(a1&31 != 5)
	if a1&31 != 5 {
		aw = cy
		goto e
	}
	O = d
	goto ai
e:
	ax = aw
	goto ae
af:
	m.StepsLeft = b - 1
	cA = Fn6096(m, d, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		aB = d
		aC = ax
		aD = 0
		goto d
	}
	N = cA
	goto ag
aj:
	m.StepsLeft = b - 1
	cE = Fn7944(m, O)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cF = m.G1
	if cF == a3 {
		aB = d
		aC = O
		aD = a3
		goto d
	}
	a4 = cE
	goto ak
al:
	m.G0 = B + 16
	a6 = P
	goto h
am:
	*(*int32)(unsafe.Add(a, uint32(B))) = az
	cI = *(*int32)(unsafe.Add(a, _consts[46]))
	aA = cI
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3993(m, aA, 16860708, B)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		aB = aA
		aC = a5
		aD = 2
		goto d
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = 2
	u = a7
	e = cX & 33554432
	h = base.B2i32(j != a7)
	goto z
A:
	if h != 0 {
		i = c
		v = j
		goto H
	}
	a8 = base.B2i32(e == 0)
	if e == 0 {
		bM = c
		aS = u
		bN = a8
		goto Q
	}
	Q = a8
	goto B
C:
	a9 = 0
	c0 = m.G1
	if c0 == 2 {
		goto ar
	}
	k = c
	bb = a9
as:
	c7 = m.G1
	if c7 == 2 {
		goto at
	}
	R = a9
au:
	de = m.G1
	if de == 0 {
		goto av
	}
	C = bb
aw:
	dg = m.G1
	if C != 0 {
		goto ax
	}
	bc = 1
ay:
	if bc != 0 {
		goto az
	}
	bf = C
aA:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(R == 2) != 0 {
		goto aB
	}
	bg = k
aC:
	ds = m.G1
	if ds == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bj = 1
	dC = m.G1
	if dC == bj {
		l = c
		n = u
		o = Q
		p = f
		q = e
		r = h
		s = bj
		goto a
	}
	T = bi
	goto D
ar:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	k = c5
	bb = c6
	goto as
f:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aG
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = k
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = aF
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 8
	bi = 0
	goto i
at:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	R = dd
	goto au
av:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	C = df & 2
	goto aw
ax:
	bc = dg
	goto ay
az:
	dh = m.G1
	bd = 0
	if base.B2i32(dh == bd)|base.B2i32(R == bd) != 0 {
		goto aE
	}
	S = C
aF:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(R == 1) != 0 {
		goto aG
	}
aH:
	dn = m.G1
	if dn == 0 {
		goto aI
	}
aJ:
	bf = S
	goto aA
aE:
	m.StepsLeft = b - 1
	di = Fn4742(m)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		aF = C
		aG = 0
		goto f
	}
	S = di
	goto aF
aG:
	m.StepsLeft = b - 1
	dl = Fn8500(m, k, 3633, S)
	a = m.M
	b = m.StepsLeft
	be = 1
	dm = m.G1
	if dm == be {
		aF = S
		aG = be
		goto f
	}
	goto aH
aI:
	do = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = do | 33554432
	goto aJ
aB:
	m.StepsLeft = b - 1
	dq = Fn8487(m, k, 3633)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		aF = bf
		aG = 2
		goto f
	}
	bg = dq
	goto aC
aD:
	bi = bg
	goto i
E:
	aH = 0
	dE = m.G1
	if dE == 2 {
		goto aK
	}
	aI = T
	aJ = f
	bk = aH
	bl = aH
aL:
	dN = m.G1
	if dN == 2 {
		goto aM
	}
	bm = aH
aN:
	dU = m.G1
	if dU == 0 {
		goto aO
	}
	V = aJ
	W = bk
	aK = bl
aP:
	dW = m.G1
	bn = 0
	if base.B2i32(dW == bn)|base.B2i32(bm == bn) != 0 {
		goto aQ
	}
	bo = V
aR:
	dZ = m.G1
	if dZ == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ea = m.G1
	if ea == 1 {
		l = T
		n = u
		o = Q
		p = f
		q = e
		r = h
		s = 2
		goto a
	}
	br = bq
	goto F
aK:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 16
	dI = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(U)))
	dK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aI = dJ
	aJ = dK
	bk = dL
	bl = dM
	goto aL
aT:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aI
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aK
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	bq = 0
	goto j
aM:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bm = dT
	goto aN
aO:
	dV = m.G0
	D = dV - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aJ
	V = D + 12
	W = D
	aK = D + 8
	goto aP
aQ:
	m.StepsLeft = b - 1
	dX = Fn4767(m, aI, V, aK)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aT
	}
	bo = dX
	goto aR
aS:
	d0 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	m.G0 = W + 16
	if bo != 0 {
		goto aU
	}
	aL = 10
aV:
	if aL == 10 {
		goto aW
	}
	bp = aL
aX:
	bq = bp
	goto j
aU:
	aL = d0
	goto aV
aW:
	bp = 2
	goto aX
G:
	m.StepsLeft = b
	return 2
I:
	bs = ec
	goto J
K:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(g == 3) != 0 {
		goto aY
	}
	Z = u
aZ:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(g == 4) != 0 {
		goto a0
	}
	bD = Z
a1:
	ff = m.G1
	if ff == 0 {
		goto a2
	}
	bF = bD
a3:
	ac = bF
	goto L
aY:
	bt = 0
	ee = m.G1
	if ee == 2 {
		goto a4
	}
	bu = bt
a5:
	el = m.G1
	if el == 2 {
		goto a6
	}
	bv = bt
a7:
	es = m.G1
	if es == 0 {
		goto a8
	}
	Y = bu
a9:
	eu = m.G1
	bw = 0
	if base.B2i32(eu == bw)|base.B2i32(bv == bw) != 0 {
		goto ba
	}
	aM = Y
bb:
	ex = m.G1
	if ex == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eI = m.G1
	if eI == 1 {
		l = i
		n = u
		o = v
		p = f
		q = e
		r = h
		s = 3
		goto a
	}
	Z = by
	goto aZ
a4:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bu = ek
	goto a5
bd:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = 0
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + bx
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = Y
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + bx
	by = 0
	goto k
a6:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bv = er
	goto a7
a8:
	et = *(*int32)(unsafe.Add(a, _consts[85]))
	Y = et
	goto a9
ba:
	m.StepsLeft = b - 1
	ev = Fn4463(m, Y, 8, 40)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto bd
	}
	aM = ev
	goto bb
bc:
	*(*int64)(unsafe.Add(a, uint32(aM+12))) = 2
	by = aM
	goto k
a0:
	eK = m.G1
	if eK == 2 {
		goto be
	}
	aa = i
	aO = 3633
	ab = Z
bf:
	eS = m.G1
	if eS == 2 {
		goto bg
	}
	aP = 0
bh:
	eZ = m.G1
	bz = 0
	if base.B2i32(eZ == bz)|base.B2i32(aP == bz) != 0 {
		goto bi
	}
bj:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aP == 1) != 0 {
		goto bk
	}
bl:
	e4 = m.G1
	if e4 == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fe = m.G1
	if fe == 1 {
		l = i
		n = Z
		o = v
		p = f
		q = e
		r = h
		s = 4
		goto a
	}
	bD = bC
	goto a1
be:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 12
	eO = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(aN)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	aa = eP
	aO = eQ
	ab = eR
	goto bf
m:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = bB
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aa
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = ab
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 12
	bC = 0
	goto l
bg:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	aP = eY
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn8498(m, aa)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		bB = 0
		goto m
	}
	goto bj
bk:
	m.StepsLeft = b - 1
	e2 = Fn8501(m, aa, aO, ab)
	a = m.M
	b = m.StepsLeft
	bA = 1
	e3 = m.G1
	if e3 == bA {
		bB = bA
		goto m
	}
	goto bl
bm:
	bC = ab
	goto l
a2:
	fg = *(*int32)(unsafe.Add(a, uint32(i)))
	bE = fg | 33554432
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	bF = bE
	goto a3
M:
	fi = m.G1
	if fi == 2 {
		goto bn
	}
	ad = i
	aR = 3633
bo:
	fp = m.G1
	fq = m.G1
	if fq == 2 {
		goto bp
	}
	bH = 0
bq:
	if base.B2i32(fp == 0)|base.B2i32(bH == 0) != 0 {
		goto br
	}
	bI = ad
bs:
	fz = m.G1
	if fz == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fJ = m.G1
	if fJ == 1 {
		l = i
		n = ac
		o = v
		p = f
		q = e
		r = h
		s = 5
		goto a
	}
	ae = bK
	goto N
bn:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 8
	fm = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(bG)))
	fo = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	ad = fn
	aR = fo
	goto bo
bu:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ad
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aR
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 8
	bK = 0
	goto n
bp:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	bH = fw
	goto bq
br:
	m.StepsLeft = b - 1
	fx = Fn8485(m, ad, aR, 2)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto bu
	}
	bI = fx
	goto bs
bt:
	bK = bI
	goto n
O:
	m.StepsLeft = b - 1
	fL = Fn4775(m, ae, f, v)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		l = ae
		n = ac
		o = v
		p = f
		q = e
		r = h
		s = 6
		goto a
	}
	bL = fL
	goto P
R:
	m.StepsLeft = b
	return aS
S:
	bO = 0
	fP = m.G1
	if fP == 2 {
		goto bv
	}
	aU = E
	F = bO
	ak = 16807526
bw:
	fX = m.G1
	if fX == 2 {
		goto bx
	}
	G = bO
by:
	f4 = m.G1
	if f4 == 0 {
		goto bz
	}
bA:
	f6 = m.G1
	bQ = 0
	if base.B2i32(f6 == bQ)|base.B2i32(G == bQ) != 0 {
		goto bB
	}
	al = F
bC:
	f9 = m.G1
	if f9 == 0 {
		goto bD
	}
	am = ak
bE:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(G == 1) != 0 {
		goto bF
	}
	H = al
bG:
	ge = m.G1
	if ge == 0 {
		goto bH
	}
	an = am
bI:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(G == 2) != 0 {
		goto bJ
	}
bK:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(G == 3) != 0 {
		goto bL
	}
bM:
	gl = m.G1
	if gl == 0 {
		goto bN
	}
bO:
	gw = m.G1
	if gw == 1 {
		l = E
		n = af
		o = ag
		p = ah
		q = ai
		r = aj
		s = 7
		goto a
	}
	goto T
bv:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 12
	fT = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(aT)))
	fV = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = fU
	F = fW
	ak = fV
	goto bw
b:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = aq
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = ao
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 12
	goto bO
bx:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	G = f3
	goto by
bz:
	f5 = m.G0
	bP = f5 - 16
	m.G0 = bP
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = F
	goto bA
bB:
	m.StepsLeft = b - 1
	f7 = Fn7448(m, ak, F)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		ao = F
		ap = ak
		aq = 0
		goto b
	}
	al = f7
	goto bC
bD:
	ga = *(*int32)(unsafe.Add(a, _consts[84]))
	am = ga
	goto bE
bF:
	m.StepsLeft = b - 1
	gc = Fn3997(m, am, al)
	a = m.M
	b = m.StepsLeft
	bR = 1
	gd = m.G1
	if gd == bR {
		ao = al
		ap = am
		aq = bR
		goto b
	}
	H = gc
	goto bG
bH:
	gf = *(*int32)(unsafe.Add(a, _consts[86]))
	an = gf
	goto bI
bJ:
	m.StepsLeft = b - 1
	gh = Fn8500(m, H, an, aU)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		ao = H
		ap = an
		aq = 2
		goto b
	}
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn4122(m, H)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		ao = H
		ap = an
		aq = 3
		goto b
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8194(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aD, aE, aF, aG, aH, h, aI, aJ, aK, aL, aM, aN, aO, e, f int32
	var ab, D, E, ac, F, aP, aQ, aR, aS, aT, aU, aV, i, aW, ad, ae int32
	var G, x, aX, af, H, aY, aZ, a0, a1, a2, ag, a3, a4, ah, I, a5 int32
	var a6, a7, a8, a9, ba, bb, J, bc, bd, y, be, ai, bf, bg, d, bh int32
	var bi, K, bj, bk, aj, bl, bm, bn, ak, al, am, bo, bp, bq, br, bs int32
	var bt, an, bu, bv, bw, ao, bx, c, by, ap, bz, bA, bB, z, g, j int32
	var bC, bD, aq, bE, ar, bF, A, bG, as, bH, L, N, bI, bJ, B, bK int32
	var bL, w, bM, bN, bO, O, bP, at, P, bQ, bR, bS, bT, bU, n, bV int32
	var bW, bX, bY, bZ, b0, Q, R, S, C, au, av, b1, b2, b3, b4, b5 int32
	var b6, b7, aw, b8, b9, T, ax, U, V, ca, ay, cb, cc, az, cd, ce int32
	var cf, cg, ch, ci, cj, o, ck, cl, cm, aA, cn, W, co, X, aB, cp int32
	var Y, Z, aC, cq, cr, aa, cs, ct, cu, cv, p, q, r, s, t, u int32
	var v, cw, cx, cy, cz, cA, cB, k, cC, cD, cE int32
	_, _ = bk, ct
	l = 0
	aD = m.G1
	if aD == 2 {
		goto g
	}
	e = l0
	f = l1
	ab = l
	D = l
	E = l
	ac = l
	F = l
h:
	aP = m.G1
	if aP == 2 {
		goto i
	}
	i = l
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	G = ab
	x = ac
l:
	aX = m.G1
	af = 0
	if base.B2i32(aX == af)|base.B2i32(i == af) != 0 {
		goto m
	}
	c = G
n:
	by = m.G1
	if by == 0 {
		goto o
	}
	z = D
	g = E
	j = F
p:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	ar = z
r:
	bF = m.G1
	if bF != 0 {
		goto s
	}
	A = base.B2i32(c == 0)
t:
	bG = m.G1
	if bG == 0 {
		goto u
	}
	N = A
v:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
x:
	B = N
b:
	bK = m.G1
	if bK == 0 {
		goto y
	}
	w = B
z:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
	O = c
B:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 4) != 0 {
		goto C
	}
	W = f
D:
	co = m.G1
	if co == 0 {
		goto E
	}
	Y = e
	Z = O
	aC = g
F:
	cq = m.G1
	if cq == 0 {
		goto G
	}
	aa = Y
H:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(i == 5) != 0 {
		goto I
	}
c:
	cv = m.G1
	if cv == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 28
	aH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = aI
	f = aO
	ab = aJ
	D = aK
	E = aL
	ac = aM
	F = aN
	goto h
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = v
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = u
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 28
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
	i = aV
	goto j
k:
	ad = m.G0
	ae = ad - 16
	m.G0 = ae
	G = ad
	x = ae
	goto l
m:
	H = 0
	aY = m.G1
	if aY == 2 {
		goto K
	}
	ah = H
	I = H
L:
	a5 = m.G1
	if a5 == 2 {
		goto M
	}
	J = H
N:
	bc = m.G1
	if bc == 0 {
		goto O
	}
	y = ah
P:
	be = m.G1
	ai = 0
	if base.B2i32(be == ai)|base.B2i32(J == ai) != 0 {
		goto Q
	}
	d = y
R:
	bh = m.G1
	if bh == 0 {
		goto S
	}
	K = I
T:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(J == 1) != 0 {
		goto U
	}
V:
	bm = m.G1
	if bm == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bx = m.G1
	if bx == 1 {
		p = e
		q = f
		r = G
		s = D
		t = E
		u = F
		v = 0
		goto a
	}
	c = ao
	goto n
K:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = a3
	I = a4
	goto L
e:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = am
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	ao = 0
	goto d
M:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	J = bb
	goto N
O:
	bd = *(*int32)(unsafe.Add(a, _consts[85]))
	y = bd
	goto P
Q:
	m.StepsLeft = b - 1
	bf = Fn4463(m, y, 8, 40)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		ak = y
		al = I
		am = 0
		goto e
	}
	d = bf
	goto R
S:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 2
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bi | 16777216
	K = d + 16
	goto T
U:
	m.StepsLeft = b - 1
	bk = Fn7450(m, K, 17968592, 0)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bl = m.G1
	if bl == aj {
		ak = d
		al = K
		am = aj
		goto e
	}
	goto V
W:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bn | 32768
	m.StepsLeft = b - 1
	Fn4469(m)
	a = m.M
	b = m.StepsLeft
	ao = d
	goto d
o:
	ap = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ap
	bz = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	bA = *(*int32)(unsafe.Add(a, _consts[87]))
	bB = *(*int32)(unsafe.Add(a, _consts[65]))
	z = bB
	g = bz
	j = bA
	goto p
q:
	m.StepsLeft = b - 1
	bD = Fn4775(m, c, z, j)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bE = m.G1
	if bE == aq {
		p = e
		q = f
		r = c
		s = z
		t = g
		u = j
		v = aq
		goto a
	}
	ar = bD
	goto r
s:
	A = ar
	goto t
u:
	if A != 0 {
		B = A
		goto b
	}
	as = c & 3
	if as != 0 {
		B = as
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	L = bH & 8
	if L != 0 {
		B = L
		goto b
	}
	N = L
	goto v
w:
	m.StepsLeft = b - 1
	Fn8431(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		p = e
		q = f
		r = c
		s = N
		t = g
		u = j
		v = 2
		goto a
	}
	goto x
y:
	bL = *(*int32)(unsafe.Add(a, uint32(g+184)))
	w = bL
	goto z
A:
	m.StepsLeft = b - 1
	bN = Fn3077(m, w, c)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		p = e
		q = f
		r = c
		s = w
		t = g
		u = j
		v = 3
		goto a
	}
	O = bN
	goto B
C:
	at = 2
	P = 0
	bQ = m.G1
	if bQ == at {
		goto X
	}
	Q = e
	R = f
	S = 4490
	C = at
	au = P
	av = P
Y:
	b1 = m.G1
	if b1 == 2 {
		goto Z
	}
	aw = P
aa:
	b8 = m.G1
	if b8 == 0 {
		goto ab
	}
	U = au
	V = av
ac:
	ca = m.G1
	ay = 0
	if base.B2i32(ca == ay)|base.B2i32(aw == ay) != 0 {
		goto ad
	}
	az = C
ae:
	cd = m.G1
	if cd == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cn = m.G1
	if cn == 1 {
		p = e
		q = f
		r = O
		s = w
		t = g
		u = j
		v = 4
		goto a
	}
	W = aA
	goto D
X:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 24
	bU = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	bW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Q = bV
	R = bW
	S = bX
	C = bY
	au = b0
	av = bZ
	goto Y
ag:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = U
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 24
	aA = 0
	goto f
Z:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aw = b7
	goto aa
ab:
	b9 = m.G0
	T = b9 - 16
	m.G0 = T
	ax = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ax
	U = ax
	V = T
	goto ac
ad:
	m.StepsLeft = b - 1
	cb = Fn4149(m, U, Q, R, S, C)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto ag
	}
	az = cb
	goto ae
af:
	m.G0 = V + 16
	aA = az
	goto f
E:
	X = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aB = *(*int32)(unsafe.Add(a, uint32(X+20)))
	cp = *(*int32)(unsafe.Add(a, uint32(X+16)))
	Y = base.B2i32(cp&(aB^-1) == 0)
	Z = X
	aC = aB
	goto F
G:
	if Y != 0 {
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	aa = cr
	goto H
I:
	m.StepsLeft = b - 1
	ct = Fn8013(m, aa, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		p = aa
		q = W
		r = Z
		s = w
		t = aC
		u = j
		v = 5
		goto a
	}
	goto c
J:
	m.G0 = x + 16
	m.StepsLeft = b
	return W
}
func Fn8312(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, a1, a2, a3, a4, a5, Y, a6, a7, a8, o, ao, x, a9, ba, bb int32
	var bc, bd, be, bf, h, bg, y, bh, Z, bi, bj, z, aa, bk, ap, aq int32
	var bl, bm, i, ab, bn, ar, bo, bp, bq, br, bs, bt, bu, e, bv, bw int32
	var bx, by, bz, bA, bB, as, bC, at, bD, bE, bF, au, bG, bH, av, aw int32
	var bI, bJ, bK, bL, bM, bN, ax, bO, bP, bQ, bR, bS, ay, az, bT, c int32
	var bU, aA, aB, ac, ad, bV, bW, aC, ae, af, aD, p, q, aE, aF, aG int32
	var ag, ah, ai, aH, aI, aJ, aK, aL, A, d, B, bX, aM, aN, aO, aj int32
	var bY, C, bZ, b0, b1, b2, b3, j, b4, b5, b6, b7, b8, b9, ak, k int32
	var D, aP, E, F, ca, cb, cc, cd, ce, cf, cg, r, ch, ci, G, H int32
	var g, cj, aQ, ck, cl, aR, cm, cn, I, co, aS, cp, cq, al, aT, cr int32
	var cs, aU, aV, ct, J, K, L, cu, cv, cw, s, cx, am, cy, cz, N int32
	var cA, cB, cC, O, cD, aW, P, Q, R, S, T, cE, cF, cG, cH, cI int32
	var cJ, l, cK, cL, cM, aX, cN, aY, f, n, cO, cP, aZ, cQ, cR, cS int32
	var a0, U, cT, cU, V, cV, cW, cX, W, cY, t, u, v, w, cZ, c0 int32
	var c1, c2, c3, c4, an, c5, c6, c7 int32
	X = 0
	a1 = m.G1
	if a1 == 2 {
		goto j
	}
	o = l0
	ao = X
	x = X
k:
	a9 = m.G1
	if a9 == 2 {
		goto l
	}
	h = X
m:
	bg = m.G1
	if bg != 0 {
		goto n
	}
	y = base.B2i32(o&1 == 0)
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	z = o
	aa = y
q:
	bk = m.G1
	ap = 0
	if base.B2i32(bk == ap)|base.B2i32(h == ap) != 0 {
		goto r
	}
s:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	i = z
	ab = aa
u:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	c = x
w:
	bU = m.G1
	if bU == 0 {
		goto x
	}
	d = i
	B = ab
y:
	bX = m.G1
	if bX == 0 {
		goto z
	}
	aj = B
A:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
	aY = d
C:
	f = aY
	n = aj
c:
	cO = m.G1
	cP = m.G1
	if cP != 0 {
		goto D
	}
	aZ = base.B2i32(f&1 == 0)
E:
	if cO|aZ != 0 {
		goto F
	}
	U = f >> 1
G:
	cT = m.G1
	if cT == 0 {
		goto H
	}
	V = U
I:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	cX = m.G1
	if cX == 0 {
		goto L
	}
	W = V
d:
	cY = m.G1
	if cY == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	o = a6
	ao = a7
	x = a8
	goto k
a:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = w
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(an))) = t
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = v
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 12
	m.StepsLeft = b
	return 0
l:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	h = bf
	goto m
n:
	y = ao
	goto o
p:
	if y != 0 {
		i = o
		ab = y
		goto u
	}
	Z = o >> 1
	bi = base.B2i32(uint32(Z) < 16)
	if uint32(Z) < 16 {
		W = Z
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, _consts[13]))
	z = bj
	aa = bi
	goto q
r:
	aq = 0
	m.StepsLeft = b - 1
	Fn3993(m, z, 16884059, aq)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		t = z
		u = aa
		v = x
		w = aq
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ar = 0
	bo = m.G1
	if bo == 2 {
		goto N
	}
	e = i
O:
	bv = m.G1
	if bv == 2 {
		goto P
	}
	as = ar
Q:
	bC = m.G1
	if bC != 0 {
		goto R
	}
	at = base.B2i32(e == 0)
S:
	bD = m.G1
	if bD == 0 {
		goto T
	}
U:
	bF = m.G1
	au = 0
	if base.B2i32(bF == au)|base.B2i32(as == au) != 0 {
		goto V
	}
	av = e
W:
	aw = av
X:
	bI = m.G1
	if bI == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = 1
	bT = m.G1
	if bT == az {
		t = i
		u = ab
		v = x
		w = az
		goto a
	}
	c = ay
	goto w
N:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	e = bu
	goto O
Z:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + ax
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = e
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + ax
	ay = 0
	goto e
P:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	as = bB
	goto Q
R:
	at = ar
	goto S
T:
	if at != 0 {
		goto f
	}
	if e&3 != 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if bE&31 == 5 {
		aw = e
		goto X
	}
f:
	goto U
V:
	m.StepsLeft = b - 1
	bG = Fn6096(m, e, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto Z
	}
	av = bG
	goto W
Y:
	ay = aw
	goto e
x:
	if c == 2 {
		A = i
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aA <= 0 {
		A = i
		goto g
	}
	aB = c + 16
	ac = 1
	ad = 18087536
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(aA != 3) == 0 {
		goto ab
	}
ac:
	aL = ac + 1
	if aL != 13 {
		ac = aL
		ad = ad + 4
		goto aa
	}
	A = c
g:
	d = A
	B = base.B2i32(A == 0)
	goto y
ab:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bV&32 != 0 {
		goto ad
	}
	aC = aB
ae:
	ae = ad
	af = aC
	aD = 3
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if q != 0 {
		goto ag
	}
	aE = 0
ah:
	if aE == 0 {
		goto ai
	}
	if uint32((p-65)&255) < 26 {
		goto aj
	}
	ag = p
ak:
	if uint32((q-65)&255) < 26 {
		goto al
	}
	ah = q
am:
	if ag == ah&255 {
		goto an
	}
	if base.I32_extend8_s(ah) < base.I32_extend8_s(ag) {
		goto ao
	}
	aI = -1
ap:
	aJ = aI
aq:
	aK = aJ
ar:
	if aK == 0 {
		W = ac
		goto d
	}
	goto ac
ad:
	bW = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bW
	goto ae
ag:
	aE = p
	goto ah
ai:
	if q&255 != 0 {
		goto as
	}
	aF = 0
at:
	if p != 0 {
		goto au
	}
	aG = aF
av:
	aK = aG
	goto ar
as:
	aF = -1
	goto at
au:
	aG = 1
	goto av
aj:
	ag = p | 32
	goto ak
al:
	ah = q | 32
	goto am
an:
	ai = 1
	aH = aD - ai
	if aH == 0 {
		aJ = 0
		goto aq
	}
	ae = ae + ai
	af = af + ai
	aD = aH
	goto af
ao:
	aI = 1
	goto ap
z:
	if B != 0 {
		f = d
		n = B
		goto c
	}
	aM = d & 3
	if aM != 0 {
		f = d
		n = aM
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = base.B2i32(aN&31 != 5)
	if aN&31 != 5 {
		f = d
		n = aO
		goto c
	}
	aj = aO
	goto A
B:
	C = 0
	bZ = m.G1
	if bZ == 2 {
		goto aw
	}
	ak = d
	k = 10
	D = 1
	aP = C
	E = C
	F = C
ax:
	ca = m.G1
	if ca == 2 {
		goto ay
	}
	r = C
az:
	ch = m.G1
	if ch == 0 {
		goto aA
	}
	H = ak
	g = aP
aB:
	cj = m.G1
	aQ = 0
	if base.B2i32(cj == aQ)|base.B2i32(r == aQ) != 0 {
		goto aC
	}
	aR = H
aD:
	cm = m.G1
	if cm == 0 {
		goto aE
	}
	I = aR
aF:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(r == 1) != 0 {
		goto aG
	}
aH:
	cq = m.G1
	if cq == 0 {
		goto aI
	}
	J = I
	K = E
	L = F
aJ:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(r == 2) != 0 {
		goto aK
	}
	s = J
aL:
	cx = m.G1
	if cx != 0 {
		goto aM
	}
	am = base.B2i32(D == 0)
aN:
	cy = m.G1
	if cy == 0 {
		goto aO
	}
	N = s
aP:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(r == 3) != 0 {
		goto aQ
	}
aR:
	cC = m.G1
	if cC == 0 {
		goto aS
	}
	O = N
h:
	cD = m.G1
	if cD == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cN = m.G1
	if cN == 1 {
		t = d
		u = aj
		v = c
		w = 2
		goto a
	}
	aY = aX
	goto C
aw:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 24
	b3 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ak = b4
	k = b9
	D = b5
	aP = b6
	E = b7
	F = b8
	goto ax
b:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = T
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = S
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 24
	aX = 0
	goto i
ay:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	r = cg
	goto az
aA:
	ci = m.G0
	G = ci - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ak
	H = G + 12
	g = G
	goto aB
aC:
	m.StepsLeft = b - 1
	ck = Fn7606(m, H)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		P = H
		Q = k
		R = E
		S = F
		T = 0
		goto b
	}
	aR = ck
	goto aD
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	I = cn
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn7610(m, I)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cp = m.G1
	if cp == aS {
		P = I
		Q = k
		R = E
		S = F
		T = aS
		goto b
	}
	goto aH
aI:
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = al + 16
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if cr&32 != 0 {
		goto aU
	}
	aU = aT
aV:
	if D != 0 {
		goto aW
	}
	aV = g + 8
aX:
	ct = *(*int32)(unsafe.Add(a, uint32(al+12)))
	J = ct
	K = aU
	L = aV
	goto aJ
aU:
	cs = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cs
	goto aV
aW:
	aV = 0
	goto aX
aK:
	m.StepsLeft = b - 1
	cv = Fn3281(m, K, J, L, 0, k, 7)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		P = J
		Q = k
		R = K
		S = L
		T = 2
		goto b
	}
	s = cv
	goto aL
aM:
	am = k
	goto aN
aO:
	if am != 0 {
		O = s
		goto h
	}
	if s != 2 {
		O = s
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = cz
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn3286(m, N)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		P = N
		Q = am
		R = K
		S = L
		T = 3
		goto b
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	m.G0 = g + 16
	if O == 2 {
		goto aY
	}
	aW = O
aZ:
	aX = aW
	goto i
aY:
	aW = 1
	goto aZ
D:
	aZ = n
	goto E
F:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(h == 3) != 0 {
		goto a0
	}
	a0 = f
a1:
	U = a0
	goto G
a0:
	m.StepsLeft = b - 1
	cR = Fn5901(m, f)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		t = f
		u = n
		v = c
		w = 3
		goto a
	}
	a0 = cR
	goto a1
H:
	if uint32(U) < 16 {
		W = U
		goto d
	}
	cU = *(*int32)(unsafe.Add(a, _consts[13]))
	V = cU
	goto I
J:
	m.StepsLeft = b - 1
	Fn3993(m, V, 16884059, 0)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		t = V
		u = n
		v = c
		w = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b
	return W
}
func Fn8332(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aC, aD, aE, aF, aG, l, aH, aI, aJ, aK, aL, n, o, S, T int32
	var H, aM, aN, aO, aP, aQ, aR, aS, d, aT, aU, U, aV, u, c, aW int32
	var v, aX, V, p, aY, aZ, a0, a1, a2, w, a3, a4, a5, a6, x, W int32
	var X, Y, a7, a8, a9, ba, bb, bc, bd, Z, be, bf, I, aa, ab, ac int32
	var ad, ae, bg, y, bh, af, z, ag, A, bi, ah, bj, ai, aj, ak, al int32
	var am, bk, J, K, bl, an, bm, bn, bo, bp, bq, br, bs, bt, B, bu int32
	var bv, bw, bx, ao, by, bz, C, i, bA, bB, ap, bC, q, bD, aq, bE int32
	var L, bF, bG, bH, bI, bJ, ar, bK, bL, N, O, bM, bN, bO, bP, bQ int32
	var bR, bS, P, bT, as, bU, bV, Q, bW, bX, at, bY, j, bZ, au, av int32
	var b0, b1, b2, b3, b4, b5, aw, b6, b7, b8, ax, b9, r, ca, cb, D int32
	var cc, cd, ay, az, ce, cf, E, k, cg, ch, ci, F, cj, aA, ck, cl int32
	var cm, e, cn, co, cp, cq, cr, G, cs, ct, R, cu, aB, cv, cw, f int32
	var g, h, cx, cy, cz, cA, cB, cC, s, cD, cE, cF int32
	t = 0
	aC = m.G1
	if aC == 2 {
		goto h
	}
	n = l0
	o = l1
	S = t
	T = t
	H = t
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	d = t
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	u = S
	c = T
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	v = u
o:
	aX = m.G1
	V = 0
	if base.B2i32(aX == V)|base.B2i32(d == V) != 0 {
		goto p
	}
q:
	ao = v
r:
	by = m.G1
	if by == 0 {
		goto s
	}
	C = ao
	i = H
t:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
	q = C
v:
	bD = m.G1
	if q != 0 {
		goto w
	}
	aq = 1
x:
	if aq != 0 {
		goto y
	}
	ay = q
	az = i
z:
	ce = m.G1
	if ce == 0 {
		goto A
	}
	E = ay
	k = az
B:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(d == 4) != 0 {
		goto C
	}
	F = E
D:
	cj = m.G1
	if F != 0 {
		goto E
	}
	aA = 1
F:
	if aA != 0 {
		goto G
	}
H:
	cq = m.G1
	if cq == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = aH
	o = aL
	S = aI
	T = aJ
	H = aK
	goto i
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = h
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = g
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 20
	m.StepsLeft = b
	return 0
j:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	d = aS
	goto k
l:
	aU = m.G0
	U = aU - 16
	m.G0 = U
	aV = *(*int32)(unsafe.Add(a, _consts[8]))
	u = aV
	c = U
	goto m
n:
	if u != 0 {
		ao = u
		goto r
	}
	v = c + 8
	goto o
p:
	p = 0
	aY = m.G1
	if aY == 2 {
		goto J
	}
	x = v
	W = p
	X = p
	Y = p
K:
	a7 = m.G1
	if a7 == 2 {
		goto L
	}
	Z = p
M:
	be = m.G1
	if be == 0 {
		goto N
	}
	af = p
	z = W
	ag = X
	A = Y
O:
	bi = m.G1
	if bi == 0 {
		goto P
	}
	K = ag
Q:
	bl = m.G1
	an = 0
	if base.B2i32(bl == an)|base.B2i32(Z == an) != 0 {
		goto R
	}
b:
	bn = m.G1
	if bn == 0 {
		goto S
	}
c:
	bx = m.G1
	if bx == 1 {
		f = v
		g = H
		h = 0
		goto a
	}
	goto q
J:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = a3
	W = a6
	X = a4
	Y = a5
	goto K
T:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(B))) = x
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = z
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 16
	goto c
L:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	Z = bd
	goto M
N:
	bf = m.G0
	I = bf - 16
	m.G0 = I
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	if ab != 0 {
		y = ab
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ac
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if ae == ad {
		y = ad
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	y = bg
d:
	bh = *(*int32)(unsafe.Add(a, uint32(aa+44)))
	af = base.B2i32(y != bh)
	z = I
	ag = y
	A = aa
	goto O
P:
	if af == 0 {
		goto U
	}
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	if aj != 0 {
		J = aj
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ak
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	if am == al {
		J = al
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(am+12)))
	J = bk
e:
	K = J
	goto Q
U:
	ah = A + 48
	bj = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bj + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	*(*int32)(unsafe.Add(a, uint32(x))) = ai
	goto b
R:
	m.StepsLeft = b - 1
	Fn9086(m, K, A, x)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto T
	}
	goto b
S:
	m.G0 = z + 16
	goto c
s:
	bz = *(*int32)(unsafe.Add(a, _consts[88]))
	C = bz
	i = c + 12
	goto t
u:
	m.StepsLeft = b - 1
	bB = Fn7464(m, C, n, i)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bC = m.G1
	if bC == ap {
		f = C
		g = i
		h = ap
		goto a
	}
	q = bB
	goto v
w:
	aq = bD
	goto x
y:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 2) != 0 {
		goto V
	}
	r = q
W:
	ca = m.G1
	if ca == 0 {
		goto X
	}
	D = i
Y:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 3) != 0 {
		goto Z
	}
aa:
	ay = r
	az = D
	goto z
V:
	L = 0
	bF = m.G1
	if bF == 2 {
		goto ab
	}
	N = L
	O = L
ac:
	bM = m.G1
	if bM == 2 {
		goto ad
	}
	P = L
ae:
	bT = m.G1
	as = 0
	if base.B2i32(bT == as)|base.B2i32(P == as) != 0 {
		goto af
	}
	Q = O
ag:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(P == 1) != 0 {
		goto ah
	}
	j = N
ai:
	bZ = m.G1
	if bZ == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b9 = m.G1
	if b9 == 1 {
		f = q
		g = i
		h = 2
		goto a
	}
	r = ax
	goto W
ab:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ar)))
	bL = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	N = bK
	O = bL
	goto ac
g:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = av
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = N
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = au
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
	ax = 0
	goto f
ad:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	P = bS
	goto ae
af:
	m.StepsLeft = b - 1
	bU = Fn4592(m, 48)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		au = O
		av = 0
		goto g
	}
	Q = bU
	goto ag
ah:
	m.StepsLeft = b - 1
	bX = Fn4592(m, 24)
	a = m.M
	b = m.StepsLeft
	at = 1
	bY = m.G1
	if bY == at {
		au = Q
		av = at
		goto g
	}
	j = bX
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = Q
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 18082752
	*(*int64)(unsafe.Add(a, uint32(j))) = 770
	ax = j
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	cb = *(*int32)(unsafe.Add(a, _consts[88]))
	D = cb
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn7471(m, D, n, r)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		f = r
		g = D
		h = 3
		goto a
	}
	goto aa
A:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = c + 12
	k = cf
	goto B
C:
	m.StepsLeft = b - 1
	ch = Fn7464(m, k, o, E)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		f = E
		g = k
		h = 4
		goto a
	}
	F = ch
	goto D
E:
	aA = cj
	goto F
G:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(d == 5) != 0 {
		goto ak
	}
	e = F
al:
	cn = m.G1
	if cn == 0 {
		goto am
	}
an:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(d == 6) != 0 {
		goto ao
	}
ap:
	goto H
ak:
	m.StepsLeft = b - 1
	cl = Fn4592(m, 16)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		f = F
		g = k
		h = 5
		goto a
	}
	e = cl
	goto al
am:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	goto an
ao:
	m.StepsLeft = b - 1
	Fn7471(m, k, o, e)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		f = e
		g = k
		h = 6
		goto a
	}
	goto ap
I:
	cr = *(*int32)(unsafe.Add(a, _consts[8]))
	if cr == 0 {
		goto aq
	}
ar:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 16
	m.StepsLeft = b
	return cw
aq:
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	cs = *(*int32)(unsafe.Add(a, uint32(G+184)))
	ct = *(*int32)(unsafe.Add(a, uint32(G+44)))
	if cs == ct {
	}
	R = G + 48
	cu = *(*int32)(unsafe.Add(a, uint32(R)))
	aB = cu - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = aB
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aB
	cv = *(*int32)(unsafe.Add(a, uint32(R)))
	if cv == 0 {
		goto as
	}
at:
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(G+44))) = 0
	goto at
}
func Fn8350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aw, ax, ay, az, aA, e, aB, aC, aD, aE, aF, aG, aH, aI, T int32
	var h, E, F, U, V, W, X, aJ, aK, aL, aM, aN, aO, aP, l, aQ int32
	var Y, aR, aS, G, i, aT, aU, p, aV, d, aW, aX, q, aY, r, aZ int32
	var Z, s, a0, H, j, aa, ab, ac, ad, I, ae, af, ag, J, ah, ai int32
	var a1, n, K, L, o, t, N, a2, aj, u, a3, a4, a5, a6, a7, v int32
	var a8, a9, ba, bb, w, O, ak, al, bc, bd, be, bf, bg, bh, bi, am int32
	var bj, bk, bl, P, Q, bm, an, bn, bo, ao, bp, bq, br, bs, bt, bu int32
	var bv, x, bw, bx, by, ap, bz, c, bA, aq, bB, bC, k, bD, ar, R int32
	var S, bE, as, bF, bG, y, bH, bI, bJ, bK, bL, bM, bN, at, bO, au int32
	var z, bP, bQ, bR, av, A, bS, B, C, D, bT, bU, bV, bW, bX, bY int32
	var f, bZ, b0, b1 int32
	var b2 int64
	g = 0
	aw = m.G1
	if aw == 2 {
		goto i
	}
	T = l0
	h = l1
	E = l2
	F = g
	U = g
	V = g
	W = g
	X = g
j:
	aJ = m.G1
	if aJ == 2 {
		goto k
	}
	l = g
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
	G = T
	i = U
n:
	aT = m.G1
	if aT == 0 {
		goto o
	}
	p = G
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	L = p
	o = V
	t = W
	N = X
r:
	a2 = m.G1
	aj = 0
	if base.B2i32(a2 == aj)|base.B2i32(l == aj) != 0 {
		goto s
	}
	c = L
t:
	bA = m.G1
	if bA == 0 {
		goto u
	}
	S = F
v:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
x:
	bG = m.G1
	if bG != 0 {
		goto y
	}
	y = base.B2i32(c == 0)
z:
	bH = m.G1
	if bH == 0 {
		goto A
	}
B:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
a:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
	at = c
E:
	bO = m.G1
	if bO == 0 {
		goto F
	}
	z = at
f:
	bP = m.G1
	if bP == 0 {
		goto G
	}
	av = i
H:
	A = av
e:
	bS = m.G1
	if bS == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 32
	aA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = aB
	h = aI
	E = aC
	F = aD
	U = aE
	V = aF
	W = aG
	X = aH
	goto j
b:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = D
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = N
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 32
	m.StepsLeft = b
	return 0
k:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	l = aP
	goto l
m:
	Y = 0
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	G = base.B2i32(aS == Y)
	i = Y
	goto n
o:
	if G != 0 {
		A = i
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+12)))
	p = aU
	goto p
q:
	if p != 0 {
		z = p
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aW = base.B2i32(d == 0)
	if d == 0 {
		A = i
		goto e
	}
	if d&3 == 0 {
		j = d
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aX == 0 {
		goto J
	}
	q = d + 1
	if q&3 == 0 {
		j = q
		goto c
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aY == 0 {
		n = q
		goto d
	}
	r = d + 2
	if r&3 == 0 {
		j = r
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aZ == 0 {
		n = r
		goto d
	}
	Z = 3
	s = d + Z
	if s&Z == 0 {
		j = s
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a0 == 0 {
		n = s
		goto d
	}
	H = d + 4
	if H&3 != 0 {
		n = H
		goto d
	}
	j = H
c:
	aa = j - 5
	ab = j - 4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 4
	ad = aa + ac
	I = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = I
		goto K
	}
	ag = ad
	J = I
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 1
	ai = ag + ah
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if a1 != 0 {
		ag = ai
		J = J + ah
		goto L
	}
	n = ai
d:
	K = n - d
M:
	L = aW
	o = K
	t = K + 10
	N = d
	goto r
J:
	K = 0
	goto M
s:
	u = 0
	a3 = m.G1
	if a3 == 2 {
		goto N
	}
	w = u
	O = t
	ak = u
	al = u
O:
	bc = m.G1
	if bc == 2 {
		goto P
	}
	am = u
Q:
	bj = m.G1
	if bj == 0 {
		goto R
	}
	P = ak
	Q = al
S:
	bm = m.G1
	an = 0
	if base.B2i32(bm == an)|base.B2i32(am == an) != 0 {
		goto T
	}
	ao = w
U:
	bp = m.G1
	if bp == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bz = m.G1
	if bz == 1 {
		B = L
		C = F
		D = 0
		goto b
	}
	c = ap
	goto t
N:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = a8
	O = a9
	ak = bb
	al = ba
	goto O
W:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = P
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 16
	ap = 0
	goto g
P:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	am = bi
	goto Q
R:
	bk = *(*int32)(unsafe.Add(a, _consts[12]))
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	P = bl
	Q = bk
	goto S
T:
	m.StepsLeft = b - 1
	bn = Fn7527(m, P, w, O, Q)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto W
	}
	ao = bn
	goto U
V:
	ap = ao
	goto g
u:
	aq = c + 16
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bB&32 != 0 {
		goto X
	}
	k = aq
Y:
	bD = int32(*(*uint16)(unsafe.Add(a, _consts[89])))
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(bD)
	b2 = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(k))) = b2
	if o == 0 {
		R = k
		goto h
	}
	if o == 0 {
		R = k
		goto h
	}
	ar = k + 10
	base.MemoryCopy(m, ar, N, o)
	R = ar
h:
	S = R
	goto v
X:
	bC = *(*int32)(unsafe.Add(a, uint32(aq)))
	k = bC
	goto Y
w:
	m.StepsLeft = b - 1
	Fn7561(m, c, t)
	a = m.M
	b = m.StepsLeft
	as = 1
	bF = m.G1
	if bF == as {
		B = c
		C = S
		D = as
		goto b
	}
	goto x
y:
	y = S
	goto z
A:
	if y != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bI&8 != 0 {
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn8431(m, c)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		B = c
		C = y
		D = 2
		goto b
	}
	goto a
D:
	m.StepsLeft = b - 1
	bM = Fn5745(m, c)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		B = c
		C = y
		D = 3
		goto b
	}
	at = bM
	goto E
F:
	au = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if au != 0 {
		z = au
		goto f
	}
	m.StepsLeft = b
	return 0
G:
	bQ = *(*int32)(unsafe.Add(a, uint32(z+44)))
	if bQ != 1 {
		A = i
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(z+4)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	av = 1
	goto H
I:
	m.StepsLeft = b
	return A
}
func Fn8357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aa, ab, ac, ad, ae, f, af, ag, ah, ai, aj, ak, al, am, c int32
	var n, d, h, F, G, H, t, an, ao, ap, aq, ar, as, at, u, au int32
	var av, I, J, v, aw, ax, ay, o, az, w, j, e, aA, x, y, k int32
	var l, K, L, N, O, z, A, P, p, B, aB, Q, aC, aD, q, aE int32
	var R, aF, r, C, aG, S, aH, T, aI, s, aJ, D, E, aK, U, aL int32
	var aM, aN, aO, V, W, aP, X, Y, Z, aQ, aR, aS, aT, aU, aV, g int32
	var aW, aX, aY int32
	i = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	c = l0
	n = l1
	d = l2
	h = l3
	F = i
	G = i
	H = i
	t = i
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	u = i
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	w = F
	j = G
	e = H
j:
	aA = m.G1
	if aA|w == 0 {
		goto k
	}
	B = w
l:
	aB = m.G1
	Q = 0
	if base.B2i32(aB == Q)|base.B2i32(u == Q) != 0 {
		goto m
	}
	q = B
n:
	aE = m.G1
	if aE == 0 {
		goto o
	}
	R = q
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	r = R
	C = t
r:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(u == 1) != 0 {
		goto s
	}
	s = r
t:
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
	D = h
	E = s
a:
	aK = m.G1
	if aK != 0 {
		goto v
	}
	U = c + 52
	aL = *(*int32)(unsafe.Add(a, uint32(U)))
	if aL != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = E
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aN
	*(*int32)(unsafe.Add(a, uint32(c+28))) = D
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = aO
	V = 0
y:
	W = V
z:
	aP = m.G1
	if aP == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 32
	ae = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+24))
	al = *(*int32)(unsafe.Add(a, uint32(f)+28))
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = af
	n = am
	d = ag
	h = ah
	F = ai
	G = aj
	H = ak
	t = al
	goto f
b:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = Z
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = Y
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 32
	m.StepsLeft = b
	return 0
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	u = at
	goto h
i:
	av = m.G0
	I = av - 16
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if J == 0 {
		o = 17013876
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(J)))
	aw = *(*int32)(unsafe.Add(a, uint32(v+44)))
	if aw == 2 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v+4)))
	o = ay
c:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	w = base.B2i32(az == 0)
	j = o
	e = I
	goto j
B:
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	o = ax
	goto c
k:
	x = h
	y = j
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if l != 0 {
		goto D
	}
	K = 0
E:
	if K == 0 {
		goto F
	}
	O = 1
	if uint32((k-65)&255) < 26 {
		goto G
	}
	z = k
H:
	if uint32((l-65)&255) < 26 {
		goto I
	}
	A = l
J:
	if z == A&255 {
		x = x + O
		y = y + O
		goto C
	}
	if base.I32_extend8_s(A) < base.I32_extend8_s(z) {
		goto K
	}
	P = -1
L:
	p = P
M:
	if p != 0 {
		R = p
		goto p
	}
	B = p
	goto l
D:
	K = k
	goto E
F:
	if l&255 != 0 {
		goto N
	}
	L = 0
O:
	if k != 0 {
		goto P
	}
	N = L
Q:
	p = N
	goto M
N:
	L = -1
	goto O
P:
	N = 1
	goto Q
G:
	z = k | 32
	goto H
I:
	A = l | 32
	goto J
K:
	P = 1
	goto L
m:
	m.StepsLeft = b - 1
	aC = Fn4592(m, d)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		X = B
		Y = t
		Z = 0
		goto b
	}
	q = aC
	goto n
o:
	if d == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, q, n, d)
d:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	D = h
	E = q
	goto a
q:
	r = e + 12
	C = e + 8
	goto r
s:
	S = 0
	m.StepsLeft = b - 1
	aH = Fn8345(m, h, j, n, d, S, S, r, C)
	a = m.M
	b = m.StepsLeft
	T = 1
	aI = m.G1
	if aI == T {
		X = r
		Y = C
		Z = T
		goto b
	}
	s = aH
	goto t
u:
	if s != 0 {
		D = j
		E = s
		goto a
	}
	W = -1
	goto z
v:
	V = c
	goto y
w:
	aM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	Fn4615(m, aM)
	a = m.M
	b = m.StepsLeft
	goto x
A:
	m.G0 = e + 16
	m.StepsLeft = b
	return W
}
func Fn8419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, V, t, u, v, w, x, j, k, y, z, A, e, h, B, d int32
	var l, c, C, n, o, p, D, W, q, E, f, g, F, G, H, i int32
	var I, J, K, r, L, N, X, O int32
	var P, Q, Y, Z, R, S, T, aa, U int64
	s = 16
	V = *(*int32)(unsafe.Add(b, uint32(l0+s)))
	t = *(*int32)(unsafe.Add(b, uint32(l1+s)))
	u = V - t
	if u != 0 {
		h = u
		goto a
	}
	v = l0 + 20
	w = t << 2
	x = v + w
	j = l1 + w + 16
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = x - 4
	y = *(*int32)(unsafe.Add(b, uint32(k)))
	z = *(*int32)(unsafe.Add(b, uint32(j)))
	if y != z {
		goto c
	}
	if uint32(v) < uint32(k) {
		x = k
		j = j - 4
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn9848(m, 24)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(e+20))) = 0
	P = 4294967296
	*(*int64)(unsafe.Add(b, uint32(e+12))) = P
	*(*int64)(unsafe.Add(b, uint32(e+4))) = P
	m.StepsLeft = a
	return e
a:
	B = 0
	if h < B {
		goto e
	}
	d = l0
f:
	l = *(*int32)(unsafe.Add(b, uint32(d+4)))
	m.StepsLeft = a - 1
	c = Fn9848(m, int32(int64(int32(4)<<(uint(l)%32))+int64(int32(20))))
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto g
	}
	O = 0
h:
	m.StepsLeft = a
	return O
c:
	if uint32(y) < uint32(z) {
		goto i
	}
	A = 1
j:
	h = A
	goto a
i:
	A = -1
	goto j
d:
	m.StepsLeft = a
	return 0
e:
	d = l1
	goto f
g:
	C = 0
	*(*int32)(unsafe.Add(b, uint32(c+16))) = C
	*(*int32)(unsafe.Add(b, uint32(c+8))) = int32(1) << (uint(l) % 32)
	*(*int32)(unsafe.Add(b, uint32(c+4))) = l
	*(*int32)(unsafe.Add(b, uint32(c+12))) = int32(uint32(h) >> 31)
	if h < C {
		goto k
	}
	n = l1
l:
	o = 20
	p = n + o
	D = 16
	W = *(*int32)(unsafe.Add(b, uint32(n+D)))
	q = c + o
	E = *(*int32)(unsafe.Add(b, uint32(d+D)))
	f = B
	Q = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int64(*(*uint32)(unsafe.Add(b, uint32(f+d+20))))
	Z = int64(*(*uint32)(unsafe.Add(b, uint32(f+p))))
	R = Y - (Q + Z)
	*(*uint32)(unsafe.Add(b, uint32(f+q))) = uint32(R)
	S = int64(uint64(R)>>32) & 1
	g = f + 4
	if uint32(p+g) < uint32(p+W<<2) {
		f = g
		Q = S
		goto m
	}
	F = d + o + E<<2
	G = g + d
	if uint32(F) <= uint32(G+20) {
		goto n
	}
	H = g + q
	i = 0
	T = S
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = i + G
	aa = int64(*(*uint32)(unsafe.Add(b, uint32(I+20))))
	U = aa - T
	*(*uint32)(unsafe.Add(b, uint32(i+H))) = uint32(U)
	J = i + 4
	if uint32(I+24) < uint32(F) {
		i = J
		T = int64(uint64(U)>>32) & 1
		goto o
	}
	K = J + H
p:
	r = K - 4
	L = E + 1
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = L - 1
	X = *(*int32)(unsafe.Add(b, uint32(r)))
	if X == 0 {
		r = r - 4
		L = N
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(c+16))) = N
	O = c
	goto h
k:
	n = l0
	goto l
n:
	K = g + q
	goto p
}
func Fn8479(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aA, aB, aC, aD, aE, g, aF, aG, aH, aI, aJ, aK, c, V, F int32
	var W, l, h, aL, aM, aN, aO, aP, aQ, aR, r, aS, aT, X, aU, s int32
	var d, aV, G, Y, H, aW, Z, I, aX, aY, aZ, a0, a1, aa, a2, a3 int32
	var ab, ac, a4, a5, a6, a7, a8, a9, ba, ad, bb, bc, ae, bd, t, u int32
	var be, bf, af, v, bg, ag, bh, bi, ah, J, bj, bk, bl, bm, bn, bo int32
	var bp, ai, bq, br, bs, aj, bt, e, bu, bv, ak, bw, al, i, w, bx int32
	var x, by, bz, y, n, o, bA, bB, am, bC, z, bD, an, bE, ao, ap int32
	var j, A, B, C, aq, bF, ar, K, L, N, p, bG, as, bH, D, O int32
	var bI, at, au, av, bJ, E, P, bK, bL, bM, aw, bN, ax, bO, q, bP int32
	var ay, az, bQ, Q, R, S, T, U, bR, bS, bT, bU, bV, bW, k, bX int32
	var bY, bZ int32
	f = 0
	aA = m.G1
	if aA == 2 {
		goto g
	}
	c = l0
	V = f
	F = f
	W = f
	l = f
	h = f
h:
	aL = m.G1
	if aL == 2 {
		goto i
	}
	r = f
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	s = V
	d = W
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	H = s
n:
	aW = m.G1
	Z = 0
	if base.B2i32(aW == Z)|base.B2i32(r == Z) != 0 {
		goto o
	}
	e = F
p:
	bu = m.G1
	if bu == 0 {
		goto q
	}
	i = H
	w = l
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	y = e
	n = w
	o = h
t:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
	z = y
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	ao = i
	ap = z
x:
	j = ao
	A = ap
	B = n
	C = o
a:
	if j != 0 {
		goto y
	}
	aq = c + 16
z:
	bF = m.G1
	if bF != 0 {
		goto A
	}
	ar = aq
B:
	K = j
	L = B
	N = C
	p = ar
c:
	bG = m.G1
	if bG == 0 {
		goto C
	}
	D = K
	O = L
D:
	bI = m.G1
	if D != 0 {
		goto E
	}
	at = 1
F:
	if at != 0 {
		goto G
	}
	az = D
H:
	bQ = m.G1
	if bQ == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 24
	aE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = aF
	V = aG
	F = aK
	W = aH
	l = aI
	h = aJ
	goto h
b:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = U
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = T
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 24
	m.StepsLeft = b
	return 0
i:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	r = aR
	goto j
k:
	aT = m.G0
	X = aT - 16
	m.G0 = X
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	s = base.B2i32(aU&1 == 0)
	d = X
	goto l
m:
	if s == 0 {
		goto J
	}
	Y = s
K:
	K = Y
	L = l
	N = h
	p = c + 16
	goto c
L:
	H = G
	goto n
J:
	G = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if G != 0 {
		goto L
	}
	Y = G
	goto K
o:
	I = 0
	aX = m.G1
	if aX == 2 {
		goto M
	}
	ab = I
	ac = I
N:
	a4 = m.G1
	if a4 == 2 {
		goto O
	}
	ad = I
P:
	bb = m.G1
	if bb == 0 {
		goto Q
	}
	t = ab
	u = ac
R:
	be = m.G1
	if be == 0 {
		goto S
	}
	v = t
T:
	bg = m.G1
	ag = 0
	if base.B2i32(bg == ag)|base.B2i32(ad == ag) != 0 {
		goto U
	}
	ah = v
V:
	J = ah
d:
	bj = m.G1
	if bj == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bt = m.G1
	if bt == 1 {
		Q = H
		R = F
		S = l
		T = h
		U = 0
		goto b
	}
	e = aj
	goto p
M:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = a2
	ac = a3
	goto N
X:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = v
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = u
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 8
	aj = 0
	goto e
O:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ad = ba
	goto P
Q:
	bc = m.G0
	ae = bc - 16
	m.G0 = ae
	bd = *(*int32)(unsafe.Add(a, _consts[91]))
	t = bd
	u = ae
	goto R
S:
	if t == 0 {
		goto Y
	}
	bf = *(*int32)(unsafe.Add(a, _consts[92]))
	if bf == 0 {
		J = t
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = af
	v = af
	goto T
Y:
	J = 18709248
	goto d
U:
	m.StepsLeft = b - 1
	bh = Fn8865(m, v)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto X
	}
	ah = bh
	goto V
W:
	m.G0 = u + 16
	aj = J
	goto e
q:
	if e == 0 {
		goto f
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e+72))))
	if bv != 0 {
		goto f
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e+73))))
	if ak == 0 {
		K = ak
		L = l
		N = h
		p = c + 16
		goto c
	}
f:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	al = 0
	i = al
	w = base.B2i32(bw&1 == al)
	goto r
s:
	if w != 0 {
		j = i
		A = e
		B = w
		C = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+96)))
	by = base.B2i32(x == 0)
	if x == 0 {
		j = i
		A = e
		B = x
		C = by
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	y = bz
	n = x
	o = d + 12
	goto t
u:
	m.StepsLeft = b - 1
	bB = Fn7464(m, n, y, o)
	a = m.M
	b = m.StepsLeft
	am = 1
	bC = m.G1
	if bC == am {
		Q = i
		R = y
		S = n
		T = o
		U = am
		goto b
	}
	z = bB
	goto v
w:
	an = base.B2i32(z == 0)
	if z == 0 {
		j = i
		A = an
		B = n
		C = o
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = bE
	ap = an
	goto x
y:
	aq = j
	goto z
A:
	ar = A
	goto B
C:
	as = p + 12
	bH = *(*int32)(unsafe.Add(a, uint32(as)))
	D = bH
	O = as
	goto D
E:
	at = bI
	goto F
G:
	au = D
	av = N
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = m.G1
	if bJ == 0 {
		goto aa
	}
	E = au
	P = av
ab:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(r == 2) != 0 {
		goto ac
	}
	aw = E
ad:
	bN = m.G1
	if bN == 0 {
		goto ae
	}
	ay = aw
af:
	az = ay
	goto H
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	E = d + 8
	P = d + 4
	goto ab
ac:
	m.StepsLeft = b - 1
	bL = Fn6710(m, c, p, 0, E, P)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		Q = E
		R = p
		S = O
		T = P
		U = 2
		goto b
	}
	aw = bL
	goto ad
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ax == 10 {
		goto ag
	}
	q = ax
ah:
	bP = base.B2i32(q == 0)
	if q == 0 {
		au = q
		av = bP
		goto Z
	}
	ay = q
	goto af
ag:
	bO = *(*int32)(unsafe.Add(a, uint32(O)))
	q = bO
	goto ah
I:
	m.G0 = d + 16
	m.StepsLeft = b
	return az
}
func Fn8520(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, as, at, au, av, aw, e, ax, ay, az, aA, aB, p, g, P, Q int32
	var q, aC, aD, aE, aF, aG, aH, aI, h, aJ, aK, R, S, T, aL, r int32
	var i, aM, U, aN, aO, j, aP, aQ, aR, aS, aT, aU, aV, s, aW, aX int32
	var aY, k, t, u, aZ, a0, a1, a2, a3, a4, a5, v, a6, V, a7, a8 int32
	var w, a9, W, ba, bb, X, Y, bc, bd, be, bf, bg, bh, x, bi, bj int32
	var bk, Z, bl, bm, bn, bo, bp, bq, br, bs, aa, bt, bu, c, l, bv int32
	var bw, bx, by, bz, bA, bB, y, bC, ab, ac, bD, bE, ad, z, bF, ae int32
	var af, bG, bH, ag, bI, bJ, bK, bL, bM, A, bN, bO, bP, n, B, C int32
	var bQ, bR, bS, bT, bU, bV, bW, D, bX, ah, bY, bZ, E, b0, ai, b1 int32
	var b2, aj, ak, b3, b4, b5, b6, b7, b8, F, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, G, ck, cl, cm, o, H, I, cn, co, cp, cq int32
	var cr, cs, ct, J, cu, al, cv, cw, K, cx, am, cy, cz, an, ao, cA int32
	var cB, cC, cD, cE, cF, L, cG, cH, cI, ap, cJ, cK, aq, cL, cM, cN int32
	var cO, cP, cQ, ar, cR, cS, cT, cU, cV, N, O, cW, cX, cY, cZ, c0 int32
	var c1, f, c2, c3, c4 int32
	d = 0
	as = m.G1
	if as == 2 {
		goto g
	}
	p = l0
	g = l1
	P = d
	Q = d
	q = d
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	h = d
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	r = P
	i = Q
l:
	aM = m.G1
	U = 0
	if base.B2i32(aM == U)|base.B2i32(h == U) != 0 {
		goto m
	}
n:
	aO = m.G1
	if aO != 0 {
		goto o
	}
	j = base.B2i32(i == 0)
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
r:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
t:
	bm = m.G1
	if bm == 0 {
		goto u
	}
v:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
x:
	cV = m.G1
	if cV == 0 {
		goto y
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
	e = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = ax
	g = ay
	P = aB
	Q = az
	q = aA
	goto h
a:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = O
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 20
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
	h = aI
	goto j
k:
	aK = m.G0
	R = aK - 16
	m.G0 = R
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	T = S + 88
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	r = T
	i = aL
	goto l
m:
	m.StepsLeft = b - 1
	Fn8787(m)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		N = q
		O = 0
		goto a
	}
	goto n
o:
	j = q
	goto p
q:
	if j != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	goto r
s:
	aR = m.G1
	if aR == 2 {
		goto z
	}
	k = 16902984
	t = i
	u = g
A:
	aZ = m.G1
	if aZ == 2 {
		goto B
	}
	v = 0
C:
	a6 = m.G1
	V = 0
	if base.B2i32(a6 == V)|base.B2i32(v == V) != 0 {
		goto D
	}
	w = k
E:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(v == 1) != 0 {
		goto F
	}
G:
	bb = m.G1
	if bb == 0 {
		goto H
	}
I:
	Z = 1
	bl = m.G1
	if bl == Z {
		N = j
		O = Z
		goto a
	}
	goto t
z:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 12
	aV = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	k = aW
	t = aX
	u = aY
	goto A
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = Y
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = u
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	goto I
B:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	v = a5
	goto C
D:
	m.StepsLeft = b - 1
	a7 = Fn7538(m, k)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		X = k
		Y = 0
		goto b
	}
	w = a7
	goto E
F:
	m.StepsLeft = b - 1
	Fn4121(m, w, t, u)
	a = m.M
	b = m.StepsLeft
	W = 1
	ba = m.G1
	if ba == W {
		X = w
		Y = W
		goto b
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bo = m.G1
	if bo == 2 {
		goto J
	}
	c = p
	l = g
K:
	bv = m.G1
	if bv == 2 {
		goto L
	}
	y = d
M:
	bC = m.G1
	if bC != 0 {
		goto N
	}
	ab = c
O:
	ac = 0
	bD = m.G1
	if bD == ac {
		goto P
	}
Q:
	bH = m.G1
	ag = 0
	if base.B2i32(bH == ag)|base.B2i32(y == ag) != 0 {
		goto R
	}
S:
	cd = m.G1
	if cd == 0 {
		goto T
	}
c:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(y == 1) != 0 {
		goto U
	}
V:
	cK = m.G1
	if cK == 0 {
		goto W
	}
X:
	cU = m.G1
	if cU == 1 {
		N = j
		O = 2
		goto a
	}
	goto x
J:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 8
	bs = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(aa)))
	bu = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	c = bt
	l = bu
	goto K
d:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aq
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = c
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = l
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	goto X
L:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	y = bB
	goto M
N:
	ab = 1
	goto O
P:
	if ab == ac {
		goto c
	}
	if c == 0 {
		goto Y
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bE&8220 != 0 {
		goto Z
	}
	ae = c
aa:
	af = ae
ab:
	bG = *(*int32)(unsafe.Add(a, _consts[65]))
	if af == bG {
		goto c
	}
	goto Q
Y:
	af = 0
	goto ab
Z:
	ad = c
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(ad+20)))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if bF&8220 != 0 {
		ad = z
		goto ac
	}
	ae = z
	goto aa
R:
	bI = m.G1
	if bI == 2 {
		goto ad
	}
	n = 16820222
	B = c
	C = l
ae:
	bQ = m.G1
	if bQ == 2 {
		goto af
	}
	D = 0
ag:
	bX = m.G1
	ah = 0
	if base.B2i32(bX == ah)|base.B2i32(D == ah) != 0 {
		goto ah
	}
	E = n
ai:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(D == 1) != 0 {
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
		aq = 0
		goto d
	}
	goto S
ad:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	bO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	n = bN
	B = bO
	C = bP
	goto ae
e:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ak
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aj
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	goto am
af:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	D = bW
	goto ag
ah:
	m.StepsLeft = b - 1
	bY = Fn7538(m, n)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		aj = n
		ak = 0
		goto e
	}
	E = bY
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4121(m, E, B, C)
	a = m.M
	b = m.StepsLeft
	ai = 1
	b1 = m.G1
	if b1 == ai {
		aj = E
		ak = ai
		goto e
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cf = m.G1
	if cf == 2 {
		goto an
	}
	o = 16820281
	H = c
	I = l
ao:
	cn = m.G1
	if cn == 2 {
		goto ap
	}
	J = 0
aq:
	cu = m.G1
	al = 0
	if base.B2i32(cu == al)|base.B2i32(J == al) != 0 {
		goto ar
	}
	K = o
as:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(J == 1) != 0 {
		goto at
	}
au:
	cz = m.G1
	if cz == 0 {
		goto av
	}
aw:
	ap = 1
	cJ = m.G1
	if cJ == ap {
		aq = ap
		goto d
	}
	goto V
an:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 12
	cj = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	cl = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	o = ck
	H = cl
	I = cm
	goto ao
f:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ao
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(L))) = an
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = I
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	goto aw
ap:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	J = ct
	goto aq
ar:
	m.StepsLeft = b - 1
	cv = Fn7538(m, o)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		an = o
		ao = 0
		goto f
	}
	K = cv
	goto as
at:
	m.StepsLeft = b - 1
	Fn4121(m, K, H, I)
	a = m.M
	b = m.StepsLeft
	am = 1
	cy = m.G1
	if cy == am {
		an = K
		ao = am
		goto f
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ, aR, aS, F int32
	var G, k, ae, af, l, ag, g, aT, aU, aV, aW, aX, aY, aZ, s, a0 int32
	var a1, ah, ai, c, H, n, a2, I, a3, J, t, a4, aj, K, a5, ak int32
	var L, a6, a7, a8, a9, ba, al, bb, bc, am, an, bd, be, bf, bg, bh int32
	var bi, bj, ao, bk, bl, ap, bm, u, v, bn, bo, aq, w, bp, ar, bq int32
	var br, as, N, bs, bt, bu, bv, bw, bx, by, at, bz, bA, bB, au, bC int32
	var d, bD, bE, bF, av, bG, i, x, bH, O, bI, y, o, p, bJ, bK int32
	var aw, bL, z, bM, bN, ax, j, A, B, C, ay, bO, az, P, Q, R int32
	var D, bP, bQ, bR, aA, bS, bT, bU, bV, bW, q, bX, bY, bZ, b0, b1 int32
	var S, T, E, U, V, b2, b3, b4, b5, b6, b7, b8, W, b9, aB, ca int32
	var cb, X, cc, cd, Y, ce, cf, aC, cg, ch, aD, aE, aF, ci, cj, ck int32
	var cl, cm, cn, r, co, cp, cq, cr, cs, Z, aa, ab, ac, ad, ct, cu int32
	var cv, cw, cx, cy, f, cz, cA, cB int32
	_ = cf
	h = 0
	aG = m.G1
	if aG == 2 {
		goto j
	}
	F = l0
	G = l1
	k = l2
	ae = h
	af = h
	l = h
	ag = h
	g = h
k:
	aT = m.G1
	if aT == 2 {
		goto l
	}
	s = h
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	c = G
	H = ae
	n = ag
o:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	J = H
	t = af
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	K = J
s:
	a5 = m.G1
	ak = 0
	if base.B2i32(a5 == ak)|base.B2i32(s == ak) != 0 {
		goto t
	}
	d = t
u:
	bD = m.G1
	if bD == 0 {
		goto v
	}
	i = K
	x = l
w:
	bH = m.G1
	if bH == 0 {
		goto x
	}
	y = d
	o = x
	p = g
y:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(s == 1) != 0 {
		goto z
	}
	z = y
A:
	bM = m.G1
	if bM == 0 {
		goto B
	}
	ax = i
C:
	j = ax
	A = z
	B = o
	C = p
b:
	if j != 0 {
		goto D
	}
	ay = c + 16
E:
	bO = m.G1
	if bO != 0 {
		goto F
	}
	az = ay
G:
	P = A
	Q = B
	R = C
	D = az
d:
	bP = m.G1
	if bP == 0 {
		goto H
	}
I:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(s == 2) != 0 {
		goto J
	}
a:
	cs = m.G1
	if cs == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 32
	aK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = aL
	G = aS
	k = aM
	ae = aN
	af = aO
	l = aQ
	ag = aP
	g = aR
	goto k
c:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ad
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ac
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 32
	m.StepsLeft = b
	return 0
l:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	s = aZ
	goto m
n:
	a1 = m.G0
	ah = a1 - 16
	m.G0 = ah
	ai = *(*int32)(unsafe.Add(a, uint32(G+8)))
	c = ai
	H = base.B2i32(ai == 0)
	n = ah
	goto o
p:
	if H != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = base.B2i32(I&30 != 2)
	if I&30 != 2 {
		goto a
	}
	J = base.B2i32(I&65536 == 0)
	t = a3
	goto q
r:
	if J == 0 {
		goto L
	}
M:
	P = t
	Q = l
	R = g
	D = c + 16
	goto d
N:
	K = aj
	goto s
L:
	aj = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aj != 0 {
		goto N
	}
	goto M
t:
	L = 0
	a6 = m.G1
	if a6 == 2 {
		goto O
	}
	am = L
	an = L
P:
	bd = m.G1
	if bd == 2 {
		goto Q
	}
	ao = L
R:
	bk = m.G1
	if bk == 0 {
		goto S
	}
	u = am
	v = an
T:
	bn = m.G1
	if bn == 0 {
		goto U
	}
	w = u
V:
	bp = m.G1
	ar = 0
	if base.B2i32(bp == ar)|base.B2i32(ao == ar) != 0 {
		goto W
	}
	as = w
X:
	N = as
e:
	bs = m.G1
	if bs == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bC = m.G1
	if bC == 1 {
		Z = K
		aa = t
		ab = l
		ac = g
		ad = 0
		goto c
	}
	d = au
	goto u
O:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 8
	ba = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(al)))
	bc = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = bb
	an = bc
	goto P
Z:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(at))) = w
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = v
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
	au = 0
	goto f
Q:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ao = bj
	goto R
S:
	bl = m.G0
	ap = bl - 16
	m.G0 = ap
	bm = *(*int32)(unsafe.Add(a, _consts[91]))
	u = bm
	v = ap
	goto T
U:
	if u == 0 {
		goto aa
	}
	bo = *(*int32)(unsafe.Add(a, _consts[92]))
	if bo == 0 {
		N = u
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aq
	w = aq
	goto V
aa:
	N = 18709248
	goto e
W:
	m.StepsLeft = b - 1
	bq = Fn8865(m, w)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto Z
	}
	as = bq
	goto X
Y:
	m.G0 = v + 16
	au = N
	goto f
v:
	if d == 0 {
		goto g
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if bE != 0 {
		goto g
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if bF == 0 {
		P = d
		Q = l
		R = g
		D = c + 16
		goto d
	}
g:
	av = 0
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	i = av
	x = base.B2i32(bG&1 == av)
	goto w
x:
	if x != 0 {
		j = i
		A = d
		B = x
		C = g
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if O == 0 {
		j = i
		A = d
		B = O
		C = g
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	y = bI
	o = O
	p = n + 12
	goto y
z:
	m.StepsLeft = b - 1
	bK = Fn7464(m, o, y, p)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bL = m.G1
	if bL == aw {
		Z = i
		aa = y
		ab = o
		ac = p
		ad = aw
		goto c
	}
	z = bK
	goto A
B:
	if z == 0 {
		j = i
		A = z
		B = o
		C = p
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ax = bN
	goto C
D:
	ay = j
	goto E
F:
	az = j
	goto G
H:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(D+78))))
	if bQ&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = F
	goto I
J:
	aA = 0
	bS = m.G1
	if bS == 2 {
		goto ab
	}
	S = 4686
	T = c
	E = k
	U = k
	V = aA
ac:
	b2 = m.G1
	if b2 == 2 {
		goto ad
	}
	W = aA
ae:
	b9 = m.G1
	aB = 0
	if base.B2i32(b9 == aB)|base.B2i32(W == aB) != 0 {
		goto af
	}
	X = E
ag:
	cc = m.G1
	if cc == 0 {
		goto ah
	}
	Y = V
ai:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(W == 1) != 0 {
		goto aj
	}
ak:
	ch = m.G1
	if ch == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cr = m.G1
	if cr == 1 {
		Z = D
		aa = P
		ab = Q
		ac = R
		ad = 2
		goto c
	}
	goto a
ab:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 20
	bW = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	bY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	S = bX
	T = b1
	E = bY
	U = bZ
	V = b0
	goto ac
i:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aF
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aE
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	goto h
ad:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	W = b8
	goto ae
af:
	m.StepsLeft = b - 1
	ca = Fn4500(m, E)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aD = E
		aE = V
		aF = 0
		goto i
	}
	X = ca
	goto ag
ah:
	m.StepsLeft = b - 1
	cd = Fn4153(m)
	a = m.M
	b = m.StepsLeft
	Y = cd
	goto ai
aj:
	m.StepsLeft = b - 1
	cf = Fn8127(m, S, T, X, U, 0, Y)
	a = m.M
	b = m.StepsLeft
	aC = 1
	cg = m.G1
	if cg == aC {
		aD = X
		aE = Y
		aF = aC
		goto i
	}
	goto ak
K:
	m.G0 = n + 16
	m.StepsLeft = b
	return 0
}
func Fn8691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, aq, ar, as, at, au, h, av, aw, ax, ay, az, aA, aB, p, d int32
	var k, f, P, Q, R, aC, aD, aE, aF, aG, aH, aI, q, aJ, aK, S int32
	var aL, r, s, l, aM, aN, v, T, aO, U, V, aP, W, b, w, aQ int32
	var X, aR, aS, Y, aT, Z, t, n, aU, aV, aa, x, aW, aX, ab, y int32
	var z, aY, aZ, a0, a1, a2, a3, A, a4, a5, a6, B, C, D, a7, a8 int32
	var a9, ba, bb, bc, bd, ac, be, u, bf, ad, bg, bh, ae, bi, bj, bk int32
	var bl, bm, bn, bo, E, bp, bq, br, af, ag, bs, e, bt, bu, F, bv int32
	var bw, bx, by, bz, i, ah, G, g, ai, bA, aj, ak, al, H, am, an int32
	var ao, bB, ap, bC, bD, bE, I, J, K, L, N, O, bF, bG, bH, bI int32
	var bJ, bK, j, bL, bM, bN int32
	o = 0
	aq = m.G1
	if aq == 2 {
		goto g
	}
	p = l0
	d = l1
	k = l2
	f = l3
	P = o
	Q = o
	R = o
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
	r = P
	s = Q
	l = R
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	w = p
n:
	aQ = m.G1
	X = 0
	if base.B2i32(aQ == X)|base.B2i32(q == X) != 0 {
		goto o
	}
p:
	aS = m.G1
	if aS == 0 {
		goto q
	}
	Y = w
r:
	aT = m.G1
	if aT != 0 {
		goto s
	}
	Z = 0
t:
	t = Y
	n = Z
u:
	aU = m.G1
	if aU == 0 {
		goto v
	}
	z = r
w:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(q == 1) != 0 {
		goto x
	}
	e = z
y:
	bt = m.G1
	if bt == 0 {
		goto z
	}
	H = t
	am = d
	an = k
	ao = n
A:
	bB = m.G1
	if H != 0 {
		goto B
	}
	ap = 1
C:
	if ap != 0 {
		goto D
	}
E:
	bE = m.G1
	if bE == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 28
	au = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	az = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = av
	d = aB
	k = aw
	f = ax
	P = ay
	Q = az
	R = aA
	goto h
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = O
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = l
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 28
	m.StepsLeft = c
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
	S = aK - 16
	m.G0 = S
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aL&31 - 2
	s = d
	l = S
	goto l
m:
	switch r {
	case 0:
		t = p
		n = s
		goto u
	case 1:
		Y = p
		goto r
	default:
	}
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aN & 31
G:
	switch T {
	case 0:
		W = 16930049
		goto d
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	case 7:
		goto N
	case 8:
		goto O
	case 9:
		goto P
	case 10:
		goto Q
	case 11:
		goto R
	case 12:
		goto S
	case 13:
		goto T
	case 14:
		goto U
	case 15:
		goto V
	default:
	case 17:
		goto W
	case 18:
		goto X
	case 19:
		goto Y
	case 20:
		goto Z
	case 21:
		goto aa
	case 22:
		goto ab
	case 26:
		goto ac
	case 28:
		goto ad
	case 29:
		goto ae
	case 30:
		goto af
	}
	b = 16837158
a:
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	w = b
	goto n
d:
	b = W
	goto a
ag:
	aP = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[93])))
	W = aP
	goto d
c:
	v = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(v) <= 5)&(int32(base.Ui32(int32(43))>>(uint(v)%32))&1) != 0 {
		goto ag
	}
	T = d&1 | 20
	goto G
S:
	if d == 0 {
		goto ah
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+16)))
	U = *(*int32)(unsafe.Add(a, uint32(aO&-2)))
	if U != 0 {
		goto ai
	}
	V = 16937949
aj:
	b = V
	goto a
ae:
	b = 16930895
	goto a
af:
	b = 16936521
	goto a
ad:
	b = 16918474
	goto a
ac:
	b = 16922946
	goto a
ab:
	b = 16928763
	goto a
aa:
	b = 16925460
	goto a
Z:
	b = 16925686
	goto a
Y:
	b = 16929653
	goto a
X:
	b = 16929284
	goto a
W:
	b = 16926050
	goto a
V:
	b = 16926758
	goto a
U:
	b = 16914471
	goto a
T:
	b = 16927518
	goto a
R:
	b = 16930603
	goto a
Q:
	b = 16925469
	goto a
P:
	b = 16917447
	goto a
O:
	b = 16927486
	goto a
N:
	b = 16914181
	goto a
M:
	b = 16922629
	goto a
L:
	b = 16927898
	goto a
K:
	b = 16917587
	goto a
J:
	b = 16930526
	goto a
I:
	b = 16918418
	goto a
H:
	b = 16917571
	goto a
ah:
	b = 16937949
	goto a
ai:
	V = U
	goto aj
o:
	m.StepsLeft = c - 1
	Fn4013(m, 16815505, l)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		I = w
		J = d
		K = k
		L = r
		N = s
		O = 0
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Z = s
	goto t
v:
	aV = base.B2i32(f == 0)
	if f == 0 {
		y = aV
		goto e
	}
	aa = f + 4
	x = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = x + 1
	aW = base.B2i32(x == 0)
	if x == 0 {
		y = aW
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ab = aX | 64
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ab)
	y = ab
e:
	z = y
	goto w
x:
	aZ = m.G1
	if aZ == 2 {
		goto ak
	}
	B = 6
	C = n
	D = 20
al:
	a7 = m.G1
	if a7 == 2 {
		goto am
	}
	ac = 0
an:
	be = m.G1
	if be == 0 {
		goto ao
	}
	u = B
ap:
	bf = m.G1
	ad = 0
	if base.B2i32(bf == ad)|base.B2i32(ac == ad) != 0 {
		goto aq
	}
	ae = u
ar:
	bi = m.G1
	if bi == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = 1
	bs = m.G1
	if bs == ag {
		I = t
		J = d
		K = k
		L = z
		N = n
		O = ag
		goto b
	}
	e = af
	goto y
ak:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = a4
	C = a5
	D = a6
	goto al
at:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(E))) = u
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 12
	af = 0
	goto f
am:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ac = bd
	goto an
ao:
	u = B<<12 | 256 | 26
	goto ap
aq:
	m.StepsLeft = c - 1
	bg = Fn4463(m, C, u, D)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto at
	}
	ae = bg
	goto ar
as:
	af = ae
	goto f
z:
	bu = m.G0
	F = bu - 16
	m.G0 = F
	bv = *(*int32)(unsafe.Add(a, _consts[8]))
	if bv == 0 {
		goto au
	}
av:
	m.G0 = F + 16
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	*(*int32)(unsafe.Add(a, uint32(e+12))) = t
	*(*int32)(unsafe.Add(a, uint32(e+8))) = f
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	by = *(*int32)(unsafe.Add(a, _consts[7]))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by+200))))
	i = bx
	ah = n
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	G = i&-1835009 | ((bz^-1)&1<<20 | k<<18)
	if i != G {
		goto ax
	}
	aj = i
	ak = G
	al = ah
ay:
	H = base.B2i32(f == 0)
	am = aj
	an = ak
	ao = al
	goto A
au:
	bw = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bw
	goto av
ax:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == i {
		goto az
	}
	ai = g
aA:
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	bA = base.B2i32(i != g)
	if i != g {
		i = g
		ah = g
		goto aw
	}
	aj = g
	ak = bA
	al = g
	goto ay
az:
	ai = G
	goto aA
B:
	ap = bB
	goto C
D:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(q == 2) != 0 {
		goto aB
	}
aC:
	goto E
aB:
	m.StepsLeft = c - 1
	Fn8692(m, e)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		I = H
		J = am
		K = an
		L = e
		N = ao
		O = 2
		goto b
	}
	goto aC
F:
	m.G0 = l + 16
	m.StepsLeft = c
	return e
}
func Fn8852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ai, aj, ak, al, am, k, an, ao, ap, aq, ar, l, g, n, T int32
	var U, as, at, au, av, aw, ax, ay, h, az, V, W, c, d, J, aA int32
	var X, Y, aB, aC, K, o, Z, L, B, C, p, aD, aa, aE, aF, N int32
	var aG, D, O, i, P, aH, aI, ab, aJ, Q, aK, aL, ac, ad, E, q int32
	var F, e, j, aM, aN, aO, ae, af, aP, aQ, aR, ag, R, aS, aT, aU int32
	var r, G, H, s, I, aV, aW, aX, ah, S, aY, f, aZ, t, u, v int32
	var w, x, y, a0, a1, a2, a3, a4, a5, z, a6, a7, a8 int32
	A = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	l = l0
	g = l1
	n = l2
	T = A
	U = A
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	h = A
g:
	az = m.G1
	if az == 0 {
		goto h
	}
	c = T
	d = U
	J = A
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	Y = J
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	B = l
	C = g
	p = n
m:
	aD = m.G1
	aa = 0
	if base.B2i32(aD == aa)|base.B2i32(h == aa) != 0 {
		goto n
	}
	N = c
o:
	aG = m.G1
	if aG == 0 {
		E = B
		q = C
		F = p
		e = N
		j = d
		goto p
	}
	D = B
	O = C
	i = p
	P = N
q:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	Q = P
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	ac = O
	ad = d
u:
	E = D
	q = ac
	F = i
	e = Q
	j = ad
p:
	aM = m.G1
	aN = m.G1
	if aN != 0 {
		goto v
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	ae = base.B2i32(aO&1 == 0)
w:
	if ae != 0 {
		goto x
	}
	af = 1
y:
	if af != 0 {
		goto z
	}
A:
	aR = m.G1
	if aR == 0 {
		goto B
	}
	R = E
C:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	aU = m.G1
	if aU == 0 {
		goto F
	}
	r = R
	G = q
	H = F
	s = e
	I = j
c:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
H:
	aX = m.G1
	if aX == 0 {
		goto I
	}
	ah = r
	S = s
J:
	aY = m.G1
	if aY == 0 {
		goto K
	}
L:
	f = S
a:
	aZ = m.G1
	if aZ == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = an
	g = ar
	n = ao
	T = ap
	U = aq
	goto e
b:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = y
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(z))) = t
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = x
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 20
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
	h = ay
	goto g
h:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	W = 0
	c = W
	d = V
	J = base.B2i32(V == W)
	goto i
j:
	if J != 0 {
		f = c
		goto a
	}
	if d&3 != 0 {
		f = c
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X&31 != 26 {
		f = c
		goto a
	}
	Y = int32(uint32(X)>>12)&31 - 1
	goto k
l:
	switch Y {
	case 0:
		D = l
		O = g
		i = n
		P = c
		goto q
	case 1:
	default:
		f = c
		goto a
	case 5:
		r = l
		G = g
		H = n
		s = c
		I = d
		goto c
	}
	aC = base.B2i32(g == 0)
	if g == 0 {
		r = aC
		G = g
		H = n
		s = c
		I = d
		goto c
	}
	K = d + 4
	o = *(*int32)(unsafe.Add(a, uint32(K)))
	if o == 0 {
		f = c
		goto a
	}
	if o&3 != 0 {
		f = c
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if Z&31 != 26 {
		f = c
		goto a
	}
	L = int32(uint32(Z)>>12)&31 - 1
	switch L {
	case 0:
	case 1, 5:
		r = K
		G = L
		H = o
		s = c
		I = d
		goto c
	default:
		f = c
		goto a
	}
	B = K
	C = L
	p = o
	goto m
n:
	m.StepsLeft = b - 1
	aE = Fn8589(m, p)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		t = B
		u = C
		v = p
		w = c
		x = d
		y = 0
		goto b
	}
	N = aE
	goto o
r:
	m.StepsLeft = b - 1
	aI = Fn8589(m, d)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aJ = m.G1
	if aJ == ab {
		t = D
		u = O
		v = i
		w = P
		x = d
		y = ab
		goto b
	}
	Q = aI
	goto s
t:
	aL = base.B2i32(i == 0)
	if i == 0 {
		ah = D
		S = Q
		goto J
	}
	ac = aL
	ad = i
	goto u
v:
	ae = q
	goto w
x:
	af = aM
	goto y
z:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(h == 2) != 0 {
		goto N
	}
O:
	goto A
N:
	m.StepsLeft = b - 1
	Fn8593(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		t = E
		u = q
		v = F
		w = e
		x = j
		y = 2
		goto b
	}
	goto O
B:
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	if e == 0 {
		f = e
		goto a
	}
	ag = e & 3
	if ag != 0 {
		f = e
		goto a
	}
	R = ag
	goto C
D:
	m.StepsLeft = b - 1
	Fn4467(m, j, e)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		t = R
		u = q
		v = F
		w = e
		x = j
		y = 3
		goto b
	}
	goto E
F:
	m.StepsLeft = b
	return e
G:
	m.StepsLeft = b - 1
	Fn4013(m, 16882622, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		t = r
		u = G
		v = H
		w = s
		x = I
		y = 4
		goto b
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(ah))) = S
	goto L
M:
	m.StepsLeft = b
	return f
}
func Fn8933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aa, ab, ac, ad, ae, af, u, ag, ah, v, w, x, y, g, z int32
	var ai, e, i, aj, j, A, B, C, k, l, c, D, n, o, f, ak int32
	var al, am, an, p, E, F, G, d, H, q, I, J, r, K, L, s int32
	var N, O, ao, P, Q, ap, aq, ar, as, at, au, av, R, aw, ax, ay int32
	var az, aA, aB, aC, S, aD, aE, T, U, t, aF, V, W, aG, aH, aI int32
	var aJ, aK, aL, aM, X, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY int32
	var Y, h int64
	Z = m.G1
	if Z == 2 {
		goto b
	}
	u = 0
c:
	ag = m.G1
	if ag == 0 {
		goto d
	}
e:
	ao = m.G1
	P = 0
	if base.B2i32(ao == P)|base.B2i32(u == P) != 0 {
		goto f
	}
g:
	aT = m.G1
	if aT == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	m.StepsLeft = b
	return 0
b:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	u = af
	goto c
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	v = 8
	w = *(*int32)(unsafe.Add(a, uint32(ah+v)))
	x = *(*int32)(unsafe.Add(a, uint32(w+v)))
	y = 16
	g = *(*int32)(unsafe.Add(a, uint32(x+y)))
	Y = *(*int64)(unsafe.Add(a, uint32(g+y)))
	z = base.I32_wrap_i64(Y)
	if z&1 == 0 {
		goto j
	}
	e = base.I32_wrap_i64(int64(uint64(Y)>>40)) & 255
k:
	i = 8
	aj = *(*int32)(unsafe.Add(a, uint32(x+i)))
	j = 4
	A = l1 + j
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	k = 2
	l = B - C<<(uint(k)%32)
	*(*int32)(unsafe.Add(a, uint32(A))) = l - j
	c = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	D = 28
	n = c - D
	o = *(*int32)(unsafe.Add(a, uint32(g+i)))
	f = o<<(uint(k)%32) + l
	ak = *(*int32)(unsafe.Add(a, uint32(g+j)))
	if uint32(f+ak<<(uint(k)%32)+D) < uint32(n) {
		goto l
	}
	goto e
j:
	ai = *(*int32)(unsafe.Add(a, uint32(z+4)))
	e = ai
	goto k
l:
	al = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	am = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	p = o - e
	if p <= 0 {
		goto a
	}
	E = p & 7
	if uint32(e-o) <= 4294967288 {
		goto m
	}
	I = 0
n:
	J = 2
	r = B + (e<<2 + I<<(uint(J)%32) - C<<(uint(J)%32))
	K = E
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 2
	L = K - 1
	if L != 0 {
		r = r + 4
		K = L
		goto o
	}
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	s = 8
	N = f + s
	*(*int32)(unsafe.Add(a, uint32(N))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(f+4))) = al
	*(*int64)(unsafe.Add(a, uint32(c-s))) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	O = 12
	*(*int32)(unsafe.Add(a, uint32(c-O))) = N
	*(*int32)(unsafe.Add(a, uint32(c-20))) = aj
	*(*int32)(unsafe.Add(a, uint32(c-24))) = f + O
	*(*int32)(unsafe.Add(a, uint32(c-16))) = am
	*(*int32)(unsafe.Add(a, uint32(l0+s))) = n
	m.StepsLeft = b
	return 10
m:
	F = 0
	G = F
	d = l + e<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 8589934594
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	*(*int64)(unsafe.Add(a, uint32(d+24))) = h
	*(*int64)(unsafe.Add(a, uint32(d+16))) = h
	H = 8
	*(*int64)(unsafe.Add(a, uint32(d+H))) = h
	q = G - H
	if F-p&2147483640 != q {
		G = q
		d = d + 32
		goto p
	}
	if E == 0 {
		goto a
	}
	I = 0 - q
	goto n
f:
	Q = 0
	ap = m.G1
	if ap == 2 {
		goto q
	}
	R = Q
r:
	aw = m.G1
	if aw == 2 {
		goto s
	}
	S = Q
t:
	aD = m.G1
	if aD == 0 {
		goto u
	}
	t = R
v:
	aF = m.G1
	V = 0
	if base.B2i32(aF == V)|base.B2i32(S == V) != 0 {
		goto w
	}
x:
	aH = m.G1
	if aH == 0 {
		goto y
	}
z:
	aS = m.G1
	if aS == 1 {
		goto i
	}
	goto g
q:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	R = av
	goto r
A:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + X
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = t
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + X
	goto z
s:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	S = aC
	goto t
u:
	aE = m.G0
	T = aE - 16
	m.G0 = T
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	t = U
	goto v
w:
	W = 1
	m.StepsLeft = b - 1
	Fn8597(m, t, W)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == W {
		goto A
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, ap, aq, ar, as, at, c, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, h, Q, b, k, l, n, o, p, q, r int32
	var s, t, u, v, w, aJ, aK, aL, aM, aN, aO, aP, x, aQ, aR, i int32
	var aS, aT, y, z, R, S, T, aU, U, V, aV, j, A, aW, W, X int32
	var aX, aY, g, B, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, C, D, E, F, G, H, I, J, K, L, N, O, P, bd int32
	var be, Y, bf, Z, bg, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, bh, bi, bj, bk, bl, bm, d, bn, bo, bp int32
	e = 0
	ap = m.G1
	if ap == 2 {
		goto c
	}
	h = l0
	Q = l1
	b = l2
	k = l3
	l = e
	n = e
	o = e
	p = e
	q = e
	r = e
	s = e
	t = e
	u = e
	v = e
	w = e
d:
	aJ = m.G1
	if aJ == 2 {
		goto e
	}
	x = e
f:
	aQ = m.G1
	if aQ == 0 {
		goto g
	}
	i = Q
h:
	aS = m.G1
	if aS == 0 {
		goto i
	}
	j = h
	A = i
j:
	aW = m.G1
	W = 0
	if base.B2i32(aW == W)|base.B2i32(x == W) != 0 {
		goto k
	}
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	g = j
	B = A
a:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	C = B
	D = b
	E = l
	F = n
	G = o
	H = p
	I = q
	J = r
	K = s
	L = t
	N = u
	O = v
	P = w
o:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(x == 1) != 0 {
		goto p
	}
	Z = g
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 60
	at = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	h = au
	Q = av
	b = aw
	k = ax
	l = aI
	n = ay
	o = az
	p = aA
	q = aB
	r = aC
	s = aD
	t = aE
	u = aF
	v = aG
	w = aH
	goto d
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ao
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ad
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 60
	m.StepsLeft = f
	return 0
e:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	x = aP
	goto f
g:
	aR = *(*int32)(unsafe.Add(a, _consts[8]))
	i = aR
	goto h
i:
	if i != 0 {
		g = h
		B = i
		goto a
	}
	aT = m.G0
	y = 16
	z = aT - y
	m.G0 = z
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = R
	S = *(*int32)(unsafe.Add(a, uint32(R+28)))
	T = *(*int32)(unsafe.Add(a, uint32(S+12)))
	aU = *(*int32)(unsafe.Add(a, uint32(S+y)))
	U = *(*int32)(unsafe.Add(a, uint32(aU+32)))
	m.G0 = z + y
	V = base.B2i32(U == T)
	if U == T {
		g = h
		B = V
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[94]))
	j = aV
	A = V
	goto j
k:
	X = 0
	m.StepsLeft = f - 1
	Fn3993(m, j, 16820765, X)
	a = m.M
	f = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		aa = j
		ab = A
		ac = b
		ad = l
		ae = n
		af = o
		ag = p
		ah = q
		ai = r
		aj = s
		ak = t
		al = u
		am = v
		an = w
		ao = X
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bb = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bc = *(*int32)(unsafe.Add(a, uint32(b+48)))
	C = a0
	D = bc
	E = bb
	F = a1
	G = a2
	H = a3
	I = a4
	J = a5
	K = a6
	L = a7
	N = a8
	O = a9
	P = ba
	goto o
p:
	m.StepsLeft = f - 1
	be = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, C, F, G, H, I, J, K, L, N, O, P, E, D)
	a = m.M
	f = m.StepsLeft
	Y = 1
	bf = m.G1
	if bf == Y {
		aa = g
		ab = C
		ac = D
		ad = E
		ae = F
		af = G
		ag = H
		ah = I
		ai = J
		aj = K
		ak = L
		al = N
		am = O
		an = P
		ao = Y
		goto b
	}
	Z = be
	goto q
r:
	m.StepsLeft = f
	return Z
}
func Fn9048(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, al, am, an, ao, ap, t, aq, ar, as, at, c, i, U, j, au int32
	var av, aw, ax, ay, az, aA, e, aB, f, aC, aD, V, W, J, u, v int32
	var aE, w, K, L, aF, X, aG, aH, Y, aI, Z, aJ, aa, ab, ac, d int32
	var x, y, z, aK, A, B, ad, aL, aM, ae, C, g, h, aN, k, aO int32
	var aP, aQ, aR, aS, aT, af, aU, aV, N, O, aW, P, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, ag, a5, a6, a7, a8, a9, ba, bb, bc, bd, ah, be int32
	var bf, bg, ai, bh, bi, aj, bj, Q, bk, bl, bm, D, bn, bo, bp, ak int32
	var R, E, S, T, bq, l, F, G, H, br, bs, bt, n, o, p, q int32
	var r, bu, bv, bw, bx, by, bz, I, bA, bB, bC int32
	_, _ = a5, bl
	s = 0
	al = m.G1
	if al == 2 {
		goto e
	}
	c = l0
	i = s
	U = s
	j = s
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	e = s
h:
	aB = m.G1
	if aB != 0 {
		goto i
	}
	f = base.B2i32(c == 0)
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	J = i
	u = f
	v = j
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	L = J
n:
	aF = m.G1
	X = 0
	if base.B2i32(aF == X)|base.B2i32(e == X) != 0 {
		goto o
	}
p:
	aH = m.G1
	if aH == 0 {
		goto q
	}
	Y = L
r:
	aI = m.G1
	if aI == 0 {
		goto s
	}
	d = c
	x = Y
	y = u
	z = v
t:
	aK = m.G1
	if aK == 0 {
		goto u
	}
	C = x
	g = y
	h = z
v:
	aN = m.G1
	if aN == 0 {
		goto w
	}
	k = C
x:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	aj = k
B:
	bj = m.G1
	if bj != 0 {
		goto C
	}
	Q = 0
D:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
F:
	D = Q
G:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	ak = D
I:
	R = d
	E = ak
	S = g
	T = h
c:
	bq = m.G1
	if bq == 0 {
		goto J
	}
	l = R
	F = E
	G = S
	H = T
b:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
L:
	bt = m.G1
	if bt == 0 {
		goto M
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
	t = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+8))
	as = *(*int32)(unsafe.Add(a, uint32(t)+12))
	at = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aq
	i = at
	U = ar
	j = as
	goto f
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = r
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(I))) = n
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = q
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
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
	e = aA
	goto h
i:
	f = U
	goto j
k:
	if f != 0 {
		l = c
		F = i
		G = f
		H = j
		goto b
	}
	if c&3 != 0 {
		l = c
		F = i
		G = f
		H = j
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD&31 != 12 {
		l = c
		F = i
		G = f
		H = j
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+16)))
	W = V & -2
	J = W
	u = W
	v = V
	goto l
m:
	w = J
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 18090968 {
		Y = w
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if K != 0 {
		w = K
		goto N
	}
	L = K
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, u, 18090968)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		n = c
		o = L
		p = u
		q = v
		r = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Z = c + 20
	if v&1 != 0 {
		goto O
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aJ
P:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	d = ac
	x = -1
	y = base.B2i32(ac == 0)
	z = ab
	goto t
O:
	aa = Z
	goto P
u:
	if y != 0 {
		R = d
		E = x
		S = y
		T = z
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	B = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if B != 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(A)))
		C = ae
		g = base.B2i32(B == ae)
		h = B
		goto v
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A+84))))
	aL = base.B2i32(ad&31 == 0)
	if ad&31 == 0 {
		R = aL
		E = x
		S = A
		T = B
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A+40)))
	m.StepsLeft = b
	return aM
w:
	if g != 0 {
		aj = C
		goto B
	}
	k = (h - C) >> 2
	goto x
y:
	aP = m.G1
	if aP == 2 {
		goto Q
	}
	N = d
	O = k
R:
	aW = m.G1
	if aW != 0 {
		goto S
	}
	P = O - 1
T:
	aX = m.G1
	aY = m.G1
	if aY == 2 {
		goto U
	}
	ag = 0
V:
	if base.B2i32(aX == 0)|base.B2i32(ag == 0) != 0 {
		goto W
	}
X:
	a7 = m.G1
	if a7 == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = 1
	bh = m.G1
	if bh == ai {
		n = d
		o = k
		p = g
		q = h
		r = ai
		goto a
	}
	goto z
Y:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = N
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = P
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 8
	goto d
Q:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 8
	aT = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(af)))
	aV = *(*int32)(unsafe.Add(a, uint32(af)+4))
	N = aU
	O = aV
	goto R
S:
	P = O
	goto T
U:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ag = a4
	goto V
W:
	m.StepsLeft = b - 1
	a5 = Fn5674(m, N, P)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto Y
	}
	goto X
A:
	D = k - 1
	goto G
C:
	Q = aj
	goto D
E:
	m.StepsLeft = b - 1
	bl = Fn5674(m, d, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		n = d
		o = Q
		p = g
		q = h
		r = 2
		goto a
	}
	goto F
H:
	m.StepsLeft = b - 1
	bo = Fn5676(m, d, D)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		n = d
		o = D
		p = g
		q = h
		r = 3
		goto a
	}
	ak = bo
	goto I
J:
	m.StepsLeft = b
	return E
K:
	m.StepsLeft = b - 1
	Fn4020(m, l, 16836960)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		n = l
		o = F
		p = G
		q = H
		r = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9119(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, at, au, av, aw, ax, s, ay, az, aA, aB, U, c, n, o, aC int32
	var aD, aE, aF, aG, aH, aI, e, aJ, t, aK, V, W, aL, X, Y, C int32
	var u, v, aM, w, D, E, aN, Z, aO, aP, aa, aQ, ab, aR, F, aS int32
	var aT, ac, G, ad, aU, aV, x, d, f, aW, H, I, aX, aY, ae, aZ int32
	var af, ag, a0, y, a1, J, a2, a3, a4, a5, a6, g, a7, a8, a9, ba int32
	var bb, bc, K, L, N, z, ah, ai, bd, be, bf, bg, bh, bi, bj, aj int32
	var bk, bl, O, ak, P, Q, bm, al, bn, bo, am, bp, bq, br, bs, bt int32
	var bu, bv, h, bw, bx, by, an, bz, R, bA, S, bB, bC, bD, ao, bE int32
	var ap, p, q, r, bF, bG, bH, aq, ar, as, bI, bJ, T, bK, bL, bM int32
	var i, j, k, l, bN, bO, bP, bQ, bR, bS, A, bT, bU, bV int32
	B = 0
	at = m.G1
	if at == 2 {
		goto d
	}
	U = l0
	c = l1
	n = B
	o = B
e:
	aC = m.G1
	if aC == 2 {
		goto f
	}
	e = B
g:
	aJ = m.G1
	if aJ != 0 {
		goto h
	}
	t = base.B2i32(c == 0)
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	C = t
	u = n
	v = o
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	E = C
m:
	aN = m.G1
	Z = 0
	if base.B2i32(aN == Z)|base.B2i32(e == Z) != 0 {
		goto n
	}
o:
	aP = m.G1
	if aP == 0 {
		goto p
	}
	aa = E
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	x = aa
	d = u
	f = v
s:
	aW = m.G1
	if aW == 0 {
		goto t
	}
	I = x
u:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	af = I
w:
	if d != 0 {
		goto x
	}
	ag = 4936
y:
	a0 = m.G1
	if a0 != 0 {
		goto z
	}
	y = ag
A:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	R = y
C:
	bA = m.G1
	if bA == 0 {
		goto D
	}
	S = R
E:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	ao = S
G:
	bE = m.G1
	if bE == 0 {
		goto H
	}
	p = ao
	q = d
	r = f
b:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	bH = m.G1
	if bH == 0 {
		goto K
	}
	aq = p
	ar = q
	as = r
L:
	bI = m.G1
	if bI == 0 {
		goto M
	}
	T = aq
N:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
P:
	bM = m.G1
	if bM == 0 {
		goto Q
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
	s = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	az = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	U = ay
	c = aB
	n = az
	o = aA
	goto e
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = l
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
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
	e = aI
	goto g
h:
	t = U
	goto i
j:
	if t != 0 {
		p = t
		q = n
		r = o
		goto b
	}
	V = c & 3
	if V != 0 {
		p = V
		q = n
		r = o
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = base.B2i32(W&31 != 12)
	if W&31 != 12 {
		p = aL
		q = n
		r = o
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = X & -2
	C = Y
	u = X
	v = Y
	goto k
l:
	w = C
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 18091472 {
		aa = w
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if D != 0 {
		w = D
		goto R
	}
	E = D
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, v, 18091472)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		i = E
		j = u
		k = v
		l = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ab = c + 20
	if u&1 == 0 {
		goto S
	}
	F = ab
T:
	aS = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aT = m.G0
	ac = 16
	G = aT - ac
	m.G0 = G
	ad = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ad
	aU = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	m.StepsLeft = b - 1
	aV = Fn8588(m, aU)
	a = m.M
	b = m.StepsLeft
	m.G0 = G + ac
	x = F
	d = aS
	f = base.B2i32(base.B2i32(aV != 0) == 0)
	goto s
S:
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	F = aR
	goto T
t:
	if f != 0 {
		S = x
		goto E
	}
	H = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if H != 0 {
		aq = H
		ar = d
		as = f
		goto L
	}
	I = H
	goto u
v:
	m.StepsLeft = b - 1
	aY = Fn9107(m, c)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aZ = m.G1
	if aZ == ae {
		i = I
		j = d
		k = f
		l = ae
		goto a
	}
	af = aY
	goto w
x:
	ag = 4935
	goto y
z:
	y = af
	goto A
B:
	J = 0
	a2 = m.G1
	if a2 == 2 {
		goto U
	}
	K = 380
	L = 10
	N = y
	z = c
	ah = J
	ai = J
V:
	bd = m.G1
	if bd == 2 {
		goto W
	}
	aj = J
X:
	bk = m.G1
	if bk == 0 {
		goto Y
	}
	P = ah
	Q = ai
Z:
	bm = m.G1
	al = 0
	if base.B2i32(bm == al)|base.B2i32(aj == al) != 0 {
		goto aa
	}
	am = z
ab:
	bp = m.G1
	if bp == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bz = m.G1
	if bz == 1 {
		i = y
		j = d
		k = f
		l = 2
		goto a
	}
	R = an
	goto C
U:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 24
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+20))
	K = a7
	L = a8
	N = a9
	z = ba
	ah = bc
	ai = bb
	goto V
ad:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = P
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 24
	an = 0
	goto c
W:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	aj = bj
	goto X
Y:
	bl = m.G0
	O = bl - 16
	m.G0 = O
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ak
	P = ak
	Q = O
	goto Z
aa:
	m.StepsLeft = b - 1
	bn = Fn4149(m, P, K, L, N, z)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto ad
	}
	am = bn
	goto ab
ac:
	m.G0 = Q + 16
	an = am
	goto c
D:
	m.StepsLeft = b
	return R
F:
	m.StepsLeft = b - 1
	bC = Fn9107(m, c)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		i = S
		j = d
		k = f
		l = 3
		goto a
	}
	ao = bC
	goto G
H:
	if d != 0 {
		goto ae
	}
	ap = 0
af:
	m.StepsLeft = b
	return ap
ae:
	ap = 6
	goto af
I:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16789107)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		i = p
		j = q
		k = r
		l = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bJ = *(*int32)(unsafe.Add(a, _consts[13]))
	T = bJ
	goto N
O:
	m.StepsLeft = b - 1
	Fn3993(m, T, 16854578, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		i = T
		j = ar
		k = as
		l = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9191(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aF, aG, aH, aI, aJ, d, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, f, ad, ae, af, ag, q, A, B, j, k, aU, aV, aW, aX, aY int32
	var aZ, a0, C, a1, a2, D, E, ah, F, n, r, o, s, a3, G, t int32
	var ai, aj, u, h, g, l, i, a4, a5, ak, H, v, I, al, am, a6 int32
	var p, w, x, a7, an, a8, a9, J, ba, K, y, L, N, bb, O, P int32
	var Q, R, S, T, U, bc, V, W, X, Y, Z, aa, ab, bd, ao, be int32
	var bf, bg, bh, bi, bj, bk, ap, bl, bm, bn, bo, bp, bq, br, aq, bs int32
	var bt, ac, bu, ar, as, bv, bw, bx, by, bz, bA, bB, bC, at, bD, bE int32
	var bF, bG, bH, au, bI, bJ, av, aw, ax, ay, az, aA, aB, aC, bK, bL int32
	var bM, bN, bO, bP, e, bQ, bR, bS int32
	var z, aD, aE int64
	_ = bv
	c = 0
	aF = m.G1
	if aF == 2 {
		goto d
	}
	f = l0
	ad = c
	ae = c
	af = c
	ag = c
	q = c
	A = c
	B = c
	j = c
	k = c
e:
	aU = m.G1
	if aU == 2 {
		goto f
	}
	C = c
g:
	a1 = m.G1
	if a1 == 0 {
		goto h
	}
	n = ad
	r = ae
	o = af
	s = ag
i:
	a3 = m.G1
	if a3 == 0 {
		goto j
	}
	u = n
	h = r
	g = q
	l = A
	i = B
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	p = u
	w = j
	x = k
m:
	a7 = m.G1
	an = 0
	if base.B2i32(a7 == an)|base.B2i32(C == an) != 0 {
		goto n
	}
	J = h
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
q:
	K = p
	y = J
	L = w
	N = x
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
t:
	O = K
	P = y
	Q = g
	R = l
	S = i
	T = L
	U = N
a:
	bc = m.G1
	if bc == 0 {
		goto u
	}
	V = O
	W = P
	X = Q
	Y = R
	Z = S
	aa = T
	ab = U
b:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(C == 1) != 0 {
		goto v
	}
w:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
	m.StepsLeft = b
	return
d:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 40
	aJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = aK
	ad = aL
	ae = aT
	af = aM
	ag = aN
	q = aO
	A = aP
	B = aQ
	j = aR
	k = aS
	goto e
c:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aC
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aB
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 40
	m.StepsLeft = b
	return
f:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	C = a0
	goto g
h:
	a2 = m.G0
	D = a2 - 32
	m.G0 = D
	z = l1
	E = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 10
	aE = base.I64_div_u_s(z, aD)
	ah = base.I32_wrap_i64(z-aE*aD) | 48
	*(*uint8)(unsafe.Add(a, uint32(E+D+19))) = uint8(ah)
	F = E - 1
	if 9 < uint64(z) {
		z = aE
		E = F
		goto y
	}
	n = base.B2i32(F == 0)
	r = ah
	o = F
	s = D
	goto i
j:
	if n != 0 {
		O = n
		P = r
		Q = q
		R = A
		S = B
		T = j
		U = k
		goto a
	}
	G = 0 - o
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(t^-1) < uint32(G) {
		V = n
		W = r
		X = q
		Y = t
		Z = G
		aa = j
		ab = k
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aj = t - o
	u = base.B2i32(uint32(ai) < uint32(aj))
	h = ai
	g = aj
	l = t
	i = G
	goto k
l:
	if u == 0 {
		goto z
	}
	ak = 1
	if uint32(h) <= uint32(ak) {
		goto A
	}
	H = h
B:
	if 2 <= uint32(g) {
		goto C
	}
	al = H
D:
	am = f + 8
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	p = al
	w = a6
	x = am
	goto m
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	K = u
	y = a5
	L = j
	N = k
	goto r
A:
	H = ak
	goto B
C:
	v = H
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v < 0 {
		V = v
		W = h
		X = g
		Y = l
		Z = i
		aa = j
		ab = k
		goto b
	}
	I = v << 1
	if uint32(I) < uint32(g) {
		v = I
		goto E
	}
	al = I
	goto D
n:
	m.StepsLeft = b - 1
	a8 = Fn4610(m, w, p, h)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		av = p
		aw = h
		ax = g
		ay = l
		az = i
		aA = w
		aB = x
		aC = 0
		goto c
	}
	J = a8
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = p
	*(*int32)(unsafe.Add(a, uint32(x))) = J
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if i == 0 {
		O = K
		P = y
		Q = g
		R = l
		S = i
		T = L
		U = N
		goto a
	}
	base.MemoryCopy(m, y+l, o+s+20, i)
	goto t
u:
	m.G0 = s + 32
	m.StepsLeft = b
	return
v:
	ao = 0
	be = m.G1
	if be == 2 {
		goto F
	}
	ap = ao
G:
	bl = m.G1
	if bl == 2 {
		goto H
	}
	aq = ao
I:
	bs = m.G1
	if bs == 0 {
		goto J
	}
	ac = ap
K:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(aq == ar) != 0 {
		goto L
	}
M:
	bx = m.G1
	if bx == 0 {
		goto N
	}
O:
	au = 1
	bI = m.G1
	if bI == au {
		av = V
		aw = W
		ax = X
		ay = Y
		az = Z
		aA = aa
		aB = ab
		aC = au
		goto c
	}
	goto w
F:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ap = bk
	goto G
P:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	at = 4
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + at
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = ac
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + at
	goto O
H:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	aq = br
	goto I
J:
	bt = *(*int32)(unsafe.Add(a, _consts[95]))
	ac = bt
	goto K
L:
	as = 1
	m.StepsLeft = b - 1
	bv = Fn9814(m, 17003065, 33, as, ac)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == as {
		goto P
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ah, ai, aj, ak, al, d, am, an, ao, ap, aq, ar, as, at, p int32
	var f, z, A, k, H, q, r, au, av, aw, ax, ay, az, aA, l, aB int32
	var s, aC, t, aD, aE, aF, I, g, J, n, o, aG, aH, B, K, L int32
	var u, aI, N, aJ, aK, O, c, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var P, aU, Q, R, aV, aW, aX, S, aY, aZ, a0, a1, a2, a3, a4, T int32
	var a5, a6, C, D, E, a7, U, a8, a9, ba, bb, bc, bd, be, V, bf int32
	var bg, bh, bi, bj, bk, bl, W, bm, bn, h, F, bo, X, bp, bq, br int32
	var bs, bt, bu, bv, bw, Y, bx, by, bz, bA, bB, bC, bD, Z, aa, ab int32
	var bE, ac, bF, bG, bH, bI, bJ, bK, bL, ad, bM, bN, bO, bP, bQ, bR int32
	var bS, ae, bT, bU, i, G, bV, af, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var ag, b4, b5, b6, b7, b8, b9, ca, v, w, x, y, cb, cc, cd, ce int32
	var cf, cg, e, ch, ci, cj int32
	_, _ = bp, bW
	j = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	p = l0
	f = l1
	z = l2
	A = l3
	k = l4
	H = j
	q = j
	r = j
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	l = j
g:
	aB = m.G1
	if aB != 0 {
		goto h
	}
	s = base.B2i32(331 <= uint32(k))
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	g = s
	J = j
	n = q
	o = r
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
m:
	aI = m.G1
	N = 0
	if base.B2i32(aI == N)|base.B2i32(l == N) != 0 {
		goto n
	}
	O = g
o:
	c = O
p:
	aL = m.G1
	if aL == 0 {
		goto q
	}
r:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	a6 = m.G1
	if a6 == 0 {
		goto u
	}
	C = c
	D = n
	E = o
v:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	Z = C
	aa = D
	ab = E
z:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(l == 3) != 0 {
		goto A
	}
B:
	ca = m.G1
	if ca == 0 {
		goto C
	}
	m.StepsLeft = b
	return
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 32
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+24))
	as = *(*int32)(unsafe.Add(a, uint32(d)+28))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = am
	f = at
	z = an
	A = ao
	k = ap
	H = aq
	q = ar
	r = as
	goto e
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = y
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = x
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 32
	m.StepsLeft = b
	return
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	l = aA
	goto g
h:
	s = H
	goto i
j:
	if s != 0 {
		C = s
		D = q
		E = r
		goto v
	}
	t = k * 12
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[96]))))
	if aD != 0 {
		Z = t
		aa = q
		ab = r
		goto z
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[97]))))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[98])))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	g = I
	J = base.B2i32(I == 0)
	n = aE
	o = aF
	goto k
l:
	if J != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+4)))
	B = *(*int32)(unsafe.Add(a, uint32(g+8)))
	K = aH - B
	L = g + B
	u = (-12 - L) & 3
	if uint32(K) < uint32(u) {
		goto b
	}
	if !(uint32(K-u) < 24) {
		*(*int32)(unsafe.Add(a, uint32(g+8))) = u + B + 24
		c = u + (L + 12)
		goto p
	}
b:
	goto m
n:
	m.StepsLeft = b - 1
	aJ = Fn9182(m, p, 24, 4)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		v = g
		w = n
		x = o
		y = 0
		goto a
	}
	O = aJ
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto r
s:
	aN = m.G1
	if aN == 2 {
		goto D
	}
	P = 0
E:
	aU = m.G1
	if aU == 0 {
		goto F
	}
G:
	aX = m.G1
	S = 0
	if base.B2i32(aX == S)|base.B2i32(P == S) != 0 {
		goto H
	}
I:
	aZ = m.G1
	if aZ == 0 {
		goto J
	}
c:
	T = 1
	a5 = m.G1
	if a5 == T {
		v = c
		w = n
		x = o
		y = T
		goto a
	}
	goto t
K:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	goto c
D:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	P = aT
	goto E
F:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q == -1 {
		goto G
	}
	R = f + 4
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	if aV == 0 {
		goto L
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = c
M:
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = c
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	goto M
H:
	m.StepsLeft = b - 1
	Fn9181(m)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto K
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b
	return
w:
	U = 0
	a8 = m.G1
	if a8 == 2 {
		goto N
	}
	V = U
O:
	bf = m.G1
	if bf == 2 {
		goto P
	}
	W = U
Q:
	bm = m.G1
	if bm == 0 {
		goto R
	}
	F = V
S:
	bo = m.G1
	X = 0
	if base.B2i32(bo == X)|base.B2i32(W == X) != 0 {
		goto T
	}
U:
	br = m.G1
	if br == 0 {
		goto V
	}
W:
	bC = m.G1
	if bC == 1 {
		v = C
		w = D
		x = E
		y = 2
		goto a
	}
	goto x
N:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	V = be
	goto O
X:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + Y
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = F
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + Y
	goto W
P:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	W = bl
	goto Q
R:
	bn = m.G0
	h = bn - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16839551
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16908959
	*(*int32)(unsafe.Add(a, uint32(h))) = 16949801
	F = h
	goto S
T:
	m.StepsLeft = b - 1
	bp = Fn9809(m, 18694048, 17011899, F)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto X
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ac = 0
	bF = m.G1
	if bF == 2 {
		goto Y
	}
	ad = ac
Z:
	bM = m.G1
	if bM == 2 {
		goto aa
	}
	ae = ac
ab:
	bT = m.G1
	if bT == 0 {
		goto ac
	}
	G = ad
ad:
	bV = m.G1
	af = 0
	if base.B2i32(bV == af)|base.B2i32(ae == af) != 0 {
		goto ae
	}
af:
	bY = m.G1
	if bY == 0 {
		goto ag
	}
ah:
	b9 = m.G1
	if b9 == 1 {
		v = Z
		w = aa
		x = ab
		y = 3
		goto a
	}
	goto B
Y:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ad = bL
	goto Z
ai:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + ag
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = G
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + ag
	goto ah
aa:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ae = bS
	goto ab
ac:
	bU = m.G0
	i = bU - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16839551
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16908959
	*(*int32)(unsafe.Add(a, uint32(i))) = 16873996
	G = i
	goto ad
ae:
	m.StepsLeft = b - 1
	bW = Fn9809(m, 18694048, 17011899, G)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto ai
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9257(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, am, an, ao, ap, aq, j, ar, as, at, au, av, p, d, f, q int32
	var A, aw, ax, ay, az, aA, aB, aC, t, aD, B, u, c, aE, C, k int32
	var g, D, aF, aG, v, E, F, r, aH, G, aI, aJ, H, aK, aL, I int32
	var l, n, aM, w, J, s, K, x, L, N, O, e, h, P, aN, Q int32
	var R, y, S, aO, T, U, V, W, X, aP, Y, Z, aa, aQ, ab, aR int32
	var aS, aT, aU, aV, aW, aX, ac, aY, aZ, a0, a1, a2, a3, a4, ad, a5 int32
	var a6, z, a7, ae, af, a8, a9, ba, bb, bc, bd, be, bf, ag, bg, bh int32
	var bi, bj, bk, ah, bl, bm, ai, aj, ak, al, bn, bo, bp, bq, br, bs int32
	var o, bt, bu, bv int32
	var bw, bx, by int64
	_ = a8
	i = 0
	am = m.G1
	if am == 2 {
		goto c
	}
	p = l0
	d = l1
	f = l2
	q = i
	A = i
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	t = i
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	u = i
	c = A
h:
	aE = m.G1
	if aE == 0 {
		goto i
	}
	k = u
	g = q
	D = i
j:
	aF = m.G1
	if aF == 0 {
		goto k
	}
l:
	aH = m.G1
	G = 0
	if base.B2i32(aH == G)|base.B2i32(t == G) != 0 {
		goto m
	}
	H = g
n:
	aK = m.G1
	if aK == 0 {
		goto o
	}
	I = c
p:
	l = H
	n = I
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	T = d
	U = n
s:
	V = T
	W = l
	X = U
t:
	aP = m.G1
	if aP == 0 {
		goto u
	}
	Y = V
	Z = W
	aa = X
v:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(t == 1) != 0 {
		goto w
	}
x:
	bm = m.G1
	if bm == 0 {
		goto y
	}
	m.StepsLeft = b
	return
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	as = *(*int32)(unsafe.Add(a, uint32(j)+4))
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	av = *(*int32)(unsafe.Add(a, uint32(j)+16))
	p = ar
	d = as
	f = at
	q = av
	A = au
	goto d
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = al
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aj
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 20
	m.StepsLeft = b
	return
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	t = aC
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	u = base.B2i32(B == 0)
	c = B
	goto h
i:
	if u != 0 {
		V = d
		W = q
		X = c
		goto t
	}
	if 1073741824 <= uint32(c) {
		Y = d
		Z = q
		aa = c
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	k = C
	g = c << 2
	D = base.B2i32(C == 0)
	goto j
k:
	if D != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k+4)))
	v = *(*int32)(unsafe.Add(a, uint32(k+8)))
	E = aG - v
	F = k + v
	r = (-12 - F) & 3
	if uint32(E) < uint32(r) {
		goto b
	}
	if !(uint32(E-r) < uint32(g)) {
		*(*int32)(unsafe.Add(a, uint32(k+8))) = r + (g + v)
		l = r + (F + 12)
		n = c
		goto q
	}
b:
	goto l
m:
	m.StepsLeft = b - 1
	aI = Fn9182(m, d, g, 4)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		ai = d
		aj = g
		ak = c
		al = 0
		goto a
	}
	H = aI
	goto n
o:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	I = aL
	goto p
r:
	w = 4
	J = *(*int32)(unsafe.Add(a, uint32(f+w)))
	s = (J - w) & -32
	K = s | w
	x = J - K
	L = x >> 2
	if x != 0 {
		goto z
	}
A:
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N != 0 {
		goto B
	}
	y = s
	S = n
C:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	*(*int32)(unsafe.Add(a, uint32(p))) = s
	*(*int32)(unsafe.Add(a, uint32(f+4))) = l
	T = y
	U = S
	goto s
z:
	base.MemoryCopy(m, l+(n-L)<<2, K, x)
	goto A
B:
	O = 2
	e = N
	h = l + (n<<(uint(O)%32) - L<<(uint(O)%32)) - 28
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 28
	aN = *(*int32)(unsafe.Add(a, uint32(e+P)))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aN
	bw = *(*int64)(unsafe.Add(a, uint32(e+20)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(e+12)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(e+4)))
	*(*int64)(unsafe.Add(a, uint32(h))) = by
	Q = h - P
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R != 0 {
		e = R
		h = Q
		goto D
	}
	y = e
	S = Q
	goto C
u:
	m.StepsLeft = b
	return
w:
	ab = 0
	aR = m.G1
	if aR == 2 {
		goto E
	}
	ac = ab
F:
	aY = m.G1
	if aY == 2 {
		goto G
	}
	ad = ab
H:
	a5 = m.G1
	if a5 == 0 {
		goto I
	}
	z = ac
J:
	a7 = m.G1
	ae = 0
	if base.B2i32(a7 == ae)|base.B2i32(ad == ae) != 0 {
		goto K
	}
L:
	ba = m.G1
	if ba == 0 {
		goto M
	}
N:
	ah = 1
	bl = m.G1
	if bl == ah {
		ai = Y
		aj = Z
		ak = aa
		al = ah
		goto a
	}
	goto x
E:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	ac = aX
	goto F
O:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + ag
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = z
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + ag
	goto N
G:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ad = a4
	goto H
I:
	a6 = *(*int32)(unsafe.Add(a, _consts[95]))
	z = a6
	goto J
K:
	af = 1
	m.StepsLeft = b - 1
	a8 = Fn9814(m, 17003065, 33, af, z)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == af {
		goto O
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9358(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, U, V, W, X, Y, r, Z, aa, ab, c, n, H, ac, ad, ae int32
	var af, ag, ah, ai, d, aj, ak, h, s, I, o, J, K, al, L, t int32
	var C, u, v, am, w, D, N, an, ao, ap, p, O, aq, P, x, E int32
	var y, z, ar, A, F, Q, as, at, i, q, au, R, av, aw, S, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, k, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, e, f, aT, aU, aV, aW, aX, aY, B, aZ int32
	var a0, a1 int32
	var a2, T, a3, j, a4, l, g int64
	_, _ = am, ar
	G = 0
	U = m.G1
	if U == 2 {
		goto b
	}
	c = l0
	n = l2
	H = G
	T = 0
c:
	ac = m.G1
	if ac == 2 {
		goto d
	}
	d = G
e:
	aj = m.G1
	if aj == 0 {
		goto f
	}
	i = n
	q = H
	j = T
g:
	au = m.G1
	R = 0
	if base.B2i32(au == R)|base.B2i32(d == R) != 0 {
		goto h
	}
i:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(d == 1) != 0 {
		goto j
	}
k:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(d == 2) != 0 {
		goto l
	}
m:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(d == 3) != 0 {
		goto n
	}
o:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(d == 4) != 0 {
		goto p
	}
q:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(d == 5) != 0 {
		goto r
	}
s:
	aG = m.G1
	if aG == 0 {
		goto t
	}
	k = i
	l = j
u:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(d == 6) != 0 {
		goto v
	}
w:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(d == 7) != 0 {
		goto x
	}
y:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(d == 8) != 0 {
		goto z
	}
A:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(d == 9) != 0 {
		goto B
	}
C:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(d == 10) != 0 {
		goto D
	}
E:
	aS = m.G1
	if aS == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
b:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(r)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = Z
	n = ab
	H = aa
	T = a2
	goto c
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = f
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = g
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	m.StepsLeft = b
	return
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	d = ai
	goto e
f:
	ak = m.G0
	h = ak - 16
	m.G0 = h
	s = h + 8
	I = l1 + 380
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	J = l1 + 452
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	L = *(*int32)(unsafe.Add(a, uint32(l1+388)))
	t = 0
	C = al - 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(uint32(C-t)>>1) + t
	v = *(*int32)(unsafe.Add(a, uint32(L+u<<2)))
	if o == v {
		goto I
	}
	am = base.B2i32(uint32(v) < uint32(o))
	if uint32(v) < uint32(o) {
		goto J
	}
	w = t
K:
	if uint32(v) < uint32(o) {
		goto L
	}
	D = u - 1
M:
	if uint32(w) <= uint32(D) {
		t = w
		C = D
		goto H
	}
	N = w - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = N + K
	an = *(*int32)(unsafe.Add(a, uint32(L+N<<2)))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o - an
N:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = *(*int32)(unsafe.Add(a, uint32(n+4)))
	p = ao + ap
	O = *(*int32)(unsafe.Add(a, uint32(J)))
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	P = *(*int32)(unsafe.Add(a, uint32(l1+388)))
	x = 0
	E = aq - 1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(uint32(E-x)>>1) + x
	z = *(*int32)(unsafe.Add(a, uint32(P+y<<2)))
	if p == z {
		goto P
	}
	ar = base.B2i32(uint32(z) < uint32(p))
	if uint32(z) < uint32(p) {
		goto Q
	}
	A = x
R:
	if uint32(z) < uint32(p) {
		goto S
	}
	F = y - 1
T:
	if uint32(A) <= uint32(F) {
		x = A
		E = F
		goto O
	}
	Q = A - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + O
	as = *(*int32)(unsafe.Add(a, uint32(P+Q<<2)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p - as
U:
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = at
	q = h
	j = a3
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = K + u
	goto N
J:
	w = u + 1
	goto K
L:
	D = C
	goto M
P:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = O + y
	goto U
Q:
	A = y + 1
	goto R
S:
	F = E
	goto T
h:
	m.StepsLeft = b - 1
	Fn9198(m, c, 40)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		e = i
		g = j
		f = 0
		goto a
	}
	goto i
j:
	m.StepsLeft = b - 1
	Fn9197(m, c, i, 0)
	a = m.M
	b = m.StepsLeft
	S = 1
	ax = m.G1
	if ax == S {
		e = i
		g = j
		f = S
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn9198(m, c, 44)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		e = i
		g = j
		f = 2
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn9191(m, c, j)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		e = i
		g = j
		f = 3
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn9198(m, c, 41)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		e = i
		g = j
		f = 4
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn9198(m, c, 45)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		e = i
		g = j
		f = 5
		goto a
	}
	goto s
t:
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(q)+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	k = aH
	l = a4
	goto u
v:
	m.StepsLeft = b - 1
	Fn9198(m, c, 40)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		e = k
		g = l
		f = 6
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn9197(m, c, k, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		e = k
		g = l
		f = 7
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn9198(m, c, 44)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		e = k
		g = l
		f = 8
		goto a
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn9191(m, c, l)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		e = k
		g = l
		f = 9
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn9198(m, c, 41)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		e = k
		g = l
		f = 10
		goto a
	}
	goto E
F:
	m.G0 = q + 16
	goto G
}
func Fn9379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var t, Z, aa, ab, ac, ad, f, ae, af, ag, ah, ai, aj, ak, j, u int32
	var c, n, J, p, k, al, am, an, ao, ap, aq, ar, v, as, at, b int32
	var au, av, aw, o, q, K, g, ax, w, x, y, z, A, B, ay, L int32
	var az, aA, C, aB, D, h, e, N, aC, r, aD, l, E, aE, O, aF int32
	var s, aG, P, F, G, H, Q, aH, aI, R, aJ, S, I, aK, T, U int32
	var V, W, X, Y, aL, aM, aN, aO, aP, aQ, i, aR, aS, aT int32
	t = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	j = l0
	u = l1
	c = l2
	n = l3
	J = t
	p = t
	k = 4
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	v = t
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	b = J
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	z = u
	A = n
	B = p
k:
	ay = m.G1
	L = 0
	if base.B2i32(ay == L)|base.B2i32(v == L) != 0 {
		goto l
	}
	C = j
m:
	aB = m.G1
	if aB == 0 {
		goto n
	}
	D = C
	h = z
	e = A
	N = B
o:
	aC = m.G1
	if aC != 0 {
		goto p
	}
	r = base.B2i32(b == 0)
q:
	aD = m.G1
	if aD == 0 {
		goto r
	}
	H = b
	Q = r
s:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(v == 1) != 0 {
		goto t
	}
	S = H
u:
	I = S
v:
	aK = m.G1
	if aK == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 28
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = ae
	u = ak
	c = af
	n = ag
	J = ai
	p = aj
	k = ah
	goto e
c:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = Y
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = X
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 28
	m.StepsLeft = d
	return 0
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	v = ar
	goto g
h:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	b = at
	goto i
j:
	if n != 0 {
		D = j
		h = u
		e = n
		N = p
		goto o
	}
	av = base.B2i32(b == 0)
	if b == 0 {
		w = av
		x = n
		y = p
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	q = aw - o
	K = o + b
	g = (k - 1) & (-12 - K)
	if uint32(q) < uint32(g) {
		w = o
		x = g
		y = q
		goto a
	}
	ax = base.B2i32(uint32(q-g) < uint32(c))
	if uint32(q-g) < uint32(c) {
		w = o
		x = g
		y = ax
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g + (o + c)
	m.StepsLeft = d
	return g + (K + 12)
a:
	z = w
	A = x
	B = y
	goto k
l:
	m.StepsLeft = d - 1
	az = Fn9182(m, j, c, k)
	a = m.M
	d = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		T = j
		U = z
		V = A
		W = b
		X = B
		Y = 0
		goto c
	}
	C = az
	goto m
n:
	m.StepsLeft = d
	return C
p:
	r = N
	goto q
r:
	if r == 0 {
		goto x
	}
	aF = base.B2i32(uint32(e) < uint32(c))
	if uint32(e) < uint32(c) {
		F = aF
		G = r
		goto b
	}
	m.StepsLeft = d
	return h
b:
	H = F
	Q = G
	goto s
y:
	s = (k - 1) & (0 - E)
	aG = *(*int32)(unsafe.Add(a, uint32(b+4)))
	P = aG - l
	if uint32(P) < uint32(s) {
		F = b
		G = l
		goto b
	}
	if uint32(P-s) < uint32(c) {
		F = b
		G = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = s + (c + l)
	I = s + E
	goto v
x:
	l = *(*int32)(unsafe.Add(a, uint32(b+8)))
	E = l + b + 12
	if E != h+e {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+4)))
	O = l - e
	if !(uint32(aE-O) < uint32(c)) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = c + O
		m.StepsLeft = d
		return h
	}
z:
	if uint32(e) < uint32(c) {
		goto y
	}
	m.StepsLeft = d
	return h
t:
	m.StepsLeft = d - 1
	aI = Fn9182(m, D, c, k)
	a = m.M
	d = m.StepsLeft
	R = 1
	aJ = m.G1
	if aJ == R {
		T = D
		U = h
		V = e
		W = H
		X = Q
		Y = R
		goto c
	}
	S = aI
	goto u
w:
	if e != 0 {
		goto A
	}
B:
	m.StepsLeft = d
	return I
A:
	base.MemoryCopy(m, I, h, e)
	goto B
}
func Fn9392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var j, v, K, L, N, O, P, k, Q, R, S, T, f, l, i, w int32
	var U, V, W, X, Y, Z, aa, x, ab, ac, b, ad, ae, af, n, y int32
	var ag, z, A, B, C, r, D, o, d, ah, ai, E, g, aj, s, F int32
	var G, p, t, u, ak, H, al, am, I, c, an, J, ao, ap, aq, ar int32
	var as, at, au, q, av, aw, ax int32
	var h, ay, az, aA, aB int64
	j = l2
	v = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	f = l0
	l = l1
	i = l3
	w = v
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	x = v
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	r = l
	D = j
	o = i
	d = w
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	t = r
	u = o
j:
	ak = m.G1
	H = 0
	if base.B2i32(ak == H)|base.B2i32(x == H) != 0 {
		goto k
	}
	I = u
l:
	c = I
b:
	an = m.G1
	if an == 0 {
		goto m
	}
n:
	m.StepsLeft = e
	return
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 16
	P = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	S = *(*int32)(unsafe.Add(a, uint32(k)+8))
	T = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = Q
	l = R
	i = S
	w = T
	goto d
o:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 16
	m.StepsLeft = e
	return
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	x = aa
	goto f
g:
	ac = m.G0
	b = ac - 48
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(j)
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(b)+33)) = h
	ae = int32(*(*uint16)(unsafe.Add(a, _consts[99])))
	*(*uint16)(unsafe.Add(a, uint32(b)+25)) = uint16(ae)
	af = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(af)
	if i != 0 {
		goto p
	}
	n = 3
q:
	y = b + 25
	if l != 0 {
		goto r
	}
	z = n
s:
	if j != 0 {
		goto t
	}
u:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(f+456))) = A
	B = f + 152
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	r = base.B2i32(C == A)
	D = B
	o = C
	d = b
	goto h
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(i)
	n = 4
	goto q
r:
	ag = 35
	*(*uint8)(unsafe.Add(a, uint32(n+y))) = uint8(ag)
	z = n + 1
	goto s
t:
	*(*uint8)(unsafe.Add(a, uint32(z+y))) = uint8(j)
	goto u
i:
	if r == 0 {
		goto v
	}
	E = f + 16
	g = *(*int32)(unsafe.Add(a, uint32(E)))
	if g == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g+4)))
	s = *(*int32)(unsafe.Add(a, uint32(g+8)))
	F = aj - s
	G = g + s
	p = (-12 - G) & 3
	if uint32(F) < uint32(p) {
		goto a
	}
	if uint32(F-p) < 36 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = p + s + 36
	c = p + (G + 12)
	goto b
v:
	ai = *(*int32)(unsafe.Add(a, uint32(o+32)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ai
	c = o
	goto b
a:
	t = E
	u = g
	goto j
k:
	m.StepsLeft = e - 1
	al = Fn9182(m, t, 36, 4)
	a = m.M
	e = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto o
	}
	I = al
	goto l
m:
	J = f + 112
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	ay = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(c))) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	m.G0 = d + 48
	goto n
}
func Fn9477(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ad, ae, af, ag, ah, d, ai, aj, ak, al, am, an, ao, ap, aq int32
	var b, h, i, I, J, K, L, N, O, ar, as, at, au, av, aw, ax int32
	var j, ay, az, P, Q, C, f, q, aA, aB, aC, aD, R, aE, aF, aG int32
	var D, k, r, s, aH, S, T, aI, aJ, aK, aL, aM, U, aN, aO, t int32
	var u, aP, aQ, aR, aS, aT, aU, aV, V, aW, aX, W, X, aY, Y, aZ int32
	var a0, a1, Z, a2, aa, a3, a4, a5, a6, a7, a8, ab, a9, ba, bb, bc int32
	var bd, l, n, o, p, be, ac, bf, bg, bh, bi, bj, bk, E, F, G int32
	var H, bl, bm, bn, v, w, x, y, z, A, B, bo, bp, bq, br, bs int32
	var bt, e, bu, bv, bw int32
	var bx int64
	g = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	b = l0
	h = l1
	i = l2
	I = g
	J = g
	K = g
	L = g
	N = g
	O = g
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	j = g
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	C = J
	f = K
	q = L
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	D = I
	k = C
	r = N
	s = O
l:
	aH = m.G1
	S = 0
	if base.B2i32(aH == S)|base.B2i32(j == S) != 0 {
		goto m
	}
n:
	bd = m.G1
	if bd == 0 {
		goto o
	}
	l = k
	n = q
	o = r
	p = s
p:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
r:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(j == 2) != 0 {
		goto s
	}
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	E = h
	F = i
	G = l
	H = n
v:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(j == 3) != 0 {
		goto w
	}
b:
	bn = m.G1
	if bn == 0 {
		goto x
	}
y:
	m.StepsLeft = c
	return
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 36
	ah = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b = ai
	h = aj
	i = ak
	I = aq
	J = al
	K = am
	L = an
	N = ao
	O = ap
	goto f
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = B
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 36
	m.StepsLeft = c
	return
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	j = ax
	goto h
i:
	az = m.G0
	P = az - 16
	m.G0 = P
	Q = *(*int32)(unsafe.Add(a, uint32(b+196)))
	C = base.B2i32(Q != 11)
	f = P
	q = Q
	goto j
k:
	if C != 0 {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b+328))))
	if aB&64 == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+316)))
	aD = *(*int32)(unsafe.Add(a, uint32(b+320)))
	R = *(*int32)(unsafe.Add(a, uint32(aC+aD<<3)))
	if R == 6 {
		goto b
	}
	if R == 33 {
		goto b
	}
c:
	aE = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aF = *(*int32)(unsafe.Add(a, uint32(b+200)))
	aG = *(*int32)(unsafe.Add(a, uint32(b+204)))
	D = aG
	k = aF
	r = aE
	s = f + 8
	goto l
m:
	T = 0
	aI = m.G1
	if aI == 2 {
		goto z
	}
	t = s
	u = q
A:
	aP = m.G1
	if aP == 2 {
		goto B
	}
	V = T
C:
	aW = m.G1
	aX = m.G1
	if aX != 0 {
		goto D
	}
	W = base.B2i32(4294967125 < uint32(u-171))
E:
	if W != 0 {
		goto F
	}
	X = 1
G:
	if X != 0 {
		goto H
	}
I:
	a1 = m.G1
	if a1 == 0 {
		goto J
	}
d:
	bc = m.G1
	if bc == 1 {
		v = h
		w = i
		x = k
		y = q
		z = r
		A = s
		B = 0
		goto a
	}
	goto n
z:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 8
	aM = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	aO = *(*int32)(unsafe.Add(a, uint32(U)+4))
	t = aN
	u = aO
	goto A
K:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = t
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = u
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	goto d
B:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	V = aV
	goto C
D:
	W = T
	goto E
F:
	X = aW
	goto G
H:
	aY = m.G1
	Y = 0
	if base.B2i32(aY == Y)|base.B2i32(V == Y) != 0 {
		goto L
	}
M:
	a0 = m.G1
	if a0 == 0 {
		goto N
	}
	goto I
L:
	m.StepsLeft = c - 1
	Fn9753(m, 16983047, 16908607, 723, 16859501)
	a = m.M
	c = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto K
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Z = u << 1
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[101]))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[102]))))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = a2 - aa
	*(*int32)(unsafe.Add(a, uint32(t))) = aa + 18107472
	goto d
o:
	bx = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = bx
	l = D - k
	n = b + 4
	o = k - r
	p = b + 276
	goto p
q:
	m.StepsLeft = c - 1
	Fn9231(m, n, p, o, l, 91, f)
	a = m.M
	c = m.StepsLeft
	ac = 1
	bf = m.G1
	if bf == ac {
		v = h
		w = i
		x = l
		y = n
		z = o
		A = p
		B = ac
		goto a
	}
	goto r
s:
	m.StepsLeft = c - 1
	Fn9371(m, b)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		v = h
		w = i
		x = l
		y = n
		z = o
		A = p
		B = 2
		goto a
	}
	goto t
u:
	bj = *(*int32)(unsafe.Add(a, uint32(b+184)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj*12)+uint32(_consts[103])))
	E = h & 4
	F = (i + 1) & 65535
	G = f + 8
	H = bk
	goto v
w:
	m.StepsLeft = c - 1
	Fn9406(m, G, b, H, E, 97, F)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		v = E
		w = F
		x = G
		y = H
		z = o
		A = p
		B = 3
		goto a
	}
	goto b
x:
	m.G0 = f + 16
	goto y
}
func Fn9659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, I, b, j, r, J, K, L, k, N, s, O, P, Q, R, l int32
	var S, T, U, V, W, X, Y, t, Z, aa, ab, ac, ad, ae, af, u int32
	var ag, v, d, n, ah, ai, w, aj, ak, al, x, y, am, an, ao, ap int32
	var aq, ar, as, z, at, au, av, aw, ax, ay, az, A, aA, aB, g, o int32
	var aC, B, aD, aE, aF, aG, aH, aI, aJ, aK, C, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, D, a0, a1, a2, a3, a4 int32
	var h, E, p, e, F, G, a5, a6, a7, a8, H, a9, ba, i, q, bb int32
	var bc, bd, be, bf, bg int32
	_ = aD
	f = 0
	I = m.G0
	b = I - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	j = f
	r = f
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if j != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	L = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = m.StepsLeft
	k = L
i:
	N = *(*int32)(unsafe.Add(a, _consts[104]))
	if N == 0 {
		goto c
	}
	s = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = s
	m.G1 = s
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if uint32(R) < uint32(P) {
		goto j
	}
	l = 0
	S = m.G1
	if S == 2 {
		goto k
	}
	t = l
l:
	Z = m.G1
	if Z == 2 {
		goto m
	}
	u = l
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
	d = t
	n = l
p:
	ah = m.G1
	if ah == 0 {
		goto q
	}
	w = n
r:
	aj = m.G1
	if aj == 0 {
		goto s
	}
t:
	al = m.G1
	x = 0
	if base.B2i32(al == x)|base.B2i32(u == x) != 0 {
		goto u
	}
v:
	aR = m.G1
	if aR == 0 {
		goto w
	}
x:
	aS = m.G1
	if aS == 0 {
		goto y
	}
d:
	aU = m.G1
	if aU == 0 {
		h = d
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.G0 = b + 16
	m.StepsLeft = c
	return k
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	m.T0[j].(func(*base.Module, int32, int32))(m, J, K)
	a = m.M
	c = m.StepsLeft
	k = r
	goto i
c:
	goto z
j:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	j = bg
	r = k
	goto g
A:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if bf == 0 {
		goto c
	}
	goto e
b:
	m.G1 = 2
	m.G2 = q
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if uint32(be) < uint32(bc) {
		goto B
	}
	goto e
a:
	if h != 0 {
		q = h
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[106]))
	if E != 0 {
		q = E
		goto b
	}
	p = b + 15
	e = *(*int32)(unsafe.Add(a, _consts[107]))
	if e == 0 {
		goto C
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = G
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = a7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[108]))))
	if a8 == G {
		goto D
	}
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[109]))) = uint8(a9)
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ba)
	i = e + 12
f:
	if i == 0 {
		goto A
	}
	q = i
	goto b
k:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	t = Y
	goto l
E:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + D
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = d
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + D
	h = 0
	goto a
m:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	u = af
	goto n
o:
	v = *(*int32)(unsafe.Add(a, _consts[105]))
	d = v
	n = base.B2i32(v == 0)
	goto p
q:
	if n != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	w = ai - 1
	goto r
s:
	switch w {
	case 0:
		goto x
	default:
	case 2:
		goto F
	}
	goto t
F:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	h = d
	goto a
u:
	y = 0
	am = m.G1
	if am == 2 {
		goto G
	}
	z = y
H:
	at = m.G1
	if at == 2 {
		goto I
	}
	A = y
J:
	aA = m.G1
	if aA == 0 {
		goto K
	}
	o = z
L:
	aC = m.G1
	B = 0
	if base.B2i32(aC == B)|base.B2i32(A == B) != 0 {
		goto M
	}
N:
	aF = m.G1
	if aF == 0 {
		goto O
	}
P:
	aQ = m.G1
	if aQ == 1 {
		goto E
	}
	goto v
G:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	z = as
	goto H
Q:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	C = 4
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + C
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = o
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + C
	goto P
I:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	A = az
	goto J
K:
	aB = m.G0
	g = aB - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16892533
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16908789
	*(*int32)(unsafe.Add(a, uint32(g))) = 16982940
	o = g
	goto L
M:
	m.StepsLeft = c - 1
	aD = Fn9809(m, 18694048, 17011899, o)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto Q
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111]))) = aT
	goto d
C:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(F)
	i = F
	goto f
D:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[108]))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(H)
	i = 0
	goto f
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, aQ, aR, aS, aT, aU, e, aV, aW, aX, aY, aZ, a0, a1, b, I int32
	var g, ac, ad, ae, J, a2, a3, a4, a5, a6, a7, a8, K, a9, ba, h int32
	var af, bb, ag, bc, v, w, n, L, bd, ah, ai, x, be, bf, bg, bh int32
	var bi, o, bj, bk, bl, bm, bn, N, O, p, aj, ak, bo, bp, bq, br int32
	var bs, bt, bu, al, bv, bw, am, i, an, P, bx, y, by, ao, bz, bA int32
	var Q, bB, bC, ap, R, bD, bE, bF, bG, bH, bI, bJ, q, bK, bL, bM int32
	var aq, bN, z, bO, ar, S, as, bP, at, d, j, A, T, bQ, au, bR int32
	var bS, r, bT, av, U, bU, aw, ax, ay, az, bV, bW, B, C, D, E int32
	var bX, F, bY, bZ, b0, b1, b2, s, b3, b4, b5, b6, b7, V, W, t int32
	var aA, aB, b8, b9, ca, cb, cc, cd, ce, aC, cf, cg, aD, k, aE, X int32
	var ch, G, ci, aF, cj, ck, Y, cl, cm, aG, Z, cn, co, cp, cq, cr int32
	var cs, ct, u, cu, cv, cw, aH, aI, cx, H, cy, aJ, cz, aa, cA, aK int32
	var ab, cB, aL, aM, aN, aO, aP, cC, cD, cE, cF, cG, cH, f, cI, cJ int32
	var cK int32
	l = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	b = l0
	I = l1
	g = l2
	ac = l
	ad = l
	ae = l
	J = l
h:
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	K = l
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	v = I
	w = ac
	n = ad
	L = ae
l:
	bd = m.G1
	ah = 0
	if base.B2i32(bd == ah)|base.B2i32(K == ah) != 0 {
		goto m
	}
	z = v
n:
	bO = m.G1
	if bO == 0 {
		goto o
	}
	S = w
	as = J
p:
	bP = m.G1
	if bP == 0 {
		goto q
	}
	at = S
r:
	d = z
	j = at
	A = L
	T = as
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
	B = d
	C = j
	D = A
	E = T
u:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(K == 1) != 0 {
		goto v
	}
	H = B
w:
	cy = m.G1
	if base.B2i32(cy == 0)&base.B2i32(H != E) != 0 {
		d = H
		j = C
		A = D
		T = E
		goto s
	}
	aJ = H
x:
	cz = m.G1
	if cz != 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	cA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cA + aa
	aK = g
z:
	ab = aK
a:
	cB = m.G1
	if cB == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = aV
	I = a1
	g = aW
	ac = aX
	ad = aY
	ae = aZ
	J = a0
	goto h
b:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aP
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aO
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 28
	m.StepsLeft = c
	return 0
i:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	K = a8
	goto j
k:
	ba = m.G0
	h = ba - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = bb - af
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ag
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v = bc
	w = ag
	n = h
	L = 2
	goto l
m:
	ai = 2
	x = 0
	be = m.G1
	if be == ai {
		goto B
	}
	N = v
	O = n
	p = ai
	aj = x
	ak = x
C:
	bo = m.G1
	if bo == 2 {
		goto D
	}
	al = x
E:
	bv = m.G1
	if bv == 0 {
		goto F
	}
	i = aj
	an = x
	P = ak
G:
	bx = m.G1
	if bx == 0 {
		goto H
	}
	y = P
I:
	by = m.G1
	ao = 0
	if base.B2i32(by == ao)|base.B2i32(al == ao) != 0 {
		goto J
	}
	Q = p
K:
	bB = m.G1
	if bB == 0 {
		goto L
	}
	ap = y
M:
	R = ap
c:
	bD = m.G1
	if bD == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bN = m.G1
	if bN == 1 {
		aL = v
		aM = w
		aN = L
		aO = J
		aP = 0
		goto b
	}
	z = aq
	goto n
B:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 20
	bi = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+16))
	N = bj
	O = bk
	p = bl
	aj = bn
	ak = bm
	goto C
O:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = i
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	aq = 0
	goto d
D:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	al = bu
	goto E
F:
	bw = m.G0
	am = bw - 16
	m.G0 = am
	i = am
	an = base.B2i32(0 <= p)
	P = -1
	goto G
H:
	if an != 0 {
		*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
		y = i + 12
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 28
	R = P
	goto c
J:
	m.StepsLeft = c - 1
	bz = Fn9715(m, N, O, p, y)
	a = m.M
	c = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto O
	}
	Q = bz
	goto K
L:
	if Q == 0 {
		bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
		ap = bC
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = Q
	R = -1
	goto c
N:
	m.G0 = i + 16
	aq = R
	goto d
o:
	ar = g + w
	S = base.B2i32(ar == z)
	as = ar
	goto p
q:
	if S != 0 {
		aJ = z
		goto x
	}
	at = n
	goto r
t:
	if d < 0 {
		goto P
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bT = base.B2i32(uint32(r) < uint32(d))
	if uint32(r) < uint32(d) {
		goto Q
	}
	av = 0
R:
	U = av + j
	bU = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(r) < uint32(d) {
		goto S
	}
	aw = 0
T:
	ax = d - aw
	*(*int32)(unsafe.Add(a, uint32(U))) = bU + ax
	if uint32(r) < uint32(d) {
		goto U
	}
	ay = 4
V:
	az = ay + j
	bV = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bV - ax
	bW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	B = bW
	C = U
	D = A - bT
	E = T - d
	goto u
P:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bR | 32
	if A == 2 {
		ab = au
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ab = g - bS
	goto a
Q:
	av = 8
	goto R
S:
	aw = r
	goto T
U:
	ay = 12
	goto V
v:
	F = 0
	bY = m.G1
	if bY == 2 {
		goto W
	}
	V = B
	W = C
	t = D
	aA = F
	aB = F
X:
	b8 = m.G1
	if b8 == 2 {
		goto Y
	}
	aC = F
Z:
	cf = m.G1
	if cf == 0 {
		goto aa
	}
	k = aA
	aE = F
	X = aB
ab:
	ch = m.G1
	if ch == 0 {
		goto ac
	}
	G = X
ad:
	ci = m.G1
	aF = 0
	if base.B2i32(ci == aF)|base.B2i32(aC == aF) != 0 {
		goto ae
	}
	Y = t
af:
	cl = m.G1
	if cl == 0 {
		goto ag
	}
	aG = G
ah:
	Z = aG
e:
	cn = m.G1
	if cn == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aI = 1
	cx = m.G1
	if cx == aI {
		aL = B
		aM = C
		aN = D
		aO = E
		aP = aI
		goto b
	}
	H = aH
	goto w
W:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 20
	b2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(s)))
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	V = b3
	W = b4
	t = b5
	aA = b7
	aB = b6
	goto X
aj:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 20
	aH = 0
	goto f
Y:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aC = ce
	goto Z
aa:
	cg = m.G0
	aD = cg - 16
	m.G0 = aD
	k = aD
	aE = base.B2i32(0 <= t)
	X = -1
	goto ab
ac:
	if aE != 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
		G = k + 12
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 28
	Z = X
	goto e
ae:
	m.StepsLeft = c - 1
	cj = Fn9715(m, V, W, t, G)
	a = m.M
	c = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto aj
	}
	Y = cj
	goto af
ag:
	if Y == 0 {
		cm = *(*int32)(unsafe.Add(a, uint32(k)+12))
		aG = cm
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = Y
	Z = -1
	goto e
ai:
	m.G0 = k + 16
	aH = Z
	goto f
y:
	aK = aJ
	goto z
A:
	m.G0 = n + 16
	m.StepsLeft = c
	return ab
}
