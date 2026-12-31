package p147

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p137"
	"math"
	"unsafe"
)

func Fn60(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, af, ag, ah, ai, aj, q, ak, al, am, an, k, c, h, P, ao int32
	var ap, aq, ar, as, at, au, l, av, f, aw, ax, Q, R, S, e, n int32
	var ay, G, T, az, U, aA, aB, aC, V, H, I, aD, r, i, aE, J int32
	var aF, aG, aH, aI, aJ, s, aK, aL, aM, aN, g, t, W, K, aO, aP int32
	var aQ, aR, aS, aT, aU, L, aV, aW, u, aX, X, aY, aZ, d, a0, N int32
	var a1, a2, Y, a3, a4, Z, a5, aa, ab, ac, a6, a7, a8, a9, ba, bb int32
	var v, bc, bd, be, O, ad, bf, j, bg, bh, bi, bj, ae, w, x, y int32
	var bk, o, z, A, bl, bm, bn, B, C, D, E, bo, bp, bq, br, bs int32
	var bt, F, bu, bv, bw int32
	p = 0
	af = m.G1
	if af == 2 {
		goto g
	}
	k = l0
	c = l1
	h = p
	P = p
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	l = p
j:
	av = m.G1
	if av != 0 {
		goto k
	}
	f = base.B2i32(k == c)
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	S = p
	e = h
	n = f
n:
	ay = m.G1
	if ay == 0 {
		goto o
	}
p:
	az = m.G1
	U = 0
	if base.B2i32(az == U)|base.B2i32(l == U) != 0 {
		goto q
	}
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
t:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	r = c
	i = n
v:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	j = r
x:
	bg = m.G1
	if base.B2i32(bg == 0)&base.B2i32(j == 2) != 0 {
		w = j
		x = e
		y = i
		goto b
	}
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	ae = j
z:
	w = ae
	x = e
	y = i
b:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	o = w
	z = x
	A = y
c:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 3) != 0 {
		goto B
	}
C:
	bn = m.G1
	if bn == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 16
	aj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	am = *(*int32)(unsafe.Add(a, uint32(q)+8))
	an = *(*int32)(unsafe.Add(a, uint32(q)+12))
	k = ak
	c = al
	h = an
	P = am
	goto h
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = E
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = C
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 16
	m.StepsLeft = b
	return 0
i:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	l = au
	goto j
k:
	f = P
	goto l
m:
	if f != 0 {
		w = c
		x = h
		y = f
		goto b
	}
	if c == 0 {
		o = c
		z = h
		A = f
		goto c
	}
	if c&3 != 0 {
		o = c
		z = h
		A = f
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax&31 != 12 {
		o = c
		z = h
		A = f
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = Q & -2
	S = R
	e = Q
	n = R
	goto n
o:
	G = S
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 25404860 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if T != 0 {
		G = T
		goto E
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn5139(m, n, 25404860)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		B = c
		C = e
		D = n
		E = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	V = c + 20
	if e&1 == 0 {
		goto F
	}
	I = V
G:
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	r = I + 4
	i = aD
	goto v
F:
	H = *(*int32)(unsafe.Add(a, uint32(V)))
	if H == 0 {
		w = H
		x = e
		y = n
		goto b
	}
	I = H
	goto G
w:
	J = 0
	aF = m.G1
	if aF == 2 {
		goto H
	}
	g = i
	t = r
	W = J
	K = J
I:
	aO = m.G1
	if aO == 2 {
		goto J
	}
	L = J
K:
	aV = m.G1
	if aV == 0 {
		goto L
	}
	u = W
M:
	aX = m.G1
	X = 0
	if base.B2i32(aX == X)|base.B2i32(L == X) != 0 {
		goto N
	}
	d = u
O:
	a0 = m.G1
	if a0 != 0 {
		goto P
	}
	N = base.B2i32(g <= 0)
Q:
	a1 = m.G1
	if a1 == 0 {
		goto R
	}
S:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(L == 1) != 0 {
		goto T
	}
U:
	a4 = m.G1
	if a4 == 0 {
		goto V
	}
d:
	a5 = m.G1
	if a5 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = 1
	bf = m.G1
	if bf == ad {
		B = r
		C = e
		D = i
		E = ad
		goto a
	}
	j = O
	goto x
H:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 16
	aJ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	aL = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = aK
	t = aN
	W = aL
	K = aM
	goto I
f:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ac
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ab
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 16
	O = 0
	goto e
J:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	L = aU
	goto K
L:
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	u = aW
	goto M
N:
	m.StepsLeft = b - 1
	aY = Fn4026(m, u, g)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		aa = u
		ab = K
		ac = 0
		goto f
	}
	d = aY
	goto O
P:
	N = K
	goto Q
R:
	if N != 0 {
		goto d
	}
	if t == 0 {
		goto d
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn4030(m, d, 0, g, t, d)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a3 = m.G1
	if a3 == Y {
		aa = d
		ab = N
		ac = Y
		goto f
	}
	goto U
V:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z&-4161537 | g<<15
	O = d
	goto e
W:
	O = d
	goto e
y:
	m.StepsLeft = b - 1
	bi = Fn57(m, k, j)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		B = j
		C = e
		D = i
		E = 2
		goto a
	}
	ae = bi
	goto z
A:
	m.StepsLeft = b
	return k
B:
	m.StepsLeft = b - 1
	Fn5140(m, o, 25281968)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		B = o
		C = z
		D = A
		E = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aG, aH, aI, aJ, aK, h, aL, aM, aN, aO, aP, aQ, g, p, e int32
	var J, ab, K, aR, i, aS, aT, aU, aV, aW, aX, aY, l, aZ, ac, q int32
	var a0, a1, a2, a3, a4, r, a5, a6, a7, a8, c, ad, L, n, a9, ba int32
	var bb, bc, bd, be, bf, s, bg, t, bh, bi, ae, u, v, bj, af, bk int32
	var bl, f, bm, w, bn, bo, ag, x, y, bp, bq, ah, br, ai, bs, bt int32
	var aj, ak, al, am, an, bu, ao, ap, aq, ar, bv, bw, N, bx, by, bz int32
	var O, P, Q, R, S, bA, bB, bC, bD, bE, bF, z, bG, bH, bI, as int32
	var bJ, d, bK, at, bL, bM, j, bN, au, bO, bP, av, bQ, aw, A, bR int32
	var ax, bS, bT, bU, bV, bW, bX, B, bY, bZ, b0, b1, T, U, V, W int32
	var b2, b3, b4, b5, b6, b7, b8, X, b9, ay, Y, ca, az, cb, cc, Z int32
	var cd, aA, ce, cf, aB, aC, cg, ch, ci, cj, ck, cl, C, cm, cn, co int32
	var cp, cq, aD, cr, aE, cs, aa, aF, ct, cu, cv, cw, cx, D, E, F int32
	var G, H, I, cy, cz, cA, cB, cC, cD, k, cE, cF, cG int32
	o = 0
	aG = m.G1
	if aG == 2 {
		goto h
	}
	g = l0
	p = l1
	e = l2
	J = o
	ab = o
	K = o
i:
	aR = m.G1
	if aR != 0 {
		goto j
	}
	i = int32(uint32(e) >> 1)
k:
	aS = m.G1
	if aS == 2 {
		goto l
	}
	l = o
m:
	aZ = m.G1
	ac = 0
	if base.B2i32(aZ == ac)|base.B2i32(l == ac) != 0 {
		goto n
	}
	d = J
o:
	bK = m.G1
	if bK == 0 {
		goto p
	}
	j = K
q:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	bP = m.G1
	if bP == 0 {
		goto t
	}
	A = i
u:
	bR = m.G1
	if A != 0 {
		goto v
	}
	ax = 1
w:
	if ax != 0 {
		goto x
	}
y:
	cq = m.G1
	if cq == 0 {
		goto z
	}
	aa = g
	aF = e
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
C:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
a:
	cx = m.G1
	if cx == 0 {
		goto E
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
	h = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = aL
	p = aQ
	e = aM
	J = aN
	ab = aO
	K = aP
	goto i
b:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = I
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = H
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 24
	m.StepsLeft = b
	return 0
j:
	i = ab
	goto k
l:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	l = aY
	goto m
n:
	q = 0
	a0 = m.G1
	if a0 == 2 {
		goto F
	}
	c = i
	ad = q
	L = q
	n = q
G:
	a9 = m.G1
	if a9 == 2 {
		goto H
	}
	s = q
I:
	bg = m.G1
	if bg != 0 {
		goto J
	}
	t = base.B2i32(c < 0)
K:
	bh = m.G1
	if bh == 0 {
		goto L
	}
	u = t
	v = L
M:
	bj = m.G1
	af = 0
	if base.B2i32(bj == af)|base.B2i32(s == af) != 0 {
		goto N
	}
	f = u
O:
	bm = m.G1
	if bm == 0 {
		goto P
	}
	w = v
Q:
	bn = m.G1
	if bn == 0 {
		goto R
	}
	x = w
	y = n
S:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(s == 1) != 0 {
		goto T
	}
	ai = c
U:
	bs = m.G1
	if bs == 0 {
		goto V
	}
	ak = ai
W:
	al = ak
	am = x
	an = y
X:
	bu = m.G1
	if bu == 0 {
		goto Y
	}
	ao = al
	ap = f
	aq = am
	ar = an
Z:
	bv = m.G1
	if bv == 0 {
		goto aa
	}
	N = ao
ab:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(s == 2) != 0 {
		goto ac
	}
ad:
	bz = m.G1
	if bz == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bJ = m.G1
	if bJ == 1 {
		D = g
		E = e
		F = J
		G = i
		H = K
		I = 0
		goto b
	}
	d = as
	goto o
F:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 16
	a4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = a5
	ad = a8
	L = a6
	n = a7
	goto G
c:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = S
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(z))) = O
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = R
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 16
	as = 0
	goto d
H:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	s = bf
	goto I
J:
	t = ad
	goto K
L:
	if t != 0 {
		ao = c
		ap = t
		aq = L
		ar = n
		goto Z
	}
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	if 4 < uint32(c) {
		goto e
	}
	if uint32(c) <= 2 {
		goto e
	}
	ae = c<<3 + 20
af:
	u = bi
	v = ae
	goto M
e:
	ae = 40
	goto af
N:
	m.StepsLeft = b - 1
	bk = Fn5665(m, u, 8, v)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		O = c
		P = u
		Q = v
		R = n
		S = 0
		goto c
	}
	f = bk
	goto O
P:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 2
	w = base.B2i32(uint32(c) < 5)
	goto Q
R:
	if w != 0 {
		al = c
		am = w
		an = n
		goto X
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if bo&16777216 != 0 {
		goto ag
	}
	ag = 27761712
ah:
	x = f + 16
	y = ag
	goto S
ag:
	ag = 27761600
	goto ah
T:
	m.StepsLeft = b - 1
	bq = Fn9448(m, x, y, c)
	a = m.M
	b = m.StepsLeft
	ah = 1
	br = m.G1
	if br == ah {
		O = c
		P = f
		Q = x
		R = y
		S = ah
		goto c
	}
	ai = bq
	goto U
V:
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = bt | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	ak = aj
	goto W
Y:
	as = f
	goto d
aa:
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	N = bw
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5099(m, N, 25357497, 0)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		O = N
		P = ap
		Q = aq
		R = ar
		S = 2
		goto c
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	at = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(at)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(at)+12))
	j = (bL-e)<<2 + bM
	goto q
r:
	m.StepsLeft = b - 1
	Fn6095(m, e, j, d)
	a = m.M
	b = m.StepsLeft
	au = 1
	bO = m.G1
	if bO == au {
		D = g
		E = e
		F = d
		G = i
		H = j
		I = au
		goto b
	}
	goto s
t:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av&32768 == 0 {
		goto ai
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aw = bQ
aj:
	A = base.B2i32(uint32(i) <= uint32(aw))
	goto u
ai:
	aw = int32(uint32(av)>>16) & 15
	goto aj
v:
	ax = bR
	goto w
x:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(l == 2) != 0 {
		goto ak
	}
al:
	goto y
ak:
	bT = m.G1
	if bT == 2 {
		goto am
	}
	T = g
	U = p
	V = e
	W = j
an:
	b2 = m.G1
	if b2 == 2 {
		goto ao
	}
	X = 0
ap:
	b9 = m.G1
	if b9 == 0 {
		goto aq
	}
	Y = U
ar:
	ca = m.G1
	az = 0
	if base.B2i32(ca == az)|base.B2i32(X == az) != 0 {
		goto as
	}
	Z = Y
at:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(X == 1) != 0 {
		goto au
	}
av:
	cf = m.G1
	if cf == 0 {
		goto aw
	}
f:
	cp = m.G1
	if cp == 1 {
		D = g
		E = e
		F = d
		G = A
		H = j
		I = 2
		goto b
	}
	goto al
am:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	T = bY
	U = bZ
	V = b0
	W = b1
	goto an
g:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aC
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(C))) = T
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = W
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 16
	goto f
ao:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	X = b8
	goto ap
aq:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(U)+17)))
	if ay != 0 {
		goto f
	}
	Y = ay
	goto ar
as:
	m.StepsLeft = b - 1
	cb = Fn160(m, V, W)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		aB = Y
		aC = 0
		goto g
	}
	Z = cb
	goto at
au:
	m.StepsLeft = b - 1
	Fn161(m, T, Z)
	a = m.M
	b = m.StepsLeft
	aA = 1
	ce = m.G1
	if ce == aA {
		aB = Z
		aC = aA
		goto g
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aE = cr - e
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aE
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(p)+23)))
	aa = base.B2i32(cs != 1)
	aF = aE
	goto A
B:
	if aa != 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cu&8 != 0 {
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn10641(m, d)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		D = aa
		E = aF
		F = d
		G = A
		H = j
		I = 3
		goto b
	}
	goto a
E:
	m.StepsLeft = b
	return d
}
func Fn254(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Z, aa, ab, ac, ad, f, ae, af, ag, ah, ai, aj, c, g, o int32
	var x, y, p, ak, al, am, an, ao, ap, aq, q, ar, as, r, at, h int32
	var l, au, z, av, A, B, aw, ax, ay, az, aA, C, aB, aC, d, D int32
	var aD, aE, aF, aG, aH, aI, aJ, E, aK, aL, s, aM, aN, t, aO, F int32
	var G, aP, aQ, H, I, aR, aS, aT, aU, aV, aW, aX, J, aY, aZ, a0 int32
	var K, a1, u, a2, k, a3, L, a4, a5, N, O, e, v, w, a6, a7 int32
	var a8, P, n, Q, R, a9, S, ba, bb, bc, T, U, bd, be, bf, bg int32
	var V, W, X, Y, bh, bi, bj, bk, bl, bm, i, bn, bo, bp int32
	j = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	c = l0
	g = l1
	o = j
	x = j
	y = j
	p = j
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	q = j
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	h = x
	l = y
i:
	au = m.G1
	if l != 0 {
		goto j
	}
	z = 1
k:
	if z != 0 {
		goto l
	}
	k = g
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	e = k
	v = o
	w = l
o:
	a6 = m.G1
	a7 = m.G1
	if a7 != 0 {
		goto p
	}
	if v != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = P
	Q = base.B2i32(uint32(e) <= uint32(a8-P))
q:
	if Q != 0 {
		goto r
	}
	R = 1
s:
	if R != 0 {
		goto t
	}
	U = n
u:
	bd = m.G1
	if bd == 0 {
		goto v
	}
a:
	bg = m.G1
	if bg == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
d:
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
	c = ae
	g = aj
	o = af
	x = ag
	y = ah
	p = ai
	goto e
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = Y
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = p
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 24
	m.StepsLeft = b
	return
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	q = aq
	goto g
h:
	as = m.G0
	r = as - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = g
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = r
	l = base.B2i32(at == 0)
	goto i
j:
	z = au
	goto k
l:
	av = m.G1
	A = 0
	if base.B2i32(av == A)|base.B2i32(q == A) != 0 {
		goto y
	}
	u = g
z:
	a2 = m.G1
	if a2 == 0 {
		goto A
	}
B:
	k = u
	goto m
y:
	B = 0
	aw = m.G1
	if aw == 2 {
		goto C
	}
	d = g
	D = B
D:
	aD = m.G1
	if aD == 2 {
		goto E
	}
	E = B
F:
	aK = m.G1
	if aK == 0 {
		goto G
	}
	s = D
H:
	aM = m.G1
	if aM == 0 {
		goto I
	}
	t = s
J:
	aO = m.G1
	F = 0
	if base.B2i32(aO == F)|base.B2i32(E == F) != 0 {
		goto K
	}
	H = d
L:
	I = H
M:
	aR = m.G1
	if aR == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a1 = m.G1
	if a1 == 1 {
		V = g
		W = o
		X = l
		Y = 0
		goto b
	}
	u = K
	goto z
C:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 8
	aA = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	aC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d = aB
	D = aC
	goto D
O:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = t
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 8
	K = 0
	goto c
E:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	E = aJ
	goto F
G:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	s = base.B2i32(aL&18432 == 2048)
	goto H
I:
	if s != 0 {
		I = d
		goto M
	}
	m.StepsLeft = b - 1
	aN = Fn7656(m, d)
	a = m.M
	b = m.StepsLeft
	t = aN
	goto J
K:
	G = 1
	m.StepsLeft = b - 1
	aP = Fn9561(m, t, d, G)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == G {
		goto O
	}
	H = aP
	goto L
N:
	K = I
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	goto B
n:
	L = k + 16
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if a4&32 != 0 {
		goto P
	}
	N = L
Q:
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e = O
	v = base.B2i32(O == 0)
	w = N
	goto o
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(L)))
	N = a5
	goto Q
p:
	n = v
	Q = p
	goto q
r:
	R = a6
	goto s
t:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(q == 1) != 0 {
		goto R
	}
S:
	bb = m.G1
	if bb != 0 {
		goto T
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = bc
U:
	U = T
	goto u
R:
	m.StepsLeft = b - 1
	Fn237(m, c, e)
	a = m.M
	b = m.StepsLeft
	S = 1
	ba = m.G1
	if ba == S {
		V = e
		W = n
		X = w
		Y = S
		goto b
	}
	goto S
T:
	T = n
	goto U
v:
	if e != 0 {
		goto V
	}
W:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bf + e
	goto a
V:
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, be+U, w, e)
	goto W
w:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	m.G0 = h + 16
	goto x
}
func Fn484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aB, aC, aD, aE, aF, h, aG, aH, aI, aJ, aK, c, q, H, ak int32
	var al, aL, aM, aN, aO, aP, aQ, aR, i, aS, aT, am, r, e, aU, aV int32
	var I, J, K, s, f, t, aW, u, aX, an, aY, aZ, L, a0, ao, N int32
	var a1, O, P, a2, j, a3, a4, a5, a6, a7, k, a8, a9, ba, bb, bc int32
	var l, g, ap, aq, Q, bd, be, bf, bg, bh, bi, bj, v, bk, bl, ar int32
	var bm, bn, R, d, bo, w, bp, as, bq, br, x, bs, bt, y, bu, bv int32
	var at, bw, S, bx, by, bz, T, U, V, bA, au, bB, bC, bD, W, X int32
	var Y, Z, aa, bE, bF, bG, bH, bI, bJ, n, bK, bL, bM, av, bN, z int32
	var o, bO, bP, bQ, ab, bR, A, ac, ad, bS, aw, bT, bU, bV, bW, bX int32
	var ae, bY, bZ, b0, B, af, ag, b1, b2, b3, b4, b5, b6, b7, ah, b8 int32
	var ax, b9, ca, ai, cb, ay, cc, cd, az, aA, ce, cf, cg, ch, ci, cj int32
	var aj, ck, cl, cm, cn, co, C, D, E, F, cp, cq, cr, cs, ct, cu int32
	var p, cv, cw, cx int32
	_ = bB
	G = 0
	aB = m.G1
	if aB == 2 {
		goto h
	}
	c = l0
	q = l1
	H = l2
	ak = G
	al = G
i:
	aL = m.G1
	if aL == 2 {
		goto j
	}
	i = G
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	r = ak
	e = al
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	s = c
	f = q
	t = r
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	u = s
q:
	aX = m.G1
	an = 0
	if base.B2i32(aX == an)|base.B2i32(i == an) != 0 {
		goto r
	}
	L = u
s:
	a0 = m.G1
	if a0 == 0 {
		goto t
	}
	O = L
	P = t
u:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
w:
	z = O
	o = P
c:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	ab = z
y:
	bR = m.G1
	if bR == 0 {
		goto z
	}
	A = ab
	ac = f
	ad = o
d:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
B:
	co = m.G1
	if co == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 20
	aF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aG
	q = aK
	H = aH
	ak = aI
	al = aJ
	goto i
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = F
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = e
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 20
	m.StepsLeft = b
	return 0
j:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	i = aR
	goto k
l:
	aT = m.G0
	am = aT - 16
	m.G0 = am
	r = base.B2i32(c < 0)
	e = am
	goto m
n:
	if r != 0 {
		A = c
		ac = q
		ad = r
		goto d
	}
	if c == 0 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	I = base.B2i32(c == 1)
	J = aV
E:
	if I == 0 {
		A = c
		ac = J
		ad = I
		goto d
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	s = base.B2i32(c <= K)
	f = J
	t = K
	goto o
D:
	I = 1
	J = 2
	goto E
p:
	if s != 0 {
		z = s
		o = t
		goto c
	}
	u = e + 12
	goto q
r:
	m.StepsLeft = b - 1
	aY = Fn534(m, f, u)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		C = u
		D = f
		E = t
		F = 0
		goto a
	}
	L = aY
	goto s
t:
	ao = 0
	N = base.B2i32(L == ao)
	if N != ao {
		O = N
		P = 0
		goto u
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = N
	o = a1
	goto c
v:
	j = 0
	a3 = m.G1
	if a3 == 2 {
		goto F
	}
	l = 25289717
	g = j
	ap = j
	aq = j
	Q = j
G:
	bd = m.G1
	if bd == 2 {
		goto H
	}
	v = j
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	R = ap
	d = aq
K:
	bo = m.G1
	if bo == 0 {
		goto L
	}
	w = R
M:
	bp = m.G1
	as = 0
	if base.B2i32(bp == as)|base.B2i32(v == as) != 0 {
		goto N
	}
	x = w
O:
	bs = m.G1
	if bs == 0 {
		goto P
	}
	y = Q
Q:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(v == 1) != 0 {
		goto R
	}
	S = g
S:
	bx = m.G1
	if bx == 0 {
		goto T
	}
	T = l
	U = S
	V = x
U:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(v == 2) != 0 {
		goto V
	}
e:
	bD = m.G1
	if bD == 0 {
		goto W
	}
f:
	av = 1
	bN = m.G1
	if bN == av {
		C = O
		D = f
		E = P
		F = av
		goto a
	}
	goto w
F:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = a8
	g = bc
	ap = a9
	aq = ba
	Q = bb
	goto G
b:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aa
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Z
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	goto f
H:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	v = bj
	goto I
J:
	bl = m.G0
	ar = bl - 16
	m.G0 = ar
	m.StepsLeft = b - 1
	bm = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	R = base.B2i32(bn&-3 == 0)
	d = ar
	goto K
L:
	if R != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	w = d + 8
	goto M
N:
	m.StepsLeft = b - 1
	bq = Fn11179(m, w)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		W = l
		X = g
		Y = w
		Z = Q
		aa = 0
		goto b
	}
	x = bq
	goto O
P:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = bt
	goto Q
R:
	m.StepsLeft = b - 1
	bv = Fn5107(m, 0, x, y, l, g)
	a = m.M
	b = m.StepsLeft
	at = 1
	bw = m.G1
	if bw == at {
		W = l
		X = g
		Y = x
		Z = y
		aa = at
		goto b
	}
	S = bv
	goto S
T:
	by = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	bz = *(*int32)(unsafe.Add(a, _consts[4]))
	T = by
	U = bz
	V = d + 12
	goto U
V:
	au = 1
	m.StepsLeft = b - 1
	bB = Fn11034(m, T, U, au, V)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == au {
		W = T
		X = U
		Y = V
		Z = y
		aa = 2
		goto b
	}
	goto e
W:
	m.G0 = d + 16
	goto f
x:
	m.StepsLeft = b - 1
	bP = Fn532(m, H, o)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		C = z
		D = f
		E = o
		F = 2
		goto a
	}
	ab = bP
	goto y
z:
	m.G0 = e + 16
	m.StepsLeft = b
	return ab
A:
	aw = 0
	bT = m.G1
	if bT == 2 {
		goto X
	}
	B = A
	af = aw
	ag = 1
Y:
	b1 = m.G1
	if b1 == 2 {
		goto Z
	}
	ah = aw
aa:
	b8 = m.G1
	ax = 0
	if base.B2i32(b8 == ax)|base.B2i32(ah == ax) != 0 {
		goto ab
	}
	ai = B
ac:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(ah == 1) != 0 {
		goto ad
	}
ae:
	cd = m.G1
	if cd == 0 {
		goto af
	}
ag:
	cn = m.G1
	if cn == 1 {
		C = A
		D = ac
		E = ad
		F = 3
		goto a
	}
	goto B
X:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 12
	bX = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(ae)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	B = bY
	af = bZ
	ag = b0
	goto Y
g:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aA
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = az
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ag
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 12
	goto ag
Z:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ah = b7
	goto aa
ab:
	m.StepsLeft = b - 1
	b9 = Fn10881(m, B, af, ag)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		az = B
		aA = 0
		goto g
	}
	ai = b9
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5273(m, ai)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cc = m.G1
	if cc == ay {
		az = ai
		aA = ay
		goto g
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn691(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, ao, ap, aq, ar, as, D, at, au, av, U, E, F, aw, ax, ay int32
	var az, aA, aB, aC, f, aD, aE, n, g, o, aF, V, p, aG, aH, aI int32
	var aJ, aK, G, aL, aM, aN, h, W, X, aO, aP, aQ, aR, aS, aT, aU int32
	var i, aV, aW, Y, Z, d, aa, j, aX, aY, aZ, ab, a0, a1, H, a2 int32
	var q, a3, k, a4, a5, ac, a6, r, a7, ad, a8, s, a9, ba, bb, I int32
	var bc, J, bd, be, bf, t, u, v, bg, bh, bi, bj, bk, bl, K, bm int32
	var bn, bo, ae, bp, L, bq, l, e, af, br, bs, w, N, O, bt, ag int32
	var bu, bv, ah, P, ai, bw, aj, c, x, ak, bx, y, by, Q, bz, bA int32
	var al, bB, R, bC, bD, bE, am, bF, z, A, B, C, bG, bH, bI, bJ int32
	var bK, bL, S, bM, bN, bO int32
	var an int64
	T = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	U = l0
	E = l1
	F = T
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	f = T
h:
	aD = m.G1
	if aD == 0 {
		goto i
	}
	g = U
	o = E
j:
	aF = m.G1
	V = 0
	if base.B2i32(aF == V)|base.B2i32(f == V) != 0 {
		goto k
	}
	L = o
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	w = g
	N = L
	O = F
n:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 1) != 0 {
		goto o
	}
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	ah = w
	P = N
	ai = O
r:
	bw = m.G1
	if bw != 0 {
		goto s
	}
	aj = P + 1
t:
	c = ah
	x = aj
	ak = ai
u:
	bx = m.G1
	if bx != 0 {
		goto v
	}
	y = c + 12
w:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
y:
	bA = m.G1
	if bA == 0 {
		goto z
	}
	R = x
A:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	am = R
C:
	bF = m.G1
	if bF == 0 {
		goto D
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
	D = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	au = *(*int32)(unsafe.Add(a, uint32(D)+8))
	av = *(*int32)(unsafe.Add(a, uint32(D)+4))
	U = at
	E = av
	F = au
	goto f
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = C
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(S))) = z
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = B
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 12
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
	f = aC
	goto h
i:
	aE = m.G0
	n = aE - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = E
	g = n
	o = n + 28
	goto j
k:
	p = 0
	aG = m.G1
	if aG == 2 {
		goto E
	}
	h = o
	W = p
	X = p
F:
	aO = m.G1
	if aO == 2 {
		goto G
	}
	i = p
H:
	aV = m.G1
	if aV == 0 {
		goto I
	}
	d = W
	aa = p
	j = X
J:
	aX = m.G1
	if aX == 0 {
		goto K
	}
L:
	aZ = m.G1
	ab = 0
	if base.B2i32(aZ == ab)|base.B2i32(i == ab) != 0 {
		goto M
	}
	H = d
N:
	a2 = m.G1
	if a2 == 0 {
		goto O
	}
P:
	q = H
Q:
	a3 = m.G1
	if a3 != 0 {
		goto R
	}
	k = j + 12
S:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(i == 1) != 0 {
		goto T
	}
	r = q
U:
	a7 = m.G1
	if a7 == 0 {
		goto V
	}
	s = r
W:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(i == 2) != 0 {
		goto X
	}
Y:
	bb = m.G1
	if bb == 0 {
		goto Z
	}
	I = s
aa:
	bc = m.G1
	if bc == 0 {
		goto ab
	}
	J = I
ac:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 3) != 0 {
		goto ad
	}
ae:
	bf = m.G1
	if bf == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bp = m.G1
	if bp == 1 {
		z = g
		A = o
		B = F
		C = 0
		goto a
	}
	L = ae
	goto l
E:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 12
	aK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	aM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(G)+8))
	h = aL
	W = aM
	X = aN
	goto F
b:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = v
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(K))) = t
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = j
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
	ae = 0
	goto c
G:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	i = aU
	goto H
I:
	aW = m.G0
	Y = aW - 16
	m.G0 = Y
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	d = Z
	aa = base.B2i32(Z == 0)
	j = Y
	goto J
K:
	if aa != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if aY&31 == 5 {
		q = d
		goto Q
	}
d:
	goto L
M:
	m.StepsLeft = b - 1
	a0 = Fn7699(m, d, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		t = h
		u = d
		v = 0
		goto b
	}
	H = a0
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	goto P
R:
	k = h
	goto S
T:
	m.StepsLeft = b - 1
	a5 = Fn9659(m, q, k)
	a = m.M
	b = m.StepsLeft
	ac = 1
	a6 = m.G1
	if a6 == ac {
		t = k
		u = q
		v = ac
		goto b
	}
	r = a5
	goto U
V:
	if r != 0 {
		I = r
		goto aa
	}
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if a8 != 0 {
		J = ad
		goto ac
	}
	s = ad
	goto W
X:
	m.StepsLeft = b - 1
	Fn5099(m, s, 25258388, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		t = k
		u = s
		v = 2
		goto b
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.G0 = j + 16
	ae = I
	goto c
ad:
	m.StepsLeft = b - 1
	Fn5099(m, J, 25221314, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		t = k
		u = J
		v = 3
		goto b
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = L
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if e == 0 {
		c = g
		x = l
		ak = e
		goto u
	}
	if e == 58 {
		ah = g
		P = l
		ai = e
		goto r
	}
	af = l + 1
	br = base.B2i32(245 < uint32((e-58)&255))
	if 245 < uint32((e-58)&255) {
		l = af
		goto ag
	}
	bs = *(*int32)(unsafe.Add(a, _consts[5]))
	w = bs
	N = af
	O = br
	goto n
o:
	m.StepsLeft = b - 1
	Fn5099(m, w, 25250827, 0)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bu = m.G1
	if bu == ag {
		z = w
		A = N
		B = O
		C = ag
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aj = P
	goto t
v:
	y = ak
	goto w
x:
	Q = 1
	m.StepsLeft = b - 1
	Fn750(m, y, x, Q, Q)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == Q {
		z = c
		A = x
		B = y
		C = 2
		goto a
	}
	goto y
z:
	an = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = an
	al = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	bB = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(c))) = an
	R = bB
	goto A
B:
	m.StepsLeft = b - 1
	bD = Fn751(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		z = c
		A = R
		B = y
		C = 3
		goto a
	}
	am = bD
	goto C
D:
	m.G0 = c + 32
	m.StepsLeft = b
	return am
}
func Fn1107(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aw, ax, ay, az, aA, aa, aB, aC, ab, J, aD, aE, aF, aG, aH int32
	var aI, aJ, c, aK, aL, aM, ac, K, ad, aN, aO, r, aP, ae, aQ, aR int32
	var q, aS, aT, af, aU, s, aV, aW, ag, aX, aY, aZ, a0, a1, z, a2 int32
	var a3, a4, a5, A, t, L, N, a6, a7, a8, a9, ba, bb, bc, B, bd int32
	var ah, ai, be, bf, C, bg, bh, aj, bi, O, bj, ak, bk, P, Q, R int32
	var bl, bm, bn, bo, bp, bq, D, br, bs, bt, bu, bv, bw, h, bx, al int32
	var by, bz, bA, bB, bC, S, bD, bE, bF, E, T, am, bG, bH, bI, bJ int32
	var bK, bL, bM, an, bN, bO, U, bP, ao, bQ, bR, ap, bS, bT, bU, bV int32
	var bW, bX, bY, V, bZ, b0, b1, aq, b2, o, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, F, cc, cd, ce, cf, cg, W, ch, ci, cj, ar, X, p int32
	var ck, cl, cm, cn, co, cp, cq, d, cr, cs, u, ct, as, cu, cv, v int32
	var cw, cx, at, cy, w, cz, cA, cB, x, cC, cD, cE, i, cF, cG, cH int32
	var G, cI, cJ, y, cK, cL, cM, H, cN, cO, cP, Y, cQ, cR, cS, au int32
	var cT, j, k, l, n, cU, cV, cW, cX, cY, cZ, Z, c0, c1, c2, c3 int32
	var e, f, g, c4, c5, c6, c7, c8, c9, av, da, db, dc int32
	I = 0
	aw = m.G1
	if aw == 2 {
		goto g
	}
	ab = I
	J = I
h:
	aD = m.G1
	if aD == 2 {
		goto i
	}
	c = I
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	r = ab
l:
	aP = m.G1
	ae = 0
	if base.B2i32(aP == ae)|base.B2i32(c == ae) != 0 {
		goto m
	}
	q = J
n:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(c == 1) != 0 {
		goto o
	}
	s = r
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
r:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(c == 2) != 0 {
		goto s
	}
t:
	bv = m.G1
	if bv == 0 {
		goto u
	}
	h = s
v:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(c == 3) != 0 {
		goto w
	}
	o = q
x:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(c == 4) != 0 {
		goto y
	}
z:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(c == 5) != 0 {
		goto A
	}
B:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(c == 6) != 0 {
		goto C
	}
D:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(c == 7) != 0 {
		goto E
	}
F:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(c == 8) != 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 8
	aA = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	aC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = aB
	J = aC
	goto h
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = g
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(av))) = e
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = f
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 8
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
	c = aJ
	goto j
k:
	aL = 1
	aM = m.G0
	ac = 16
	K = aM - ac
	m.G0 = K
	m.StepsLeft = b - 1
	ad = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ad
	aN = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	*(*uint8)(unsafe.Add(a, uint32(aN+260))) = uint8(aL)
	m.G0 = K + ac
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	r = aO
	goto l
m:
	m.StepsLeft = b - 1
	aQ = Fn10027(m, 25248017, 5)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		e = r
		f = J
		g = 0
		goto a
	}
	q = aQ
	goto n
o:
	m.StepsLeft = b - 1
	aT = Fn4458(m, r, q)
	a = m.M
	b = m.StepsLeft
	af = 1
	aU = m.G1
	if aU == af {
		e = r
		f = q
		g = af
		goto a
	}
	s = aT
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[7])) = s
	goto r
s:
	ag = 0
	aX = m.G1
	if aX == 2 {
		goto I
	}
	A = s
	t = 25233875
	L = 782
	N = ag
J:
	a6 = m.G1
	if a6 == 2 {
		goto K
	}
	B = ag
L:
	bd = m.G1
	ah = 0
	if base.B2i32(bd == ah)|base.B2i32(B == ah) != 0 {
		goto M
	}
	C = A
N:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(B == 1) != 0 {
		goto O
	}
	O = t
P:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(B == 2) != 0 {
		goto Q
	}
d:
	bu = m.G1
	if bu == 1 {
		e = s
		f = q
		g = 2
		goto a
	}
	goto t
I:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 16
	a1 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = a2
	t = a3
	L = a4
	N = a5
	goto J
c:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = R
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(D))) = P
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = N
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	goto d
K:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	B = bc
	goto L
M:
	ai = 0
	m.StepsLeft = b - 1
	be = Fn4464(m, A, ai, 10)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		P = A
		Q = t
		R = ai
		goto c
	}
	C = be
	goto N
O:
	m.StepsLeft = b - 1
	bh = Fn10028(m, t)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bi = m.G1
	if bi == aj {
		P = C
		Q = t
		R = aj
		goto c
	}
	O = bh
	goto P
Q:
	ak = 1
	m.StepsLeft = b - 1
	Fn10995(m, C, O, L, N, ak)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == ak {
		P = C
		Q = O
		R = 2
		goto c
	}
	goto d
u:
	bw = *(*int32)(unsafe.Add(a, _consts[7]))
	h = bw
	goto v
w:
	al = 0
	by = m.G1
	if by == 2 {
		goto R
	}
	E = 25239471
	T = 7
	am = al
S:
	bG = m.G1
	if bG == 2 {
		goto T
	}
	an = al
U:
	bN = m.G1
	if bN == 0 {
		goto V
	}
	U = am
W:
	bP = m.G1
	ao = 0
	if base.B2i32(bP == ao)|base.B2i32(an == ao) != 0 {
		goto X
	}
	ap = E
Y:
	bS = m.G1
	if bS == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b2 = m.G1
	if b2 == 1 {
		e = h
		f = q
		g = 3
		goto a
	}
	o = aq
	goto x
R:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	bE = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(S)+8))
	E = bD
	T = bE
	am = bF
	goto S
aa:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(V))) = E
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 12
	aq = 0
	goto e
T:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	an = bM
	goto U
V:
	bO = *(*int32)(unsafe.Add(a, _consts[8]))
	U = bO
	goto W
X:
	m.StepsLeft = b - 1
	bQ = Fn9585(m, U, E, T, 2)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto aa
	}
	ap = bQ
	goto Y
Z:
	aq = ap
	goto e
y:
	m.StepsLeft = b - 1
	Fn10817(m, h, 25326443, o)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		e = h
		f = o
		g = 4
		goto a
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn1132(m)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		e = h
		f = o
		g = 5
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn1109(m)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		e = h
		f = o
		g = 6
		goto a
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn1154(m)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		e = h
		f = o
		g = 7
		goto a
	}
	goto F
G:
	F = 0
	cc = m.G1
	if cc == 2 {
		goto ab
	}
	ar = F
	X = F
	p = F
ac:
	ck = m.G1
	if ck == 2 {
		goto ad
	}
	d = F
ae:
	cr = m.G1
	if cr == 0 {
		goto af
	}
	u = ar
ag:
	ct = m.G1
	as = 0
	if base.B2i32(ct == as)|base.B2i32(d == as) != 0 {
		goto ah
	}
	v = X
ai:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(d == 1) != 0 {
		goto aj
	}
	w = u
ak:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(d == 2) != 0 {
		goto al
	}
	x = v
am:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 3) != 0 {
		goto an
	}
	i = w
ao:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 4) != 0 {
		goto ap
	}
	G = x
aq:
	cI = m.G1
	if cI == 0 {
		goto ar
	}
	y = p
as:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(d == 5) != 0 {
		goto at
	}
	H = G
au:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(d == 6) != 0 {
		goto av
	}
	Y = y
aw:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 7) != 0 {
		goto ax
	}
	au = i
ay:
	cT = m.G1
	if cT == 0 {
		goto az
	}
f:
	c3 = m.G1
	if c3 == 1 {
		e = h
		f = o
		g = 8
		goto a
	}
	goto H
ab:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 12
	cg = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	ci = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ar = ch
	X = cj
	p = ci
	goto ac
b:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = n
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = j
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = l
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 12
	goto f
ad:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	d = cq
	goto ae
af:
	cs = *(*int32)(unsafe.Add(a, _consts[6]))
	u = cs
	goto ag
ah:
	m.StepsLeft = b - 1
	cu = Fn10027(m, 25248017, 5)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		j = u
		k = X
		l = p
		n = 0
		goto b
	}
	v = cu
	goto ai
aj:
	m.StepsLeft = b - 1
	cx = Fn4458(m, u, v)
	a = m.M
	b = m.StepsLeft
	at = 1
	cy = m.G1
	if cy == at {
		j = u
		k = v
		l = p
		n = at
		goto b
	}
	w = cx
	goto ak
al:
	m.StepsLeft = b - 1
	cA = Fn10027(m, 25193242, 8)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		j = w
		k = v
		l = p
		n = 2
		goto b
	}
	x = cA
	goto am
an:
	m.StepsLeft = b - 1
	cD = Fn4458(m, w, x)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		j = w
		k = x
		l = p
		n = 3
		goto b
	}
	i = cD
	goto ao
ap:
	m.StepsLeft = b - 1
	cG = Fn10027(m, 25209967, 7)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		j = i
		k = x
		l = p
		n = 4
		goto b
	}
	G = cG
	goto aq
ar:
	cJ = *(*int32)(unsafe.Add(a, _consts[6]))
	y = cJ
	goto as
at:
	m.StepsLeft = b - 1
	cL = Fn4454(m, i, G, y)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		j = i
		k = G
		l = y
		n = 5
		goto b
	}
	H = cL
	goto au
av:
	m.StepsLeft = b - 1
	cO = Fn10027(m, 25275649, 8)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		j = i
		k = H
		l = y
		n = 6
		goto b
	}
	Y = cO
	goto aw
ax:
	m.StepsLeft = b - 1
	cR = Fn4454(m, i, Y, H)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		j = i
		k = H
		l = Y
		n = 7
		goto b
	}
	au = cR
	goto ay
az:
	*(*int32)(unsafe.Add(a, _consts[9])) = au
	goto f
}
func Fn1175(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, an, ao, ap, aq, ar, e, as, at, au, av, aw, ax, ay, c, g int32
	var d, J, K, L, N, az, aA, aB, aC, aD, aE, aF, u, aG, aH, O int32
	var P, Q, aI, aJ, aK, R, aL, aM, aN, v, w, aO, l, aP, n, aQ int32
	var S, o, aR, x, h, T, U, V, W, y, X, Y, Z, z, aa, ab int32
	var aS, j, ac, aT, p, A, k, q, B, aU, ad, ae, aV, aW, aX, aY int32
	var aZ, r, a0, a1, a2, a3, s, C, D, af, a4, a5, a6, a7, a8, a9 int32
	var ba, ag, bb, bc, E, bd, ah, be, bf, ai, bg, bh, bi, bj, bk, bl int32
	var bm, t, bn, bo, bp, aj, bq, F, br, bs, bt, G, H, bu, I, bv int32
	var bw, bx, by, bz, ak, al, am, bA, bB, bC, bD, bE, bF, f, bG, bH int32
	var bI int32
	_ = bv
	i = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	c = l0
	g = l1
	d = l2
	J = i
	K = i
	L = i
	N = i
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	u = i
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	p = g
	A = J
	k = K
	q = L
	B = N
k:
	aU = m.G1
	ad = 0
	if base.B2i32(aU == ad)|base.B2i32(u == ad) != 0 {
		goto l
	}
	F = p
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	G = F
	H = d
o:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(u == 1) != 0 {
		goto p
	}
q:
	bx = m.G1
	if bx == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 28
	ar = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = as
	g = ay
	d = at
	J = au
	K = av
	L = aw
	N = ax
	goto g
c:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = am
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 28
	m.StepsLeft = b
	return
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	u = aF
	goto i
j:
	aH = m.G0
	O = aH - 16
	m.G0 = O
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)+144))
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q != aI {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aJ != Q {
		v = P
		w = 0
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	R = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = R + aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = R + aN
	v = aM
	w = aK
d:
	if d&3 == 0 {
		h = d
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aO == 0 {
		goto u
	}
	l = d + 1
	if l&3 == 0 {
		h = l
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aP == 0 {
		j = l
		goto b
	}
	n = d + 2
	if n&3 == 0 {
		h = n
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aQ == 0 {
		j = n
		goto b
	}
	S = 3
	o = d + S
	if o&S == 0 {
		h = o
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aR == 0 {
		j = o
		goto b
	}
	x = d + 4
	if x&3 != 0 {
		j = x
		goto b
	}
	h = x
a:
	T = h - 5
	U = h - 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 4
	W = T + V
	y = U + V
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = -2139062144
	if (16843008-X|X)&Y == Y {
		T = W
		U = y
		goto v
	}
	Z = W
	z = y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 1
	ab = Z + aa
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aS != 0 {
		Z = ab
		z = z + aa
		goto w
	}
	j = ab
b:
	ac = j - d
x:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+156))
	p = ac
	A = aT
	k = O
	q = v
	B = w
	goto k
t:
	v = P
	w = 0
	goto d
u:
	ac = 0
	goto x
l:
	ae = 0
	aV = m.G1
	if aV == 2 {
		goto y
	}
	s = d
	C = p
	D = A
	af = ae
z:
	a4 = m.G1
	if a4 == 2 {
		goto A
	}
	ag = ae
B:
	bb = m.G1
	if bb == 0 {
		goto C
	}
	E = af
D:
	bd = m.G1
	ah = 0
	if base.B2i32(bd == ah)|base.B2i32(ag == ah) != 0 {
		goto E
	}
	ai = s
F:
	bg = m.G1
	if bg == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bq = m.G1
	if bq == 1 {
		ak = p
		al = d
		am = 0
		goto c
	}
	F = aj
	goto m
y:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 16
	aZ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = a0
	C = a1
	D = a2
	af = a3
	goto z
H:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = E
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 16
	aj = 0
	goto e
A:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ag = ba
	goto B
C:
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
	E = bc
	goto D
E:
	m.StepsLeft = b - 1
	be = Fn9554(m, E, s, C, D)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto H
	}
	ai = be
	goto F
G:
	aj = ai
	goto e
n:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	bt = *(*int32)(unsafe.Add(a, _consts[10]))
	G = bt
	H = bs
	goto o
p:
	I = 1
	m.StepsLeft = b - 1
	bv = Fn10915(m, H, G, I, k)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == I {
		ak = G
		al = H
		am = I
		goto c
	}
	goto q
r:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	bz = by | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(bz)
	if q != 0 {
		goto I
	}
J:
	m.G0 = k + 16
	goto s
I:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	goto J
}
func Fn1274(m *base.Module, l0 int32, l1 int32, l2 int32) {
	j := m.StepsLeft
	a := m.M
	var k, v, w, aa, ab, b, d, x, y, z, A, q, r, f, l, B int64
	var C, g, s, D, E, F, t, G, H, I, J, n, u, K, L, N int64
	var O int64
	var o, h, ac, e, ad, i, c, P, Q, R, S, p, T, U, V, W int32
	var X, Y, Z int32
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967296
	o = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = k
	if h == 0 {
	} else {
		ac = *(*int32)(unsafe.Add(a, uint32(l1)+144))
		if ac != base.I32_wrap_i64(k) {
		} else {
			if k < 0 {
			} else {
				e = base.I32_wrap_i64(int64(uint64(k) >> 32))
				ad = *(*int32)(unsafe.Add(a, uint32(l1)+44))
				if ad-h < e {
				} else {
					v = 0
					w = 1
					if o <= 0 {
						i = h
						b = v
						d = w
						c = 0
					} else {
						if e < o {
							i = h
							b = v
							d = w
							c = 0
						} else {
							aa = int64(*(*int32)(unsafe.Add(a, uint32(l1)+60)))
							ab = int64(*(*int32)(unsafe.Add(a, uint32(l1)+56)))
							i = h + o
							b = aa
							d = ab
							c = o
						}
					}
					if c < e {
						if (e-c)&1 != 0 {
							P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
							if P != 9 {
								if b != 0 {
									x = b
								} else {
									x = d
								}
								if P == 32 {
									y = b
								} else {
									y = x
								}
								z = y
								A = d
							} else {
								z = b
								A = (d-1)&-8 + 8
							}
							Q = 1
							R = i + Q
							q = z
							r = A + 1
							S = c + Q
						} else {
							R = i
							q = b
							r = d
							S = c
						}
						if e-1 != c {
							p = R
							f = q
							l = r
							T = e - S
							for {
								j--
								if j < 0 {
									j = base.StepsOut(m, j)
								}
								U = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
								if U == 9 {
									g = f
									s = (l-1)&-8 + 8
								} else {
									if f != 0 {
										B = f
									} else {
										B = l
									}
									if U == 32 {
										C = f
									} else {
										C = B
									}
									g = C
									s = l
								}
								V = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
								if V != 9 {
									D = s + 1
									if g != 0 {
										E = g
									} else {
										E = D
									}
									if V == 32 {
										F = g
									} else {
										F = E
									}
									t = F
									G = D
								} else {
									t = g
									G = s&-8 + 8
								}
								W = 2
								H = G + 1
								X = T - W
								if X != 0 {
									p = p + W
									f = t
									l = H
									T = X
									continue
								}
								break
								break
							}
							I = t
							J = H
						} else {
							I = q
							J = r
						}
						n = I
						u = J
						Y = e
					} else {
						n = b
						u = d
						Y = c
					}
					*(*int32)(unsafe.Add(a, uint32(l1)+52)) = Y
					*(*int32)(unsafe.Add(a, uint32(l0)+16)) = base.B2i32(n != 0)
					K = 2147483647
					if uint64(K) <= uint64(n) {
						L = K
					} else {
						L = n
					}
					*(*uint32)(unsafe.Add(a, uint32(l1)+60)) = uint32(L)
					N = 2147483647
					if uint64(N) <= uint64(u) {
						O = N
					} else {
						O = u
					}
					Z = base.I32_wrap_i64(O)
					*(*int32)(unsafe.Add(a, uint32(l1)+56)) = Z
					*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
				}
			}
		}
	}
	m.StepsLeft = j
	return
}
func Fn1758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	g := m.StepsLeft
	e := m.M
	var l, p, n, a, o, c, q, r, s, t, u, w, f, d, b, h int32
	var i, v, j, k int32
	l = *(*int32)(unsafe.Add(e, uint32(l0)))
	p = *(*int32)(unsafe.Add(e, uint32(l1)))
	if uint32(l2) <= uint32(p) {
		goto d
	}
	if uint32(l4) <= uint32(l3) {
		goto e
	}
	n = p
	a = l
	o = l3
f:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	*(*int32)(unsafe.Add(e, uint32(l1))) = n + 1
	c = int32(*(*uint8)(unsafe.Add(e, uint32(n))))
	switch c - 181 {
	case 0:
		goto g
	case 1, 11:
		d = c
		b = a
		goto a
	case 2, 3, 4, 5, 6, 7, 8, 9, 10:
		goto h
	default:
	}
	switch c - 224 {
	case 0:
		d = c
		b = a
		goto a
	default:
	case 18:
		goto i
	}
h:
	u = int32(*(*uint16)(unsafe.Add(e, uint32(c<<1)+uint32(_consts[11]))))
	if u&1024 == 0 {
		goto c
	}
	if a&540672 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(e, uint32(c)+uint32(_consts[12]))))
	d = w
	b = a | 262144
a:
	*(*uint8)(unsafe.Add(e, uint32(o))) = uint8(d)
	if b&32768 != 0 {
		goto j
	}
	h = b
k:
	i = o + 1
	v = *(*int32)(unsafe.Add(e, uint32(l1)))
	if uint32(l2) <= uint32(v) {
		j = h
		k = i
		goto b
	}
	if uint32(i) < uint32(l4) {
		n = v
		a = h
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
	if a&8192 != 0 {
		goto l
	}
	s = a & 524288
	if s != 0 {
		goto m
	}
	t = -75
n:
	d = t
	b = int32(uint32(s)>>1) | a
	goto a
i:
	if a&8192 != 0 {
		goto o
	}
	q = a & 524288
	if q != 0 {
		goto p
	}
	r = -14
q:
	d = r
	b = int32(uint32(q)>>1) | a
	goto a
o:
	d = 211
	b = a | 262144
	goto a
p:
	r = -13
	goto q
l:
	d = 204
	b = a | 262144
	goto a
m:
	t = -20
	goto n
c:
	if u&64 == 0 {
		d = c
		b = a
		goto a
	}
	if a&8192 == 0 {
		d = c
		b = a
		goto a
	}
	f = a | 262144
	if c == 220 {
		goto r
	}
	if uint32((c+35)&255) <= 2 {
		goto s
	}
	if c == 252 {
		goto t
	}
	if uint32((c+3)&255) <= 1 {
		goto u
	}
	d = c - 32
	b = f
	goto a
r:
	d = 162
	b = f
	goto a
s:
	d = c - 37
	b = f
	goto a
t:
	d = 188
	b = f
	goto a
u:
	d = c - 63
	b = f
	goto a
j:
	h = b ^ 57344
	goto k
}
func Fn1890(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, bQ, bR, bS, bT, bU, X, bV, bW, bX, bY, Y, Z, p, ar, bZ int32
	var b0, b1, b2, b3, b4, b5, q, b6, aL, aa, b7, b8, b9, ca, cb, as int32
	var cc, cd, ce, h, z, aM, cf, cg, ch, ci, cj, ck, cl, A, cm, r int32
	var cn, co, aN, aO, aP, s, t, cp, at, aQ, cq, aR, cr, cs, ct, aS int32
	var cu, B, aT, C, D, cv, aU, cw, cx, aV, au, av, cy, cz, ab, cA int32
	var cB, cC, aW, aX, aY, cD, cE, aw, cF, cG, cH, ac, ad, ae, af, cI int32
	var cJ, cK, cL, cM, cN, ax, cO, cP, cQ, aZ, cR, o, cS, cT, E, cU int32
	var a0, cV, cW, cX, cY, cZ, c0, c1, c2, ag, c3, c4, c5, c6, c7, c8 int32
	var c9, da, a1, db, dc, a2, dd, de, df, dg, dh, di, a3, dj, dk, dl int32
	var dm, dn, a4, a5, do, ah, dp, a6, dq, dr, ds, dt, du, a7, dv, dw int32
	var F, a8, dx, dy, dz, dA, dB, dC, dD, a9, dE, dF, ay, dG, ba, dH int32
	var dI, bb, dJ, dK, dL, dM, dN, dO, dP, bc, dQ, dR, dS, bd, dT, c int32
	var dU, dV, az, dW, u, be, j, dX, G, bf, bg, H, dY, I, bh, bi int32
	var J, dZ, bj, K, bk, bl, L, d0, bm, d, e, k, d1, ai, aA, d2 int32
	var bn, bo, bp, bq, aB, aC, aj, v, w, ak, br, d3, bs, bt, aD, i int32
	var bu, l, d4, bv, N, bw, bx, O, d5, by, P, bz, bA, Q, d6, aE int32
	var R, bB, bC, S, d7, bD, bE, f, g, n, d8, al, aF, d9, bF, bG int32
	var bH, bI, aG, aH, am, x, y, an, bJ, ea, bK, bL, aI, bM, bN, ao int32
	var eb, ec, ed, aJ, ee, bO, bP, ef, eg, aK, eh, ei, ej, T, U, V int32
	var W, ek, el, em, en, eo, ep, ap, eq, er, es int32
	_ = ec
	aq = 0
	bQ = m.G1
	if bQ == 2 {
		goto r
	}
	Y = l0
	Z = l1
	p = aq
	ar = aq
s:
	bZ = m.G1
	if bZ == 2 {
		goto t
	}
	q = aq
u:
	b6 = m.G1
	aL = 0
	if base.B2i32(b6 == aL)|base.B2i32(q == aL) != 0 {
		goto v
	}
	o = ar
w:
	cS = m.G1
	if cS == 0 {
		goto x
	}
	E = Y
y:
	cU = m.G1
	if E != 0 {
		goto z
	}
	a0 = 1
A:
	if a0 != 0 {
		goto B
	}
	bO = E
	bP = p
C:
	ef = m.G1
	if ef == 0 {
		goto D
	}
	aK = bO
E:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(q == 4) != 0 {
		goto F
	}
G:
	ej = m.G1
	if ej == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 16
	bU = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(X)))
	bW = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = bV
	Z = bY
	p = bW
	ar = bX
	goto s
c:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = W
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = T
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = V
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 16
	m.StepsLeft = b
	return 0
t:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	q = b5
	goto u
v:
	aa = 0
	b7 = m.G1
	if b7 == 2 {
		goto I
	}
	h = Y
	z = aa
	aM = aa
J:
	cf = m.G1
	if cf == 2 {
		goto K
	}
	A = aa
L:
	cm = m.G1
	if cm != 0 {
		goto M
	}
	r = base.B2i32(h == 0)
N:
	cn = m.G1
	if cn == 0 {
		goto O
	}
	aP = aa
	s = z
	t = r
P:
	cp = m.G1
	if cp == 0 {
		goto Q
	}
R:
	cq = m.G1
	aR = 0
	if base.B2i32(cq == aR)|base.B2i32(A == aR) != 0 {
		goto S
	}
T:
	cs = m.G1
	if cs == 0 {
		goto U
	}
V:
	ct = m.G1
	if ct == 0 {
		goto W
	}
	C = s
	D = t
g:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(A == 1) != 0 {
		goto X
	}
Y:
	cx = m.G1
	if cx == 0 {
		goto Z
	}
	aV = h
	au = C
	av = D
aa:
	cy = m.G1
	if cy == 0 {
		goto ab
	}
	ab = aV
ac:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(A == 2) != 0 {
		goto ad
	}
ae:
	cC = m.G1
	if cC == 0 {
		goto af
	}
	aW = ab
	aX = au
	aY = av
ag:
	cD = m.G1
	if cD == 0 {
		goto ah
	}
	aw = aW
ai:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(A == 3) != 0 {
		goto aj
	}
ak:
	cH = m.G1
	if cH == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cR = m.G1
	if cR == 1 {
		T = Y
		U = p
		V = ar
		W = 0
		goto c
	}
	o = aZ
	goto w
I:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 12
	cb = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(as)))
	cd = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(as)+8))
	h = cc
	z = ce
	aM = cd
	goto J
f:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = af
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ac
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = ad
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 12
	aZ = 0
	goto h
K:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	A = cl
	goto L
M:
	r = aM
	goto N
O:
	if r != 0 {
		C = z
		D = r
		goto g
	}
	if h&3 != 0 {
		C = z
		D = r
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if co&31 != 12 {
		C = z
		D = r
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aO = aN & -2
	aP = aO
	s = aN
	t = aO
	goto P
Q:
	at = aP
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 27717600 {
		goto V
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(at)+52))
	if aQ != 0 {
		at = aQ
		goto am
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn5139(m, t, 27717600)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		ac = h
		ad = s
		ae = t
		af = 0
		goto f
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aS = h + 20
	if s&1 == 0 {
		goto an
	}
	B = aS
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if aT&1 == 0 {
		aV = B
		au = s
		av = t
		goto aa
	}
	if aT&64 != 0 {
		aW = B
		aX = s
		aY = t
		goto ag
	}
	aZ = B
	goto h
an:
	cu = *(*int32)(unsafe.Add(a, uint32(aS)))
	B = cu
	goto ao
X:
	m.StepsLeft = b - 1
	Fn5140(m, h, 25269691)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cw = m.G1
	if cw == aU {
		ac = h
		ad = C
		ae = D
		af = aU
		goto f
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cz = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = cz
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5099(m, ab, 25238637, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ac = ab
		ad = au
		ae = av
		af = 2
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cE = *(*int32)(unsafe.Add(a, _consts[14]))
	aw = cE
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5099(m, aw, 25191881, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		ac = aw
		ad = aX
		ae = aY
		af = 3
		goto f
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	E = cT & 1
	goto y
z:
	a0 = cU
	goto A
B:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(q == 1) != 0 {
		goto ap
	}
	ah = E
aq:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(q == 2) != 0 {
		goto ar
	}
	c = ah
as:
	dU = m.G1
	if dU == 0 {
		goto at
	}
	az = p
au:
	dW = m.G1
	if dW == 0 {
		goto av
	}
	ao = az
aw:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(q == 3) != 0 {
		goto ax
	}
ay:
	aJ = ao
i:
	ee = m.G1
	if ee == 0 {
		goto az
	}
	bO = c
	bP = aJ
	goto C
ap:
	cW = m.G1
	if cW == 2 {
		goto aA
	}
	ag = Z
aB:
	c3 = m.G1
	c4 = m.G1
	if c4 == 2 {
		goto aC
	}
	a1 = 0
aD:
	if base.B2i32(c3 == 0)|base.B2i32(a1 == 0) != 0 {
		goto aE
	}
	a2 = ag
aF:
	dd = m.G1
	if dd == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a5 = 1
	do = m.G1
	if do == a5 {
		T = E
		U = p
		V = o
		W = a5
		goto c
	}
	ah = a4
	goto aq
aA:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	ag = c2
	goto aB
aH:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + a3
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = ag
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + a3
	a4 = 0
	goto j
aC:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	a1 = da
	goto aD
aE:
	m.StepsLeft = b - 1
	db = Fn7699(m, ag, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto aH
	}
	a2 = db
	goto aF
aG:
	a4 = a2
	goto j
ar:
	a6 = 0
	dq = m.G1
	if dq == 2 {
		goto aI
	}
	F = ah
	a8 = a6
aJ:
	dx = m.G1
	if dx == 2 {
		goto aK
	}
	a9 = a6
aL:
	dE = m.G1
	if dE == 0 {
		goto aM
	}
	ay = a8
aN:
	dG = m.G1
	ba = 0
	if base.B2i32(dG == ba)|base.B2i32(a9 == ba) != 0 {
		goto aO
	}
	bb = F
aP:
	dJ = m.G1
	if dJ == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dT = m.G1
	if dT == 1 {
		T = ah
		U = p
		V = o
		W = 2
		goto c
	}
	c = bd
	goto as
aI:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(a7)))
	dw = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	F = dv
	a8 = dw
	goto aJ
aR:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = F
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ay
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 8
	bd = 0
	goto k
aK:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	a9 = dD
	goto aL
aM:
	m.StepsLeft = b - 1
	dF = Fn7656(m, F)
	a = m.M
	b = m.StepsLeft
	ay = dF
	goto aN
aO:
	m.StepsLeft = b - 1
	dH = Fn9591(m, ay, F)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aR
	}
	bb = dH
	goto aP
aQ:
	bd = bb
	goto k
at:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	az = dV & 32
	goto au
av:
	if az == 0 {
		goto aS
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bu = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i&3 == bu {
		goto l
	}
	if l == 0 {
		goto l
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if d4 == 0 {
		goto aT
	}
	bv = 1
	N = l - bv
	bw = 0
	bx = base.B2i32(N != bw)
	O = i + bv
	if O&3 == bw {
		f = O
		g = N
		n = bx
		goto a
	}
	if N == 0 {
		f = O
		g = N
		n = bx
		goto a
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if d5 == 0 {
		x = O
		y = N
		goto d
	}
	by = 2
	P = l - by
	bz = 0
	bA = base.B2i32(P != bz)
	Q = i + by
	if Q&3 == bz {
		f = Q
		g = P
		n = bA
		goto a
	}
	if P == 0 {
		f = Q
		g = P
		n = bA
		goto a
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if d6 == 0 {
		x = Q
		y = P
		goto d
	}
	aE = 3
	R = l - aE
	bB = 0
	bC = base.B2i32(R != bB)
	S = i + aE
	if S&aE == bB {
		f = S
		g = R
		n = bC
		goto a
	}
	if R == 0 {
		f = S
		g = R
		n = bC
		goto a
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if d7 == 0 {
		x = S
		y = R
		goto d
	}
	bD = 4
	bE = l - bD
	f = i + bD
	g = bE
	n = base.B2i32(bE != 0)
a:
	if n == 0 {
		goto m
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if d8 == 0 {
		aH = f
		am = g
		goto n
	}
	if uint32(g) < 4 {
		aH = f
		am = g
		goto n
	}
	al = f
	aF = g
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(al)))
	bF = d9 ^ 0
	bG = -2139062144
	if (16843008-bF|bF)&bG != bG {
		x = al
		y = aF
		goto d
	}
	bH = 4
	bI = al + bH
	aG = aF - bH
	if 3 < uint32(aG) {
		al = bI
		aF = aG
		goto aU
	}
	aH = bI
	am = aG
n:
	if am == 0 {
		goto m
	}
	x = aH
	y = am
d:
	an = x
	bJ = y
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if 0 == ea {
		goto aW
	}
	bK = 1
	bL = bJ - bK
	if bL != 0 {
		an = an + bK
		bJ = bL
		goto aV
	}
m:
	aI = 0
aX:
	if aI == 0 {
		aJ = i
		goto i
	}
	bM = aI
	bN = i
aY:
	ao = bM - bN
	goto aw
aS:
	u = c + 16
	be = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u&3 == be {
		goto o
	}
	if j == 0 {
		goto o
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if dX == 0 {
		goto aZ
	}
	G = j - 1
	bf = 0
	bg = base.B2i32(G != bf)
	H = c + 17
	if H&3 == bf {
		d = H
		e = G
		k = bg
		goto b
	}
	if G == 0 {
		d = H
		e = G
		k = bg
		goto b
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dY == 0 {
		v = H
		w = G
		goto e
	}
	I = j - 2
	bh = 0
	bi = base.B2i32(I != bh)
	J = c + 18
	if J&3 == bh {
		d = J
		e = I
		k = bi
		goto b
	}
	if I == 0 {
		d = J
		e = I
		k = bi
		goto b
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dZ == 0 {
		v = J
		w = I
		goto e
	}
	bj = 3
	K = j - bj
	bk = 0
	bl = base.B2i32(K != bk)
	L = c + 19
	if L&bj == bk {
		d = L
		e = K
		k = bl
		goto b
	}
	if K == 0 {
		d = L
		e = K
		k = bl
		goto b
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if d0 == 0 {
		v = L
		w = K
		goto e
	}
	bm = j - 4
	d = c + 20
	e = bm
	k = base.B2i32(bm != 0)
b:
	if k == 0 {
		goto p
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if d1 == 0 {
		aC = d
		aj = e
		goto q
	}
	if uint32(e) < 4 {
		aC = d
		aj = e
		goto q
	}
	ai = d
	aA = e
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	bn = d2 ^ 0
	bo = -2139062144
	if (16843008-bn|bn)&bo != bo {
		v = ai
		w = aA
		goto e
	}
	bp = 4
	bq = ai + bp
	aB = aA - bp
	if 3 < uint32(aB) {
		ai = bq
		aA = aB
		goto a0
	}
	aC = bq
	aj = aB
q:
	if aj == 0 {
		goto p
	}
	v = aC
	w = aj
e:
	ak = v
	br = w
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if 0 == d3 {
		goto a2
	}
	bs = 1
	bt = br - bs
	if bt != 0 {
		ak = ak + bs
		br = bt
		goto a1
	}
p:
	aD = 0
a3:
	if aD != 0 {
		bM = aD
		bN = u
		goto aY
	}
	aJ = u
	goto i
o:
	d = u
	e = j
	k = base.B2i32(j != be)
	goto b
aZ:
	v = u
	w = j
	goto e
a2:
	aD = ak
	goto a3
l:
	f = i
	g = l
	n = base.B2i32(l != bu)
	goto a
aT:
	x = i
	y = l
	goto d
aW:
	aI = an
	goto aX
ax:
	m.StepsLeft = b - 1
	ec = Fn9557(m, c, ao)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		T = c
		U = ao
		V = o
		W = 3
		goto c
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(o)+104)) = c
	m.StepsLeft = b
	return Z
D:
	eg = *(*int32)(unsafe.Add(a, _consts[13]))
	aK = eg
	goto E
F:
	m.StepsLeft = b - 1
	Fn5099(m, aK, 25236252, 0)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		T = aK
		U = bP
		V = o
		W = 4
		goto c
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1891(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, bQ, bR, bS, bT, bU, X, bV, bW, bX, bY, Y, Z, p, ar, bZ int32
	var b0, b1, b2, b3, b4, b5, q, b6, aL, aa, b7, b8, b9, ca, cb, as int32
	var cc, cd, ce, h, z, aM, cf, cg, ch, ci, cj, ck, cl, A, cm, r int32
	var cn, co, aN, aO, aP, s, t, cp, at, aQ, cq, aR, cr, cs, ct, aS int32
	var cu, B, aT, C, D, cv, aU, cw, cx, aV, au, av, cy, cz, ab, cA int32
	var cB, cC, aW, aX, aY, cD, cE, aw, cF, cG, cH, ac, ad, ae, af, cI int32
	var cJ, cK, cL, cM, cN, ax, cO, cP, cQ, aZ, cR, o, cS, cT, E, cU int32
	var a0, cV, cW, cX, cY, cZ, c0, c1, c2, ag, c3, c4, c5, c6, c7, c8 int32
	var c9, da, a1, db, dc, a2, dd, de, df, dg, dh, di, a3, dj, dk, dl int32
	var dm, dn, a4, a5, do, ah, dp, a6, dq, dr, ds, dt, du, a7, dv, dw int32
	var F, a8, dx, dy, dz, dA, dB, dC, dD, a9, dE, dF, ay, dG, ba, dH int32
	var dI, bb, dJ, dK, dL, dM, dN, dO, dP, bc, dQ, dR, dS, bd, dT, c int32
	var dU, dV, az, dW, u, be, j, dX, G, bf, bg, H, dY, I, bh, bi int32
	var J, dZ, bj, K, bk, bl, L, d0, bm, d, e, k, d1, ai, aA, d2 int32
	var bn, bo, bp, bq, aB, aC, aj, v, w, ak, br, d3, bs, bt, aD, i int32
	var bu, l, d4, bv, N, bw, bx, O, d5, by, P, bz, bA, Q, d6, aE int32
	var R, bB, bC, S, d7, bD, bE, f, g, n, d8, al, aF, d9, bF, bG int32
	var bH, bI, aG, aH, am, x, y, an, bJ, ea, bK, bL, aI, bM, bN, ao int32
	var eb, ec, ed, aJ, ee, bO, bP, ef, eg, aK, eh, ei, ej, T, U, V int32
	var W, ek, el, em, en, eo, ep, ap, eq, er, es int32
	_ = ec
	aq = 0
	bQ = m.G1
	if bQ == 2 {
		goto r
	}
	Y = l0
	Z = l1
	p = aq
	ar = aq
s:
	bZ = m.G1
	if bZ == 2 {
		goto t
	}
	q = aq
u:
	b6 = m.G1
	aL = 0
	if base.B2i32(b6 == aL)|base.B2i32(q == aL) != 0 {
		goto v
	}
	o = ar
w:
	cS = m.G1
	if cS == 0 {
		goto x
	}
	E = Y
y:
	cU = m.G1
	if E != 0 {
		goto z
	}
	a0 = 1
A:
	if a0 != 0 {
		goto B
	}
	bO = E
	bP = p
C:
	ef = m.G1
	if ef == 0 {
		goto D
	}
	aK = bO
E:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(q == 4) != 0 {
		goto F
	}
G:
	ej = m.G1
	if ej == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 16
	bU = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(X)))
	bW = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = bV
	Z = bY
	p = bW
	ar = bX
	goto s
c:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = W
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = T
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = V
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 16
	m.StepsLeft = b
	return 0
t:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	q = b5
	goto u
v:
	aa = 0
	b7 = m.G1
	if b7 == 2 {
		goto I
	}
	h = Y
	z = aa
	aM = aa
J:
	cf = m.G1
	if cf == 2 {
		goto K
	}
	A = aa
L:
	cm = m.G1
	if cm != 0 {
		goto M
	}
	r = base.B2i32(h == 0)
N:
	cn = m.G1
	if cn == 0 {
		goto O
	}
	aP = aa
	s = z
	t = r
P:
	cp = m.G1
	if cp == 0 {
		goto Q
	}
R:
	cq = m.G1
	aR = 0
	if base.B2i32(cq == aR)|base.B2i32(A == aR) != 0 {
		goto S
	}
T:
	cs = m.G1
	if cs == 0 {
		goto U
	}
V:
	ct = m.G1
	if ct == 0 {
		goto W
	}
	C = s
	D = t
g:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(A == 1) != 0 {
		goto X
	}
Y:
	cx = m.G1
	if cx == 0 {
		goto Z
	}
	aV = h
	au = C
	av = D
aa:
	cy = m.G1
	if cy == 0 {
		goto ab
	}
	ab = aV
ac:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(A == 2) != 0 {
		goto ad
	}
ae:
	cC = m.G1
	if cC == 0 {
		goto af
	}
	aW = ab
	aX = au
	aY = av
ag:
	cD = m.G1
	if cD == 0 {
		goto ah
	}
	aw = aW
ai:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(A == 3) != 0 {
		goto aj
	}
ak:
	cH = m.G1
	if cH == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cR = m.G1
	if cR == 1 {
		T = Y
		U = p
		V = ar
		W = 0
		goto c
	}
	o = aZ
	goto w
I:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 12
	cb = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(as)))
	cd = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(as)+8))
	h = cc
	z = ce
	aM = cd
	goto J
f:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = af
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ac
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = ad
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 12
	aZ = 0
	goto h
K:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	A = cl
	goto L
M:
	r = aM
	goto N
O:
	if r != 0 {
		C = z
		D = r
		goto g
	}
	if h&3 != 0 {
		C = z
		D = r
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if co&31 != 12 {
		C = z
		D = r
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aO = aN & -2
	aP = aO
	s = aN
	t = aO
	goto P
Q:
	at = aP
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 27717600 {
		goto V
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(at)+52))
	if aQ != 0 {
		at = aQ
		goto am
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn5139(m, t, 27717600)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		ac = h
		ad = s
		ae = t
		af = 0
		goto f
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aS = h + 20
	if s&1 == 0 {
		goto an
	}
	B = aS
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if aT&1 == 0 {
		aV = B
		au = s
		av = t
		goto aa
	}
	if aT&64 != 0 {
		aW = B
		aX = s
		aY = t
		goto ag
	}
	aZ = B
	goto h
an:
	cu = *(*int32)(unsafe.Add(a, uint32(aS)))
	B = cu
	goto ao
X:
	m.StepsLeft = b - 1
	Fn5140(m, h, 25269691)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cw = m.G1
	if cw == aU {
		ac = h
		ad = C
		ae = D
		af = aU
		goto f
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cz = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = cz
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5099(m, ab, 25238637, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ac = ab
		ad = au
		ae = av
		af = 2
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cE = *(*int32)(unsafe.Add(a, _consts[14]))
	aw = cE
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5099(m, aw, 25191881, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		ac = aw
		ad = aX
		ae = aY
		af = 3
		goto f
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	E = cT & 1
	goto y
z:
	a0 = cU
	goto A
B:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(q == 1) != 0 {
		goto ap
	}
	ah = E
aq:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(q == 2) != 0 {
		goto ar
	}
	c = ah
as:
	dU = m.G1
	if dU == 0 {
		goto at
	}
	az = p
au:
	dW = m.G1
	if dW == 0 {
		goto av
	}
	ao = az
aw:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(q == 3) != 0 {
		goto ax
	}
ay:
	aJ = ao
i:
	ee = m.G1
	if ee == 0 {
		goto az
	}
	bO = c
	bP = aJ
	goto C
ap:
	cW = m.G1
	if cW == 2 {
		goto aA
	}
	ag = Z
aB:
	c3 = m.G1
	c4 = m.G1
	if c4 == 2 {
		goto aC
	}
	a1 = 0
aD:
	if base.B2i32(c3 == 0)|base.B2i32(a1 == 0) != 0 {
		goto aE
	}
	a2 = ag
aF:
	dd = m.G1
	if dd == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a5 = 1
	do = m.G1
	if do == a5 {
		T = E
		U = p
		V = o
		W = a5
		goto c
	}
	ah = a4
	goto aq
aA:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	ag = c2
	goto aB
aH:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + a3
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = ag
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + a3
	a4 = 0
	goto j
aC:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	a1 = da
	goto aD
aE:
	m.StepsLeft = b - 1
	db = Fn7699(m, ag, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto aH
	}
	a2 = db
	goto aF
aG:
	a4 = a2
	goto j
ar:
	a6 = 0
	dq = m.G1
	if dq == 2 {
		goto aI
	}
	F = ah
	a8 = a6
aJ:
	dx = m.G1
	if dx == 2 {
		goto aK
	}
	a9 = a6
aL:
	dE = m.G1
	if dE == 0 {
		goto aM
	}
	ay = a8
aN:
	dG = m.G1
	ba = 0
	if base.B2i32(dG == ba)|base.B2i32(a9 == ba) != 0 {
		goto aO
	}
	bb = F
aP:
	dJ = m.G1
	if dJ == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dT = m.G1
	if dT == 1 {
		T = ah
		U = p
		V = o
		W = 2
		goto c
	}
	c = bd
	goto as
aI:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(a7)))
	dw = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	F = dv
	a8 = dw
	goto aJ
aR:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = F
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ay
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 8
	bd = 0
	goto k
aK:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	a9 = dD
	goto aL
aM:
	m.StepsLeft = b - 1
	dF = Fn7656(m, F)
	a = m.M
	b = m.StepsLeft
	ay = dF
	goto aN
aO:
	m.StepsLeft = b - 1
	dH = Fn9591(m, ay, F)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aR
	}
	bb = dH
	goto aP
aQ:
	bd = bb
	goto k
at:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	az = dV & 32
	goto au
av:
	if az == 0 {
		goto aS
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bu = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i&3 == bu {
		goto l
	}
	if l == 0 {
		goto l
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if d4 == 0 {
		goto aT
	}
	bv = 1
	N = l - bv
	bw = 0
	bx = base.B2i32(N != bw)
	O = i + bv
	if O&3 == bw {
		f = O
		g = N
		n = bx
		goto a
	}
	if N == 0 {
		f = O
		g = N
		n = bx
		goto a
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if d5 == 0 {
		x = O
		y = N
		goto d
	}
	by = 2
	P = l - by
	bz = 0
	bA = base.B2i32(P != bz)
	Q = i + by
	if Q&3 == bz {
		f = Q
		g = P
		n = bA
		goto a
	}
	if P == 0 {
		f = Q
		g = P
		n = bA
		goto a
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if d6 == 0 {
		x = Q
		y = P
		goto d
	}
	aE = 3
	R = l - aE
	bB = 0
	bC = base.B2i32(R != bB)
	S = i + aE
	if S&aE == bB {
		f = S
		g = R
		n = bC
		goto a
	}
	if R == 0 {
		f = S
		g = R
		n = bC
		goto a
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if d7 == 0 {
		x = S
		y = R
		goto d
	}
	bD = 4
	bE = l - bD
	f = i + bD
	g = bE
	n = base.B2i32(bE != 0)
a:
	if n == 0 {
		goto m
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if d8 == 0 {
		aH = f
		am = g
		goto n
	}
	if uint32(g) < 4 {
		aH = f
		am = g
		goto n
	}
	al = f
	aF = g
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(al)))
	bF = d9 ^ 0
	bG = -2139062144
	if (16843008-bF|bF)&bG != bG {
		x = al
		y = aF
		goto d
	}
	bH = 4
	bI = al + bH
	aG = aF - bH
	if 3 < uint32(aG) {
		al = bI
		aF = aG
		goto aU
	}
	aH = bI
	am = aG
n:
	if am == 0 {
		goto m
	}
	x = aH
	y = am
d:
	an = x
	bJ = y
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if 0 == ea {
		goto aW
	}
	bK = 1
	bL = bJ - bK
	if bL != 0 {
		an = an + bK
		bJ = bL
		goto aV
	}
m:
	aI = 0
aX:
	if aI == 0 {
		aJ = i
		goto i
	}
	bM = aI
	bN = i
aY:
	ao = bM - bN
	goto aw
aS:
	u = c + 16
	be = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u&3 == be {
		goto o
	}
	if j == 0 {
		goto o
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if dX == 0 {
		goto aZ
	}
	G = j - 1
	bf = 0
	bg = base.B2i32(G != bf)
	H = c + 17
	if H&3 == bf {
		d = H
		e = G
		k = bg
		goto b
	}
	if G == 0 {
		d = H
		e = G
		k = bg
		goto b
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dY == 0 {
		v = H
		w = G
		goto e
	}
	I = j - 2
	bh = 0
	bi = base.B2i32(I != bh)
	J = c + 18
	if J&3 == bh {
		d = J
		e = I
		k = bi
		goto b
	}
	if I == 0 {
		d = J
		e = I
		k = bi
		goto b
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dZ == 0 {
		v = J
		w = I
		goto e
	}
	bj = 3
	K = j - bj
	bk = 0
	bl = base.B2i32(K != bk)
	L = c + 19
	if L&bj == bk {
		d = L
		e = K
		k = bl
		goto b
	}
	if K == 0 {
		d = L
		e = K
		k = bl
		goto b
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if d0 == 0 {
		v = L
		w = K
		goto e
	}
	bm = j - 4
	d = c + 20
	e = bm
	k = base.B2i32(bm != 0)
b:
	if k == 0 {
		goto p
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if d1 == 0 {
		aC = d
		aj = e
		goto q
	}
	if uint32(e) < 4 {
		aC = d
		aj = e
		goto q
	}
	ai = d
	aA = e
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	bn = d2 ^ 0
	bo = -2139062144
	if (16843008-bn|bn)&bo != bo {
		v = ai
		w = aA
		goto e
	}
	bp = 4
	bq = ai + bp
	aB = aA - bp
	if 3 < uint32(aB) {
		ai = bq
		aA = aB
		goto a0
	}
	aC = bq
	aj = aB
q:
	if aj == 0 {
		goto p
	}
	v = aC
	w = aj
e:
	ak = v
	br = w
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if 0 == d3 {
		goto a2
	}
	bs = 1
	bt = br - bs
	if bt != 0 {
		ak = ak + bs
		br = bt
		goto a1
	}
p:
	aD = 0
a3:
	if aD != 0 {
		bM = aD
		bN = u
		goto aY
	}
	aJ = u
	goto i
o:
	d = u
	e = j
	k = base.B2i32(j != be)
	goto b
aZ:
	v = u
	w = j
	goto e
a2:
	aD = ak
	goto a3
l:
	f = i
	g = l
	n = base.B2i32(l != bu)
	goto a
aT:
	x = i
	y = l
	goto d
aW:
	aI = an
	goto aX
ax:
	m.StepsLeft = b - 1
	ec = Fn9557(m, c, ao)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		T = c
		U = ao
		V = o
		W = 3
		goto c
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(o)+108)) = c
	m.StepsLeft = b
	return Z
D:
	eg = *(*int32)(unsafe.Add(a, _consts[13]))
	aK = eg
	goto E
F:
	m.StepsLeft = b - 1
	Fn5099(m, aK, 25236252, 0)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		T = aK
		U = bP
		V = o
		W = 4
		goto c
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1953(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ab, ac, ad, ae, af, g, ag, ah, ai, aj, c, J, K, L, ak int32
	var al, am, an, ao, ap, aq, d, ar, as, N, O, u, v, e, at, w int32
	var P, au, x, y, av, Q, aw, ax, z, ay, az, aA, h, i, aB, A int32
	var aC, aD, R, aE, aF, aG, aH, j, k, aI, B, aJ, aK, aL, aM, aN int32
	var l, aO, aP, aQ, aR, C, n, S, T, aS, aT, aU, aV, aW, aX, aY int32
	var U, aZ, a0, D, V, E, F, a1, W, X, a2, a3, Y, a4, a5, a6 int32
	var a7, a8, a9, ba, o, bb, bc, bd, Z, be, G, bf, bg, bh, H, I int32
	var bi, aa, bj, bk, bl, p, q, r, s, bm, bn, bo, bp, bq, br, t int32
	var bs, bt, bu int32
	_ = bj
	f = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	c = l0
	J = f
	K = f
	L = f
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	d = f
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	u = J
	v = K
	e = L
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	x = u
	y = v
k:
	av = m.G1
	Q = 0
	if base.B2i32(av == Q)|base.B2i32(d == Q) != 0 {
		goto l
	}
	z = x
m:
	ay = m.G1
	if ay == 0 {
		goto n
	}
	h = z
	i = y
o:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
	R = h
q:
	aE = m.G1
	if aE == 0 {
		goto r
	}
	j = R
	k = i
s:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(d == 2) != 0 {
		goto t
	}
	G = j
u:
	bf = m.G1
	if bf == 0 {
		goto v
	}
	H = c
	I = G
w:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(d == 3) != 0 {
		goto x
	}
a:
	bl = m.G1
	if bl == 0 {
		goto y
	}
z:
	m.StepsLeft = b
	return
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = ag
	J = aj
	K = ah
	L = ai
	goto e
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = s
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = e
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 16
	m.StepsLeft = b
	return
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	d = aq
	goto g
h:
	as = m.G0
	N = as - 16
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = O
	v = base.B2i32(O == 2)
	e = N
	goto i
j:
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(u)+12))
	au = base.B2i32(P <= w)
	if P <= w {
		goto a
	}
	x = au
	y = w
	goto k
l:
	m.StepsLeft = b - 1
	aw = Fn1933(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		p = c
		q = x
		r = y
		s = 0
		goto b
	}
	z = aw
	goto m
n:
	az = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	aA = *(*int32)(unsafe.Add(a, _consts[15]))
	h = aA
	i = az
	goto o
p:
	A = 1
	m.StepsLeft = b - 1
	aC = Fn10915(m, i, h, A, e)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == A {
		p = c
		q = h
		r = i
		s = A
		goto b
	}
	R = aC
	goto q
r:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aF&128 == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[16]))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+80))
	j = aH
	k = aG
	goto s
t:
	B = 0
	aJ = m.G1
	if aJ == 2 {
		goto A
	}
	C = j
	n = k
	S = B
	T = B
B:
	aS = m.G1
	if aS == 2 {
		goto C
	}
	U = B
D:
	aZ = m.G1
	if aZ == 0 {
		goto E
	}
	E = S
	F = T
F:
	a1 = m.G1
	W = 0
	if base.B2i32(a1 == W)|base.B2i32(U == W) != 0 {
		goto G
	}
	Y = n
H:
	a4 = m.G1
	if a4 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	be = m.G1
	if be == 1 {
		p = c
		q = j
		r = k
		s = 2
		goto b
	}
	G = Z
	goto u
A:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	C = aO
	n = aP
	S = aR
	T = aQ
	goto B
J:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = X
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = E
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 16
	Z = 0
	goto c
C:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	U = aY
	goto D
E:
	a0 = m.G0
	D = a0 - 16
	m.G0 = D
	V = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = V
	E = V
	F = D
	goto F
G:
	X = 0
	m.StepsLeft = b - 1
	a2 = Fn10928(m, E, C, n, X)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto J
	}
	Y = a2
	goto H
I:
	m.G0 = F + 16
	Z = Y
	goto c
v:
	if G == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[16]))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+80))
	H = bh
	I = bg
	goto w
x:
	aa = 0
	m.StepsLeft = b - 1
	bj = Fn10915(m, H, I, aa, aa)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		p = H
		q = I
		r = k
		s = 3
		goto b
	}
	goto a
y:
	m.G0 = e + 16
	goto z
}
func Fn1961(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aY, aZ, a0, a1, a2, i, a3, a4, a5, a6, a7, j, c, L, ag int32
	var N, a8, a9, ba, bb, bc, bd, be, k, bf, bg, l, bh, bi, x, bj int32
	var ah, bk, bl, bm, bn, bo, ai, bp, bq, n, o, br, bs, bt, bu, bv int32
	var bw, bx, O, by, aj, bz, ak, al, bA, bB, P, bC, y, bD, bE, Q int32
	var bF, bG, am, bH, an, bI, ao, ap, aq, bJ, bK, bL, bM, bN, bO, ar int32
	var bP, bQ, bR, R, bS, as, bT, d, bU, at, z, p, bV, au, av, A int32
	var bW, B, bX, bY, bZ, b0, b1, e, b2, b3, b4, b5, b6, b7, S, q int32
	var T, aw, ax, ay, b8, b9, ca, cb, cc, cd, ce, U, cf, cg, az, aA int32
	var ch, V, f, W, ci, aB, cj, ck, r, cl, aC, aD, cm, cn, aE, X int32
	var Y, co, cp, aF, cq, aG, cr, aH, aI, aJ, cs, ct, cu, cv, cw, cx int32
	var g, cy, cz, cA, aK, aL, cB, s, cC, cD, C, cE, cF, cG, cH, cI int32
	var cJ, aM, cK, cL, t, u, cM, cN, cO, cP, cQ, cR, cS, Z, cT, aN int32
	var cU, aO, aP, cV, cW, aa, cX, D, cY, cZ, ab, c0, c1, aQ, c2, aR int32
	var c3, aS, aT, aU, c4, c5, c6, c7, c8, c9, aV, da, db, dc, ac, dd int32
	var aW, de, h, E, ad, df, dg, dh, di, F, ae, af, dj, dk, dl, aX int32
	var dm, G, H, I, J, K, dn, do, dp, dq, dr, ds, v, dt, du, dv int32
	w = 0
	aY = m.G1
	if aY == 2 {
		goto i
	}
	j = l0
	c = l1
	L = w
	ag = w
	N = w
j:
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	k = w
l:
	bf = m.G1
	if bf == 0 {
		goto m
	}
	l = ag
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
	x = j
p:
	bj = m.G1
	ah = 0
	if base.B2i32(bj == ah)|base.B2i32(k == ah) != 0 {
		goto q
	}
	as = x
r:
	bT = m.G1
	if bT == 0 {
		goto s
	}
	d = as
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
	z = L
	p = N
v:
	bV = m.G1
	if bV == 0 {
		goto w
	}
	A = z
x:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	s = c
z:
	cC = m.G1
	if cC == 0 {
		goto A
	}
	C = d
B:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	aW = C
D:
	de = m.G1
	if de == 0 {
		goto E
	}
	h = aW
	E = s
	ad = A
d:
	df = m.G1
	if df == 0 {
		goto F
	}
	F = h
	ae = ad
	af = p
G:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
	aX = F
I:
	dm = m.G1
	if dm == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 20
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = a3
	c = a7
	L = a4
	ag = a5
	N = a6
	goto j
a:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = K
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(v))) = G
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = J
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 20
	m.StepsLeft = b
	return 0
k:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	k = be
	goto l
m:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+136))
	l = bg
	goto n
o:
	if l != 0 {
		d = j
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)+132))
	x = bi
	goto p
q:
	bk = m.G1
	if bk == 2 {
		goto K
	}
	n = c
	o = x
L:
	br = m.G1
	if br == 2 {
		goto M
	}
	O = 0
N:
	by = m.G1
	if o != 0 {
		goto O
	}
	aj = 1
P:
	if aj != 0 {
		goto Q
	}
	y = n
R:
	bD = m.G1
	if bD == 0 {
		goto S
	}
	Q = o
T:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(O == 1) != 0 {
		goto U
	}
	an = y
V:
	bI = m.G1
	if bI == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bS = m.G1
	if bS == 1 {
		G = x
		H = c
		I = L
		J = N
		K = 0
		goto a
	}
	as = R
	goto r
K:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	bq = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	n = bp
	o = bq
	goto L
e:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aq
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ao
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 8
	R = 0
	goto b
M:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	O = bx
	goto N
O:
	aj = by
	goto P
Q:
	bz = m.G1
	ak = 0
	if base.B2i32(bz == ak)|base.B2i32(O == ak) != 0 {
		goto X
	}
	P = n
Y:
	bC = m.G1
	if bC == 0 {
		goto Z
	}
	y = P
	goto R
X:
	al = 0
	m.StepsLeft = b - 1
	bA = Fn4656(m, n, al)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		ao = n
		ap = o
		aq = al
		goto e
	}
	P = bA
	goto Y
Z:
	R = P
	goto b
S:
	bE = *(*int32)(unsafe.Add(a, uint32(o+68)))
	Q = bE & 16777215
	goto T
U:
	m.StepsLeft = b - 1
	bG = Fn4656(m, y, Q)
	a = m.M
	b = m.StepsLeft
	am = 1
	bH = m.G1
	if bH == am {
		ao = y
		ap = Q
		aq = am
		goto e
	}
	an = bG
	goto V
W:
	R = an
	goto b
s:
	m.StepsLeft = b
	return c
u:
	at = *(*int32)(unsafe.Add(a, uint32(d)+140))
	z = base.B2i32(at == 0)
	p = at
	goto v
w:
	if z != 0 {
		h = d
		E = c
		ad = z
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l+71))))
	av = base.B2i32(au&1 == 0)
	if au&1 == 0 {
		h = d
		E = c
		ad = av
		goto d
	}
	A = av
	goto x
y:
	B = 0
	bX = m.G1
	if bX == 2 {
		goto aa
	}
	S = p
	q = c
	T = 131072
	aw = B
	ax = B
	ay = B
ab:
	b8 = m.G1
	if b8 == 2 {
		goto ac
	}
	U = B
ad:
	cf = m.G1
	if cf == 0 {
		goto ae
	}
	V = aw
	f = ax
	W = ay
af:
	ci = m.G1
	aB = 0
	if base.B2i32(ci == aB)|base.B2i32(U == aB) != 0 {
		goto ag
	}
	r = q
ah:
	cl = m.G1
	if cl == 0 {
		goto ai
	}
	X = r
	Y = V
aj:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(U == 1) != 0 {
		goto ak
	}
	aG = X
al:
	cr = m.G1
	if cr == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aL = 1
	cB = m.G1
	if cB == aL {
		G = d
		H = c
		I = A
		J = p
		K = aL
		goto a
	}
	s = aK
	goto z
aa:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 24
	b1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = b2
	q = b7
	T = b3
	aw = b4
	ax = b5
	ay = b6
	goto ab
g:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aJ
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = W
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 24
	aK = 0
	goto f
ac:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	U = ce
	goto ad
ae:
	cg = m.G0
	az = cg - 16
	m.G0 = az
	aA = q + 12
	ch = *(*int32)(unsafe.Add(a, uint32(aA)))
	V = aA
	f = az
	W = ch
	goto af
ag:
	m.StepsLeft = b - 1
	cj = Fn9608(m, q)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		aH = q
		aI = V
		aJ = 0
		goto g
	}
	r = cj
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	aC = r + 16
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	cm = base.B2i32(aD&32 == 0)
	if aD&32 == 0 {
		goto an
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = cn
ao:
	X = cm
	Y = aE
	goto aj
an:
	aE = aC
	goto ao
ak:
	m.StepsLeft = b - 1
	cp = Fn10551(m, S, Y, W, 2, T)
	a = m.M
	b = m.StepsLeft
	aF = 1
	cq = m.G1
	if cq == aF {
		aH = X
		aI = Y
		aJ = aF
		goto g
	}
	aG = cp
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	m.G0 = f + 16
	aK = aG
	goto f
A:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+132))
	C = cD
	goto B
C:
	cF = m.G1
	if cF == 2 {
		goto ap
	}
	t = s
	u = C
aq:
	cM = m.G1
	if cM == 2 {
		goto ar
	}
	Z = 0
as:
	cT = m.G1
	if u != 0 {
		goto at
	}
	aN = 1
au:
	if aN != 0 {
		goto av
	}
	D = t
aw:
	cY = m.G1
	if cY == 0 {
		goto ax
	}
	ab = u
ay:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(Z == 1) != 0 {
		goto az
	}
	aR = D
aA:
	c3 = m.G1
	if c3 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dd = m.G1
	if dd == 1 {
		G = C
		H = s
		I = A
		J = p
		K = 2
		goto a
	}
	aW = ac
	goto D
ap:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 8
	cJ = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aM)))
	cL = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	t = cK
	u = cL
	goto aq
h:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = aU
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aT
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 8
	ac = 0
	goto c
ar:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	Z = cS
	goto as
at:
	aN = cT
	goto au
av:
	cU = m.G1
	aO = 0
	if base.B2i32(cU == aO)|base.B2i32(Z == aO) != 0 {
		goto aC
	}
	aa = t
aD:
	cX = m.G1
	if cX == 0 {
		goto aE
	}
	D = aa
	goto aw
aC:
	aP = 0
	m.StepsLeft = b - 1
	cV = Fn4656(m, t, aP)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		aS = t
		aT = u
		aU = aP
		goto h
	}
	aa = cV
	goto aD
aE:
	ac = aa
	goto c
ax:
	cZ = *(*int32)(unsafe.Add(a, uint32(u+68)))
	ab = cZ & 16777215
	goto ay
az:
	m.StepsLeft = b - 1
	c1 = Fn4656(m, D, ab)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	c2 = m.G1
	if c2 == aQ {
		aS = D
		aT = ab
		aU = aQ
		goto h
	}
	aR = c1
	goto aA
aB:
	ac = aR
	goto c
E:
	m.StepsLeft = b
	return s
F:
	dg = *(*int32)(unsafe.Add(a, uint32(h)+132))
	dh = *(*int32)(unsafe.Add(a, uint32(h)+116))
	di = *(*int32)(unsafe.Add(a, uint32(h)+144))
	F = di
	ae = dh
	af = dg
	goto G
H:
	m.StepsLeft = b - 1
	dk = Fn9590(m, E, l, af, ae, F)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		G = F
		H = E
		I = ae
		J = af
		K = 3
		goto a
	}
	aX = dk
	goto I
J:
	m.StepsLeft = b
	return aX
}
func Fn2015(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, at, au, av, aw, ax, i, ay, az, aA, aB, c, N, v, O, aC int32
	var aD, aE, aF, aG, aH, aI, w, aJ, x, j, P, y, aK, Q, k, aL int32
	var R, S, T, aM, U, V, l, z, n, aN, W, aO, aP, d, aQ, A int32
	var o, B, X, C, D, p, Y, E, Z, aR, q, aa, aS, r, aT, aU int32
	var aV, aW, aX, e, aY, aZ, a0, a1, a2, F, G, f, ab, ac, a3, a4 int32
	var a5, a6, a7, a8, a9, H, ba, bb, I, ad, bc, J, ae, s, bd, be int32
	var t, bf, af, ag, bg, bh, K, bi, bj, bk, bl, L, bm, bn, ah, bo int32
	var ai, bp, aj, ak, al, bq, br, bs, bt, bu, bv, g, bw, bx, by, am int32
	var an, bz, ao, bA, ap, aq, ar, as, bB, bC, bD, bE, bF, bG, u, bH int32
	var bI, bJ int32
	h = 0
	at = m.G1
	if at == 2 {
		goto d
	}
	c = l0
	N = h
	v = h
	O = h
e:
	aC = m.G1
	if aC == 2 {
		goto f
	}
	w = h
g:
	aJ = m.G1
	if aJ == 0 {
		goto h
	}
	l = N
	z = v
	n = O
i:
	aN = m.G1
	W = 0
	if base.B2i32(aN == W)|base.B2i32(w == W) != 0 {
		goto j
	}
	d = z
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	q = c
	aa = l
m:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(w == 1) != 0 {
		goto n
	}
	ao = q
o:
	bA = m.G1
	if bA == 0 {
		goto p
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
	i = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = ay
	N = aB
	v = aA
	O = az
	goto e
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = as
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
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
	w = aI
	goto g
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j = c + 8
	if x == j {
		goto q
	}
	P = 0
	y = x
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Q = base.B2i32(aK != 0) + P
	k = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aL = base.B2i32(j != k)
	if j != k {
		P = Q
		y = k
		goto r
	}
	R = Q
	S = k
	T = aL
s:
	aM = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = 0
	V = R + base.B2i32(aM != U)
	if V == U {
		goto t
	}
	l = V<<2 + 4
	z = T
	n = j
	goto i
q:
	R = 0
	S = x
	T = v
	goto s
t:
	m.StepsLeft = b
	return 2
j:
	m.StepsLeft = b - 1
	aO = Fn5838(m, l)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		ap = c
		aq = l
		ar = z
		as = 0
		goto a
	}
	d = aO
	goto k
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if A == n {
		goto u
	}
	o = 0
	B = A
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if X != 0 {
		goto w
	}
	C = o
x:
	D = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if n != D {
		o = C
		B = D
		goto v
	}
	p = C
	Y = D
y:
	E = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if E != 0 {
		goto z
	}
	Z = p
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	aR = *(*int32)(unsafe.Add(a, _consts[18]))
	q = aR
	aa = E
	goto m
u:
	p = 0
	Y = A
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(d+4+o<<2))) = X
	C = o + 1
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(d+p<<2)+4)) = E
	Z = p + 1
	goto A
n:
	r = 0
	aT = m.G1
	if aT == 2 {
		goto B
	}
	F = q
	G = d
	f = 27717668
	ab = r
	ac = r
C:
	a3 = m.G1
	if a3 == 2 {
		goto D
	}
	H = r
E:
	ba = m.G1
	if ba == 0 {
		goto F
	}
	J = ab
	ae = r
	s = ac
G:
	bd = m.G1
	if bd == 0 {
		goto H
	}
	t = F
I:
	bf = m.G1
	af = 0
	if base.B2i32(bf == af)|base.B2i32(H == af) != 0 {
		goto J
	}
K:
	bh = m.G1
	if bh == 0 {
		goto L
	}
	K = t
M:
	bi = m.G1
	if bi == 0 {
		goto N
	}
	L = s
O:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(H == 1) != 0 {
		goto P
	}
	ai = f
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	an = 1
	bz = m.G1
	if bz == an {
		ap = q
		aq = aa
		ar = d
		as = an
		goto a
	}
	ao = am
	goto o
B:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = aY
	G = aZ
	f = a0
	ab = a2
	ac = a1
	goto C
c:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = al
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
	am = 0
	goto b
D:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	H = a9
	goto E
F:
	bb = m.G0
	I = bb - 16
	m.G0 = I
	m.StepsLeft = b - 1
	ad = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ad
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f+60))))
	J = I
	ae = base.B2i32(bc&2 == 0)
	s = ad
	goto G
H:
	if ae != 0 {
		K = F
		goto M
	}
	be = *(*int32)(unsafe.Add(a, _consts[5]))
	t = be
	goto I
J:
	ag = 0
	m.StepsLeft = b - 1
	Fn5099(m, t, 25300755, ag)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		aj = t
		ak = s
		al = ag
		goto c
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bj = *(*int32)(unsafe.Add(a, uint32(s+28)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+328)))
	L = bl
	goto O
P:
	m.StepsLeft = b - 1
	bn = Fn5673(m, L, K, 0, G, f, 24)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bo = m.G1
	if bo == ah {
		aj = K
		ak = L
		al = ah
		goto c
	}
	ai = bn
	goto Q
R:
	m.G0 = J + 16
	am = ai
	goto b
p:
	m.StepsLeft = b
	return ao
}
func Fn2057(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, C, D, E, F, G, f, H, I, J, K, L, b, e, q, r int32
	var s, N, O, P, Q, R, S, T, l, U, V, n, t, W, g, c int32
	var k, X, u, Y, v, Z, aa, ab, ac, ad, ae, w, x, af, o, ag int32
	var ah, y, ai, aj, z, p, h, ak, A, al, am, an, B, ao, ap, aq int32
	var ar, as, at, i, au, av, aw int32
	j = 0
	C = m.G1
	if C == 2 {
		goto d
	}
	b = l0
	e = l1
	q = j
	r = j
	s = j
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	l = j
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	g = q
	c = r
	k = s
i:
	X = m.G1
	if k != 0 {
		goto j
	}
	u = 1
k:
	if u != 0 {
		goto l
	}
m:
	ab = m.G1
	ac = m.G1
	if ac != 0 {
		goto n
	}
	if c == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = base.B2i32(uint32(c) <= uint32(ad-ae))
o:
	if w != 0 {
		goto p
	}
	x = 1
q:
	if x != 0 {
		goto r
	}
s:
	ah = m.G1
	if ah == 0 {
		goto t
	}
a:
	an = m.G1
	if an == 0 {
		goto u
	}
v:
	m.StepsLeft = d
	return
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 20
	G = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b = H
	e = I
	q = L
	r = J
	s = K
	goto e
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = B
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 20
	m.StepsLeft = d
	return
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	l = T
	goto g
h:
	V = m.G0
	n = V - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g = n
	c = t
	k = base.B2i32(uint32(t) <= uint32(W))
	goto i
j:
	u = X
	goto k
l:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(l == v) != 0 {
		goto w
	}
x:
	aa = m.G1
	if aa == 0 {
		goto a
	}
	goto m
w:
	m.StepsLeft = d - 1
	Fn2008(m, b, e)
	a = m.M
	d = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		B = 0
		goto b
	}
	goto x
n:
	w = k
	goto o
p:
	x = ab
	goto q
r:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
z:
	goto s
y:
	o = 1
	m.StepsLeft = d - 1
	Fn2010(m, b, 0, c, o)
	a = m.M
	d = m.StepsLeft
	ag = m.G1
	if ag == o {
		B = o
		goto b
	}
	goto z
t:
	y = e + 16
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ai&32 != 0 {
		goto A
	}
	z = y
B:
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(p) < uint32(c) {
		goto C
	}
	h = c
D:
	if h != 0 {
		goto E
	}
F:
	if uint32(c) <= uint32(p) {
		goto c
	}
	A = c - h
	if A == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, al+h, int32(0), A)
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + am
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	goto a
A:
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aj
	goto B
C:
	h = p
	goto D
E:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, ak, z, h)
	goto F
u:
	m.G0 = g + 16
	goto v
}
func Fn2072(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, P, Q, R, S, T, g, U, V, W, X, Y, c, x, h, i int32
	var D, Z, aa, ab, ac, ad, ae, af, j, ag, d, ah, ai, E, F, y int32
	var e, f, aj, q, z, A, ak, G, al, am, H, an, I, B, J, r int32
	var ao, K, ap, aq, k, l, n, ar, as, at, L, N, O, au, av, C int32
	var aw, ax, ay, s, t, u, v, w, az, aA, aB, aC, aD, aE, o, aF int32
	var aG, aH int32
	p = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	c = l0
	x = l1
	h = p
	i = p
	D = p
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	j = p
f:
	ag = m.G1
	if ag != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	y = h
	e = i
	f = d
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	A = y
l:
	ak = m.G1
	G = 0
	if base.B2i32(ak == G)|base.B2i32(j == G) != 0 {
		goto m
	}
n:
	am = m.G1
	if am == 0 {
		goto o
	}
	H = A
p:
	an = m.G1
	if an == 0 {
		goto q
	}
	r = H
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	aq = m.G1
	if aq == 0 {
		goto u
	}
	k = r
	l = e
	n = f
b:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	at = m.G1
	if at == 0 {
		goto x
	}
	L = k
	N = l
	O = n
y:
	au = m.G1
	if au == 0 {
		goto z
	}
	C = c
A:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	ay = m.G1
	if ay == 0 {
		goto D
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
	g = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = U
	x = V
	h = W
	i = Y
	D = X
	goto d
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = w
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(o))) = s
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = u
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 20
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
	d = D
	goto h
i:
	if d != 0 {
		k = h
		l = i
		n = d
		goto b
	}
	if c&3 != 0 {
		k = h
		l = i
		n = d
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai&31 != 12 {
		k = h
		l = i
		n = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = E & -2
	y = F
	e = E
	f = F
	goto j
k:
	q = y
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 27717860 {
		H = q
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if z != 0 {
		q = z
		goto E
	}
	A = z
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, f, 27717860)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		s = c
		t = A
		u = e
		v = f
		w = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = c + 20
	if e&1 == 0 {
		goto F
	}
	J = I
G:
	r = J
	goto r
F:
	B = *(*int32)(unsafe.Add(a, uint32(I)))
	if B == 0 {
		L = B
		N = e
		O = f
		goto y
	}
	J = B
	goto G
s:
	m.StepsLeft = b - 1
	Fn2047(m, r, x)
	a = m.M
	b = m.StepsLeft
	K = 1
	ap = m.G1
	if ap == K {
		s = c
		t = r
		u = e
		v = f
		w = K
		goto a
	}
	goto t
u:
	m.StepsLeft = b
	return c
v:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25218153)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		s = c
		t = k
		u = l
		v = n
		w = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	C = av
	goto A
B:
	m.StepsLeft = b - 1
	Fn5099(m, C, 25186872, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		s = C
		t = L
		u = N
		v = O
		w = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2091(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ah, ai, aj, ak, al, y, am, an, ao, c, i, G, ap, aq, ar int32
	var as, at, au, av, j, aw, d, ax, ay, H, I, J, e, f, az, z int32
	var K, aA, L, aB, aC, aD, N, A, o, B, aE, aF, O, P, Q, R int32
	var p, aG, aH, S, q, T, r, aI, U, aJ, aK, aL, aM, aN, V, aO int32
	var aP, s, W, aQ, aR, aS, aT, aU, aV, aW, X, aX, aY, t, aZ, Y int32
	var C, a0, a1, g, a2, Z, a3, aa, a4, a5, a6, a7, a8, a9, ab, ba int32
	var bb, bc, ac, ad, bd, D, be, h, k, l, bf, bg, bh, ae, af, ag int32
	var bi, bj, E, bk, bl, bm, u, v, w, x, bn, bo, bp, bq, br, bs int32
	var F, bt, bu, bv int32
	n = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	c = l0
	i = n
	G = n
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	j = n
g:
	aw = m.G1
	if aw != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	J = n
	e = i
	f = d
k:
	az = m.G1
	if az == 0 {
		goto l
	}
m:
	aA = m.G1
	L = 0
	if base.B2i32(aA == L)|base.B2i32(j == L) != 0 {
		goto n
	}
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
q:
	aD = m.G1
	if aD == 0 {
		goto r
	}
	r = c
s:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	D = r
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	h = D
	k = e
	l = f
b:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	bh = m.G1
	if bh == 0 {
		goto y
	}
	ae = h
	af = k
	ag = l
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	E = ae
B:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	bm = m.G1
	if bm == 0 {
		goto E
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
	y = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	an = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c = am
	i = ao
	G = an
	goto e
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = x
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(F))) = u
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = v
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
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
	j = av
	goto g
h:
	d = G
	goto i
j:
	if d != 0 {
		h = c
		k = i
		l = d
		goto b
	}
	if c&3 != 0 {
		h = c
		k = i
		l = d
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 != 12 {
		h = c
		k = i
		l = d
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = H & -2
	J = I
	e = H
	f = I
	goto k
l:
	z = J
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 27717860 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if K != 0 {
		z = K
		goto F
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn5139(m, f, 27717860)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		u = c
		v = e
		w = f
		x = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	N = c + 20
	if e&1 == 0 {
		goto G
	}
	o = N
H:
	B = *(*int32)(unsafe.Add(a, uint32(o)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	O = aE - aF
	P = o + 8
	if P != B {
		goto I
	}
	q = O
J:
	if uint32(q) <= 1073741823 {
		goto K
	}
	r = q
	goto s
G:
	A = *(*int32)(unsafe.Add(a, uint32(N)))
	if A == 0 {
		ae = A
		af = e
		ag = f
		goto z
	}
	o = A
	goto H
I:
	Q = B
	R = O
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	S = aG - aH + R
	if P != p {
		Q = p
		R = S
		goto L
	}
	q = S
	goto J
K:
	T = 1
	m.StepsLeft = b
	return q<<(uint(T)%32) | T
t:
	U = 0
	aJ = m.G1
	if aJ == 2 {
		goto M
	}
	s = r
	W = U
N:
	aQ = m.G1
	if aQ == 2 {
		goto O
	}
	X = U
P:
	aX = m.G1
	if aX == 0 {
		goto Q
	}
	t = W
R:
	aZ = m.G1
	Y = 0
	if base.B2i32(aZ == Y)|base.B2i32(X == Y) != 0 {
		goto S
	}
	g = t
T:
	a2 = m.G1
	if a2 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = 1
	bd = m.G1
	if bd == ad {
		u = r
		v = e
		w = f
		x = ad
		goto a
	}
	D = ac
	goto u
M:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 8
	aN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	aP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	s = aO
	W = aP
	goto N
V:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = s
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = t
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	ac = 0
	goto c
O:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	X = aW
	goto P
Q:
	aY = *(*int32)(unsafe.Add(a, _consts[19]))
	t = aY
	goto R
S:
	C = 1
	m.StepsLeft = b - 1
	a0 = Fn4236(m, t, C, C)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == C {
		goto V
	}
	g = a0
	goto T
U:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if Z&16384 != 0 {
		goto W
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = s
	aa = 1
X:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aa
	ac = g
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(g))) = Z&-16744449 | 32768
	aa = s
	goto X
v:
	m.StepsLeft = b
	return D
w:
	m.StepsLeft = b - 1
	Fn5140(m, h, 25218153)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		u = h
		v = k
		w = l
		x = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	E = bj
	goto B
C:
	m.StepsLeft = b - 1
	Fn5099(m, E, 25186872, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		u = E
		v = af
		w = ag
		x = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2102(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, C, D, E, F, G, f, H, I, J, K, L, b, e, q, r int32
	var s, N, O, P, Q, R, S, T, l, U, V, n, t, W, g, c int32
	var k, X, u, Y, v, Z, aa, ab, ac, ad, ae, w, x, af, o, ag int32
	var ah, y, ai, aj, z, p, h, ak, A, al, am, an, B, ao, ap, aq int32
	var ar, as, at, i, au, av, aw int32
	j = 0
	C = m.G1
	if C == 2 {
		goto d
	}
	b = l0
	e = l1
	q = j
	r = j
	s = j
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	l = j
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	g = q
	c = r
	k = s
i:
	X = m.G1
	if k != 0 {
		goto j
	}
	u = 1
k:
	if u != 0 {
		goto l
	}
m:
	ab = m.G1
	ac = m.G1
	if ac != 0 {
		goto n
	}
	if c == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = base.B2i32(uint32(c) <= uint32(ad-ae))
o:
	if w != 0 {
		goto p
	}
	x = 1
q:
	if x != 0 {
		goto r
	}
s:
	ah = m.G1
	if ah == 0 {
		goto t
	}
a:
	an = m.G1
	if an == 0 {
		goto u
	}
v:
	m.StepsLeft = d
	return
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 20
	G = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b = H
	e = I
	q = L
	r = J
	s = K
	goto e
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = B
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 20
	m.StepsLeft = d
	return
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	l = T
	goto g
h:
	V = m.G0
	n = V - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g = n
	c = t
	k = base.B2i32(uint32(t) <= uint32(W))
	goto i
j:
	u = X
	goto k
l:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(l == v) != 0 {
		goto w
	}
x:
	aa = m.G1
	if aa == 0 {
		goto a
	}
	goto m
w:
	m.StepsLeft = d - 1
	Fn2008(m, b, e)
	a = m.M
	d = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		B = 0
		goto b
	}
	goto x
n:
	w = k
	goto o
p:
	x = ab
	goto q
r:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
z:
	goto s
y:
	o = 1
	m.StepsLeft = d - 1
	Fn2010(m, b, 0, c, o)
	a = m.M
	d = m.StepsLeft
	ag = m.G1
	if ag == o {
		B = o
		goto b
	}
	goto z
t:
	y = e + 16
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ai&32 != 0 {
		goto A
	}
	z = y
B:
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(p) < uint32(c) {
		goto C
	}
	h = c
D:
	if h != 0 {
		goto E
	}
F:
	if uint32(c) <= uint32(p) {
		goto c
	}
	A = c - h
	if A == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, al+h, int32(0), A)
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + am
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	goto a
A:
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aj
	goto B
C:
	h = p
	goto D
E:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, ak, z, h)
	goto F
u:
	m.G0 = g + 16
	goto v
}
func Fn2332(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, G, H, I, J, K, f, L, N, O, P, Q, i, n, t, u int32
	var v, R, S, T, U, V, W, X, w, Y, Z, x, aa, y, o, p int32
	var d, ab, ac, j, q, ad, z, ae, af, A, ag, B, e, C, k, D int32
	var ah, r, l, ai, s, E, aj, F, c, ak, al, am, an, ao, ap, aq int32
	var g, ar, as, at int32
	var au, av, aw, ax int64
	h = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	i = l0
	n = l1
	t = h
	u = h
	v = h
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	w = h
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	o = t
	p = u
	d = v
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
	j = o
	q = p
i:
	ad = m.G1
	z = 0
	if base.B2i32(ad == z)|base.B2i32(w == z) != 0 {
		goto j
	}
	A = i
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
	F = j
m:
	c = F
a:
	ak = m.G1
	if ak == 0 {
		goto n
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
	f = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	i = L
	n = N
	t = O
	u = Q
	v = P
	goto c
o:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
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
	w = X
	goto e
f:
	Z = m.G0
	x = Z - 144
	m.G0 = x
	aa = *(*int32)(unsafe.Add(a, _consts[20]))
	y = 0
	o = y
	p = base.B2i32(aa == y)
	d = x
	goto g
h:
	if p != 0 {
		c = o
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[21]))
	j = 0
	q = ac
	goto i
j:
	m.StepsLeft = b - 1
	ae = m.T0[q].(func(*base.Module, int32, int32) int32)(m, i, d)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto o
	}
	A = ae
	goto k
l:
	if A != 0 {
		c = j
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[20]))
	if B == 0 {
		goto p
	}
	au = *(*int64)(unsafe.Add(a, uint32(d)+8))
	av = *(*int64)(unsafe.Add(a, uint32(d)))
	e = B
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int64)(unsafe.Add(a, uint32(e)))
	if aw == av {
		goto r
	}
s:
	C = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if C != 0 {
		e = C
		goto q
	}
	c = 0
	goto a
p:
	c = 0
	goto a
t:
	k = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if k == 0 {
		goto u
	}
	D = n & 3
	ah = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if D == ah {
		goto v
	}
	r = k
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if l != 0 {
		goto x
	}
	c = 0
	goto a
r:
	ax = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if au == ax {
		goto t
	}
	goto s
u:
	c = 0
	goto a
v:
	s = k
	E = e + 32
y:
	aj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = aj
	F = s
	goto m
z:
	s = l
	E = r + 8
	goto y
x:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if D != ai {
		r = l
		goto w
	}
	goto z
n:
	m.G0 = d + 144
	m.StepsLeft = b
	return c
}
func Fn2480(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var B, bK, bL, bM, bN, bO, q, bP, bQ, bR, bS, bT, f, i, aL, aj int32
	var r, bU, bV, bW, bX, bY, bZ, b0, s, b1, C, b2, j, b3, aM, aN int32
	var b4, aO, t, b5, b6, b7, b8, b9, u, ca, cb, cc, cd, ce, b, aP int32
	var aQ, ak, D, cf, cg, ch, ci, cj, ck, cl, al, cm, aR, g, E, cn int32
	var co, k, F, cp, am, cq, aS, aT, aU, G, H, cr, aV, aW, cs, ct int32
	var an, cu, aX, cv, cw, cx, cy, aY, cz, aZ, a0, I, J, ao, ap, cA int32
	var cB, cC, K, a1, a2, aq, cD, a3, cE, cF, cG, ar, cH, cI, a4, a5 int32
	var cJ, a6, a7, a8, a9, ba, cK, cL, cM, cN, cO, cP, v, cQ, cR, cS int32
	var l, cT, as, cU, w, L, N, cV, bb, O, cW, bc, cX, cY, bd, n int32
	var at, au, P, cZ, x, c0, c1, c2, c3, c4, y, c5, c6, c7, c8, c9 int32
	var c, be, bf, av, Q, da, db, dc, dd, de, df, dg, aw, dh, bg, h int32
	var R, di, dj, o, S, dk, ax, dl, bh, bi, bj, T, U, dm, bk, bl int32
	var dn, do, ay, dp, bm, dq, dr, ds, dt, bn, du, bo, bp, V, W, az int32
	var aA, dv, dw, dx, X, bq, br, aB, dy, bs, dz, dA, dB, aC, dC, dD int32
	var bt, bu, dE, bv, bw, bx, by, bz, dF, dG, dH, dI, dJ, dK, z, dL int32
	var dM, dN, p, dO, aD, dP, dQ, dR, Y, Z, dS, aE, dT, aF, dU, aG int32
	var dV, dW, dX, dY, dZ, bA, d0, d1, e, aa, d2, d3, d4, d5, d6, d7 int32
	var d8, bB, d9, ea, ab, bC, eb, ec, bD, ac, ed, bE, ee, aH, aI, aJ int32
	var ef, bF, eg, eh, bG, ei, ej, ek, el, em, en, eo, ep, bH, eq, er int32
	var es, aK, et, bI, bJ, eu, ad, ae, af, ag, ah, ai, ev, ew, ex, ey int32
	var ez, eA, A, eB, eC, eD int32
	B = 0
	bK = m.G1
	if bK == 2 {
		goto k
	}
	f = l0
	i = l1
	aL = B
	aj = B
	r = B
l:
	bU = m.G1
	if bU == 2 {
		goto m
	}
	s = B
n:
	b1 = m.G1
	if b1 != 0 {
		goto o
	}
	C = base.B2i32(f == 0)
p:
	b2 = m.G1
	if C|b2 == 0 {
		goto q
	}
	b4 = m.G1
	aO = 0
	if base.B2i32(b4 == aO)|base.B2i32(s == aO) != 0 {
		goto r
	}
	as = f
s:
	cU = m.G1
	if cU == 0 {
		goto t
	}
	w = as
	L = C
	N = aj
e:
	cV = m.G1
	if cV == 0 {
		goto u
	}
	O = i
v:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(s == 1) != 0 {
		goto w
	}
x:
	cY = m.G1
	if cY != 0 {
		goto y
	}
	bd = 27723208
z:
	n = w
	at = L
	au = N
	P = bd
A:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(s == 2) != 0 {
		goto B
	}
	aD = r
C:
	dP = m.G1
	if dP == 0 {
		goto D
	}
	Y = P
	Z = au
E:
	dS = m.G1
	if dS|Z == 0 {
		goto F
	}
	aF = at
G:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(s == 3) != 0 {
		goto H
	}
	bI = aF
I:
	bJ = bI
J:
	eu = m.G1
	if eu == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 20
	bO = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = bP
	i = bT
	aL = bQ
	aj = bR
	r = bS
	goto l
c:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ai
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ad
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ah
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 20
	m.StepsLeft = d
	return 0
m:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	s = b0
	goto n
o:
	C = aL
	goto p
q:
	j = *(*int32)(unsafe.Add(a, uint32(f)+120))
	b3 = base.B2i32(j == 0)
	if j == 0 {
		w = f
		L = j
		N = b3
		goto e
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(f)+144)))
	aN = base.B2i32(uint32(aM) <= uint32(i))
	if uint32(aM) <= uint32(i) {
		w = f
		L = j
		N = aN
		goto e
	}
	n = f
	at = j
	au = aN
	P = j + i*40
	goto A
r:
	t = 0
	b5 = m.G1
	if b5 == 2 {
		goto L
	}
	b = 27723208
	aP = t
	aQ = t
	ak = t
	D = t
M:
	cf = m.G1
	if cf == 2 {
		goto N
	}
	al = t
O:
	cm = m.G1
	if cm == 0 {
		goto P
	}
	g = aP
	E = aQ
Q:
	cn = m.G1
	if cn == 0 {
		goto R
	}
	k = E
	F = ak
S:
	cp = m.G1
	if cp == 0 {
		goto T
	}
	G = F
	H = D
U:
	cr = m.G1
	aV = 0
	if base.B2i32(cr == aV)|base.B2i32(al == aV) != 0 {
		goto V
	}
	an = g
W:
	cu = m.G1
	if cu == 0 {
		goto X
	}
	aZ = an
	a0 = k
Y:
	I = aZ
	J = a0
	ao = G
	ap = H
f:
	cA = m.G1
	if cA == 0 {
		goto Z
	}
	K = I
	a1 = J
	a2 = ao
	aq = ap
aa:
	cD = m.G1
	if cD == 0 {
		goto ab
	}
ac:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(al == 1) != 0 {
		goto ad
	}
	a4 = aq
ae:
	a5 = a4
af:
	cJ = m.G1
	if cJ == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cT = m.G1
	if cT == 1 {
		ad = f
		ae = i
		af = C
		ag = aj
		ah = r
		ai = 0
		goto c
	}
	as = l
	goto s
L:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 20
	b9 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	cb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b = ca
	aP = ce
	aQ = cb
	ak = cc
	D = cd
	goto M
g:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = ba
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(v))) = b
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = a9
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 20
	l = 0
	goto a
N:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	al = cl
	goto O
P:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	g = aR
	E = base.B2i32(aR&18 == 0)
	goto Q
R:
	if E != 0 {
		K = g
		a1 = E
		a2 = ak
		aq = D
		goto aa
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = co
	F = base.B2i32(g&1024 == 0)
	goto S
T:
	if F != 0 {
		I = g
		J = k
		ao = F
		ap = D
		goto f
	}
	am = 0
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	aS = cq + k
	if aS <= am {
		goto ah
	}
	aU = aS
ai:
	G = aU
	H = am
	goto U
ah:
	aT = 1
	if g&16 == 0 {
		I = g
		J = k
		ao = aT
		ap = am
		goto f
	}
	aU = aT
	goto ai
V:
	aW = 1
	m.StepsLeft = d - 1
	cs = Fn2363(m, b, G, aW)
	a = m.M
	d = m.StepsLeft
	ct = m.G1
	if ct == aW {
		a6 = g
		a7 = k
		a8 = G
		a9 = H
		ba = 0
		goto g
	}
	an = cs
	goto W
X:
	if an != 0 {
		a5 = H
		goto af
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if aX != 0 {
		goto aj
	}
ak:
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = cx + cy
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	aZ = cz & -1537
	a0 = aY
	goto Y
aj:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, cv+cw, int32(0), aX)
	goto ak
Z:
	cB = I | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(cB)
	if J != 0 {
		cC = *(*int32)(unsafe.Add(a, uint32(b)+8))
		l = cC
		goto a
	}
	l = 0
	goto a
ab:
	a3 = 514
	if K&a3 != a3 {
		goto al
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if cE == 1 {
		cF = *(*int32)(unsafe.Add(a, uint32(b)+8))
		l = cF
		goto a
	}
al:
	if K&1 == 0 {
		goto ac
	}
	l = 0
	goto a
ad:
	ar = 1
	m.StepsLeft = d - 1
	cH = Fn2311(m, b, ar)
	a = m.M
	d = m.StepsLeft
	cI = m.G1
	if cI == ar {
		a6 = K
		a7 = a1
		a8 = a2
		a9 = aq
		ba = ar
		goto g
	}
	a4 = cH
	goto ae
ag:
	l = a5
	goto a
t:
	m.StepsLeft = d
	return as
u:
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(bb)+64)) = 25
	O = bb
	goto v
w:
	m.StepsLeft = d - 1
	Fn2370(m, O, 25)
	a = m.M
	d = m.StepsLeft
	bc = 1
	cX = m.G1
	if cX == bc {
		ad = w
		ae = O
		af = L
		ag = N
		ah = r
		ai = bc
		goto c
	}
	goto x
y:
	bd = O
	goto z
B:
	x = 0
	c0 = m.G1
	if c0 == 2 {
		goto am
	}
	c = P
	be = x
	bf = x
	av = x
	Q = x
an:
	da = m.G1
	if da == 2 {
		goto ao
	}
	aw = x
ap:
	dh = m.G1
	if dh == 0 {
		goto aq
	}
	h = be
	R = bf
ar:
	di = m.G1
	if di == 0 {
		goto as
	}
	o = R
	S = av
at:
	dk = m.G1
	if dk == 0 {
		goto au
	}
	T = S
	U = Q
av:
	dm = m.G1
	bk = 0
	if base.B2i32(dm == bk)|base.B2i32(aw == bk) != 0 {
		goto aw
	}
	ay = h
ax:
	dp = m.G1
	if dp == 0 {
		goto ay
	}
	bo = ay
	bp = o
az:
	V = bo
	W = bp
	az = T
	aA = U
h:
	dv = m.G1
	if dv == 0 {
		goto aA
	}
	X = V
	bq = W
	br = az
	aB = aA
aB:
	dy = m.G1
	if dy == 0 {
		goto aC
	}
aD:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(aw == 1) != 0 {
		goto aE
	}
	bt = aB
aF:
	bu = bt
aG:
	dE = m.G1
	if dE == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dO = m.G1
	if dO == 1 {
		ad = n
		ae = P
		af = at
		ag = au
		ah = r
		ai = 2
		goto c
	}
	aD = p
	goto C
am:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 20
	c4 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = c5
	be = c9
	bf = c6
	av = c7
	Q = c8
	goto an
i:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = bz
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = by
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 20
	p = 0
	goto b
ao:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aw = dg
	goto ap
aq:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	h = bg
	R = base.B2i32(bg&18 == 0)
	goto ar
as:
	if R != 0 {
		X = h
		bq = R
		br = av
		aB = Q
		goto aB
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = dj
	S = base.B2i32(h&1024 == 0)
	goto at
au:
	if S != 0 {
		V = h
		W = o
		az = S
		aA = Q
		goto h
	}
	ax = 0
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = dl + o
	if bh <= ax {
		goto aI
	}
	bj = bh
aJ:
	T = bj
	U = ax
	goto av
aI:
	bi = 1
	if h&16 == 0 {
		V = h
		W = o
		az = bi
		aA = ax
		goto h
	}
	bj = bi
	goto aJ
aw:
	bl = 1
	m.StepsLeft = d - 1
	dn = Fn2363(m, c, T, bl)
	a = m.M
	d = m.StepsLeft
	do = m.G1
	if do == bl {
		bv = h
		bw = o
		bx = T
		by = U
		bz = 0
		goto i
	}
	ay = dn
	goto ax
ay:
	if ay != 0 {
		bu = U
		goto aG
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm != 0 {
		goto aK
	}
aL:
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bn = ds + dt
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bn
	du = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	bo = du & -1537
	bp = bn
	goto az
aK:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, dq+dr, int32(0), bm)
	goto aL
aA:
	dw = V | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(dw)
	if W != 0 {
		dx = *(*int32)(unsafe.Add(a, uint32(c)+8))
		p = dx
		goto b
	}
	p = 0
	goto b
aC:
	bs = 514
	if X&bs != bs {
		goto aM
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if dz == 1 {
		dA = *(*int32)(unsafe.Add(a, uint32(c)+8))
		p = dA
		goto b
	}
aM:
	if X&1 == 0 {
		goto aD
	}
	p = 0
	goto b
aE:
	aC = 1
	m.StepsLeft = d - 1
	dC = Fn2311(m, c, aC)
	a = m.M
	d = m.StepsLeft
	dD = m.G1
	if dD == aC {
		bv = X
		bw = bq
		bx = br
		by = aB
		bz = aC
		goto i
	}
	bt = dC
	goto aF
aH:
	p = bu
	goto b
D:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+36))
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = dR
	Z = dQ
	goto E
F:
	aE = 0
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+83)))
	if dT == aE {
		bJ = aE
		goto J
	}
	aF = aE
	goto G
H:
	aG = 0
	dV = m.G1
	if dV == 2 {
		goto aN
	}
	e = Y
	aa = Z
aO:
	d2 = m.G1
	if d2 == 2 {
		goto aP
	}
	bB = aG
aQ:
	d9 = m.G1
	if d9 == 0 {
		goto aR
	}
	ab = aG
	bC = aG
aS:
	eb = m.G1
	if eb == 0 {
		goto aT
	}
	aJ = aa
aU:
	ef = m.G1
	bF = 0
	if base.B2i32(ef == bF)|base.B2i32(bB == bF) != 0 {
		goto aV
	}
aW:
	eh = m.G1
	if eh == 0 {
		goto aX
	}
	bG = aJ
aY:
	ei = m.G1
	if ei == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	et = m.G1
	if et == 1 {
		ad = n
		ae = Y
		af = aF
		ag = Z
		ah = aD
		ai = 3
		goto c
	}
	bI = aK
	goto I
aN:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 8
	dZ = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bA)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	e = d0
	aa = d1
	goto aO
a0:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = e
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aJ
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 8
	aK = 0
	goto d
aP:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bB = d8
	goto aQ
aR:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	ab = ea
	bC = base.B2i32(aa == 3082)
	goto aS
aT:
	if bC|ab&255 == 0 {
		bG = aa
		goto aY
	}
	ec = base.B2i32(ab&255 == 0)
	if ab&255 == 0 {
		aI = ec
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if bD != 0 {
		aI = bD
		goto j
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = ac
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(ac)
	ed = *(*int32)(unsafe.Add(a, uint32(e)+328))
	bE = ed - 1
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = bE
	if bE == ac {
		goto a1
	}
	aH = ac
a2:
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(aH)
	aI = aH
j:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 7
	aJ = aI
	goto aU
a1:
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(e)+334)))
	aH = ee
	goto a2
aV:
	m.StepsLeft = d - 1
	Fn2370(m, e, 7)
	a = m.M
	d = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto a0
	}
	goto aW
aX:
	aK = 7
	goto d
aZ:
	ej = *(*int32)(unsafe.Add(a, uint32(e)+72))
	aK = bG & ej
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = bJ
	m.StepsLeft = d
	return aD
}
func Fn2594(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, G, H, n, I, J, K, d, v, w, L, N, O, P int32
	var Q, R, S, e, T, U, o, V, x, f, p, W, y, X, Y, c int32
	var Z, aa, g, ab, q, ac, ad, z, ae, r, af, ag, h, ah, ai, i int32
	var aj, ak, al, s, am, an, ao, ap, aq, A, B, C, ar, as, t, at int32
	var au, av, j, k, l, aw, ax, ay, az, aA, aB, u, aC, aD, aE int32
	_, _ = an, ap
	D = m.G1
	if D == 2 {
		goto c
	}
	d = l0
	v = l1
	w = l2
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	e = 0
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	f = v
	p = w
h:
	W = m.G1
	y = 0
	if base.B2i32(W == y)|base.B2i32(e == y) != 0 {
		goto i
	}
	c = p
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
	g = d
l:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
	z = g
n:
	ae = m.G1
	if ae != 0 {
		goto o
	}
	r = base.B2i32(c == 0)
p:
	af = m.G1
	if af == 0 {
		goto q
	}
	h = r
r:
	ah = m.G1
	if ah == 0 {
		goto s
	}
	i = h
t:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	s = i
v:
	am = m.G1
	if am == 0 {
		goto w
	}
	B = s
x:
	C = B
y:
	ar = m.G1
	if ar == 0 {
		goto z
	}
	t = C
A:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
b:
	av = m.G1
	if av == 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 12
	H = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	J = *(*int32)(unsafe.Add(a, uint32(n)+4))
	K = *(*int32)(unsafe.Add(a, uint32(n)+8))
	d = I
	v = J
	w = K
	goto d
a:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = l
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 12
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
	e = S
	goto f
g:
	U = m.G0
	o = U - 16
	m.G0 = o
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	f = o
	p = x
	goto h
i:
	m.StepsLeft = b - 1
	X = Fn2323(m, 25174269, f)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		j = d
		k = p
		l = 0
		goto a
	}
	c = X
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	g = aa
	goto l
m:
	q = 1
	m.StepsLeft = b - 1
	ac = Fn2366(m, g, c, -1, q, -1)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == q {
		j = g
		k = c
		l = q
		goto a
	}
	z = ac
	goto n
o:
	r = z
	goto p
q:
	if r != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[22]))
	h = base.B2i32(ag == 0)
	goto r
s:
	if h != 0 {
		C = h
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, _consts[23]))
	i = ai
	goto t
u:
	m.StepsLeft = b - 1
	ak = m.T0[i].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		j = i
		k = c
		l = 2
		goto a
	}
	s = ak
	goto v
w:
	an = 28492568
	ao = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = ao - s
	ap = 28492604
	aq = *(*int32)(unsafe.Add(a, _consts[25]))
	A = aq - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = A
	B = A
	goto x
z:
	as = *(*int32)(unsafe.Add(a, _consts[26]))
	t = as
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		j = t
		k = c
		l = 3
		goto a
	}
	goto b
C:
	m.G0 = f + 16
	goto D
}
func Fn2853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, B, C, D, E, F, j, G, H, I, f, e, c, J, K, L int32
	var N, O, P, Q, k, R, q, l, g, S, T, U, d, V, W, X int32
	var r, s, Y, t, u, Z, aa, n, ab, v, ac, ad, ae, h, af, ag int32
	var w, ah, x, ai, y, z, aj, ak, al, am, an, ao, o, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, p, A int64
	i = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	f = l0
	e = l1
	c = l2
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	k = i
e:
	R = m.G1
	if R == 0 {
		goto f
	}
	l = i
	g = i
g:
	S = m.G1
	T = m.G1
	if T != 0 {
		goto h
	}
	if l == 0 {
		goto i
	}
	if g&254 != 8 {
		h = f
		goto j
	}
	p = base.I64_extend_i32_u(g - 8)
k:
	A = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if p < A {
		goto l
	}
	if A < p {
		goto m
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	r = base.B2i32(uint32(X) < 2)
n:
	if r != 0 {
		goto o
	}
	s = 1
p:
	if s != 0 {
		goto q
	}
	v = f
r:
	ac = m.G1
	if ac == 0 {
		goto s
	}
	h = v
j:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	x = h
u:
	ai = m.G1
	if ai == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 12
	F = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	f = G
	e = H
	c = I
	goto c
a:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = z
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 12
	m.StepsLeft = b
	return 0
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	k = Q
	goto e
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	l = base.B2i32(5 < uint32((q-1)&255))
	g = q
	goto g
h:
	r = l
	goto n
i:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	d = U&63 + e
	as = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	at = int64(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	au = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	av = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	az = int64(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))))
	p = (at + (as<<48 | au<<56 | av<<40 | aw<<32 | ax<<24 | ay<<16 | az<<8)) >> (uint(aA) % 64)
	goto k
l:
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+24)))
	m.StepsLeft = b
	return V
m:
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+25)))
	m.StepsLeft = b
	return W
o:
	s = S
	goto p
q:
	Y = m.G1
	t = 0
	if base.B2i32(Y == t)|base.B2i32(k == t) != 0 {
		goto w
	}
	n = f
x:
	ab = m.G1
	if ab == 0 {
		goto y
	}
	v = n
	goto r
w:
	u = 1
	m.StepsLeft = b - 1
	Z = Fn2812(m, f, e, c, u)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == u {
		y = f
		z = 0
		goto a
	}
	n = Z
	goto x
y:
	m.StepsLeft = b
	return n
s:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(ad)
	ae = int32(*(*int8)(unsafe.Add(a, uint32(c)+22)))
	m.StepsLeft = b
	return ae
t:
	m.StepsLeft = b - 1
	ag = Fn2812(m, h, e, c, 0)
	a = m.M
	b = m.StepsLeft
	w = 1
	ah = m.G1
	if ah == w {
		y = h
		z = w
		goto a
	}
	x = ag
	goto u
v:
	m.StepsLeft = b
	return x
}
func Fn2981(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var l, E, F, G, H, I, g, J, K, L, N, b, n, r, s, O int32
	var P, Q, R, S, T, U, o, V, t, p, u, W, X, h, e, Y int32
	var v, Z, w, aa, ab, q, ac, c, ad, ae, af, ag, ah, ai, x, aj int32
	var y, j, ak, al, k, am, an, z, ao, A, B, ap, aq, ar, as, at int32
	var au, i, av, aw, ax int32
	var ay, C, D, f, az int64
	l = 0
	E = m.G1
	if E == 2 {
		goto e
	}
	b = l0
	n = l1
	r = l
	s = l
	C = 0
f:
	O = m.G1
	if O == 2 {
		goto g
	}
	o = l
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	h = r
	e = s
	f = C
j:
	Y = m.G1
	if h != 0 {
		goto k
	}
	v = 1
l:
	if v != 0 {
		goto m
	}
	c = h
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
p:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	y = c
r:
	j = y
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	k = j
a:
	am = m.G1
	if am == 0 {
		goto u
	}
b:
	m.StepsLeft = d
	return
e:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 24
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int64)(unsafe.Add(a, uint32(g)+16))
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = J
	n = N
	r = K
	s = L
	C = ay
	goto f
d:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = B
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = f
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 24
	m.StepsLeft = d
	return
g:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	o = U
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 0 {
		goto v
	}
	p = 100
w:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(u) < uint32(p) {
		goto x
	}
	D = base.I64_extend_i32_u(u) + 101
y:
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	h = X
	e = W
	f = D
	goto j
v:
	p = t << 1
	goto w
x:
	D = base.I64_extend_i32_u(p)
	goto y
k:
	v = Y
	goto l
m:
	Z = m.G1
	w = 0
	if base.B2i32(Z == w)|base.B2i32(o == w) != 0 {
		goto z
	}
	q = h
A:
	ac = m.G1
	if ac == 0 {
		j = q
		goto s
	}
	c = q
	goto n
z:
	m.StepsLeft = d - 1
	aa = Fn2318(m, e, f)
	a = m.M
	d = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		A = h
		B = 0
		goto d
	}
	q = aa
	goto A
o:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(ae) <= uint32(c) {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(af) <= uint32(c) {
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if uint32(c) < uint32(ag) {
		goto c
	}
	az = int64(*(*uint16)(unsafe.Add(a, uint32(e)+334)))
	if uint64(f) <= uint64(az) {
		k = c
		goto a
	}
c:
	goto p
B:
	if 129 <= uint64(f) {
		goto c
	}
	k = c
	goto a
q:
	m.StepsLeft = d - 1
	ai = Fn2319(m, e, c, f)
	a = m.M
	d = m.StepsLeft
	x = 1
	aj = m.G1
	if aj == x {
		A = c
		B = x
		goto d
	}
	y = ai
	goto r
t:
	if j != 0 {
		k = j
		goto a
	}
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(al)
	goto b
u:
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(f)
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if an != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 1
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(z+ao))) = uint8(n)
	goto b
}
func Fn2983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aa, ab, ac, ad, ae, g, af, ag, ah, ai, aj, ak, f, d, r int32
	var l, A, B, al, am, an, ao, ap, aq, ar, s, as, at, C, j, c int32
	var au, D, av, E, aw, ax, t, ay, F, G, az, u, aA, aB, H, I int32
	var v, w, aC, J, aD, aE, aF, aG, aH, aI, e, aJ, n, aK, o, aL int32
	var K, p, aM, x, h, L, N, O, P, y, Q, R, S, z, T, U int32
	var aN, k, V, aO, W, X, Y, aP, aQ, aR, aS, aT, aU, i, aV, aW int32
	var aX int32
	var aY, aZ, a0, Z int64
	q = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	f = l0
	d = l1
	r = l2
	l = l3
	A = q
	B = q
g:
	al = m.G1
	if al == 2 {
		goto h
	}
	s = q
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	j = A
	c = B
k:
	au = m.G1
	if j != 0 {
		goto l
	}
	D = 1
m:
	if D != 0 {
		goto n
	}
	G = j
o:
	az = m.G1
	if az == 0 {
		goto p
	}
	u = G
q:
	aA = m.G1
	if aA == 0 {
		goto r
	}
	v = f
	w = u
s:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
u:
	aE = m.G1
	if aE == 0 {
		goto v
	}
c:
	aH = m.G1
	if aH == 0 {
		goto w
	}
d:
	aO = m.G1
	if aO == 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return
f:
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
	f = af
	d = ak
	r = ag
	l = ah
	A = ai
	B = aj
	goto g
e:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Y
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = c
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 24
	m.StepsLeft = b
	return
h:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	s = ar
	goto i
j:
	at = m.G0
	C = at - 32
	m.G0 = C
	aY = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	j = base.B2i32(uint64(aZ+base.I64_extend_i32_s(f)) < uint64(aY))
	c = C
	goto k
l:
	D = au
	goto m
n:
	av = m.G1
	E = 0
	if base.B2i32(av == E)|base.B2i32(s == E) != 0 {
		goto z
	}
	t = j
A:
	ay = m.G1
	if t != 0 {
		goto B
	}
	F = 1
C:
	if F == 0 {
		goto d
	}
	G = t
	goto o
z:
	m.StepsLeft = b - 1
	aw = Fn2982(m, d, f)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		W = f
		X = j
		Y = 0
		goto e
	}
	t = aw
	goto A
B:
	F = ay
	goto C
p:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	u = base.B2i32(f <= 0)
	goto q
r:
	if u != 0 {
		goto c
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(H)
	I = aB + base.I32_wrap_i64(a0)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	v = I
	w = c + 8
	goto s
t:
	m.StepsLeft = b - 1
	Fn2307(m, w, r, l)
	a = m.M
	b = m.StepsLeft
	J = 1
	aD = m.G1
	if aD == J {
		W = v
		X = w
		Y = J
		goto e
	}
	goto u
v:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(aF+v))) = uint8(aG)
	goto c
w:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int64)(unsafe.Add(a, uint32(d)+16))
	e = aI + base.I32_wrap_i64(Z)
	if e&3 == 0 {
		h = e
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aJ == 0 {
		goto D
	}
	n = e + 1
	if n&3 == 0 {
		h = n
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aK == 0 {
		k = n
		goto b
	}
	o = e + 2
	if o&3 == 0 {
		h = o
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aL == 0 {
		k = o
		goto b
	}
	K = 3
	p = e + K
	if p&K == 0 {
		h = p
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aM == 0 {
		k = p
		goto b
	}
	x = e + 4
	if x&3 != 0 {
		k = x
		goto b
	}
	h = x
a:
	L = h - 5
	N = h - 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 4
	P = L + O
	y = N + O
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = y
		goto E
	}
	S = P
	z = y
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	U = S + T
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aN != 0 {
		S = U
		z = z + T
		goto F
	}
	k = U
b:
	V = k - e
G:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Z + base.I64_extend_i32_s(V)
	goto d
D:
	V = 0
	goto G
x:
	m.G0 = c + 32
	goto y
}
func Fn3129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, Q, R, S, T, U, d, V, W, X, Y, Z, aa, ab, g, f int32
	var j, t, u, v, w, ac, ad, ae, af, ag, ah, ai, k, aj, ak, x int32
	var y, z, A, l, B, C, n, o, p, q, D, E, al, F, am, an int32
	var r, ao, s, ap, aq, G, ar, H, b, as, I, J, K, L, at, N int32
	var O, au, av, aw, ax, ay, az, e, aA, aB, aC int32
	var aD, P, i int64
	h = 0
	Q = m.G1
	if Q == 2 {
		goto b
	}
	g = l0
	f = l1
	j = l3
	t = h
	u = h
	v = h
	P = 0
	w = h
c:
	ac = m.G1
	if ac == 2 {
		goto d
	}
	k = h
e:
	aj = m.G1
	ak = m.G1
	if ak != 0 {
		goto f
	}
	x = 2
	y = 7
	z = -8
	A = (f<<(uint(x)%32) + y) & z
	l = f << 1
	B = l + x
	C = A + (l+f+B+y)&z + 72
	n = C
	o = B
	p = A
	i = base.I64_extend_i32_u(C) + base.I64_extend_i32_u(l2)
	q = l
	D = base.B2i32(g == 0)
g:
	if D != 0 {
		goto h
	}
	E = 1
i:
	if E != 0 {
		goto j
	}
	s = g
k:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(k == 1) != 0 {
		goto l
	}
	H = s
m:
	b = H
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 36
	U = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = *(*int64)(unsafe.Add(a, uint32(d)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+32))
	g = V
	f = W
	j = X
	t = ab
	u = Y
	v = Z
	P = aD
	w = aa
	goto c
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = O
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = n
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 36
	m.StepsLeft = c
	return 0
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	k = ai
	goto e
f:
	n = t
	o = u
	p = v
	i = P
	q = w
	D = l2
	goto g
h:
	E = aj
	goto i
j:
	al = m.G1
	F = 0
	if base.B2i32(al == F)|base.B2i32(k == F) != 0 {
		goto p
	}
	r = g
q:
	ao = m.G1
	if ao == 0 {
		b = r
		goto n
	}
	s = r
	goto k
p:
	m.StepsLeft = c - 1
	am = Fn2318(m, g, i)
	a = m.M
	c = m.StepsLeft
	an = m.G1
	if an == 1 {
		N = g
		O = 0
		goto a
	}
	r = am
	goto q
l:
	m.StepsLeft = c - 1
	aq = Fn2302(m, i)
	a = m.M
	c = m.StepsLeft
	G = 1
	ar = m.G1
	if ar == G {
		N = s
		O = G
		goto a
	}
	H = aq
	goto m
o:
	if b != 0 {
		goto r
	}
s:
	m.StepsLeft = c
	return b
r:
	I = base.I32_wrap_i64(i)
	if I != 0 {
		goto t
	}
u:
	J = b + 72
	K = p + J
	L = o + K
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L + q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(f)
	at = f - 1
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(j))) = b + n
	goto s
t:
	base.MemoryFill(m, b, int32(0), I)
	goto u
}
func Fn3274(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, V, W, X, Y, Z, d, aa, ab, ac, ad, ae, af, c, e, J int32
	var j, K, k, ag, ah, ai, aj, ak, al, am, l, an, u, L, h, i int32
	var ao, N, ap, aq, ar, O, as, at, n, o, v, au, av, P, aw, Q int32
	var ax, p, w, x, ay, az, R, S, q, r, s, T, y, aA, aB, aC int32
	var z, aD, aE, aF, A, t, aG, aH, aI, U, aJ, B, aK, C, D, E int32
	var F, G, H, I, aL, aM, aN, aO, aP, aQ, f, aR, aS, aT int32
	_ = aH
	g = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	c = l0
	e = l1
	J = g
	j = g
	K = g
	k = g
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	l = g
f:
	an = m.G1
	if an == 0 {
		goto g
	}
	h = J
	i = K
h:
	ao = m.G1
	N = 0
	if base.B2i32(ao == N)|base.B2i32(l == N) != 0 {
		goto i
	}
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	n = c
	o = e
	v = h
l:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(l == 1) != 0 {
		goto m
	}
	Q = n
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	p = Q
	w = o
	x = v
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	R = w
	S = x
	q = i
r:
	r = R
	s = S
	T = j
	y = k
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = m.G1
	if aA == 0 {
		goto t
	}
	z = T
u:
	aD = m.G1
	if aD == 0 {
		goto v
	}
	A = z
	t = y
w:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	U = t
z:
	aJ = m.G1
	if aJ == 0 {
		goto A
	}
a:
	m.StepsLeft = b
	return
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 24
	Z = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aa
	e = af
	J = ab
	j = ac
	K = ad
	k = ae
	goto d
b:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = I
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 24
	m.StepsLeft = b
	return
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	l = am
	goto f
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if u != 0 {
		goto B
	}
	L = 1
C:
	h = u
	i = L
	goto h
B:
	L = u
	goto C
i:
	m.StepsLeft = b - 1
	Fn3272(m, c, i)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		C = c
		D = e
		E = h
		F = j
		G = i
		H = k
		I = 0
		goto b
	}
	goto j
k:
	if h != 0 {
		p = c
		w = e
		x = h
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+83)))
	if O != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(c)+116))
	n = at
	o = as
	v = O
	goto l
m:
	m.StepsLeft = b - 1
	av = Fn2452(m, n, o, -1, 0)
	a = m.M
	b = m.StepsLeft
	P = 1
	aw = m.G1
	if aw == P {
		C = n
		D = o
		E = v
		F = j
		G = i
		H = k
		I = P
		goto b
	}
	Q = av
	goto n
o:
	m.StepsLeft = b
	return
q:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	R = 0
	S = az<<2 + 27724800
	q = x * 40
	goto r
t:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+83)))
	z = aC
	goto u
v:
	if z != 0 {
		U = y
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+116))
	A = aF + r
	t = aE
	goto w
x:
	m.StepsLeft = b - 1
	aH = Fn2452(m, A, t, -1, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		C = p
		D = r
		E = s
		F = A
		G = q
		H = t
		I = 2
		goto b
	}
	goto y
A:
	B = r + 40
	aK = base.B2i32(q != B)
	if q != B {
		r = B
		s = s + 4
		T = aK
		y = U
		goto s
	}
	goto a
	goto a
}
func Fn3301(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, J, K, L, N, O, e, P, Q, R, S, T, U, c, d, j int32
	var w, x, y, V, W, X, Y, Z, aa, ab, k, ac, l, ad, ae, af int32
	var ag, z, ah, i, n, o, A, ai, B, aj, C, D, ak, al, r, am int32
	var p, an, E, ao, f, F, G, ap, aq, q, ar, H, as, at, au, s int32
	var av, I, aw, t, u, v, ax, ay, az, aA, aB, aC, g, aD, aE, aF int32
	h = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	d = l1
	j = l2
	w = h
	x = h
	y = h
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	k = h
f:
	ac = m.G1
	if ac != 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae+d<<4)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	z = *(*int32)(unsafe.Add(a, uint32(l)+108))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+112))
	i = l
	n = z
	o = ag + 1
	A = base.B2i32(z < ah)
h:
	ai = m.G1
	B = 0
	if A&base.B2i32(ai == B) == B {
		goto i
	}
	p = i
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	F = p
l:
	G = F
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
	q = G
o:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
q:
	at = m.G1
	if at == 0 {
		goto r
	}
	s = c
s:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
a:
	m.StepsLeft = b
	return
c:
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
	c = P
	d = Q
	j = R
	w = S
	x = U
	y = T
	goto d
b:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = v
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = n
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 24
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
	k = ab
	goto f
g:
	i = w
	n = x
	o = y
	A = h
	goto h
i:
	aj = m.G1
	C = 0
	if base.B2i32(aj == C)|base.B2i32(k == C) != 0 {
		goto u
	}
	r = i
v:
	am = m.G1
	if am == 0 {
		G = r
		goto m
	}
	p = r
	goto j
u:
	D = 1
	m.StepsLeft = b - 1
	ak = Fn2533(m, i, 101, d, D, o)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == D {
		t = c
		u = i
		v = 0
		goto b
	}
	r = ak
	goto v
k:
	E = 1
	*(*int32)(unsafe.Add(a, uint32(p)+108)) = n + E
	ao = *(*int32)(unsafe.Add(a, uint32(p)+104))
	f = ao + n*20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f))) = 101
	F = f
	goto l
n:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = aq
	goto o
p:
	m.StepsLeft = b - 1
	Fn3120(m, q, d, 0, j)
	a = m.M
	b = m.StepsLeft
	H = 1
	as = m.G1
	if as == H {
		t = c
		u = q
		v = H
		goto b
	}
	goto q
r:
	if d == 1 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = au
	goto s
t:
	I = 1
	m.StepsLeft = b - 1
	Fn3120(m, s, I, 0, j)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == I {
		t = s
		u = q
		v = 2
		goto b
	}
	goto a
	goto a
}
func Fn3420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, J, K, L, N, O, c, P, Q, R, S, T, U, V, W, e int32
	var p, j, k, t, u, v, w, X, Y, Z, aa, ab, ac, ad, q, ae int32
	var af, x, y, ag, z, ah, ai, aj, r, ak, A, l, i, f, n, B int32
	var C, al, D, am, an, s, ao, o, ap, aq, h, E, F, ar, G, as int32
	var H, I, at, au, av, aw, ax, ay, d, az, aA, aB int32
	g = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	e = l0
	p = l1
	j = l2
	k = l3
	t = g
	u = g
	v = g
	w = g
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	q = g
f:
	ae = m.G1
	af = m.G1
	if af != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if x != 0 {
		goto h
	}
	y = e
i:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(y)+241)))
	if ag != 2 {
		goto a
	}
	if k&32 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+88))
	ah = *(*int32)(unsafe.Add(a, uint32(z)+40))
	if ah&8192 != 0 {
		goto a
	}
	ai = int32(*(*int16)(unsafe.Add(a, uint32(z)+20)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+252))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+112))
	A = *(*int32)(unsafe.Add(a, uint32(r)+108))
	l = aj
	i = r
	f = A
	n = ai
	B = base.B2i32(A < ak)
j:
	if B != 0 {
		goto k
	}
	C = 1
l:
	if C != 0 {
		goto m
	}
	o = i
n:
	ap = m.G1
	if ap == 0 {
		goto o
	}
	E = o
p:
	F = E
q:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 32
	O = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = P
	p = Q
	j = R
	k = S
	t = W
	u = T
	v = U
	w = V
	goto d
b:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = I
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 32
	m.StepsLeft = b
	return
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
	l = t
	i = u
	f = v
	n = w
	B = g
	goto j
h:
	y = x
	goto i
k:
	C = ae
	goto l
m:
	al = m.G1
	D = 0
	if base.B2i32(al == D)|base.B2i32(q == D) != 0 {
		goto s
	}
	s = i
t:
	ao = m.G1
	if ao == 0 {
		F = s
		goto q
	}
	o = s
	goto n
s:
	m.StepsLeft = b - 1
	am = Fn2533(m, i, 192, f, l, n)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		H = i
		I = 0
		goto b
	}
	s = am
	goto t
o:
	*(*int32)(unsafe.Add(a, uint32(o)+108)) = f + 1
	aq = *(*int32)(unsafe.Add(a, uint32(o)+104))
	h = aq + f*20
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h))) = 192
	E = h
	goto p
r:
	m.StepsLeft = b - 1
	Fn3433(m, e, f, p, j, k)
	a = m.M
	b = m.StepsLeft
	G = 1
	as = m.G1
	if as == G {
		H = F
		I = G
		goto b
	}
	goto a
	goto a
}
func Fn3423(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, S, T, U, V, W, k, X, Y, Z, aa, ab, ac, s, p, z int32
	var A, t, B, ad, ae, af, ag, ah, ai, aj, u, ak, al, v, C, am int32
	var D, e, q, l, w, an, E, d, ao, F, ap, aq, G, ar, b, f int32
	var as, at, H, r, au, av, aw, ax, I, J, K, g, h, i, j, ay int32
	var L, az, aA, N, O, P, Q, R, aB, aC, aD, aE, aF, aG, n, aH int32
	var aI, aJ int32
	var aK, aL, x int64
	var y float64
	_ = ax
	o = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	s = l0
	p = l1
	z = o
	A = o
	t = o
	B = o
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	u = o
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	e = s
	q = z
	l = A
	w = B
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	d = t
k:
	ao = m.G1
	F = 0
	if base.B2i32(ao == F)|base.B2i32(u == F) != 0 {
		goto l
	}
	G = p
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	I = e
	J = G
	K = l
o:
	g = I
	h = J
	i = K
	j = d
a:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(u == 1) != 0 {
		goto p
	}
q:
	aA = m.G1
	if aA == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 24
	W = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+4))
	s = X
	p = ac
	z = Y
	A = Z
	t = aa
	B = ab
	goto e
b:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = R
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = w
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 24
	m.StepsLeft = c
	return 0
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	u = aj
	goto g
h:
	al = m.G0
	v = al - 16
	m.G0 = v
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C)+80)))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = D
	e = D
	q = v
	l = C
	w = am
	goto i
j:
	if p != 0 {
		d = q + 12
		goto k
	}
	E = 0
	g = E
	h = E
	i = l
	j = t
	goto a
l:
	m.StepsLeft = c - 1
	ap = Fn2566(m, l, p, w, 67, d)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		N = e
		O = p
		P = l
		Q = d
		R = 0
		goto b
	}
	G = ap
	goto m
n:
	b = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if b == 0 {
		goto s
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if f&36 != 0 {
		goto t
	}
	if f&8 != 0 {
		goto u
	}
	if f&18 == 0 {
		g = e
		h = b
		i = f
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if as == 0 {
		g = e
		h = b
		i = f
		j = d
		goto a
	}
	at = m.G0
	H = 16
	r = at - H
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	m.StepsLeft = c - 1
	ax = Fn2511(m, au, r+8, av, aw)
	a = m.M
	c = m.StepsLeft
	aL = *(*int64)(unsafe.Add(a, uint32(r)+8))
	m.G0 = r + H
	x = aL
c:
	if x <= 0 {
		g = e
		h = b
		i = f
		j = d
		goto a
	}
v:
	I = 1
	J = b
	K = f
	goto o
s:
	g = e
	h = 0
	i = l
	j = d
	goto a
t:
	aK = *(*int64)(unsafe.Add(a, uint32(b)))
	x = aK
	goto c
u:
	y = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(y, float64(-9.223372036854775e+18)) != 0 {
		g = e
		h = b
		i = f
		j = d
		goto a
	}
	if base.F64_gt(y, float64(9.223372036854775e+18)) != 0 {
		goto v
	}
	x = base.I64_trunc_sat_f64_s(y)
	goto c
p:
	m.StepsLeft = c - 1
	Fn2430(m, h)
	a = m.M
	c = m.StepsLeft
	L = 1
	az = m.G1
	if az == L {
		N = g
		O = h
		P = i
		Q = j
		R = L
		goto b
	}
	goto q
r:
	m.G0 = q + 16
	m.StepsLeft = c
	return g
}
func Fn3795(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, W, X, Y, Z, aa, f, ab, ac, ad, ae, af, l, b, F, w int32
	var g, ag, ah, ai, aj, ak, al, am, h, an, G, x, ao, H, ap, aq int32
	var I, ar, as, n, e, at, J, au, K, av, aw, i, ax, ay, az, o int32
	var aA, y, aB, aC, aD, aE, z, aF, aG, aH, aI, aJ, L, aK, aL, c int32
	var p, aM, aN, aO, aP, aQ, aR, aS, N, aT, aU, q, O, aV, aW, P int32
	var r, aX, Q, aY, A, B, C, aZ, R, a0, a1, S, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, T, ba, bb, bc, D, bd, U, E, be, s, t, u int32
	var v, bf, bg, bh, bi, bj, bk, j, bl, bm, bn int32
	var bo, V int64
	k = 0
	W = m.G1
	if W == 2 {
		goto f
	}
	l = l0
	b = l1
	F = k
	w = k
	g = k
g:
	ag = m.G1
	if ag == 2 {
		goto h
	}
	h = k
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	x = F
k:
	ao = m.G1
	H = 0
	if base.B2i32(ao == H)|base.B2i32(h == H) != 0 {
		goto l
	}
	I = x
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	n = I
	e = w
o:
	at = m.G1
	if n != 0 {
		goto p
	}
	J = 1
q:
	if J != 0 {
		goto r
	}
s:
	aw = m.G1
	if aw != 0 {
		goto t
	}
	i = 0
u:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	o = g
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
y:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	U = i
A:
	E = U
c:
	be = m.G1
	if be == 0 {
		goto B
	}
d:
	m.StepsLeft = d
	return
f:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 20
	aa = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = ab
	b = af
	F = ac
	w = ad
	g = ae
	goto g
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = v
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	m.StepsLeft = d
	return
h:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	h = am
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if G != 0 {
		goto d
	}
	x = G
	goto k
l:
	m.StepsLeft = d - 1
	ap = Fn2350(m, b)
	a = m.M
	d = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		s = x
		t = w
		u = g
		v = 0
		goto a
	}
	I = ap
	goto m
n:
	if b != 0 {
		as = *(*int32)(unsafe.Add(a, uint32(b)))
		bo = *(*int64)(unsafe.Add(a, uint32(b)+136))
		n = base.B2i32(bo <= 0)
		e = as
		goto o
	}
	E = 0
	goto c
p:
	J = at
	goto q
r:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
D:
	goto s
C:
	m.StepsLeft = d - 1
	Fn2359(m, e, b)
	a = m.M
	d = m.StepsLeft
	K = 1
	av = m.G1
	if av == K {
		s = n
		t = e
		u = g
		v = K
		goto a
	}
	goto D
t:
	i = n
	goto u
v:
	m.StepsLeft = d - 1
	ay = Fn2360(m, b)
	a = m.M
	d = m.StepsLeft
	az = m.G1
	if az == 1 {
		s = i
		t = e
		u = g
		v = 2
		goto a
	}
	o = ay
	goto w
x:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(aB)
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	aC = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(aC)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	if o == y {
		goto E
	}
F:
	goto y
E:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if aD == 0 {
		E = i
		goto c
	}
	goto F
z:
	z = 0
	aF = m.G1
	if aF == 2 {
		goto G
	}
	c = e
	p = o
H:
	aM = m.G1
	if aM == 2 {
		goto I
	}
	N = z
J:
	aT = m.G1
	if aT == 0 {
		goto K
	}
	q = z
	O = z
L:
	aV = m.G1
	if aV == 0 {
		goto M
	}
	C = p
N:
	aZ = m.G1
	R = 0
	if base.B2i32(aZ == R)|base.B2i32(N == R) != 0 {
		goto O
	}
P:
	a1 = m.G1
	if a1 == 0 {
		goto Q
	}
	S = C
R:
	a2 = m.G1
	if a2 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bd = m.G1
	if bd == 1 {
		s = i
		t = e
		u = o
		v = 3
		goto a
	}
	U = D
	goto A
G:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 8
	aJ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(L)))
	aL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c = aK
	p = aL
	goto H
T:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = C
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	D = 0
	goto b
I:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	N = aS
	goto J
K:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	q = aU
	O = base.B2i32(p == 3082)
	goto L
M:
	if O|q&255 == 0 {
		S = p
		goto R
	}
	aW = base.B2i32(q&255 == 0)
	if q&255 == 0 {
		B = aW
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if P != 0 {
		B = P
		goto e
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = r
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(r)
	aX = *(*int32)(unsafe.Add(a, uint32(c)+328))
	Q = aX - 1
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = Q
	if Q == r {
		goto U
	}
	A = r
V:
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(A)
	B = A
e:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 7
	C = B
	goto N
U:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+334)))
	A = aY
	goto V
O:
	m.StepsLeft = d - 1
	Fn2370(m, c, 7)
	a = m.M
	d = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto T
	}
	goto P
Q:
	D = 7
	goto b
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	D = S & a3
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	goto d
}
func Fn4007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, au, av, aw, ax, k, ay, az, aA, aB, aC, f, v, P, H, w int32
	var aD, aE, aF, aG, aH, aI, aJ, g, aK, aL, Q, e, aM, R, x, aN int32
	var aO, aP, aQ, aR, y, aS, aT, aU, aV, d, h, l, S, aW, aX, aY int32
	var aZ, a0, a1, a2, I, a3, i, a4, a5, T, U, V, z, A, a6, J int32
	var W, a7, X, a8, a9, ba, Y, bb, Z, B, C, bc, bd, K, be, aa int32
	var bf, bg, ab, ac, ad, ae, bh, bi, bj, bk, bl, bm, D, bn, bo, bp int32
	var af, bq, c, br, bs, E, bt, F, j, bu, ag, bv, bw, bx, by, n int32
	var o, bz, ah, bA, bB, bC, ai, L, N, bD, bE, G, bF, bG, bH, aj int32
	var ak, al, bI, am, bJ, bK, bL, bM, bN, bO, bP, an, bQ, bR, bS, bT int32
	var bU, bV, bW, ao, bX, bY, ap, aq, O, bZ, ar, b0, b1, b2, b3, b4 int32
	var b5, b6, as, b7, b8, b9, ca, cb, cc, cd, p, q, r, s, t, ce int32
	var cf, cg, ch, ci, cj, u, ck, cl, cm int32
	at = m.G1
	if at == 2 {
		goto e
	}
	f = l0
	v = l1
	P = l2
	H = l3
	w = l4
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	g = 0
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	e = P
j:
	aM = m.G1
	R = 0
	if base.B2i32(aM == R)|base.B2i32(g == R) != 0 {
		goto k
	}
	c = v
l:
	br = m.G1
	if br == 0 {
		goto m
	}
	E = H
n:
	bt = m.G1
	if bt == 0 {
		goto o
	}
	F = E
	j = w
p:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	bw = m.G1
	if bw == 0 {
		goto s
	}
	n = f
	o = F
t:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
v:
	bB = m.G1
	if bB == 0 {
		goto w
	}
	ai = n
	L = o
	N = j
x:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	G = ai
z:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
B:
	bH = m.G1
	if bH == 0 {
		goto C
	}
	aj = G
	ak = L
	al = N
D:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 4) != 0 {
		goto E
	}
F:
	cd = m.G1
	if cd == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	az = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	f = ay
	v = az
	P = aA
	H = aB
	w = aC
	goto f
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = t
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = s
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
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
	g = aJ
	goto h
i:
	aL = m.G0
	Q = aL - 16
	m.G0 = Q
	e = Q
	goto j
k:
	x = 0
	aN = m.G1
	if aN == 2 {
		goto H
	}
	d = v
	h = 27757348
	l = x
	S = x
I:
	aW = m.G1
	if aW == 2 {
		goto J
	}
	I = x
K:
	a3 = m.G1
	if a3 != 0 {
		goto L
	}
	i = base.B2i32(d == 0)
M:
	a4 = m.G1
	if a4 == 0 {
		goto N
	}
	V = x
	z = l
	A = i
O:
	a6 = m.G1
	if a6 == 0 {
		goto P
	}
Q:
	a7 = m.G1
	X = 0
	if base.B2i32(a7 == X)|base.B2i32(I == X) != 0 {
		goto R
	}
S:
	a9 = m.G1
	if a9 == 0 {
		goto T
	}
U:
	ba = m.G1
	if ba == 0 {
		goto V
	}
	B = z
	C = A
b:
	bc = m.G1
	if bc == 0 {
		goto W
	}
	K = h
X:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(I == 1) != 0 {
		goto Y
	}
Z:
	bg = m.G1
	if bg == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bq = m.G1
	if bq == 1 {
		p = f
		q = v
		r = H
		s = w
		t = 0
		goto a
	}
	c = af
	goto l
H:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 16
	aR = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	aT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(y)+12))
	d = aS
	h = aT
	l = aV
	S = aU
	goto I
d:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ae
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ac
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 16
	af = 0
	goto c
J:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	I = a2
	goto K
L:
	i = S
	goto M
N:
	if i != 0 {
		B = l
		C = i
		goto b
	}
	if d&3 != 0 {
		B = l
		C = i
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a5&31 != 12 {
		B = l
		C = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+16)))
	U = T & -2
	V = U
	z = T
	A = U
	goto O
P:
	J = V
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == J {
		goto U
	}
	W = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if W != 0 {
		J = W
		goto ab
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5139(m, A, h)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		ab = h
		ac = z
		ad = A
		ae = 0
		goto d
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Y = d + 20
	if z&1 != 0 {
		goto ac
	}
	bb = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = bb
ad:
	af = Z
	goto c
ac:
	Z = Y
	goto ad
W:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	K = bd
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5140(m, d, K)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bf = m.G1
	if bf == aa {
		ab = K
		ac = B
		ad = C
		ae = aa
		goto d
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+112))
	E = bs
	goto n
o:
	if E != 0 {
		ai = f
		L = E
		N = w
		goto x
	}
	F = e + 12
	j = e + 8
	goto p
q:
	m.StepsLeft = b - 1
	Fn4009(m, c, f, F, j)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bv = m.G1
	if bv == ag {
		p = f
		q = c
		r = F
		s = j
		t = ag
		goto a
	}
	goto r
s:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = by
	o = bx
	goto t
u:
	ah = 1
	m.StepsLeft = b - 1
	Fn4006(m, c, n, o, ah)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == ah {
		p = n
		q = c
		r = o
		s = j
		t = 2
		goto a
	}
	goto v
w:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if 2 <= uint32(bC) {
		aj = n
		ak = o
		al = j
		goto D
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return 2
y:
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	G = bE
	goto z
A:
	m.StepsLeft = b - 1
	Fn5099(m, G, 25236941, 0)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		p = G
		q = c
		r = L
		s = N
		t = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	am = 0
	bJ = m.G1
	if bJ == 2 {
		goto ae
	}
	an = am
af:
	bQ = m.G1
	if bQ == 2 {
		goto ag
	}
	ao = am
ah:
	bX = m.G1
	if bX == 0 {
		goto ai
	}
	O = an
aj:
	bZ = m.G1
	ar = 0
	if base.B2i32(bZ == ar)|base.B2i32(ao == ar) != 0 {
		goto ak
	}
al:
	b1 = m.G1
	if b1 == 0 {
		goto am
	}
an:
	cc = m.G1
	if cc == 1 {
		p = aj
		q = c
		r = ak
		s = al
		t = 4
		goto a
	}
	goto F
ae:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	an = bP
	goto af
ao:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + as
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = O
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + as
	goto an
ag:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ao = bW
	goto ah
ai:
	bY = m.G0
	ap = bY - 16
	m.G0 = ap
	aq = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aq
	O = aq
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn11216(m, O, 2)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ao
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4168(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, H, I, J, K, L, h, N, O, P, Q, d, x, y, t, R int32
	var S, T, U, V, W, X, f, Y, z, Z, A, aa, i, e, ab, B int32
	var ac, ad, c, ae, C, af, ag, D, j, u, ah, E, ai, aj, F, k int32
	var l, ak, G, v, al, am, an, ao, w, ap, aq, ar, as, at, n, o int32
	var p, q, r, au, av, aw, ax, ay, az, s, aA, aB, aC int32
	_, _ = am, ar
	g = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	d = l0
	x = g
	y = g
	t = g
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	f = g
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	i = x
	e = y
g:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(f == B) != 0 {
		goto h
	}
	c = i
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
	j = d
	u = t
k:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(f == 1) != 0 {
		goto l
	}
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	k = j
	l = u
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	v = e
q:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	w = v
u:
	ap = m.G1
	if ap == 0 {
		goto v
	}
w:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(f == 3) != 0 {
		goto x
	}
y:
	at = m.G1
	if at == 0 {
		goto z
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
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = N
	x = Q
	y = O
	t = P
	goto c
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = r
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 16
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
	f = X
	goto e
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z&8192 != 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+12)))
	A = Z
B:
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	i = aa
	e = A
	goto g
A:
	A = int32(uint32(z)>>15) & 127
	goto B
h:
	m.StepsLeft = b - 1
	ac = Fn4026(m, i, e)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		n = d
		o = i
		p = e
		q = t
		r = 0
		goto a
	}
	c = ac
	goto i
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	af = base.B2i32(C&32 == 0)
	if C&32 == 0 {
		goto C
	}
	D = d + 12
D:
	j = D
	u = af
	goto k
C:
	ag = *(*int32)(unsafe.Add(a, uint32(d+20)))
	D = ag
	goto D
l:
	m.StepsLeft = b - 1
	Fn4030(m, c, 0, e, j, c)
	a = m.M
	b = m.StepsLeft
	E = 1
	ai = m.G1
	if ai == E {
		n = j
		o = c
		p = e
		q = u
		r = E
		goto a
	}
	goto m
n:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	k = F
	l = base.B2i32(F&8192 == 0)
	goto o
p:
	if l != 0 {
		w = e
		goto u
	}
	G = e << 15
	*(*int32)(unsafe.Add(a, uint32(c))) = G | k&-4161537
	v = G
	goto q
r:
	m.StepsLeft = b - 1
	am = Fn4109(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		n = k
		o = c
		p = v
		q = l
		r = 2
		goto a
	}
	goto s
t:
	m.StepsLeft = b
	return c
v:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = w
	goto w
x:
	m.StepsLeft = b - 1
	ar = Fn4109(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		n = k
		o = c
		p = w
		q = l
		r = 3
		goto a
	}
	goto y
z:
	m.StepsLeft = b
	return c
}
func Fn4411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, R, S, T, U, V, d, W, X, Y, Z, aa, ab, ac, v, e int32
	var n, w, H, I, x, ad, ae, af, ag, ah, ai, aj, h, ak, J, al int32
	var y, o, am, K, L, an, ao, c, ap, z, i, j, aq, ar, N, as int32
	var at, A, k, p, au, av, aw, ax, ay, B, az, aA, aB, aC, aD, aE int32
	var C, aF, aG, aH, D, l, E, aI, aJ, aK, aL, aM, aN, aO, O, aP int32
	var P, F, aQ, Q, aR, aS, aT, aU, aV, aW, aX, aY, G, aZ, a0, a1 int32
	var a2, a3, q, r, s, t, u, a4, a5, a6, a7, a8, a9, f, ba, bb int32
	var bc int32
	var bd int64
	g = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	v = l0
	e = l1
	n = l2
	w = g
	H = g
	I = g
	x = g
f:
	ad = m.G1
	if ad == 2 {
		goto g
	}
	h = g
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	y = H
	o = I
j:
	am = m.G1
	K = 0
	if base.B2i32(am == K)|base.B2i32(h == K) != 0 {
		goto k
	}
	c = y
l:
	ap = m.G1
	if ap == 0 {
		goto m
	}
	i = w
	j = x
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
p:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
b:
	at = m.G1
	if at == 0 {
		goto r
	}
	k = e
	p = i
s:
	au = m.G1
	if au == 0 {
		goto t
	}
u:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
c:
	ax = m.G1
	if ax == 0 {
		goto w
	}
	B = k
x:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(h == 3) != 0 {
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
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 28
	V = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = W
	e = ac
	n = X
	w = Y
	H = Z
	I = aa
	x = ab
	goto f
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = u
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 28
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
	h = aj
	goto h
i:
	J = n + 4
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	y = J
	o = al
	goto j
k:
	L = 1
	m.StepsLeft = b - 1
	an = Fn5677(m, L, 16)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == L {
		q = e
		r = w
		s = y
		t = x
		u = 0
		goto a
	}
	c = an
	goto l
m:
	bd = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bd
	z = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	i = z
	j = base.B2i32(z == 0)
	goto n
o:
	if j != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn5669(m, o, i)
	a = m.M
	b = m.StepsLeft
	N = 1
	as = m.G1
	if as == N {
		q = e
		r = i
		s = c
		t = j
		u = N
		goto a
	}
	goto b
r:
	A = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	k = A
	p = base.B2i32(A == 0)
	goto s
t:
	if p != 0 {
		goto c
	}
	if k&3 != 0 {
		goto c
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn5669(m, o, k)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		q = k
		r = p
		s = c
		t = j
		u = 2
		goto a
	}
	goto c
w:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	B = ay
	goto x
y:
	aA = m.G1
	if aA == 2 {
		goto B
	}
	D = B
	l = v
	E = c
C:
	aI = m.G1
	if aI == 2 {
		goto D
	}
	O = 0
E:
	aP = m.G1
	if aP == 0 {
		goto F
	}
	F = l
G:
	aQ = m.G1
	Q = 0
	if base.B2i32(aQ == Q)|base.B2i32(O == Q) != 0 {
		goto H
	}
I:
	aS = m.G1
	if aS == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a2 = m.G1
	if a2 == 1 {
		q = B
		r = p
		s = c
		t = j
		u = 3
		goto a
	}
	goto z
B:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 12
	aE = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	aG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = aF
	l = aG
	E = aH
	goto C
J:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(G))) = D
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 12
	goto d
D:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	O = aO
	goto E
F:
	if 174 < uint32(l) {
		goto K
	}
	P = l
L:
	F = P
	goto G
K:
	P = int32(uint32(l) >> 4)
	goto L
H:
	m.StepsLeft = b - 1
	Fn10071(m, D, F, E)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto J
	}
	goto I
A:
	m.StepsLeft = b
	return 0
}
func Fn4547(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, a6, a7, a8, a9, ba, w, bb, bc, bd, be, c, h, aE, aF, bf int32
	var bg, bh, bi, bj, bk, bl, q, bm, bn, af, r, x, bo, aG, aH, ag int32
	var bp, aI, ah, bq, br, bs, bt, bu, y, bv, bw, bx, by, d, i, aJ int32
	var aK, bz, bA, bB, bC, bD, bE, bF, s, bG, bH, ai, z, A, bI, aL int32
	var aM, aN, aj, bJ, aO, bK, bL, ak, bM, f, B, bN, t, bO, bP, C int32
	var bQ, al, bR, bS, am, bT, k, bU, bV, bW, an, bX, bY, bZ, aP, ao int32
	var b0, D, E, F, G, b1, b2, b3, b4, b5, b6, H, b7, b8, b9, aQ int32
	var ca, ap, cb, l, aR, cc, cd, o, ce, cf, cg, aS, ch, aq, ci, I int32
	var cj, ar, ck, cl, cm, cn, co, J, cp, cq, cr, cs, e, j, aT, aU int32
	var ct, cu, cv, cw, cx, cy, cz, u, cA, cB, as, K, L, cC, aV, aW int32
	var aX, at, cD, aY, cE, cF, au, cG, g, N, cH, v, cI, cJ, O, cK int32
	var av, cL, cM, aw, cN, n, cO, cP, cQ, ax, cR, cS, cT, aZ, ay, cU int32
	var P, Q, R, S, cV, cW, cX, cY, cZ, c0, T, c1, c2, c3, a0, c4 int32
	var az, c5, p, U, c6, aA, c7, c8, c9, da, db, dc, V, dd, de, df int32
	var dg, W, aB, aC, aD, dh, di, dj, dk, dl, dm, dn, do, a1, a2, dp int32
	var dq, a3, dr, ds, dt, du, dv, dw, dx, X, dy, dz, dA, a4, dB, a5 int32
	var Y, dC, Z, aa, ab, ac, dD, dE, dF, dG, dH, dI, ad, dJ, dK, dL int32
	ae = 0
	a6 = m.G1
	if a6 == 2 {
		goto o
	}
	c = l0
	h = l1
	aE = ae
	aF = ae
p:
	bf = m.G1
	if bf == 2 {
		goto q
	}
	q = ae
r:
	bm = m.G1
	if bm == 0 {
		goto s
	}
	r = aE
	x = aF
t:
	bo = m.G1
	if bo|r == 0 {
		goto u
	}
	ag = r
v:
	bp = m.G1
	aI = 0
	if base.B2i32(bp == aI)|base.B2i32(q == aI) != 0 {
		goto w
	}
	ap = c
x:
	cb = m.G1
	if cb == 0 {
		Y = ap
		goto d
	}
	l = ap
	aR = ag
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	o = aR
A:
	ce = m.G1
	if ce == 0 {
		goto B
	}
C:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(q == 1) != 0 {
		goto D
	}
	aq = l
E:
	ci = m.G1
	if ci == 0 {
		Y = aq
		goto d
	}
	I = aq
F:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(q == 2) != 0 {
		goto G
	}
	az = I
H:
	c5 = m.G1
	if c5 == 0 {
		Y = az
		goto d
	}
	p = az
	U = o
e:
	c6 = m.G1
	if c6 != 0 {
		goto I
	}
	aA = x + 12
J:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(q == 3) != 0 {
		goto K
	}
	a5 = p
L:
	Y = a5
d:
	dC = m.G1
	if dC == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	bc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	be = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = bb
	h = be
	aE = bc
	aF = bd
	goto p
a:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = ac
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = x
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 16
	m.StepsLeft = b
	return 0
q:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	q = bl
	goto r
s:
	bn = m.G0
	af = bn - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = h
	r = c & 1
	x = af
	goto t
u:
	if c == 0 {
		p = c
		U = r
		goto e
	}
	if c&2 != 0 {
		p = c
		U = r
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = base.B2i32(aG&31 != 10)
	if aG&31 != 10 {
		l = c
		aR = aH
		goto y
	}
	ag = aH
	goto v
w:
	ah = 0
	bq = m.G1
	if bq == 2 {
		goto N
	}
	d = c
	i = h
	aJ = ah
	aK = ah
O:
	bz = m.G1
	if bz == 2 {
		goto P
	}
	s = ah
Q:
	bG = m.G1
	if bG == 0 {
		goto R
	}
	z = aJ
	A = aK
S:
	bI = m.G1
	if bI == 0 {
		goto T
	}
	aj = z
U:
	bJ = m.G1
	aO = 0
	if base.B2i32(bJ == aO)|base.B2i32(s == aO) != 0 {
		goto V
	}
	ak = i
W:
	bM = m.G1
	if bM == 0 {
		ao = ak
		goto j
	}
	f = ak
	B = aj
f:
	bN = m.G1
	if bN != 0 {
		goto X
	}
	t = base.B2i32(f == 0)
Y:
	bO = m.G1
	if bO == 0 {
		goto Z
	}
	C = f
aa:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(s == 1) != 0 {
		goto ab
	}
	am = C
ac:
	bT = m.G1
	if bT == 0 {
		ao = am
		goto j
	}
	k = am
g:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(s == 2) != 0 {
		goto ad
	}
	an = d
ae:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(s == 3) != 0 {
		goto af
	}
	aP = k
ag:
	ao = aP
j:
	b0 = m.G1
	if b0 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ca = m.G1
	if ca == 1 {
		Z = c
		aa = h
		ab = ag
		ac = 0
		goto a
	}
	ap = aQ
	goto x
N:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	bw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(y)+12))
	by = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = bv
	i = by
	aJ = bw
	aK = bx
	goto O
b:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = G
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = A
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	aQ = 0
	goto k
P:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	s = bF
	goto Q
R:
	bH = m.G0
	ai = bH - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = i
	z = base.B2i32(d == 0)
	A = ai
	goto S
T:
	if z != 0 {
		f = i
		B = z
		goto f
	}
	aL = d & 3
	if aL != 0 {
		f = i
		B = aL
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = base.B2i32(aM&31 != 14)
	if aM&31 != 14 {
		f = i
		B = aN
		goto f
	}
	aj = aN
	goto U
V:
	m.StepsLeft = b - 1
	bK = Fn4546(m, d, i)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		D = d
		E = i
		F = aj
		G = 0
		goto b
	}
	ak = bK
	goto W
X:
	t = B
	goto Y
Z:
	if t != 0 {
		k = f
		goto g
	}
	if f&3 != 0 {
		k = f
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if bP&31 != 4 {
		k = f
		goto g
	}
	C = A + 12
	goto aa
ab:
	al = 1
	m.StepsLeft = b - 1
	bR = Fn11034(m, d, 3729, al, C)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == al {
		D = d
		E = C
		F = t
		G = al
		goto b
	}
	am = bR
	goto ac
ad:
	m.StepsLeft = b - 1
	bV = Fn7697(m, d, 15, 25242123, 25221437)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		D = d
		E = k
		F = t
		G = 2
		goto b
	}
	an = bV
	goto ae
af:
	m.StepsLeft = b - 1
	bY = Fn8708(m, an, k)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		D = an
		E = k
		F = t
		G = 3
		goto b
	}
	aP = bY
	goto ag
ah:
	m.G0 = A + 16
	aQ = ao
	goto k
z:
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	o = cd&31 - 4
	goto A
B:
	switch o {
	case 0:
	default:
		p = l
		U = o
		goto e
	case 11:
		I = l
		goto F
	}
	goto C
D:
	m.StepsLeft = b - 1
	cg = Fn7476(m, l, h)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ch = m.G1
	if ch == aS {
		Z = l
		aa = h
		ab = o
		ac = aS
		goto a
	}
	aq = cg
	goto E
G:
	ar = 0
	ck = m.G1
	if ck == 2 {
		goto ai
	}
	e = I
	j = h
	aT = ar
	aU = ar
aj:
	ct = m.G1
	if ct == 2 {
		goto ak
	}
	u = ar
al:
	cA = m.G1
	if cA == 0 {
		goto am
	}
	K = aT
	L = aU
an:
	cC = m.G1
	if cC == 0 {
		goto ao
	}
	at = K
ap:
	cD = m.G1
	aY = 0
	if base.B2i32(cD == aY)|base.B2i32(u == aY) != 0 {
		goto aq
	}
	au = j
ar:
	cG = m.G1
	if cG == 0 {
		ay = au
		goto l
	}
	g = au
	N = at
h:
	cH = m.G1
	if cH != 0 {
		goto as
	}
	v = base.B2i32(g == 0)
at:
	cI = m.G1
	if cI == 0 {
		goto au
	}
	O = g
av:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(u == 1) != 0 {
		goto aw
	}
	aw = O
ax:
	cN = m.G1
	if cN == 0 {
		ay = aw
		goto l
	}
	n = aw
i:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(u == 2) != 0 {
		goto ay
	}
	ax = e
az:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(u == 3) != 0 {
		goto aA
	}
	aZ = n
aB:
	ay = aZ
l:
	cU = m.G1
	if cU == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	c4 = m.G1
	if c4 == 1 {
		Z = I
		aa = h
		ab = o
		ac = 2
		goto a
	}
	az = a0
	goto H
ai:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 16
	co = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(J)))
	cq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e = cp
	j = cs
	aT = cq
	aU = cr
	goto aj
c:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = S
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(T))) = P
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = L
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	a0 = 0
	goto m
ak:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	u = cz
	goto al
am:
	cB = m.G0
	as = cB - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = j
	K = base.B2i32(e == 0)
	L = as
	goto an
ao:
	if K != 0 {
		g = j
		N = K
		goto h
	}
	aV = e & 3
	if aV != 0 {
		g = j
		N = aV
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = base.B2i32(aW&31 != 14)
	if aW&31 != 14 {
		g = j
		N = aX
		goto h
	}
	at = aX
	goto ap
aq:
	m.StepsLeft = b - 1
	cE = Fn4546(m, e, j)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		P = e
		Q = j
		R = at
		S = 0
		goto c
	}
	au = cE
	goto ar
as:
	v = N
	goto at
au:
	if v != 0 {
		n = g
		goto i
	}
	if g&3 != 0 {
		n = g
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if cJ&31 != 4 {
		n = g
		goto i
	}
	O = L + 12
	goto av
aw:
	av = 1
	m.StepsLeft = b - 1
	cL = Fn11034(m, e, 3729, av, O)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == av {
		P = e
		Q = O
		R = v
		S = av
		goto c
	}
	aw = cL
	goto ax
ay:
	m.StepsLeft = b - 1
	cP = Fn7697(m, e, 15, 25242123, 25221437)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		P = e
		Q = n
		R = v
		S = 2
		goto c
	}
	ax = cP
	goto az
aA:
	m.StepsLeft = b - 1
	cS = Fn8708(m, ax, n)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		P = ax
		Q = n
		R = v
		S = 3
		goto c
	}
	aZ = cS
	goto aB
aC:
	m.G0 = L + 16
	a0 = ay
	goto m
I:
	aA = h
	goto J
K:
	c8 = m.G1
	if c8 == 2 {
		goto aD
	}
	W = p
	aB = 3745
	aC = 1
	aD = aA
aE:
	dh = m.G1
	di = m.G1
	if di == 2 {
		goto aF
	}
	a1 = 0
aG:
	if base.B2i32(dh == 0)|base.B2i32(a1 == 0) != 0 {
		goto aH
	}
	a3 = W
aI:
	dr = m.G1
	if dr == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dB = m.G1
	if dB == 1 {
		Z = p
		aa = aA
		ab = U
		ac = 3
		goto a
	}
	a5 = a4
	goto L
aD:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 16
	dc = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	de = *(*int32)(unsafe.Add(a, uint32(V)+4))
	df = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = dd
	aB = de
	aC = df
	aD = dg
	goto aE
aK:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aD
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	a4 = 0
	goto n
aF:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	a1 = do
	goto aG
aH:
	a2 = 1
	m.StepsLeft = b - 1
	dp = Fn10948(m, W, aB, aC, aD, a2)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == a2 {
		goto aK
	}
	a3 = dp
	goto aI
aJ:
	a4 = a3
	goto n
M:
	m.G0 = x + 16
	m.StepsLeft = b
	return Y
}
func Fn4555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, an, ao, ap, aq, ar, i, as, at, au, av, aw, n, d, f, P int32
	var Q, ax, ay, az, aA, aB, aC, aD, j, aE, aF, C, R, o, D, aG int32
	var S, E, aH, aI, aJ, aK, aL, g, aM, aN, aO, aP, aQ, aR, F, p int32
	var q, r, T, U, aS, aT, aU, aV, aW, aX, aY, G, aZ, a0, H, V int32
	var a1, a2, a3, s, t, I, a4, W, X, a5, a6, e, a7, a8, Y, u int32
	var v, J, a9, Z, aa, ab, ba, ac, ad, ae, af, bb, ag, bc, bd, ah int32
	var ai, aj, ak, be, bf, bg, bh, bi, bj, h, bk, bl, bm, al, bn, c int32
	var bo, k, bp, bq, am, br, bs, w, bt, K, L, bu, bv, N, bw, O int32
	var bx, by, bz, bA, bB, x, y, z, A, bC, bD, bE, bF, bG, bH, l int32
	var bI, bJ, bK int32
	B = 0
	an = m.G1
	if an == 2 {
		goto h
	}
	n = l0
	d = l1
	f = l2
	P = B
	Q = B
i:
	ax = m.G1
	if ax == 2 {
		goto j
	}
	j = B
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	o = P
	D = Q
m:
	aG = m.G1
	S = 0
	if base.B2i32(aG == S)|base.B2i32(j == S) != 0 {
		goto n
	}
	c = n
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	k = o
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
s:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
c:
	bs = m.G1
	if bs == 0 {
		goto u
	}
	w = d
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	L = w
x:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
z:
	N = L
e:
	bw = m.G1
	if bw != 0 {
		goto A
	}
	O = base.B2i32(c == 0)
B:
	bx = m.G1
	if bx == 0 {
		goto C
	}
D:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
a:
	bB = m.G1
	if bB == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	au = *(*int32)(unsafe.Add(a, uint32(i)+12))
	av = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = as
	d = aw
	f = at
	P = au
	Q = av
	goto i
b:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = A
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = D
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	m.StepsLeft = b
	return 0
j:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	j = aD
	goto k
l:
	aF = m.G0
	C = aF - 16
	m.G0 = C
	R = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = R
	o = R
	D = C
	goto m
n:
	E = 0
	aH = m.G1
	if aH == 2 {
		goto G
	}
	F = o
	p = n
	q = 14
	r = 20
	T = E
	U = E
H:
	aS = m.G1
	if aS == 2 {
		goto I
	}
	G = E
J:
	aZ = m.G1
	if aZ == 0 {
		goto K
	}
	s = F
	t = T
	I = U
L:
	a4 = m.G1
	W = 0
	if base.B2i32(a4 == W)|base.B2i32(G == W) != 0 {
		goto M
	}
	e = s
N:
	a7 = m.G1
	a8 = m.G1
	if a8 != 0 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if e&3 != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u&31 != 26 {
		goto d
	}
	if u&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u & -131078
	aa = u
	ab = Y
P:
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	ac = aa
	ad = ab
	ae = base.B2i32(ba&64 == 0)
Q:
	if ae != 0 {
		goto R
	}
	af = 1
S:
	if af != 0 {
		goto T
	}
U:
	bd = m.G1
	if bd == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bn = m.G1
	if bn == 1 {
		x = n
		y = d
		z = o
		A = 0
		goto b
	}
	c = al
	goto o
G:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 24
	aL = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = aM
	p = aR
	q = aN
	r = aO
	T = aP
	U = aQ
	goto H
g:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ak
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 24
	al = 0
	goto f
I:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	G = aY
	goto J
K:
	a0 = m.G0
	H = a0 - 16
	m.G0 = H
	V = 12
	a1 = *(*int32)(unsafe.Add(a, uint32(F+28)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+V)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+328)))
	s = a3
	t = H
	I = H + V
	goto L
M:
	X = 1
	m.StepsLeft = b - 1
	a5 = Fn5662(m, s, p, q, X, r, I)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == X {
		ah = s
		ai = q
		aj = r
		ak = 0
		goto g
	}
	e = a5
	goto N
O:
	ac = q
	ad = r
	ae = p
	goto Q
d:
	v = int32(uint32(Y-12) >> 2)
	J = 127
	a9 = base.B2i32(uint32(v) < uint32(J))
	if uint32(v) < uint32(J) {
		goto W
	}
	Z = J
X:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = Z<<19 | 1610612736
	aa = a9
	ab = v
	goto P
W:
	Z = v
	goto X
R:
	af = a7
	goto S
T:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(G == 1) != 0 {
		goto Y
	}
Z:
	goto U
Y:
	m.StepsLeft = b - 1
	Fn5663(m, e)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bc = m.G1
	if bc == ag {
		ah = e
		ai = ac
		aj = ad
		ak = ag
		goto g
	}
	goto Z
V:
	m.G0 = t + 16
	al = e
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = d
	k = base.B2i32(d == 0)
	goto q
r:
	if k != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn5669(m, c, d)
	a = m.M
	b = m.StepsLeft
	am = 1
	br = m.G1
	if br == am {
		x = c
		y = d
		z = k
		A = am
		goto b
	}
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = f
	w = base.B2i32(f == 0)
	goto v
w:
	if w != 0 {
		N = w
		goto e
	}
	K = f & 3
	if K != 0 {
		N = K
		goto e
	}
	L = K
	goto x
y:
	m.StepsLeft = b - 1
	Fn5669(m, c, f)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		x = c
		y = L
		z = k
		A = 2
		goto b
	}
	goto z
A:
	O = N
	goto B
C:
	if O != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if by&8 != 0 {
		goto a
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn10641(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		x = c
		y = O
		z = k
		A = 3
		goto b
	}
	goto a
F:
	m.G0 = D + 16
	m.StepsLeft = b
	return c
}
func Fn4604(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aw, ax, ay, az, aA, p, aB, aC, aD, aE, c, e, ad, ae, aF int32
	var aG, aH, aI, aJ, aK, aL, k, aM, aN, L, l, q, aO, af, ag, N int32
	var aP, ah, O, aQ, aR, aS, aT, aU, n, aV, aW, aX, aY, f, r, ai int32
	var aj, aZ, a0, a1, a2, a3, a4, a5, s, a6, a7, ak, P, t, a8, u int32
	var a9, v, ba, al, bb, bc, am, bd, w, x, be, bf, an, bg, d, bh int32
	var bi, bj, bk, g, bl, Q, R, S, T, bm, bn, bo, bp, bq, br, o int32
	var bs, bt, bu, ao, bv, U, bw, h, ap, bx, by, i, bz, bA, bB, aq int32
	var bC, V, bD, y, bE, bF, bG, W, bH, j, z, bI, X, bJ, bK, bL int32
	var bM, bN, bO, A, bP, bQ, bR, bS, B, Y, Z, aa, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, ar, as, b1, b2, at, b3, b4, b5, b6, b7, b8, b9 int32
	var C, ca, cb, cc, au, cd, av, D, ce, E, F, G, H, cf, cg, ch int32
	var ci, cj, ck, I, cl, cm, cn int32
	var co, ab, cp, J, ac float64
	K = 0
	aw = m.G1
	if aw == 2 {
		goto h
	}
	c = l0
	e = l1
	ad = K
	ae = K
i:
	aF = m.G1
	if aF == 2 {
		goto j
	}
	k = K
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	l = ad
	q = ae
m:
	aO = m.G1
	if aO|l == 0 {
		goto n
	}
	N = l
o:
	aP = m.G1
	ah = 0
	if base.B2i32(aP == ah)|base.B2i32(k == ah) != 0 {
		goto p
	}
	U = c
q:
	bw = m.G1
	if bw == 0 {
		D = U
		goto c
	}
	h = U
	ap = N
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	i = ap
t:
	bz = m.G1
	if bz == 0 {
		goto u
	}
v:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	V = h
x:
	bD = m.G1
	if bD == 0 {
		D = V
		goto c
	}
	y = V
y:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	W = y
A:
	bH = m.G1
	if bH == 0 {
		D = W
		goto c
	}
	j = W
	z = i
d:
	bI = m.G1
	if bI != 0 {
		goto B
	}
	X = q + 12
C:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
	av = j
E:
	D = av
c:
	ce = m.G1
	if ce == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
	c = aB
	e = aE
	ad = aC
	ae = aD
	goto i
b:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = H
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(I))) = E
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = q
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	m.StepsLeft = b
	return 0
j:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	k = aL
	goto k
l:
	aN = m.G0
	L = aN - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = e
	l = c & 1
	q = L
	goto m
n:
	if c == 0 {
		j = c
		z = l
		goto d
	}
	if c&2 != 0 {
		j = c
		z = l
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = base.B2i32(af&31 != 10)
	if af&31 != 10 {
		h = c
		ap = ag
		goto r
	}
	N = ag
	goto o
p:
	O = 0
	aQ = m.G1
	if aQ == 2 {
		goto G
	}
	f = c
	r = e
	ai = O
	aj = O
	ab = float64(0)
H:
	aZ = m.G1
	if aZ == 2 {
		goto I
	}
	s = O
J:
	a6 = m.G1
	if a6 == 0 {
		goto K
	}
	P = ai
	t = aj
L:
	a8 = m.G1
	if a8|P == 0 {
		goto M
	}
	v = P
N:
	ba = m.G1
	al = 0
	if base.B2i32(ba == al)|base.B2i32(s == al) != 0 {
		goto O
	}
	J = ab
P:
	bc = m.G1
	if bc == 0 {
		goto Q
	}
	w = f
	x = r
R:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(s == 1) != 0 {
		goto S
	}
	d = v
T:
	bh = m.G1
	if bh == 0 {
		goto U
	}
V:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(s == 2) != 0 {
		goto W
	}
X:
	g = d
a:
	bl = m.G1
	if bl == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bv = m.G1
	if bv == 1 {
		E = c
		F = e
		G = N
		H = 0
		goto b
	}
	U = ao
	goto q
G:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	co = *(*float64)(unsafe.Add(a, uint32(n)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = aV
	r = aY
	ai = aW
	aj = aX
	ab = co
	goto H
e:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = T
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = ac
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 24
	ao = 0
	goto f
I:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	s = a5
	goto J
K:
	a7 = m.G0
	ak = a7 - 16
	m.G0 = ak
	P = f & 1
	t = ak
	goto L
M:
	u = 2
	if f == 0 {
		g = u
		goto a
	}
	if f&2 != 0 {
		g = u
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a9&31 != 10 {
		g = u
		goto a
	}
	v = u
	goto N
O:
	m.StepsLeft = b - 1
	cp = Fn7527(m, f, r)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		Q = f
		R = r
		S = v
		ac = ab
		T = 0
		goto e
	}
	J = cp
	goto P
Q:
	m.StepsLeft = b - 1
	am = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = am
	bd = *(*int32)(unsafe.Add(a, _consts[29]))
	w = am
	x = bd
	goto R
S:
	m.StepsLeft = b - 1
	bf = Fn5664(m, w, x, 4, 20)
	a = m.M
	b = m.StepsLeft
	an = 1
	bg = m.G1
	if bg == an {
		Q = w
		R = x
		S = v
		ac = J
		T = an
		goto e
	}
	d = bf
	goto T
U:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = J
	if d == 0 {
		g = d
		goto a
	}
	if d&3 != 0 {
		g = d
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bi&8 != 0 {
		g = d
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn10641(m, d)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		Q = w
		R = x
		S = d
		ac = J
		T = 2
		goto e
	}
	goto X
Y:
	m.G0 = t + 16
	ao = g
	goto f
s:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	i = by&31 - 4
	goto t
u:
	switch i {
	case 0:
	default:
		j = h
		z = i
		goto d
	case 11:
		y = h
		goto y
	}
	goto v
w:
	m.StepsLeft = b - 1
	bB = Fn7476(m, h, e)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bC = m.G1
	if bC == aq {
		E = h
		F = e
		G = i
		H = aq
		goto b
	}
	V = bB
	goto x
z:
	m.StepsLeft = b - 1
	bF = Fn8710(m, y, e)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		E = y
		F = e
		G = i
		H = 2
		goto b
	}
	W = bF
	goto A
B:
	X = e
	goto C
D:
	bK = m.G1
	if bK == 2 {
		goto Z
	}
	B = j
	Y = 3729
	Z = 1
	aa = X
aa:
	bT = m.G1
	bU = m.G1
	if bU == 2 {
		goto ab
	}
	ar = 0
ac:
	if base.B2i32(bT == 0)|base.B2i32(ar == 0) != 0 {
		goto ad
	}
	at = B
ae:
	b3 = m.G1
	if b3 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cd = m.G1
	if cd == 1 {
		E = j
		F = X
		G = z
		H = 3
		goto b
	}
	av = au
	goto E
Z:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bP
	Y = bQ
	Z = bR
	aa = bS
	goto aa
ag:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aa
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	au = 0
	goto g
ab:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ar = b0
	goto ac
ad:
	as = 1
	m.StepsLeft = b - 1
	b1 = Fn10948(m, B, Y, Z, aa, as)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == as {
		goto ag
	}
	at = b1
	goto ae
af:
	au = at
	goto g
F:
	m.G0 = q + 16
	m.StepsLeft = b
	return D
}
func Fn4669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, K, L, N, O, P, e, Q, R, S, T, U, V, W, c, g int32
	var o, d, y, z, A, X, Y, Z, aa, ab, ac, ad, q, ae, r, i int32
	var af, ag, s, ah, ai, B, aj, p, j, k, ak, C, al, am, l, an int32
	var t, ao, u, v, ap, aq, D, ar, w, as, x, E, F, at, G, h int32
	var au, H, I, J, av, aw, ax, ay, az, aA, f, aB, aC, aD int32
	n = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	c = l0
	g = l1
	o = l2
	d = l3
	y = n
	z = n
	A = n
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	q = n
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	r = y
	i = z
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	s = r
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	p = s
	j = i
	k = A
m:
	ak = m.G1
	C = 0
	if base.B2i32(ak == C)|base.B2i32(q == C) != 0 {
		goto n
	}
	l = p
o:
	an = m.G1
	if an == 0 {
		goto p
	}
	u = l
	v = k
q:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
	w = c
s:
	as = m.G1
	if base.B2i32(as == 0)&base.B2i32(127 < uint32(w)) != 0 {
		h = j
		goto a
	}
	x = w
	E = u
	F = j
t:
	at = m.G1
	if at == 0 {
		goto u
	}
	G = F
v:
	h = G
a:
	au = m.G1
	if au == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	g = W
	o = R
	d = S
	y = T
	z = U
	A = V
	goto e
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = J
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 28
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
	q = ad
	goto g
h:
	r = base.B2i32(uint32(g) <= uint32(c))
	i = -1
	goto i
j:
	if r != 0 {
		h = i
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	s = base.B2i32(ag != 1)
	goto k
l:
	if s != 0 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	if ai&1 != 0 {
		goto c
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if B < 0 {
		h = i
		goto a
	}
	x = B
	E = 1
	F = i
	goto t
c:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	p = aj
	j = -1
	k = g - c
	goto m
n:
	m.StepsLeft = b - 1
	al = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, c, g, d)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		H = p
		I = k
		J = 0
		goto b
	}
	l = al
	goto o
p:
	if k < l {
		goto x
	}
	t = l
y:
	if t <= 0 {
		h = j
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+20)))
	u = t
	v = ao
	goto q
x:
	t = l ^ -1 + k
	goto y
r:
	m.StepsLeft = b - 1
	aq = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, c, g, d)
	a = m.M
	b = m.StepsLeft
	D = 1
	ar = m.G1
	if ar == D {
		H = u
		I = v
		J = D
		goto b
	}
	w = aq
	goto s
u:
	if o == 0 {
		h = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	G = x
	goto v
w:
	m.StepsLeft = b
	return h
}
func Fn4731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var by, bz, bA, bB, bC, S, bD, bE, bF, B, T, C, bG, bH, bI, bJ int32
	var bK, bL, bM, e, bN, bO, aO, U, aP, bP, bQ, bR, V, aQ, bS, aR int32
	var bT, bU, D, aS, aT, bV, aU, E, W, bW, aV, n, bX, bY, bZ, b0 int32
	var b1, f, b2, b3, b4, b5, b6, b7, F, X, Y, Z, aa, aW, b8, b9 int32
	var ca, cb, cc, cd, ce, aX, cf, cg, ab, ch, aY, ci, cj, aZ, ck, cl int32
	var cm, cn, co, cp, cq, g, cr, cs, ct, a0, cu, ac, cv, h, o, cw int32
	var a1, a2, cx, a3, ad, a4, cy, cz, ae, af, cA, p, cB, cC, cD, cE int32
	var cF, q, cG, cH, cI, cJ, cK, r, i, a5, a6, ag, cL, cM, cN, cO int32
	var cP, cQ, cR, G, cS, cT, a7, cU, cV, ah, c, cW, H, cX, a8, cY int32
	var cZ, I, c0, c1, J, c2, c3, a9, c4, ai, c5, c6, c7, aj, ak, al int32
	var c8, ba, c9, da, db, am, an, ao, ap, aq, dc, dd, de, df, dg, dh int32
	var s, di, dj, dk, bb, dl, j, t, dm, bc, ar, dn, do, dp, dq, dr int32
	var K, ds, dt, du, dv, as, at, au, av, dw, dx, dy, dz, dA, dB, dC int32
	var dD, bd, be, dE, dF, u, dG, dH, dI, dJ, dK, dL, dM, L, dN, dO int32
	var dP, bf, dQ, v, dR, N, dS, dT, dU, dV, dW, k, dX, dY, dZ, d0 int32
	var d1, d2, aw, O, ax, w, ay, bg, d3, d4, d5, d6, d7, d8, d9, az int32
	var ea, eb, d, aA, P, aB, x, ec, bh, aC, ed, bi, bj, ee, ef, aD int32
	var eg, bk, aE, aF, eh, ei, bl, ej, bm, ek, bn, bo, bp, bq, el, em int32
	var en, eo, ep, eq, l, er, es, et, br, eu, bs, ev, ew, Q, aG, ex int32
	var bt, ey, ez, eA, eB, eC, aH, eD, eE, eF, R, aI, aJ, eG, eH, eI int32
	var eJ, eK, eL, eM, aK, eN, bu, eO, eP, aL, eQ, bv, eR, eS, bw, bx int32
	var eT, eU, eV, eW, eX, eY, aM, eZ, e0, e1, e2, e3, y, z, A, e4 int32
	var e5, e6, e7, e8, e9, aN, fa, fb, fc int32
	_ = c9
	by = m.G1
	if by == 2 {
		goto l
	}
	B = l0
	T = l1
	C = l2
m:
	bG = m.G1
	if bG == 2 {
		goto n
	}
	e = 0
o:
	bN = m.G1
	if bN == 0 {
		goto p
	}
	E = B
	W = T
q:
	bW = m.G1
	aV = 0
	if base.B2i32(bW == aV)|base.B2i32(e == aV) != 0 {
		goto r
	}
	ac = E
s:
	cv = m.G1
	if cv == 0 {
		goto t
	}
	h = ac
	o = W
u:
	cw = m.G1
	if cw == 0 {
		goto v
	}
	ae = h
	af = o
w:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	j = ae
	t = af
c:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	v = t
A:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	bs = j
C:
	ev = m.G1
	if ev == 0 {
		goto D
	}
	Q = bs
	aG = v
d:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	e3 = m.G1
	if e3 == 0 {
		goto G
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
	S = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	bE = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(S)+8))
	B = bD
	T = bE
	C = bF
	goto m
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = A
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = y
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = C
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 12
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
	e = bM
	goto o
p:
	if B != 0 {
		h = B
		o = T
		goto u
	}
	bO = m.G0
	aO = 16
	U = bO - aO
	m.G0 = U
	m.StepsLeft = b - 1
	aP = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aP
	bP = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	m.StepsLeft = b - 1
	bQ = Fn10862(m, bP)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + aO
	if bQ != 0 {
		goto H
	}
	bR = m.G0
	V = bR - 16
	m.G0 = V
	m.StepsLeft = b - 1
	aQ = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aQ
	bS = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	aR = Fn10886(m, bS)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto I
	}
	D = 0
J:
	m.G0 = V + 16
	aS = 0
	aT = base.B2i32(D&1 == aS)
	if aT == aS {
		goto K
	}
	m.StepsLeft = b - 1
	bV = Fn10035(m, D)
	a = m.M
	b = m.StepsLeft
	aU = bV
L:
	E = aU
	W = aT
	goto q
H:
	j = 2295
	t = 2
	goto c
I:
	bT = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+32)))
	D = bU
	goto J
K:
	aU = D<<8 | 14
	goto L
r:
	n = 0
	bX = m.G1
	if bX == 2 {
		goto M
	}
	F = C
	X = E
	Y = n
	Z = n
	aa = n
	aW = n
N:
	b8 = m.G1
	if b8 == 2 {
		goto O
	}
	aX = n
P:
	cf = m.G1
	if cf == 0 {
		goto Q
	}
	ab = aW
R:
	ch = m.G1
	aY = 0
	if base.B2i32(ch == aY)|base.B2i32(aX == aY) != 0 {
		goto S
	}
	aZ = F
T:
	ck = m.G1
	if ck == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cu = m.G1
	if cu == 1 {
		y = E
		z = W
		A = 0
		goto a
	}
	ac = a0
	goto s
M:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 24
	b1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	F = b2
	X = b3
	Y = b4
	Z = b5
	aa = b6
	aW = b7
	goto N
V:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ab
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 24
	a0 = 0
	goto e
O:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aX = ce
	goto P
Q:
	m.StepsLeft = b - 1
	cg = Fn5310(m)
	a = m.M
	b = m.StepsLeft
	ab = cg
	goto R
S:
	m.StepsLeft = b - 1
	ci = Fn4933(m, F, X, Y, Z, aa, ab)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto V
	}
	aZ = ci
	goto T
U:
	a0 = aZ
	goto e
t:
	m.StepsLeft = b
	return ac
v:
	if h <= 0 {
		Q = h
		aG = o
		goto d
	}
	if h != 1 {
		Q = h
		aG = o
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	a2 = 2296
	cx = m.G0
	a3 = 16
	ad = cx - a3
	m.G0 = ad
	m.StepsLeft = b - 1
	a4 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = a4
	cy = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	m.StepsLeft = b - 1
	cz = Fn10862(m, cy)
	a = m.M
	b = m.StepsLeft
	m.G0 = ad + a3
	if base.B2i32(cz != 0) == 0 {
		j = a2
		t = a1
		goto c
	}
	ae = a2
	af = a1
	goto w
x:
	p = 0
	cB = m.G1
	if cB == 2 {
		goto W
	}
	r = 25289323
	i = p
	a5 = p
	a6 = p
	ag = p
X:
	cL = m.G1
	if cL == 2 {
		goto Y
	}
	G = p
Z:
	cS = m.G1
	if cS == 0 {
		goto aa
	}
	ah = a5
	c = a6
ab:
	cW = m.G1
	if cW == 0 {
		goto ac
	}
	H = ah
ad:
	cX = m.G1
	a8 = 0
	if base.B2i32(cX == a8)|base.B2i32(G == a8) != 0 {
		goto ae
	}
	I = H
af:
	c0 = m.G1
	if c0 == 0 {
		goto ag
	}
	J = ag
ah:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(G == 1) != 0 {
		goto ai
	}
	ai = i
aj:
	c5 = m.G1
	if c5 == 0 {
		goto ak
	}
	aj = r
	ak = ai
	al = I
al:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(G == 2) != 0 {
		goto am
	}
f:
	db = m.G1
	if db == 0 {
		goto an
	}
g:
	bb = 1
	dl = m.G1
	if dl == bb {
		y = ae
		z = af
		A = bb
		goto a
	}
	goto y
W:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 20
	cF = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(q)))
	cH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = cG
	i = cK
	a5 = cH
	a6 = cI
	ag = cJ
	goto X
b:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aq
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ap
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 20
	goto g
Y:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	G = cR
	goto Z
aa:
	cT = m.G0
	a7 = cT - 16
	m.G0 = a7
	m.StepsLeft = b - 1
	cU = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	ah = base.B2i32(cV == 2)
	c = a7
	goto ab
ac:
	if ah != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	H = c + 8
	goto ad
ae:
	m.StepsLeft = b - 1
	cY = Fn11179(m, H)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		am = r
		an = i
		ao = H
		ap = ag
		aq = 0
		goto b
	}
	I = cY
	goto af
ag:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = c1
	goto ah
ai:
	m.StepsLeft = b - 1
	c3 = Fn5107(m, 0, I, J, r, i)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	c4 = m.G1
	if c4 == a9 {
		am = r
		an = i
		ao = I
		ap = J
		aq = a9
		goto b
	}
	ai = c3
	goto aj
ak:
	c6 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	c7 = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = c6
	ak = c7
	al = c + 12
	goto al
am:
	ba = 1
	m.StepsLeft = b - 1
	c9 = Fn11034(m, aj, ak, ba, al)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == ba {
		am = aj
		an = ak
		ao = al
		ap = J
		aq = 2
		goto b
	}
	goto f
an:
	m.G0 = c + 16
	goto g
z:
	bc = 2
	ar = 0
	dn = m.G1
	if dn == bc {
		goto ao
	}
	as = bc
	at = t
	au = ar
	av = ar
ap:
	dw = m.G1
	dx = m.G1
	if dx == 2 {
		goto aq
	}
	bd = ar
ar:
	if base.B2i32(dw == 0)|base.B2i32(bd == 0) != 0 {
		goto as
	}
	u = av
at:
	dG = m.G1
	if dG == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dQ = m.G1
	if dQ == 1 {
		y = j
		z = t
		A = 2
		goto a
	}
	v = bf
	goto A
ao:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 16
	dr = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(K)))
	dt = *(*int32)(unsafe.Add(a, uint32(K)+4))
	du = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(K)+12))
	as = ds
	at = dt
	au = du
	av = dv
	goto ap
av:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = be
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(L))) = as
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = av
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 16
	bf = 0
	goto h
aq:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bd = dD
	goto ar
as:
	be = 0
	m.StepsLeft = b - 1
	dE = Fn5665(m, be, 20506, 16)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto av
	}
	u = dE
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = au
	*(*int32)(unsafe.Add(a, uint32(u+8))) = at
	*(*int32)(unsafe.Add(a, uint32(u+4))) = as
	bf = u
	goto h
B:
	N = 0
	dS = m.G1
	if dS == 2 {
		goto aw
	}
	aw = C
	O = 3169
	ax = N
	w = j
	ay = v
	bg = N
ax:
	d3 = m.G1
	if d3 == 2 {
		goto ay
	}
	az = N
az:
	ea = m.G1
	if ea == 0 {
		goto aA
	}
	P = aw
	aB = ax
	x = bg
aB:
	ec = m.G1
	if P != 0 {
		goto aC
	}
	bh = 1
aD:
	aC = 0
	ed = m.G1
	if base.B2i32(ed == aC)|base.B2i32(az == aC) != 0 {
		goto aE
	}
	bi = aC
aF:
	if bi != 0 {
		goto aG
	}
	aD = aB
aH:
	eg = m.G1
	if eg == 0 {
		goto aI
	}
	aE = P
	aF = O
aJ:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(az == 1) != 0 {
		goto aK
	}
	bm = w
aL:
	ek = m.G1
	if ek == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eu = m.G1
	if eu == 1 {
		y = j
		z = v
		A = 3
		goto a
	}
	bs = br
	goto C
aw:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 24
	dW = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	dY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aw = dX
	O = dY
	ax = dZ
	w = d0
	ay = d1
	bg = d2
	goto ax
j:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bq
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 24
	br = 0
	goto i
ay:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	az = d9
	goto az
aA:
	eb = m.G0
	d = eb - 32
	m.G0 = d
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aw
	P = base.B2i32(w == aA)
	aB = aA
	x = d
	goto aB
aC:
	bh = ec
	goto aD
aE:
	bi = bh
	goto aF
aG:
	bj = 0
	m.StepsLeft = b - 1
	ee = Fn8127(m, w, ay, bj, -1)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		bn = P
		bo = O
		bp = aB
		bq = bj
		goto j
	}
	aD = ee
	goto aH
aI:
	bk = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = bk
	aE = x + 8
	aF = bk
	goto aJ
aK:
	m.StepsLeft = b - 1
	ei = Fn11122(m, 5071, aE, aD, aF)
	a = m.M
	b = m.StepsLeft
	bl = 1
	ej = m.G1
	if ej == bl {
		bn = aE
		bo = aF
		bp = aD
		bq = bl
		goto j
	}
	bm = ei
	goto aL
aM:
	m.G0 = x + 32
	br = bm
	goto i
D:
	ew = *(*int32)(unsafe.Add(a, uint32(v+4)))
	m.StepsLeft = b
	return ew
E:
	bt = 1
	ey = m.G1
	if ey == 2 {
		goto aN
	}
	R = Q
	aI = bt
	aJ = bt
aO:
	eG = m.G1
	if eG == 2 {
		goto aP
	}
	aK = 0
aQ:
	eN = m.G1
	bu = 0
	if base.B2i32(eN == bu)|base.B2i32(aK == bu) != 0 {
		goto aR
	}
	aL = R
aS:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(aK == 1) != 0 {
		goto aT
	}
aU:
	eS = m.G1
	if eS == 0 {
		goto aV
	}
aW:
	e2 = m.G1
	if e2 == 1 {
		y = Q
		z = aG
		A = 4
		goto a
	}
	goto F
aN:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 12
	eC = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(aH)))
	eE = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	R = eD
	aI = eE
	aJ = eF
	goto aO
k:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = bx
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bw
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aJ
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 12
	goto aW
aP:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	aK = eM
	goto aQ
aR:
	m.StepsLeft = b - 1
	eO = Fn10881(m, R, aI, aJ)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		bw = R
		bx = 0
		goto k
	}
	aL = eO
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5273(m, aL)
	a = m.M
	b = m.StepsLeft
	bv = 1
	eR = m.G1
	if eR == bv {
		bw = aL
		bx = bv
		goto k
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4738(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, b5, b6, b7, b8, b9, ai, ca, cb, cc, r, a1, aj, cd, ce, cf int32
	var cg, ch, ci, cj, c, ck, cl, a2, ak, a3, cm, cn, F, co, cp, al int32
	var a4, cq, a5, cr, cs, G, a6, a7, ct, a8, H, am, cu, a9, I, cv int32
	var cw, cx, cy, cz, f, cA, cB, cC, cD, cE, cF, J, an, ao, ap, aq int32
	var ba, cG, cH, cI, cJ, cK, cL, cM, bb, cN, cO, ar, cP, bc, cQ, cR int32
	var bd, cS, cT, cU, cV, cW, cX, cY, g, cZ, c0, c1, be, c2, as, c3 int32
	var d, at, K, c4, h, c5, c6, c7, c8, c9, s, da, db, dc, dd, de int32
	var bf, bg, bh, au, L, df, dg, dh, di, dj, dk, dl, N, dm, dn, bi int32
	var do, dp, t, O, P, dq, bj, dr, bk, ds, dt, av, du, Q, dv, bl int32
	var R, dw, dx, bm, dy, u, dz, bn, bo, aw, ax, dA, dB, dC, bp, dD int32
	var bq, dE, ay, az, aA, aB, dF, dG, dH, dI, dJ, dK, v, dL, dM, dN int32
	var br, bs, dO, w, dP, i, dQ, dR, dS, dT, dU, x, dV, dW, dX, dY int32
	var dZ, bt, bu, bv, aC, S, d0, d1, d2, d3, d4, d5, d6, T, d7, d8 int32
	var bw, d9, ea, y, U, V, eb, bx, ec, by, ed, ee, aD, ef, W, eg int32
	var bz, X, eh, ei, bA, ej, z, ek, bB, bC, aE, aF, el, em, en, bD int32
	var eo, bE, ep, aG, aH, aI, aJ, eq, er, es, et, eu, ev, A, ew, ex int32
	var ey, bF, ez, B, eA, aK, eB, eC, eD, eE, eF, Y, eG, eH, eI, eJ int32
	var aL, aM, aN, aO, eK, eL, eM, eN, eO, eP, eQ, eR, bG, bH, eS, eT int32
	var C, eU, eV, eW, eX, eY, eZ, e0, Z, e1, e2, e3, bI, e4, j, e5 int32
	var aa, e6, e7, e8, e9, fa, k, fb, fc, fd, fe, ff, fg, aP, ab, aQ int32
	var D, aR, bJ, fh, fi, fj, fk, fl, fm, fn, aS, fo, fp, e, aT, ac int32
	var aU, E, fq, bK, aV, fr, bL, bM, fs, ft, aW, fu, bN, aX, aY, fv int32
	var fw, bO, fx, bP, fy, bQ, bR, bS, bT, fz, fA, fB, fC, fD, fE, l int32
	var fF, fG, fH, bU, fI, bV, fJ, fK, fL, ad, aZ, fM, bW, fN, fO, fP int32
	var fQ, fR, bX, fS, fT, ae, bY, fU, fV, fW, fX, fY, fZ, f0, bZ, f1 int32
	var f2, af, ag, f3, b0, f4, f5, b1, f6, f7, f8, f9, ga, gb, gc, b2 int32
	var gd, ge, gf, b3, gg, b4, gh, n, o, p, q, gi, gj, gk, gl, gm int32
	var gn, a0, gp, gq, gr int32
	ah = 0
	b5 = m.G1
	if b5 == 2 {
		goto k
	}
	r = l0
	a1 = ah
	aj = ah
l:
	cd = m.G1
	if cd == 2 {
		goto m
	}
	c = ah
n:
	ck = m.G1
	if ck == 0 {
		goto o
	}
	F = a1
p:
	co = m.G1
	if co == 0 {
		goto q
	}
	H = F
	am = aj
r:
	cu = m.G1
	a9 = 0
	if base.B2i32(cu == a9)|base.B2i32(c == a9) != 0 {
		goto s
	}
	as = r
t:
	c3 = m.G1
	if c3 == 0 {
		goto u
	}
	d = as
	at = H
	K = am
v:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(c == 1) != 0 {
		goto w
	}
	w = at
x:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(c == 2) != 0 {
		goto y
	}
	B = K
z:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(c == 3) != 0 {
		goto A
	}
	j = w
B:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(c == 4) != 0 {
		goto C
	}
	bV = d
D:
	fJ = m.G1
	if fJ == 0 {
		goto E
	}
	ad = bV
	aZ = j
F:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(c == 5) != 0 {
		goto G
	}
	b4 = ad
H:
	gh = m.G1
	if gh == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 12
	b9 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(ai)))
	cb = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	r = ca
	a1 = cc
	aj = cb
	goto l
a:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = q
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = n
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = p
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 12
	m.StepsLeft = b
	return 0
m:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	c = cj
	goto n
o:
	cl = m.G0
	a2 = 16
	ak = cl - a2
	m.G0 = ak
	m.StepsLeft = b - 1
	a3 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = a3
	cm = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	m.StepsLeft = b - 1
	cn = Fn10862(m, cm)
	a = m.M
	b = m.StepsLeft
	m.G0 = ak + a2
	F = base.B2i32(cn != 0)
	goto p
q:
	if F != 0 {
		d = r
		at = F
		K = aj
		goto v
	}
	cp = m.G0
	al = cp - 16
	m.G0 = al
	m.StepsLeft = b - 1
	a4 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a4
	cq = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	m.StepsLeft = b - 1
	a5 = Fn10886(m, cq)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		goto J
	}
	G = 0
K:
	m.G0 = al + 16
	a6 = 0
	a7 = base.B2i32(G&1 == a6)
	if a7 == a6 {
		goto L
	}
	m.StepsLeft = b - 1
	ct = Fn10035(m, G)
	a = m.M
	b = m.StepsLeft
	a8 = ct
M:
	H = a8
	am = a7
	goto r
J:
	cr = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+32)))
	G = cs
	goto K
L:
	a8 = G<<8 | 14
	goto M
s:
	I = 0
	cv = m.G1
	if cv == 2 {
		goto N
	}
	J = r
	an = H
	ao = I
	ap = I
	aq = 2287
	ba = I
O:
	cG = m.G1
	if cG == 2 {
		goto P
	}
	bb = I
Q:
	cN = m.G1
	if cN == 0 {
		goto R
	}
	ar = ba
S:
	cP = m.G1
	bc = 0
	if base.B2i32(cP == bc)|base.B2i32(bb == bc) != 0 {
		goto T
	}
	bd = J
U:
	cS = m.G1
	if cS == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c2 = m.G1
	if c2 == 1 {
		n = r
		o = H
		p = am
		q = 0
		goto a
	}
	as = be
	goto t
N:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 24
	cz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	J = cA
	an = cB
	ao = cC
	ap = cD
	aq = cE
	ba = cF
	goto O
W:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ar
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 24
	be = 0
	goto d
P:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	bb = cM
	goto Q
R:
	m.StepsLeft = b - 1
	cO = Fn5310(m)
	a = m.M
	b = m.StepsLeft
	ar = cO
	goto S
T:
	m.StepsLeft = b - 1
	cQ = Fn4933(m, J, an, ao, ap, aq, ar)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto W
	}
	bd = cQ
	goto U
V:
	be = bd
	goto d
u:
	m.StepsLeft = b
	return as
w:
	h = 0
	c5 = m.G1
	if c5 == 2 {
		goto X
	}
	bf = h
	bg = h
	bh = h
	au = h
	L = h
Y:
	df = m.G1
	if df == 2 {
		goto Z
	}
	N = h
aa:
	dm = m.G1
	if dm == 0 {
		goto ab
	}
	t = bf
	O = bg
	P = bh
ac:
	dq = m.G1
	if O != 0 {
		goto ad
	}
	bj = 1
ae:
	if bj != 0 {
		goto af
	}
	Q = t
ag:
	dv = m.G1
	if dv == 0 {
		goto ah
	}
	R = O
ai:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(N == 1) != 0 {
		goto aj
	}
	u = Q
ak:
	dz = m.G1
	if dz == 0 {
		goto al
	}
	aw = R
	ax = L
am:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(N == 2) != 0 {
		goto an
	}
	bp = au
ao:
	dD = m.G1
	if dD == 0 {
		goto ap
	}
aq:
	bq = u
ar:
	dE = m.G1
	if dE == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = 1
	dO = m.G1
	if dO == bs {
		n = d
		o = at
		p = K
		q = bs
		goto a
	}
	w = br
	goto x
X:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 20
	c9 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	db = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(s)+16))
	de = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bf = da
	bg = de
	bh = db
	au = dd
	L = dc
	goto Y
b:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = aB
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = au
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 20
	br = 0
	goto e
Z:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	N = dl
	goto aa
ab:
	dn = m.G0
	bi = dn - 16
	m.G0 = bi
	do = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	dp = Fn5818(m, 24)
	a = m.M
	b = m.StepsLeft
	t = do
	O = base.B2i32(dp == 0)
	P = bi
	goto ac
ad:
	bj = dq
	goto ae
af:
	dr = m.G1
	bk = 0
	if base.B2i32(dr == bk)|base.B2i32(N == bk) != 0 {
		goto at
	}
	av = t
au:
	du = m.G1
	if du == 0 {
		bq = av
		goto ar
	}
	Q = av
	goto ag
at:
	m.StepsLeft = b - 1
	ds = Fn5665(m, t, 8199, 24)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		ay = t
		az = O
		aA = L
		aB = 0
		goto b
	}
	av = ds
	goto au
ah:
	m.StepsLeft = b - 1
	bl = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bl
	R = bl
	goto ai
aj:
	m.StepsLeft = b - 1
	dx = Fn5664(m, R, Q, 7, 24)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dy = m.G1
	if dy == bm {
		ay = Q
		az = R
		aA = L
		aB = bm
		goto b
	}
	u = dx
	goto ak
al:
	bn = u + 20
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = u + 12
	*(*int64)(unsafe.Add(a, uint32(bo))) = 0
	aw = bn
	ax = bo
	goto am
an:
	m.StepsLeft = b - 1
	dB = Fn5762(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		ay = u
		az = aw
		aA = ax
		aB = 2
		goto b
	}
	bp = dB
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = bp
	goto aq
as:
	m.G0 = P + 16
	br = bq
	goto e
y:
	i = 0
	dQ = m.G1
	if dQ == 2 {
		goto av
	}
	bt = i
	bu = i
	bv = i
	aC = i
	S = i
aw:
	d0 = m.G1
	if d0 == 2 {
		goto ax
	}
	T = i
ay:
	d7 = m.G1
	if d7 == 0 {
		goto az
	}
	y = bt
	U = bu
	V = bv
aA:
	eb = m.G1
	if U != 0 {
		goto aB
	}
	bx = 1
aC:
	if bx != 0 {
		goto aD
	}
	W = y
aE:
	eg = m.G1
	if eg == 0 {
		goto aF
	}
	X = U
aG:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(T == 1) != 0 {
		goto aH
	}
	z = W
aI:
	ek = m.G1
	if ek == 0 {
		goto aJ
	}
	aE = X
	aF = S
aK:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(T == 2) != 0 {
		goto aL
	}
	bD = aC
aM:
	eo = m.G1
	if eo == 0 {
		goto aN
	}
aO:
	bE = z
aP:
	ep = m.G1
	if ep == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ez = m.G1
	if ez == 1 {
		n = d
		o = w
		p = K
		q = 2
		goto a
	}
	B = bF
	goto z
av:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 20
	dU = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(x)))
	dW = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bt = dV
	bu = dZ
	bv = dW
	aC = dY
	S = dX
	goto aw
c:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = aJ
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aC
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 20
	bF = 0
	goto f
ax:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	T = d6
	goto ay
az:
	d8 = m.G0
	bw = d8 - 16
	m.G0 = bw
	d9 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	ea = Fn5818(m, 24)
	a = m.M
	b = m.StepsLeft
	y = d9
	U = base.B2i32(ea == 0)
	V = bw
	goto aA
aB:
	bx = eb
	goto aC
aD:
	ec = m.G1
	by = 0
	if base.B2i32(ec == by)|base.B2i32(T == by) != 0 {
		goto aR
	}
	aD = y
aS:
	ef = m.G1
	if ef == 0 {
		bE = aD
		goto aP
	}
	W = aD
	goto aE
aR:
	m.StepsLeft = b - 1
	ed = Fn5665(m, y, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		aG = y
		aH = U
		aI = S
		aJ = 0
		goto c
	}
	aD = ed
	goto aS
aF:
	m.StepsLeft = b - 1
	bz = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bz
	X = bz
	goto aG
aH:
	m.StepsLeft = b - 1
	ei = Fn5664(m, X, W, 7, 24)
	a = m.M
	b = m.StepsLeft
	bA = 1
	ej = m.G1
	if ej == bA {
		aG = W
		aH = X
		aI = S
		aJ = bA
		goto c
	}
	z = ei
	goto aI
aJ:
	bB = z + 20
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = z + 12
	*(*int64)(unsafe.Add(a, uint32(bC))) = 0
	aE = bB
	aF = bC
	goto aK
aL:
	m.StepsLeft = b - 1
	em = Fn5762(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		aG = z
		aH = aE
		aI = aF
		aJ = 2
		goto c
	}
	bD = em
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	*(*int32)(unsafe.Add(a, uint32(aE))) = bD
	goto aO
aQ:
	m.G0 = V + 16
	bF = bE
	goto f
A:
	aK = 0
	eB = m.G1
	if eB == 2 {
		goto aT
	}
	aL = w
	aM = B
	aN = aK
	aO = aK
aU:
	eK = m.G1
	eL = m.G1
	if eL == 2 {
		goto aV
	}
	bG = aK
aW:
	if base.B2i32(eK == 0)|base.B2i32(bG == 0) != 0 {
		goto aX
	}
	C = aO
aY:
	eU = m.G1
	if eU == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e4 = m.G1
	if e4 == 1 {
		n = d
		o = w
		p = B
		q = 3
		goto a
	}
	j = bI
	goto B
aT:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 16
	eF = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(Y)))
	eH = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aL = eG
	aM = eH
	aN = eI
	aO = eJ
	goto aU
a0:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = bH
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aL
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aO
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 16
	bI = 0
	goto g
aV:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bG = eR
	goto aW
aX:
	bH = 0
	m.StepsLeft = b - 1
	eS = Fn5665(m, bH, 20506, 16)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		goto a0
	}
	C = eS
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = aN
	*(*int32)(unsafe.Add(a, uint32(C+8))) = aM
	*(*int32)(unsafe.Add(a, uint32(C+4))) = aL
	bI = C
	goto g
C:
	aa = 0
	e6 = m.G1
	if e6 == 2 {
		goto a1
	}
	aP = d
	ab = 3169
	aQ = aa
	D = 2305
	aR = j
	bJ = aa
a2:
	fh = m.G1
	if fh == 2 {
		goto a3
	}
	aS = aa
a4:
	fo = m.G1
	if fo == 0 {
		goto a5
	}
	ac = aP
	aU = aQ
	E = bJ
a6:
	fq = m.G1
	if ac != 0 {
		goto a7
	}
	bK = 1
a8:
	aV = 0
	fr = m.G1
	if base.B2i32(fr == aV)|base.B2i32(aS == aV) != 0 {
		goto a9
	}
	bL = aV
ba:
	if bL != 0 {
		goto bb
	}
	aW = aU
bc:
	fu = m.G1
	if fu == 0 {
		goto bd
	}
	aX = ac
	aY = ab
be:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(aS == 1) != 0 {
		goto bf
	}
	bP = D
bg:
	fy = m.G1
	if fy == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fI = m.G1
	if fI == 1 {
		n = d
		o = j
		p = B
		q = 4
		goto a
	}
	bV = bU
	goto D
a1:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 24
	fa = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(k)))
	fc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aP = fb
	ab = fc
	aQ = fd
	D = fe
	aR = ff
	bJ = fg
	goto a2
i:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = bT
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = E
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 24
	bU = 0
	goto h
a3:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	aS = fn
	goto a4
a5:
	fp = m.G0
	e = fp - 32
	m.G0 = e
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aP
	ac = base.B2i32(D == aT)
	aU = aT
	E = e
	goto a6
a7:
	bK = fq
	goto a8
a9:
	bL = bK
	goto ba
bb:
	bM = 0
	m.StepsLeft = b - 1
	fs = Fn8127(m, D, aR, bM, -1)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		bQ = ac
		bR = ab
		bS = aU
		bT = bM
		goto i
	}
	aW = fs
	goto bc
bd:
	bN = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = bN
	aX = E + 8
	aY = bN
	goto be
bf:
	m.StepsLeft = b - 1
	fw = Fn11122(m, 5071, aX, aW, aY)
	a = m.M
	b = m.StepsLeft
	bO = 1
	fx = m.G1
	if fx == bO {
		bQ = aX
		bR = aY
		bS = aW
		bT = bO
		goto i
	}
	bP = fw
	goto bg
bh:
	m.G0 = E + 32
	bU = bP
	goto h
E:
	fK = *(*int32)(unsafe.Add(a, uint32(j+4)))
	fL = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ad = fK
	aZ = fL
	goto F
G:
	bW = 0
	fN = m.G1
	if fN == 2 {
		goto bi
	}
	ae = aZ
	bY = bW
bj:
	fU = m.G1
	if fU == 2 {
		goto bk
	}
	bZ = bW
bl:
	f1 = m.G1
	if f1 == 0 {
		goto bm
	}
	ag = bY
bn:
	f3 = m.G1
	b0 = 0
	if base.B2i32(f3 == b0)|base.B2i32(bZ == b0) != 0 {
		goto bo
	}
	b1 = ae
bp:
	f6 = m.G1
	if f6 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gg = m.G1
	if gg == 1 {
		n = ad
		o = aZ
		p = B
		q = 5
		goto a
	}
	b4 = b3
	goto H
bi:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 8
	fR = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(bX)))
	fT = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	ae = fS
	bY = fT
	goto bj
br:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = 0
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = ae
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = ag
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 8
	b3 = 0
	goto j
bk:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	bZ = f0
	goto bl
bm:
	f2 = m.G0
	af = f2 - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(af))) = ad
	ag = af
	goto bn
bo:
	m.StepsLeft = b - 1
	f4 = Fn4028(m, 2, ag)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		goto br
	}
	b1 = f4
	goto bp
bq:
	m.G0 = ag + 16
	b3 = b1
	goto j
I:
	m.StepsLeft = b
	return b4
}
func Fn4771(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, bK, bL, bM, bN, bO, aI, bP, bQ, l, aJ, bR, bS, bT, bU, bV int32
	var bW, bX, f, bY, bZ, aK, Z, aL, b0, b1, s, b2, aM, b3, aN, aO int32
	var b4, b5, b6, b7, b8, b9, ca, aP, cb, cc, cd, ce, cf, cg, ch, aQ int32
	var ci, cj, C, ck, aR, cl, cm, aa, cn, co, cp, cq, cr, cs, aS, ct int32
	var cu, cv, cw, cx, aT, cy, d, cz, cA, D, cB, cC, cD, cE, cF, n int32
	var cG, cH, cI, cJ, cK, cL, ab, E, ac, t, ad, aU, cM, cN, cO, cP int32
	var cQ, cR, cS, ae, cT, cU, j, af, F, ag, u, cV, aV, ah, cW, aW int32
	var aX, cX, cY, ai, cZ, aY, aj, ak, c0, c1, aZ, c2, a0, c3, a1, a2 int32
	var a3, a4, c4, c5, c6, c7, c8, c9, o, da, db, dc, a5, a6, dd, al int32
	var de, df, dg, G, dh, am, di, dj, dk, dl, dm, an, dn, do, dp, c int32
	var a7, v, dq, dr, ds, dt, du, dv, dw, w, dx, x, dy, H, I, J int32
	var dz, a8, dA, a9, dB, dC, dD, ba, p, dE, dF, K, bb, dG, bc, dH int32
	var dI, dJ, bd, dK, L, N, dL, be, dM, dN, dO, O, P, dP, dQ, dR int32
	var Q, R, S, dS, dT, dU, dV, dW, dX, ao, dY, dZ, d0, T, d1, bf int32
	var d2, y, ap, d3, aq, d4, d5, d6, d7, d8, bg, d9, ea, bh, ar, eb int32
	var ec, ed, ee, ef, eg, eh, as, ei, ej, U, ek, bi, el, em, z, en int32
	var bj, eo, ep, bk, at, eq, er, bl, es, et, bm, bn, bo, eu, ev, ew int32
	var ex, ey, ez, bp, eA, eB, eC, bq, eD, e, eE, eF, V, eG, eH, eI int32
	var eJ, eK, q, eL, eM, eN, eO, eP, eQ, au, W, av, A, aw, br, eR int32
	var eS, eT, eU, eV, eW, eX, ax, eY, eZ, k, ay, X, az, B, e0, bs int32
	var aA, e1, bt, bu, e2, e3, aB, e4, bv, aC, aD, e5, e6, bw, e7, bx int32
	var e8, by, bz, bA, bB, e9, fa, fb, fc, fd, fe, r, ff, fg, fh, bC int32
	var fi, aE, fj, fk, fl, fm, fn, fo, fp, fq, Y, fr, fs, ft, fu, fv int32
	var fw, fx, fy, bD, fz, fA, bE, fB, fC, fD, fE, fF, fG, bF, fH, fI int32
	var fJ, fK, fL, bG, fM, aF, fN, fO, fP, fQ, fR, fS, fT, fU, aG, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, bH, f3, f4, f5, f6, f7, f8, f9, ga int32
	var bI, gb, gc, gd, ge, gf, gg, gh, g, h, i, gi, gj, gk, gl, gm int32
	var gn, bJ, gp, gq, gr int32
	_, _ = er, f3
	aH = 0
	bK = m.G1
	if bK == 2 {
		goto p
	}
	l = l0
	aJ = aH
q:
	bR = m.G1
	if bR == 2 {
		goto r
	}
	f = aH
s:
	bY = m.G1
	if bY == 0 {
		goto t
	}
	s = aJ
u:
	b2 = m.G1
	if s != 0 {
		goto v
	}
	aM = 1
w:
	if aM != 0 {
		goto x
	}
	y = l
	ap = s
y:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 4) != 0 {
		goto z
	}
	e = ap
A:
	eE = m.G1
	if eE == 0 {
		goto B
	}
C:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 5) != 0 {
		goto D
	}
	aE = y
E:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(f == 6) != 0 {
		goto F
	}
	aF = aE
G:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 7) != 0 {
		goto H
	}
I:
	gh = m.G1
	if gh == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 8
	bO = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(aI)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	l = bP
	aJ = bQ
	goto q
a:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = i
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = h
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 8
	m.StepsLeft = b
	return 0
r:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	f = bX
	goto s
t:
	bZ = m.G0
	aK = 16
	Z = bZ - aK
	m.G0 = Z
	m.StepsLeft = b - 1
	aL = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aL
	b0 = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	m.StepsLeft = b - 1
	b1 = Fn10862(m, b0)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + aK
	s = base.B2i32(base.B2i32(b1 != 0) == 0)
	goto u
v:
	aM = b2
	goto w
x:
	b3 = m.G1
	aN = 0
	if base.B2i32(b3 == aN)|base.B2i32(f == aN) != 0 {
		goto K
	}
	d = s
L:
	cz = m.G1
	if cz == 0 {
		goto M
	}
N:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 1) != 0 {
		goto O
	}
	al = l
P:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 2) != 0 {
		goto Q
	}
	G = al
R:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 3) != 0 {
		goto S
	}
	bf = d
T:
	d2 = m.G1
	if d2 == 0 {
		goto U
	}
	y = G
	ap = bf
	goto y
K:
	aO = 0
	b4 = m.G1
	if b4 == 2 {
		goto V
	}
	aP = aO
W:
	cb = m.G1
	if cb == 2 {
		goto X
	}
	aQ = aO
Y:
	ci = m.G1
	if ci == 0 {
		goto Z
	}
	C = aP
aa:
	ck = m.G1
	aR = 0
	if base.B2i32(ck == aR)|base.B2i32(aQ == aR) != 0 {
		goto ab
	}
	aa = C
ac:
	cn = m.G1
	if cn == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cy = m.G1
	if cy == 1 {
		g = l
		h = s
		i = 0
		goto a
	}
	d = aT
	goto L
V:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aP = ca
	goto W
ae:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + aS
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = C
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + aS
	aT = 0
	goto e
X:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aQ = ch
	goto Y
Z:
	cj = *(*int32)(unsafe.Add(a, _consts[2]))
	C = cj
	goto aa
ab:
	m.StepsLeft = b - 1
	cl = Fn5665(m, C, 8, 40)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto ae
	}
	aa = cl
	goto ac
ad:
	*(*int64)(unsafe.Add(a, uint32(aa+12))) = 2
	aT = aa
	goto e
M:
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 0
f:
	goto N
O:
	D = 0
	cB = m.G1
	if cB == 2 {
		goto af
	}
	ab = l
	E = 3169
	ac = D
	t = 2352
	ad = d
	aU = D
ag:
	cM = m.G1
	if cM == 2 {
		goto ah
	}
	ae = D
ai:
	cT = m.G1
	if cT == 0 {
		goto aj
	}
	F = ab
	ag = ac
	u = aU
ak:
	cV = m.G1
	if F != 0 {
		goto al
	}
	aV = 1
am:
	ah = 0
	cW = m.G1
	if base.B2i32(cW == ah)|base.B2i32(ae == ah) != 0 {
		goto an
	}
	aW = ah
ao:
	if aW != 0 {
		goto ap
	}
	ai = ag
aq:
	cZ = m.G1
	if cZ == 0 {
		goto ar
	}
	aj = F
	ak = E
as:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(ae == 1) != 0 {
		goto at
	}
	a0 = t
au:
	c3 = m.G1
	if c3 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a6 = 1
	dd = m.G1
	if dd == a6 {
		g = l
		h = d
		i = a6
		goto a
	}
	al = a5
	goto P
af:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 24
	cF = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	cH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ab = cG
	E = cH
	ac = cI
	t = cJ
	ad = cK
	aU = cL
	goto ag
h:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = a4
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = u
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 24
	a5 = 0
	goto g
ah:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ae = cS
	goto ai
aj:
	cU = m.G0
	j = cU - 32
	m.G0 = j
	af = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ab
	F = base.B2i32(t == af)
	ag = af
	u = j
	goto ak
al:
	aV = cV
	goto am
an:
	aW = aV
	goto ao
ap:
	aX = 0
	m.StepsLeft = b - 1
	cX = Fn8127(m, t, ad, aX, -1)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		a1 = F
		a2 = E
		a3 = ag
		a4 = aX
		goto h
	}
	ai = cX
	goto aq
ar:
	aY = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aY
	aj = u + 8
	ak = aY
	goto as
at:
	m.StepsLeft = b - 1
	c1 = Fn11122(m, 5071, aj, ai, ak)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	c2 = m.G1
	if c2 == aZ {
		a1 = aj
		a2 = ak
		a3 = ai
		a4 = aZ
		goto h
	}
	a0 = c1
	goto au
av:
	m.G0 = u + 32
	a5 = a0
	goto g
Q:
	m.StepsLeft = b - 1
	df = Fn6079(m, d)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		g = al
		h = d
		i = 2
		goto a
	}
	G = df
	goto R
S:
	am = 0
	di = m.G1
	if di == 2 {
		goto aw
	}
	c = d
	a7 = am
	v = am
ax:
	dq = m.G1
	if dq == 2 {
		goto ay
	}
	w = am
az:
	dx = m.G1
	if dx != 0 {
		goto aA
	}
	x = base.B2i32(c == 0)
aB:
	dy = m.G1
	if dy == 0 {
		goto aC
	}
	I = x
	J = v
aD:
	dz = m.G1
	if J != 0 {
		goto aE
	}
	a8 = 1
aF:
	if a8 != 0 {
		goto aG
	}
	p = I
aH:
	dE = m.G1
	dF = m.G1
	if dF != 0 {
		goto aI
	}
	K = base.B2i32(uint32(p) < 33554432)
aJ:
	if K != 0 {
		goto aK
	}
	bb = 1
aL:
	if bb != 0 {
		goto aM
	}
aN:
	dJ = m.G1
	if dJ == 0 {
		goto aO
	}
	L = p
	N = K
aP:
	dL = m.G1
	if N != 0 {
		goto aQ
	}
	be = 1
aR:
	if be != 0 {
		goto aS
	}
aT:
	dO = m.G1
	if dO == 0 {
		goto aU
	}
	O = L
	P = N
d:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(w == 3) != 0 {
		goto aV
	}
aW:
	dR = m.G1
	if dR == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d1 = m.G1
	if d1 == 1 {
		g = G
		h = d
		i = 3
		goto a
	}
	bf = T
	goto T
aw:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(an)))
	do = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(an)+8))
	c = dn
	a7 = do
	v = dp
	goto ax
c:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = S
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = c
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = R
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 12
	T = 0
	goto b
ay:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	w = dw
	goto az
aA:
	x = a7
	goto aB
aC:
	if x != 0 {
		O = x
		P = v
		goto d
	}
	if c&3 != 0 {
		O = x
		P = v
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H&2048 != 0 {
		O = H
		P = v
		goto d
	}
	I = H
	J = base.B2i32(H&16415 != 16389)
	goto aD
aE:
	a8 = dz
	goto aF
aG:
	dA = m.G1
	a9 = 0
	if base.B2i32(dA == a9)|base.B2i32(w == a9) != 0 {
		goto aY
	}
aZ:
	dC = m.G1
	if dC != 0 {
		goto a0
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = dD
a1:
	p = ba
	goto aH
aY:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		Q = I
		R = J
		S = 0
		goto c
	}
	goto aZ
a0:
	ba = I
	goto a1
aI:
	K = J
	goto aJ
aK:
	bb = dE
	goto aL
aM:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(w == 1) != 0 {
		goto a2
	}
a3:
	dI = m.G1
	if dI == 0 {
		goto a4
	}
	goto aN
a2:
	m.StepsLeft = b - 1
	Fn6021(m, c, 2946, 0)
	a = m.M
	b = m.StepsLeft
	bc = 1
	dH = m.G1
	if dH == bc {
		Q = p
		R = K
		S = bc
		goto c
	}
	goto a3
a4:
	T = c
	goto b
aO:
	if p&32768 != 0 {
		bd = c + 16
		m.StepsLeft = b - 1
		Fn9459(m, bd)
		a = m.M
		b = m.StepsLeft
		dK = *(*int32)(unsafe.Add(a, uint32(c)))
		L = bd
		N = base.B2i32(dK&-33521664 != 32768)
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p & 16809983
	T = c
	goto b
aQ:
	be = dL
	goto aR
aS:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(w == 2) != 0 {
		goto a5
	}
a6:
	goto aT
a5:
	m.StepsLeft = b - 1
	Fn9502(m, L)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		Q = L
		R = N
		S = 2
		goto c
	}
	goto a6
aU:
	T = c
	goto b
aV:
	m.StepsLeft = b - 1
	Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		Q = O
		R = P
		S = 3
		goto c
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b
	return G
z:
	aq = 0
	d4 = m.G1
	if d4 == 2 {
		goto a7
	}
	bh = aq
	ar = aq
a8:
	eb = m.G1
	if eb == 2 {
		goto a9
	}
	as = aq
ba:
	ei = m.G1
	if ei == 0 {
		goto bb
	}
	U = bh
bc:
	ek = m.G1
	bi = 0
	if base.B2i32(ek == bi)|base.B2i32(as == bi) != 0 {
		goto bd
	}
	z = U
be:
	en = m.G1
	if en == 0 {
		goto bf
	}
	at = ar
bg:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(as == 1) != 0 {
		goto bh
	}
bi:
	et = m.G1
	if et == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eD = m.G1
	if eD == 1 {
		g = y
		h = ap
		i = 4
		goto a
	}
	e = bq
	goto A
a7:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 8
	d8 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bg)))
	ea = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	bh = d9
	ar = ea
	goto a8
j:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bo
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bm
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bn
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 8
	bq = 0
	goto i
a9:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	as = eh
	goto ba
bb:
	ej = *(*int32)(unsafe.Add(a, _consts[30]))
	U = ej
	goto bc
bd:
	m.StepsLeft = b - 1
	el = Fn5675(m, U, 24, 27874188)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		bm = U
		bn = ar
		bo = 0
		goto j
	}
	z = el
	goto be
bf:
	bj = z + 20
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(z+16))))
	if eo&1 != 0 {
		goto bk
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = ep
bl:
	at = bk
	goto bg
bk:
	bk = bj
	goto bl
bh:
	m.StepsLeft = b - 1
	er = Fn9503(m, at, 27874260, 0)
	a = m.M
	b = m.StepsLeft
	bl = 1
	es = m.G1
	if es == bl {
		bm = z
		bn = at
		bo = bl
		goto j
	}
	goto bi
bj:
	bq = z
	goto i
B:
	if e == 0 {
		goto k
	}
	if e&3 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 0
k:
	goto C
D:
	V = 0
	eG = m.G1
	if eG == 2 {
		goto bm
	}
	au = y
	W = 3169
	av = V
	A = 2353
	aw = e
	br = V
bn:
	eR = m.G1
	if eR == 2 {
		goto bo
	}
	ax = V
bp:
	eY = m.G1
	if eY == 0 {
		goto bq
	}
	X = au
	az = av
	B = br
br:
	e0 = m.G1
	if X != 0 {
		goto bs
	}
	bs = 1
bt:
	aA = 0
	e1 = m.G1
	if base.B2i32(e1 == aA)|base.B2i32(ax == aA) != 0 {
		goto bu
	}
	bt = aA
bv:
	if bt != 0 {
		goto bw
	}
	aB = az
bx:
	e4 = m.G1
	if e4 == 0 {
		goto by
	}
	aC = X
	aD = W
bz:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(ax == 1) != 0 {
		goto bA
	}
	bx = A
bB:
	e8 = m.G1
	if e8 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fi = m.G1
	if fi == 1 {
		g = y
		h = e
		i = 5
		goto a
	}
	aE = bC
	goto E
bm:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 24
	eK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(q)))
	eM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(q)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(q)+20))
	au = eL
	W = eM
	av = eN
	A = eO
	aw = eP
	br = eQ
	goto bn
m:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = bB
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = B
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 24
	bC = 0
	goto l
bo:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	ax = eX
	goto bp
bq:
	eZ = m.G0
	k = eZ - 32
	m.G0 = k
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = au
	X = base.B2i32(A == ay)
	az = ay
	B = k
	goto br
bs:
	bs = e0
	goto bt
bu:
	bt = bs
	goto bv
bw:
	bu = 0
	m.StepsLeft = b - 1
	e2 = Fn8127(m, A, aw, bu, -1)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		by = X
		bz = W
		bA = az
		bB = bu
		goto m
	}
	aB = e2
	goto bx
by:
	bv = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = bv
	aC = B + 8
	aD = bv
	goto bz
bA:
	m.StepsLeft = b - 1
	e6 = Fn11122(m, 5071, aC, aB, aD)
	a = m.M
	b = m.StepsLeft
	bw = 1
	e7 = m.G1
	if e7 == bw {
		by = aC
		bz = aD
		bA = aB
		bB = bw
		goto m
	}
	bx = e6
	goto bB
bC:
	m.G0 = B + 32
	bC = bx
	goto l
F:
	fk = m.G1
	if fk == 2 {
		goto bD
	}
	Y = e
bE:
	fr = m.G1
	fs = m.G1
	if fs == 2 {
		goto bF
	}
	bD = 0
bG:
	if base.B2i32(fr == 0)|base.B2i32(bD == 0) != 0 {
		goto bH
	}
	bE = Y
bI:
	fB = m.G1
	if fB == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fM = m.G1
	if fM == 1 {
		g = aE
		h = e
		i = 6
		goto a
	}
	aF = bG
	goto G
bD:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	Y = fq
	goto bE
bK:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	bF = 4
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + bF
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = Y
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + bF
	bG = 0
	goto n
bF:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	bD = fy
	goto bG
bH:
	m.StepsLeft = b - 1
	fz = Fn9268(m, Y)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto bK
	}
	bE = fz
	goto bI
bJ:
	bG = bE
	goto n
H:
	fO = m.G1
	if fO == 2 {
		goto bL
	}
	aG = e
bM:
	fV = m.G1
	fW = m.G1
	if fW == 2 {
		goto bN
	}
	bH = 0
bO:
	if base.B2i32(fV == 0)|base.B2i32(bH == 0) != 0 {
		goto bP
	}
bQ:
	f5 = m.G1
	if f5 == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gg = m.G1
	if gg == 1 {
		g = aF
		h = e
		i = 7
		goto a
	}
	goto I
bL:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	aG = fU
	goto bM
bR:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = 0
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	bI = 4
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + bI
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = aG
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + bI
	goto o
bN:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	bH = f2
	goto bO
bP:
	m.StepsLeft = b - 1
	f3 = Fn9281(m, aG)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		goto bR
	}
	goto bQ
J:
	m.StepsLeft = b
	return aF
}
func Fn4909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aP, aQ, aR, aS, aT, e, aU, aV, aW, aX, aY, aZ, am, s, i int32
	var N, O, P, a0, j, a1, a2, a3, a4, a5, a6, a7, k, a8, an, Q int32
	var a9, ba, bb, bc, bd, R, be, bf, bg, c, ao, ap, bh, bi, bj, bk int32
	var bl, bm, bn, t, bo, bp, aq, u, l, bq, v, br, S, bs, ar, bt int32
	var T, U, bu, as, bv, bw, w, bx, x, by, bz, at, bA, au, y, V int32
	var bB, W, av, bC, bD, X, bE, bF, bG, Y, Z, aa, bH, bI, bJ, bK int32
	var bL, bM, ab, bN, bO, bP, aw, bQ, f, bR, bS, ax, bT, g, n, o int32
	var bU, z, bV, ay, bW, bX, bY, bZ, b0, b1, b2, az, b3, b4, b5, b6 int32
	var b7, b8, b9, aA, ca, cb, A, cc, aB, cd, ce, ac, cf, cg, ch, ci int32
	var cj, ck, aC, cl, cm, cn, co, cp, aD, aE, cq, ad, cr, d, ae, cs int32
	var B, ct, p, cu, aF, cv, af, cw, cx, cy, cz, cA, C, cB, cC, cD int32
	var cE, ag, ah, aG, aH, cF, cG, cH, cI, cJ, cK, cL, aI, cM, cN, q int32
	var D, E, ai, cO, aJ, cP, cQ, aK, cR, cS, aj, aL, cT, cU, cV, cW int32
	var cX, cY, F, cZ, c0, c1, aM, c2, ak, c3, al, c4, c5, c6, aN, aO int32
	var c7, G, H, I, J, K, L, c8, c9, da, db, dc, dd, h, de, df int32
	var dg int32
	r = 0
	aP = m.G1
	if aP == 2 {
		goto i
	}
	am = l0
	s = l1
	i = l2
	N = r
	O = r
	P = r
j:
	a0 = m.G1
	if a0 != 0 {
		goto k
	}
	j = 2
l:
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	k = r
n:
	a8 = m.G1
	an = 0
	if base.B2i32(a8 == an)|base.B2i32(k == an) != 0 {
		goto o
	}
	f = O
p:
	bR = m.G1
	if bR == 0 {
		goto q
	}
	g = s
	n = N
	o = P
r:
	bU = m.G1
	if bU == 0 {
		goto s
	}
	z = n
t:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	ad = g
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
x:
	d = ad
	ae = z
d:
	cs = m.G1
	if cs != 0 {
		goto y
	}
	B = base.B2i32(d == 2)
z:
	ct = m.G1
	if ct == 0 {
		goto A
	}
	p = j
B:
	cu = m.G1
	if p != 0 {
		goto C
	}
	aF = 1
D:
	if aF != 0 {
		goto E
	}
	al = p
F:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
	aN = al
H:
	aO = aN
I:
	c7 = m.G1
	if c7 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = aU
	s = aZ
	i = aV
	N = aW
	O = aX
	P = aY
	goto j
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = L
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = K
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 24
	m.StepsLeft = b
	return 0
k:
	j = am
	goto l
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	k = a7
	goto n
o:
	Q = 0
	a9 = m.G1
	if a9 == 2 {
		goto K
	}
	c = s
	ao = Q
	ap = Q
L:
	bh = m.G1
	if bh == 2 {
		goto M
	}
	t = Q
N:
	bo = m.G1
	if bo == 0 {
		goto O
	}
	u = ao
	l = ap
P:
	bq = m.G1
	if bq == 0 {
		goto Q
	}
	v = u
R:
	br = m.G1
	if br == 0 {
		goto S
	}
	U = v
T:
	bu = m.G1
	as = 0
	if base.B2i32(bu == as)|base.B2i32(t == as) != 0 {
		goto U
	}
	w = U
V:
	bx = m.G1
	if base.B2i32(bx == 0)&base.B2i32(w == 2) != 0 {
		W = c
		av = w
		goto W
	}
	x = w
X:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(t == 1) != 0 {
		goto Y
	}
	au = c
Z:
	y = au
	V = x
e:
	bB = m.G1
	if bB == 0 {
		goto aa
	}
	W = y
	av = V
W:
	bC = m.G1
	if bC == 0 {
		goto ab
	}
	X = W
ac:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(t == 2) != 0 {
		goto ad
	}
ae:
	bG = m.G1
	if bG == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bQ = m.G1
	if bQ == 1 {
		G = j
		H = s
		I = N
		J = O
		K = P
		L = 0
		goto a
	}
	f = aw
	goto p
K:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 12
	bd = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(R)))
	bf = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c = be
	ao = bg
	ap = bf
	goto L
b:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = aa
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = l
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	aw = 0
	goto f
M:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	t = bn
	goto N
O:
	bp = m.G0
	aq = bp - 16
	m.G0 = aq
	u = base.B2i32(c&255 == 14)
	l = aq
	goto P
Q:
	if u != 0 {
		y = c
		V = u
		goto e
	}
	v = base.B2i32(c == 0)
	goto R
S:
	if v != 0 {
		T = v
		goto c
	}
	S = c & 3
	if S != 0 {
		T = S
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if bs&31 == 20 {
		y = c
		V = S
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = base.B2i32(ar&31 != 5)
	if ar&31 != 5 {
		T = bt
		goto c
	}
	x = c
	goto X
c:
	U = T
	goto T
U:
	m.StepsLeft = b - 1
	bv = Fn7702(m, c, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		Y = c
		Z = U
		aa = 0
		goto b
	}
	w = bv
	goto V
Y:
	m.StepsLeft = b - 1
	bz = Fn10034(m, x)
	a = m.M
	b = m.StepsLeft
	at = 1
	bA = m.G1
	if bA == at {
		Y = c
		Z = x
		aa = at
		goto b
	}
	au = bz
	goto Z
aa:
	m.G0 = l + 16
	aw = y
	goto f
ab:
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	bD = *(*int32)(unsafe.Add(a, _consts[5]))
	X = bD
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5099(m, X, 25250964, l)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		Y = X
		Z = av
		aa = 2
		goto b
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bS = *(*int32)(unsafe.Add(a, _consts[17]))
	ax = *(*int32)(unsafe.Add(a, uint32(bS+24)))
	bT = *(*int32)(unsafe.Add(a, uint32(ax+108)))
	g = bT
	n = ax
	o = base.B2i32(i == 2)
	goto r
s:
	if o != 0 {
		d = g
		ae = n
		goto d
	}
	if g != 2 {
		d = g
		ae = n
		goto d
	}
	z = n + 108
	goto t
u:
	ay = 0
	bW = m.G1
	if bW == 2 {
		goto ag
	}
	az = ay
ah:
	b3 = m.G1
	if b3 == 2 {
		goto ai
	}
	aA = ay
aj:
	ca = m.G1
	if ca == 0 {
		goto ak
	}
	A = az
al:
	cc = m.G1
	aB = 0
	if base.B2i32(cc == aB)|base.B2i32(aA == aB) != 0 {
		goto am
	}
	ac = A
an:
	cf = m.G1
	if cf == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aE = 1
	cq = m.G1
	if cq == aE {
		G = j
		H = g
		I = z
		J = f
		K = o
		L = aE
		goto a
	}
	ad = aD
	goto v
ag:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	az = b2
	goto ah
ap:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + aC
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = A
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aC
	aD = 0
	goto g
ai:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aA = b9
	goto aj
ak:
	cb = *(*int32)(unsafe.Add(a, _consts[2]))
	A = cb
	goto al
am:
	m.StepsLeft = b - 1
	cd = Fn5665(m, A, 8, 40)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto ap
	}
	ac = cd
	goto an
ao:
	*(*int64)(unsafe.Add(a, uint32(ac+12))) = 2
	aD = ac
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(z))) = ad
	goto x
y:
	B = ae
	goto z
A:
	if B != 0 {
		aO = j
		goto I
	}
	p = base.B2i32(i != 2)
	goto B
C:
	aF = cu
	goto D
E:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(k == 2) != 0 {
		goto aq
	}
	ak = p
ar:
	c3 = m.G1
	if c3 == 0 {
		goto as
	}
	al = ak
	goto F
aq:
	af = 0
	cw = m.G1
	if cw == 2 {
		goto at
	}
	ag = d
	ah = f
	aG = af
	aH = af
au:
	cF = m.G1
	if cF == 2 {
		goto av
	}
	aI = af
aw:
	cM = m.G1
	if cM == 0 {
		goto ax
	}
	D = ah
	E = aG
	ai = aH
ay:
	cO = m.G1
	aJ = 0
	if base.B2i32(cO == aJ)|base.B2i32(aI == aJ) != 0 {
		goto az
	}
	aK = D
aA:
	cR = m.G1
	if cR == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c2 = m.G1
	if c2 == 1 {
		G = p
		H = d
		I = B
		J = f
		K = o
		L = 2
		goto a
	}
	ak = aM
	goto ar
at:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(C)))
	cC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ag = cB
	ah = cC
	aG = cD
	aH = cE
	goto au
aC:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ag
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ai
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 16
	aM = 0
	goto h
av:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aI = cL
	goto aw
ax:
	cN = m.G0
	q = cN - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ah
	D = q + 12
	E = q
	ai = q + 8
	goto ay
az:
	m.StepsLeft = b - 1
	cP = Fn6058(m, ag, D, ai)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aC
	}
	aK = cP
	goto aA
aB:
	cS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.G0 = E + 16
	if aK != 0 {
		goto aD
	}
	aj = 10
aE:
	if aj == 10 {
		goto aF
	}
	aL = aj
aG:
	aM = aL
	goto h
aD:
	aj = cS
	goto aE
aF:
	aL = 2
	goto aG
as:
	m.StepsLeft = b
	return ak
G:
	m.StepsLeft = b - 1
	c5 = Fn6067(m, d, f, i)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		G = al
		H = d
		I = B
		J = f
		K = o
		L = 3
		goto a
	}
	aN = c5
	goto H
J:
	m.StepsLeft = b
	return aO
}
func Fn4975(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, G, H, I, J, K, e, L, N, O, P, Q, i, c, x, y int32
	var u, R, S, T, U, V, W, X, f, Y, Z, z, j, d, aa, ab int32
	var A, ac, ad, B, v, ae, C, k, l, af, ag, n, ah, D, ai, aj int32
	var o, ak, p, al, E, am, an, w, ao, ap, aq, F, ar, q, r, s int32
	var t, as, at, au, av, aw, ax, g, ay, az, aA int32
	h = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	i = l0
	c = l1
	x = h
	y = h
	u = h
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	f = h
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	j = x
	d = y
g:
	aa = m.G1
	if aa|j != 0 {
		goto h
	}
	v = c >> 1
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
	k = v
	l = u
k:
	af = m.G1
	if af == 0 {
		goto l
	}
	n = i
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	o = n
q:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	p = k
s:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
	w = l
u:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(f == 3) != 0 {
		goto v
	}
	F = c
w:
	ar = m.G1
	if ar == 0 {
		goto x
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
	e = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = L
	c = Q
	x = N
	y = O
	u = P
	goto c
a:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = t
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 20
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
	f = X
	goto e
f:
	Z = m.G0
	z = Z - 16
	m.G0 = z
	j = base.B2i32(c&1 == 0)
	d = z
	goto g
h:
	ab = m.G1
	A = 0
	if base.B2i32(ab == A)|base.B2i32(f == A) != 0 {
		goto y
	}
	B = j
z:
	v = B
	goto i
y:
	m.StepsLeft = b - 1
	ac = Fn7484(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		q = i
		r = j
		s = u
		t = 0
		goto a
	}
	B = ac
	goto z
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	C = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	k = base.B2i32(0 <= v)
	l = C
	goto k
l:
	if k != 0 {
		o = i
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	n = ag
	goto m
n:
	m.StepsLeft = b - 1
	Fn5099(m, n, 25254914, 0)
	a = m.M
	b = m.StepsLeft
	D = 1
	ai = m.G1
	if ai == D {
		q = n
		r = k
		s = l
		t = D
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	p = d + 8
	goto s
t:
	E = 1
	m.StepsLeft = b - 1
	am = Fn4028(m, E, d)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == E {
		q = o
		r = p
		s = l
		t = 2
		goto a
	}
	w = am
	goto u
v:
	m.StepsLeft = b - 1
	ap = Fn5032(m, o, 2, p, c, w, 27759568)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		q = o
		r = p
		s = w
		t = 3
		goto a
	}
	F = ap
	goto w
x:
	m.G0 = d + 16
	m.StepsLeft = b
	return F
}
func Fn5024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aN, aO, aP, aQ, aR, f, aS, aT, aU, aV, aW, aX, aY, aZ, j int32
	var n, s, J, ad, ae, af, ag, a0, a1, a2, a3, a4, a5, a6, o, a7 int32
	var ah, ai, aj, a8, K, k, t, u, a9, ak, L, ba, bb, bc, bd, be int32
	var N, bf, bg, bh, p, al, am, bi, bj, bk, bl, bm, bn, bo, v, bp int32
	var bq, an, w, l, br, ao, ap, aq, ar, as, O, x, bs, at, bt, bu int32
	var P, bv, c, au, bw, y, bx, av, aw, ax, Q, by, bz, ay, bA, R int32
	var bB, h, z, bC, S, bD, bE, bF, az, A, bG, T, U, V, bH, bI int32
	var bJ, bK, bL, bM, W, bN, bO, bP, aA, bQ, d, bR, q, bS, bT, aB int32
	var bU, bV, bW, aC, aD, bX, X, bY, bZ, b0, b1, b2, B, b3, b4, b5 int32
	var b6, i, C, aE, Y, b7, b8, b9, ca, cb, cc, cd, Z, ce, cf, D int32
	var cg, aF, ch, ci, e, cj, aa, ck, cl, aG, cm, cn, aH, co, aI, aJ int32
	var aK, cp, cq, cr, cs, ct, cu, E, cv, cw, cx, ab, cy, aL, ac, cz int32
	var cA, cB, cC, aM, cD, F, G, H, I, cE, cF, cG, cH, cI, cJ, g int32
	var cK, cL, cM int32
	r = 0
	aN = m.G1
	if aN == 2 {
		goto j
	}
	j = l0
	n = l1
	s = l2
	J = l3
	ad = l4
	ae = r
	af = r
	ag = r
k:
	a0 = m.G1
	if a0 == 2 {
		goto l
	}
	o = r
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	K = ad
	k = ae
	t = af
	u = ag
o:
	a9 = m.G1
	ak = 0
	if base.B2i32(a9 == ak)|base.B2i32(o == ak) != 0 {
		goto p
	}
	d = K
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	q = t
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
u:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
b:
	bV = m.G1
	bW = m.G1
	if bW != 0 {
		goto w
	}
	aC = base.B2i32(s < 2)
x:
	if aC != 0 {
		goto y
	}
	aD = 1
z:
	if aD != 0 {
		goto A
	}
	ac = j
B:
	cz = m.G1
	if cz == 0 {
		goto C
	}
D:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(o == 3) != 0 {
		goto E
	}
	aM = d
F:
	cD = m.G1
	if cD == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = aS
	n = aZ
	s = aT
	J = aU
	ad = aV
	ae = aW
	af = aX
	ag = aY
	goto k
a:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = I
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = u
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 32
	m.StepsLeft = b
	return 0
l:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	o = a6
	goto m
n:
	ah = m.G0
	ai = ah - 16
	m.G0 = ai
	aj = n + 4
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	K = ah
	k = ai
	t = aj
	u = a8
	goto o
p:
	L = 0
	ba = m.G1
	if ba == 2 {
		goto H
	}
	p = u
	al = L
	am = L
I:
	bi = m.G1
	if bi == 2 {
		goto J
	}
	v = L
K:
	bp = m.G1
	if bp == 0 {
		goto L
	}
	w = al
	l = am
M:
	br = m.G1
	if br == 0 {
		goto N
	}
	O = p
	x = w
O:
	bs = m.G1
	at = 0
	if base.B2i32(bs == at)|base.B2i32(v == at) != 0 {
		goto P
	}
	P = O
Q:
	bv = m.G1
	if bv == 0 {
		A = P
		goto c
	}
	c = P
	au = x
R:
	bw = m.G1
	if bw != 0 {
		goto S
	}
	y = base.B2i32(c == 0)
T:
	bx = m.G1
	if bx == 0 {
		goto U
	}
	Q = y
V:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(v == 1) != 0 {
		goto W
	}
	R = c
X:
	bB = m.G1
	if bB == 0 {
		A = R
		goto c
	}
	h = R
	z = Q
d:
	bC = m.G1
	if bC == 0 {
		goto Y
	}
	S = z
Z:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(v == 2) != 0 {
		goto aa
	}
	az = h
ab:
	A = az
c:
	bG = m.G1
	if bG == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bQ = m.G1
	if bQ == 1 {
		F = j
		G = K
		H = t
		I = 0
		goto a
	}
	d = aA
	goto q
H:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 12
	be = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	bg = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(N)+4))
	p = bf
	al = bh
	am = bg
	goto I
e:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = V
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(W))) = T
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = l
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	aA = 0
	goto h
J:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	v = bo
	goto K
L:
	bq = m.G0
	an = bq - 16
	m.G0 = an
	w = base.B2i32(p&1 == 0)
	l = an
	goto M
N:
	if w != 0 {
		c = p
		au = w
		goto R
	}
	ao = 1
	ap = p >> (uint(ao) % 32)
	aq = ap + ao
	ar = base.B2i32(ap == 1073741823)
	if ar != 0 {
		O = ar
		x = aq
		goto O
	}
	as = 1
	A = aq<<(uint(as)%32) | as
	goto c
P:
	m.StepsLeft = b - 1
	bt = Fn4257(m, x)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		T = O
		U = x
		V = 0
		goto e
	}
	P = bt
	goto Q
S:
	y = au
	goto T
U:
	if y != 0 {
		h = c
		z = y
		goto d
	}
	av = c & 2
	if av != 0 {
		h = c
		z = av
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = base.B2i32(aw&31 != 10)
	if aw&31 != 10 {
		h = c
		z = ax
		goto d
	}
	Q = ax
	goto V
W:
	m.StepsLeft = b - 1
	bz = Fn4310(m, c, 3)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bA = m.G1
	if bA == ay {
		T = c
		U = Q
		V = ay
		goto e
	}
	R = bz
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 43
	S = l + 8
	goto Z
aa:
	m.StepsLeft = b - 1
	bE = Fn10290(m, 3607, 3, h, S)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		T = h
		U = S
		V = 2
		goto e
	}
	az = bE
	goto ab
ac:
	m.G0 = l + 16
	aA = A
	goto h
r:
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	q = base.B2i32(d == 0)
	goto s
t:
	if q != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn5669(m, n, d)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bU = m.G1
	if bU == aB {
		F = j
		G = d
		H = q
		I = aB
		goto a
	}
	goto b
w:
	aC = n
	goto x
y:
	aD = bV
	goto z
A:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(o == 2) != 0 {
		goto ad
	}
	aL = j
ae:
	ac = aL
	goto B
ad:
	X = 0
	bY = m.G1
	if bY == 2 {
		goto af
	}
	i = s
	C = J
	aE = X
	Y = X
ag:
	b7 = m.G1
	if b7 == 2 {
		goto ah
	}
	Z = X
ai:
	ce = m.G1
	if ce == 0 {
		goto aj
	}
	D = aE
ak:
	cg = m.G1
	aF = 0
	if base.B2i32(cg == aF)|base.B2i32(Z == aF) != 0 {
		goto al
	}
	e = D
am:
	cj = m.G1
	if cj != 0 {
		goto an
	}
	aa = base.B2i32(i <= 0)
ao:
	ck = m.G1
	if ck == 0 {
		goto ap
	}
aq:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(Z == 1) != 0 {
		goto ar
	}
as:
	cn = m.G1
	if cn == 0 {
		goto at
	}
f:
	co = m.G1
	if co == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cy = m.G1
	if cy == 1 {
		F = j
		G = d
		H = q
		I = 2
		goto a
	}
	aL = ab
	goto ae
af:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 16
	b2 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i = b3
	C = b6
	aE = b4
	Y = b5
	goto ag
i:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aK
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aJ
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	ab = 0
	goto g
ah:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	Z = cd
	goto ai
aj:
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	D = cf
	goto ak
al:
	m.StepsLeft = b - 1
	ch = Fn4026(m, D, i)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		aI = D
		aJ = Y
		aK = 0
		goto i
	}
	e = ch
	goto am
an:
	aa = Y
	goto ao
ap:
	if aa != 0 {
		goto f
	}
	if C == 0 {
		goto f
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4030(m, e, 0, i, C, e)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cm = m.G1
	if cm == aG {
		aI = e
		aJ = aa
		aK = aG
		goto i
	}
	goto as
at:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e+12))) = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH&-4161537 | i<<15
	ab = e
	goto g
au:
	ab = e
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	goto D
E:
	m.StepsLeft = b - 1
	cB = Fn11116(m, 2, k)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		F = ac
		G = d
		H = q
		I = 3
		goto a
	}
	aM = cB
	goto F
G:
	m.G0 = k + 16
	m.StepsLeft = b
	return aM
}
func Fn5069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, K, L, N, O, P, d, Q, R, S, T, U, c, l, e, f int32
	var A, V, W, X, Y, Z, aa, ab, n, ac, ad, B, s, g, ae, af int32
	var C, D, E, h, i, ag, t, F, ah, G, ai, aj, ak, H, al, I int32
	var am, an, o, ao, u, ap, aq, v, ar, J, j, p, q, as, at, au int32
	var w, x, y, z, av, aw, ax, ay, az, aA, k, aB, aC, aD int32
	r = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	c = l0
	l = l1
	e = l3
	f = r
	A = r
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	n = r
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	s = l2
	g = A
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	E = s
	h = e
	i = f
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
l:
	ah = m.G1
	G = 0
	if base.B2i32(ah == G)|base.B2i32(n == G) != 0 {
		goto m
	}
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
p:
	ak = m.G1
	if ak == 0 {
		goto q
	}
	o = c
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	v = o
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	j = v
	p = h
	q = i
a:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
w:
	au = m.G1
	if au == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 20
	P = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = Q
	l = R
	e = S
	f = U
	A = T
	goto d
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = z
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = y
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 20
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
	n = ab
	goto f
g:
	ad = m.G0
	B = ad - 16
	m.G0 = B
	s = base.B2i32(c == 0)
	g = B
	goto h
i:
	if s != 0 {
		j = c
		p = e
		q = f
		goto a
	}
	if c&3 != 0 {
		j = c
		p = e
		q = f
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 != 12 {
		j = c
		p = e
		q = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	h = D
	i = C
	goto j
k:
	t = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 27759336 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if F != 0 {
		t = F
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, h, 27759336)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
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
	H = c + 20
	if i&1 != 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	I = al
A:
	am = *(*int32)(unsafe.Add(a, uint32(I+4)))
	an = *(*int32)(unsafe.Add(a, uint32(l+8)))
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	o = am
	goto r
z:
	I = H
	goto A
s:
	u = 1
	m.StepsLeft = b - 1
	ap = Fn10915(m, o, 141, u, g)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == u {
		w = o
		x = h
		y = i
		z = u
		goto b
	}
	v = ap
	goto t
u:
	m.G0 = g + 16
	if v&-3 != 0 {
		goto B
	}
	J = 0
C:
	m.StepsLeft = b
	return J
B:
	J = l
	goto C
v:
	m.StepsLeft = b - 1
	Fn5140(m, j, 25167007)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		w = j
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
func Fn5071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, K, L, N, O, P, d, Q, R, S, T, U, c, l, e, f int32
	var A, V, W, X, Y, Z, aa, ab, n, ac, ad, B, s, g, ae, af int32
	var C, D, E, h, i, ag, t, F, ah, G, ai, aj, ak, H, al, I int32
	var am, an, o, ao, u, ap, aq, v, ar, J, j, p, q, as, at, au int32
	var w, x, y, z, av, aw, ax, ay, az, aA, k, aB, aC, aD int32
	r = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	c = l0
	l = l1
	e = l3
	f = r
	A = r
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	n = r
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	s = l2
	g = A
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	E = s
	h = e
	i = f
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
l:
	ah = m.G1
	G = 0
	if base.B2i32(ah == G)|base.B2i32(n == G) != 0 {
		goto m
	}
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
p:
	ak = m.G1
	if ak == 0 {
		goto q
	}
	o = c
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	v = o
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	j = v
	p = h
	q = i
a:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
w:
	au = m.G1
	if au == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 20
	P = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = Q
	l = R
	e = S
	f = U
	A = T
	goto d
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = z
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = y
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 20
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
	n = ab
	goto f
g:
	ad = m.G0
	B = ad - 16
	m.G0 = B
	s = base.B2i32(c == 0)
	g = B
	goto h
i:
	if s != 0 {
		j = c
		p = e
		q = f
		goto a
	}
	if c&3 != 0 {
		j = c
		p = e
		q = f
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 != 12 {
		j = c
		p = e
		q = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	h = D
	i = C
	goto j
k:
	t = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 27759336 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if F != 0 {
		t = F
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, h, 27759336)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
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
	H = c + 20
	if i&1 != 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	I = al
A:
	am = *(*int32)(unsafe.Add(a, uint32(I+4)))
	an = *(*int32)(unsafe.Add(a, uint32(l+8)))
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	o = am
	goto r
z:
	I = H
	goto A
s:
	u = 1
	m.StepsLeft = b - 1
	ap = Fn10915(m, o, 141, u, g)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == u {
		w = o
		x = h
		y = i
		z = u
		goto b
	}
	v = ap
	goto t
u:
	m.G0 = g + 16
	if v&-3 != 0 {
		goto B
	}
	J = l
C:
	m.StepsLeft = b
	return J
B:
	J = 0
	goto C
v:
	m.StepsLeft = b - 1
	Fn5140(m, j, 25167007)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		w = j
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
func Fn5148(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aM, aN, aO, aP, aQ, p, aR, aS, aT, aU, y, z, ac, ad, aV int32
	var aW, aX, aY, aZ, a0, a1, c, a2, a3, A, ae, a4, B, af, a5, h int32
	var C, a6, ag, D, a7, a8, a9, ba, bb, E, bc, bd, be, j, ah, ai int32
	var bf, bg, bh, bi, bj, bk, bl, aj, bm, bn, bo, F, G, bp, ak, al int32
	var bq, br, am, bs, bt, bu, bv, bw, bx, by, H, bz, bA, bB, an, bC int32
	var q, bD, k, bE, bF, ao, bG, I, bH, J, bI, bJ, bK, bL, bM, K int32
	var bN, bO, bP, l, ap, aq, bQ, bR, bS, bT, bU, bV, bW, ar, bX, bY int32
	var bZ, L, N, b0, as, at, b1, b2, au, b3, b4, b5, b6, b7, b8, b9 int32
	var O, ca, cb, cc, av, cd, r, ce, n, cf, cg, ch, P, ci, Q, cj int32
	var ck, cl, cm, cn, R, co, cp, cq, o, aw, ax, cr, cs, ct, cu, cv int32
	var cw, cx, ay, cy, cz, cA, S, T, cB, az, aA, cC, cD, aB, cE, cF int32
	var cG, cH, cI, cJ, cK, U, cL, cM, cN, aC, cO, s, cP, t, cQ, cR int32
	var cS, cT, V, cU, cV, cW, cX, cY, W, cZ, c0, c1, d, aD, aE, c2 int32
	var c3, c4, c5, c6, c7, c8, X, c9, da, aF, Y, u, db, dc, v, dd int32
	var aG, de, df, Z, dg, dh, w, di, aH, dj, dk, aa, dl, aI, aJ, aK int32
	var aL, dm, dn, do, dp, dq, dr, ab, ds, dt, du, dv, dw, e, f, g int32
	var dx, dy, dz, dA, dB, dC, x, dD, dE, dF int32
	_ = cR
	i = 0
	aM = m.G1
	if aM == 2 {
		goto h
	}
	y = i
	z = i
	ac = i
	ad = i
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	c = i
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	h = ac
	C = ad
m:
	a6 = m.G1
	ag = 0
	if base.B2i32(a6 == ag)|base.B2i32(c == ag) != 0 {
		goto n
	}
	q = y
o:
	bD = m.G1
	if bD != 0 {
		goto p
	}
	k = h + 12
q:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(c == 1) != 0 {
		goto r
	}
	I = q
s:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(c == 2) != 0 {
		goto t
	}
	r = I
u:
	ce = m.G1
	if ce != 0 {
		goto v
	}
	n = h + 12
w:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(c == 3) != 0 {
		goto x
	}
	P = r
y:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(c == 4) != 0 {
		goto z
	}
	s = P
A:
	cP = m.G1
	if cP != 0 {
		goto B
	}
	t = h + 12
C:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(c == 5) != 0 {
		goto D
	}
E:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(c == 6) != 0 {
		goto F
	}
G:
	dw = m.G1
	if dw == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	y = aU
	z = aR
	ac = aS
	ad = aT
	goto i
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = g
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = C
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	m.StepsLeft = b
	return
j:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	c = a1
	goto k
l:
	a3 = m.G0
	A = 16
	ae = a3 - A
	m.G0 = ae
	a4 = m.G0
	B = a4 - A
	m.G0 = B
	m.StepsLeft = b - 1
	af = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = af
	a5 = *(*int32)(unsafe.Add(a, uint32(af+76)))
	m.G0 = B + A
	h = ae
	C = a5
	goto m
n:
	D = 0
	a7 = m.G1
	if a7 == 2 {
		goto J
	}
	j = 25183972
	ah = D
	ai = D
K:
	bf = m.G1
	if bf == 2 {
		goto L
	}
	aj = D
M:
	bm = m.G1
	if bm == 0 {
		goto N
	}
	F = ah
	G = ai
O:
	bp = m.G1
	ak = 0
	if base.B2i32(bp == ak)|base.B2i32(aj == ak) != 0 {
		goto P
	}
	am = j
Q:
	bs = m.G1
	if bs == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bC = m.G1
	if bC == 1 {
		e = y
		f = z
		g = 0
		goto a
	}
	q = an
	goto o
J:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	bd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	be = *(*int32)(unsafe.Add(a, uint32(E)+8))
	j = bc
	ah = be
	ai = bd
	goto K
S:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = al
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = F
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	an = 0
	goto b
L:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	aj = bl
	goto M
N:
	m.StepsLeft = b - 1
	bn = Fn12754(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bo = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	F = bn
	G = bo
	goto O
P:
	al = 0
	m.StepsLeft = b - 1
	bq = Fn10026(m, j, F, G, al)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto S
	}
	am = bq
	goto Q
R:
	an = am
	goto b
p:
	k = z
	goto q
r:
	m.StepsLeft = b - 1
	bF = Fn5315(m, 2539, q, k)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bG = m.G1
	if bG == ao {
		e = q
		f = k
		g = ao
		goto a
	}
	I = bF
	goto s
t:
	J = 0
	bI = m.G1
	if bI == 2 {
		goto T
	}
	l = 25237242
	ap = J
	aq = J
U:
	bQ = m.G1
	if bQ == 2 {
		goto V
	}
	ar = J
W:
	bX = m.G1
	if bX == 0 {
		goto X
	}
	L = ap
	N = aq
Y:
	b0 = m.G1
	as = 0
	if base.B2i32(b0 == as)|base.B2i32(ar == as) != 0 {
		goto Z
	}
	au = l
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cd = m.G1
	if cd == 1 {
		e = I
		f = k
		g = 2
		goto a
	}
	r = av
	goto u
T:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	bO = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(K)+8))
	l = bN
	ap = bP
	aq = bO
	goto U
ac:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = at
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(O))) = l
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = L
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	av = 0
	goto c
V:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ar = bW
	goto W
X:
	m.StepsLeft = b - 1
	bY = Fn12754(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bZ = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	L = bY
	N = bZ
	goto Y
Z:
	at = 0
	m.StepsLeft = b - 1
	b1 = Fn10026(m, l, L, N, at)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto ac
	}
	au = b1
	goto aa
ab:
	av = au
	goto c
v:
	n = k
	goto w
x:
	m.StepsLeft = b - 1
	cg = Fn5315(m, 2539, r, n)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		e = r
		f = n
		g = 3
		goto a
	}
	P = cg
	goto y
z:
	Q = 0
	cj = m.G1
	if cj == 2 {
		goto ad
	}
	o = 25176141
	aw = Q
	ax = Q
ae:
	cr = m.G1
	if cr == 2 {
		goto af
	}
	ay = Q
ag:
	cy = m.G1
	if cy == 0 {
		goto ah
	}
	S = aw
	T = ax
ai:
	cB = m.G1
	az = 0
	if base.B2i32(cB == az)|base.B2i32(ay == az) != 0 {
		goto aj
	}
	aB = o
ak:
	cE = m.G1
	if cE == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cO = m.G1
	if cO == 1 {
		e = P
		f = n
		g = 4
		goto a
	}
	s = aC
	goto A
ad:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 12
	cn = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(R)))
	cp = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(R)+8))
	o = co
	aw = cq
	ax = cp
	goto ae
am:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aA
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(U))) = o
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	aC = 0
	goto d
af:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	ay = cx
	goto ag
ah:
	m.StepsLeft = b - 1
	cz = Fn12754(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cA = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	S = cz
	T = cA
	goto ai
aj:
	aA = 0
	m.StepsLeft = b - 1
	cC = Fn10026(m, o, S, T, aA)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto am
	}
	aB = cC
	goto ak
al:
	aC = aB
	goto d
B:
	t = n
	goto C
D:
	m.StepsLeft = b - 1
	cR = Fn5315(m, 2539, s, t)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		e = s
		f = t
		g = 5
		goto a
	}
	goto E
F:
	V = 0
	cU = m.G1
	if cU == 2 {
		goto an
	}
	d = C
	aD = V
	aE = V
ao:
	c2 = m.G1
	if c2 == 2 {
		goto ap
	}
	X = V
aq:
	c9 = m.G1
	if c9 == 0 {
		goto ar
	}
	Y = aD
	u = aE
as:
	db = m.G1
	if db == 0 {
		goto at
	}
	v = Y
au:
	dd = m.G1
	aG = 0
	if base.B2i32(dd == aG)|base.B2i32(X == aG) != 0 {
		goto av
	}
	Z = v
aw:
	dg = m.G1
	if dg == 0 {
		goto ax
	}
	w = d
ay:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(X == 1) != 0 {
		goto az
	}
aA:
	dk = m.G1
	if dk == 0 {
		goto aB
	}
	aa = w
e:
	dl = m.G1
	if dl == 0 {
		goto aC
	}
f:
	dv = m.G1
	if dv == 1 {
		e = s
		f = t
		g = 6
		goto a
	}
	goto G
an:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 12
	cY = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(W)))
	c0 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	d = cZ
	aD = c1
	aE = c0
	goto ao
g:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = aL
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = u
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 12
	goto f
ap:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	X = c8
	goto aq
ar:
	da = m.G0
	aF = da - 16
	m.G0 = aF
	Y = base.B2i32(d == 2)
	u = aF
	goto as
at:
	if Y != 0 {
		aa = d
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, _consts[32]))
	v = dc
	goto au
av:
	m.StepsLeft = b - 1
	de = Fn7675(m, d, v)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		aJ = d
		aK = v
		aL = 0
		goto g
	}
	Z = de
	goto aw
ax:
	if Z != 0 {
		aa = d
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, _consts[5]))
	w = dh
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5099(m, w, 25377921, 0)
	a = m.M
	b = m.StepsLeft
	aH = 1
	dj = m.G1
	if dj == aH {
		aJ = w
		aK = Z
		aL = aH
		goto g
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	aI = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(aI+76))) = aa
	m.G0 = u + 16
	goto f
H:
	m.G0 = h + 16
	goto I
}
func Fn5158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, S, T, U, V, W, e, X, Y, Z, aa, ab, ac, o, d, f int32
	var g, x, y, ad, ae, af, ag, ah, ai, aj, j, ak, H, z, al, am int32
	var an, ao, ap, k, aq, ar, as, at, au, A, B, p, I, J, av, aw int32
	var ax, ay, az, aA, aB, K, aC, aD, C, L, aE, aF, aG, D, E, aH int32
	var N, aI, aJ, O, aK, aL, aM, aN, aO, aP, aQ, l, aR, aS, aT, P int32
	var aU, c, aV, Q, aW, aX, F, h, n, aY, aZ, R, a0, a1, q, a2 int32
	var a3, a4, a5, G, a6, a7, a8, a9, r, s, t, u, v, ba, bb, bc int32
	var bd, be, bf, i, bg, bh, bi int32
	w = 0
	S = m.G1
	if S == 2 {
		goto f
	}
	o = l0
	d = l1
	f = l2
	g = l3
	x = w
	y = w
g:
	ad = m.G1
	if ad == 2 {
		goto h
	}
	j = w
i:
	ak = m.G1
	H = 0
	if base.B2i32(ak == H)|base.B2i32(j == H) != 0 {
		goto j
	}
	c = x
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	h = o
	n = y
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
o:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
b:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	q = d
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
t:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
c:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	G = h
w:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
y:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
d:
	a9 = m.G1
	if a9 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 24
	W = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = X
	d = ac
	f = Y
	g = Z
	x = aa
	y = ab
	goto g
a:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = v
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 24
	m.StepsLeft = b
	return 0
h:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	j = aj
	goto i
j:
	z = 0
	al = m.G1
	if al == 2 {
		goto B
	}
	A = o
	B = 12
	p = 27760384
	I = z
	J = z
C:
	av = m.G1
	if av == 2 {
		goto D
	}
	K = z
E:
	aC = m.G1
	if aC == 0 {
		goto F
	}
	D = I
	E = J
G:
	aH = m.G1
	N = 0
	if base.B2i32(aH == N)|base.B2i32(K == N) != 0 {
		goto H
	}
	O = p
I:
	aK = m.G1
	if aK == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aU = m.G1
	if aU == 1 {
		r = o
		s = d
		t = x
		u = y
		v = 0
		goto a
	}
	c = P
	goto k
B:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = *(*int32)(unsafe.Add(a, uint32(k)+8))
	at = *(*int32)(unsafe.Add(a, uint32(k)+12))
	au = *(*int32)(unsafe.Add(a, uint32(k)+16))
	A = aq
	B = ar
	p = as
	I = au
	J = at
	goto C
K:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = D
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 20
	P = 0
	goto e
D:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	K = aB
	goto E
F:
	aD = m.G0
	C = aD - 16
	m.G0 = C
	m.StepsLeft = b - 1
	L = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = L
	aE = *(*int32)(unsafe.Add(a, uint32(L+28)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+328)))
	D = aG
	E = C
	goto G
H:
	m.StepsLeft = b - 1
	aI = Fn5676(m, D, A, B, p)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto K
	}
	O = aI
	goto I
J:
	m.G0 = E + 16
	P = O
	goto e
l:
	Q = c + 20
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aW&1 == 0 {
		goto L
	}
	F = Q
M:
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	h = F
	n = base.B2i32(d == 0)
	goto m
L:
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	F = aX
	goto M
n:
	if n != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn5669(m, c, d)
	a = m.M
	b = m.StepsLeft
	R = 1
	a0 = m.G1
	if a0 == R {
		r = h
		s = d
		t = c
		u = n
		v = R
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = f
	q = base.B2i32(f == 0)
	goto r
s:
	if q != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn5669(m, c, f)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		r = h
		s = q
		t = c
		u = n
		v = 2
		goto a
	}
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = g
	G = base.B2i32(g == 0)
	goto w
x:
	if G != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn5669(m, c, g)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		r = G
		s = q
		t = c
		u = n
		v = 3
		goto a
	}
	goto d
A:
	m.StepsLeft = b
	return c
}
func Fn5519(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, aQ, aR, aS, aT, aU, p, aV, aW, aX, ag, h, ah, aY, aZ, a0 int32
	var a1, a2, a3, a4, j, a5, a6, q, c, r, a7, ai, a8, a9, L, ba int32
	var s, bb, t, aj, bc, bd, ak, be, bf, bg, bh, bi, N, bj, al, bk int32
	var bl, bm, bn, bo, bp, bq, am, br, an, bs, u, bt, ao, ap, bu, bv int32
	var e, bw, aq, ar, as, bx, at, by, bz, bA, bB, bC, bD, bE, O, bF int32
	var bG, bH, P, au, bI, av, Q, bJ, v, bK, bL, w, bM, R, bN, bO int32
	var bP, bQ, bR, S, bS, bT, bU, d, aw, ax, bV, bW, bX, bY, bZ, b0 int32
	var b1, k, b2, b3, ay, x, i, b4, b5, b6, l, b7, az, b8, aA, b9 int32
	var ca, T, cb, n, cc, aB, cd, aC, ce, U, cf, y, cg, ch, ci, aD int32
	var cj, ck, aE, z, aF, cl, cm, cn, aG, co, A, B, C, cp, cq, cr int32
	var cs, ct, cu, V, cv, cw, cx, aH, cy, W, cz, aI, cA, X, cB, cC int32
	var cD, cE, cF, cG, Y, cH, cI, cJ, D, Z, aa, cK, cL, cM, cN, cO int32
	var cP, cQ, ab, cR, aJ, cS, cT, ac, cU, aK, cV, cW, aL, aM, cX, cY int32
	var cZ, c0, c1, c2, ad, c3, c4, c5, c6, c7, E, F, G, H, c8, c9 int32
	var da, db, dc, dd, I, de, df, dg int32
	var dh, J, aN, o, di, dj, g, aO, aP, f, ae, K int64
	af = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	ag = l0
	h = l1
	ah = af
	J = 0
h:
	aY = m.G1
	if aY == 2 {
		goto i
	}
	j = af
j:
	a5 = m.G1
	if a5 == 0 {
		goto k
	}
	c = ag
	r = ah
l:
	a7 = m.G1
	ai = 0
	if base.B2i32(a7 == ai)|base.B2i32(j == ai) != 0 {
		goto m
	}
	L = r
n:
	ba = m.G1
	if ba != 0 {
		goto o
	}
	s = base.B2i32(L < 0)
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	t = h
	o = J
r:
	aj = 1
	bc = m.G1
	if bc|t == 0 {
		Q = base.I32_wrap_i64(o)<<(uint(aj)%32) | aj
		goto s
	}
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	av = t
u:
	Q = av
s:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	v = Q
	ae = o
w:
	bK = m.G1
	if bK == 0 {
		goto x
	}
	w = s
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	W = v
A:
	cz = m.G1
	if cz == 0 {
		goto B
	}
	X = c
C:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
E:
	c7 = m.G1
	if c7 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dh = *(*int64)(unsafe.Add(a, uint32(p)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ag = aV
	h = aX
	ah = aW
	J = dh
	goto h
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = H
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(I))) = E
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = K
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
	m.StepsLeft = b
	return 0
i:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	j = a4
	goto j
k:
	a6 = m.G0
	q = a6 - 160
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = h
	c = q
	r = q + 8
	goto l
m:
	m.StepsLeft = b - 1
	a8 = Fn5467(m, h, r)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		E = c
		F = h
		G = r
		K = J
		H = 0
		goto a
	}
	L = a8
	goto n
o:
	s = L
	goto p
q:
	if s != 0 {
		v = h
		ae = J
		goto w
	}
	aN = *(*int64)(unsafe.Add(a, uint32(c)+56))
	t = base.B2i32(2147483647 < uint64(aN+1073741824))
	o = aN
	goto r
t:
	ak = 0
	be = m.G1
	if be == 2 {
		goto G
	}
	g = o
	al = ak
	aO = 0
H:
	bk = m.G1
	if bk == 2 {
		goto I
	}
	am = ak
J:
	br = m.G1
	if br == 0 {
		goto K
	}
	u = al
	f = aO
L:
	bt = m.G1
	ao = 0
	if base.B2i32(bt == ao)|base.B2i32(am == ao) != 0 {
		goto M
	}
	e = u
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	au = 1
	bI = m.G1
	if bI == au {
		E = c
		F = t
		G = s
		K = o
		H = au
		goto a
	}
	av = P
	goto u
G:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 20
	bi = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bi)))
	di = *(*int64)(unsafe.Add(a, uint32(N)))
	dj = *(*int64)(unsafe.Add(a, uint32(N)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(N)+8))
	g = di
	al = bj
	aO = dj
	goto H
P:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int64)(unsafe.Add(a, uint32(O))) = g
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = f
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	P = 0
	goto c
I:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	am = bq
	goto J
K:
	if !(uint64(g+1073741824) <= 2147483647) {
		aP = g >> 63
		bs = *(*int32)(unsafe.Add(a, _consts[19]))
		u = bs
		f = aP ^ g - aP
		goto L
	}
	an = 1
	P = base.I32_wrap_i64(g)<<(uint(an)%32) | an
	goto c
M:
	ap = 1
	m.StepsLeft = b - 1
	bu = Fn4236(m, u, 2, ap)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == ap {
		goto P
	}
	e = bu
	goto N
O:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq&16384 != 0 {
		goto Q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(bx))) = f
	if 4294967296 <= uint64(f) {
		goto R
	}
	at = base.B2i32(base.I32_wrap_i64(f) != 0)
S:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = at
T:
	if g < 0 {
		goto U
	}
V:
	P = e
	goto c
Q:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = f
	if base.I32_wrap_i64(f) != 0 {
		goto W
	}
	ar = 0
X:
	if 4294967296 <= uint64(f) {
		goto Y
	}
	as = ar
Z:
	*(*int32)(unsafe.Add(a, uint32(e))) = aq&-16744449 | as
	goto T
W:
	ar = 32768
	goto X
Y:
	as = 65536
	goto Z
R:
	at = 2
	goto S
U:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = by & -8193
	goto V
v:
	m.G0 = c + 160
	m.StepsLeft = b
	return Q
x:
	bL = *(*int32)(unsafe.Add(a, _consts[33]))
	w = bL
	goto y
z:
	R = 0
	bN = m.G1
	if bN == 2 {
		goto aa
	}
	d = v
	aw = R
	ax = R
ab:
	bV = m.G1
	if bV == 2 {
		goto ac
	}
	k = R
ad:
	b2 = m.G1
	if b2 == 0 {
		goto ae
	}
	x = aw
	i = ax
af:
	b4 = m.G1
	if b4 == 0 {
		goto ag
	}
	l = x
ah:
	b7 = m.G1
	if l != 0 {
		goto ai
	}
	az = 1
aj:
	if az != 0 {
		goto ak
	}
	n = l
al:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(k == 1) != 0 {
		goto am
	}
	U = d
an:
	cf = m.G1
	if cf == 0 {
		goto ao
	}
	y = U
ap:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(k == 2) != 0 {
		goto aq
	}
	aD = y
ar:
	cj = m.G1
	if cj == 0 {
		goto as
	}
	aE = aD
at:
	z = aE
	aF = n
au:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(k == 3) != 0 {
		goto av
	}
	aG = z
aw:
	co = m.G1
	if co == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cy = m.G1
	if cy == 1 {
		E = c
		F = v
		G = w
		K = ae
		H = 2
		goto a
	}
	W = aH
	goto A
aa:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	bT = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	d = bS
	aw = bU
	ax = bT
	goto ab
b:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = C
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(V))) = A
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = i
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	aH = 0
	goto d
ac:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	k = b1
	goto ad
ae:
	b3 = m.G0
	ay = b3 - 16
	m.G0 = ay
	x = base.B2i32(d == 0)
	i = ay
	goto af
ag:
	if x != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b5&31 == 5 {
		z = d
		aF = x
		goto au
	}
e:
	b6 = *(*int32)(unsafe.Add(a, _consts[34]))
	l = b6
	goto ah
ai:
	az = b7
	goto aj
ak:
	b8 = m.G1
	aA = 0
	if base.B2i32(b8 == aA)|base.B2i32(k == aA) != 0 {
		goto ay
	}
	T = l
az:
	cb = m.G1
	if cb == 0 {
		goto aA
	}
aB:
	n = T
	goto al
ay:
	m.StepsLeft = b - 1
	b9 = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		A = d
		B = l
		C = 0
		goto b
	}
	T = b9
	goto az
aA:
	*(*int32)(unsafe.Add(a, _consts[34])) = T
	goto aB
am:
	aB = 0
	m.StepsLeft = b - 1
	cd = Fn11096(m, d, n, aB, aB, d)
	a = m.M
	b = m.StepsLeft
	aC = 1
	ce = m.G1
	if ce == aC {
		A = d
		B = n
		C = aC
		goto b
	}
	U = cd
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	y = i + 12
	goto ap
aq:
	m.StepsLeft = b - 1
	ch = Fn9649(m, y)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		A = y
		B = n
		C = 2
		goto b
	}
	aD = ch
	goto ar
as:
	ck = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aE = ck
	goto at
av:
	m.StepsLeft = b - 1
	cm = Fn5460(m, z)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		A = z
		B = aF
		C = 3
		goto b
	}
	aG = cm
	goto aw
ax:
	m.G0 = i + 16
	aH = aG
	goto d
B:
	aI = c + 156
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aI))) = W
	cA = *(*int32)(unsafe.Add(a, uint32(c)+156))
	X = cA
	goto C
D:
	cC = m.G1
	if cC == 2 {
		goto aC
	}
	D = 25254368
	Z = w
	aa = X
aD:
	cK = m.G1
	if cK == 2 {
		goto aE
	}
	ab = 0
aF:
	cR = m.G1
	aJ = 0
	if base.B2i32(cR == aJ)|base.B2i32(ab == aJ) != 0 {
		goto aG
	}
	ac = D
aH:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(ab == 1) != 0 {
		goto aI
	}
aJ:
	cW = m.G1
	if cW == 0 {
		goto aK
	}
aL:
	c6 = m.G1
	if c6 == 1 {
		E = X
		F = W
		G = w
		K = ae
		H = 3
		goto a
	}
	goto E
aC:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 12
	cG = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	cI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	D = cH
	Z = cI
	aa = cJ
	goto aD
f:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aM
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aa
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	goto aL
aE:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ab = cQ
	goto aF
aG:
	m.StepsLeft = b - 1
	cS = Fn5235(m, D, Z, aa)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		aL = D
		aM = 0
		goto f
	}
	ac = cS
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5273(m, ac)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cV = m.G1
	if cV == aK {
		aL = ac
		aM = aK
		goto f
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5550(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aU, aV, aW, aX, aY, Q, aZ, a0, a1, aj, d, ak, a2, a3, a4 int32
	var a5, a6, a7, a8, n, a9, ba, al, R, h, bb, am, bc, bd, o, be int32
	var an, bf, ao, bg, bh, S, bi, z, bj, T, bk, bl, bm, bn, bo, p int32
	var bp, bq, br, bs, bt, A, U, V, W, X, bu, bv, bw, bx, by, bz int32
	var bA, bB, ap, aq, bC, bD, ar, bE, bF, bG, bH, bI, bJ, bK, q, bL int32
	var bM, bN, as, at, bO, Y, bP, B, bQ, Z, bR, bS, bT, bU, bV, au int32
	var bW, bX, C, av, bY, bZ, b0, b1, b2, b3, b4, aw, b5, ax, f, ay int32
	var b6, b7, b8, az, b9, ca, aa, cb, aA, cc, cd, ce, cf, cg, ch, ci int32
	var aB, cj, ck, cl, aC, cm, aD, cn, co, aE, ab, ac, cp, D, cq, cr int32
	var cs, ct, cu, E, cv, cw, cx, cy, c, aF, aG, r, cz, cA, cB, cC int32
	var cD, cE, cF, i, cG, cH, aH, aI, F, ad, cI, aJ, ae, cJ, aK, cK int32
	var cL, e, cM, G, cN, H, aL, aM, s, af, cO, cP, aN, cQ, t, cR int32
	var cS, cT, I, J, cU, cV, cW, aO, g, j, k, l, cX, cY, cZ, K int32
	var c0, c1, c2, aP, c3, u, v, w, x, y, c4, c5, c6, c7, c8, c9 int32
	var L, da, db, dc, aQ, dd, ag, de, aR, df, dg, aS, dh, aT, N, O int32
	var P, di, dj, dk, dl, dm, dn, ah, do, dp, dq int32
	ai = 0
	aU = m.G1
	if aU == 2 {
		goto i
	}
	aj = l0
	d = l1
	ak = ai
j:
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	n = ai
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	R = aj
	h = ak
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	o = R
p:
	be = m.G1
	if o != 0 {
		goto q
	}
	an = 1
r:
	if an != 0 {
		goto s
	}
	z = o
t:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
	Y = z
v:
	bP = m.G1
	if bP == 0 {
		goto w
	}
	B = Y
x:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
	aD = B
z:
	cn = m.G1
	if cn == 0 {
		goto A
	}
	aE = d
B:
	ab = aD
	ac = aE
C:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(n == 3) != 0 {
		goto D
	}
	ag = ab
E:
	de = m.G1
	if de == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aj = aZ
	d = a1
	ak = a0
	goto j
b:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = P
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = N
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = h
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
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
	n = a8
	goto l
m:
	ba = m.G0
	al = ba - 16
	m.G0 = al
	R = base.B2i32(d == 0)
	h = al
	goto n
o:
	if R != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = base.B2i32(am&31 == 5)
	if am&31 == 5 {
		ab = bc
		ac = d
		goto C
	}
d:
	bd = *(*int32)(unsafe.Add(a, _consts[34]))
	o = bd
	goto p
q:
	an = be
	goto r
s:
	bf = m.G1
	ao = 0
	if base.B2i32(bf == ao)|base.B2i32(n == ao) != 0 {
		goto G
	}
	S = o
H:
	bi = m.G1
	if bi == 0 {
		goto I
	}
J:
	z = S
	goto t
G:
	m.StepsLeft = b - 1
	bg = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		N = o
		O = d
		P = 0
		goto b
	}
	S = bg
	goto H
I:
	*(*int32)(unsafe.Add(a, _consts[34])) = S
	goto J
u:
	T = 0
	bk = m.G1
	if bk == 2 {
		goto K
	}
	A = d
	U = z
	V = T
	W = T
	X = d
L:
	bu = m.G1
	bv = m.G1
	if bv == 2 {
		goto M
	}
	ap = T
N:
	if base.B2i32(bu == 0)|base.B2i32(ap == 0) != 0 {
		goto O
	}
	ar = A
P:
	bE = m.G1
	if bE == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = 1
	bO = m.G1
	if bO == at {
		N = z
		O = d
		P = at
		goto b
	}
	Y = as
	goto v
K:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	br = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+16))
	A = bp
	U = bq
	V = br
	W = bs
	X = bt
	goto L
R:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aq
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = X
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
	as = 0
	goto e
M:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ap = bB
	goto N
O:
	aq = 0
	m.StepsLeft = b - 1
	bC = Fn10930(m, A, U, V, W, X, aq)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto R
	}
	ar = bC
	goto P
Q:
	as = ar
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Y
	B = h + 12
	goto x
y:
	Z = 0
	bR = m.G1
	if bR == 2 {
		goto S
	}
	C = B
	av = Z
T:
	bY = m.G1
	if bY == 2 {
		goto U
	}
	aw = Z
V:
	b5 = m.G1
	if b5 == 0 {
		goto W
	}
	f = av
	ay = Z
X:
	b6 = m.G1
	if b6 == 0 {
		goto Y
	}
Z:
	b8 = m.G1
	az = 0
	if base.B2i32(b8 == az)|base.B2i32(aw == az) != 0 {
		goto aa
	}
	aa = f
ab:
	cb = m.G1
	if cb == 0 {
		goto ac
	}
ad:
	aA = aa
ae:
	cc = m.G1
	if cc == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cm = m.G1
	if cm == 1 {
		N = B
		O = d
		P = 2
		goto b
	}
	aD = aC
	goto z
S:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(au)))
	bX = *(*int32)(unsafe.Add(a, uint32(au)+4))
	C = bW
	av = bX
	goto T
ag:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = C
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = f
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	aC = 0
	goto f
U:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aw = b4
	goto V
W:
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	f = ax
	ay = base.B2i32(ax == 0)
	goto X
Y:
	if ay != 0 {
		goto g
	}
	if f&3 != 0 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b7&31 == 5 {
		aA = f
		goto ae
	}
g:
	goto Z
aa:
	m.StepsLeft = b - 1
	b9 = Fn7699(m, f, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ag
	}
	aa = b9
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(C))) = aa
	goto ad
af:
	aC = aA
	goto f
A:
	co = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aE = co
	goto B
D:
	D = 0
	cq = m.G1
	if cq == 2 {
		goto ah
	}
	c = ac
	aF = D
	aG = D
	r = D
ai:
	cz = m.G1
	if cz == 2 {
		goto aj
	}
	i = D
ak:
	cG = m.G1
	if cG == 0 {
		goto al
	}
	F = aF
	ad = aG
am:
	cI = m.G1
	if F != 0 {
		goto an
	}
	aJ = 1
ao:
	ae = 0
	cJ = m.G1
	if base.B2i32(cJ == ae)|base.B2i32(i == ae) != 0 {
		goto ap
	}
	aK = ae
aq:
	if aK != 0 {
		goto ar
	}
	e = ad
as:
	cM = m.G1
	if cM != 0 {
		goto at
	}
	G = base.B2i32(e&-3 == 0)
au:
	cN = m.G1
	if cN == 0 {
		goto av
	}
	s = G
	af = r
aw:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(i == 1) != 0 {
		goto ax
	}
	t = af
ay:
	cR = m.G1
	if cR == 0 {
		goto az
	}
	I = s
	J = e
aA:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(i == 2) != 0 {
		goto aB
	}
	aO = c
aC:
	g = aO
	j = I
	k = J
	l = t
c:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(i == 3) != 0 {
		goto aD
	}
	K = g
aE:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(i == 4) != 0 {
		goto aF
	}
	aP = K
aG:
	c3 = m.G1
	if c3 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dd = m.G1
	if dd == 1 {
		N = ab
		O = ac
		P = 3
		goto b
	}
	ag = aQ
	goto E
ah:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(E)))
	cw = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = cv
	aF = cy
	aG = cx
	r = cw
	goto ai
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = y
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(L))) = u
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = x
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	aQ = 0
	goto h
aj:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	i = cF
	goto ak
al:
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = 127
	aI = int32(uint32(cH)>>22) & aH
	F = base.B2i32(aI != aH)
	ad = aI
	goto am
an:
	aJ = cI
	goto ao
ap:
	aK = aJ
	goto aq
ar:
	m.StepsLeft = b - 1
	cK = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		u = c
		v = F
		w = ad
		x = r
		y = 0
		goto a
	}
	e = cK
	goto as
at:
	G = F
	goto au
av:
	if G != 0 {
		g = c
		j = G
		k = e
		l = r
		goto c
	}
	m.StepsLeft = b - 1
	H = Fn4680(m)
	a = m.M
	b = m.StepsLeft
	if H == e {
		g = c
		j = H
		k = e
		l = r
		goto c
	}
	m.StepsLeft = b - 1
	aL = Fn4686(m)
	a = m.M
	b = m.StepsLeft
	aM = base.B2i32(aL == 0)
	if aL == 0 {
		g = c
		j = H
		k = e
		l = aM
		goto c
	}
	s = H
	af = aM
	goto aw
ax:
	m.StepsLeft = b - 1
	cP = Fn9575(m, c)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cQ = m.G1
	if cQ == aN {
		u = c
		v = s
		w = e
		x = af
		y = aN
		goto a
	}
	t = cP
	goto ay
az:
	if t != 0 {
		g = c
		j = s
		k = e
		l = t
		goto c
	}
	m.StepsLeft = b - 1
	cS = Fn4630(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cT = Fn4630(m, s)
	a = m.M
	b = m.StepsLeft
	I = cT
	J = cS
	goto aA
aB:
	m.StepsLeft = b - 1
	cV = Fn9600(m, c, J, I)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		u = c
		v = I
		w = J
		x = t
		y = 2
		goto a
	}
	aO = cV
	goto aC
aD:
	m.StepsLeft = b - 1
	cY = Fn5461(m, g)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		u = g
		v = j
		w = k
		x = l
		y = 3
		goto a
	}
	K = cY
	goto aE
aF:
	m.StepsLeft = b - 1
	c1 = Fn9608(m, K)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		u = K
		v = j
		w = k
		x = l
		y = 4
		goto a
	}
	aP = c1
	goto aG
aH:
	aQ = aP
	goto h
F:
	aR = ag + 16
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if df&32 != 0 {
		goto aI
	}
	aS = aR
aJ:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	m.G0 = h + 16
	if dh == 47 {
		goto aK
	}
	aT = 0
aL:
	m.StepsLeft = b
	return aT
aI:
	dg = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = dg
	goto aJ
aK:
	aT = 6
	goto aL
}
func Fn5665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, R, S, T, U, V, d, W, X, Y, Z, aa, ab, e, j, k int32
	var t, u, v, ac, ad, ae, af, ag, ah, ai, p, aj, ak, l, w, x int32
	var al, am, an, n, h, q, ao, y, z, ap, aq, c, ar, as, A, f int32
	var r, o, s, at, B, C, D, E, au, F, G, H, I, J, av, K int32
	var aw, ax, L, N, O, P, Q, ay, az, aA, aB, aC, aD, g, aE, aF int32
	var aG int32
	i = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	e = l0
	j = l1
	k = l2
	t = i
	u = i
	v = i
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	p = i
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	n = t
	h = u
	q = v
h:
	ao = m.G1
	y = 0
	if base.B2i32(ao == y)|base.B2i32(p == y) != 0 {
		goto i
	}
	c = k
j:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if c&3 != 0 {
		r = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&31 != 26 {
		r = f
		goto a
	}
	if f&127002 == 53274 {
		r = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f & -131078
	C = f
	D = A
	E = h
l:
	au = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	F = C
	G = D
	H = E
	I = base.B2i32(au&64 == 0)
m:
	if I != 0 {
		goto n
	}
	J = 1
o:
	if J != 0 {
		goto p
	}
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 24
	V = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = W
	j = ab
	k = X
	t = Y
	u = Z
	v = aa
	goto d
b:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = Q
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 24
	m.StepsLeft = b
	return 0
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	p = ai
	goto f
g:
	ak = m.G0
	l = ak - 16
	m.G0 = l
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	x = 12
	al = *(*int32)(unsafe.Add(a, uint32(w+28)))
	am = *(*int32)(unsafe.Add(a, uint32(al+x)))
	an = *(*int32)(unsafe.Add(a, uint32(am+328)))
	n = l
	h = an
	q = l + x
	goto h
i:
	z = 1
	m.StepsLeft = b - 1
	ap = Fn5662(m, h, e, j, z, k, q)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == z {
		L = e
		N = j
		O = k
		P = h
		Q = 0
		goto b
	}
	c = ap
	goto j
k:
	F = e
	G = j
	H = h
	I = e
	goto m
a:
	o = int32(uint32(A-12) >> 2)
	s = 127
	at = base.B2i32(uint32(o) < uint32(s))
	if uint32(o) < uint32(s) {
		goto s
	}
	B = s
t:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = B<<19 | 1610612736
	C = r
	D = o
	E = at
	goto l
s:
	B = o
	goto t
n:
	J = ar
	goto o
p:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(p == 1) != 0 {
		goto u
	}
v:
	goto q
u:
	m.StepsLeft = b - 1
	Fn5663(m, c)
	a = m.M
	b = m.StepsLeft
	K = 1
	aw = m.G1
	if aw == K {
		L = F
		N = G
		O = c
		P = H
		Q = K
		goto b
	}
	goto v
r:
	m.G0 = n + 16
	m.StepsLeft = b
	return c
}
func Fn6097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aB, aC, aD, aE, aF, f, aG, aH, aI, aJ, aK, aL, c, p, D int32
	var E, F, G, aM, aN, aO, aP, aQ, aR, aS, q, aT, r, aU, aV, T int32
	var aW, U, aX, s, V, t, l, n, aY, W, u, aZ, a0, a1, a2, a3 int32
	var g, a4, a5, a6, a7, a8, a9, h, v, w, X, Y, Z, ba, bb, bc int32
	var bd, be, bf, bg, H, bh, bi, x, aa, ab, bj, bk, bl, y, o, I int32
	var bm, ac, ad, bn, bo, d, bp, bq, ae, i, J, z, K, br, af, ag int32
	var ah, ai, bs, aj, ak, al, am, an, bt, ao, bu, bv, ap, aq, ar, as int32
	var at, bw, bx, by, bz, bA, bB, j, bC, bD, bE, au, bF, e, bG, bH int32
	var A, av, L, bI, bJ, aw, bK, ax, B, ay, az, aA, bL, bM, bN, N int32
	var O, P, Q, R, bO, bP, bQ, bR, bS, bT, k, bU, bV, bW int32
	var S int64
	C = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	c = l0
	p = l1
	D = l2
	E = l3
	F = C
	G = C
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	q = C
i:
	aT = m.G1
	if aT != 0 {
		goto j
	}
	r = base.B2i32(E == 0)
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	t = r
	l = F
	n = G
m:
	aY = m.G1
	W = 0
	if base.B2i32(aY == W)|base.B2i32(q == W) != 0 {
		goto n
	}
	e = t
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	L = l
q:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
	ax = c
s:
	B = ax
	ay = e
	az = L
	aA = n
t:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(q == 2) != 0 {
		goto u
	}
v:
	bN = m.G1
	if bN == 0 {
		goto w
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
	f = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aG
	p = aL
	D = aH
	E = aI
	F = aJ
	G = aK
	goto g
a:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = R
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = Q
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 24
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
	q = aS
	goto i
j:
	r = E
	goto k
l:
	if r != 0 {
		B = c
		ay = r
		az = F
		aA = G
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&32768 == 0 {
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+28)))
	U = aW
y:
	aX = base.I32_div_s(p, int32(2))
	s = U + aX
	if 4 < uint32(s) {
		goto c
	}
	if uint32(s) <= 2 {
		goto c
	}
	V = s<<3 + 20
z:
	t = V
	l = s
	n = aV
	goto m
c:
	V = 40
	goto z
x:
	U = int32(uint32(T)>>16) & 15
	goto y
n:
	u = 0
	aZ = m.G1
	if aZ == 2 {
		goto A
	}
	h = n
	v = 8
	w = t
	X = u
	Y = u
	Z = u
B:
	ba = m.G1
	if ba == 2 {
		goto C
	}
	H = u
D:
	bh = m.G1
	if bh == 0 {
		goto E
	}
	y = X
	o = Y
	I = Z
F:
	bm = m.G1
	ac = 0
	if base.B2i32(bm == ac)|base.B2i32(H == ac) != 0 {
		goto G
	}
	d = w
H:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto I
	}
	ae = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if d&3 != 0 {
		J = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i&31 != 26 {
		J = i
		goto b
	}
	if i&127002 == 53274 {
		J = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i & -131078
	ag = i
	ah = ae
	ai = o
J:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	aj = ag
	ak = ah
	al = ai
	am = base.B2i32(bs&64 == 0)
K:
	if am != 0 {
		goto L
	}
	an = 1
M:
	if an != 0 {
		goto N
	}
O:
	bv = m.G1
	if bv == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bF = m.G1
	if bF == 1 {
		N = c
		O = t
		P = l
		Q = n
		R = 0
		goto a
	}
	e = au
	goto o
A:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = a4
	v = a9
	w = a5
	X = a6
	Y = a7
	Z = a8
	goto B
e:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = at
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = I
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 24
	au = 0
	goto d
C:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	H = bg
	goto D
E:
	bi = m.G0
	x = bi - 16
	m.G0 = x
	m.StepsLeft = b - 1
	aa = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aa
	ab = 12
	bj = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+ab)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+328)))
	y = x
	o = bl
	I = x + ab
	goto F
G:
	ad = 1
	m.StepsLeft = b - 1
	bn = Fn5662(m, o, h, v, ad, w, I)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == ad {
		ap = h
		aq = v
		ar = w
		as = o
		at = 0
		goto e
	}
	d = bn
	goto H
I:
	aj = h
	ak = v
	al = o
	am = h
	goto K
b:
	z = int32(uint32(ae-12) >> 2)
	K = 127
	br = base.B2i32(uint32(z) < uint32(K))
	if uint32(z) < uint32(K) {
		goto Q
	}
	af = K
R:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = af<<19 | 1610612736
	ag = J
	ah = z
	ai = br
	goto J
Q:
	af = z
	goto R
L:
	an = bp
	goto M
N:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(H == 1) != 0 {
		goto S
	}
T:
	goto O
S:
	m.StepsLeft = b - 1
	Fn5663(m, d)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bu = m.G1
	if bu == ao {
		ap = aj
		aq = ak
		ar = d
		as = al
		at = ao
		goto e
	}
	goto T
P:
	m.G0 = y + 16
	au = d
	goto d
p:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	if 5 <= uint32(l) {
		goto U
	}
	av = l
V:
	L = av
	goto q
U:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bH | 32768
	A = e + 16
	S = 0
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(A))) = S
	av = A
	goto V
r:
	m.StepsLeft = b - 1
	bJ = Fn6034(m, e, c)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bK = m.G1
	if bK == aw {
		N = c
		O = e
		P = L
		Q = n
		R = aw
		goto a
	}
	ax = bJ
	goto s
u:
	m.StepsLeft = b - 1
	Fn6095(m, p, D, B)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		N = B
		O = ay
		P = az
		Q = aA
		R = 2
		goto a
	}
	goto v
w:
	m.StepsLeft = b
	return B
}
func Fn6285(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, al, am, an, ao, ap, o, aq, ar, as, at, Q, c, g, h, au int32
	var av, aw, ax, ay, az, aA, i, aB, d, aC, aD, R, S, D, e, f int32
	var aE, p, E, F, aF, T, aG, aH, U, aI, V, aJ, G, aK, aL, j int32
	var q, aM, H, aN, aO, aP, aQ, aR, W, aS, aT, X, Y, aU, aV, aW int32
	var aX, aY, aZ, a0, Z, a1, a2, aa, a3, r, k, a4, a5, ab, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, ac, bf, bg, bh, ad, ae, bi, I, bj int32
	var s, bk, J, bl, bm, bn, bo, bp, K, bq, br, bs, l, af, ag, bt int32
	var bu, bv, bw, bx, by, bz, ah, bA, bB, bC, L, N, bD, ai, bE, bF int32
	var aj, bG, bH, bI, bJ, bK, bL, bM, O, bN, bO, bP, ak, bQ, P, bR int32
	var t, n, u, v, bS, bT, bU, w, x, y, z, A, bV, bW, bX, bY int32
	var bZ, b0, B, b1, b2, b3 int32
	C = 0
	al = m.G1
	if al == 2 {
		goto e
	}
	Q = l0
	c = l1
	g = C
	h = C
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	i = C
h:
	aB = m.G1
	if aB != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	D = d
	e = g
	f = h
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	F = D
n:
	aF = m.G1
	T = 0
	if base.B2i32(aF == T)|base.B2i32(i == T) != 0 {
		goto o
	}
p:
	aH = m.G1
	if aH == 0 {
		goto q
	}
	U = F
r:
	aI = m.G1
	if aI == 0 {
		goto s
	}
	j = U
	q = c
t:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	I = j
v:
	bj = m.G1
	if bj != 0 {
		goto w
	}
	s = I + 5
x:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
	P = s
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	t = P
	n = q
	u = e
	v = f
b:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	bU = m.G1
	if bU == 0 {
		goto D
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
	o = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+8))
	as = *(*int32)(unsafe.Add(a, uint32(o)+12))
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Q = aq
	c = at
	g = ar
	h = as
	goto f
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = A
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(B))) = w
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = z
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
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
	i = aA
	goto h
i:
	d = Q
	goto j
k:
	if d != 0 {
		t = d
		n = c
		u = g
		v = h
		goto b
	}
	if c&3 != 0 {
		t = d
		n = c
		u = g
		v = h
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD&31 != 12 {
		t = d
		n = c
		u = g
		v = h
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16)))
	S = R & -2
	D = S
	e = R
	f = S
	goto l
m:
	p = D
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 27761788 {
		U = p
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if E != 0 {
		p = E
		goto E
	}
	F = E
	goto n
o:
	m.StepsLeft = b - 1
	Fn5139(m, f, 27761788)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		w = F
		x = c
		y = e
		z = f
		A = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	V = c + 20
	if e&1 == 0 {
		goto F
	}
	G = V
G:
	aK = *(*int32)(unsafe.Add(a, uint32(G+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	j = int32(uint32(aL)>>8) & 127
	q = G
	goto t
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	G = aJ
	goto G
u:
	H = 0
	aN = m.G1
	if aN == 2 {
		goto H
	}
	X = H
	Y = H
I:
	aU = m.G1
	if aU == 2 {
		goto J
	}
	Z = H
K:
	a1 = m.G1
	if a1 == 0 {
		goto L
	}
	r = X
	k = Y
M:
	a4 = m.G1
	if a4 == 0 {
		goto N
	}
O:
	a5 = m.G1
	ab = 0
	if base.B2i32(a5 == ab)|base.B2i32(Z == ab) != 0 {
		goto P
	}
Q:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
S:
	a8 = m.G1
	if a8 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = 1
	bi = m.G1
	if bi == ae {
		w = j
		x = q
		y = e
		z = f
		A = ae
		goto a
	}
	I = ad
	goto v
H:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 8
	aR = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(W)))
	aT = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = aT
	Y = aS
	goto I
U:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = k
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = r
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 8
	ad = 0
	goto c
J:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Z = a0
	goto K
L:
	a2 = m.G0
	aa = a2 - 16
	m.G0 = aa
	m.StepsLeft = b - 1
	a3 = Fn7441(m, j)
	a = m.M
	b = m.StepsLeft
	r = a3
	k = aa
	goto M
N:
	if r != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	goto O
P:
	m.StepsLeft = b - 1
	Fn5129(m, 25297726, k)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto U
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.G0 = k + 16
	ad = r
	goto c
w:
	s = I
	goto x
y:
	J = 0
	bl = m.G1
	if bl == 2 {
		goto V
	}
	l = s
	af = J
	ag = J
W:
	bt = m.G1
	if bt == 2 {
		goto X
	}
	ah = J
Y:
	bA = m.G1
	if bA == 0 {
		goto Z
	}
	L = af
	N = ag
aa:
	bD = m.G1
	ai = 0
	if base.B2i32(bD == ai)|base.B2i32(ah == ai) != 0 {
		goto ab
	}
	aj = l
ac:
	bG = m.G1
	if bG == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bQ = m.G1
	if bQ == 1 {
		w = s
		x = q
		y = e
		z = f
		A = 2
		goto a
	}
	P = ak
	goto z
V:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 12
	bp = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	br = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(K)+8))
	l = bq
	af = bs
	ag = br
	goto W
ae:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(O))) = l
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = L
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	ak = 0
	goto d
X:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ah = bz
	goto Y
Z:
	m.StepsLeft = b - 1
	bB = Fn12754(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bC = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	L = bB
	N = bC
	goto aa
ab:
	m.StepsLeft = b - 1
	bE = Fn10055(m, l, L, N)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto ae
	}
	aj = bE
	goto ac
ad:
	ak = aj
	goto d
A:
	m.StepsLeft = b
	return P
B:
	m.StepsLeft = b - 1
	Fn5140(m, n, 25275702)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		w = t
		x = n
		y = u
		z = v
		A = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6307(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, am, v, w, e int32
	var x, O, f, an, ao, ap, aq, ar, as, at, l, au, av, n, aw, P int32
	var y, ax, ay, az, aA, aB, j, aC, aD, aE, aF, aG, z, A, o, Q int32
	var R, aH, aI, aJ, aK, aL, aM, aN, S, aO, aP, B, T, aQ, aR, aS int32
	var C, D, aT, U, aU, aV, V, aW, aX, aY, aZ, a0, a1, a2, k, a3 int32
	var a4, a5, W, a6, c, a7, g, a8, a9, X, Y, E, p, q, ba, r int32
	var F, G, bb, Z, bc, bd, aa, be, ab, bf, H, s, t, u, bg, bh int32
	var bi, I, J, K, L, N, bj, bk, bl, bm, bn, bo, h, bp, bq, br int32
	i = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	v = l0
	w = l1
	e = i
	x = i
	O = i
	f = i
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	l = i
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	n = O
i:
	aw = m.G1
	P = 0
	if base.B2i32(aw == P)|base.B2i32(l == P) != 0 {
		goto j
	}
	c = x
k:
	a7 = m.G1
	if a7 != 0 {
		goto l
	}
	g = base.B2i32(c == 0)
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	E = e
	p = g
	q = f
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	G = E
q:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	aa = G
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	s = aa
	t = p
	u = q
a:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	bi = m.G1
	if bi == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 24
	ag = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = ah
	w = am
	e = ai
	x = ak
	O = aj
	f = al
	goto e
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = N
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = L
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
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
	l = at
	goto g
h:
	av = *(*int32)(unsafe.Add(a, _consts[35]))
	n = av
	goto i
j:
	y = 0
	ax = m.G1
	if ax == 2 {
		goto z
	}
	z = n
	A = 8
	o = 27761788
	Q = y
	R = y
A:
	aH = m.G1
	if aH == 2 {
		goto B
	}
	S = y
C:
	aO = m.G1
	if aO == 0 {
		goto D
	}
	C = Q
	D = R
E:
	aT = m.G1
	U = 0
	if base.B2i32(aT == U)|base.B2i32(S == U) != 0 {
		goto F
	}
	V = o
G:
	aW = m.G1
	if aW == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = m.G1
	if a6 == 1 {
		I = e
		J = x
		K = n
		L = f
		N = 0
		goto b
	}
	c = W
	goto k
z:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	z = aC
	A = aD
	o = aE
	Q = aG
	R = aF
	goto A
I:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	W = 0
	goto c
B:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	S = aN
	goto C
D:
	aP = m.G0
	B = aP - 16
	m.G0 = B
	m.StepsLeft = b - 1
	T = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = T
	aQ = *(*int32)(unsafe.Add(a, uint32(T+28)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+328)))
	C = aS
	D = B
	goto E
F:
	m.StepsLeft = b - 1
	aU = Fn5676(m, C, z, A, o)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto I
	}
	V = aU
	goto G
H:
	m.G0 = D + 16
	W = V
	goto c
l:
	g = n
	goto m
n:
	if g != 0 {
		s = e
		t = g
		u = f
		goto a
	}
	if c&3 != 0 {
		s = e
		t = g
		u = f
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9&31 != 12 {
		s = e
		t = g
		u = f
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = X & -2
	E = Y
	p = Y
	q = X
	goto o
p:
	r = E
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 27761788 {
		aa = r
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if F != 0 {
		r = F
		goto J
	}
	G = F
	goto q
r:
	m.StepsLeft = b - 1
	Fn5139(m, p, 27761788)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bc = m.G1
	if bc == Z {
		I = G
		J = c
		K = p
		L = q
		N = Z
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ab = c + 20
	if q&1 == 0 {
		goto K
	}
	H = ab
L:
	*(*int32)(unsafe.Add(a, uint32(H))) = v
	*(*int32)(unsafe.Add(a, uint32(H+4))) = w
	m.StepsLeft = b
	return c
K:
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	H = bf
	goto L
w:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25275702)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		I = s
		J = c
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
func Fn6389(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, N, O, P, Q, R, z, S, T, c, A, U, V, W, X, Y int32
	var Z, aa, d, ab, h, ac, o, k, ad, B, p, ae, C, af, ag, i int32
	var ah, l, ai, D, aj, ak, j, al, am, an, q, ao, ap, n, aq, ar int32
	var as, r, s, at, t, au, av, aw, ax, ay, E, az, aA, F, G, aB int32
	var aC, aD, aE, aF, aG, aH, H, aI, aJ, u, I, v, w, aK, J, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, K, aT, aU, aV, aW, aX, aY, x, aZ int32
	var a0, a1, e, f, g, a2, a3, a4, a5, a6, a7, L, a8, a9, ba int32
	y = 0
	N = m.G1
	if N == 2 {
		goto d
	}
	c = l0
	A = y
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	d = y
g:
	ab = m.G1
	if ab != 0 {
		goto h
	}
	h = base.B2i32(c == 0)
i:
	ac = m.G1
	if ac == 0 {
		goto j
	}
	k = h
k:
	ad = m.G1
	if k != 0 {
		goto l
	}
	B = 1
m:
	p = 0
	ae = m.G1
	if base.B2i32(ae == p)|base.B2i32(d == p) != 0 {
		goto n
	}
	C = p
o:
	if C != 0 {
		goto p
	}
q:
	ag = m.G1
	if ag == 0 {
		goto r
	}
	l = k
s:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
u:
	ak = m.G1
	if ak == 0 {
		goto v
	}
	j = l
b:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	an = m.G1
	if an == 0 {
		goto y
	}
	q = j
z:
	ao = m.G1
	if ao == 0 {
		goto A
	}
	n = c
B:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
D:
	as = m.G1
	if as == 0 {
		goto E
	}
	r = n
	s = q
F:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	aX = m.G1
	if aX == 0 {
		goto I
	}
	x = r
J:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(d == 5) != 0 {
		goto K
	}
L:
	a1 = m.G1
	if a1 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 8
	R = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	T = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = S
	A = T
	goto e
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = g
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(L))) = e
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = f
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 8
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
	d = aa
	goto g
h:
	h = A
	goto i
j:
	if h != 0 {
		j = h
		goto b
	}
	if c&3 != 0 {
		j = h
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o&2048 != 0 {
		j = o
		goto b
	}
	k = base.B2i32(o&16415 != 16389)
	goto k
l:
	B = ad
	goto m
n:
	C = B
	goto o
p:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		e = c
		f = k
		g = 0
		goto a
	}
	goto q
r:
	i = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if i == 0 {
		q = i
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ah < 0 {
		r = c
		s = i
		goto F
	}
	l = i
	goto s
t:
	m.StepsLeft = b - 1
	Fn6390(m, l)
	a = m.M
	b = m.StepsLeft
	D = 1
	aj = m.G1
	if aj == D {
		e = c
		f = l
		g = D
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return c
w:
	m.StepsLeft = b - 1
	Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		e = c
		f = j
		g = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ap = *(*int32)(unsafe.Add(a, _consts[36]))
	n = ap
	goto B
C:
	m.StepsLeft = b - 1
	Fn5099(m, n, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		e = n
		f = q
		g = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	t = 0
	au = m.G1
	if au == 2 {
		goto N
	}
	F = t
	G = t
O:
	aB = m.G1
	if aB == 2 {
		goto P
	}
	H = t
Q:
	aI = m.G1
	if aI == 0 {
		goto R
	}
	v = F
	w = G
S:
	aK = m.G1
	J = 0
	if base.B2i32(aK == J)|base.B2i32(H == J) != 0 {
		goto T
	}
U:
	aM = m.G1
	if aM == 0 {
		goto V
	}
c:
	aW = m.G1
	if aW == 1 {
		e = r
		f = s
		g = 4
		goto a
	}
	goto H
N:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	aA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = aA
	G = az
	goto O
W:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(K))) = w
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = v
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 8
	goto c
P:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	H = aH
	goto Q
R:
	aJ = m.G0
	u = aJ - 16
	m.G0 = u
	m.StepsLeft = b - 1
	I = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = I
	v = I
	w = u
	goto S
T:
	m.StepsLeft = b - 1
	Fn10226(m, v)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto W
	}
	goto U
V:
	m.G0 = w + 16
	goto c
I:
	aY = *(*int32)(unsafe.Add(a, _consts[36]))
	x = aY
	goto J
K:
	m.StepsLeft = b - 1
	Fn5099(m, x, 27762336, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		e = x
		f = s
		g = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6418(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aW, aX, aY, aZ, a0, f, a1, a2, a3, a4, a5, a6, c, L, aj int32
	var ak, N, O, a7, a8, a9, ba, bb, bc, bd, i, be, bf, al, bg, p int32
	var bh, q, bi, am, r, bj, P, g, an, ao, ap, aq, Q, ar, as, at int32
	var R, au, av, bk, j, aw, d, k, bl, ax, s, bm, bn, bo, bp, bq int32
	var S, br, bs, bt, ay, az, aA, bu, bv, bw, bx, by, bz, bA, aB, bB int32
	var bC, aC, bD, t, T, l, bE, aD, aE, bF, bG, bH, aF, aG, bI, bJ int32
	var aH, U, aI, u, V, bK, aJ, bL, bM, aK, bN, v, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, W, bW, bX, bY, aL, bZ, w, b0, aM, n, o, b1 int32
	var b2, b3, b4, x, b5, X, b6, b7, aN, b8, y, z, b9, Y, ca, cb int32
	var cc, cd, ce, A, cf, cg, ch, ci, B, Z, aO, aP, cj, ck, cl, cm int32
	var cn, co, cp, aQ, cq, cr, cs, aa, ab, ct, aR, cu, cv, aS, cw, cx int32
	var cy, cz, cA, cB, cC, C, cD, cE, cF, aT, cG, ac, cH, cI, ad, ae int32
	var cJ, cK, cL, cM, cN, cO, D, cP, cQ, cR, cS, af, ag, ah, ai, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, aU, aV, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, E, da, db, dc, dd, de, F, G, H, I, J, K, df, dg int32
	var dh, di, dj, dk, h, dl, dm, dn int32
	_ = c1
	e = 0
	aW = m.G1
	if aW == 2 {
		goto i
	}
	c = l0
	L = e
	aj = e
	ak = e
	N = e
	O = e
j:
	a7 = m.G1
	if a7 == 2 {
		goto k
	}
	i = e
l:
	be = m.G1
	if be == 0 {
		goto m
	}
	d = aj
	k = ak
n:
	bl = m.G1
	ax = 0
	if base.B2i32(bl == ax)|base.B2i32(i == ax) != 0 {
		goto o
	}
	w = L
p:
	b0 = m.G1
	if b0 == 0 {
		goto q
	}
	n = N
	o = O
r:
	b1 = m.G1
	if b1 == 0 {
		goto s
	}
	x = w
t:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	aN = c
v:
	b8 = m.G1
	if b8 == 0 {
		goto e
	}
	y = aN
	z = x
w:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	ac = y
y:
	cH = m.G1
	if cH == 0 {
		goto z
	}
	ad = ac
	ae = d
A:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
e:
	de = m.G1
	if de == 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
i:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 24
	a0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = a1
	L = a5
	aj = a6
	ak = a2
	N = a3
	O = a4
	goto j
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = K
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 24
	m.StepsLeft = b
	return
k:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	i = bd
	goto l
m:
	bf = m.G0
	al = bf - 16
	m.G0 = al
	if c&3 == 0 {
		g = c
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bg == 0 {
		goto E
	}
	p = c + 1
	if p&3 == 0 {
		g = p
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bh == 0 {
		j = p
		goto c
	}
	q = c + 2
	if q&3 == 0 {
		g = q
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bi == 0 {
		j = q
		goto c
	}
	am = 3
	r = c + am
	if r&am == 0 {
		g = r
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bj == 0 {
		j = r
		goto c
	}
	P = c + 4
	if P&3 != 0 {
		j = P
		goto c
	}
	g = P
b:
	an = g - 5
	ao = g - 4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 4
	aq = an + ap
	Q = ao + ap
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	as = -2139062144
	if (16843008-ar|ar)&as == as {
		an = aq
		ao = Q
		goto F
	}
	at = aq
	R = Q
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 1
	av = at + au
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bk != 0 {
		at = av
		R = R + au
		goto G
	}
	j = av
c:
	aw = j - c
H:
	d = aw
	k = al
	goto n
E:
	aw = 0
	goto H
o:
	s = 0
	bm = m.G1
	if bm == 2 {
		goto I
	}
	ay = s
	az = s
	aA = s
J:
	bu = m.G1
	if bu == 2 {
		goto K
	}
	aB = s
L:
	bB = m.G1
	if bB == 0 {
		goto M
	}
	t = ay
	T = az
	l = aA
N:
	bE = m.G1
	if bE == 0 {
		goto O
	}
	u = t
	V = T
P:
	bK = m.G1
	aJ = 0
	if base.B2i32(bK == aJ)|base.B2i32(aB == aJ) != 0 {
		goto Q
	}
	aK = V
R:
	bN = m.G1
	if bN == 0 {
		goto S
	}
T:
	v = u
d:
	bO = m.G1
	if bO == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bZ = m.G1
	if bZ == 1 {
		F = c
		G = L
		H = d
		I = N
		J = O
		K = 0
		goto a
	}
	w = aL
	goto p
I:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 12
	bq = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	bs = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ay = br
	az = bt
	aA = bs
	goto J
V:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(W))) = u
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = l
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 12
	aL = 0
	goto f
K:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	aB = bA
	goto L
M:
	bC = m.G0
	aC = bC - 16
	m.G0 = aC
	bD = *(*int32)(unsafe.Add(a, _consts[37]))
	t = 28514996
	T = bD
	l = aC
	goto N
O:
	if T != 0 {
		v = t
		goto d
	}
	m.StepsLeft = b - 1
	aD = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	bF = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	bG = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+32)))
	if bF == bH {
		v = t
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, _consts[37]))
	if aF != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	aG = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aG
	bI = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	aH = bJ
X:
	U = aH + 308
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	if aI != 0 {
		v = U
		goto d
	}
	u = U
	V = aI
	goto P
W:
	aH = aF
	goto X
Q:
	m.StepsLeft = b - 1
	bL = Fn6428(m)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto V
	}
	aK = bL
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	goto T
U:
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	m.G0 = l + 16
	aL = bP
	goto f
q:
	aM = *(*int32)(unsafe.Add(a, _consts[38]))
	n = base.B2i32(w == aM)
	o = aM
	goto r
s:
	if n == 0 {
		goto Y
	}
Z:
	b4 = *(*int32)(unsafe.Add(a, _consts[39]))
	x = b4
	goto t
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+8)))
	if 0 <= b3 {
		y = c
		z = w
		goto w
	}
	goto Z
u:
	X = 1
	m.StepsLeft = b - 1
	b6 = Fn12712(m, c, X, d, x)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == X {
		F = c
		G = x
		H = d
		I = n
		J = o
		K = X
		goto a
	}
	aN = b6
	goto v
x:
	Y = 0
	ca = m.G1
	if ca == 2 {
		goto aa
	}
	B = y
	Z = d
	aO = Y
	aP = Y
ab:
	cj = m.G1
	if cj == 2 {
		goto ac
	}
	aQ = Y
ad:
	cq = m.G1
	if cq == 0 {
		goto ae
	}
	aa = aO
	ab = aP
af:
	ct = m.G1
	aR = 0
	if base.B2i32(ct == aR)|base.B2i32(aQ == aR) != 0 {
		goto ag
	}
	aS = B
ah:
	cw = m.G1
	if cw == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cG = m.G1
	if cG == 1 {
		F = y
		G = z
		H = d
		I = n
		J = o
		K = 2
		goto a
	}
	ac = aT
	goto y
aa:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = cf
	Z = cg
	aO = ci
	aP = ch
	goto ab
aj:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aa
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	aT = 0
	goto g
ac:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aQ = cp
	goto ad
ae:
	cr = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	cs = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	aa = cr
	ab = cs
	goto af
ag:
	m.StepsLeft = b - 1
	cu = Fn9554(m, aa, B, Z, ab)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto aj
	}
	aS = cu
	goto ah
ai:
	aT = aS
	goto g
z:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ac
	cI = *(*int32)(unsafe.Add(a, _consts[40]))
	ad = cI
	ae = k + 12
	goto A
B:
	cK = m.G1
	if cK == 2 {
		goto ak
	}
	af = z
	ag = ad
	ah = 1
	ai = ae
al:
	cT = m.G1
	cU = m.G1
	if cU == 2 {
		goto am
	}
	aU = 0
an:
	if base.B2i32(cT == 0)|base.B2i32(aU == 0) != 0 {
		goto ao
	}
ap:
	c3 = m.G1
	if c3 == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dd = m.G1
	if dd == 1 {
		F = ad
		G = z
		H = ae
		I = n
		J = o
		K = 3
		goto a
	}
	goto e
ak:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(D)))
	cQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	af = cP
	ag = cQ
	ah = cR
	ai = cS
	goto al
aq:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(E))) = af
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ai
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	goto h
am:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aU = c0
	goto an
ao:
	aV = 1
	m.StepsLeft = b - 1
	c1 = Fn10948(m, af, ag, ah, ai, aV)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == aV {
		goto aq
	}
	goto ap
C:
	m.G0 = k + 16
	goto D
}
func Fn6474(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aF, aG, aH, aI, aJ, f, aK, aL, aM, aN, aO, J, c, ah, ai int32
	var g, aP, aQ, aR, aS, aT, aU, aV, h, aW, aX, aj, n, d, aY, ak int32
	var al, am, K, aZ, an, o, a0, a1, a2, a3, a4, i, a5, a6, a7, a8 int32
	var a9, e, p, L, ao, N, ba, bb, bc, bd, be, bf, bg, q, bh, bi int32
	var r, s, t, bj, ap, bk, bl, u, bm, aq, bn, bo, bp, O, v, P int32
	var w, bq, br, ar, bs, x, bt, bu, as, bv, Q, R, S, T, bw, bx int32
	var by, bz, bA, bB, j, bC, bD, bE, at, bF, U, bG, y, bH, z, bI int32
	var bJ, bK, au, bL, av, V, bM, A, bN, W, bO, bP, bQ, bR, bS, B int32
	var bT, bU, bV, bW, C, X, aw, ax, bX, bY, bZ, b0, b1, b2, b3, ay int32
	var b4, b5, b6, Y, Z, b7, az, b8, b9, aA, ca, cb, cc, cd, ce, cf int32
	var cg, D, ch, ci, cj, aB, ck, aC, aa, cl, cm, ab, ac, cn, co, cp int32
	var cq, cr, cs, E, ct, cu, cv, cw, ad, ae, af, ag, cx, cy, cz, cA int32
	var cB, cC, cD, cE, aD, aE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, F int32
	var cO, cP, cQ, cR, cS, G, H, I, cT, cU, cV, cW, cX, cY, k, cZ int32
	var c0, c1 int32
	_ = cF
	l = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	J = l0
	c = l1
	ah = l
	ai = l
	g = l
h:
	aP = m.G1
	if aP == 2 {
		goto i
	}
	h = l
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	n = ah
	d = ai
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	K = n
n:
	aZ = m.G1
	an = 0
	if base.B2i32(aZ == an)|base.B2i32(h == an) != 0 {
		goto o
	}
	U = K
p:
	bG = m.G1
	if bG == 0 {
		aa = U
		goto q
	}
	y = U
b:
	bH = m.G1
	if bH != 0 {
		goto r
	}
	z = base.B2i32(c&1 == 0)
s:
	bI = m.G1
	if z|bI != 0 {
		goto t
	}
	V = c >> 1
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	A = V
w:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	aC = A
y:
	aa = aC
q:
	cl = m.G1
	if cl == 0 {
		goto z
	}
	ab = aa
	ac = g
A:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	cS = m.G1
	if cS == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = aK
	c = aO
	ah = aL
	ai = aM
	g = aN
	goto h
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = I
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = H
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 20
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
	h = aV
	goto j
k:
	aX = m.G0
	aj = aX - 16
	m.G0 = aj
	n = base.B2i32(c == 0)
	d = aj
	goto l
m:
	if n != 0 {
		y = n
		goto b
	}
	ak = c & 3
	if ak != 0 {
		y = ak
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = base.B2i32(al&31 != 5)
	if al&31 != 5 {
		y = am
		goto b
	}
	K = am
	goto n
o:
	o = 0
	a0 = m.G1
	if a0 == 2 {
		goto E
	}
	e = c
	p = o
	L = 1
	ao = o
	N = o
F:
	ba = m.G1
	if ba == 2 {
		goto G
	}
	q = o
H:
	bh = m.G1
	if bh == 0 {
		goto I
	}
	s = L
	t = ao
J:
	bj = m.G1
	ap = 0
	if base.B2i32(bj == ap)|base.B2i32(q == ap) != 0 {
		goto K
	}
	u = p
L:
	bm = m.G1
	if bm == 0 {
		goto M
	}
	v = u
	P = s
	w = N
N:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(q == 1) != 0 {
		goto O
	}
	x = P
P:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(q == 2) != 0 {
		goto Q
	}
R:
	as = x
S:
	bv = m.G1
	if bv == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bF = m.G1
	if bF == 1 {
		G = K
		H = g
		I = 0
		goto a
	}
	U = at
	goto p
E:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 20
	a4 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = a5
	p = a9
	L = a6
	ao = a7
	N = a8
	goto F
c:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = T
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = S
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 20
	at = 0
	goto d
G:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	q = bg
	goto H
I:
	bi = m.G0
	r = bi - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	s = r + 12
	t = r
	goto J
K:
	m.StepsLeft = b - 1
	bk = Fn9673(m, e, p, s)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		Q = p
		R = s
		S = N
		T = 0
		goto c
	}
	u = bk
	goto L
M:
	if u == 0 {
		goto U
	}
	aq = e + 16
	bn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bo&32 != 0 {
		goto V
	}
	O = aq
W:
	v = u - O
	P = O
	w = bn
	goto N
U:
	as = 2
	goto S
V:
	bp = *(*int32)(unsafe.Add(a, uint32(aq)))
	O = bp
	goto W
O:
	m.StepsLeft = b - 1
	br = Fn9672(m, e, v, w)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bs = m.G1
	if bs == ar {
		Q = v
		R = P
		S = w
		T = ar
		goto c
	}
	x = br
	goto P
Q:
	m.StepsLeft = b - 1
	Fn9652(m, x, e)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		Q = v
		R = x
		S = w
		T = 2
		goto c
	}
	goto R
T:
	m.G0 = t + 16
	at = as
	goto d
r:
	z = y
	goto s
t:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(h == 1) != 0 {
		goto X
	}
	av = z
Y:
	V = av
	goto u
X:
	m.StepsLeft = b - 1
	bK = Fn7484(m, c)
	a = m.M
	b = m.StepsLeft
	au = 1
	bL = m.G1
	if bL == au {
		G = z
		H = g
		I = au
		goto a
	}
	av = bK
	goto Y
v:
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(V)
	A = d + 11
	goto w
x:
	W = 0
	bO = m.G1
	if bO == 2 {
		goto Z
	}
	C = A
	X = 1
	aw = W
	ax = W
aa:
	bX = m.G1
	if bX == 2 {
		goto ab
	}
	ay = W
ac:
	b4 = m.G1
	if b4 == 0 {
		goto ad
	}
	Y = aw
	Z = ax
ae:
	b7 = m.G1
	az = 0
	if base.B2i32(b7 == az)|base.B2i32(ay == az) != 0 {
		goto af
	}
	aA = C
ag:
	ca = m.G1
	if ca == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ck = m.G1
	if ck == 1 {
		G = A
		H = g
		I = 2
		goto a
	}
	aC = aB
	goto y
Z:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	bU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bT
	X = bU
	aw = bW
	ax = bV
	goto aa
ai:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Y
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	aB = 0
	goto e
ab:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ay = b3
	goto ac
ad:
	b5 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	b6 = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	Y = b5
	Z = b6
	goto ae
af:
	m.StepsLeft = b - 1
	b8 = Fn9554(m, Y, C, X, Z)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto ai
	}
	aA = b8
	goto ag
ah:
	aB = aA
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	cm = *(*int32)(unsafe.Add(a, _consts[40]))
	ab = cm
	ac = d + 12
	goto A
B:
	co = m.G1
	if co == 2 {
		goto aj
	}
	ad = J
	ae = ab
	af = 1
	ag = ac
ak:
	cx = m.G1
	cy = m.G1
	if cy == 2 {
		goto al
	}
	aD = 0
am:
	if base.B2i32(cx == 0)|base.B2i32(aD == 0) != 0 {
		goto an
	}
ao:
	cH = m.G1
	if cH == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cR = m.G1
	if cR == 1 {
		G = ab
		H = ac
		I = 3
		goto a
	}
	goto C
aj:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(E)))
	cu = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ad = ct
	ae = cu
	af = cv
	ag = cw
	goto ak
ap:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ad
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ag
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	goto f
al:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aD = cE
	goto am
an:
	aE = 1
	m.StepsLeft = b - 1
	cF = Fn10948(m, ad, ae, af, ag, aE)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == aE {
		goto ap
	}
	goto ao
D:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
}
func Fn6521(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, K, L, N, O, P, t, Q, R, c, h, S, T, U, V, W int32
	var X, Y, d, Z, j, aa, ab, u, v, w, k, ac, x, ad, ae, e int32
	var af, y, ag, z, ah, A, ai, aj, B, ak, al, i, am, an, ao, l int32
	var ap, n, aq, ar, as, at, au, C, av, aw, D, E, ax, ay, az, aA int32
	var aB, aC, aD, F, aE, aF, o, G, p, q, aG, H, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, I, aP, aQ, aR, aS, aT, aU, r, aV, aW, aX, f int32
	var g, aY, aZ, a0, a1, a2, a3, J, a4, a5, a6 int32
	s = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	c = l0
	h = l1
e:
	S = m.G1
	if S == 2 {
		goto f
	}
	d = s
g:
	Z = m.G1
	if Z != 0 {
		goto h
	}
	j = base.B2i32(c == 0)
i:
	aa = m.G1
	ab = m.G1
	if ab != 0 {
		goto j
	}
	if j != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u&2048 != 0 {
		goto b
	}
	v = base.B2i32(u&16415 != 16389)
k:
	if v != 0 {
		goto l
	}
	w = 1
m:
	k = 0
	ac = m.G1
	if base.B2i32(ac == k)|base.B2i32(d == k) != 0 {
		goto n
	}
	x = k
o:
	if x != 0 {
		goto p
	}
q:
	ae = m.G1
	if ae == 0 {
		goto r
	}
b:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
	B = c
v:
	ak = m.G1
	if ak == 0 {
		goto w
	}
	i = B
x:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
z:
	ao = m.G1
	if ao == 0 {
		goto A
	}
	l = i
B:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
D:
	aT = m.G1
	if aT == 0 {
		goto E
	}
	r = l
F:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	aX = m.G1
	if aX == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 8
	P = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	R = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = Q
	h = R
	goto e
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = g
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(J))) = f
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = h
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 8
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
	d = Y
	goto g
h:
	j = s
	goto i
j:
	v = j
	goto k
l:
	w = aa
	goto m
n:
	x = w
	goto o
p:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		f = c
		g = 0
		goto a
	}
	goto q
r:
	e = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if e == 0 {
		B = e
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if af < 0 {
		l = e
		goto B
	}
	y = e + 12
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if h&-3 != 0 {
		goto J
	}
	z = 65536
K:
	*(*int32)(unsafe.Add(a, uint32(y))) = ag&-65537 | z
	m.StepsLeft = b
	return h
J:
	z = 0
	goto K
s:
	m.StepsLeft = b - 1
	Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	A = 1
	ai = m.G1
	if ai == A {
		f = c
		g = A
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	al = *(*int32)(unsafe.Add(a, _consts[36]))
	i = al
	goto x
y:
	m.StepsLeft = b - 1
	Fn5099(m, i, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		f = i
		g = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	n = 0
	aq = m.G1
	if aq == 2 {
		goto L
	}
	D = n
	E = n
M:
	ax = m.G1
	if ax == 2 {
		goto N
	}
	F = n
O:
	aE = m.G1
	if aE == 0 {
		goto P
	}
	p = D
	q = E
Q:
	aG = m.G1
	H = 0
	if base.B2i32(aG == H)|base.B2i32(F == H) != 0 {
		goto R
	}
S:
	aI = m.G1
	if aI == 0 {
		goto T
	}
c:
	aS = m.G1
	if aS == 1 {
		f = l
		g = 3
		goto a
	}
	goto D
L:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 8
	au = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	aw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = aw
	E = av
	goto M
U:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = p
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 8
	goto c
N:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	F = aD
	goto O
P:
	aF = m.G0
	o = aF - 16
	m.G0 = o
	m.StepsLeft = b - 1
	G = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = G
	p = G
	q = o
	goto Q
R:
	m.StepsLeft = b - 1
	Fn10226(m, p)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto U
	}
	goto S
T:
	m.G0 = q + 16
	goto c
E:
	aU = *(*int32)(unsafe.Add(a, _consts[36]))
	r = aU
	goto F
G:
	m.StepsLeft = b - 1
	Fn5099(m, r, 27762336, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		f = r
		g = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6603(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aw, ax, ay, az, aA, f, aB, aC, aD, aE, aF, e, W, X, x int32
	var y, aG, aH, aI, aJ, aK, aL, aM, s, aN, aO, z, Y, Z, aP, aQ int32
	var A, q, t, aR, aS, aT, aU, aV, g, h, i, aW, aa, ab, aX, aY int32
	var aZ, a0, a1, j, a2, a3, a4, a5, a6, B, C, u, r, ac, a7, a8 int32
	var a9, ba, bb, bc, bd, D, be, bf, ad, c, bg, ae, af, bh, bi, v int32
	var bj, ag, bk, bl, ah, bm, ai, bn, aj, ak, bo, bp, bq, br, bs, bt int32
	var k, bu, bv, bw, al, bx, d, by, am, an, E, bz, bA, bB, bC, bD int32
	var bE, bF, bG, w, bH, bI, bJ, bK, bL, bM, bN, bO, ao, ap, bP, bQ int32
	var aq, bR, bS, bT, bU, bV, bW, ar, bX, bY, bZ, b0, b1, as, at, b2 int32
	var F, b3, l, G, H, I, J, b4, b5, K, b6, au, b7, b8, av, b9 int32
	var L, N, O, P, Q, R, ca, cb, cc, cd, ce, cf, n, cg, ch, ci int32
	var cj, S, ck, o, cl, T, U, V int64
	p = 0
	aw = m.G1
	if aw == 2 {
		goto f
	}
	e = l0
	W = p
	X = p
	S = 0
	x = p
	y = p
g:
	aG = m.G1
	if aG == 2 {
		goto h
	}
	s = p
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	q = W
	t = X
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	g = t
	o = S
	h = x
	i = y
m:
	aW = m.G1
	aa = 0
	if base.B2i32(aW == aa)|base.B2i32(s == aa) != 0 {
		goto n
	}
	d = q
o:
	by = m.G1
	if by == 0 {
		goto p
	}
	E = e
q:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(s == 1) != 0 {
		goto r
	}
	F = E
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	l = F
	G = d
	H = g
	U = o
	I = h
	J = i
b:
	b4 = m.G1
	if b4 == 0 {
		goto u
	}
	K = G
v:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(s == 2) != 0 {
		goto w
	}
	av = l
x:
	b9 = m.G1
	if b9 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 28
	aA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cj = *(*int64)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = aB
	W = aF
	X = aC
	S = cj
	x = aD
	y = aE
	goto g
a:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = R
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = Q
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 28
	m.StepsLeft = b
	return 0
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	s = aM
	goto i
j:
	aO = m.G0
	z = aO - 16
	m.G0 = z
	m.StepsLeft = b - 1
	Y = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	aP = *(*int32)(unsafe.Add(a, uint32(Z+248)))
	if aP == 0 {
		goto z
	}
	A = 2
A:
	m.G0 = z + 16
	q = A
	t = base.B2i32(A == 2)
	goto k
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(Z+244)))
	A = aQ
	goto A
l:
	if t != 0 {
		l = e
		G = q
		H = t
		U = S
		I = x
		J = y
		goto b
	}
	ck = *(*int64)(unsafe.Add(a, uint32(e+16)))
	aS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	g = aV
	o = ck
	h = aS
	i = aT
	goto m
n:
	ab = 0
	aX = m.G1
	if aX == 2 {
		goto B
	}
	B = q
	C = g
	T = o
	u = h
	r = i
	ac = ab
C:
	a7 = m.G1
	if a7 == 2 {
		goto D
	}
	D = ab
E:
	be = m.G1
	if be == 0 {
		goto F
	}
	c = ac
G:
	bg = m.G1
	ae = 0
	if base.B2i32(bg == ae)|base.B2i32(D == ae) != 0 {
		goto H
	}
	v = u
I:
	bj = m.G1
	if bj == 0 {
		goto J
	}
K:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(D == 1) != 0 {
		goto L
	}
	ai = r
M:
	bn = m.G1
	if bn == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bx = m.G1
	if bx == 1 {
		L = e
		N = q
		O = g
		V = o
		P = h
		Q = i
		R = 0
		goto a
	}
	d = al
	goto o
B:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 28
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	cl = *(*int64)(unsafe.Add(a, uint32(j)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	B = a2
	C = a6
	T = cl
	u = a3
	r = a4
	ac = a5
	goto C
d:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ak
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = C
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = c
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 28
	al = 0
	goto c
D:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	D = bd
	goto E
F:
	bf = m.G0
	ad = bf - 32
	m.G0 = ad
	c = ad
	goto G
H:
	af = 0
	m.StepsLeft = b - 1
	bh = Fn6669(m, u, r, af)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		aj = u
		ak = af
		goto d
	}
	v = bh
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	goto K
L:
	m.StepsLeft = b - 1
	bl = Fn5317(m, 4370, c, 4368, v)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bm = m.G1
	if bm == ah {
		aj = v
		ak = ah
		goto d
	}
	ai = bl
	goto M
N:
	m.G0 = c + 32
	al = ai
	goto c
p:
	if d == 10 {
		l = e
		G = d
		H = g
		U = o
		I = h
		J = i
		goto b
	}
	am = 0
	an = base.B2i32(d&1 == am)
	if an != am {
		E = an
		goto q
	}
	if !(d < 0) {
		m.StepsLeft = b
		return int32(uint32(d) >> 1)
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 0 - d>>1
	m.StepsLeft = b
	return -1
r:
	bA = m.G1
	if bA == 2 {
		goto O
	}
	w = d
P:
	bH = m.G1
	bI = m.G1
	if bI == 2 {
		goto Q
	}
	ao = 0
R:
	if base.B2i32(bH == 0)|base.B2i32(ao == 0) != 0 {
		goto S
	}
	aq = w
T:
	bR = m.G1
	if bR == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = 1
	b2 = m.G1
	if b2 == at {
		L = E
		N = d
		O = g
		V = o
		P = h
		Q = i
		R = at
		goto a
	}
	F = as
	goto s
O:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	w = bG
	goto P
V:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ap
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + ar
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = w
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + ar
	as = 0
	goto e
Q:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ao = bO
	goto R
S:
	ap = 0
	m.StepsLeft = b - 1
	bP = Fn7510(m, w, ap)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto V
	}
	aq = bP
	goto T
U:
	as = aq
	goto e
t:
	m.StepsLeft = b
	return F
u:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	K = b5
	goto v
w:
	au = 1
	m.StepsLeft = b - 1
	b7 = Fn10242(m, K, 3339, l, au)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == au {
		L = l
		N = K
		O = H
		V = U
		P = I
		Q = J
		R = 2
		goto a
	}
	av = b7
	goto x
y:
	m.StepsLeft = b
	return av
}
func Fn6713(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, R, S, T, U, V, g, W, X, Y, Z, aa, c, E, F, h int32
	var i, ab, ac, ad, ae, af, ag, ah, n, ai, aj, G, e, d, ak, al int32
	var H, I, w, o, j, am, p, x, y, an, J, ao, ap, K, aq, L int32
	var ar, N, q, r, s, as, at, O, au, P, av, aw, Q, k, t, u int32
	var v, ax, ay, az, z, A, B, C, D, aA, aB, aC, aD, aE, aF, l int32
	var aG, aH, aI int32
	f = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	c = l0
	E = f
	F = f
	h = f
	i = f
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	n = f
f:
	ai = m.G1
	if ai == 0 {
		goto g
	}
	e = E
	d = F
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	w = e
	o = h
	j = i
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	y = w
l:
	an = m.G1
	J = 0
	if base.B2i32(an == J)|base.B2i32(n == J) != 0 {
		goto m
	}
n:
	ap = m.G1
	if ap == 0 {
		goto o
	}
	K = y
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	q = c
	r = K
	s = o
r:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	P = q
t:
	av = m.G1
	if av == 0 {
		goto u
	}
	k = P
	t = r
	u = s
	v = j
a:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
w:
	az = m.G1
	if az == 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = W
	E = aa
	F = X
	h = Y
	i = Z
	goto d
b:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = D
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = C
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 20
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
	G = aj - 16
	m.G0 = G
	e = base.B2i32(c == 0)
	d = G
	goto h
i:
	if e != 0 {
		k = c
		t = e
		u = h
		v = i
		goto a
	}
	if c&3 != 0 {
		k = c
		t = e
		u = h
		v = i
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al&31 != 12 {
		k = c
		t = e
		u = h
		v = i
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	w = I
	o = I
	j = H
	goto j
k:
	p = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 27762560 {
		K = p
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
	Fn5139(m, o, 27762560)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		z = c
		A = y
		B = o
		C = j
		D = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	L = c + 20
	if j&1 == 0 {
		goto z
	}
	N = L
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	q = N
	r = d + 12
	s = d + 8
	goto r
z:
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	N = ar
	goto A
s:
	m.StepsLeft = b - 1
	at = Fn6674(m, q, r, s)
	a = m.M
	b = m.StepsLeft
	O = 1
	au = m.G1
	if au == O {
		z = q
		A = r
		B = s
		C = j
		D = O
		goto b
	}
	P = at
	goto t
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	if aw != 0 {
		goto B
	}
	Q = 6
C:
	m.StepsLeft = b
	return Q
B:
	Q = 0
	goto C
v:
	m.StepsLeft = b - 1
	Fn5140(m, k, 25219230)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		z = k
		A = t
		B = u
		C = v
		D = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6719(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aT, aU, aV, aW, aX, s, aY, aZ, a0, a1, c, k, ar, l, a2 int32
	var a3, a4, a5, a6, a7, a8, t, a9, e, ba, bb, as, at, O, f, n int32
	var bc, u, P, Q, bd, au, be, bf, av, bg, aw, bh, R, bi, g, ax int32
	var bj, ay, bk, S, bl, v, bm, bn, bo, bp, bq, w, br, bs, bt, bu int32
	var x, T, az, U, bv, bw, bx, by, bz, bA, bB, y, bC, bD, z, bE int32
	var aA, V, h, i, j, bF, d, bG, aB, aC, A, o, B, W, bH, C int32
	var X, Y, bI, aD, bJ, bK, Z, bL, aE, bM, D, bN, aa, aF, aG, ab int32
	var aH, aI, aJ, bO, aK, ac, ad, ae, bP, bQ, E, bR, aL, bS, bT, p int32
	var F, G, H, bU, bV, bW, af, ag, ah, ai, aj, bX, bY, bZ, b0, b1 int32
	var b2, I, b3, b4, b5, aM, aN, b6, ak, b7, aO, aP, aQ, aR, aS, al int32
	var b8, q, J, K, L, b9, ca, cb, am, an, ao, ap, aq, cc, cd, ce int32
	var cf, cg, ch, N, ci, cj, ck int32
	r = 0
	aT = m.G1
	if aT == 2 {
		goto f
	}
	c = l0
	k = r
	ar = r
	l = r
g:
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	t = r
i:
	a9 = m.G1
	if a9 != 0 {
		goto j
	}
	e = base.B2i32(c == 0)
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	O = k
	f = e
	n = l
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	Q = O
o:
	bd = m.G1
	au = 0
	if base.B2i32(bd == au)|base.B2i32(t == au) != 0 {
		goto p
	}
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	av = Q
s:
	bg = m.G1
	if bg != 0 {
		goto t
	}
	aw = c + 20
	if n&1 == 0 {
		goto u
	}
	R = aw
v:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(R+9))))
	g = R
	ax = base.B2i32(bi&2 == 0)
w:
	bj = m.G1
	if ax|bj == 0 {
		goto x
	}
	S = av
y:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(t == 1) != 0 {
		goto z
	}
	ak = g
A:
	b7 = m.G1
	if b7 != 0 {
		goto B
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	if aO != 0 {
		goto C
	}
	aP = 0
D:
	aQ = aO
	aR = aP
E:
	aS = aQ
	al = aR
F:
	b8 = m.G1
	if b8 == 0 {
		goto G
	}
	q = aS
	J = al
	K = f
	L = n
a:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(t == 2) != 0 {
		goto H
	}
I:
	cb = m.G1
	if cb == 0 {
		goto J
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
	s = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aY
	k = a1
	ar = aZ
	l = a0
	goto g
b:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aq
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(N))) = am
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ap
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 16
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
	t = a8
	goto i
j:
	e = ar
	goto k
l:
	if e != 0 {
		q = c
		J = k
		K = e
		L = l
		goto a
	}
	if c&3 != 0 {
		q = c
		J = k
		K = e
		L = l
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb&31 != 12 {
		q = c
		J = k
		K = e
		L = l
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+16)))
	at = as & -2
	O = at
	f = at
	n = as
	goto m
n:
	u = O
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 27762560 {
		av = u
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if P != 0 {
		u = P
		goto K
	}
	Q = P
	goto o
p:
	m.StepsLeft = b - 1
	Fn5139(m, f, 27762560)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		am = c
		an = Q
		ao = f
		ap = n
		aq = 0
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	g = c
	ax = f
	goto w
u:
	bh = *(*int32)(unsafe.Add(a, uint32(aw)))
	R = bh
	goto v
x:
	ay = 0
	bk = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bk == 2 {
		aS = g
		al = ay
		goto F
	}
	S = ay
	goto y
z:
	v = 0
	bm = m.G1
	if bm == 2 {
		goto L
	}
	x = g
	T = v
	az = v
	U = v
M:
	bv = m.G1
	if bv == 2 {
		goto N
	}
	y = v
O:
	bC = m.G1
	if bC == 0 {
		goto P
	}
	z = az
Q:
	bE = m.G1
	if z != 0 {
		goto R
	}
	aA = 1
S:
	if aA != 0 {
		goto T
	}
	ab = x
	aH = T
	aI = z
	aJ = U
U:
	bO = m.G1
	if bO == 0 {
		goto V
	}
	aK = ab
	ac = aH
	ad = aI
	ae = aJ
W:
	bP = m.G1
	if bP == 0 {
		goto X
	}
	E = aK
Y:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(y == 1) != 0 {
		goto Z
	}
aa:
	bT = m.G1
	if bT == 0 {
		goto ab
	}
	p = E
	F = ac
	G = ad
	H = ae
c:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(y == 2) != 0 {
		goto ac
	}
ad:
	bW = m.G1
	if bW == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = 1
	b6 = m.G1
	if b6 == aN {
		am = g
		an = S
		ao = f
		ap = n
		aq = aN
		goto b
	}
	ak = aM
	goto A
L:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = br
	T = bu
	az = bs
	U = bt
	goto M
d:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aj
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(I))) = af
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ag
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	aM = 0
	goto e
N:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	y = bB
	goto O
P:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(x+9))))
	z = base.B2i32(bD&2 == 0)
	goto Q
R:
	aA = bE
	goto S
T:
	V = x
	h = T
	i = z
	j = U
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = m.G1
	if bF == 0 {
		goto ag
	}
	A = V
	o = h
	B = i
	W = j
ah:
	bH = m.G1
	if bH == 0 {
		goto ai
	}
	Y = W
aj:
	bI = m.G1
	aD = 0
	if base.B2i32(bI == aD)|base.B2i32(y == aD) != 0 {
		goto ak
	}
al:
	bK = m.G1
	if bK == 0 {
		goto am
	}
	Z = Y
an:
	bL = m.G1
	if bL == 0 {
		goto ao
	}
	aF = A
	aG = B
ap:
	ab = aF
	aH = o
	aI = aG
	aJ = Z
	goto U
ag:
	d = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if d == 2 {
		aK = d
		ac = h
		ad = i
		ae = j
		goto W
	}
	if d == 0 {
		p = d
		F = h
		G = i
		H = j
		goto c
	}
	if d&3 != 0 {
		p = d
		F = h
		G = i
		H = j
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if bG&31 != 12 {
		p = d
		F = h
		G = i
		H = j
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aC = aB & -2
	A = d
	o = aB
	B = aC
	W = aC
	goto ah
ai:
	C = W
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 27762560 {
		Z = C
		goto an
	}
	X = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if X != 0 {
		C = X
		goto aq
	}
	Y = X
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5139(m, B, 27762560)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		af = A
		ag = o
		ah = B
		ai = Y
		aj = 0
		goto d
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aE = A + 20
	if o&1 == 0 {
		goto ar
	}
	D = aE
as:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(D+9))))
	aa = bN & 2
	if aa != 0 {
		V = D
		h = o
		i = aa
		j = Z
		goto af
	}
	aF = D
	aG = aa
	goto ap
ar:
	bM = *(*int32)(unsafe.Add(a, uint32(aE)))
	D = bM
	goto as
V:
	aM = ab
	goto e
X:
	bQ = *(*int32)(unsafe.Add(a, _consts[41]))
	E = bQ
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5099(m, E, 25377368, 0)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bS = m.G1
	if bS == aL {
		af = E
		ag = ac
		ah = ad
		ai = ae
		aj = aL
		goto d
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn5140(m, p, 25219230)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		af = p
		ag = F
		ah = G
		ai = H
		aj = 2
		goto d
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aQ = ak
	aR = S
	goto E
C:
	aP = 6
	goto D
G:
	m.StepsLeft = b
	return al
H:
	m.StepsLeft = b - 1
	Fn5140(m, q, 25219230)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		am = q
		an = J
		ao = K
		ap = L
		aq = 2
		goto b
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, W, X, Y, Z, aa, e, ab, ac, ad, ae, af, ag, c, k, l int32
	var H, I, w, ah, ai, aj, ak, al, am, an, i, ao, ap, J, d, n int32
	var aq, f, g, ar, K, as, at, au, o, av, aw, p, ax, ay, L, az int32
	var x, aA, N, aB, aC, O, y, aD, q, aE, aF, aG, z, aH, A, P int32
	var Q, aI, R, aJ, aK, aL, aM, aN, B, aO, aP, aQ, r, C, D, aR int32
	var aS, aT, aU, aV, aW, aX, E, aY, S, aZ, a0, F, a1, T, a2, a3 int32
	var U, V, a4, a5, a6, a7, a8, a9, G, ba, bb, bc, bd, be, s, t int32
	var u, v, bf, bg, bh, bi, bj, bk, h, bl, bm, bn int32
	_ = as
	j = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	c = l0
	k = l1
	l = l2
	H = j
	I = j
	w = j
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	i = j
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	d = H
	n = I
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	f = n
	g = w
j:
	ar = m.G1
	K = 0
	if base.B2i32(ar == K)|base.B2i32(i == K) != 0 {
		goto k
	}
l:
	au = m.G1
	if au != 0 {
		goto m
	}
	o = base.B2i32(c != 3)
n:
	av = m.G1
	if av == 0 {
		goto o
	}
	p = o
p:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	x = p
r:
	aA = m.G1
	if aA == 0 {
		y = x
		goto s
	}
	N = x
t:
	aB = m.G1
	if aB == 0 {
		goto u
	}
	O = N
v:
	y = O
s:
	aD = m.G1
	if aD == 0 {
		goto w
	}
	q = y
x:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
	z = q
z:
	aH = m.G1
	if aH == 0 {
		goto A
	}
	A = z
	P = f
	Q = g
B:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	be = m.G1
	if be == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ab
	k = ag
	l = ac
	H = ad
	I = ae
	w = af
	goto d
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = v
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = u
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 24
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
	i = an
	goto f
g:
	ap = m.G0
	J = ap - 16
	m.G0 = J
	d = J
	n = base.B2i32(4 <= uint32(c))
	goto h
i:
	if n != 0 {
		A = c
		P = n
		Q = w
		goto B
	}
	f = d + 4
	g = d + 8
	goto j
k:
	m.StepsLeft = b - 1
	as = Fn6754(m, l, c, k, f, g)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		s = c
		t = f
		u = g
		v = 0
		goto a
	}
	goto l
m:
	o = c
	goto n
o:
	if o != 0 {
		N = o
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k+8)))
	p = aw
	goto p
q:
	m.StepsLeft = b - 1
	ay = Fn4629(m, p)
	a = m.M
	b = m.StepsLeft
	L = 1
	az = m.G1
	if az == L {
		s = p
		t = f
		u = g
		v = L
		goto a
	}
	x = ay
	goto r
u:
	aC = *(*int32)(unsafe.Add(a, _consts[42]))
	O = aC
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	q = d + 4
	goto x
y:
	m.StepsLeft = b - 1
	aF = Fn6682(m, l, 3426, q)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		s = q
		t = f
		u = g
		v = 2
		goto a
	}
	z = aF
	goto z
A:
	m.G0 = d + 16
	m.StepsLeft = b
	return z
C:
	R = 0
	aJ = m.G1
	if aJ == 2 {
		goto F
	}
	r = A
	C = R
	D = 3
G:
	aR = m.G1
	if aR == 2 {
		goto H
	}
	E = R
I:
	aY = m.G1
	S = 0
	if base.B2i32(aY == S)|base.B2i32(E == S) != 0 {
		goto J
	}
	F = r
K:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(E == 1) != 0 {
		goto L
	}
M:
	a3 = m.G1
	if a3 == 0 {
		goto N
	}
O:
	bd = m.G1
	if bd == 1 {
		s = A
		t = P
		u = Q
		v = 3
		goto a
	}
	goto D
F:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	aP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	r = aO
	C = aP
	D = aQ
	goto G
b:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = V
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(G))) = U
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	goto O
H:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	E = aX
	goto I
J:
	m.StepsLeft = b - 1
	aZ = Fn10881(m, r, C, D)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		U = r
		V = 0
		goto b
	}
	F = aZ
	goto K
L:
	m.StepsLeft = b - 1
	Fn5273(m, F)
	a = m.M
	b = m.StepsLeft
	T = 1
	a2 = m.G1
	if a2 == T {
		U = F
		V = T
		goto b
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ah, ai, aj, ak, al, e, am, an, ao, ap, aq, s, j, D, E int32
	var F, ar, as, at, au, av, aw, ax, t, ay, az, G, u, H, i, f int32
	var k, I, aA, aB, l, aC, J, aD, aE, v, aF, aG, n, aH, aI, aJ int32
	var aK, aL, o, aM, aN, aO, K, L, N, aP, aQ, aR, aS, aT, aU, aV int32
	var w, aW, aX, x, O, aY, p, q, y, aZ, P, a0, a1, c, a2, z int32
	var a3, a4, a5, Q, a6, a7, R, S, T, a8, a9, ba, bb, bc, bd, r int32
	var be, bf, bg, U, V, bh, W, bi, X, Y, bj, bk, bl, bm, bn, bo int32
	var g, bp, bq, br int32
	var bs, A, B, bt, C, Z float64
	var d, aa, ab, ac, ad, ae, af, ag int64
	h = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	s = l0
	j = l2
	D = h
	E = h
	F = h
	A = float64(0)
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	t = h
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	i = D
	f = E
	k = F
	I = h
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	l = s
l:
	aC = m.G1
	J = 0
	if base.B2i32(aC == J)|base.B2i32(t == J) != 0 {
		goto m
	}
n:
	aE = m.G1
	if aE == 0 {
		goto o
	}
	v = l
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	B = A
r:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(t == 1) != 0 {
		goto s
	}
	W = i
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 28
	al = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bs = *(*float64)(unsafe.Add(a, uint32(e)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = am
	j = aq
	D = an
	E = ao
	F = ap
	A = bs
	goto f
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = Y
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(g)+20)) = Z
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 28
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
	t = ax
	goto h
i:
	az = m.G0
	G = az - 16
	m.G0 = G
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	H = u + 8
	i = u
	f = G
	k = H
	I = base.B2i32(uint32(H) < uint32(u))
	goto j
k:
	if base.B2i32(I == 0)&base.B2i32(uint32(k) <= uint32(l1)) != 0 {
		v = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	l = aB
	goto l
m:
	m.StepsLeft = b - 1
	Fn5099(m, l, 25359034, f)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		X = l
		Z = A
		Y = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	d = *(*int64)(unsafe.Add(a, uint32(v+i)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	aa = 40
	ab = 65280
	ac = 56
	ad = 8
	ae = 4278190080
	af = 24
	ag = 16711680
	B = base.F64_reinterpret_i64(int64(uint64(d)>>(uint(aa)%64))&ab | int64(uint64(d)>>(uint(ac)%64)) | (int64(uint64(d)>>(uint(ad)%64))&ae | int64(uint64(d)>>(uint(af)%64))&ag) | (d&ag<<(uint(af)%64) | d&ae<<(uint(ad)%64) | (d&ab<<(uint(aa)%64) | d<<(uint(ac)%64))))
	goto r
s:
	n = 0
	aH = m.G1
	if aH == 2 {
		goto v
	}
	C = B
	K = n
	L = n
	N = n
w:
	aP = m.G1
	if aP == 2 {
		goto x
	}
	w = n
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	p = K
	q = L
	y = N
A:
	aZ = m.G1
	P = 0
	if base.B2i32(aZ == P)|base.B2i32(w == P) != 0 {
		goto B
	}
	c = p
C:
	a2 = m.G1
	if a2 == 0 {
		goto D
	}
	z = q
E:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
G:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(w == 1) != 0 {
		goto H
	}
a:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = 1
	bh = m.G1
	if bh == V {
		X = v
		Z = B
		Y = V
		goto b
	}
	W = U
	goto t
v:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 20
	aL = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aL)))
	bt = *(*float64)(unsafe.Add(a, uint32(o)))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	C = bt
	K = aO
	L = aM
	N = aN
	goto w
d:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = T
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*float64)(unsafe.Add(a, uint32(r))) = C
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = y
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 20
	U = 0
	goto c
x:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	w = aV
	goto y
z:
	aX = m.G0
	x = aX - 16
	m.G0 = x
	m.StepsLeft = b - 1
	O = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = O
	aY = *(*int32)(unsafe.Add(a, _consts[29]))
	p = O
	q = aY
	y = x
	goto A
B:
	m.StepsLeft = b - 1
	a0 = Fn5664(m, p, q, 4, 20)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		R = p
		S = q
		T = 0
		goto d
	}
	c = a0
	goto C
D:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = C
	z = base.B2i32(c == 0)
	goto E
F:
	if z != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if a4&8 != 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn10641(m, c)
	a = m.M
	b = m.StepsLeft
	Q = 1
	a6 = m.G1
	if a6 == Q {
		R = c
		S = z
		T = Q
		goto d
	}
	goto a
I:
	m.G0 = y + 16
	U = c
	goto c
u:
	m.G0 = f + 16
	m.StepsLeft = b
	return W
}
func Fn6927(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ae, af, ag, ah, ai, h, aj, ak, al, am, an, c, E, F, G int32
	var H, ao, ap, aq, ar, as, at, au, i, av, I, J, aw, K, ax, ay int32
	var az, L, l, v, w, x, aA, N, O, aB, aC, aD, aE, aF, n, aG int32
	var aH, aI, aJ, o, e, f, P, aK, aL, aM, aN, aO, aP, aQ, Q, aR int32
	var R, S, aS, aT, aU, aV, T, y, z, p, U, A, B, aW, V, aX int32
	var aY, W, aZ, a0, a1, a2, a3, a4, a5, q, a6, a7, a8, X, a9, d int32
	var ba, Y, C, bb, bc, Z, bd, aa, be, bf, j, bg, ab, bh, bi, bj int32
	var D, bk, r, bl, ac, bm, bn, ad, bo, s, t, u, bp, bq, br, bs int32
	var bt, bu, k, bv, bw, bx int32
	g = 0
	ae = m.G1
	if ae == 2 {
		goto e
	}
	c = l0
	E = g
	F = g
	G = g
	H = g
f:
	ao = m.G1
	if ao == 2 {
		goto g
	}
	i = g
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	l = E
	v = F
	w = G
	x = H
j:
	aA = m.G1
	N = 0
	if base.B2i32(aA == N)|base.B2i32(i == N) != 0 {
		goto k
	}
	d = l
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
	C = c
n:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	aa = C
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	j = aa
r:
	bg = m.G1
	if j != 0 {
		goto s
	}
	ab = 1
t:
	if ab != 0 {
		goto u
	}
	r = j
v:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(i == 3) != 0 {
		goto w
	}
	ad = r
x:
	bo = m.G1
	if bo == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	c = aj
	E = an
	F = ak
	G = al
	H = am
	goto f
a:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = u
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = x
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 20
	m.StepsLeft = b
	return 0
g:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	i = au
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = I + 16
	aw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	K = c + 12
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if ay&32 != 0 {
		goto z
	}
	L = J
A:
	l = L
	v = aw
	w = K
	x = ax
	goto j
z:
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	L = az
	goto A
k:
	O = 0
	aB = m.G1
	if aB == 2 {
		goto B
	}
	o = x
	e = v
	f = l
	P = O
C:
	aK = m.G1
	if aK == 2 {
		goto D
	}
	Q = O
E:
	aR = m.G1
	if aR == 0 {
		goto F
	}
	A = e
	B = P
G:
	aW = m.G1
	V = 0
	if base.B2i32(aW == V)|base.B2i32(Q == V) != 0 {
		goto H
	}
	W = o
I:
	aZ = m.G1
	if aZ == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a9 = m.G1
	if a9 == 1 {
		s = c
		t = l
		u = 0
		goto a
	}
	d = X
	goto l
B:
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
	o = aG
	e = aJ
	f = aH
	P = aI
	goto C
K:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = B
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	X = 0
	goto c
D:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	Q = aQ
	goto E
F:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[43]))
	if f == R {
		y = S
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aS != 45 {
		goto L
	}
	aU = *(*int32)(unsafe.Add(a, _consts[44]))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if aV != 0 {
		goto M
	}
	T = S
N:
	y = T
d:
	z = e & 503316480
	if z != 335544320 {
		goto O
	}
	p = 3
b:
	U = int32(uint32(e) >> 4)
	A = p | (int32(uint32(e)>>5)&128 | (U&2048 | e<<6&64) | U&1024)
	B = y
	goto G
L:
	aT = *(*int32)(unsafe.Add(a, _consts[44]))
	y = aT
	goto d
M:
	T = aU
	goto N
O:
	if z == 268435456 {
		p = 2
		goto b
	}
	if z != 67108864 {
		p = R
		goto b
	}
	p = 1
	goto b
H:
	m.StepsLeft = b - 1
	aX = Fn6348(m, o, A, B, f)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto K
	}
	W = aX
	goto I
J:
	X = W
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(w))) = -1
	Y = c + 4
	*(*int32)(unsafe.Add(a, uint32(Y))) = d
	C = Y
	goto n
o:
	m.StepsLeft = b - 1
	bc = Fn6345(m, d, 3, 2)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bd = m.G1
	if bd == Z {
		s = C
		t = d
		u = Z
		goto a
	}
	aa = bc
	goto p
q:
	bf = *(*int32)(unsafe.Add(a, _consts[45]))
	j = bf
	goto r
s:
	ab = bg
	goto t
u:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(i == 2) != 0 {
		goto P
	}
	D = j
Q:
	bk = m.G1
	if bk == 0 {
		goto R
	}
S:
	r = D
	goto v
P:
	m.StepsLeft = b - 1
	bi = Fn10027(m, 25294659, 4)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		s = j
		t = d
		u = 2
		goto a
	}
	D = bi
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[45])) = D
	goto S
w:
	ac = 0
	m.StepsLeft = b - 1
	bm = Fn10915(m, d, r, ac, ac)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		s = r
		t = d
		u = 3
		goto a
	}
	ad = bm
	goto x
y:
	m.StepsLeft = b
	return ad
}
func Fn6973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ap, aq, ar, as, at, f, au, av, aw, ax, ay, az, aA, j, v int32
	var w, x, S, T, y, aB, aC, aD, aE, aF, aG, aH, U, aI, V, p int32
	var g, W, aJ, z, k, aK, X, q, aL, Y, Z, A, B, C, aM, aN int32
	var D, E, F, G, aO, aa, h, aP, aQ, aR, aS, aT, c, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, l, r, H, n, ab, ac, ad, ae, af, a3 int32
	var a4, a5, a6, a7, a8, a9, s, ba, bb, I, ag, bc, J, bd, ah, K int32
	var L, t, N, O, be, ai, aj, bf, bg, e, bh, bi, u, bj, bk, ak int32
	var bl, bm, bn, bo, bp, bq, br, P, Q, R, bs, bt, bu, bv, bw, bx int32
	var d, by, bz, bA, bB, bC, bD, al, am, an, ao, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, i, bM, bN, bO int32
	o = 0
	ap = m.G1
	if ap == 2 {
		goto g
	}
	j = l0
	v = l1
	w = l2
	x = l3
	S = o
	T = o
	y = o
h:
	aB = m.G1
	if aB == 2 {
		goto i
	}
	U = o
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	D = v
	E = S
	F = T
	G = y
l:
	aO = m.G1
	aa = 0
	if base.B2i32(aO == aa)|base.B2i32(U == aa) != 0 {
		goto m
	}
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	al = G
p:
	am = E
	an = F
	ao = al
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 28
	at = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+20))
	az = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = au
	v = aA
	w = av
	x = aw
	S = ax
	T = ay
	y = az
	goto h
s:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = G
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 28
	m.StepsLeft = b
	return 0
i:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	U = aH
	goto j
k:
	if j == 0 {
		goto t
	}
	V = j
	p = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if W == 0 {
		q = -1
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+24)))
	z = aJ
	k = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if aK == v {
		goto w
	}
	X = k + 1
	if W != X {
		z = z + 4
		k = X
		goto v
	}
	q = -1
d:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g+86))))
	if aL&32 == 0 {
		goto x
	}
	Y = p + 1
	Z = *(*int32)(unsafe.Add(a, uint32(g+104)))
	if Z != 0 {
		V = Z
		p = Y
		goto u
	}
	A = q
	B = Y
	C = g
e:
	aM = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM - -64)))
	D = aN
	E = A
	F = B
	G = C
	goto l
t:
	A = -1
	B = 0
	C = y
	goto e
w:
	if 0 <= k {
		am = k
		an = p
		ao = g
		goto q
	}
	q = k
	goto d
x:
	A = q
	B = p + 1
	C = g
	goto e
m:
	h = 0
	aP = m.G1
	if aP == 2 {
		goto y
	}
	l = j
	r = D
	H = 25340889
	n = h
	ab = h
	ac = h
	ad = h
	ae = h
	af = h
z:
	a3 = m.G1
	if a3 == 2 {
		goto A
	}
	s = h
B:
	ba = m.G1
	if ba == 0 {
		goto C
	}
	K = ab
	L = ac
	t = ad
	N = ae
	O = af
D:
	be = m.G1
	ai = 0
	if base.B2i32(be == ai)|base.B2i32(s == ai) != 0 {
		goto E
	}
	e = n
F:
	bh = m.G1
	if bh == 0 {
		goto G
	}
	u = r
H:
	bj = m.G1
	if bj == 0 {
		goto I
	}
J:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(s == 1) != 0 {
		goto K
	}
a:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(s == 2) != 0 {
		goto L
	}
M:
	bo = m.G1
	if bo == 0 {
		goto b
	}
N:
	bp = m.G1
	if bp == 0 {
		goto O
	}
b:
	br = m.G1
	if br == 0 {
		goto P
	}
f:
	bB = m.G1
	if bB == 1 {
		goto s
	}
	goto n
y:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 36
	aT = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = aU
	r = a2
	H = aV
	n = aW
	ab = aX
	ac = aY
	ad = aZ
	ae = a0
	af = a1
	goto z
c:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = R
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = O
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 36
	goto f
A:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	s = a9
	goto B
C:
	bb = m.G0
	I = bb - 16
	m.G0 = I
	ag = l + 8
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	J = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.StepsLeft = b - 1
	bd = Fn7186(m, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
	if J != 6 {
		goto Q
	}
	ah = 0
R:
	K = J
	L = I
	t = ag
	N = ah
	O = bd
	goto D
Q:
	ah = J
	goto R
E:
	aj = 0
	m.StepsLeft = b - 1
	bf = Fn5098(m, N, O, r, -1, aj, H, n)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		P = r
		Q = n
		R = aj
		goto c
	}
	e = bf
	goto F
G:
	switch K {
	case 0:
		goto N
	default:
		goto b
	case 2:
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = e
	u = base.B2i32(e == 0)
	goto H
I:
	if u != 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn5669(m, l, e)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bl = m.G1
	if bl == ak {
		P = u
		Q = e
		R = ak
		goto c
	}
	goto a
L:
	m.StepsLeft = b - 1
	Fn5331(m, e)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		P = u
		Q = e
		R = 2
		goto c
	}
	goto M
O:
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 6
	goto b
P:
	m.G0 = L + 16
	goto f
o:
	bD = *(*int32)(unsafe.Add(a, 4))
	al = bD
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	bF = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bF
	m.StepsLeft = b
	return am
}
func Fn7154(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, L, N, O, P, Q, g, R, S, T, U, h, n, v, w, V int32
	var W, X, Y, Z, aa, ab, o, ac, x, ad, e, p, ae, y, af, z int32
	var ag, ah, b, ai, d, A, B, C, D, aj, E, ak, F, al, am, an int32
	var ao, ap, aq, i, ar, as, at, au, q, r, s, t, av, aw, ax, ay int32
	var az, aA, aB, aC, G, u, aD, aE, aF, aG, aH, aI, aJ, aK, j, aL int32
	var aM, aN, H, aO, aP, I, J, aQ, aR, aS, aT, aU, aV, k, aW, aX int32
	var aY int32
	var f, aZ, a0, a1, a2, K int64
	l = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	h = l0
	n = l1
	v = l
	w = l
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	o = l
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	e = v
	p = w
g:
	ae = m.G1
	if e != 0 {
		goto h
	}
	y = 1
i:
	if y != 0 {
		goto j
	}
	F = e
k:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(o == 1) != 0 {
		goto l
	}
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = R
	n = U
	v = S
	w = T
	goto c
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = J
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
	m.StepsLeft = c
	return 0
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	o = ab
	goto e
f:
	x = h + 16
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	e = base.B2i32(ad&1 == 0)
	p = x
	goto g
h:
	y = ae
	goto i
j:
	af = m.G1
	z = 0
	if base.B2i32(af == z)|base.B2i32(o == z) != 0 {
		goto o
	}
	b = e
p:
	ai = m.G1
	if ai == 0 {
		goto q
	}
	F = b
	goto k
o:
	m.StepsLeft = c - 1
	ag = Fn5838(m, 40)
	a = m.M
	c = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		I = e
		J = 0
		goto a
	}
	b = ag
	goto p
q:
	f = *(*int64)(unsafe.Add(a, uint32(p)))
	d = base.I32_wrap_i64(f)
	if d&1 == 0 {
		goto r
	}
	a2 = int64(uint64(f) >> 56)
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(a2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(d) >> 24)
	A = 255
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.I32_wrap_i64(int64(uint64(f)>>32)) & A
	B = base.I32_wrap_i64(int64(uint64(f)>>40)) & A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(d)>>8) & 65535
	if f&16384 == 0 {
		goto s
	}
	C = B - 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
u:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	D = 16
	*(*int64)(unsafe.Add(a, uint32(h+D))) = base.I64_extend_i32_u(b)
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if n != 0 {
		goto v
	}
	E = D
w:
	ak = aj | E
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ak)
	m.StepsLeft = c
	return b + 24
r:
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	goto u
s:
	C = 0
	goto t
v:
	E = 32
	goto w
l:
	am = m.G1
	if am == 2 {
		goto x
	}
	q = 25299430
	r = 1037
	s = 25281889
	t = 25349776
y:
	av = m.G1
	aw = m.G1
	if aw == 2 {
		goto z
	}
	G = 0
A:
	if base.B2i32(av == 0)|base.B2i32(G == 0) != 0 {
		goto B
	}
C:
	aE = m.G1
	if aE == 0 {
		goto D
	}
E:
	H = 1
	aO = m.G1
	if aO == H {
		I = F
		J = H
		goto a
	}
	goto m
x:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	au = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = ar
	r = as
	s = at
	t = au
	goto y
F:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = u
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 16
	goto E
z:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	G = aC
	goto A
B:
	u = 0
	m.StepsLeft = c - 1
	Fn5136(m, q, r, s, t, u, u)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto F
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
}
func Fn7314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, bs, bt, bu, bv, bw, r, bx, by, bz, bA, bB, ae, E, i, aJ int32
	var F, bC, bD, bE, bF, bG, bH, bI, f, bJ, bK, af, j, bL, aK, ag int32
	var bM, bN, bO, bP, bQ, ah, bR, bS, bT, c, aL, aM, bU, bV, bW, bX int32
	var bY, bZ, b0, s, b1, b2, aN, ai, t, b3, b4, aO, aP, aQ, G, b5 int32
	var aR, b6, b7, aj, b8, k, aS, b9, aT, ca, g, u, cb, cc, aU, cd int32
	var H, ce, ak, I, cf, cg, ch, aV, al, aW, ci, am, aX, cj, ck, an int32
	var cl, cm, cn, J, K, L, co, cp, cq, cr, cs, ct, ao, cu, cv, cw int32
	var aY, cx, h, cy, ap, cz, cA, cB, cC, cD, aq, cE, cF, cG, d, aZ int32
	var a0, cH, cI, cJ, cK, cL, cM, cN, v, cO, cP, a1, N, l, cQ, cR int32
	var cS, w, cT, a2, cU, a3, cV, cW, ar, cX, x, cY, a4, cZ, a5, c0 int32
	var as, c1, O, c2, c3, c4, a6, c5, c6, a7, P, a8, c7, c8, c9, a9 int32
	var da, Q, R, S, db, dc, dd, de, df, dg, at, dh, di, dj, ba, bb int32
	var dk, au, dl, bc, dm, av, T, aw, dn, do, ax, dp, dq, y, dr, bd int32
	var ay, be, bf, z, ds, bg, bh, dt, du, U, dv, e, A, B, dw, bi int32
	var dx, az, dy, dz, dA, dB, dC, aA, dD, dE, dF, C, V, bj, dG, dH int32
	var dI, dJ, dK, dL, dM, W, dN, dO, aB, X, dP, bk, dQ, dR, Y, dS int32
	var dT, Z, dU, dV, bl, dW, aC, dX, bm, dY, dZ, aD, aE, aF, aG, d0 int32
	var d1, d2, d3, d4, d5, aH, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef int32
	var eg, eh, ei, aa, ej, ek, el, em, en, eo, ep, eq, bn, bo, er, es int32
	var bp, et, eu, ev, ew, ex, ey, bq, ez, eA, eB, eC, eD, br, eE, ab int32
	var eF, eG, ac, eH, eI, eJ, aI, eK, eL, eM, n, o, p, q, eN, eO int32
	var eP, eQ, eR, eS, D, eT, eU, eV int32
	var eW, eX int64
	ad = 0
	bs = m.G1
	if bs == 2 {
		goto l
	}
	ae = l0
	E = l1
	i = l2
	aJ = ad
	F = ad
m:
	bC = m.G1
	if bC == 2 {
		goto n
	}
	f = ad
o:
	bJ = m.G1
	if bJ == 0 {
		goto p
	}
	j = aJ
q:
	bL = m.G1
	aK = 0
	if base.B2i32(bL == aK)|base.B2i32(f == aK) != 0 {
		goto r
	}
	h = E
s:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	au = i
u:
	dl = m.G1
	if dl == 0 {
		goto v
	}
	A = au
	B = F
w:
	dw = m.G1
	if B != 0 {
		goto x
	}
	bi = 1
y:
	if bi != 0 {
		goto z
	}
A:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	ab = A
C:
	eF = m.G1
	if eF == 0 {
		goto D
	}
	ac = B
E:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
	aI = ab
G:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
I:
	eM = m.G1
	if eM == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 20
	bw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	by = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ae = bx
	E = bB
	i = by
	aJ = bz
	F = bA
	goto m
a:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = q
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ae
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = p
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 20
	m.StepsLeft = b
	return 0
n:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	f = bI
	goto o
p:
	bK = m.G0
	af = bK - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = i
	j = af
	goto q
r:
	ag = 0
	bM = m.G1
	if bM == 2 {
		goto K
	}
	c = E
	aL = ag
	aM = ag
L:
	bU = m.G1
	if bU == 2 {
		goto M
	}
	s = ag
N:
	b1 = m.G1
	if b1 == 0 {
		goto O
	}
	ai = aL
	t = aM
P:
	b3 = m.G1
	if b3|ai == 0 {
		goto Q
	}
	G = ai
R:
	b5 = m.G1
	aR = 0
	if base.B2i32(b5 == aR)|base.B2i32(s == aR) != 0 {
		goto S
	}
	aj = c
T:
	b8 = m.G1
	if b8 == 0 {
		al = aj
		aW = G
		goto U
	}
	k = aj
	aS = G
V:
	b9 = m.G1
	if b9 == 0 {
		goto W
	}
	g = k
	u = aS
e:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(s == 1) != 0 {
		goto X
	}
	H = u
Y:
	ce = m.G1
	if base.B2i32(ce == 0)&base.B2i32(H == 2) != 0 {
		am = g
		aX = H
		goto Z
	}
	ak = g
	I = H
aa:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(s == 2) != 0 {
		goto ab
	}
	aV = ak
ac:
	al = aV
	aW = I
U:
	ci = m.G1
	if ci == 0 {
		goto ad
	}
	am = al
	aX = aW
Z:
	cj = m.G1
	if cj == 0 {
		goto ae
	}
	an = am
af:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(s == 3) != 0 {
		goto ag
	}
ah:
	cn = m.G1
	if cn == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cx = m.G1
	if cx == 1 {
		n = E
		o = i
		p = F
		q = 0
		goto a
	}
	h = aY
	goto s
K:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 12
	bQ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(ah)))
	bS = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	c = bR
	aL = bT
	aM = bS
	goto L
c:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = L
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = J
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = t
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 12
	aY = 0
	goto g
M:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	s = b0
	goto N
O:
	b2 = m.G0
	aN = b2 - 16
	m.G0 = aN
	ai = base.B2i32(c&255 == 14)
	t = aN
	goto P
Q:
	b4 = base.B2i32(c == 0)
	if c == 0 {
		g = c
		u = b4
		goto e
	}
	aO = c & 3
	if aO != 0 {
		g = c
		u = aO
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = base.B2i32(aP&31 != 20)
	if aP&31 != 20 {
		k = c
		aS = aQ
		goto V
	}
	G = aQ
	goto R
S:
	m.StepsLeft = b - 1
	b6 = Fn10017(m, c)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		J = c
		K = G
		L = 0
		goto c
	}
	aj = b6
	goto T
W:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	ca = base.B2i32(aT&31 != 5)
	if aT&31 != 5 {
		g = k
		u = ca
		goto e
	}
	ak = k
	I = k
	goto aa
X:
	m.StepsLeft = b - 1
	cc = Fn7702(m, g, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cd = m.G1
	if cd == aU {
		J = g
		K = u
		L = aU
		goto c
	}
	H = cc
	goto Y
ab:
	m.StepsLeft = b - 1
	cg = Fn10029(m, I)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		J = ak
		K = I
		L = 2
		goto c
	}
	aV = cg
	goto ac
ad:
	m.G0 = t + 16
	aY = al
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	ck = *(*int32)(unsafe.Add(a, _consts[5]))
	an = ck
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5099(m, an, 25250964, t)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		J = an
		K = aX
		L = 3
		goto c
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ap = 0
	cz = m.G1
	if cz == 2 {
		goto aj
	}
	d = i
	aZ = ap
	a0 = ap
ak:
	cH = m.G1
	if cH == 2 {
		goto al
	}
	v = ap
am:
	cO = m.G1
	if cO == 0 {
		goto an
	}
	N = aZ
	l = a0
ao:
	cQ = m.G1
	if cQ == 0 {
		goto ap
	}
	w = N
aq:
	cT = m.G1
	if w != 0 {
		goto ar
	}
	a2 = 1
as:
	if a2 != 0 {
		goto at
	}
	x = w
au:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(v == 1) != 0 {
		goto av
	}
	as = d
aw:
	c1 = m.G1
	if c1 == 0 {
		goto ax
	}
	O = as
ay:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(v == 2) != 0 {
		goto az
	}
	a6 = O
aA:
	c5 = m.G1
	if c5 == 0 {
		goto aB
	}
	a7 = a6
aC:
	P = a7
	a8 = x
aD:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(v == 3) != 0 {
		goto aE
	}
	a9 = P
aF:
	da = m.G1
	if da == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bb = 1
	dk = m.G1
	if dk == bb {
		n = h
		o = i
		p = F
		q = bb
		goto a
	}
	au = ba
	goto u
aj:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(aq)))
	cF = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	d = cE
	aZ = cG
	a0 = cF
	goto ak
d:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = S
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(at))) = Q
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = l
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	ba = 0
	goto h
al:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	v = cN
	goto am
an:
	cP = m.G0
	a1 = cP - 16
	m.G0 = a1
	N = base.B2i32(d == 0)
	l = a1
	goto ao
ap:
	if N != 0 {
		goto i
	}
	if d&3 != 0 {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if cR&31 == 5 {
		P = d
		a8 = N
		goto aD
	}
i:
	cS = *(*int32)(unsafe.Add(a, _consts[34]))
	w = cS
	goto aq
ar:
	a2 = cT
	goto as
at:
	cU = m.G1
	a3 = 0
	if base.B2i32(cU == a3)|base.B2i32(v == a3) != 0 {
		goto aH
	}
	ar = w
aI:
	cX = m.G1
	if cX == 0 {
		goto aJ
	}
aK:
	x = ar
	goto au
aH:
	m.StepsLeft = b - 1
	cV = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		Q = d
		R = w
		S = 0
		goto d
	}
	ar = cV
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, _consts[34])) = ar
	goto aK
av:
	a4 = 0
	m.StepsLeft = b - 1
	cZ = Fn11096(m, d, x, a4, a4, d)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	c0 = m.G1
	if c0 == a5 {
		Q = d
		R = x
		S = a5
		goto d
	}
	as = cZ
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = as
	O = l + 12
	goto ay
az:
	m.StepsLeft = b - 1
	c3 = Fn9649(m, O)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		Q = O
		R = x
		S = 2
		goto d
	}
	a6 = c3
	goto aA
aB:
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a7 = c6
	goto aC
aE:
	m.StepsLeft = b - 1
	c8 = Fn5460(m, P)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		Q = P
		R = a8
		S = 3
		goto d
	}
	a9 = c8
	goto aF
aG:
	m.G0 = l + 16
	ba = a9
	goto h
v:
	bc = j + 12
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(bc))) = au
	dm = m.G0
	av = dm - 16
	m.G0 = av
	T = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = T
	aw = *(*int32)(unsafe.Add(a, uint32(T+8)))
	dn = *(*int32)(unsafe.Add(a, uint32(aw+44)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if do&128 == 0 {
		goto aL
	}
	ax = 2
	dp = *(*int32)(unsafe.Add(a, uint32(T)))
	dq = *(*int32)(unsafe.Add(a, uint32(T+4)))
	y = aw + 72
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dp+dq<<(uint(ax)%32)) <= uint32(y-16) {
		e = ax
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(y)))
	bd = *(*int32)(unsafe.Add(a, uint32(dr)))
	if bd&128 != 0 {
		goto aN
	}
	ay = y - 16
aO:
	if ay == 0 {
		goto aP
	}
	be = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	bf = Fn7187(m, be)
	a = m.M
	b = m.StepsLeft
	if bf&-3 != 0 {
		e = bf
		goto b
	}
	m.StepsLeft = b - 1
	z = Fn7186(m, be)
	a = m.M
	b = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, _consts[46]))
	if z == ds {
		goto aQ
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if bg < 10 {
		goto j
	}
	bh = z + 16
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if dt&32 != 0 {
		goto aR
	}
	U = bh
aS:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(U+bg-1))))
	if dv != 41 {
		goto j
	}
	eW = *(*int64)(unsafe.Add(a, uint32(U)))
	eX = int64(*(*uint8)(unsafe.Add(a, uint32(U+8))))
	if eW^8386019631004280104|(eX^32) == 0 {
		e = 2
		goto b
	}
j:
	e = z
b:
	m.G0 = av + 16
	A = e
	B = base.B2i32(e != 2)
	goto w
aL:
	ay = aw + 28
	goto aO
aN:
	if bd&2048 != 0 {
		y = y + 28
		goto aM
	}
	e = ax
	goto b
aP:
	e = 2
	goto b
aQ:
	e = 2
	goto b
aR:
	du = *(*int32)(unsafe.Add(a, uint32(bh)))
	U = du
	goto aS
x:
	bi = dw
	goto y
z:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 2) != 0 {
		goto aT
	}
aU:
	ea = m.G1
	if ea == 0 {
		goto aV
	}
	goto A
aT:
	az = 0
	dy = m.G1
	if dy == 2 {
		goto aW
	}
	C = 25351053
	V = az
	bj = az
aX:
	dG = m.G1
	if dG == 2 {
		goto aY
	}
	W = az
aZ:
	dN = m.G1
	if dN == 0 {
		goto a0
	}
	X = bj
a1:
	dP = m.G1
	bk = 0
	if base.B2i32(dP == bk)|base.B2i32(W == bk) != 0 {
		goto a2
	}
	Y = V
a3:
	dS = m.G1
	if dS == 0 {
		goto a4
	}
	Z = X
a5:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(W == 1) != 0 {
		goto a6
	}
	aC = C
a7:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(W == 2) != 0 {
		goto a8
	}
a9:
	dZ = m.G1
	if dZ == 0 {
		goto ba
	}
bb:
	d9 = m.G1
	if d9 == 1 {
		n = h
		o = A
		p = B
		q = 2
		goto a
	}
	goto aU
aW:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 12
	dC = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(aA)))
	dE = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	C = dD
	V = dF
	bj = dE
	goto aX
f:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = aG
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aF
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 12
	goto bb
aY:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	W = dM
	goto aZ
a0:
	dO = m.G0
	aB = dO - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = V
	X = aB
	goto a1
a2:
	m.StepsLeft = b - 1
	dQ = Fn4679(m)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		aD = C
		aE = V
		aF = X
		aG = 0
		goto f
	}
	Y = dQ
	goto a3
a4:
	dT = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Z = dT
	goto a5
a6:
	m.StepsLeft = b - 1
	dV = Fn9437(m, Y, C, Z)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dW = m.G1
	if dW == bl {
		aD = C
		aE = Y
		aF = Z
		aG = bl
		goto f
	}
	aC = dV
	goto a7
a8:
	bm = 2
	m.StepsLeft = b - 1
	Fn5222(m, bm, aC)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		aD = aC
		aE = Y
		aF = Z
		aG = bm
		goto f
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ec = m.G1
	if ec == 2 {
		goto bc
	}
	aa = A
bd:
	ej = m.G1
	ek = m.G1
	if ek == 2 {
		goto be
	}
	bn = 0
bf:
	if base.B2i32(ej == 0)|base.B2i32(bn == 0) != 0 {
		goto bg
	}
	bp = aa
bh:
	et = m.G1
	if et == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eE = m.G1
	if eE == 1 {
		n = h
		o = A
		p = B
		q = 3
		goto a
	}
	ab = br
	goto C
bc:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aa = ei
	goto bd
bj:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = 0
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bq = 4
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + bq
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = aa
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + bq
	br = 0
	goto k
be:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bn = eq
	goto bf
bg:
	bo = 1
	m.StepsLeft = b - 1
	er = Fn5495(m, aa, bo)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == bo {
		goto bj
	}
	bp = er
	goto bh
bi:
	br = bp
	goto k
D:
	eG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = eG
	goto E
F:
	m.StepsLeft = b - 1
	eI = Fn5486(m, ac, ab)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		n = h
		o = ab
		p = ac
		q = 4
		goto a
	}
	aI = eI
	goto G
H:
	m.StepsLeft = b - 1
	Fn10773(m, ae, h, aI)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		n = h
		o = aI
		p = ac
		q = 5
		goto a
	}
	goto I
J:
	m.G0 = j + 16
	m.StepsLeft = b
	return 2
}
func Fn7419(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aX, aY, aZ, a0, a1, F, a2, a3, G, H, a4, a5, a6, a7, a8, a9 int32
	var ba, h, bb, ag, bc, bd, o, be, i, bf, ah, bg, p, bh, bi, bj int32
	var bk, bl, q, bm, bn, bo, ai, aj, ak, bp, bq, br, bs, bt, bu, bv int32
	var I, bw, bx, J, al, by, r, s, K, bz, am, bA, bB, d, bC, L int32
	var bD, bE, bF, an, bG, bH, ao, ap, aq, bI, bJ, bK, bL, bM, bN, t int32
	var bO, bP, bQ, ar, as, bR, N, bS, at, bT, bU, j, au, bV, u, bW int32
	var bX, bY, bZ, b0, v, b1, b2, b3, av, aw, ax, b4, b5, b6, b7, b8 int32
	var b9, ca, O, cb, cc, P, ay, cd, w, x, Q, ce, az, cf, cg, e int32
	var ch, R, ci, cj, ck, aA, cl, cm, aB, aC, aD, cn, co, cp, cq, cr int32
	var cs, y, ct, cu, cv, aE, cw, S, cx, T, cy, aF, cz, z, cA, cB int32
	var cC, cD, cE, A, cF, cG, cH, aG, aH, aI, cI, cJ, cK, cL, cM, cN int32
	var cO, U, cP, cQ, V, aJ, cR, B, C, W, cS, aK, cT, cU, f, cV int32
	var X, cW, cX, cY, aL, cZ, c0, aM, aN, aO, c1, c2, c3, c4, c5, c6 int32
	var D, c7, c8, c9, aP, da, Y, db, aQ, dc, dd, Z, de, df, dg, k int32
	var l, dh, di, dj, dk, dl, dm, aa, dn, do, dp int32
	var dq, ab, dr, c, ds, ac, dt, ad, g, aR, aS, aT, du, ae, aU, E float64
	var dv, af, aV, n float64
	var aW int64
	aX = m.G1
	if aX == 2 {
		goto k
	}
	G = l0
	H = l1
	ab = float64(0)
l:
	a4 = m.G1
	if a4 == 2 {
		goto m
	}
	h = 0
n:
	bb = m.G1
	ag = 0
	if base.B2i32(bb == ag)|base.B2i32(h == ag) != 0 {
		goto o
	}
	c = ab
p:
	bd = m.G1
	if bd != 0 {
		goto q
	}
	o = base.F64_gt(base.F64_abs(c), float64(1))
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	i = o
t:
	bf = m.G1
	if i != 0 {
		goto u
	}
	ah = 1
v:
	if ah != 0 {
		goto w
	}
	at = i
x:
	bT = m.G1
	bU = m.G1
	if bU != 0 {
		goto y
	}
	j = base.F64_ne(c, float64(1))
z:
	if j != 0 {
		goto A
	}
	au = 1
B:
	if au != 0 {
		goto C
	}
	T = j
D:
	cy = m.G1
	if cy == 0 {
		goto E
	}
	E = c
F:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	Y = T
H:
	db = m.G1
	if db == 0 {
		goto I
	}
	aQ = Y
	aV = E
J:
	dc = m.G1
	if dc == 0 {
		goto K
	}
	Z = aQ
L:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
N:
	dg = m.G1
	if dg == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 16
	a1 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	dq = *(*float64)(unsafe.Add(a, uint32(F)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = a2
	H = a3
	ab = dq
	goto l
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = l
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = k
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = H
	*(*float64)(unsafe.Add(a, uint32(aa)+8)) = n
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 16
	m.StepsLeft = b
	return 0
m:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	h = ba
	goto n
o:
	m.StepsLeft = b - 1
	dr = Fn7724(m, H)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		k = G
		n = ab
		l = 0
		goto a
	}
	c = dr
	goto p
q:
	o = G
	goto r
s:
	if o != 0 {
		aQ = o
		aV = c
		goto J
	}
	i = base.F64_ne(c, float64(-1))
	goto t
u:
	ah = bf
	goto v
w:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(h == 1) != 0 {
		goto P
	}
	N = i
Q:
	bS = m.G1
	if bS == 0 {
		goto R
	}
	at = N
	goto x
P:
	p = 0
	bh = m.G1
	if bh == 2 {
		goto S
	}
	ac = math.Float64frombits(uint64(0xfff0000000000000))
	ai = p
	aj = p
	ak = p
T:
	bp = m.G1
	if bp == 2 {
		goto U
	}
	I = p
V:
	bw = m.G1
	if bw == 0 {
		goto W
	}
	r = ai
	s = aj
	K = ak
X:
	bz = m.G1
	am = 0
	if base.B2i32(bz == am)|base.B2i32(I == am) != 0 {
		goto Y
	}
	d = r
Z:
	bC = m.G1
	if bC == 0 {
		goto aa
	}
	L = s
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
ad:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(I == 1) != 0 {
		goto ae
	}
b:
	bH = m.G1
	if bH == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = 1
	bR = m.G1
	if bR == as {
		k = i
		n = c
		l = as
		goto a
	}
	N = ar
	goto Q
S:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bl)))
	ds = *(*float64)(unsafe.Add(a, uint32(q)))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ac = ds
	ai = bo
	aj = bm
	ak = bn
	goto T
f:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aq
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*float64)(unsafe.Add(a, uint32(t))) = ac
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = K
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	ar = 0
	goto e
U:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	I = bv
	goto V
W:
	bx = m.G0
	J = bx - 16
	m.G0 = J
	m.StepsLeft = b - 1
	al = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = al
	by = *(*int32)(unsafe.Add(a, _consts[29]))
	r = al
	s = by
	K = J
	goto X
Y:
	m.StepsLeft = b - 1
	bA = Fn5664(m, r, s, 4, 20)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		ao = r
		ap = s
		aq = 0
		goto f
	}
	d = bA
	goto Z
aa:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = ac
	L = base.B2i32(d == 0)
	goto ab
ac:
	if L != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bE&8 != 0 {
		goto b
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn10641(m, d)
	a = m.M
	b = m.StepsLeft
	an = 1
	bG = m.G1
	if bG == an {
		ao = d
		ap = L
		aq = an
		goto f
	}
	goto b
af:
	m.G0 = K + 16
	ar = d
	goto e
R:
	m.StepsLeft = b
	return N
y:
	j = at
	goto z
A:
	au = bT
	goto B
C:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 2) != 0 {
		goto ag
	}
	S = j
ah:
	cx = m.G1
	if cx == 0 {
		goto ai
	}
	T = S
	goto D
ag:
	u = 0
	bW = m.G1
	if bW == 2 {
		goto aj
	}
	ad = math.Float64frombits(uint64(0x7ff0000000000000))
	av = u
	aw = u
	ax = u
ak:
	b4 = m.G1
	if b4 == 2 {
		goto al
	}
	O = u
am:
	cb = m.G1
	if cb == 0 {
		goto an
	}
	w = av
	x = aw
	Q = ax
ao:
	ce = m.G1
	az = 0
	if base.B2i32(ce == az)|base.B2i32(O == az) != 0 {
		goto ap
	}
	e = w
aq:
	ch = m.G1
	if ch == 0 {
		goto ar
	}
	R = x
as:
	ci = m.G1
	if ci == 0 {
		goto at
	}
au:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(O == 1) != 0 {
		goto av
	}
c:
	cm = m.G1
	if cm == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cw = m.G1
	if cw == 1 {
		k = j
		n = c
		l = 2
		goto a
	}
	S = aE
	goto ah
aj:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b0)))
	dt = *(*float64)(unsafe.Add(a, uint32(v)))
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ad = dt
	av = b3
	aw = b1
	ax = b2
	goto ak
h:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aD
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*float64)(unsafe.Add(a, uint32(y))) = ad
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = Q
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 20
	aE = 0
	goto g
al:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	O = ca
	goto am
an:
	cc = m.G0
	P = cc - 16
	m.G0 = P
	m.StepsLeft = b - 1
	ay = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ay
	cd = *(*int32)(unsafe.Add(a, _consts[29]))
	w = ay
	x = cd
	Q = P
	goto ao
ap:
	m.StepsLeft = b - 1
	cf = Fn5664(m, w, x, 4, 20)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aB = w
		aC = x
		aD = 0
		goto h
	}
	e = cf
	goto aq
ar:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = ad
	R = base.B2i32(e == 0)
	goto as
at:
	if R != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cj&8 != 0 {
		goto c
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn10641(m, e)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cl = m.G1
	if cl == aA {
		aB = e
		aC = R
		aD = aA
		goto h
	}
	goto c
aw:
	m.G0 = Q + 16
	aE = e
	goto g
ai:
	m.StepsLeft = b
	return S
E:
	g = base.F64_abs(c)
	aW = base.I64_reinterpret_f64(c)
	aF = base.I32_wrap_i64(int64(uint64(aW)>>52)) & 2047
	if uint32(aF) <= 1021 {
		goto ax
	}
	aS = base.F64_div(g, base.F64_sub(float64(1), g))
	aT = base.F64_add(aS, aS)
ay:
	m.StepsLeft = b - 1
	du = Fn12673(m, aT)
	a = m.M
	b = m.StepsLeft
	ae = base.F64_mul(du, float64(0.5))
az:
	if aW < 0 {
		goto aA
	}
	aU = ae
aB:
	E = aU
	goto F
ax:
	if uint32(aF) < 991 {
		ae = g
		goto az
	}
	aR = base.F64_add(g, g)
	aT = base.F64_add(aR, base.F64_div(base.F64_mul(g, aR), base.F64_sub(float64(1), g)))
	goto ay
aA:
	aU = base.F64_neg(ae)
	goto aB
G:
	z = 0
	cA = m.G1
	if cA == 2 {
		goto aC
	}
	af = E
	aG = z
	aH = z
	aI = z
aD:
	cI = m.G1
	if cI == 2 {
		goto aE
	}
	U = z
aF:
	cP = m.G1
	if cP == 0 {
		goto aG
	}
	B = aG
	C = aH
	W = aI
aH:
	cS = m.G1
	aK = 0
	if base.B2i32(cS == aK)|base.B2i32(U == aK) != 0 {
		goto aI
	}
	f = B
aJ:
	cV = m.G1
	if cV == 0 {
		goto aK
	}
	X = C
aL:
	cW = m.G1
	if cW == 0 {
		goto aM
	}
aN:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(U == 1) != 0 {
		goto aO
	}
d:
	c0 = m.G1
	if c0 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	da = m.G1
	if da == 1 {
		k = T
		n = E
		l = 3
		goto a
	}
	Y = aP
	goto H
aC:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 20
	cE = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cE)))
	dv = *(*float64)(unsafe.Add(a, uint32(A)))
	cF = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	af = dv
	aG = cH
	aH = cF
	aI = cG
	goto aD
j:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aO
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*float64)(unsafe.Add(a, uint32(D))) = af
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = W
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 20
	aP = 0
	goto i
aE:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	U = cO
	goto aF
aG:
	cQ = m.G0
	V = cQ - 16
	m.G0 = V
	m.StepsLeft = b - 1
	aJ = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aJ
	cR = *(*int32)(unsafe.Add(a, _consts[29]))
	B = aJ
	C = cR
	W = V
	goto aH
aI:
	m.StepsLeft = b - 1
	cT = Fn5664(m, B, C, 4, 20)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		aM = B
		aN = C
		aO = 0
		goto j
	}
	f = cT
	goto aJ
aK:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = af
	X = base.B2i32(f == 0)
	goto aL
aM:
	if X != 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cX&8 != 0 {
		goto d
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn10641(m, f)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cZ = m.G1
	if cZ == aL {
		aM = f
		aN = X
		aO = aL
		goto j
	}
	goto d
aP:
	m.G0 = W + 16
	aP = f
	goto i
I:
	m.StepsLeft = b
	return Y
K:
	dd = *(*int32)(unsafe.Add(a, _consts[47]))
	Z = dd
	goto L
M:
	m.StepsLeft = b - 1
	Fn5099(m, Z, 25247973, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		k = Z
		n = aV
		l = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7523(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ac, ad, ae, af, ag, l, ah, ai, aj, n, B, C, ak, al, am int32
	var an, ao, ap, aq, D, ar, E, F, G, o, c, H, e, as, at, I int32
	var J, p, K, q, au, r, L, N, av, aw, O, P, s, Q, ax, t int32
	var f, u, ay, R, v, az, aA, aB, aC, aD, g, aE, aF, aG, aH, h int32
	var w, S, T, aI, aJ, aK, aL, aM, aN, aO, U, aP, aQ, aR, x, y int32
	var aS, V, aT, aU, W, aV, aW, aX, aY, aZ, a0, a1, i, a2, a3, a4 int32
	var X, a5, Y, Z, a6, a7, a8, a9, ba, bb, bc, z, bd, be, bf int32
	var aa, j, ab, A, k int64
	d = 0
	ac = m.G1
	if ac == 2 {
		goto b
	}
	n = l0
	B = d
	C = d
c:
	ak = m.G1
	if ak == 2 {
		goto d
	}
	D = d
e:
	ar = m.G1
	if ar == 0 {
		goto f
	}
	o = n
	c = d
	H = B
	e = C
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	f = o
	u = H
i:
	ay = m.G1
	R = 0
	if base.B2i32(ay == R)|base.B2i32(D == R) != 0 {
		goto j
	}
	Y = f
k:
	Z = Y
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = ah
	B = ai
	C = aj
	goto c
n:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = e
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	m.StepsLeft = b
	return 0
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	D = aq
	goto e
f:
	E = m.G0
	F = E - 48
	m.G0 = F
	G = n >> 1
	o = base.B2i32(9 < uint32(G))
	c = G
	H = E
	e = F
	goto g
h:
	if o == 0 {
		goto o
	}
	I = c >> 31
	J = c ^ I - I
	aa = base.I64_extend_i32_u(J)
	p = e + 33
	if uint32(J) < 100 {
		goto p
	}
	K = p
	j = aa
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = K - 2
	ab = 100
	A = base.I64_div_u_s(j, ab)
	au = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(j-A*ab)<<1)+uint32(_consts[49]))))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(au)
	if 9999 < uint64(j) {
		K = q
		j = A
		goto q
	}
	r = q
	k = A
r:
	if 10 <= uint64(k) {
		goto s
	}
	O = -1
	P = base.I32_wrap_i64(k) | 48
t:
	s = r + O
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(P)
	if c < 0 {
		goto u
	}
	t = s
v:
	f = t
	u = p - t
	goto i
o:
	at = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[48])))
	Z = at
	goto l
p:
	r = p
	k = aa
	goto r
s:
	L = 1
	N = base.I32_wrap_i64(k) << (uint(L) % 32)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[50]))))
	*(*uint8)(unsafe.Add(a, uint32(r-L))) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[49]))))
	O = -2
	P = aw
	goto t
u:
	Q = s - 1
	ax = 45
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(ax)
	t = Q
	goto v
j:
	v = 0
	az = m.G1
	if az == 2 {
		goto w
	}
	h = f
	w = u
	S = v
	T = v
x:
	aI = m.G1
	if aI == 2 {
		goto y
	}
	U = v
z:
	aP = m.G1
	if aP == 0 {
		goto A
	}
	x = S
	y = T
B:
	aS = m.G1
	V = 0
	if base.B2i32(aS == V)|base.B2i32(U == V) != 0 {
		goto C
	}
	W = h
D:
	aV = m.G1
	if aV == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a5 = m.G1
	if a5 == 1 {
		goto n
	}
	Y = X
	goto k
w:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = aE
	w = aF
	S = aH
	T = aG
	goto x
F:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	X = 0
	goto a
y:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	U = aO
	goto z
A:
	aQ = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	aR = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	x = aQ
	y = aR
	goto B
C:
	m.StepsLeft = b - 1
	aT = Fn9554(m, x, h, w, y)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto F
	}
	W = aT
	goto D
E:
	X = W
	goto a
m:
	m.G0 = e + 48
	m.StepsLeft = b
	return Z
}
func Fn7524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, aq, ar, as, at, au, v, av, aw, ax, i, j, c, ay, az, aA int32
	var aB, aC, aD, aE, f, aF, aG, S, T, aH, w, U, x, r, y, aI int32
	var V, aJ, aK, W, z, g, aL, X, aM, s, Y, aN, aO, Z, aP, A int32
	var aQ, e, aR, k, aS, aT, aU, aV, aW, B, aX, l, aY, C, aZ, a0 int32
	var a1, a2, a3, D, a4, a5, a6, d, aa, ab, a7, a8, a9, ba, bb, bc int32
	var bd, E, be, bf, ac, ad, n, bg, t, h, bh, ae, bi, bj, F, bk int32
	var bl, bm, af, bn, ag, bo, ah, ai, bp, bq, br, bs, bt, bu, G, bv int32
	var bw, bx, aj, by, H, bz, I, ak, bA, al, bB, bC, bD, bE, bF, J int32
	var bG, bH, bI, u, K, L, bJ, bK, bL, bM, bN, bO, bP, N, bQ, am int32
	var bR, bS, O, bT, an, bU, bV, ao, ap, bW, bX, bY, bZ, b0, b1, P int32
	var b2, b3, b4, b5, b6, o, p, q, b7, b8, b9, ca, cb, cc, Q, cd int32
	var ce, cf int32
	R = 0
	aq = m.G1
	if aq == 2 {
		goto i
	}
	i = l0
	j = l1
	c = l2
j:
	ay = m.G1
	if ay == 2 {
		goto k
	}
	f = R
l:
	aF = m.G1
	aG = m.G1
	if aG != 0 {
		goto m
	}
	S = base.B2i32(2 <= uint32(i))
n:
	if S != 0 {
		goto o
	}
	T = 1
p:
	if T != 0 {
		goto q
	}
	I = i
	ak = j
r:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 4) != 0 {
		goto s
	}
t:
	b6 = m.G1
	if b6 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 12
	au = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	aw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+8))
	i = av
	j = aw
	c = ax
	goto j
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = q
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = c
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	m.StepsLeft = b
	return 0
k:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	f = aE
	goto l
m:
	S = R
	goto n
o:
	T = aF
	goto p
q:
	aH = m.G1
	if aH == 0 {
		goto v
	}
	r = i
	y = j
w:
	aI = m.G1
	V = 0
	if base.B2i32(aI == V)|base.B2i32(f == V) != 0 {
		goto x
	}
	W = r
y:
	z = y
	g = W
d:
	aL = m.G1
	X = 1
	aM = m.G1
	if aM != 0 {
		goto z
	}
	s = base.B2i32(c&X == 0)
A:
	if s != 0 {
		goto B
	}
	Y = X
C:
	if Y != 0 {
		goto D
	}
	e = g
E:
	aR = m.G1
	if aR != 0 {
		goto F
	}
	k = base.B2i32(c == 0)
G:
	aS = m.G1
	if aS == 0 {
		goto H
	}
I:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
	B = e
K:
	aX = m.G1
	if aX == 0 {
		goto L
	}
	l = B
c:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
	H = l
N:
	bz = m.G1
	if bz == 0 {
		goto O
	}
	I = H
	ak = k
	goto r
v:
	if i == 0 {
		z = j
		g = 10
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	U = 0
	x = base.B2i32(w&1 == U)
	if x != U {
		r = w
		y = x
		goto w
	}
	z = x
	g = w >> 1
	goto d
x:
	m.StepsLeft = b - 1
	aJ = Fn7484(m, r)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		o = r
		p = y
		q = 0
		goto a
	}
	W = aJ
	goto y
z:
	s = z
	goto A
B:
	Y = aL
	goto C
D:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(f == 1) != 0 {
		goto P
	}
	A = g
Q:
	aQ = m.G1
	if aQ == 0 {
		goto R
	}
	e = A
	goto E
P:
	m.StepsLeft = b - 1
	aO = Fn7522(m, c, g)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aP = m.G1
	if aP == Z {
		o = g
		p = s
		q = Z
		goto a
	}
	A = aO
	goto Q
R:
	m.StepsLeft = b
	return A
F:
	k = s
	goto G
H:
	if k != 0 {
		l = e
		goto c
	}
	if c&2 != 0 {
		l = e
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT&31 != 10 {
		l = e
		goto c
	}
	goto I
J:
	m.StepsLeft = b - 1
	aV = Fn4286(m, c, e)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		o = e
		p = k
		q = 2
		goto a
	}
	B = aV
	goto K
L:
	m.StepsLeft = b
	return B
M:
	C = 0
	aZ = m.G1
	if aZ == 2 {
		goto S
	}
	d = c
	aa = C
	ab = C
T:
	a7 = m.G1
	if a7 == 2 {
		goto U
	}
	E = C
V:
	be = m.G1
	if be == 0 {
		goto W
	}
	t = aa
	h = ab
X:
	bh = m.G1
	ae = 0
	if base.B2i32(bh == ae)|base.B2i32(E == ae) != 0 {
		goto Y
	}
	F = t
Z:
	bk = m.G1
	if bk == 0 {
		goto aa
	}
ab:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(E == 1) != 0 {
		goto ac
	}
	ag = d
ad:
	bo = m.G1
	if bo == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	by = m.G1
	if by == 1 {
		o = l
		p = k
		q = 3
		goto a
	}
	H = aj
	goto N
S:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = a4
	aa = a6
	ab = a5
	goto T
f:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ai
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = h
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 12
	aj = 0
	goto e
U:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	E = bd
	goto V
W:
	bf = m.G0
	ac = bf - 16
	m.G0 = ac
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	n = d + 4
b:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	t = bg
	h = ac
	goto X
g:
	switch d {
	case 0:
		n = 28518452
		goto b
	default:
	case 2:
		goto af
	case 6:
		goto ag
	}
	if d&1 != 0 {
		goto ah
	}
	ad = 28520028
ai:
	n = ad
	goto b
ag:
	n = 28518448
	goto b
af:
	n = 28518444
	goto b
ah:
	ad = 28518380
	goto ai
Y:
	m.StepsLeft = b - 1
	bi = Fn10651(m, t)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		ah = t
		ai = 0
		goto f
	}
	F = bi
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	goto ab
ac:
	m.StepsLeft = b - 1
	bm = Fn9447(m, 25331972, h)
	a = m.M
	b = m.StepsLeft
	af = 1
	bn = m.G1
	if bn == af {
		ah = F
		ai = af
		goto f
	}
	ag = bm
	goto ad
ae:
	m.G0 = h + 16
	aj = ag
	goto e
O:
	m.StepsLeft = b
	return H
s:
	al = 0
	bB = m.G1
	if bB == 2 {
		goto aj
	}
	u = I
	K = al
	L = 1
ak:
	bJ = m.G1
	if bJ == 2 {
		goto al
	}
	N = al
am:
	bQ = m.G1
	am = 0
	if base.B2i32(bQ == am)|base.B2i32(N == am) != 0 {
		goto an
	}
	O = u
ao:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(N == 1) != 0 {
		goto ap
	}
aq:
	bV = m.G1
	if bV == 0 {
		goto ar
	}
as:
	b5 = m.G1
	if b5 == 1 {
		o = I
		p = ak
		q = 4
		goto a
	}
	goto t
aj:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 12
	bF = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	bH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	u = bG
	K = bH
	L = bI
	goto ak
h:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = ap
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ao
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = L
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	goto as
al:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	N = bP
	goto am
an:
	m.StepsLeft = b - 1
	bR = Fn10881(m, u, K, L)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		ao = u
		ap = 0
		goto h
	}
	O = bR
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5273(m, O)
	a = m.M
	b = m.StepsLeft
	an = 1
	bU = m.G1
	if bU == an {
		ao = O
		ap = an
		goto h
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7740(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aY, aZ, a0, a1, a2, i, a3, a4, a5, a6, a7, q, P, Q, aw int32
	var R, a8, a9, ba, bb, bc, bd, be, g, bf, bg, r, s, t, bh, ax int32
	var bi, bj, d, bk, bl, u, e, bm, ay, S, bn, bo, bp, bq, br, bs int32
	var az, bt, bu, v, T, bv, bw, bx, by, bz, bA, bB, bC, aA, bD, bE int32
	var aB, bF, bG, bH, bI, bJ, bK, bL, aC, bM, bN, bO, aD, aE, bP, U int32
	var bQ, aF, V, bR, w, bS, x, bT, bU, bV, bW, bX, y, bY, bZ, b0 int32
	var b1, W, aG, X, Y, b2, b3, b4, b5, b6, b7, b8, z, b9, ca, A int32
	var B, h, cb, aH, cc, cd, C, ce, aI, cf, D, E, cg, ch, aJ, ci int32
	var F, cj, ck, cl, aK, cm, Z, aa, ab, ac, cn, co, cp, cq, cr, cs int32
	var G, ct, cu, cv, aL, cw, ad, cx, aM, ae, af, cy, aN, cz, cA, cB int32
	var cC, cD, ag, cE, cF, cG, H, f, aO, cH, cI, cJ, cK, cL, cM, cN int32
	var I, cO, cP, ah, c, cQ, aP, ai, cR, aQ, cS, cT, J, cU, cV, cW int32
	var K, cX, cY, aR, cZ, aj, c0, L, ak, c1, c2, c3, aS, c4, al, am int32
	var an, c5, c6, c7, c8, c9, da, ao, db, dc, dd, aT, de, N, df, dg int32
	var dh, di, dj, dk, ap, dl, dm, dn, O, aq, ar, do, dp, dq, dr, ds int32
	var dt, du, as, dv, aU, dw, dx, at, dy, aV, dz, dA, aW, aX, dB, dC int32
	var dD, dE, dF, dG, au, dH, dI, dJ, dK, dL, av, dM, j, k, l, n int32
	var dN, dO, dP, dQ, dR, dS, o, dT, dU, dV int32
	p = 0
	aY = m.G1
	if aY == 2 {
		goto j
	}
	q = l0
	P = l1
	Q = p
	aw = p
	R = p
k:
	a8 = m.G1
	if a8 == 2 {
		goto l
	}
	g = p
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	s = P
	t = aw
o:
	bh = m.G1
	ax = 0
	if base.B2i32(bh == ax)|base.B2i32(g == ax) != 0 {
		goto p
	}
	d = s
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	u = Q
	e = R
s:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	S = u
u:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	U = d
w:
	bQ = m.G1
	if bQ == 0 {
		av = U
		goto d
	}
	aF = U
	V = S
x:
	bR = m.G1
	if bR != 0 {
		goto y
	}
	w = 2
z:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	ad = V
B:
	cx = m.G1
	if ad != 0 {
		goto C
	}
	aM = 1
D:
	if aM == 0 {
		av = w
		goto d
	}
	ae = w
	af = ad
E:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
	N = ae
G:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
I:
	dL = m.G1
	if dL == 0 {
		goto J
	}
	av = N
d:
	dM = m.G1
	if dM == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 20
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q = a3
	P = a7
	Q = a4
	aw = a5
	R = a6
	goto k
a:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = n
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 20
	m.StepsLeft = b
	return 0
l:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	g = be
	goto m
n:
	bg = m.G0
	r = bg - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = P
	s = r + 12
	t = r
	goto o
p:
	m.StepsLeft = b - 1
	bi = Fn10050(m, s)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		j = s
		k = Q
		l = R
		n = 0
		goto a
	}
	d = bi
	goto q
r:
	bl = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = base.B2i32(d == 0)
	e = bl
	goto s
t:
	if u != 0 {
		aF = d
		V = u
		goto x
	}
	ay = base.B2i32(base.B2i32(d&14 == 2)&base.B2i32(174 < uint32(d)) == 0)
	if base.B2i32(d&14 == 2)&base.B2i32(174 < uint32(d)) == 0 {
		ae = d
		af = ay
		goto E
	}
	S = ay
	goto u
v:
	bo = m.G1
	if bo == 2 {
		goto L
	}
	v = q
	T = d
M:
	bv = m.G1
	bw = m.G1
	if bw == 2 {
		goto N
	}
	aA = 0
O:
	if base.B2i32(bv == 0)|base.B2i32(aA == 0) != 0 {
		goto P
	}
	aB = v
Q:
	bF = m.G1
	if bF == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aE = 1
	bP = m.G1
	if bP == aE {
		j = d
		k = S
		l = e
		n = aE
		goto a
	}
	U = aD
	goto w
L:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 8
	bs = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(az)))
	bu = *(*int32)(unsafe.Add(a, uint32(az)+4))
	v = bt
	T = bu
	goto M
S:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = v
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = T
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 8
	aD = 0
	goto e
N:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	aA = bC
	goto O
P:
	m.StepsLeft = b - 1
	bD = Fn10723(m, v, T, 2)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto S
	}
	aB = bD
	goto Q
R:
	aD = aB
	goto e
y:
	w = aF
	goto z
A:
	x = 0
	bT = m.G1
	if bT == 2 {
		goto T
	}
	W = e
	aG = x
	X = x
	Y = x
U:
	b2 = m.G1
	if b2 == 2 {
		goto V
	}
	z = x
W:
	b9 = m.G1
	if b9 == 0 {
		goto X
	}
	B = W
	h = aG
Y:
	cb = m.G1
	aH = 0
	if base.B2i32(cb == aH)|base.B2i32(z == aH) != 0 {
		goto Z
	}
	C = Y
aa:
	ce = m.G1
	if ce == 0 {
		goto ab
	}
	D = B
	E = X
ac:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(z == 1) != 0 {
		goto ad
	}
	F = D
ae:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(z == 2) != 0 {
		goto af
	}
	aK = F
ag:
	cm = m.G1
	if cm == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cw = m.G1
	if cw == 1 {
		j = w
		k = V
		l = e
		n = 2
		goto a
	}
	ad = aL
	goto B
T:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	W = bY
	aG = b1
	X = bZ
	Y = b0
	goto U
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ac
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ab
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	aL = 0
	goto f
V:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	z = b8
	goto W
X:
	ca = m.G0
	A = ca - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = W
	B = A + 12
	h = A
	goto Y
Z:
	m.StepsLeft = b - 1
	cc = Fn9655(m, B)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		Z = B
		aa = X
		ab = Y
		ac = 0
		goto b
	}
	C = cc
	goto aa
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	D = aI
	E = cf
	goto ac
ad:
	m.StepsLeft = b - 1
	ch = Fn4625(m, D)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	ci = m.G1
	if ci == aJ {
		Z = D
		aa = E
		ab = C
		ac = aJ
		goto b
	}
	F = ch
	goto ae
af:
	m.StepsLeft = b - 1
	ck = Fn10020(m, C, E, F, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		Z = F
		aa = E
		ab = C
		ac = 2
		goto b
	}
	aK = ck
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	m.G0 = h + 16
	aL = base.B2i32(aK == 2)
	goto f
C:
	aM = cx
	goto D
F:
	aN = 0
	cz = m.G1
	if cz == 2 {
		goto ai
	}
	H = 27770848
	f = 50
	aO = aN
aj:
	cH = m.G1
	if cH == 2 {
		goto ak
	}
	I = aN
al:
	cO = m.G1
	if cO == 0 {
		goto am
	}
	c = aO
an:
	cQ = m.G1
	if cQ == 0 {
		goto ao
	}
	ai = H
ap:
	cR = m.G1
	aQ = 0
	if base.B2i32(cR == aQ)|base.B2i32(I == aQ) != 0 {
		goto aq
	}
ar:
	cT = m.G1
	if cT == 0 {
		goto as
	}
	J = ai
g:
	cU = m.G1
	if cU == 0 {
		goto at
	}
	K = J
au:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(I == 1) != 0 {
		goto av
	}
	aj = K
aw:
	c0 = m.G1
	if c0 == 0 {
		goto ax
	}
	L = aj
	ak = f
ay:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(I == 2) != 0 {
		goto az
	}
	aS = L
aA:
	c4 = m.G1
	if c4 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	de = m.G1
	if de == 1 {
		j = ae
		k = af
		l = e
		n = 3
		goto a
	}
	N = aT
	goto G
ai:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(ag)))
	cF = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	H = cE
	f = cG
	aO = cF
	goto aj
c:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = an
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = al
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = c
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	aT = 0
	goto h
ak:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	I = cN
	goto al
am:
	cP = m.G0
	ah = cP - 32
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = 1610612736
	c = ah
	goto an
ao:
	if H != 0 {
		J = H
		goto g
	}
	aP = 25404859
	if f == 0 {
		J = aP
		goto g
	}
	ai = aP
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5135(m, 25299558, 755, 25209693, 25343042)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		al = ai
		am = f
		an = 0
		goto c
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	cV = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cV
	cW = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(cW)
	K = c + 4
	goto au
av:
	m.StepsLeft = b - 1
	cY = Fn9558(m, K)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cZ = m.G1
	if cZ == aR {
		al = K
		am = f
		an = aR
		goto c
	}
	aj = cY
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aj
	L = c + 4
	ak = c + 30
	goto ay
az:
	m.StepsLeft = b - 1
	c2 = Fn9532(m, 28519984, L, ak)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		al = L
		am = ak
		an = 2
		goto c
	}
	aS = c2
	goto aA
aB:
	m.G0 = c + 32
	aT = aS
	goto h
H:
	dg = m.G1
	if dg == 2 {
		goto aC
	}
	O = N
	aq = q
	ar = e
aD:
	do = m.G1
	if do == 2 {
		goto aE
	}
	as = 0
aF:
	dv = m.G1
	aU = 0
	if base.B2i32(dv == aU)|base.B2i32(as == aU) != 0 {
		goto aG
	}
	at = O
aH:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(as == 1) != 0 {
		goto aI
	}
aJ:
	dA = m.G1
	if dA == 0 {
		goto aK
	}
aL:
	dK = m.G1
	if dK == 1 {
		j = N
		k = af
		l = e
		n = 4
		goto a
	}
	goto I
aC:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(ap)))
	dm = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	O = dl
	aq = dm
	ar = dn
	goto aD
i:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = aX
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aW
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ar
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	goto aL
aE:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	as = du
	goto aF
aG:
	m.StepsLeft = b - 1
	dw = Fn5157(m, O, aq, ar)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		aW = O
		aX = 0
		goto i
	}
	at = dw
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5273(m, at)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dz = m.G1
	if dz == aV {
		aW = at
		aX = aV
		goto i
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.G0 = t + 16
	m.StepsLeft = b
	return av
}
func Fn7742(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bc, bd, be, bf, bg, k, bh, bi, bj, bk, bl, s, R, S, aF int32
	var T, bm, bn, bo, bp, bq, br, bs, h, bt, bu, t, u, v, bv, aG int32
	var bw, bx, d, by, bz, w, f, bA, aH, U, bB, V, bC, bD, bE, bF int32
	var bG, W, bH, bI, bJ, e, X, aI, bK, bL, bM, bN, bO, bP, bQ, Y int32
	var bR, aJ, Z, i, bS, bT, bU, aK, aL, bV, aM, bW, bX, aa, bY, ab int32
	var bZ, b0, aN, b1, aO, x, b2, aP, aQ, b3, b4, b5, b6, b7, b8, ac int32
	var b9, ca, cb, aR, aS, cc, ad, cd, aT, ae, ce, y, cf, z, cg, ch int32
	var ci, cj, ck, A, cl, cm, cn, co, af, aU, ag, ah, cp, cq, cr, cs int32
	var ct, cu, cv, B, cw, cx, C, D, j, cy, aV, cz, cA, E, cB, aW int32
	var cC, F, G, cD, cE, aX, cF, H, cG, cH, cI, aY, cJ, ai, aj, ak int32
	var al, cK, cL, cM, cN, cO, cP, I, cQ, cR, cS, aZ, cT, am, cU, a0 int32
	var an, ao, cV, a1, cW, cX, cY, cZ, c0, ap, c1, c2, c3, J, g, a2 int32
	var c4, c5, c6, c7, c8, c9, da, K, db, dc, aq, c, dd, a3, ar, de int32
	var a4, df, dg, L, dh, di, dj, N, dk, dl, a5, dm, as, dn, O, at int32
	var do, dp, dq, a6, dr, au, av, aw, ds, dt, du, dv, dw, dx, ax, dy int32
	var dz, dA, a7, dB, P, dC, dD, dE, dF, dG, dH, ay, dI, dJ, dK, Q int32
	var az, aA, dL, dM, dN, dO, dP, dQ, dR, aB, dS, a8, dT, dU, aC, dV int32
	var a9, dW, dX, ba, bb, dY, dZ, d0, d1, d2, d3, aD, d4, d5, d6, d7 int32
	var d8, aE, d9, l, n, o, p, ea, eb, ec, ed, ee, ef, q, eg, eh int32
	var ei int32
	r = 0
	bc = m.G1
	if bc == 2 {
		goto l
	}
	s = l0
	R = l1
	S = r
	aF = r
	T = r
m:
	bm = m.G1
	if bm == 2 {
		goto n
	}
	h = r
o:
	bt = m.G1
	if bt == 0 {
		goto p
	}
	u = R
	v = aF
q:
	bv = m.G1
	aG = 0
	if base.B2i32(bv == aG)|base.B2i32(h == aG) != 0 {
		goto r
	}
	d = u
s:
	by = m.G1
	if by == 0 {
		goto t
	}
	w = S
	f = T
u:
	bA = m.G1
	if bA == 0 {
		goto v
	}
	U = w
w:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
	ad = d
y:
	cd = m.G1
	if cd == 0 {
		aE = ad
		goto e
	}
	aT = ad
	ae = U
z:
	ce = m.G1
	if ce != 0 {
		goto A
	}
	y = 0
B:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	am = ae
D:
	cU = m.G1
	if am != 0 {
		goto E
	}
	a0 = 1
F:
	if a0 == 0 {
		aE = y
		goto e
	}
	an = y
	ao = am
G:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	P = an
I:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	d8 = m.G1
	if d8 == 0 {
		goto L
	}
	aE = P
e:
	d9 = m.G1
	if d9 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 20
	bg = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	s = bh
	R = bl
	S = bi
	aF = bj
	T = bk
	goto m
a:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = p
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = o
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 20
	m.StepsLeft = b
	return 0
n:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	h = bs
	goto o
p:
	bu = m.G0
	t = bu - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = R
	u = t + 12
	v = t
	goto q
r:
	m.StepsLeft = b - 1
	bw = Fn10050(m, u)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		l = u
		n = S
		o = T
		p = 0
		goto a
	}
	d = bw
	goto s
t:
	bz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = base.B2i32(d == 0)
	f = bz
	goto u
v:
	if w != 0 {
		aT = d
		ae = w
		goto z
	}
	aH = base.B2i32(base.B2i32(d&14 == 2)&base.B2i32(174 < uint32(d)) == 0)
	if base.B2i32(d&14 == 2)&base.B2i32(174 < uint32(d)) == 0 {
		an = d
		ao = aH
		goto G
	}
	U = aH
	goto w
x:
	V = 0
	bC = m.G1
	if bC == 2 {
		goto N
	}
	e = s
	X = d
	aI = V
O:
	bK = m.G1
	if bK == 2 {
		goto P
	}
	Y = V
Q:
	bR = m.G1
	if bR == 0 {
		goto R
	}
	Z = V
	i = aI
S:
	bS = m.G1
	bT = m.G1
	if bT != 0 {
		goto T
	}
	if Z != 0 {
		x = i
		goto b
	}
	if e&3 != 0 {
		x = i
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = base.B2i32(bU&30 != 2)
U:
	if aK != 0 {
		goto V
	}
	aL = 1
W:
	if aL != 0 {
		goto X
	}
	ab = e
Y:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(Y == 1) != 0 {
		goto Z
	}
	aO = i
aa:
	x = aO
b:
	b2 = m.G1
	if b2 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = 1
	cc = m.G1
	if cc == aS {
		l = d
		n = U
		o = f
		p = aS
		goto a
	}
	ad = aR
	goto y
N:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 12
	bG = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(W)))
	bI = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	e = bH
	X = bI
	aI = bJ
	goto O
g:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aQ
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aP
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = i
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	aR = 0
	goto f
P:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	Y = bQ
	goto Q
R:
	aJ = 0
	Z = base.B2i32(e == aJ)
	i = aJ
	goto S
T:
	aK = Z
	goto U
V:
	aL = bS
	goto W
X:
	bV = m.G1
	aM = 0
	if base.B2i32(bV == aM)|base.B2i32(Y == aM) != 0 {
		goto ac
	}
	aa = e
ad:
	bY = m.G1
	if bY|aa == 0 {
		x = i
		goto b
	}
	ab = aa
	goto Y
ac:
	m.StepsLeft = b - 1
	bW = Fn10710(m, e)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		aP = e
		aQ = 0
		goto g
	}
	aa = bW
	goto ad
Z:
	m.StepsLeft = b - 1
	b0 = Fn10755(m, ab, X)
	a = m.M
	b = m.StepsLeft
	aN = 1
	b1 = m.G1
	if b1 == aN {
		aP = ab
		aQ = aN
		goto g
	}
	aO = b0
	goto aa
ab:
	aR = x
	goto f
A:
	y = aT
	goto B
C:
	z = 0
	cg = m.G1
	if cg == 2 {
		goto ae
	}
	af = f
	aU = z
	ag = z
	ah = z
af:
	cp = m.G1
	if cp == 2 {
		goto ag
	}
	B = z
ah:
	cw = m.G1
	if cw == 0 {
		goto ai
	}
	D = af
	j = aU
aj:
	cy = m.G1
	aV = 0
	if base.B2i32(cy == aV)|base.B2i32(B == aV) != 0 {
		goto ak
	}
	E = ah
al:
	cB = m.G1
	if cB == 0 {
		goto am
	}
	F = D
	G = ag
an:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(B == 1) != 0 {
		goto ao
	}
	H = F
ap:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(B == 2) != 0 {
		goto aq
	}
	aY = H
ar:
	cJ = m.G1
	if cJ == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cT = m.G1
	if cT == 1 {
		l = y
		n = ae
		o = f
		p = 2
		goto a
	}
	am = aZ
	goto D
ae:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(A)))
	cm = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(A)+12))
	co = *(*int32)(unsafe.Add(a, uint32(A)+4))
	af = cl
	aU = co
	ag = cm
	ah = cn
	goto af
c:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = al
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ai
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ak
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	aZ = 0
	goto h
ag:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	B = cv
	goto ah
ai:
	cx = m.G0
	C = cx - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = af
	D = C + 12
	j = C
	goto aj
ak:
	m.StepsLeft = b - 1
	cz = Fn9655(m, D)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		ai = D
		aj = ag
		ak = ah
		al = 0
		goto c
	}
	E = cz
	goto al
am:
	aW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	F = aW
	G = cC
	goto an
ao:
	m.StepsLeft = b - 1
	cE = Fn4625(m, F)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cF = m.G1
	if cF == aX {
		ai = F
		aj = G
		ak = E
		al = aX
		goto c
	}
	H = cE
	goto ap
aq:
	m.StepsLeft = b - 1
	cH = Fn10020(m, E, G, H, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		ai = H
		aj = G
		ak = E
		al = 2
		goto c
	}
	aY = cH
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	m.G0 = j + 16
	aZ = base.B2i32(aY == 2)
	goto h
E:
	a0 = cU
	goto F
H:
	a1 = 0
	cW = m.G1
	if cW == 2 {
		goto at
	}
	J = 27770848
	g = 50
	a2 = a1
au:
	c4 = m.G1
	if c4 == 2 {
		goto av
	}
	K = a1
aw:
	db = m.G1
	if db == 0 {
		goto ax
	}
	c = a2
ay:
	dd = m.G1
	if dd == 0 {
		goto az
	}
	ar = J
aA:
	de = m.G1
	a4 = 0
	if base.B2i32(de == a4)|base.B2i32(K == a4) != 0 {
		goto aB
	}
aC:
	dg = m.G1
	if dg == 0 {
		goto aD
	}
	L = ar
i:
	dh = m.G1
	if dh == 0 {
		goto aE
	}
	N = L
aF:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(K == 1) != 0 {
		goto aG
	}
	as = N
aH:
	dn = m.G1
	if dn == 0 {
		goto aI
	}
	O = as
	at = g
aJ:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(K == 2) != 0 {
		goto aK
	}
	a6 = O
aL:
	dr = m.G1
	if dr == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dB = m.G1
	if dB == 1 {
		l = an
		n = ao
		o = f
		p = 3
		goto a
	}
	P = a7
	goto I
at:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 12
	c0 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	J = c1
	g = c3
	a2 = c2
	goto au
d:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = aw
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = au
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = c
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 12
	a7 = 0
	goto j
av:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	K = da
	goto aw
ax:
	dc = m.G0
	aq = dc - 32
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 1610612736
	c = aq
	goto ay
az:
	if J != 0 {
		L = J
		goto i
	}
	a3 = 25404859
	if g == 0 {
		L = a3
		goto i
	}
	ar = a3
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5135(m, 25299558, 755, 25209693, 25343042)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		au = ar
		av = g
		aw = 0
		goto d
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	di = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = di
	dj = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(dj)
	N = c + 4
	goto aF
aG:
	m.StepsLeft = b - 1
	dl = Fn9558(m, N)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	dm = m.G1
	if dm == a5 {
		au = N
		av = g
		aw = a5
		goto d
	}
	as = dl
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	O = c + 4
	at = c + 30
	goto aJ
aK:
	m.StepsLeft = b - 1
	dp = Fn9532(m, 28519984, O, at)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		au = O
		av = at
		aw = 2
		goto d
	}
	a6 = dp
	goto aL
aM:
	m.G0 = c + 32
	a7 = a6
	goto j
J:
	dD = m.G1
	if dD == 2 {
		goto aN
	}
	Q = P
	az = s
	aA = f
aO:
	dL = m.G1
	if dL == 2 {
		goto aP
	}
	aB = 0
aQ:
	dS = m.G1
	a8 = 0
	if base.B2i32(dS == a8)|base.B2i32(aB == a8) != 0 {
		goto aR
	}
	aC = Q
aS:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(aB == 1) != 0 {
		goto aT
	}
aU:
	dX = m.G1
	if dX == 0 {
		goto aV
	}
aW:
	d7 = m.G1
	if d7 == 1 {
		l = P
		n = ao
		o = f
		p = 4
		goto a
	}
	goto K
aN:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 12
	dH = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(ay)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	Q = dI
	az = dJ
	aA = dK
	goto aO
k:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bb
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = ba
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aA
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 12
	goto aW
aP:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	aB = dR
	goto aQ
aR:
	m.StepsLeft = b - 1
	dT = Fn5157(m, Q, az, aA)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		ba = Q
		bb = 0
		goto k
	}
	aC = dT
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5273(m, aC)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dW = m.G1
	if dW == a9 {
		ba = aC
		bb = a9
		goto k
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.G0 = v + 16
	m.StepsLeft = b
	return aE
}
func Fn7770(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aS, aT, aU, aV, aW, i, aX, aY, aZ, a0, a1, q, O, P, au int32
	var Q, a2, a3, a4, a5, a6, a7, a8, g, a9, ba, r, s, t, bb, av int32
	var bc, bd, d, be, bf, u, e, bg, aw, R, bh, bi, ax, bj, S, bk int32
	var ay, T, bl, v, bm, w, bn, bo, bp, bq, br, x, bs, bt, bu, bv int32
	var U, az, V, W, bw, bx, by, bz, bA, bB, bC, y, bD, bE, z, A int32
	var h, bF, aA, bG, bH, B, bI, aB, bJ, C, D, bK, bL, aC, bM, E int32
	var bN, bO, bP, aD, bQ, aE, X, Y, Z, aa, bR, bS, bT, bU, bV, bW int32
	var F, bX, bY, bZ, aF, b0, ab, b1, aG, ac, ad, b2, aH, b3, b4, b5 int32
	var b6, b7, ae, b8, b9, ca, G, f, aI, cb, cc, cd, ce, cf, cg, ch int32
	var H, ci, cj, af, c, ck, aJ, ag, cl, aK, cm, cn, I, co, cp, cq int32
	var J, cr, cs, aL, ct, ah, cu, K, ai, cv, cw, cx, aM, cy, aj, ak int32
	var al, cz, cA, cB, cC, cD, cE, am, cF, cG, cH, aN, cI, L, cJ, cK int32
	var cL, cM, cN, cO, an, cP, cQ, cR, N, ao, ap, cS, cT, cU, cV, cW int32
	var cX, cY, aq, cZ, aO, c0, c1, ar, c2, aP, c3, c4, aQ, aR, c5, c6 int32
	var c7, c8, c9, da, as, db, dc, dd, de, df, at, dg, j, k, l, n int32
	var dh, di, dj, dk, dl, dm, o, dn, do, dp int32
	p = 0
	aS = m.G1
	if aS == 2 {
		goto i
	}
	q = l0
	O = l1
	P = p
	au = p
	Q = p
j:
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	g = p
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	s = O
	t = au
n:
	bb = m.G1
	av = 0
	if base.B2i32(bb == av)|base.B2i32(g == av) != 0 {
		goto o
	}
	d = s
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	u = P
	e = Q
r:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	R = u
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	S = d
v:
	bk = m.G1
	if bk == 0 {
		at = S
		goto d
	}
	ay = S
	T = R
w:
	bl = m.G1
	if bl != 0 {
		goto x
	}
	v = 0
y:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	ab = T
A:
	b1 = m.G1
	if ab != 0 {
		goto B
	}
	aG = 1
C:
	if aG == 0 {
		at = v
		goto d
	}
	ac = v
	ad = ab
D:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	L = ac
F:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	df = m.G1
	if df == 0 {
		goto I
	}
	at = L
d:
	dg = m.G1
	if dg == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 20
	aW = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q = aX
	O = a1
	P = aY
	au = aZ
	Q = a0
	goto j
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = n
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 20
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
	g = a8
	goto l
m:
	ba = m.G0
	r = ba - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
	s = r + 12
	t = r
	goto n
o:
	m.StepsLeft = b - 1
	bc = Fn10050(m, s)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		j = s
		k = P
		l = Q
		n = 0
		goto a
	}
	d = bc
	goto p
q:
	bf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = base.B2i32(d == 0)
	e = bf
	goto r
s:
	if u != 0 {
		ay = d
		T = u
		goto w
	}
	aw = base.B2i32(base.B2i32(d&14 == 12)&base.B2i32(174 < uint32(d)) == 0)
	if base.B2i32(d&14 == 12)&base.B2i32(174 < uint32(d)) == 0 {
		ac = d
		ad = aw
		goto D
	}
	R = aw
	goto t
u:
	m.StepsLeft = b - 1
	bi = Fn10832(m, q, d)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bj = m.G1
	if bj == ax {
		j = d
		k = R
		l = e
		n = ax
		goto a
	}
	S = bi
	goto v
x:
	v = ay
	goto y
z:
	w = 0
	bn = m.G1
	if bn == 2 {
		goto K
	}
	U = e
	az = w
	V = w
	W = w
L:
	bw = m.G1
	if bw == 2 {
		goto M
	}
	y = w
N:
	bD = m.G1
	if bD == 0 {
		goto O
	}
	A = U
	h = az
P:
	bF = m.G1
	aA = 0
	if base.B2i32(bF == aA)|base.B2i32(y == aA) != 0 {
		goto Q
	}
	B = W
R:
	bI = m.G1
	if bI == 0 {
		goto S
	}
	C = A
	D = V
T:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(y == 1) != 0 {
		goto U
	}
	E = C
V:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(y == 2) != 0 {
		goto W
	}
	aD = E
X:
	bQ = m.G1
	if bQ == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b0 = m.G1
	if b0 == 1 {
		j = v
		k = T
		l = e
		n = 2
		goto a
	}
	ab = aF
	goto A
K:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 16
	br = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(x)))
	bt = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(x)+4))
	U = bs
	az = bv
	V = bt
	W = bu
	goto L
b:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aa
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(F))) = X
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = Z
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 16
	aF = 0
	goto e
M:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	y = bC
	goto N
O:
	bE = m.G0
	z = bE - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = U
	A = z + 12
	h = z
	goto P
Q:
	m.StepsLeft = b - 1
	bG = Fn9655(m, A)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		X = A
		Y = V
		Z = W
		aa = 0
		goto b
	}
	B = bG
	goto R
S:
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	C = aB
	D = bJ
	goto T
U:
	m.StepsLeft = b - 1
	bL = Fn4625(m, C)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bM = m.G1
	if bM == aC {
		X = C
		Y = D
		Z = B
		aa = aC
		goto b
	}
	E = bL
	goto V
W:
	m.StepsLeft = b - 1
	bO = Fn10020(m, B, D, E, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		X = E
		Y = D
		Z = B
		aa = 2
		goto b
	}
	aD = bO
	goto X
Y:
	aE = 12
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + aE
	m.G0 = h + 16
	aF = base.B2i32(aD == aE)
	goto e
B:
	aG = b1
	goto C
E:
	aH = 0
	b3 = m.G1
	if b3 == 2 {
		goto Z
	}
	G = 27770944
	f = 46
	aI = aH
aa:
	cb = m.G1
	if cb == 2 {
		goto ab
	}
	H = aH
ac:
	ci = m.G1
	if ci == 0 {
		goto ad
	}
	c = aI
ae:
	ck = m.G1
	if ck == 0 {
		goto af
	}
	ag = G
ag:
	cl = m.G1
	aK = 0
	if base.B2i32(cl == aK)|base.B2i32(H == aK) != 0 {
		goto ah
	}
ai:
	cn = m.G1
	if cn == 0 {
		goto aj
	}
	I = ag
f:
	co = m.G1
	if co == 0 {
		goto ak
	}
	J = I
al:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(H == 1) != 0 {
		goto am
	}
	ah = J
an:
	cu = m.G1
	if cu == 0 {
		goto ao
	}
	K = ah
	ai = f
ap:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(H == 2) != 0 {
		goto aq
	}
	aM = K
ar:
	cy = m.G1
	if cy == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cI = m.G1
	if cI == 1 {
		j = ac
		k = ad
		l = e
		n = 3
		goto a
	}
	L = aN
	goto F
Z:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 12
	b7 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	G = b8
	f = ca
	aI = b9
	goto aa
c:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = al
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aj
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = c
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 12
	aN = 0
	goto g
ab:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	H = ch
	goto ac
ad:
	cj = m.G0
	af = cj - 32
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = 1610612736
	c = af
	goto ae
af:
	if G != 0 {
		I = G
		goto f
	}
	aJ = 25404859
	if f == 0 {
		I = aJ
		goto f
	}
	ag = aJ
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5135(m, 25299558, 755, 25209693, 25343042)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aj = ag
		ak = f
		al = 0
		goto c
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	cp = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp
	cq = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(cq)
	J = c + 4
	goto al
am:
	m.StepsLeft = b - 1
	cs = Fn9558(m, J)
	a = m.M
	b = m.StepsLeft
	aL = 1
	ct = m.G1
	if ct == aL {
		aj = J
		ak = f
		al = aL
		goto c
	}
	ah = cs
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah
	K = c + 4
	ai = c + 30
	goto ap
aq:
	m.StepsLeft = b - 1
	cw = Fn9532(m, 28519984, K, ai)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		aj = K
		ak = ai
		al = 2
		goto c
	}
	aM = cw
	goto ar
as:
	m.G0 = c + 32
	aN = aM
	goto g
G:
	cK = m.G1
	if cK == 2 {
		goto at
	}
	N = L
	ao = q
	ap = e
au:
	cS = m.G1
	if cS == 2 {
		goto av
	}
	aq = 0
aw:
	cZ = m.G1
	aO = 0
	if base.B2i32(cZ == aO)|base.B2i32(aq == aO) != 0 {
		goto ax
	}
	ar = N
ay:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(aq == 1) != 0 {
		goto az
	}
aA:
	c4 = m.G1
	if c4 == 0 {
		goto aB
	}
aC:
	de = m.G1
	if de == 1 {
		j = L
		k = ad
		l = e
		n = 4
		goto a
	}
	goto H
at:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	cQ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(an)+8))
	N = cP
	ao = cQ
	ap = cR
	goto au
h:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = aR
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aQ
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ap
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	goto aC
av:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aq = cY
	goto aw
ax:
	m.StepsLeft = b - 1
	c0 = Fn5157(m, N, ao, ap)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		aQ = N
		aR = 0
		goto h
	}
	ar = c0
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5273(m, ar)
	a = m.M
	b = m.StepsLeft
	aP = 1
	c3 = m.G1
	if c3 == aP {
		aQ = ar
		aR = aP
		goto h
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.G0 = t + 16
	m.StepsLeft = b
	return at
}
func Fn7832(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, am, an, ao, ap, aq, d, ar, as, at, au, av, aw, g, h, e int32
	var s, O, P, ax, ay, az, aA, aB, aC, aD, j, aE, aF, aG, Q, R int32
	var S, k, l, t, T, U, aH, V, n, aI, aJ, aK, aL, aM, u, aN int32
	var aO, aP, o, v, W, aQ, aR, aS, aT, aU, aV, aW, X, aX, aY, w int32
	var aZ, Y, Z, a0, a1, aa, a2, a3, a4, a5, a6, a7, a8, x, a9, ba int32
	var bb, ab, bc, y, bd, c, be, bf, bg, ac, bh, ad, bi, ae, z, A int32
	var bj, B, bk, bl, af, bm, bn, C, ag, bo, D, bp, bq, br, bs, bt int32
	var p, bu, bv, bw, bx, E, F, ah, ai, by, bz, bA, bB, bC, bD, bE int32
	var aj, bF, bG, q, bH, G, H, I, bI, ak, al, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, r, bS, bT, bU, bV, bW, bX, J, K, L, N, bY int32
	var bZ, b0, b1, b2, b3, f, b4, b5, b6 int32
	_ = bJ
	i = 0
	am = m.G1
	if am == 2 {
		goto e
	}
	g = l0
	h = l1
	e = l2
	s = i
	O = i
	P = i
f:
	ax = m.G1
	if ax == 2 {
		goto g
	}
	j = i
h:
	aE = m.G1
	aF = m.G1
	if aF != 0 {
		goto i
	}
	aG = m.G0
	Q = aG - 16
	m.G0 = Q
	R = g + 176
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	k = S
	l = Q
	t = R
	T = base.B2i32(S != 2)
j:
	if T != 0 {
		goto k
	}
	U = 1
l:
	if U != 0 {
		goto m
	}
	c = k
n:
	be = m.G1
	if be == 0 {
		goto o
	}
p:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	ad = h
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	z = ad
	A = e
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
	C = z
	ag = A
v:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	bW = m.G1
	if bW == 0 {
		goto y
	}
a:
	bX = m.G1
	if bX == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 24
	aq = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = ar
	h = aw
	e = as
	s = at
	O = au
	P = av
	goto f
b:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = N
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 24
	m.StepsLeft = b
	return
g:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	j = aD
	goto h
i:
	k = s
	l = O
	t = P
	T = s
	goto j
k:
	U = aE
	goto l
m:
	aH = m.G1
	V = 0
	if base.B2i32(aH == V)|base.B2i32(j == V) != 0 {
		goto B
	}
	y = k
C:
	bd = m.G1
	if bd == 0 {
		goto D
	}
E:
	c = y
	goto n
B:
	n = 0
	aI = m.G1
	if aI == 2 {
		goto F
	}
	o = n
	v = n
	W = n
G:
	aQ = m.G1
	if aQ == 2 {
		goto H
	}
	X = n
I:
	aX = m.G1
	if aX == 0 {
		goto J
	}
	w = W
K:
	aZ = m.G1
	Y = 0
	if base.B2i32(aZ == Y)|base.B2i32(X == Y) != 0 {
		goto L
	}
	aa = o
M:
	a2 = m.G1
	if a2 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bc = m.G1
	if bc == 1 {
		J = h
		K = e
		L = k
		N = 0
		goto b
	}
	y = ab
	goto C
F:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	aO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	o = aN
	v = aO
	W = aP
	goto G
O:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = Z
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	ab = 0
	goto c
H:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	X = aW
	goto I
J:
	aY = *(*int32)(unsafe.Add(a, _consts[8]))
	w = aY
	goto K
L:
	Z = 0
	m.StepsLeft = b - 1
	a0 = Fn9585(m, w, o, v, Z)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto O
	}
	aa = a0
	goto M
N:
	ab = aa
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(t))) = y
	goto E
o:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	goto p
q:
	m.StepsLeft = b - 1
	bg = Fn9438(m, c, h, e)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bh = m.G1
	if bh == ac {
		J = h
		K = e
		L = c
		N = ac
		goto b
	}
	ad = bg
	goto r
s:
	ae = *(*int32)(unsafe.Add(a, uint32(c+12)))
	z = ae
	A = base.B2i32(ae <= 0)
	goto t
u:
	if A != 0 {
		goto a
	}
	B = c + 16
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bk&32 != 0 {
		goto P
	}
	af = B
Q:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(af+z-1))))
	if bm != 10 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g+180)))
	C = bn
	ag = B
	goto v
P:
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	af = bl
	goto Q
w:
	D = 0
	bp = m.G1
	if bp == 2 {
		goto R
	}
	E = C
	F = c
	ah = D
	ai = D
S:
	by = m.G1
	if by == 2 {
		goto T
	}
	aj = D
U:
	bF = m.G1
	if bF == 0 {
		goto V
	}
	G = F
	H = ah
	I = ai
W:
	bI = m.G1
	ak = 0
	if base.B2i32(bI == ak)|base.B2i32(aj == ak) != 0 {
		goto X
	}
Y:
	bL = m.G1
	if bL == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bV = m.G1
	if bV == 1 {
		J = C
		K = ag
		L = c
		N = 2
		goto b
	}
	goto x
R:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	E = bu
	F = bv
	ah = bx
	ai = bw
	goto S
aa:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = H
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 16
	goto d
T:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aj = bE
	goto U
V:
	bG = m.G0
	q = bG - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = F
	bH = *(*int32)(unsafe.Add(a, _consts[40]))
	G = bH
	H = q + 12
	I = q
	goto W
X:
	al = 1
	m.StepsLeft = b - 1
	bJ = Fn11034(m, E, G, al, H)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == al {
		goto aa
	}
	goto Y
Z:
	m.G0 = I + 16
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(g+176))) = 2
	goto a
z:
	m.G0 = l + 16
	goto A
}
func Fn8143(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, P, Q, R, S, T, j, U, V, W, g, v, w, X, Y, Z int32
	var aa, ab, ac, ad, k, ae, af, l, x, ag, h, n, y, o, z, ah int32
	var p, A, B, q, ai, e, d, b, C, aj, D, ak, al, am, E, F int32
	var an, G, H, ao, i, r, ap, I, aq, ar, s, as, J, at, au, t int32
	var av, K, aw, ax, L, N, O, ay, az, aA, aB, aC, aD, u, aE, aF int32
	var aG int32
	var aH, aI int64
	f = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	g = l0
	v = f
	w = f
f:
	X = m.G1
	if X == 2 {
		goto g
	}
	k = f
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	d = v
	b = w
	C = f
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	r = d
l:
	ap = m.G1
	I = 0
	if base.B2i32(ap == I)|base.B2i32(k == I) != 0 {
		goto m
	}
	s = r
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	J = s
p:
	at = m.G1
	if at == 0 {
		goto q
	}
	t = g
r:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
t:
	ax = m.G1
	if ax == 0 {
		goto u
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
	j = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(j)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = U
	v = W
	w = V
	goto f
c:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = O
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
	m.StepsLeft = c
	return 0
g:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	k = ad
	goto h
i:
	af = m.G0
	l = af - 16
	m.G0 = l
	x = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	ag = *(*int32)(unsafe.Add(a, uint32(x+8)))
	h = 0
	n = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = y & 2147418113
	if o == 858980353 {
		e = h
		goto a
	}
	if o == 1145307137 {
		e = h
		goto a
	}
	if y&2 == 0 {
		goto v
	}
	B = n
	q = o
w:
	if q == 858980353 {
		e = h
		goto a
	}
	if q == 1145307137 {
		e = h
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B-4)))
	e = ai
a:
	d = e
	b = l
	C = base.B2i32(e == 0)
	goto j
v:
	z = n
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(z-4)))
	p = ah & -4
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if A&2 == 0 {
		z = p
		goto x
	}
	B = p
	q = A & 2147418113
	goto w
k:
	if C != 0 {
		J = d
		goto p
	}
	D = d & 3
	switch D - 1 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	}
	if d&255 != 14 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	al = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(al)
	i = d
b:
	r = i
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	ao = 3
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ao)
	i = d
	goto b
z:
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(an)
	G = d & -4
	aI = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aI
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	i = H
	goto b
y:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(am)
	E = d & -4
	aH = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aH
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	i = F
	goto b
A:
	if D != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak&31 != 20 {
		goto d
	}
	goto B
m:
	m.StepsLeft = c - 1
	aq = Fn8138(m, b, g)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		L = g
		N = r
		O = 0
		goto c
	}
	s = aq
	goto n
o:
	m.G0 = b + 16
	m.StepsLeft = c
	return s
q:
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	t = au
	goto r
s:
	m.StepsLeft = c - 1
	Fn5099(m, t, 25235692, 0)
	a = m.M
	c = m.StepsLeft
	K = 1
	aw = m.G1
	if aw == K {
		L = t
		N = J
		O = K
		goto c
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8215(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, L, N, O, P, Q, j, R, S, T, U, c, f, y, z, V int32
	var W, X, Y, Z, aa, ab, k, ac, ad, A, d, g, ae, af, B, C int32
	var D, h, l, ag, t, E, ah, F, ai, aj, ak, G, al, H, am, an int32
	var n, o, ao, ap, I, aq, p, ar, as, J, K, i, q, r, at, au int32
	var av, u, v, w, x, aw, ax, ay, az, aA, aB, s, aC, aD, aE int32
	e = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	c = l0
	f = e
	y = e
	z = e
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	k = e
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	d = y
	g = z
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	D = e
	h = f
	l = d
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
l:
	ah = m.G1
	F = 0
	if base.B2i32(ah == F)|base.B2i32(k == F) != 0 {
		goto m
	}
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
p:
	ak = m.G1
	if ak == 0 {
		goto q
	}
	n = c
	o = l
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	p = n
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	i = p
	q = h
	r = o
a:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	av = m.G1
	if av == 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = R
	f = U
	y = S
	z = T
	goto d
b:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = x
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = v
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 16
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
	ad = m.G0
	A = ad - 16
	m.G0 = A
	d = base.B2i32(c == 0)
	g = A
	goto h
i:
	if d != 0 {
		i = c
		q = f
		r = d
		goto a
	}
	if c&3 != 0 {
		i = c
		q = f
		r = d
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 != 12 {
		i = c
		q = f
		r = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+16)))
	C = B & -2
	D = C
	h = B
	l = C
	goto j
k:
	t = D
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 27867632 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if E != 0 {
		t = E
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, l, 27867632)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		u = c
		v = h
		w = l
		x = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	G = c + 20
	if h&1 != 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	H = al
A:
	am = *(*int32)(unsafe.Add(a, uint32(H+16)))
	an = *(*int32)(unsafe.Add(a, uint32(am+8)))
	n = g + 12
	o = an
	goto r
z:
	H = G
	goto A
s:
	m.StepsLeft = b - 1
	ap = Fn8140(m, o, n)
	a = m.M
	b = m.StepsLeft
	I = 1
	aq = m.G1
	if aq == I {
		u = n
		v = h
		w = o
		x = I
		goto b
	}
	p = ap
	goto t
u:
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.G0 = g + 16
	if p != as {
		goto B
	}
	J = 0
C:
	K = 1
	m.StepsLeft = b
	return (J^p)<<(uint(K)%32) | K
B:
	J = -1
	goto C
v:
	m.StepsLeft = b - 1
	Fn5140(m, i, 25282722)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		u = i
		v = q
		w = r
		x = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8249(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, av, aw, ax, ay, az, k, aA, aB, aC, aD, d, C, ac, D, aE int32
	var aF, aG, aH, aI, aJ, aK, l, aL, aM, n, o, f, aN, ad, E, aO int32
	var aP, aQ, aR, aS, p, aT, aU, aV, aW, q, g, F, G, aX, aY, aZ int32
	var a0, a1, a2, a3, h, a4, ae, a5, a6, e, a7, a8, H, i, a9, ba int32
	var bb, r, bc, af, bd, be, j, bf, bg, bh, I, bi, ag, bj, bk, bl int32
	var bm, s, t, u, v, bn, bo, bp, bq, br, bs, w, bt, bu, bv, ah int32
	var bw, c, bx, ai, by, aj, bz, bA, x, bB, ak, bC, J, bD, K, al int32
	var bE, bF, y, L, bG, N, bH, bI, O, am, bJ, an, ao, P, bK, Q int32
	var ap, bL, bM, aq, R, bN, bO, bP, bQ, bR, bS, S, bT, bU, bV, z int32
	var T, U, bW, bX, bY, bZ, b0, b1, b2, V, b3, ar, b4, b5, W, b6 int32
	var as, b7, b8, at, au, b9, ca, cb, cc, cd, ce, X, cf, cg, ch, ci int32
	var cj, Y, Z, aa, ab, ck, cl, cm, cn, co, cp, A, cq, cr, cs int32
	B = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	d = l0
	C = l1
	ac = B
	D = B
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	l = B
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	o = C
	f = ac
k:
	aN = m.G1
	ad = 0
	if base.B2i32(aN == ad)|base.B2i32(l == ad) != 0 {
		goto l
	}
	c = D
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	y = d
	L = o
o:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	O = y
q:
	if O != 0 {
		goto r
	}
	am = 0
s:
	bJ = m.G1
	if bJ != 0 {
		goto t
	}
	an = am
u:
	ao = O
	P = an
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	Q = ao
	ap = P
x:
	bL = m.G1
	if bL == 0 {
		goto y
	}
	R = ap
z:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
B:
	cj = m.G1
	if cj == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = aA
	C = aD
	ac = aB
	D = aC
	goto g
b:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ab
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Y
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aa
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	m.StepsLeft = b
	return 0
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	l = aK
	goto i
j:
	aM = m.G0
	n = aM - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = C
	o = n + 12
	f = n
	goto k
l:
	E = 0
	aO = m.G1
	if aO == 2 {
		goto D
	}
	q = d
	g = o
	F = E
	G = E
E:
	aX = m.G1
	if aX == 2 {
		goto F
	}
	h = E
G:
	a4 = m.G1
	ae = 0
	if base.B2i32(a4 == ae)|base.B2i32(h == ae) != 0 {
		goto H
	}
	e = F
I:
	a7 = m.G1
	if a7 == 0 {
		goto J
	}
	H = g
	i = G
K:
	a9 = m.G1
	if a9 == 0 {
		goto L
	}
	r = H
M:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(h == 1) != 0 {
		goto N
	}
O:
	be = m.G1
	if be == 0 {
		goto P
	}
	j = r
Q:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 2) != 0 {
		goto R
	}
	I = i
S:
	bi = m.G1
	if I != 0 {
		goto T
	}
	ag = 1
U:
	if ag == 0 {
		goto c
	}
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(h == 3) != 0 {
		goto V
	}
W:
	bl = m.G1
	if bl == 0 {
		goto X
	}
c:
	bm = m.G1
	if bm == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bw = m.G1
	if bw == 1 {
		Y = d
		Z = o
		aa = D
		ab = 0
		goto b
	}
	c = ah
	goto m
D:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = aT
	g = aW
	F = aU
	G = aV
	goto E
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = v
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
	ah = 0
	goto d
F:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	h = a3
	goto G
H:
	m.StepsLeft = b - 1
	a5 = Fn10050(m, g)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		s = g
		t = F
		u = G
		v = 0
		goto a
	}
	e = a5
	goto I
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	H = a8
	i = base.B2i32(e == 0)
	goto K
L:
	if i != 0 {
		j = H
		goto Q
	}
	m.StepsLeft = b - 1
	ba = Fn10047(m, e)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bb = Fn8151(m, e)
	a = m.M
	b = m.StepsLeft
	r = bb
	goto M
N:
	m.StepsLeft = b - 1
	Fn8165(m, 25209409, q, r)
	a = m.M
	b = m.StepsLeft
	af = 1
	bd = m.G1
	if bd == af {
		s = r
		t = e
		u = i
		v = af
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	bg = Fn10062(m, j)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		s = j
		t = e
		u = i
		v = 2
		goto a
	}
	I = bg
	goto S
T:
	ag = bi
	goto U
V:
	m.StepsLeft = b - 1
	Fn8165(m, 25209409, q, j)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		s = j
		t = e
		u = I
		v = 3
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ah = e
	goto d
n:
	ai = 0
	if c == ai {
		ao = d
		P = ai
		goto v
	}
	by = base.B2i32(4294967152 <= uint32(c-4048))
	if 4294967152 <= uint32(c-4048) {
		Q = d
		ap = by
		goto x
	}
	aj = d + 20
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if bz&1 == 0 {
		goto Z
	}
	x = aj
aa:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bB == 3 {
		goto ab
	}
	K = x
ac:
	al = 8
	bE = *(*int32)(unsafe.Add(a, uint32(K+al)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bF
	y = f + al
	L = K
	goto o
Z:
	bA = *(*int32)(unsafe.Add(a, uint32(aj)))
	x = bA
	goto aa
ab:
	ak = x
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	J = *(*int32)(unsafe.Add(a, uint32(bC+20)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bD == 3 {
		ak = J
		goto ad
	}
	K = J
	goto ac
p:
	N = 1
	m.StepsLeft = b - 1
	bH = Fn8257(m, y, c, N)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == N {
		Y = y
		Z = L
		aa = c
		ab = N
		goto b
	}
	O = bH
	goto q
r:
	am = 6
	goto s
t:
	an = L
	goto u
w:
	m.G0 = f + 16
	m.StepsLeft = b
	return P
y:
	if c&1 != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	bM = Fn10035(m, c)
	a = m.M
	b = m.StepsLeft
	aq = bM
af:
	R = aq
	goto z
ae:
	aq = c<<8 | 14
	goto af
A:
	bO = m.G1
	if bO == 2 {
		goto ag
	}
	z = 25272406
	T = Q
	U = R
ah:
	bW = m.G1
	if bW == 2 {
		goto ai
	}
	V = 0
aj:
	b3 = m.G1
	ar = 0
	if base.B2i32(b3 == ar)|base.B2i32(V == ar) != 0 {
		goto ak
	}
	W = z
al:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(V == 1) != 0 {
		goto am
	}
an:
	b8 = m.G1
	if b8 == 0 {
		goto ao
	}
ap:
	ci = m.G1
	if ci == 1 {
		Y = Q
		Z = R
		aa = c
		ab = 2
		goto b
	}
	goto B
ag:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 12
	bS = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(S)+8))
	z = bT
	T = bU
	U = bV
	goto ah
e:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = au
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(X))) = at
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = U
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 12
	goto ap
ai:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	V = b2
	goto aj
ak:
	m.StepsLeft = b - 1
	b4 = Fn9570(m, z)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		at = z
		au = 0
		goto e
	}
	W = b4
	goto al
am:
	m.StepsLeft = b - 1
	Fn8156(m, W, T, U)
	a = m.M
	b = m.StepsLeft
	as = 1
	b7 = m.G1
	if b7 == as {
		at = W
		au = as
		goto e
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8250(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, N, O, P, Q, R, n, S, T, U, f, y, z, V, W, X int32
	var Y, Z, aa, ab, g, ac, ad, A, h, B, ae, af, d, ag, C, ah int32
	var o, ai, D, aj, ak, i, c, e, al, E, F, am, an, j, ao, ap int32
	var G, aq, p, ar, q, as, at, k, r, au, av, H, aw, s, ax, t int32
	var I, ay, az, J, aA, aB, K, L, aC, u, v, w, aD, aE, aF, aG int32
	var aH, aI, x, aJ, aK, aL int32
	l = 0
	N = m.G1
	if N == 2 {
		goto b
	}
	f = l0
	y = l
	z = l
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	g = l
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	i = f
	c = y
	e = z
g:
	al = m.G1
	E = 0
	if base.B2i32(al == E)|base.B2i32(g == E) != 0 {
		goto h
	}
	j = i
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	k = j
	r = c
k:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(g == 1) != 0 {
		goto l
	}
	s = k
m:
	ax = m.G1
	if ax == 0 {
		L = s
		goto n
	}
	t = s
	I = r
o:
	ay = m.G1
	if ay == 0 {
		goto p
	}
q:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	K = t
s:
	L = K
n:
	aC = m.G1
	if aC == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 12
	R = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	T = *(*int32)(unsafe.Add(a, uint32(n)+8))
	U = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = S
	y = U
	z = T
	goto c
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = w
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(x))) = u
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = e
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 12
	m.StepsLeft = b
	return 0
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	g = ab
	goto e
f:
	ad = m.G0
	A = 16
	h = ad - A
	m.G0 = h
	B = f + 20
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f+A))))
	if ae&1 == 0 {
		goto u
	}
	d = B
v:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ag == 3 {
		goto w
	}
	D = d
x:
	aj = *(*int32)(unsafe.Add(a, uint32(D+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ak
	i = h + 12
	c = d
	e = h
	goto g
u:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	d = af
	goto v
w:
	C = d
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C+4)))
	o = *(*int32)(unsafe.Add(a, uint32(ah+20)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ai == 3 {
		C = o
		goto y
	}
	D = o
	goto x
h:
	F = 0
	m.StepsLeft = b - 1
	am = Fn8257(m, i, 153, F)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		u = i
		v = c
		w = F
		goto a
	}
	j = am
	goto i
j:
	if j != 0 {
		t = j
		I = c
		goto o
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ap == 3 {
		goto z
	}
	q = c
A:
	as = *(*int32)(unsafe.Add(a, uint32(q+8)))
	at = *(*int32)(unsafe.Add(a, uint32(as+4)))
	k = at
	r = q
	goto k
z:
	G = c
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(G+4)))
	p = *(*int32)(unsafe.Add(a, uint32(aq+20)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ar == 3 {
		G = p
		goto B
	}
	q = p
	goto A
l:
	m.StepsLeft = b - 1
	av = Fn11184(m, k)
	a = m.M
	b = m.StepsLeft
	H = 1
	aw = m.G1
	if aw == H {
		u = k
		v = r
		w = H
		goto a
	}
	s = av
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1036558
	goto q
r:
	J = 1
	m.StepsLeft = b - 1
	aA = Fn4028(m, J, e)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == J {
		u = t
		v = I
		w = 2
		goto a
	}
	K = aA
	goto s
t:
	m.G0 = e + 16
	m.StepsLeft = b
	return L
}
func Fn8326(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, aU, aV, aW, aX, aY, D, aZ, a0, a1, a2, aq, h, E, F, a3 int32
	var a4, a5, a6, a7, a8, a9, j, ba, G, bb, bc, ar, bd, be, as, d int32
	var bf, at, bg, bh, bi, bj, bk, Y, bl, bm, bn, Z, H, au, bo, bp int32
	var bq, br, bs, bt, bu, aa, bv, bw, k, bx, I, ab, by, av, bz, bA int32
	var ac, bB, ad, bC, aw, bD, bE, ax, ay, az, bF, bG, bH, bI, bJ, bK int32
	var ae, bL, bM, bN, aA, bO, e, bP, bQ, o, p, bR, bS, af, bT, bU int32
	var bV, bW, bX, ag, bY, bZ, b0, q, aB, aC, b1, b2, b3, b4, b5, b6 int32
	var b7, aD, b8, aE, b9, J, K, ca, aF, ah, cb, cc, i, cd, ai, aG int32
	var ce, aH, aI, cf, cg, ch, ci, cj, ck, aj, cl, cm, cn, aJ, co, aK int32
	var aL, L, cp, ak, cq, cr, cs, ct, cu, r, cv, cw, cx, cy, cz, c int32
	var s, f, aM, l, cA, cB, cC, cD, cE, cF, cG, t, cH, u, cI, cJ int32
	var al, am, cK, aN, cL, cM, n, cN, aO, cO, g, v, cP, cQ, cR, aP int32
	var cS, cT, aQ, cU, an, cV, cW, N, cX, cY, cZ, aR, aS, c0, w, O int32
	var P, c1, c2, c3, Q, R, S, T, c4, c5, c6, c7, c8, c9, x, da int32
	var db, dc, U, dd, aT, de, ao, V, ap, df, dg, dh, di, y, z, A int32
	var B, C, dj, dk, dl, dm, dn, do, W, dp, dq, dr int32
	_ = cQ
	X = 0
	aU = m.G1
	if aU == 2 {
		goto h
	}
	aq = l0
	h = l1
	E = X
	F = X
i:
	a3 = m.G1
	if a3 == 2 {
		goto j
	}
	j = X
k:
	ba = m.G1
	if ba != 0 {
		goto l
	}
	G = base.B2i32(h&1 == 0)
m:
	bb = m.G1
	if G|bb != 0 {
		goto n
	}
	d = h >> 1
o:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	e = h
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	o = E
	p = F
s:
	bR = m.G1
	if bR|p != 0 {
		goto t
	}
	aL = 1
	L = d<<(uint(aL)%32) | aL
u:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(j == 3) != 0 {
		goto v
	}
	aT = L
w:
	de = m.G1
	if de == 0 {
		goto x
	}
	V = aT
	ap = o
y:
	df = m.G1
	if df == 0 {
		goto z
	}
A:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(j == 4) != 0 {
		goto B
	}
d:
	di = m.G1
	if di == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 16
	aY = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aq = aZ
	h = a2
	E = a0
	F = a1
	goto i
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = C
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(W))) = y
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = B
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	m.StepsLeft = b
	return 0
j:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	j = a9
	goto k
l:
	G = aq
	goto m
n:
	bc = m.G1
	ar = 0
	if base.B2i32(bc == ar)|base.B2i32(j == ar) != 0 {
		goto D
	}
	as = G
E:
	d = as
	goto o
D:
	m.StepsLeft = b - 1
	bd = Fn7484(m, h)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		y = G
		z = h
		A = E
		B = F
		C = 0
		goto a
	}
	as = bd
	goto E
p:
	at = 0
	bg = m.G1
	if bg == 2 {
		goto F
	}
	Z = 4024
	H = d
	au = at
G:
	bo = m.G1
	if bo == 2 {
		goto H
	}
	aa = at
I:
	bv = m.G1
	if bv == 0 {
		goto J
	}
	I = Z
	ab = au
K:
	by = m.G1
	av = 0
	if base.B2i32(by == av)|base.B2i32(aa == av) != 0 {
		goto L
	}
	ac = I
M:
	bB = m.G1
	if bB != 0 {
		goto N
	}
	ad = ab + 12
O:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(aa == 1) != 0 {
		goto P
	}
Q:
	bE = m.G1
	if bE == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aA = 1
	bO = m.G1
	if bO == aA {
		y = d
		z = h
		A = E
		B = F
		C = aA
		goto a
	}
	e = 0
	goto q
F:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 12
	bk = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(Y)))
	bm = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = bl
	H = bn
	au = bm
	goto G
f:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = az
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ab
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 12
	goto S
H:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	aa = bu
	goto I
J:
	bw = m.G0
	k = bw - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = Z
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 3
	bx = *(*int32)(unsafe.Add(a, _consts[51]))
	I = bx
	ab = k
	goto K
L:
	m.StepsLeft = b - 1
	bz = Fn11253(m, I)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		ax = I
		ay = H
		az = 0
		goto f
	}
	ac = bz
	goto M
N:
	ad = H
	goto O
P:
	m.StepsLeft = b - 1
	Fn10218(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bD = m.G1
	if bD == aw {
		ax = ac
		ay = ad
		az = aw
		goto f
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bQ = *(*int32)(unsafe.Add(a, _consts[52]))
	o = bQ
	p = base.B2i32(d+1073741824 < 0)
	goto s
t:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(j == 2) != 0 {
		goto T
	}
	aK = d
U:
	L = aK
	goto u
T:
	af = 0
	bT = m.G1
	if bT == 2 {
		goto V
	}
	q = d
	aB = af
	aC = af
W:
	b1 = m.G1
	if b1 == 2 {
		goto X
	}
	aD = af
Y:
	b8 = m.G1
	if b8 == 0 {
		goto Z
	}
	J = aB
	K = aC
aa:
	ca = m.G1
	aF = 0
	if base.B2i32(ca == aF)|base.B2i32(aD == aF) != 0 {
		goto ab
	}
	i = J
ac:
	cd = m.G1
	if cd == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	co = m.G1
	if co == 1 {
		y = d
		z = e
		A = o
		B = p
		C = 2
		goto a
	}
	aK = aJ
	goto U
V:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 12
	bX = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(ag)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	q = bY
	aB = bZ
	aC = b0
	goto W
ae:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = q
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = K
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
	aJ = 0
	goto g
X:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aD = b7
	goto Y
Z:
	aE = q >> 31
	b9 = *(*int32)(unsafe.Add(a, _consts[19]))
	J = b9
	K = aE ^ q - aE
	goto aa
ab:
	ah = 1
	m.StepsLeft = b - 1
	cb = Fn4236(m, J, ah, ah)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == ah {
		goto ae
	}
	i = cb
	goto ac
ad:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if ai&16384 != 0 {
		goto af
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = K
	aH = ai
	aI = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = aI
	if q < 0 {
		goto ah
	}
ai:
	aJ = i
	goto g
af:
	aG = ai&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	aH = aG
	aI = K
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(i))) = aH & -8193
	goto ai
v:
	ak = 0
	cq = m.G1
	if cq == 2 {
		goto aj
	}
	c = e
	s = o
	f = L
	aM = ak
	l = ak
ak:
	cA = m.G1
	if cA == 2 {
		goto al
	}
	t = ak
am:
	cH = m.G1
	if cH != 0 {
		goto an
	}
	u = base.B2i32(c == 0)
ao:
	cI = m.G1
	if cI == 0 {
		goto ap
	}
	am = u
aq:
	cK = m.G1
	aN = 0
	if base.B2i32(cK == aN)|base.B2i32(t == aN) != 0 {
		goto ar
	}
	n = am
as:
	cN = m.G1
	if cN == 0 {
		goto at
	}
	g = c
	v = l
au:
	cP = m.G1
	if cP|v == 0 {
		goto av
	}
	cR = m.G1
	if g != 0 {
		goto aw
	}
	aP = 1
ax:
	if aP != 0 {
		goto ay
	}
	N = g
az:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(t == 2) != 0 {
		goto aA
	}
	aR = N
aB:
	aS = aR
aC:
	c0 = m.G1
	if c0 == 0 {
		goto aD
	}
	w = aS
	O = n
	P = v
e:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(t == 3) != 0 {
		goto aE
	}
aF:
	c3 = m.G1
	if c3 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dd = m.G1
	if dd == 1 {
		y = L
		z = e
		A = o
		B = p
		C = 3
		goto a
	}
	aT = U
	goto w
aj:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 20
	cu = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	cw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = cv
	s = cz
	f = cw
	aM = cx
	l = cy
	goto ak
c:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = T
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = S
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 20
	U = 0
	goto b
al:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	t = cG
	goto am
an:
	u = aM
	goto ao
ap:
	if u != 0 {
		w = c
		O = u
		P = l
		goto e
	}
	if c&3 != 0 {
		w = c
		O = u
		P = l
		goto e
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	al = cJ & 8
	if al != 0 {
		w = c
		O = al
		P = l
		goto e
	}
	am = al
	goto aq
ar:
	m.StepsLeft = b - 1
	cL = Fn5144(m, c, 27882336)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		Q = c
		R = am
		S = l
		T = 0
		goto c
	}
	n = cL
	goto as
at:
	aO = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if s != 3249 {
		cO = *(*int32)(unsafe.Add(a, uint32(aO+48)))
		g = cO
		v = base.B2i32(f != 2)
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aO+52))) = f
	U = f
	goto b
av:
	if g == 0 {
		aS = g
		goto aC
	}
	m.StepsLeft = b - 1
	cQ = Fn10072(m, g, s)
	a = m.M
	b = m.StepsLeft
	U = f
	goto b
aw:
	aP = cR
	goto ax
ay:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(t == 1) != 0 {
		goto aH
	}
	an = g
aI:
	cV = m.G1
	if cV == 0 {
		goto aJ
	}
aK:
	N = an
	goto az
aH:
	m.StepsLeft = b - 1
	cT = Fn10064(m, 0)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cU = m.G1
	if cU == aQ {
		Q = g
		R = n
		S = v
		T = aQ
		goto c
	}
	an = cT
	goto aI
aJ:
	cW = *(*int32)(unsafe.Add(a, uint32(n+24)))
	*(*int32)(unsafe.Add(a, uint32(cW+48))) = an
	goto aK
aA:
	m.StepsLeft = b - 1
	cY = Fn10070(m, N, s, f)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		Q = N
		R = n
		S = v
		T = 2
		goto c
	}
	aR = cY
	goto aB
aD:
	U = f
	goto b
aE:
	m.StepsLeft = b - 1
	Fn5242(m, w, 25196699, 0)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		Q = w
		R = O
		S = P
		T = 3
		goto c
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ao = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(e+4))) = ao
	V = ao
	ap = base.B2i32(ao == 0)
	goto y
z:
	if ap != 0 {
		goto d
	}
	if V&3 != 0 {
		goto d
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn5669(m, e, V)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		y = V
		z = e
		A = ap
		B = p
		C = 4
		goto a
	}
	goto d
C:
	m.StepsLeft = b
	return e
}
func Fn8473(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, at, au, av, aw, ax, g, ay, az, aA, aB, aC, aD, aE, c, S int32
	var T, t, u, v, U, aF, aG, aH, aI, aJ, aK, aL, k, aM, V, W int32
	var X, Y, d, w, x, aN, Z, aO, aP, i, aQ, aa, aR, l, e, n int32
	var aS, ab, aT, y, aU, ac, z, A, ad, aV, j, aW, aX, o, aY, ae int32
	var aZ, p, q, a0, a1, a2, a3, a4, a5, B, a6, a7, a8, r, C, D int32
	var a9, ba, bb, bc, bd, be, bf, bg, af, ag, bh, bi, ah, bj, bk, bl int32
	var bm, bn, bo, bp, E, bq, br, bs, ai, aj, bt, F, bu, ak, al, G int32
	var bv, am, bw, bx, by, bz, bA, an, bB, bC, H, ao, bD, bE, bF, bG int32
	var bH, bI, bJ, ap, bK, bL, s, bM, I, J, bN, aq, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, ar, bW, bX, bY, bZ, b0, K, L, N, O, P, Q int32
	var R, b1, b2, b3, b4, b5, b6, h, b7, b8, b9 int32
	var as int64
	f = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	c = l0
	S = f
	T = f
	t = f
	u = f
	v = f
	U = f
g:
	aF = m.G1
	if aF == 2 {
		goto h
	}
	k = f
i:
	aM = m.G1
	if aM == 0 {
		goto j
	}
	d = S
	w = T
	x = U
k:
	aN = m.G1
	Z = 0
	if base.B2i32(aN == Z)|base.B2i32(k == Z) != 0 {
		goto l
	}
	i = t
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	l = w
	e = u
	n = v
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	p = c
	q = l
q:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	F = d
s:
	bu = m.G1
	if bu == 0 {
		goto t
	}
	ak = p
	al = F
	G = q
u:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	b0 = m.G1
	if b0 == 0 {
		goto x
	}
	m.StepsLeft = b
	return
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 28
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = ay
	S = aD
	T = aE
	t = az
	u = aA
	v = aB
	U = aC
	goto g
b:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = R
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = x
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 28
	m.StepsLeft = b
	return
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	k = aL
	goto i
j:
	V = c + 12
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = W << 1
	if W != 0 {
		goto y
	}
	Y = 8
z:
	d = Y
	w = X
	x = V
	goto k
y:
	Y = X
	goto z
l:
	m.StepsLeft = b - 1
	aO = Fn5762(m, d, 56)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		K = c
		L = d
		N = w
		O = t
		P = u
		Q = v
		R = 0
		goto b
	}
	i = aO
	goto m
n:
	aa = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	l = aa
	e = aR
	n = base.B2i32(aa == 0)
	goto o
p:
	if n != 0 {
		goto d
	}
	as = base.I64_extend_i32_u(l) * 56
	if base.I32_wrap_i64(int64(uint64(as)>>32)) != 0 {
		ak = c
		al = d
		G = l
		goto u
	}
	ab = base.I32_wrap_i64(as)
	if ab == 0 {
		goto d
	}
	base.MemoryCopy(m, i, e, ab)
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	aT = m.G0
	y = aT - 16
	m.G0 = y
	if e == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, _consts[54]))
	if aU != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn12770(m, e)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = y + 16
	ae = c + 4
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	p = ae
	q = aZ
	goto q
A:
	ac = *(*int32)(unsafe.Add(a, _consts[37]))
	if ac == 0 {
		goto B
	}
	j = ac
C:
	if j == 0 {
		o = j
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[55]))
	if aW != 0 {
		o = j
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j+328)))
	m.StepsLeft = b - 1
	Fn5763(m, aX, e)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	aY = Fn5645(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, aY, e)
	a = m.M
	b = m.StepsLeft
	goto c
B:
	m.StepsLeft = b - 1
	z = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = z
	A = 0
	if z == A {
		o = A
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(z+28)))
	if ad == 0 {
		o = A
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	j = aV
	goto C
r:
	a1 = m.G1
	if a1 == 2 {
		goto D
	}
	r = q
	C = d
	D = 4
E:
	a9 = m.G1
	ba = m.G1
	if ba == 2 {
		goto F
	}
	af = 0
G:
	if base.B2i32(a9 == 0)|base.B2i32(af == 0) != 0 {
		goto H
	}
	ah = r
I:
	bj = m.G1
	if bj == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aj = 1
	bt = m.G1
	if bt == aj {
		K = p
		L = d
		N = q
		O = i
		P = e
		Q = n
		R = aj
		goto b
	}
	F = ai
	goto s
D:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	r = a6
	C = a7
	D = a8
	goto E
K:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ag
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(E))) = r
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	ai = 0
	goto e
F:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	af = bg
	goto G
H:
	ag = 0
	m.StepsLeft = b - 1
	bh = Fn5861(m, r, C, D, ag)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto K
	}
	ah = bh
	goto I
J:
	ai = ah
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	m.StepsLeft = b
	return
v:
	am = 0
	bw = m.G1
	if bw == 2 {
		goto L
	}
	H = 56
	ao = am
M:
	bD = m.G1
	if bD == 2 {
		goto N
	}
	ap = am
O:
	bK = m.G1
	if bK == 0 {
		goto P
	}
	I = H
	J = ao
Q:
	bN = m.G1
	aq = 0
	if base.B2i32(bN == aq)|base.B2i32(ap == aq) != 0 {
		goto R
	}
S:
	bP = m.G1
	if bP == 0 {
		goto T
	}
U:
	bZ = m.G1
	if bZ == 1 {
		K = ak
		L = al
		N = G
		O = i
		P = e
		Q = n
		R = 2
		goto b
	}
	goto w
L:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(an)))
	bC = *(*int32)(unsafe.Add(a, uint32(an)+4))
	H = bB
	ao = bC
	goto M
V:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = I
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = J
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
	goto U
N:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ap = bJ
	goto O
P:
	bL = m.G0
	s = bL - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = G
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	I = bM
	J = s
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5099(m, I, 25350631, J)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8504(m *base.Module, l0 int32) int32 {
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
	y = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn12770(m, e)
	a = m.M
	b = m.StepsLeft
	n = F
	o = 1
	goto b
r:
	m.StepsLeft = b - 1
	Fn12770(m, D)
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
	Fn8577(m, i, s, p, q)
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
func Fn8565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ai, aj, ak, al, am, h, an, ao, ap, aq, i, f, k, z, ar int32
	var as, at, au, av, aw, ax, l, ay, az, c, aA, A, B, C, D, n int32
	var e, aB, E, F, aC, aD, aE, aF, aG, aH, aI, aJ, G, H, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, I, J, o, aU, aV, aW, K, L int32
	var aX, p, aY, aZ, a0, a1, a2, q, a3, a4, a5, d, N, O, a6, a7 int32
	var a8, a9, ba, bb, bc, r, bd, P, Q, R, be, S, s, g, bf, bg int32
	var bh, T, U, bi, bj, t, bk, V, u, bl, W, X, bm, bn, v, bo int32
	var bp, bq, Y, w, br, bs, Z, bt, aa, ab, ac, bu, bv, bw, bx, by int32
	var bz, x, bA, bB, bC, ad, bD, bE, ae, bF, bG, bH, bI, af, ag, ah int32
	var bJ, bK, bL, bM, bN, bO, j, bP, bQ, bR int32
	_ = bs
	y = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	i = l0
	f = l1
	k = l2
	z = y
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	l = y
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	n = k
	e = z
i:
	aB = m.G1
	E = 0
	if base.B2i32(aB == E)|base.B2i32(l == E) != 0 {
		goto j
	}
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	K = f
	L = n
m:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
o:
	bE = m.G1
	if bE == 0 {
		goto p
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
	h = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = an
	f = ao
	k = ap
	z = aq
	goto e
b:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ah
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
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
	l = ax
	goto g
h:
	az = m.G0
	c = az - 32
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, uint32(i+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f + 72
	A = f + 76
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = c + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	n = c + 8
	e = c
	goto i
j:
	F = 0
	aC = m.G1
	aD = m.G1
	if aD == 2 {
		goto q
	}
	G = F
r:
	if base.B2i32(aC == F)|base.B2i32(G == 0) != 0 {
		goto s
	}
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
v:
	aR = m.G1
	if aR == 1 {
		af = f
		ag = n
		ah = 0
		goto b
	}
	goto k
w:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = H
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	goto v
q:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	G = aJ
	goto r
s:
	H = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25273139, H)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto w
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aT == 0 {
		goto x
	}
y:
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	if o != 0 {
		goto z
	}
A:
	K = f - -64
	L = o
	goto m
x:
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	*(*int32)(unsafe.Add(a, uint32(J+4))) = I
	goto y
z:
	aU = *(*int32)(unsafe.Add(a, uint32(o+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(aV+320))) = uint8(aW)
	goto A
n:
	p = 0
	aY = m.G1
	if aY == 2 {
		goto B
	}
	d = i
	N = p
	O = p
C:
	a6 = m.G1
	if a6 == 2 {
		goto D
	}
	r = p
E:
	bd = m.G1
	if bd == 0 {
		goto F
	}
	s = N
	g = O
G:
	bf = m.G1
	if bf == 0 {
		goto H
	}
	u = s
I:
	bl = m.G1
	W = 0
	if base.B2i32(bl == W)|base.B2i32(r == W) != 0 {
		goto J
	}
	v = u
K:
	bo = m.G1
	if bo == 0 {
		goto L
	}
	w = d
M:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(r == 1) != 0 {
		goto N
	}
a:
	ad = 1
	bD = m.G1
	if bD == ad {
		af = K
		ag = L
		ah = ad
		goto b
	}
	goto o
B:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 12
	a2 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = a3
	N = a5
	O = a4
	goto C
c:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ac
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aa
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = g
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 12
	goto a
D:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	r = bc
	goto E
F:
	P = *(*int32)(unsafe.Add(a, uint32(d+28)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+180)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R&8192 != 0 {
		goto O
	}
	be = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	S = be
P:
	s = S
	g = P
	goto G
O:
	S = int32(uint32(R)>>15) & 127
	goto P
H:
	if s == 0 {
		goto Q
	}
	U = g + 160
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bj = bi & 127
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bj)
	t = d + 16
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bk | 2
	V = t
R:
	u = V
	goto I
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bh = *(*int32)(unsafe.Add(a, uint32(d+20)))
	T = bg & (bh ^ -1)
	if T != 0 {
		V = T
		goto R
	}
	goto a
J:
	X = 1
	m.StepsLeft = b - 1
	bm = Fn10111(m, g, X)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == X {
		aa = d
		ab = u
		ac = 0
		goto c
	}
	v = bm
	goto K
L:
	if v == 0 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	Y = Fn9229(m, g)
	a = m.M
	b = m.StepsLeft
	if Y == 2 {
		goto a
	}
	w = Y
	goto M
S:
	bp = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bq = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if bp&(bq^-1)&10 == 0 {
		goto a
	}
	goto T
N:
	m.StepsLeft = b - 1
	bs = Fn9232(m, w)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bt = m.G1
	if bt == Z {
		aa = w
		ab = v
		ac = Z
		goto c
	}
	goto a
p:
	ae = *(*int32)(unsafe.Add(a, _consts[17]))
	if ae != 0 {
		goto U
	}
V:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + 32
	m.StepsLeft = b
	return bI
U:
	bF = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+12)))
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(bG+320))) = uint8(bH)
	goto V
}
func Fn8576(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, N, O, P, Q, R, d, S, T, U, V, W, i, j, w, x int32
	var y, X, Y, Z, aa, ab, ac, ad, e, ae, z, af, A, B, ag, ah int32
	var r, C, ai, k, c, s, t, aj, D, E, ak, al, u, am, an, l int32
	var F, v, ao, ap, G, aq, f, ar, as, at, au, H, av, aw, n, ax int32
	var ay, az, o, aA, I, J, aB, K, L, aC, p, q, aD, aE, aF, aG int32
	var aH, aI, g, aJ, aK, aL int32
	h = 0
	N = m.G1
	if N == 2 {
		goto b
	}
	i = l0
	j = l1
	w = h
	x = h
	y = h
c:
	X = m.G1
	if X == 2 {
		goto d
	}
	e = h
e:
	ae = m.G1
	if ae == 0 {
		goto f
	}
	k = j
	c = w
	s = x
	t = y
g:
	aj = m.G1
	D = 0
	if base.B2i32(aj == D)|base.B2i32(e == D) != 0 {
		goto h
	}
	u = k
i:
	am = m.G1
	an = m.G1
	if an != 0 {
		goto j
	}
	l = base.B2i32(u == 0)
k:
	if l != 0 {
		goto l
	}
	F = 1
m:
	if F != 0 {
		goto n
	}
	J = l
o:
	aB = m.G1
	if aB != 0 {
		goto p
	}
	K = 10
q:
	L = K
r:
	aC = m.G1
	if aC == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 20
	R = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = S
	j = W
	w = T
	x = U
	y = V
	goto c
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = q
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 20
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
	e = ad
	goto e
f:
	z = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if z != 0 {
		goto t
	}
	A = 0
u:
	B = j + 20
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if ag&1 == 0 {
		goto v
	}
	r = B
w:
	C = r + 4
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	k = ai
	c = A
	s = r
	t = C
	goto g
t:
	af = *(*int32)(unsafe.Add(a, uint32(z+12)))
	A = af
	goto u
v:
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	r = ah
	goto w
h:
	E = 0
	m.StepsLeft = b - 1
	ak = Fn8566(m, c, k, E)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		p = k
		q = E
		goto a
	}
	u = ak
	goto i
j:
	l = u
	goto k
l:
	F = am
	goto m
n:
	v = l
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	f = v
z:
	ar = m.G1
	if base.B2i32(ar == 0)&base.B2i32(f != 10) != 0 {
		L = f
		goto r
	}
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	H = f
B:
	av = m.G1
	if av == 0 {
		goto C
	}
	n = H
D:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	o = n
F:
	aA = m.G1
	if o != 0 {
		goto G
	}
	I = 1
H:
	if I == 0 {
		v = o
		goto x
	}
	J = o
	goto o
y:
	m.StepsLeft = b - 1
	ap = Fn8405(m, c, s)
	a = m.M
	b = m.StepsLeft
	G = 1
	aq = m.G1
	if aq == G {
		p = v
		q = G
		goto a
	}
	f = ap
	goto z
A:
	m.StepsLeft = b - 1
	at = Fn8406(m, i, c, 0)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		p = f
		q = 2
		goto a
	}
	H = at
	goto B
C:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	n = aw
	goto D
E:
	m.StepsLeft = b - 1
	ay = Fn8566(m, c, n, 0)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		p = n
		q = 3
		goto a
	}
	o = ay
	goto F
G:
	I = aA
	goto H
p:
	K = J
	goto q
s:
	m.StepsLeft = b
	return L
}
func Fn8611(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bc, bd, be, bf, bg, l, bh, bi, bj, bk, n, h, N, O, bl int32
	var bm, bn, bo, bp, bq, br, i, bs, ai, bt, bu, c, bv, bw, aj, bx int32
	var f, ak, by, o, bz, bA, bB, bC, al, g, bD, p, bE, bF, bG, bH int32
	var bI, q, bJ, bK, bL, bM, r, P, am, an, bN, bO, bP, bQ, bR, bS int32
	var bT, ao, bU, bV, bW, Q, R, bX, ap, bY, bZ, aq, b0, b1, b2, b3 int32
	var b4, b5, b6, s, b7, b8, b9, ar, ca, t, cb, as, cc, cd, S, u int32
	var at, T, au, U, ce, av, cf, cg, v, aw, d, ch, ax, w, ay, az int32
	var V, j, ci, aA, aB, aC, W, x, aD, aE, aF, cj, y, X, aG, ck int32
	var aH, aI, cl, aJ, Y, aK, Z, aL, aM, aN, aO, aP, aQ, aa, z, A int32
	var B, aR, ab, cm, aS, cn, co, C, aT, e, cp, aU, D, aV, aW, ac int32
	var k, cq, aX, aY, aZ, ad, E, a0, a1, a2, cr, F, ae, a3, cs, a4 int32
	var a5, ct, a6, af, a7, ag, a8, a9, ba, bb, ah, cu, cv, G, H, I int32
	var J, cw, cx, cy, cz, cA, cB, K, cC, cD, cE int32
	L = 0
	bc = m.G1
	if bc == 2 {
		goto g
	}
	n = l0
	h = l1
	N = L
	O = L
h:
	bl = m.G1
	if bl == 2 {
		goto i
	}
	i = L
j:
	bs = m.G1
	ai = 0
	if base.B2i32(bs == ai)|base.B2i32(i == ai) != 0 {
		goto k
	}
	c = O
l:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(i == 1) != 0 {
		goto m
	}
	f = h
n:
	ak = 1
	by = m.G1
	if by != 0 {
		goto o
	}
	o = base.B2i32(f&ak == 0)
p:
	bz = m.G1
	if o|bz == 0 {
		g = f >> (uint(ak) % 32)
		goto q
	}
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(i == 2) != 0 {
		goto r
	}
	al = o
s:
	g = al
q:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(i == 3) != 0 {
		goto t
	}
	t = N
u:
	cb = m.G1
	if cb == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 16
	bg = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = bh
	h = bk
	N = bi
	O = bj
	goto h
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = J
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(K))) = G
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	m.StepsLeft = b
	return 0
i:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	i = br
	goto j
k:
	m.StepsLeft = b - 1
	bt = Fn8582(m)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		G = n
		H = h
		I = O
		J = 0
		goto a
	}
	c = bt
	goto l
m:
	m.StepsLeft = b - 1
	bw = Fn7704(m, h)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bx = m.G1
	if bx == aj {
		G = n
		H = h
		I = c
		J = aj
		goto a
	}
	f = bw
	goto n
o:
	o = n
	goto p
r:
	m.StepsLeft = b - 1
	bB = Fn7484(m, f)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		G = o
		H = f
		I = c
		J = 2
		goto a
	}
	al = bB
	goto s
t:
	p = 0
	bE = m.G1
	if bE == 2 {
		goto w
	}
	r = p
	P = g
	am = p
	an = p
x:
	bN = m.G1
	if bN == 2 {
		goto y
	}
	ao = p
z:
	bU = m.G1
	if bU == 0 {
		goto A
	}
	Q = am
	R = an
B:
	bX = m.G1
	ap = 0
	if base.B2i32(bX == ap)|base.B2i32(ao == ap) != 0 {
		goto C
	}
	aq = r
D:
	b0 = m.G1
	if b0 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ca = m.G1
	if ca == 1 {
		G = g
		H = f
		I = c
		J = 3
		goto a
	}
	t = ar
	goto u
w:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 16
	bI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	bK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = bJ
	P = bK
	am = bM
	an = bL
	goto x
F:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = Q
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	ar = 0
	goto c
y:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ao = bT
	goto z
A:
	bV = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	bW = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	Q = bV
	R = bW
	goto B
C:
	m.StepsLeft = b - 1
	bY = Fn9554(m, Q, r, P, R)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto F
	}
	aq = bY
	goto D
E:
	ar = aq
	goto c
v:
	as = t + 16
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if cc&32 != 0 {
		goto G
	}
	S = as
H:
	if 4 <= uint32(g) {
		goto I
	}
	z = g
	A = S
J:
	if z == 0 {
		goto b
	}
	B = c + 4
	aR = 0
	ab = c + 2504
	cm = *(*int32)(unsafe.Add(a, uint32(ab)))
	aS = cm - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aS
	if aR < aS {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 624
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aR
	aT = co
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = B + C
	cp = *(*int32)(unsafe.Add(a, uint32(e+1588)))
	aU = e + 4
	D = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cp ^ (0-D&aV)&-1727483681 ^ int32(uint32(D&2147483646|aT&-2147483648)>>(uint(aV)%32))
	if C == 904 {
		goto M
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e+1592)))
	a6 = 8
	af = *(*int32)(unsafe.Add(a, uint32(e+a6)))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ct ^ (0-af&a7)&-1727483681 ^ int32(uint32(af&2147483646|D&-2147483648)>>(uint(a7)%32))
	C = C + a6
	aT = af
	goto L
G:
	cd = *(*int32)(unsafe.Add(a, uint32(as)))
	S = cd
	goto H
I:
	u = c + 4
	at = g
	T = S
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 0
	U = c + 2504
	ce = *(*int32)(unsafe.Add(a, uint32(U)))
	av = ce - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = av
	if au < av {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 624
	cg = *(*int32)(unsafe.Add(a, uint32(u)))
	v = au
	aw = cg
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = u + v
	ch = *(*int32)(unsafe.Add(a, uint32(d+1588)))
	ax = d + 4
	w = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch ^ (0-w&ay)&-1727483681 ^ int32(uint32(w&2147483646|aw&-2147483648)>>(uint(ay)%32))
	if v == 904 {
		goto Q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d+1592)))
	aJ = 8
	Y = *(*int32)(unsafe.Add(a, uint32(d+aJ)))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cl ^ (0-Y&aK)&-1727483681 ^ int32(uint32(Y&2147483646|w&-2147483648)>>(uint(aK)%32))
	v = v + aJ
	aw = Y
	goto P
R:
	z = aa
	A = aQ
	goto J
S:
	*(*int32)(unsafe.Add(a, uint32(T))) = int32(uint32(aO)>>18) ^ aO
	aP = 4
	aQ = T + aP
	aa = at - aP
	if 3 < uint32(aa) {
		at = aa
		T = aQ
		goto N
	}
	goto R
d:
	*(*int32)(unsafe.Add(a, uint32(c+2500))) = Z + 4
	aL = *(*int32)(unsafe.Add(a, uint32(Z)))
	aM = int32(uint32(aL)>>11) ^ aL
	aN = aM<<7&-1658038656 ^ aM
	aO = aN<<15&-272236544 ^ aN
	goto S
O:
	cf = *(*int32)(unsafe.Add(a, uint32(c+2500)))
	Z = cf
	goto d
T:
	Z = u
	goto d
Q:
	az = w
	V = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = d + V
	ci = *(*int32)(unsafe.Add(a, uint32(j-904)))
	aA = 0
	aB = 8
	aC = j + aB
	W = *(*int32)(unsafe.Add(a, uint32(aC)))
	x = 1
	aD = -1727483681
	aE = 2147483646
	aF = -2147483648
	*(*int32)(unsafe.Add(a, uint32(j+4))) = ci ^ (aA-W&x)&aD ^ int32(uint32(W&aE|az&aF)>>(uint(x)%32))
	cj = *(*int32)(unsafe.Add(a, uint32(j-900)))
	y = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = cj ^ (aA-y&x)&aD ^ int32(uint32(y&aE|W&aF)>>(uint(x)%32))
	X = V + aB
	if X != 1584 {
		az = y
		V = X
		goto U
	}
	aG = d + X
	ck = *(*int32)(unsafe.Add(a, uint32(aG-904)))
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(aG+4))) = ck ^ (0-aH&aI)&-1727483681 ^ int32(uint32(aH&2147483646|y&-2147483648)>>(uint(aI)%32))
	goto T
b:
	m.StepsLeft = b
	return t
V:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ah)
	if z == 1 {
		goto b
	}
	cu = int32(uint32(ah) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(A+1))) = uint8(cu)
	if z == 2 {
		goto b
	}
	cv = int32(uint32(ah) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(A+2))) = uint8(cv)
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c+2500))) = ag + 4
	a8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a9 = int32(uint32(a8)>>11) ^ a8
	ba = a9<<7&-1658038656 ^ a9
	bb = ba<<15&-272236544 ^ ba
	ah = int32(uint32(bb)>>18) ^ bb
	goto V
K:
	cn = *(*int32)(unsafe.Add(a, uint32(c+2500)))
	ag = cn
	goto e
f:
	ag = B
	goto e
M:
	aW = D
	ac = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = e + ac
	cq = *(*int32)(unsafe.Add(a, uint32(k-904)))
	aX = 0
	aY = 8
	aZ = k + aY
	ad = *(*int32)(unsafe.Add(a, uint32(aZ)))
	E = 1
	a0 = -1727483681
	a1 = 2147483646
	a2 = -2147483648
	*(*int32)(unsafe.Add(a, uint32(k+4))) = cq ^ (aX-ad&E)&a0 ^ int32(uint32(ad&a1|aW&a2)>>(uint(E)%32))
	cr = *(*int32)(unsafe.Add(a, uint32(k-900)))
	F = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cr ^ (aX-F&E)&a0 ^ int32(uint32(F&a1|ad&a2)>>(uint(E)%32))
	ae = ac + aY
	if ae != 1584 {
		aW = F
		ac = ae
		goto W
	}
	a3 = e + ae
	cs = *(*int32)(unsafe.Add(a, uint32(a3-904)))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(a3+4))) = cs ^ (0-a4&a5)&-1727483681 ^ int32(uint32(a4&2147483646|F&-2147483648)>>(uint(a5)%32))
	goto f
	goto f
}
func Fn8640(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aG, aH, aI, aJ, aK, i, aL, aM, aN, aO, c, X, B, C, aP int32
	var aQ, aR, aS, aT, aU, aV, f, aW, aX, j, aY, Y, Z, aZ, a0, a1 int32
	var a2, a3, aa, a4, a5, g, e, a6, a7, a8, a9, ba, bb, bc, D, bd int32
	var be, bf, ab, ac, bg, ad, bh, bi, E, bj, k, bk, ae, af, ag, ah int32
	var F, bl, bm, ai, bn, aj, bo, ak, al, am, bp, bq, br, bs, bt, bu int32
	var an, bv, bw, bx, G, by, d, bz, bA, ao, ap, l, n, bB, bC, bD int32
	var bE, bF, bG, H, bH, bI, bJ, o, I, p, bK, bL, bM, bN, bO, bP int32
	var bQ, J, bR, aq, bS, bT, bU, ar, bV, bW, as, bX, bY, bZ, b0, b1 int32
	var b2, K, b3, b4, b5, at, au, b6, av, b7, b8, b9, ca, aw, cb, q int32
	var r, cc, cd, ce, cf, cg, ch, L, ci, cj, ck, s, N, t, cl, cm int32
	var cn, co, cp, cq, cr, O, cs, ax, ct, cu, cv, ay, cw, cx, az, cy int32
	var cz, cA, cB, cC, cD, P, cE, cF, cG, aA, cH, aB, cI, cJ, cK, cL int32
	var aC, cM, Q, R, cN, cO, cP, cQ, cR, cS, S, cT, cU, cV, u, T int32
	var U, cW, cX, cY, cZ, c0, c1, c2, V, c3, aD, c4, c5, c6, aE, c7 int32
	var c8, aF, c9, da, db, dc, dd, de, W, df, dg, dh, di, dj, v, w int32
	var x, y, z, dk, dl, dm, dn, do, dp, A, dq, dr, ds int32
	_, _, _ = bU, cv, c6
	h = 0
	aG = m.G1
	if aG == 2 {
		goto j
	}
	c = l0
	X = h
	B = h
	C = h
k:
	aP = m.G1
	if aP == 2 {
		goto l
	}
	f = h
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	j = X
o:
	aY = m.G1
	Y = 0
	if base.B2i32(aY == Y)|base.B2i32(f == Y) != 0 {
		goto p
	}
	d = B
q:
	bz = m.G1
	if bz == 0 {
		goto r
	}
	l = j
	n = C
s:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	av = l
u:
	b7 = m.G1
	if b7 == 0 {
		goto v
	}
	q = av
	r = n
w:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	aB = q
y:
	cI = m.G1
	if cI == 0 {
		goto z
	}
	Q = c
	R = aB
A:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	dj = m.G1
	if dj == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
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
	c = aL
	X = aO
	B = aN
	C = aM
	goto k
a:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = z
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = x
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	m.StepsLeft = b
	return 0
l:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	f = aV
	goto m
n:
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	j = aX
	goto o
p:
	Z = 0
	aZ = m.G1
	if aZ == 2 {
		goto E
	}
	g = j
	e = 3
F:
	a6 = m.G1
	if a6 == 2 {
		goto G
	}
	D = Z
H:
	bd = m.G1
	be = m.G1
	if be != 0 {
		goto I
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	ab = base.B2i32(uint32(e) <= uint32(bf))
J:
	if ab != 0 {
		goto K
	}
	ac = 1
L:
	if ac != 0 {
		goto M
	}
	k = g
N:
	bk = m.G1
	if bk == 0 {
		goto O
	}
	F = e
P:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(D == 1) != 0 {
		goto Q
	}
	aj = k
R:
	bo = m.G1
	if bo == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	by = m.G1
	if by == 1 {
		v = c
		w = j
		x = B
		y = C
		z = 0
		goto a
	}
	d = G
	goto q
E:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 8
	a3 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	g = a4
	e = a5
	goto F
c:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = am
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 8
	G = 0
	goto b
G:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	D = bc
	goto H
I:
	ab = Z
	goto J
K:
	ac = bd
	goto L
M:
	bg = m.G1
	ad = 0
	if base.B2i32(bg == ad)|base.B2i32(D == ad) != 0 {
		goto T
	}
	E = g
U:
	bj = m.G1
	if bj == 0 {
		goto V
	}
	k = E
	goto N
T:
	m.StepsLeft = b - 1
	bh = Fn5667(m, g, e)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		ak = g
		al = e
		am = 0
		goto c
	}
	E = bh
	goto U
V:
	G = E
	goto b
O:
	ae = 4
	af = e << 2
	if uint32(af) <= uint32(ae) {
		goto W
	}
	ag = af
X:
	if 126 <= uint32(e) {
		goto Y
	}
	ah = ag + 12
Z:
	F = ah
	goto P
W:
	ag = ae
	goto X
Y:
	ah = 16
	goto Z
Q:
	m.StepsLeft = b - 1
	bm = Fn5668(m, k, 0, F)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bn = m.G1
	if bn == ai {
		ak = k
		al = F
		am = ai
		goto c
	}
	aj = bm
	goto R
S:
	G = aj
	goto b
r:
	bA = *(*int32)(unsafe.Add(a, _consts[57]))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao&1073741824 != 0 {
		goto aa
	}
	ap = 2
ab:
	l = ap
	n = bA
	goto s
aa:
	ap = ao >> 31 & 6
	goto ab
t:
	bC = m.G1
	if bC == 2 {
		goto ac
	}
	o = d
	I = n
	p = l
ad:
	bK = m.G1
	if bK == 2 {
		goto ae
	}
	J = 0
af:
	bR = m.G1
	aq = 0
	if base.B2i32(bR == aq)|base.B2i32(J == aq) != 0 {
		goto ag
	}
ah:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(J == 1) != 0 {
		goto ai
	}
aj:
	bW = m.G1
	if bW == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	au = 1
	b6 = m.G1
	if b6 == au {
		v = c
		w = l
		x = d
		y = n
		z = au
		goto a
	}
	av = at
	goto u
ac:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 12
	bG = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	bI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	o = bH
	I = bI
	p = bJ
	goto ad
e:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = as
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(K))) = o
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = p
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 12
	at = 0
	goto d
ae:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	J = bQ
	goto af
ag:
	m.StepsLeft = b - 1
	Fn10739(m, o)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		as = 0
		goto e
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	bU = Fn10743(m, o, I, p)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bV = m.G1
	if bV == ar {
		as = ar
		goto e
	}
	goto aj
ak:
	at = p
	goto d
v:
	b8 = *(*int32)(unsafe.Add(a, _consts[58]))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if b9&4064 != 0 {
		goto al
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aw = ca
am:
	cb = *(*int32)(unsafe.Add(a, uint32(aw)))
	q = b8
	r = cb
	goto w
al:
	aw = c + 16
	goto am
x:
	cd = m.G1
	if cd == 2 {
		goto an
	}
	s = d
	N = q
	t = r
ao:
	cl = m.G1
	if cl == 2 {
		goto ap
	}
	O = 0
aq:
	cs = m.G1
	ax = 0
	if base.B2i32(cs == ax)|base.B2i32(O == ax) != 0 {
		goto ar
	}
as:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(O == 1) != 0 {
		goto at
	}
au:
	cx = m.G1
	if cx == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cH = m.G1
	if cH == 1 {
		v = c
		w = q
		x = d
		y = r
		z = 2
		goto a
	}
	aB = aA
	goto y
an:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 12
	ch = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(L)))
	cj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(L)+8))
	s = ci
	N = cj
	t = ck
	goto ao
g:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = az
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(P))) = s
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = t
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
	aA = 0
	goto f
ap:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	O = cr
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn10739(m, s)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		az = 0
		goto g
	}
	goto as
at:
	m.StepsLeft = b - 1
	cv = Fn10743(m, s, N, t)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cw = m.G1
	if cw == ay {
		az = ay
		goto g
	}
	goto au
av:
	aA = t
	goto f
z:
	cJ = *(*int32)(unsafe.Add(a, _consts[59]))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if cK&4064 != 0 {
		goto aw
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aC = cL
ax:
	cM = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	Q = cM
	R = cJ
	goto A
aw:
	aC = c + 16
	goto ax
B:
	cO = m.G1
	if cO == 2 {
		goto ay
	}
	u = d
	T = R
	U = Q
az:
	cW = m.G1
	if cW == 2 {
		goto aA
	}
	V = 0
aB:
	c3 = m.G1
	aD = 0
	if base.B2i32(c3 == aD)|base.B2i32(V == aD) != 0 {
		goto aC
	}
aD:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(V == 1) != 0 {
		goto aE
	}
aF:
	c8 = m.G1
	if c8 == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	di = m.G1
	if di == 1 {
		v = Q
		w = R
		x = d
		y = r
		z = 3
		goto a
	}
	goto C
ay:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 12
	cS = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(S)))
	cU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(S)+8))
	u = cT
	T = cU
	U = cV
	goto az
i:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = aF
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(W))) = u
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = U
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 12
	goto h
aA:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	V = c2
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn10739(m, u)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aF = 0
		goto i
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	c6 = Fn10743(m, u, T, U)
	a = m.M
	b = m.StepsLeft
	aE = 1
	c7 = m.G1
	if c7 == aE {
		aF = aE
		goto i
	}
	goto aF
D:
	m.StepsLeft = b
	return d
}
func Fn8876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, aS, aT, aU, aV, aW, j, aX, aY, aZ, a0, a1, t, u, ad, ae int32
	var k, a2, a3, a4, a5, a6, a7, a8, l, a9, ba, S, d, e, bb, af int32
	var bc, bd, v, be, w, bf, bg, ag, x, y, bh, T, bi, bj, bk, bl int32
	var bm, f, bn, bo, bp, bq, br, bs, U, z, A, B, ah, ai, bt, bu int32
	var bv, bw, bx, by, bz, V, bA, bB, W, aj, bC, bD, bE, C, D, X int32
	var bF, ak, al, bG, bH, c, bI, bJ, am, E, F, Y, bK, an, ao, ap int32
	var bL, aq, ar, as, at, bM, au, bN, bO, av, aw, ax, ay, bP, bQ, bR int32
	var bS, bT, bU, g, bV, bW, bX, az, aA, bY, n, bZ, b0, b1, b2, G int32
	var H, I, b3, b4, b5, aB, aC, J, aD, aE, b6, Z, b7, o, b8, b9 int32
	var ca, cb, cc, p, cd, ce, cf, cg, ch, h, aF, aG, aH, aI, ci, cj int32
	var ck, cl, cm, cn, co, aJ, cp, cq, i, aK, cr, aa, q, ab, K, cs int32
	var aL, aM, ct, cu, aN, cv, aO, cw, cx, cy, ac, cz, cA, cB, cC, cD int32
	var cE, r, cF, cG, cH, aP, cI, aQ, cJ, aR, L, N, O, P, Q, cK int32
	var cL, cM, cN, cO, cP, s, cQ, cR, cS int32
	R = 0
	aS = m.G1
	if aS == 2 {
		goto h
	}
	t = l0
	u = l1
	ad = l2
	ae = R
	k = R
i:
	a2 = m.G1
	if a2 == 2 {
		goto j
	}
	l = R
k:
	a9 = m.G1
	if a9 == 0 {
		goto l
	}
	d = ad
	e = ae
m:
	bb = m.G1
	af = 0
	if base.B2i32(bb == af)|base.B2i32(l == af) != 0 {
		goto n
	}
	v = u
o:
	be = m.G1
	if be != 0 {
		goto p
	}
	w = base.B2i32(v != 2)
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	x = w
	y = v
s:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	n = y
u:
	bZ = m.G1
	if bZ == 0 {
		goto v
	}
	G = x
	H = e
	I = k
w:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
	aB = G
y:
	aC = aB
	J = n
	aD = H
	aE = I
z:
	b6 = m.G1
	if b6 != 0 {
		goto A
	}
	Z = J + 20
B:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
	aQ = J
D:
	cJ = m.G1
	if cJ == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 20
	aW = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = aX
	u = a1
	ad = aY
	ae = aZ
	k = a0
	goto i
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = Q
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = P
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 20
	m.StepsLeft = b
	return 0
j:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	l = a8
	goto k
l:
	ba = m.G0
	S = ba - 32
	m.G0 = S
	d = S
	e = S + 12
	goto m
n:
	m.StepsLeft = b - 1
	bc = Fn8917(m, t, u, e)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		L = t
		N = u
		O = e
		P = k
		Q = 0
		goto a
	}
	v = bc
	goto o
p:
	w = t
	goto q
r:
	if w != 0 {
		aC = w
		J = v
		aD = e
		aE = k
		goto z
	}
	bg = *(*int32)(unsafe.Add(a, _consts[60]))
	ag = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ag
	x = ag
	y = bg
	goto s
t:
	T = 0
	bi = m.G1
	if bi == 2 {
		goto F
	}
	U = x
	z = y
	A = 6
	B = 424
	ah = T
	ai = T
G:
	bt = m.G1
	if bt == 2 {
		goto H
	}
	V = T
I:
	bA = m.G1
	if bA == 0 {
		goto J
	}
	C = U
	D = ah
	X = ai
K:
	bF = m.G1
	ak = 0
	if base.B2i32(bF == ak)|base.B2i32(V == ak) != 0 {
		goto L
	}
	c = C
M:
	bI = m.G1
	bJ = m.G1
	if bJ != 0 {
		goto N
	}
	am = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if c&3 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E&31 != 26 {
		goto b
	}
	if E&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E & -131078
	ao = E
	ap = am
O:
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	aq = ao
	ar = ap
	as = base.B2i32(bL&64 == 0)
P:
	if as != 0 {
		goto Q
	}
	at = 1
R:
	if at != 0 {
		goto S
	}
T:
	bO = m.G1
	if bO == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = 1
	bY = m.G1
	if bY == aA {
		L = x
		N = y
		O = e
		P = k
		Q = aA
		goto a
	}
	n = az
	goto u
F:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 24
	bm = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	br = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = bn
	z = bs
	A = bo
	B = bp
	ah = bq
	ai = br
	goto G
d:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ay
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = X
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 24
	az = 0
	goto c
H:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	V = bz
	goto I
J:
	bB = m.G0
	W = bB - 16
	m.G0 = W
	aj = 12
	bC = *(*int32)(unsafe.Add(a, uint32(U+28)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+aj)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+328)))
	C = bE
	D = W
	X = W + aj
	goto K
L:
	al = 1
	m.StepsLeft = b - 1
	bG = Fn5662(m, C, z, A, al, B, X)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == al {
		av = C
		aw = A
		ax = B
		ay = 0
		goto d
	}
	c = bG
	goto M
N:
	aq = A
	ar = B
	as = z
	goto P
b:
	F = int32(uint32(am-12) >> 2)
	Y = 127
	bK = base.B2i32(uint32(F) < uint32(Y))
	if uint32(F) < uint32(Y) {
		goto V
	}
	an = Y
W:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = an<<19 | 1610612736
	ao = bK
	ap = F
	goto O
V:
	an = F
	goto W
Q:
	at = bI
	goto R
S:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(V == 1) != 0 {
		goto X
	}
Y:
	goto T
X:
	m.StepsLeft = b - 1
	Fn5663(m, c)
	a = m.M
	b = m.StepsLeft
	au = 1
	bN = m.G1
	if bN == au {
		av = c
		aw = aq
		ax = ar
		ay = au
		goto d
	}
	goto Y
U:
	m.G0 = D + 16
	az = c
	goto c
v:
	base.MemoryFill(m, n+12, int32(0), int32(408))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = b2
	H = b0
	I = b1
	goto w
x:
	m.StepsLeft = b - 1
	b4 = Fn8918(m, n, G, H, I)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		L = G
		N = n
		O = H
		P = I
		Q = 2
		goto a
	}
	aB = b4
	goto y
A:
	Z = aC
	goto B
C:
	o = 0
	b8 = m.G1
	if b8 == 2 {
		goto Z
	}
	h = Z
	aF = o
	aG = o
	aH = o
	aI = o
aa:
	ci = m.G1
	if ci == 2 {
		goto ab
	}
	aJ = o
ac:
	cp = m.G1
	if cp == 0 {
		goto ad
	}
	aa = aF
	q = aG
	ab = aH
	K = aI
ae:
	cs = m.G1
	aL = 0
	if base.B2i32(cs == aL)|base.B2i32(aJ == aL) != 0 {
		goto af
	}
	aN = K
ag:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cI = m.G1
	if cI == 1 {
		L = Z
		N = J
		O = aD
		P = aE
		Q = 3
		goto a
	}
	aQ = aP
	goto D
Z:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 20
	cc = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(p)+16))
	h = cd
	aF = ch
	aG = ce
	aH = cf
	aI = cg
	goto aa
ai:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aM
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aa
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
	aP = 0
	goto e
ab:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aJ = co
	goto ac
ad:
	cq = m.G0
	i = cq - 16
	m.G0 = i
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aK
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cr
	aa = i + 8
	q = i
	ab = aK
	K = i + 12
	goto ae
af:
	aM = 0
	m.StepsLeft = b - 1
	ct = Fn9030(m, h, -1, aM, K, aa)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto ai
	}
	aN = ct
	goto ag
ah:
	if aN != 0 {
		ac = ab
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aO < 0 {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if cw == cx+cy {
		goto g
	}
	ac = 0
f:
	m.G0 = q + 16
	aP = ac
	goto e
g:
	ac = base.B2i32(aO != -1)
	goto f
E:
	m.G0 = d + 32
	if aQ != 0 {
		goto aj
	}
	aR = 0
ak:
	m.StepsLeft = b
	return aR
aj:
	aR = 6
	goto ak
}
func Fn8981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, G, H, I, J, K, e, L, N, O, P, Q, d, c, f, v int32
	var k, R, S, T, U, V, W, X, w, Y, Z, l, aa, ab, n, ac int32
	var x, ad, ae, y, af, ag, z, A, B, o, p, q, r, C, D, E int32
	var s, ah, h, t, u, ai, aj, ak, F, i, al, am, an, ao, ap, aq int32
	var ar, as, g, at, au, av int32
	_ = ah
	j = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	d = l0
	c = l1
	f = l2
	v = j
	k = j
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	w = j
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	l = v
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	n = l
j:
	ac = m.G1
	x = 0
	if base.B2i32(ac == x)|base.B2i32(w == x) != 0 {
		goto k
	}
	y = d
l:
	af = m.G1
	if af == 0 {
		goto m
	}
a:
	ag = m.G1
	if ag == 0 {
		goto n
	}
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	F = k
q:
	i = F
b:
	al = m.G1
	if al == 0 {
		goto r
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
	e = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = L
	c = Q
	f = N
	v = O
	k = P
	goto d
s:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 20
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
	w = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = base.B2i32(1 < Z)
	goto h
i:
	if l != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+24)))
	n = ab
	goto j
k:
	m.StepsLeft = b - 1
	ad = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto s
	}
	y = ad
	goto l
m:
	if 255 < uint32(c) {
		goto a
	}
	if y < 2 {
		goto o
	}
	goto a
n:
	z = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if z == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = A + 4
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p != 0 {
		goto u
	}
	u = o
v:
	if uint32(p) <= uint32(u) {
		i = o
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B+u<<3)))
	i = base.B2i32(uint32(ai) <= uint32(c))
	goto b
t:
	i = 0
	goto b
u:
	q = o
	r = p
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = q + r
	D = 1
	E = int32(uint32(C) >> (uint(D) % 32))
	s = *(*int32)(unsafe.Add(a, uint32(B+(C<<2|4))))
	ah = base.B2i32(uint32(s) < uint32(c))
	if uint32(s) < uint32(c) {
		goto x
	}
	h = q
y:
	if uint32(s) < uint32(c) {
		goto z
	}
	t = E
A:
	if uint32(h) < uint32(t) {
		q = h
		r = t
		goto w
	}
	u = h
	goto v
x:
	h = E + D
	goto y
z:
	t = r
	goto A
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(c)>>3)+8))))
	F = int32(uint32(ak)>>(uint(c&7)%32)) & 1
	goto q
r:
	am = *(*int32)(unsafe.Add(a, uint32(f+4)))
	m.StepsLeft = b
	return i ^ am&1
}
func Fn9112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, an, ao, ap, aq, ar, d, as, at, au, av, aw, ax, ay, az, j int32
	var v, q, k, H, I, J, K, aA, aB, aC, aD, aE, aF, aG, L, aH int32
	var N, O, w, r, s, l, P, Q, R, aI, S, aJ, T, aK, t, n int32
	var x, U, aL, aM, aN, V, W, X, Y, aO, y, aP, aQ, aR, Z, aS int32
	var aa, i, aT, aU, aV, aW, aX, f, aY, aZ, a0, a1, a2, a3, a4, c int32
	var u, o, ab, ac, ad, ae, a5, a6, a7, a8, a9, ba, bb, z, bc, bd int32
	var A, be, bf, bg, B, p, C, D, bh, af, bi, bj, bk, bl, bm, E int32
	var F, G, bn, ag, bo, bp, ah, ai, aj, ak, bq, br, bs, bt, bu, bv int32
	var g, bw, bx, by, bz, bA, al, am, bB, bC, bD, bE, bF, bG, bH, e int32
	var bI, bJ, bK int32
	h = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	j = l0
	v = l1
	q = l2
	k = l3
	H = h
	I = h
	J = h
	K = h
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	L = h
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	w = H
	r = J
	s = K
k:
	l = q
	P = k
	Q = I
	R = h
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = m.G1
	if aI == 0 {
		goto m
	}
	t = l
	n = P
	x = Q
	U = R
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
p:
	aS = m.G1
	aa = 0
	if base.B2i32(aS == aa)|base.B2i32(L == aa) != 0 {
		goto q
	}
a:
	bA = m.G1
	if bA == 0 {
		goto r
	}
b:
	m.StepsLeft = b
	return
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 32
	ar = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+24))
	az = *(*int32)(unsafe.Add(a, uint32(d)+28))
	j = as
	v = at
	q = au
	k = av
	H = az
	I = ax
	J = aw
	K = ay
	goto g
s:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = w
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 32
	m.StepsLeft = b
	return
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	L = aG
	goto i
j:
	if k < q {
		goto b
	}
	if 255 < q {
		goto b
	}
	N = 255
	if N <= k {
		goto t
	}
	O = k
u:
	w = j + 12
	r = j + 116
	s = O
	goto k
t:
	O = N
	goto u
m:
	S = int32(1) << (uint(l&7) % 32)
	aJ = base.I32_div_s(l, int32(8))
	T = aJ + v
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	t = T
	n = l
	x = S
	U = base.B2i32(S&aK == 0)
	goto n
o:
	if U != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[61]))
	if aM == 4323 {
		goto a
	}
	aN = m.G0
	V = *(*int32)(unsafe.Add(a, _consts[37]))
	if V != 0 {
		y = V
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(aN-16)+12)) = W
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(W+28)))
	if Y == X {
		y = X
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	y = aO
c:
	aP = *(*int32)(unsafe.Add(a, uint32(y+312)))
	if aP&-3 == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+11))))
	if aR&4 == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if Z&67108864 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Z | 67108864
	goto p
q:
	i = 0
	aT = m.G1
	if aT == 2 {
		goto v
	}
	c = j
	u = 25274961
	o = i
	ab = i
	ac = i
	ad = i
	ae = i
w:
	a5 = m.G1
	if a5 == 2 {
		goto x
	}
	z = i
y:
	bc = m.G1
	if bc == 0 {
		goto z
	}
	B = ab
	p = ac
	C = ad
	D = ae
A:
	bh = m.G1
	af = 0
	if base.B2i32(bh == af)|base.B2i32(z == af) != 0 {
		goto B
	}
C:
	bj = m.G1
	if bj == 0 {
		goto D
	}
	E = c
	F = u
	G = o
E:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(z == 1) != 0 {
		goto F
	}
G:
	bp = m.G1
	if bp == 0 {
		goto H
	}
d:
	bz = m.G1
	if bz == 1 {
		goto s
	}
	goto a
v:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 28
	aX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	c = aY
	u = aZ
	o = a0
	ab = a4
	ac = a1
	ad = a2
	ae = a3
	goto w
e:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ak
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = B
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 28
	goto d
x:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	z = bb
	goto y
z:
	bd = m.G0
	A = bd - 272
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+268)) = o
	be = *(*int32)(unsafe.Add(a, uint32(c+32)))
	bf = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bg = *(*int32)(unsafe.Add(a, uint32(c+36)))
	B = bg
	p = A
	C = bf
	D = be
	goto A
B:
	m.StepsLeft = b - 1
	Fn9028(m, p, 256, C, D, B, u, o)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		ah = c
		ai = u
		aj = o
		ak = 0
		goto e
	}
	goto C
D:
	bk = *(*int32)(unsafe.Add(a, uint32(c+128)))
	bl = *(*int32)(unsafe.Add(a, uint32(c+120)))
	bm = *(*int32)(unsafe.Add(a, uint32(c+124)))
	E = bm
	F = bk
	G = bl
	goto E
F:
	m.StepsLeft = b - 1
	Fn8793(m, F, G, E, p)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bo = m.G1
	if bo == ag {
		ah = E
		ai = F
		aj = G
		ak = ag
		goto e
	}
	goto G
H:
	m.G0 = p + 272
	goto d
r:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	am = x | al
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(am)
	bB = base.B2i32(n < s)
	if n < s {
		l = n + 1
		P = bB
		Q = am
		R = al
		goto l
	}
	goto b
	goto b
}
func Fn9221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, S, T, U, V, W, d, X, Y, Z, aa, ab, ac, w, x, c int32
	var g, I, h, ad, ae, af, ag, ah, ai, aj, l, ak, e, al, am, J int32
	var K, y, n, i, an, o, z, A, ao, L, ap, aq, N, ar, O, as int32
	var B, at, p, q, r, au, av, s, aw, ax, P, ay, Q, R, C, az int32
	var j, t, u, v, aA, aB, aC, D, E, F, G, H, aD, aE, aF, aG int32
	var aH, aI, f, aJ, aK, aL int32
	k = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	w = l0
	x = l1
	c = l2
	g = k
	I = k
	h = k
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	l = k
f:
	ak = m.G1
	if ak != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	y = g
	n = e
	i = h
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	A = y
l:
	ao = m.G1
	L = 0
	if base.B2i32(ao == L)|base.B2i32(l == L) != 0 {
		goto m
	}
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	N = A
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
	p = c
	q = N
	r = n
r:
	au = m.G1
	if au == 0 {
		goto s
	}
	s = p
t:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	Q = q
v:
	R = s
	C = Q
w:
	az = m.G1
	if az == 0 {
		goto x
	}
	j = R
	t = C
	u = r
	v = i
a:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
z:
	aC = m.G1
	if aC == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 24
	W = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = X
	x = ac
	c = Y
	g = aa
	I = Z
	h = ab
	goto d
b:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = H
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 24
	m.StepsLeft = b
	return 0
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	l = aj
	goto f
g:
	e = I
	goto h
i:
	if e != 0 {
		j = c
		t = g
		u = e
		v = h
		goto a
	}
	if c&3 != 0 {
		j = c
		t = g
		u = e
		v = h
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		j = c
		t = g
		u = e
		v = h
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+16)))
	K = J & -2
	y = K
	n = K
	i = J
	goto j
k:
	o = y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 27874060 {
		N = o
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if z != 0 {
		o = z
		goto B
	}
	A = z
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, n, 27874060)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		D = c
		E = A
		F = n
		G = i
		H = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	O = c + 20
	if i&1 == 0 {
		goto C
	}
	B = O
D:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(B+8))))
	p = B
	q = 2
	r = base.B2i32(at != 1)
	goto r
C:
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	B = as
	goto D
s:
	if r != 0 {
		R = p
		C = q
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	s = av
	goto t
u:
	m.StepsLeft = b - 1
	ax = Fn4903(m, s, w, x)
	a = m.M
	b = m.StepsLeft
	P = 1
	ay = m.G1
	if ay == P {
		D = s
		E = q
		F = r
		G = i
		H = P
		goto b
	}
	Q = ax
	goto v
x:
	m.StepsLeft = b
	return C
y:
	m.StepsLeft = b - 1
	Fn5140(m, j, 25185666)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		D = j
		E = t
		F = u
		G = v
		H = 2
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9321(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, L, N, O, P, Q, t, R, S, T, c, A, e, U, V, W int32
	var X, Y, Z, aa, f, ab, B, u, d, ac, C, D, E, j, g, ad int32
	var v, F, ae, G, af, ag, ah, H, ai, I, aj, k, ak, al, J, am int32
	var w, an, K, x, y, ao, ap, l, aq, ar, as, h, n, o, at, au int32
	var av, p, q, r, s, aw, ax, ay, az, aA, aB, z, aC, aD, aE int32
	i = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	c = l0
	A = i
	e = i
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	f = i
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	u = i
	d = A
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	E = u
	j = d
	g = e
j:
	ad = m.G1
	if ad == 0 {
		goto k
	}
l:
	ae = m.G1
	G = 0
	if base.B2i32(ae == G)|base.B2i32(f == G) != 0 {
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
	k = j
r:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	w = c
t:
	an = m.G1
	if an == 0 {
		goto u
	}
	K = w
	x = k
	y = g
v:
	ao = m.G1
	if ao == 0 {
		goto w
	}
	l = K
x:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
z:
	as = m.G1
	if as == 0 {
		goto A
	}
	h = l
	n = x
	o = y
b:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	av = m.G1
	if av == 0 {
		goto D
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
	t = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	S = *(*int32)(unsafe.Add(a, uint32(t)+4))
	T = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = R
	A = S
	e = T
	goto d
a:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = s
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = r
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
	f = aa
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	u = B
	d = base.B2i32(33554432 <= uint32(B))
	goto h
i:
	if d != 0 {
		K = c
		x = d
		y = e
		goto v
	}
	if c == 0 {
		h = c
		n = d
		o = e
		goto b
	}
	if c&3 != 0 {
		h = c
		n = d
		o = e
		goto b
	}
	if u&31 != 12 {
		h = c
		n = d
		o = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	j = D
	g = C
	goto j
k:
	v = E
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 27874188 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if F != 0 {
		v = F
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, j, 27874188)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		p = c
		q = j
		r = g
		s = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	H = c + 20
	if g&1 != 0 {
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ai
G:
	aj = *(*int32)(unsafe.Add(a, uint32(I+8)))
	k = aj
	goto r
F:
	I = H
	goto G
s:
	m.StepsLeft = b - 1
	al = Fn9343(m, c, k)
	a = m.M
	b = m.StepsLeft
	J = 1
	am = m.G1
	if am == J {
		p = c
		q = k
		r = g
		s = J
		goto a
	}
	w = al
	goto t
u:
	m.StepsLeft = b
	return w
w:
	ap = *(*int32)(unsafe.Add(a, _consts[62]))
	l = ap
	goto x
y:
	m.StepsLeft = b - 1
	Fn5099(m, l, 25231713, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		p = l
		q = x
		r = y
		s = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn5140(m, h, 25185429)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		p = h
		q = n
		r = o
		s = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9369(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, T, U, V, W, X, e, Y, Z, aa, ab, ac, ad, d, o, H int32
	var I, i, j, ae, af, ag, ah, ai, aj, ak, p, al, J, c, f, am int32
	var an, K, L, x, k, l, ao, q, y, z, ap, N, aq, ar, O, as int32
	var P, at, Q, r, s, au, av, R, aw, A, ax, S, t, n, u, v int32
	var w, ay, az, aA, B, C, D, E, F, G, aB, aC, aD, aE, aF, aG int32
	var g, aH, aI, aJ int32
	h = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	d = l0
	o = l1
	H = h
	I = h
	i = h
	j = h
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	p = h
f:
	al = m.G1
	if al == 0 {
		goto g
	}
	c = H
	f = I
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	x = f
	k = i
	l = j
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	z = x
l:
	ap = m.G1
	N = 0
	if base.B2i32(ap == N)|base.B2i32(p == N) != 0 {
		goto m
	}
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	O = z
p:
	as = m.G1
	if as == 0 {
		goto q
	}
	r = c
	s = O
r:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
	A = d
t:
	ax = m.G1
	if ax == 0 {
		goto u
	}
	t = A
	n = r
	u = s
	v = k
	w = l
a:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(p == 2) != 0 {
		goto v
	}
w:
	aA = m.G1
	if aA == 0 {
		goto x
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
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = Y
	o = ad
	H = Z
	I = aa
	i = ab
	j = ac
	goto d
b:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = G
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = F
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 24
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
	p = ak
	goto f
g:
	J = *(*int32)(unsafe.Add(a, uint32(o+4)))
	c = J
	f = base.B2i32(J == 0)
	goto h
i:
	if f != 0 {
		t = d
		n = c
		u = f
		v = i
		w = j
		goto a
	}
	if c&3 != 0 {
		t = d
		n = c
		u = f
		v = i
		w = j
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&31 != 12 {
		t = d
		n = c
		u = f
		v = i
		w = j
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+16)))
	L = K & -2
	x = L
	k = K
	l = L
	goto j
k:
	q = x
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 27874188 {
		O = q
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if y != 0 {
		q = y
		goto y
	}
	z = y
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, l, 27874188)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		B = d
		C = c
		D = z
		E = k
		F = l
		G = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	P = c + 20
	if k&1 != 0 {
		goto z
	}
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = at
A:
	r = Q
	s = 0
	goto r
z:
	Q = P
	goto A
s:
	m.StepsLeft = b - 1
	av = Fn9511(m, r, d)
	a = m.M
	b = m.StepsLeft
	R = 1
	aw = m.G1
	if aw == R {
		B = d
		C = r
		D = s
		E = k
		F = l
		G = R
		goto b
	}
	A = av
	goto t
u:
	if A != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	S = 1
C:
	m.StepsLeft = b
	return S
B:
	S = s
	goto C
v:
	m.StepsLeft = b - 1
	Fn5140(m, n, 25185429)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		B = t
		C = n
		D = u
		E = v
		F = w
		G = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aJ, aK, aL, aM, aN, e, aO, aP, aQ, aR, aS, aT, c, J, K int32
	var aa, ab, L, aU, aV, aW, aX, aY, aZ, a0, i, a1, ac, ad, N, j int32
	var a2, ae, k, a3, a4, a5, a6, a7, l, a8, a9, ba, bb, bc, w, af int32
	var ag, ah, ai, bd, be, bf, bg, bh, bi, bj, x, bk, bl, aj, ak, al int32
	var O, bm, bn, n, o, p, y, bo, am, z, bp, an, bq, br, q, bs int32
	var ao, f, ap, bt, aq, A, bu, bv, ar, bw, g, bx, P, by, B, bz int32
	var bA, Q, bB, bC, as, bD, R, S, T, U, bE, bF, bG, bH, bI, bJ int32
	var r, bK, bL, bM, at, bN, d, bO, s, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, au, bY, bZ, t, u, b0, b1, b2, b3, b4, b5, b6, V, b7 int32
	var av, b8, aw, ax, b9, ca, W, cb, C, cc, cd, X, ce, cf, ay, cg int32
	var az, ch, aA, aB, aC, ci, cj, ck, cl, cm, cn, aD, co, cp, cq, Y int32
	var aE, cr, aF, aG, cs, aH, ct, cu, aI, D, cv, cw, cx, E, cy, cz int32
	var cA, Z, cB, cC, cD, F, G, H, I, cE, cF, cG, cH, cI, cJ, h int32
	var cK, cL, cM int32
	v = 0
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	c = l0
	J = l1
	K = l2
	aa = v
	ab = v
	L = v
h:
	aU = m.G1
	if aU == 2 {
		goto i
	}
	i = v
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	N = aa
	j = ab
l:
	a2 = m.G1
	ae = 0
	if base.B2i32(a2 == ae)|base.B2i32(i == ae) != 0 {
		goto m
	}
	d = N
n:
	bO = m.G1
	if bO != 0 {
		goto o
	}
	s = base.B2i32(c == 0)
p:
	bP = m.G1
	if bP == 0 {
		goto q
	}
r:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	aF = c
t:
	aG = aF
u:
	cs = m.G1
	if cs == 0 {
		goto v
	}
	D = aG
w:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	cx = m.G1
	if cx == 0 {
		goto z
	}
	E = D
d:
	cy = m.G1
	if cy == 0 {
		goto A
	}
	Z = E
B:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	cD = m.G1
	if cD == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aO
	J = aT
	K = aP
	aa = aQ
	ab = aR
	L = aS
	goto h
a:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = I
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = H
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 24
	m.StepsLeft = b
	return 0
i:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	i = a0
	goto j
k:
	ac = m.G0
	ad = ac - 16
	m.G0 = ad
	N = ac
	j = ad
	goto l
m:
	k = 0
	a3 = m.G1
	if a3 == 2 {
		goto F
	}
	w = 120
	af = k
	ag = k
	ah = k
	ai = k
G:
	bd = m.G1
	if bd == 2 {
		goto H
	}
	x = k
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	n = af
	o = ag
	p = ah
	y = ai
K:
	bo = m.G1
	if bo == 0 {
		goto L
	}
	z = w
M:
	bp = m.G1
	an = 0
	if base.B2i32(bp == an)|base.B2i32(x == an) != 0 {
		goto N
	}
	q = n
O:
	bs = m.G1
	if bs == 0 {
		goto P
	}
	f = z
	ap = q
Q:
	bt = m.G1
	if bt == 0 {
		goto R
	}
	A = ap
S:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(x == 1) != 0 {
		goto T
	}
	g = A
U:
	bx = m.G1
	if bx == 0 {
		goto V
	}
	P = o
W:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(x == 2) != 0 {
		goto X
	}
	Q = f
Y:
	bB = m.G1
	if bB == 0 {
		goto Z
	}
aa:
	as = g
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bN = m.G1
	if bN == 1 {
		F = c
		G = N
		H = L
		I = 0
		goto a
	}
	d = at
	goto n
F:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	w = a8
	af = bc
	ag = a9
	ah = ba
	ai = bb
	goto G
b:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = U
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = y
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	at = 0
	goto e
H:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	x = bj
	goto I
J:
	bl = m.G0
	aj = bl - 16
	m.G0 = aj
	ak = w + 17
	al = 24
	if uint32(al) < uint32(ak) {
		goto ad
	}
	O = al
ae:
	m.StepsLeft = b - 1
	bm = Fn5818(m, O)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, _consts[8]))
	n = base.B2i32(bm == 0)
	o = O
	p = aj
	y = bn
	goto K
ad:
	O = ak
	goto ae
L:
	if n != 0 {
		f = w
		ap = n
		goto Q
	}
	m.StepsLeft = b - 1
	am = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = am
	z = am
	goto M
N:
	m.StepsLeft = b - 1
	bq = Fn5664(m, z, y, 5, o)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		R = z
		S = n
		T = o
		U = 0
		goto b
	}
	q = bq
	goto O
P:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(q+16))) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(q+12))) = ao
	as = q
	goto ab
R:
	m.StepsLeft = b - 1
	aq = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aq
	A = aq
	goto S
T:
	m.StepsLeft = b - 1
	bv = Fn5664(m, A, y, 8197, 24)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bw = m.G1
	if bw == ar {
		R = f
		S = A
		T = o
		U = ar
		goto b
	}
	g = bv
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = f
	*(*int64)(unsafe.Add(a, uint32(g+12))) = 0
	P = g + 16
	goto W
X:
	B = 1
	m.StepsLeft = b - 1
	bz = Fn5866(m, B, f, B, B)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == B {
		R = f
		S = g
		T = P
		U = 2
		goto b
	}
	Q = bz
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bC)
	goto aa
ac:
	m.G0 = p + 16
	at = as
	goto e
o:
	s = L
	goto p
q:
	if s != 0 {
		aG = c
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bQ != 1 {
		E = c
		goto d
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	if bR&1 != 0 {
		E = c
		goto d
	}
	goto r
s:
	bT = m.G1
	if bT == 2 {
		goto af
	}
	t = d
	u = c
ag:
	b0 = m.G1
	if b0 == 2 {
		goto ah
	}
	V = 0
ai:
	b7 = m.G1
	if u != 0 {
		goto aj
	}
	av = 1
ak:
	if av != 0 {
		goto al
	}
	C = t
am:
	cc = m.G1
	if cc == 0 {
		goto an
	}
	X = u
ao:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(V == 1) != 0 {
		goto ap
	}
	az = C
aq:
	ch = m.G1
	if ch == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aE = 1
	cr = m.G1
	if cr == aE {
		F = c
		G = d
		H = s
		I = aE
		goto a
	}
	aF = Y
	goto t
af:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 8
	bX = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(au)))
	bZ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	t = bY
	u = bZ
	goto ag
f:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aC
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	Y = 0
	goto c
ah:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	V = b6
	goto ai
aj:
	av = b7
	goto ak
al:
	b8 = m.G1
	aw = 0
	if base.B2i32(b8 == aw)|base.B2i32(V == aw) != 0 {
		goto as
	}
	W = t
at:
	cb = m.G1
	if cb == 0 {
		goto au
	}
	C = W
	goto am
as:
	ax = 0
	m.StepsLeft = b - 1
	b9 = Fn4656(m, t, ax)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		aA = t
		aB = u
		aC = ax
		goto f
	}
	W = b9
	goto at
au:
	Y = W
	goto c
an:
	cd = *(*int32)(unsafe.Add(a, uint32(u+68)))
	X = cd & 16777215
	goto ao
ap:
	m.StepsLeft = b - 1
	cf = Fn4656(m, C, X)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cg = m.G1
	if cg == ay {
		aA = C
		aB = X
		aC = ay
		goto f
	}
	az = cf
	goto aq
ar:
	Y = az
	goto c
v:
	aH = d + 16
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ct&32 != 0 {
		goto av
	}
	aI = aH
aw:
	D = aI
	goto w
av:
	cu = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cu
	goto aw
x:
	m.StepsLeft = b - 1
	Fn9443(m, d, D, J, K)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		F = D
		G = d
		H = s
		I = 2
		goto a
	}
	goto y
z:
	m.G0 = j + 16
	m.StepsLeft = b
	return d
A:
	cz = *(*int32)(unsafe.Add(a, uint32(E+4)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cz
	cA = *(*int32)(unsafe.Add(a, _consts[63]))
	Z = cA
	goto B
C:
	m.StepsLeft = b - 1
	Fn5099(m, Z, 25206289, j)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		F = Z
		G = d
		H = s
		I = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9598(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ae, af, ag, ah, ai, h, aj, ak, al, am, an, c, I, J, u int32
	var v, ao, ap, aq, ar, as, at, au, j, av, K, k, l, aw, L, ax int32
	var N, w, ay, az, aA, aB, aC, aD, aE, d, aF, aG, aH, aI, aJ, aK int32
	var aL, n, aM, O, x, P, aN, aO, Q, aP, aQ, R, aR, aS, aT, y int32
	var aU, aV, aW, aX, aY, S, aZ, a0, a1, a2, a3, a4, a5, e, a6, o int32
	var z, p, q, a7, T, U, r, s, a8, V, a9, ba, W, bb, X, t int32
	var bc, Y, Z, bd, be, A, aa, bf, ab, ac, B, C, bg, bh, bi, bj int32
	var ad, f, bk, D, E, F, G, H, bl, bm, bn, bo, bp, bq, i, br int32
	var bs, bt int32
	g = 0
	ae = m.G1
	if ae == 2 {
		goto g
	}
	c = l0
	I = g
	J = g
	u = g
	v = g
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	j = g
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	k = I
	l = J
l:
	aw = m.G1
	if l != 0 {
		goto m
	}
	L = 1
n:
	if L == 0 {
		f = k
		goto a
	}
	ax = m.G1
	N = 0
	if base.B2i32(ax == N)|base.B2i32(j == N) != 0 {
		goto o
	}
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
	o = k
	z = l
	p = u
	q = v
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	r = o
	s = z
t:
	a8 = m.G1
	if s != 0 {
		goto u
	}
	V = 1
v:
	if V != 0 {
		goto w
	}
	t = r
x:
	bc = m.G1
	if bc == 0 {
		goto y
	}
	ab = t
	ac = s
z:
	B = ab
	C = ac
A:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
C:
	bi = m.G1
	if bi == 0 {
		goto D
	}
	ad = B
E:
	f = ad
a:
	bk = m.G1
	if bk == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
g:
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
	c = aj
	I = an
	J = ak
	u = al
	v = am
	goto h
c:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = H
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = G
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 20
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
	j = au
	goto j
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	k = K
	l = base.B2i32(K&1074288640 == 0)
	goto l
m:
	L = aw
	goto n
o:
	w = 0
	ay = m.G1
	if ay == 2 {
		goto H
	}
	d = c
I:
	aF = m.G1
	if aF == 2 {
		goto J
	}
	n = w
K:
	aM = m.G1
	if aM == 0 {
		goto L
	}
	x = w
	P = w
M:
	aN = m.G1
	if aN == 0 {
		goto N
	}
O:
	aO = m.G1
	Q = 0
	if base.B2i32(aO == Q)|base.B2i32(n == Q) != 0 {
		goto P
	}
b:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(n == 1) != 0 {
		goto Q
	}
R:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(n == 2) != 0 {
		goto S
	}
d:
	a4 = m.G1
	if a4 == 1 {
		D = k
		E = l
		F = u
		G = v
		H = 0
		goto c
	}
	goto p
H:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	d = aE
	goto I
e:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = y
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + S
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = d
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + S
	goto d
J:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	n = aL
	goto K
L:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O&542720 == 0 {
		goto d
	}
	x = O
	P = base.B2i32(d == 0)
	goto M
N:
	if P != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	if x&16415 != 16389 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x & -16411
	goto O
P:
	m.StepsLeft = b - 1
	Fn5245(m, d)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		y = 0
		goto e
	}
	goto b
Q:
	m.StepsLeft = b - 1
	Fn9638(m, d)
	a = m.M
	b = m.StepsLeft
	R = 1
	aR = m.G1
	if aR == R {
		y = R
		goto e
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn9639(m, d)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		y = 2
		goto e
	}
	goto d
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e&8192 == 0 {
		f = e
		goto a
	}
	if c == 0 {
		f = e
		goto a
	}
	if c&3 != 0 {
		f = e
		goto a
	}
	if e&1073745920 == 0 {
		f = e
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	o = e
	z = 1
	p = a6
	q = base.B2i32(uint32(e&532676608) < 12582912)
	goto r
s:
	if q != 0 {
		B = o
		C = z
		goto A
	}
	T = 127
	U = int32(uint32(o)>>22) & T
	r = U
	s = base.B2i32(U != T)
	goto t
u:
	V = a8
	goto v
w:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(j == 1) != 0 {
		goto T
	}
	X = r
U:
	t = X
	goto x
T:
	m.StepsLeft = b - 1
	ba = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	W = 1
	bb = m.G1
	if bb == W {
		D = r
		E = s
		F = p
		G = q
		H = W
		goto c
	}
	X = ba
	goto U
y:
	Y = 0
	if t < Y {
		A = Y
		goto f
	}
	Z = t & 16777215
	bd = *(*int32)(unsafe.Add(a, _consts[64]))
	if bd <= Z {
		A = 0
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(Z<<4)+uint32(_consts[65])))
	A = be
f:
	aa = A + 12
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aa
	ac = bf
	goto z
B:
	m.StepsLeft = b - 1
	Fn9544(m, c, p, 0, C)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		D = B
		E = C
		F = p
		G = q
		H = 2
		goto c
	}
	goto C
D:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = bj
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = f & -3145729
	goto G
}
func Fn9665(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, E, F, G, H, I, k, J, K, L, N, c, e, s, t, O int32
	var P, Q, R, S, T, U, u, V, v, p, f, q, W, X, l, n int32
	var w, x, h, Y, r, y, Z, z, A, aa, B, C, ab, ac, ad, ae int32
	var af, d, i, ag, D, ah, j, ai, aj, ak, al, am, an, ao, o, ap int32
	var aq, ar int32
	g = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	c = l0
	e = l1
	s = g
	t = g
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	u = g
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	p = g
	f = s
	q = g
i:
	W = m.G1
	if W == 0 {
		goto j
	}
	w = p
	x = q
	h = t
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
m:
	aa = m.G1
	B = 0
	if base.B2i32(aa == B)|base.B2i32(u == B) != 0 {
		goto n
	}
o:
	ac = m.G1
	if ac == 0 {
		goto p
	}
c:
	ae = m.G1
	if ae == 0 {
		goto q
	}
	d = f
	i = h
a:
	ag = m.G1
	if ag == 0 {
		goto r
	}
	j = d
b:
	ai = m.G1
	if ai == 0 {
		goto s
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
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = J
	e = N
	s = K
	t = L
	goto e
t:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = C
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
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
	u = U
	goto g
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	p = v & 8192
	f = c + 16
	q = v
	goto i
j:
	if p == 0 {
		goto u
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+12)))
	n = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if c == 0 {
		goto v
	}
	if c&3 != 0 {
		goto w
	}
	if q&1073745920 == 0 {
		goto x
	}
	w = n
	x = base.B2i32(e <= 0)
	h = l
	goto k
u:
	X = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d = f
	i = X
	goto a
v:
	d = n
	i = l
	goto a
w:
	d = n
	i = l
	goto a
x:
	d = n
	i = l
	goto a
l:
	if x != 0 {
		goto c
	}
	r = w + h
	y = e + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Z != 0 {
		goto m
	}
	z = 1
	A = y - z
	if 2 <= A {
		r = r + z
		y = A
		goto y
	}
	goto c
n:
	C = 0
	m.StepsLeft = b - 1
	Fn9544(m, c, h, C, e)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto t
	}
	goto o
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ad&32 == 0 {
		j = f
		goto b
	}
	goto c
q:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	j = af
	goto b
r:
	D = d + i
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ah)
	if e < 2 {
		j = d
		goto b
	}
	if e == 0 {
		j = d
		goto b
	}
	base.MemoryFill(m, D, int32(0), e)
	m.StepsLeft = b
	return d
s:
	m.StepsLeft = b
	return j
}
func Fn9763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, az, aA, aB, aC, aD, j, aE, aF, aG, aH, aI, f, d, t, ab int32
	var L, aJ, aK, aL, aM, aN, aO, aP, g, aQ, u, aR, aS, h, v, aT int32
	var ac, ad, aU, aV, aW, aX, aY, ae, aZ, a0, c, af, a1, a2, a3, a4 int32
	var a5, a6, a7, k, a8, w, a9, ag, ba, N, bb, ah, bc, bd, x, be int32
	var ai, bf, y, bg, bh, aj, bi, z, bj, i, bk, bl, bm, ak, O, al int32
	var bn, A, P, bo, bp, bq, B, C, D, br, bs, bt, bu, bv, bw, am int32
	var bx, by, bz, an, bA, e, bB, E, bC, ao, F, l, bD, G, bE, bF int32
	var ap, bG, Q, bH, H, bI, bJ, bK, aq, R, S, I, bL, bM, bN, T int32
	var bO, U, ar, as, at, bP, au, bQ, bR, bS, bT, bU, V, bV, bW, bX int32
	var J, W, X, bY, bZ, b0, b1, b2, b3, b4, Y, b5, av, b6, b7, Z int32
	var b8, aw, b9, ca, ax, ay, cb, cc, cd, ce, cf, cg, aa, ch, ci, cj int32
	var ck, cl, n, o, p, q, r, cm, cn, co, cp, cq, cr, s, cs, ct int32
	var cu int32
	K = 0
	az = m.G1
	if az == 2 {
		goto h
	}
	f = l0
	d = l1
	t = l2
	ab = K
	L = K
i:
	aJ = m.G1
	if aJ == 2 {
		goto j
	}
	g = K
k:
	aQ = m.G1
	if aQ != 0 {
		goto l
	}
	u = base.B2i32(uint32(f-3) <= 4294967293)
m:
	aR = m.G1
	if aR == 0 {
		goto n
	}
	h = u
	v = L
o:
	aT = m.G1
	ac = 0
	if base.B2i32(aT == ac)|base.B2i32(g == ac) != 0 {
		goto p
	}
	e = v
q:
	bB = m.G1
	if bB != 0 {
		goto r
	}
	E = base.B2i32(uint32(f) < 2)
s:
	bC = m.G1
	if bC == 0 {
		goto t
	}
	F = E
	l = d
u:
	bD = m.G1
	if bD == 0 {
		goto v
	}
	G = F
w:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	Q = G
y:
	bH = m.G1
	if bH == 0 {
		goto z
	}
	H = Q
A:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	aq = h
C:
	R = H
	S = l
	I = aq
D:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	T = R
F:
	bO = m.G1
	if bO == 0 {
		goto G
	}
	U = T
	ar = S
	as = I
	at = e
H:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
J:
	cl = m.G1
	if cl == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = aE
	d = aI
	t = aF
	ab = aG
	L = aH
	goto i
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = r
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	m.StepsLeft = b
	return 0
j:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	g = aP
	goto k
l:
	u = ab
	goto m
n:
	if u != 0 {
		U = f
		ar = d
		as = u
		at = L
		goto H
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	h = 0
	v = aS
	goto o
p:
	ad = 0
	aU = m.G1
	if aU == 2 {
		goto L
	}
	c = v
	af = ad
M:
	a1 = m.G1
	if a1 == 2 {
		goto N
	}
	k = ad
O:
	a8 = m.G1
	if a8 != 0 {
		goto P
	}
	w = base.B2i32(c == 0)
Q:
	a9 = m.G1
	if a9 == 0 {
		goto R
	}
	N = w
S:
	bb = m.G1
	ah = 0
	if base.B2i32(bb == ah)|base.B2i32(k == ah) != 0 {
		goto T
	}
	x = N
U:
	be = m.G1
	if be == 0 {
		goto V
	}
	y = x
d:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 1) != 0 {
		goto W
	}
	z = y
X:
	bj = m.G1
	if base.B2i32(bj == 0)&base.B2i32(z == 2) != 0 {
		A = c
		P = z
		goto e
	}
	i = z
c:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(k == 2) != 0 {
		goto Y
	}
	ak = c
Z:
	O = ak
	al = i
aa:
	bn = m.G1
	if bn == 0 {
		goto ab
	}
	A = O
	P = al
e:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(k == 3) != 0 {
		goto ac
	}
ad:
	bq = m.G1
	if bq == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bA = m.G1
	if bA == 1 {
		n = f
		o = d
		p = h
		q = v
		r = 0
		goto a
	}
	e = an
	goto q
L:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	c = aZ
	af = a0
	goto M
b:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = D
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(am))) = B
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = C
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 8
	an = 0
	goto f
N:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	k = a7
	goto O
P:
	w = af
	goto Q
R:
	if w != 0 {
		y = w
		goto d
	}
	ag = c & 3
	if ag != 0 {
		y = ag
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ba&31 - 5 {
	case 0:
		i = c
		goto c
	case 1:
		O = c
		al = c
		goto aa
	default:
	}
	N = c
	goto S
T:
	m.StepsLeft = b - 1
	bc = Fn7702(m, c, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		B = c
		C = N
		D = 0
		goto b
	}
	x = bc
	goto U
V:
	if x != 2 {
		i = x
		goto c
	}
	ai = 2
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf&31 == 6 {
		i = ai
		goto c
	}
	A = c
	P = ai
	goto e
W:
	m.StepsLeft = b - 1
	bh = Fn7702(m, c, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bi = m.G1
	if bi == aj {
		B = c
		C = y
		D = aj
		goto b
	}
	z = bh
	goto X
Y:
	m.StepsLeft = b - 1
	bl = Fn8848(m, i)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		B = c
		C = i
		D = 2
		goto b
	}
	ak = bl
	goto Z
ab:
	an = O
	goto f
ac:
	m.StepsLeft = b - 1
	Fn5102(m, A, 6)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		B = A
		C = P
		D = 3
		goto b
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	E = f
	goto s
t:
	if E != 0 {
		R = E
		S = d
		I = h
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	F = ao
	l = base.B2i32(ao&1 == 0)
	goto u
v:
	if l != 0 {
		H = F
		goto A
	}
	G = F >> 1
	goto w
x:
	m.StepsLeft = b - 1
	bF = Fn8854(m, e, t, G)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bG = m.G1
	if bG == ap {
		n = G
		o = l
		p = h
		q = e
		r = ap
		goto a
	}
	Q = bF
	goto y
z:
	m.StepsLeft = b
	return Q
B:
	m.StepsLeft = b - 1
	bJ = Fn7484(m, H)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		n = H
		o = l
		p = h
		q = e
		r = 2
		goto a
	}
	aq = bJ
	goto C
E:
	m.StepsLeft = b - 1
	bM = Fn8854(m, e, t, I)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		n = R
		o = S
		p = I
		q = e
		r = 3
		goto a
	}
	T = bM
	goto F
G:
	m.StepsLeft = b
	return T
I:
	au = 2
	bQ = m.G1
	if bQ == au {
		goto af
	}
	J = U
	W = 1
	X = au
ag:
	bY = m.G1
	if bY == 2 {
		goto ah
	}
	Y = 0
ai:
	b5 = m.G1
	av = 0
	if base.B2i32(b5 == av)|base.B2i32(Y == av) != 0 {
		goto aj
	}
	Z = J
ak:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(Y == 1) != 0 {
		goto al
	}
am:
	ca = m.G1
	if ca == 0 {
		goto an
	}
ao:
	ck = m.G1
	if ck == 1 {
		n = U
		o = ar
		p = as
		q = at
		r = 4
		goto a
	}
	goto J
af:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 12
	bU = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	bW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	J = bV
	W = bW
	X = bX
	goto ag
g:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ay
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = X
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 12
	goto ao
ah:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	Y = b4
	goto ai
aj:
	m.StepsLeft = b - 1
	b6 = Fn10881(m, J, W, X)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ax = J
		ay = 0
		goto g
	}
	Z = b6
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5273(m, Z)
	a = m.M
	b = m.StepsLeft
	aw = 1
	b9 = m.G1
	if b9 == aw {
		ax = Z
		ay = aw
		goto g
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, az, aA, aB, aC, aD, j, aE, aF, aG, aH, aI, f, d, t, ab int32
	var L, aJ, aK, aL, aM, aN, aO, aP, g, aQ, u, aR, aS, h, v, aT int32
	var ac, ad, aU, aV, aW, aX, aY, ae, aZ, a0, c, af, a1, a2, a3, a4 int32
	var a5, a6, a7, k, a8, w, a9, ag, ba, N, bb, ah, bc, bd, x, be int32
	var ai, bf, y, bg, bh, aj, bi, z, bj, i, bk, bl, bm, ak, O, al int32
	var bn, A, P, bo, bp, bq, B, C, D, br, bs, bt, bu, bv, bw, am int32
	var bx, by, bz, an, bA, e, bB, E, bC, ao, F, l, bD, G, bE, bF int32
	var ap, bG, Q, bH, H, bI, bJ, bK, aq, R, S, I, bL, bM, bN, T int32
	var bO, U, ar, as, at, bP, au, bQ, bR, bS, bT, bU, V, bV, bW, bX int32
	var J, W, X, bY, bZ, b0, b1, b2, b3, b4, Y, b5, av, b6, b7, Z int32
	var b8, aw, b9, ca, ax, ay, cb, cc, cd, ce, cf, cg, aa, ch, ci, cj int32
	var ck, cl, n, o, p, q, r, cm, cn, co, cp, cq, cr, s, cs, ct int32
	var cu int32
	K = 0
	az = m.G1
	if az == 2 {
		goto h
	}
	f = l0
	d = l1
	t = l2
	ab = K
	L = K
i:
	aJ = m.G1
	if aJ == 2 {
		goto j
	}
	g = K
k:
	aQ = m.G1
	if aQ != 0 {
		goto l
	}
	u = base.B2i32(uint32(f-3) <= 4294967293)
m:
	aR = m.G1
	if aR == 0 {
		goto n
	}
	h = u
	v = L
o:
	aT = m.G1
	ac = 0
	if base.B2i32(aT == ac)|base.B2i32(g == ac) != 0 {
		goto p
	}
	e = v
q:
	bB = m.G1
	if bB != 0 {
		goto r
	}
	E = base.B2i32(uint32(f) < 2)
s:
	bC = m.G1
	if bC == 0 {
		goto t
	}
	F = E
	l = d
u:
	bD = m.G1
	if bD == 0 {
		goto v
	}
	G = F
w:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	Q = G
y:
	bH = m.G1
	if bH == 0 {
		goto z
	}
	H = Q
A:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	aq = h
C:
	R = H
	S = l
	I = aq
D:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	T = R
F:
	bO = m.G1
	if bO == 0 {
		goto G
	}
	U = T
	ar = S
	as = I
	at = e
H:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
J:
	cl = m.G1
	if cl == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = aE
	d = aI
	t = aF
	ab = aG
	L = aH
	goto i
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = r
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	m.StepsLeft = b
	return 0
j:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	g = aP
	goto k
l:
	u = ab
	goto m
n:
	if u != 0 {
		U = f
		ar = d
		as = u
		at = L
		goto H
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	h = 0
	v = aS
	goto o
p:
	ad = 0
	aU = m.G1
	if aU == 2 {
		goto L
	}
	c = v
	af = ad
M:
	a1 = m.G1
	if a1 == 2 {
		goto N
	}
	k = ad
O:
	a8 = m.G1
	if a8 != 0 {
		goto P
	}
	w = base.B2i32(c == 0)
Q:
	a9 = m.G1
	if a9 == 0 {
		goto R
	}
	N = w
S:
	bb = m.G1
	ah = 0
	if base.B2i32(bb == ah)|base.B2i32(k == ah) != 0 {
		goto T
	}
	x = N
U:
	be = m.G1
	if be == 0 {
		goto V
	}
	y = x
d:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 1) != 0 {
		goto W
	}
	z = y
X:
	bj = m.G1
	if base.B2i32(bj == 0)&base.B2i32(z == 2) != 0 {
		A = c
		P = z
		goto e
	}
	i = z
c:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(k == 2) != 0 {
		goto Y
	}
	ak = c
Z:
	O = ak
	al = i
aa:
	bn = m.G1
	if bn == 0 {
		goto ab
	}
	A = O
	P = al
e:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(k == 3) != 0 {
		goto ac
	}
ad:
	bq = m.G1
	if bq == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bA = m.G1
	if bA == 1 {
		n = f
		o = d
		p = h
		q = v
		r = 0
		goto a
	}
	e = an
	goto q
L:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	c = aZ
	af = a0
	goto M
b:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = D
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(am))) = B
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = C
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 8
	an = 0
	goto f
N:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	k = a7
	goto O
P:
	w = af
	goto Q
R:
	if w != 0 {
		y = w
		goto d
	}
	ag = c & 3
	if ag != 0 {
		y = ag
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ba&31 - 5 {
	case 0:
		i = c
		goto c
	case 1:
		O = c
		al = c
		goto aa
	default:
	}
	N = c
	goto S
T:
	m.StepsLeft = b - 1
	bc = Fn7702(m, c, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		B = c
		C = N
		D = 0
		goto b
	}
	x = bc
	goto U
V:
	if x != 2 {
		i = x
		goto c
	}
	ai = 2
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf&31 == 6 {
		i = ai
		goto c
	}
	A = c
	P = ai
	goto e
W:
	m.StepsLeft = b - 1
	bh = Fn7702(m, c, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bi = m.G1
	if bi == aj {
		B = c
		C = y
		D = aj
		goto b
	}
	z = bh
	goto X
Y:
	m.StepsLeft = b - 1
	bl = Fn8848(m, i)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		B = c
		C = i
		D = 2
		goto b
	}
	ak = bl
	goto Z
ab:
	an = O
	goto f
ac:
	m.StepsLeft = b - 1
	Fn5102(m, A, 6)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		B = A
		C = P
		D = 3
		goto b
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	E = f
	goto s
t:
	if E != 0 {
		R = E
		S = d
		I = h
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	F = ao
	l = base.B2i32(ao&1 == 0)
	goto u
v:
	if l != 0 {
		H = F
		goto A
	}
	G = F >> 1
	goto w
x:
	m.StepsLeft = b - 1
	bF = Fn8854(m, e, t, G)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bG = m.G1
	if bG == ap {
		n = G
		o = l
		p = h
		q = e
		r = ap
		goto a
	}
	Q = bF
	goto y
z:
	m.StepsLeft = b
	return Q
B:
	m.StepsLeft = b - 1
	bJ = Fn7484(m, H)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		n = H
		o = l
		p = h
		q = e
		r = 2
		goto a
	}
	aq = bJ
	goto C
E:
	m.StepsLeft = b - 1
	bM = Fn8854(m, e, t, I)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		n = R
		o = S
		p = I
		q = e
		r = 3
		goto a
	}
	T = bM
	goto F
G:
	m.StepsLeft = b
	return T
I:
	au = 2
	bQ = m.G1
	if bQ == au {
		goto af
	}
	J = U
	W = 1
	X = au
ag:
	bY = m.G1
	if bY == 2 {
		goto ah
	}
	Y = 0
ai:
	b5 = m.G1
	av = 0
	if base.B2i32(b5 == av)|base.B2i32(Y == av) != 0 {
		goto aj
	}
	Z = J
ak:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(Y == 1) != 0 {
		goto al
	}
am:
	ca = m.G1
	if ca == 0 {
		goto an
	}
ao:
	ck = m.G1
	if ck == 1 {
		n = U
		o = ar
		p = as
		q = at
		r = 4
		goto a
	}
	goto J
af:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 12
	bU = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	bW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	J = bV
	W = bW
	X = bX
	goto ag
g:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ay
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = X
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 12
	goto ao
ah:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	Y = b4
	goto ai
aj:
	m.StepsLeft = b - 1
	b6 = Fn10881(m, J, W, X)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ax = J
		ay = 0
		goto g
	}
	Z = b6
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5273(m, Z)
	a = m.M
	b = m.StepsLeft
	aw = 1
	b9 = m.G1
	if b9 == aw {
		ax = Z
		ay = aw
		goto g
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, O, P, Q, R, S, e, T, U, V, W, X, Y, l, d, c int32
	var r, w, x, Z, aa, ab, ac, ad, ae, af, s, ag, ah, y, z, f int32
	var A, i, ai, aj, B, ak, al, t, am, C, D, g, an, n, ao, ap int32
	var E, aq, o, ar, as, p, at, u, au, F, av, q, G, aw, H, I int32
	var j, ax, J, v, ay, K, L, N, az, aA, aB, aC, aD, aE, h, aF int32
	var aG, aH int32
	k = 0
	O = m.G1
	if O == 2 {
		goto e
	}
	l = l0
	d = l1
	c = l2
	r = l3
	w = k
	x = k
f:
	Z = m.G1
	if Z == 2 {
		goto g
	}
	s = k
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	f = w
	A = k
	i = x
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
l:
	aj = m.G1
	B = 0
	if base.B2i32(aj == B)|base.B2i32(s == B) != 0 {
		goto m
	}
	t = l
n:
	am = m.G1
	if am == 0 {
		goto o
	}
	C = f
p:
	D = t
	g = C
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = m.G1
	if an != 0 {
		goto r
	}
	n = i + 12
s:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
	o = n
u:
	ar = m.G1
	if ar == 0 {
		goto v
	}
	u = g
w:
	au = m.G1
	if au == 0 {
		j = u
		goto a
	}
	F = u
x:
	av = m.G1
	if av == 0 {
		goto y
	}
	I = F
z:
	j = I
a:
	ax = m.G1
	if ax != 0 {
		goto A
	}
	J = j - d
B:
	v = J
b:
	ay = m.G1
	if ay == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 24
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	l = T
	d = U
	c = V
	r = W
	w = X
	x = Y
	goto f
c:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = N
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = i
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 24
	m.StepsLeft = b
	return 0
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	s = af
	goto h
i:
	ah = m.G0
	y = ah - 16
	m.G0 = y
	z = 0
	f = z
	A = base.B2i32(d == z)
	i = y
	goto j
k:
	if A != 0 {
		v = f
		goto b
	}
	if uint32(c) <= uint32(d) {
		v = f
		goto b
	}
	goto l
m:
	m.StepsLeft = b - 1
	ak = Fn9645(m, l)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		K = l
		L = f
		N = 0
		goto c
	}
	t = ak
	goto n
o:
	if t != 0 {
		F = f
		goto x
	}
	C = d
	goto p
r:
	n = D
	goto s
t:
	m.StepsLeft = b - 1
	ap = Fn4670(m, g, c, n, r)
	a = m.M
	b = m.StepsLeft
	E = 1
	aq = m.G1
	if aq == E {
		K = n
		L = g
		N = E
		goto c
	}
	o = ap
	goto u
v:
	if uint32(o-9) < 5 {
		goto d
	}
	if o == 0 {
		goto d
	}
	if o != 32 {
		j = g
		goto a
	}
d:
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = g + as
	at = base.B2i32(uint32(p) < uint32(c))
	if uint32(p) < uint32(c) {
		D = at
		g = p
		goto q
	}
	u = p
	goto w
y:
	q = d
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if G != 0 {
		goto E
	}
F:
	H = q + 1
	if H != c {
		q = H
		goto D
	}
	I = c
	goto z
E:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[66]))))
	if aw == 0 {
		j = q
		goto a
	}
	goto F
A:
	J = j
	goto B
C:
	m.G0 = i + 16
	m.StepsLeft = b
	return v
}
func Fn10079(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ak, al, am, an, ao, i, ap, aq, ar, as, c, q, r, s, at int32
	var au, av, aw, ax, ay, az, j, aA, H, k, aB, aC, aD, aE, aF, f int32
	var aG, aH, aI, aJ, aK, t, u, l, I, J, aL, aM, aN, aO, aP, aQ int32
	var aR, K, aS, aT, v, L, aU, aV, aW, w, x, aX, N, aY, aZ, O int32
	var a0, a1, a2, a3, a4, a5, a6, g, a7, a8, a9, P, ba, d, bb, Q int32
	var bc, R, bd, S, y, e, be, bf, bg, bh, bi, bj, bk, bl, n, bm int32
	var bn, bo, bp, bq, br, bs, bt, T, bu, bv, bw, bx, by, bz, bA, U int32
	var bB, bC, bD, bE, bF, V, W, bG, X, bH, z, bI, A, Y, Z, aa int32
	var ab, ac, ad, ae, af, o, ag, B, bJ, ah, bK, bL, ai, bM, bN, C int32
	var D, E, F, G, bO, bP, bQ, bR, bS, bT, p, bU, bV, bW int32
	var aj int64
	h = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	c = l0
	q = h
	r = h
	s = h
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	j = h
h:
	aA = m.G1
	H = 0
	if base.B2i32(aA == H)|base.B2i32(j == H) != 0 {
		goto i
	}
	d = s
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	y = q
	e = r
l:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
	X = y
n:
	bH = m.G1
	if bH == 0 {
		goto o
	}
	z = X
p:
	bI = m.G1
	if bI == 0 {
		goto q
	}
	o = c
	ag = z
	B = e
r:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(j == 2) != 0 {
		goto s
	}
	ai = o
t:
	bM = m.G1
	if bM == 0 {
		goto u
	}
b:
	bN = m.G1
	if bN == 0 {
		goto v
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
	i = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = ap
	q = as
	r = aq
	s = ar
	goto f
a:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = G
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = F
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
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
	j = az
	goto h
i:
	k = 0
	aB = m.G1
	if aB == 2 {
		goto w
	}
	t = k
	u = 16
	l = 27877072
	I = k
	J = k
x:
	aL = m.G1
	if aL == 2 {
		goto y
	}
	K = k
z:
	aS = m.G1
	if aS == 0 {
		goto A
	}
	w = I
	x = J
B:
	aX = m.G1
	N = 0
	if base.B2i32(aX == N)|base.B2i32(K == N) != 0 {
		goto C
	}
	O = l
D:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = m.G1
	if ba == 1 {
		C = c
		D = q
		E = r
		F = s
		G = 0
		goto a
	}
	d = P
	goto j
w:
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
	t = aG
	u = aH
	l = aI
	I = aK
	J = aJ
	goto x
F:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	P = 0
	goto c
y:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	K = aR
	goto z
A:
	aT = m.G0
	v = aT - 16
	m.G0 = v
	m.StepsLeft = b - 1
	L = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	aU = *(*int32)(unsafe.Add(a, uint32(L+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	w = aW
	x = v
	goto B
C:
	m.StepsLeft = b - 1
	aY = Fn5676(m, w, t, u, l)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto F
	}
	O = aY
	goto D
E:
	m.G0 = x + 16
	P = O
	goto c
k:
	Q = d + 20
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	R = bc & 1
	if R != 0 {
		goto G
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = bd
H:
	y = R
	e = S
	goto l
G:
	S = Q
	goto H
m:
	bf = m.G1
	if bf == 2 {
		goto I
	}
	n = d
J:
	bm = m.G1
	bn = m.G1
	if bn == 2 {
		goto K
	}
	T = 0
L:
	if base.B2i32(bm == 0)|base.B2i32(T == 0) != 0 {
		goto M
	}
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = 1
	bG = m.G1
	if bG == W {
		C = c
		D = y
		E = e
		F = d
		G = W
		goto a
	}
	X = V
	goto n
I:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	n = bl
	goto J
P:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + U
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = n
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + U
	V = 0
	goto d
K:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	T = bt
	goto L
M:
	m.StepsLeft = b - 1
	Fn8395(m, n)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto P
	}
	goto N
O:
	V = n
	goto d
o:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(e))) = aj
	z = base.B2i32(c <= 0)
	goto p
q:
	if z != 0 {
		goto b
	}
	A = 2
	Y = 3
	Z = int32(uint32(c) >> (uint(Y) % 32))
	aa = Z | int32(uint32(int32(uint32(c)>>(uint(A)%32))|c|Z)>>(uint(A)%32))
	ab = 4
	ac = aa | int32(uint32(aa)>>(uint(ab)%32))
	ad = ac | int32(uint32(ac)>>8)
	ae = int32(uint32(ad) >> 16)
	af = (ad|ae)<<(uint(A)%32) + ab
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	o = af << (uint(Y) % 32)
	ag = ae
	B = e + 12
	goto r
s:
	ah = 1
	m.StepsLeft = b - 1
	bK = Fn5677(m, ah, o)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == ah {
		C = o
		D = ag
		E = B
		F = d
		G = 2
		goto a
	}
	ai = bK
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(B))) = ai
	goto b
v:
	m.StepsLeft = b
	return d
}
func Fn10092(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ak, al, am, an, ao, i, ap, aq, ar, as, c, q, r, s, at int32
	var au, av, aw, ax, ay, az, j, aA, H, k, aB, aC, aD, aE, aF, f int32
	var aG, aH, aI, aJ, aK, t, u, l, I, J, aL, aM, aN, aO, aP, aQ int32
	var aR, K, aS, aT, v, L, aU, aV, aW, w, x, aX, N, aY, aZ, O int32
	var a0, a1, a2, a3, a4, a5, a6, g, a7, a8, a9, P, ba, d, bb, Q int32
	var bc, R, bd, S, y, e, be, bf, bg, bh, bi, bj, bk, bl, n, bm int32
	var bn, bo, bp, bq, br, bs, bt, T, bu, bv, bw, bx, by, bz, bA, U int32
	var bB, bC, bD, bE, bF, V, W, bG, X, bH, z, bI, A, Y, Z, aa int32
	var ab, ac, ad, ae, af, o, ag, B, bJ, ah, bK, bL, ai, bM, bN, C int32
	var D, E, F, G, bO, bP, bQ, bR, bS, bT, p, bU, bV, bW int32
	var aj int64
	h = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	c = l0
	q = h
	r = h
	s = h
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	j = h
h:
	aA = m.G1
	H = 0
	if base.B2i32(aA == H)|base.B2i32(j == H) != 0 {
		goto i
	}
	d = s
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	y = q
	e = r
l:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
	X = y
n:
	bH = m.G1
	if bH == 0 {
		goto o
	}
	z = X
p:
	bI = m.G1
	if bI == 0 {
		goto q
	}
	o = c
	ag = z
	B = e
r:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(j == 2) != 0 {
		goto s
	}
	ai = o
t:
	bM = m.G1
	if bM == 0 {
		goto u
	}
b:
	bN = m.G1
	if bN == 0 {
		goto v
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
	i = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = ap
	q = as
	r = aq
	s = ar
	goto f
a:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = G
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = F
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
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
	j = az
	goto h
i:
	k = 0
	aB = m.G1
	if aB == 2 {
		goto w
	}
	t = k
	u = 16
	l = 27877136
	I = k
	J = k
x:
	aL = m.G1
	if aL == 2 {
		goto y
	}
	K = k
z:
	aS = m.G1
	if aS == 0 {
		goto A
	}
	w = I
	x = J
B:
	aX = m.G1
	N = 0
	if base.B2i32(aX == N)|base.B2i32(K == N) != 0 {
		goto C
	}
	O = l
D:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = m.G1
	if ba == 1 {
		C = c
		D = q
		E = r
		F = s
		G = 0
		goto a
	}
	d = P
	goto j
w:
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
	t = aG
	u = aH
	l = aI
	I = aK
	J = aJ
	goto x
F:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	P = 0
	goto c
y:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	K = aR
	goto z
A:
	aT = m.G0
	v = aT - 16
	m.G0 = v
	m.StepsLeft = b - 1
	L = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	aU = *(*int32)(unsafe.Add(a, uint32(L+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	w = aW
	x = v
	goto B
C:
	m.StepsLeft = b - 1
	aY = Fn5676(m, w, t, u, l)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto F
	}
	O = aY
	goto D
E:
	m.G0 = x + 16
	P = O
	goto c
k:
	Q = d + 20
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	R = bc & 1
	if R != 0 {
		goto G
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = bd
H:
	y = R
	e = S
	goto l
G:
	S = Q
	goto H
m:
	bf = m.G1
	if bf == 2 {
		goto I
	}
	n = d
J:
	bm = m.G1
	bn = m.G1
	if bn == 2 {
		goto K
	}
	T = 0
L:
	if base.B2i32(bm == 0)|base.B2i32(T == 0) != 0 {
		goto M
	}
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = 1
	bG = m.G1
	if bG == W {
		C = c
		D = y
		E = e
		F = d
		G = W
		goto a
	}
	X = V
	goto n
I:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	n = bl
	goto J
P:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + U
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = n
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + U
	V = 0
	goto d
K:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	T = bt
	goto L
M:
	m.StepsLeft = b - 1
	Fn8395(m, n)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto P
	}
	goto N
O:
	V = n
	goto d
o:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(e))) = aj
	z = base.B2i32(c <= 0)
	goto p
q:
	if z != 0 {
		goto b
	}
	A = 2
	Y = 3
	Z = int32(uint32(c) >> (uint(Y) % 32))
	aa = Z | int32(uint32(int32(uint32(c)>>(uint(A)%32))|c|Z)>>(uint(A)%32))
	ab = 4
	ac = aa | int32(uint32(aa)>>(uint(ab)%32))
	ad = ac | int32(uint32(ac)>>8)
	ae = int32(uint32(ad) >> 16)
	af = (ad|ae)<<(uint(A)%32) + ab
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	o = af << (uint(Y) % 32)
	ag = ae
	B = e + 12
	goto r
s:
	ah = 1
	m.StepsLeft = b - 1
	bK = Fn5677(m, ah, o)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == ah {
		C = o
		D = ag
		E = B
		F = d
		G = 2
		goto a
	}
	ai = bK
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(B))) = ai
	goto b
v:
	m.StepsLeft = b
	return d
}
func Fn10191(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, N, O, P, Q, R, g, S, T, U, V, W, d, c, h, F int32
	var i, X, Y, Z, aa, ab, ac, ad, o, ae, af, t, u, e, ag, ah int32
	var G, H, I, j, k, ai, v, J, aj, K, ak, al, am, L, an, w int32
	var p, x, ao, y, ap, aq, z, ar, q, l, r, s, as, at, au, A int32
	var B, C, D, E, av, aw, ax, ay, az, aA, n, aB, aC, aD int32
	f = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	d = l0
	c = l1
	h = f
	F = f
	i = f
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	o = f
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	u = f
	e = F
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	I = u
	j = h
	k = i
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
l:
	aj = m.G1
	K = 0
	if base.B2i32(aj == K)|base.B2i32(o == K) != 0 {
		goto m
	}
n:
	al = m.G1
	if al == 0 {
		goto o
	}
p:
	am = m.G1
	if am == 0 {
		goto q
	}
	p = d
	x = c
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
	z = x
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	q = p
	l = z
	r = j
	s = k
a:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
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
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 20
	R = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = S
	c = T
	h = W
	F = U
	i = V
	goto d
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = E
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = C
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 20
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
	o = ad
	goto f
g:
	af = m.G0
	t = af - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	u = base.B2i32(c == 0)
	e = t
	goto h
i:
	if u != 0 {
		q = d
		l = c
		r = h
		s = i
		goto a
	}
	if c&3 != 0 {
		q = d
		l = c
		r = h
		s = i
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 != 12 {
		q = d
		l = c
		r = h
		s = i
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16)))
	H = G & -2
	I = H
	j = H
	k = G
	goto j
k:
	v = I
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 27877520 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if J != 0 {
		v = J
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, j, 27877520)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		A = d
		B = c
		C = j
		D = k
		E = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	L = c + 20
	if k&1 == 0 {
		goto z
	}
	w = L
A:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	p = e + 4
	x = w
	goto r
z:
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	w = an
	goto A
s:
	y = 1
	m.StepsLeft = b - 1
	ap = Fn10146(m, p, y)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == y {
		A = p
		B = x
		C = j
		D = k
		E = y
		goto b
	}
	z = ap
	goto t
u:
	m.G0 = e + 16
	m.StepsLeft = b
	return z
v:
	m.StepsLeft = b - 1
	Fn5140(m, l, 25171316)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		A = q
		B = l
		C = r
		D = s
		E = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10192(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, O, P, Q, R, S, g, T, U, V, W, H, c, h, i, X int32
	var Y, Z, aa, ab, ac, ad, n, ae, e, af, ag, ah, I, J, w, j int32
	var o, ai, p, x, y, aj, K, ak, al, L, am, N, an, d, z, q int32
	var A, ao, B, ap, aq, r, s, t, ar, as, at, C, D, E, F, au int32
	var av, aw, ax, ay, az, k, aA, aB, aC int32
	var aD, l, aE, f, aF, u, G int64
	v = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	H = l0
	c = l1
	h = v
	i = v
	l = 0
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	n = v
f:
	ae = m.G1
	if ae != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	w = e
	j = h
	o = i
	f = l
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
	y = w
l:
	aj = m.G1
	K = 0
	if base.B2i32(aj == K)|base.B2i32(n == K) != 0 {
		goto m
	}
n:
	al = m.G1
	if al == 0 {
		goto o
	}
	L = y
p:
	am = m.G1
	if am == 0 {
		goto q
	}
	q = L
	A = o
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
t:
	aq = m.G1
	if aq == 0 {
		goto u
	}
	r = q
	s = j
	t = A
	u = f
a:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(n == 2) != 0 {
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
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 24
	S = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(g)+20))
	H = T
	c = U
	h = W
	i = V
	l = aD
	goto d
b:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = F
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = D
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 24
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
	n = ad
	goto f
g:
	e = H
	goto h
i:
	if e != 0 {
		r = e
		s = h
		t = i
		u = l
		goto a
	}
	if c&3 != 0 {
		r = e
		s = h
		t = i
		u = l
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		r = e
		s = h
		t = i
		u = l
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[54]))
	aE = *(*int64)(unsafe.Add(a, uint32(ah+192)))
	I = *(*int32)(unsafe.Add(a, uint32(c+16)))
	J = I & -2
	w = J
	j = J
	o = I
	f = aE
	goto j
k:
	p = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 27878352 {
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
	Fn5139(m, j, 27878352)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		C = y
		D = j
		E = o
		G = f
		F = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	N = c + 20
	if o&1 == 0 {
		goto z
	}
	d = N
A:
	z = d + 8
	aF = *(*int64)(unsafe.Add(a, uint32(z)))
	if f != aF {
		goto B
	}
C:
	q = d
	A = z
	goto r
z:
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	d = an
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto C
s:
	B = 1
	m.StepsLeft = b - 1
	Fn10172(m, q, B)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == B {
		C = q
		D = j
		E = A
		G = f
		F = B
		goto b
	}
	goto t
u:
	m.StepsLeft = b
	return c
v:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25220683)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		C = r
		D = s
		E = t
		G = u
		F = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10193(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, O, P, Q, R, S, g, T, U, V, W, G, c, h, i, X int32
	var Y, Z, aa, ab, ac, ad, n, ae, e, af, ag, ah, H, I, w, j int32
	var o, ai, p, x, y, aj, J, ak, al, K, am, L, an, d, z, q int32
	var A, ao, N, ap, aq, r, s, t, ar, as, at, B, C, D, E, au int32
	var av, aw, ax, ay, az, k, aA, aB, aC int32
	var aD, l, aE, f, aF, u, F int64
	v = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	G = l0
	c = l1
	h = v
	i = v
	l = 0
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	n = v
f:
	ae = m.G1
	if ae != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	w = e
	j = h
	o = i
	f = l
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
	y = w
l:
	aj = m.G1
	J = 0
	if base.B2i32(aj == J)|base.B2i32(n == J) != 0 {
		goto m
	}
n:
	al = m.G1
	if al == 0 {
		goto o
	}
	K = y
p:
	am = m.G1
	if am == 0 {
		goto q
	}
	q = K
	A = o
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
t:
	aq = m.G1
	if aq == 0 {
		goto u
	}
	r = q
	s = j
	t = A
	u = f
a:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(n == 2) != 0 {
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
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 24
	S = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(g)+20))
	G = T
	c = U
	h = W
	i = V
	l = aD
	goto d
b:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = E
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = C
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 24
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
	n = ad
	goto f
g:
	e = G
	goto h
i:
	if e != 0 {
		r = e
		s = h
		t = i
		u = l
		goto a
	}
	if c&3 != 0 {
		r = e
		s = h
		t = i
		u = l
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		r = e
		s = h
		t = i
		u = l
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[54]))
	aE = *(*int64)(unsafe.Add(a, uint32(ah+192)))
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	w = I
	j = I
	o = H
	f = aE
	goto j
k:
	p = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 27878352 {
		K = p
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
	Fn5139(m, j, 27878352)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		B = y
		C = j
		D = o
		F = f
		E = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	L = c + 20
	if o&1 == 0 {
		goto z
	}
	d = L
A:
	z = d + 8
	aF = *(*int64)(unsafe.Add(a, uint32(z)))
	if f != aF {
		goto B
	}
C:
	q = d
	A = z
	goto r
z:
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	d = an
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto C
s:
	m.StepsLeft = b - 1
	Fn10172(m, q, 2147483647)
	a = m.M
	b = m.StepsLeft
	N = 1
	ap = m.G1
	if ap == N {
		B = q
		C = j
		D = A
		F = f
		E = N
		goto b
	}
	goto t
u:
	m.StepsLeft = b
	return c
v:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25220683)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		B = r
		C = s
		D = t
		F = u
		E = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10468(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aT, aU, aV, aW, aX, y, aY, aZ, a0, z, ai, P, a1, a2, a3 int32
	var a4, a5, a6, a7, i, a8, a9, aj, c, ba, ak, j, bb, bc, bd, be int32
	var bf, k, bg, bh, bi, bj, bk, d, l, n, al, am, bl, bm, bn, bo int32
	var bp, bq, br, A, bs, bt, an, h, o, bu, bv, ao, ap, Q, p, q int32
	var bw, B, R, S, bx, aq, by, bz, ar, bA, as, bB, C, bC, r, s int32
	var t, bD, at, bE, bF, au, av, aw, bG, bH, bI, T, bJ, bK, bL, U int32
	var V, W, X, bM, bN, bO, bP, bQ, bR, u, bS, bT, bU, ax, bV, Y int32
	var bW, D, v, bX, ay, bY, bZ, E, b0, az, aA, Z, b1, aB, b2, b3 int32
	var b4, b5, b6, aa, b7, aC, b8, b9, ca, cb, cc, cd, ce, aD, cf, aE int32
	var cg, F, ch, aF, aG, ci, cj, e, ck, aH, aI, aJ, cl, aK, cm, cn int32
	var co, cp, cq, cr, cs, ab, ct, cu, cv, ac, cw, ad, cx, aL, cy, aM int32
	var w, cz, cA, cB, aN, cC, G, H, I, cD, cE, cF, cG, cH, cI, J int32
	var cJ, cK, cL int32
	var cM, ae, aO, aP, af, aQ, K, L, x, cN, cO, g, aR, aS, f, ag int64
	var ah, N int64
	O = 0
	aT = m.G1
	if aT == 2 {
		goto g
	}
	z = l0
	ai = O
	ae = 0
	P = O
h:
	a1 = m.G1
	if a1 == 2 {
		goto i
	}
	i = O
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	c = ai
l:
	ba = m.G1
	ak = 0
	if base.B2i32(ba == ak)|base.B2i32(i == ak) != 0 {
		goto m
	}
	Y = z
n:
	bW = m.G1
	if bW == 0 {
		goto o
	}
	D = Y
	af = ae
	v = P
p:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
r:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	E = D
	K = af
t:
	b0 = m.G1
	if b0 == 0 {
		goto u
	}
	Z = E
	x = K
v:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	ad = Z
x:
	cx = m.G1
	if cx == 0 {
		w = ad
		ah = x
		goto e
	}
	aL = ad
	ag = x
y:
	cy = m.G1
	if cy != 0 {
		goto z
	}
	aM = base.I32_wrap_i64(ag)
A:
	w = aM
	ah = ag
e:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
	aN = w
C:
	cC = m.G1
	if cC == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	cM = *(*int64)(unsafe.Add(a, uint32(y)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = aY
	ai = a0
	ae = cM
	P = aZ
	goto h
a:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = I
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(J))) = G
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = H
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 20
	m.StepsLeft = b
	return 0
i:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	i = a7
	goto j
k:
	a9 = m.G0
	aj = a9 - 32
	m.G0 = aj
	c = aj
	goto l
m:
	j = 0
	bb = m.G1
	if bb == 2 {
		goto E
	}
	d = z
	l = j
	n = j
	al = j
	am = j
F:
	bl = m.G1
	if bl == 2 {
		goto G
	}
	A = j
H:
	bs = m.G1
	if bs == 0 {
		goto I
	}
	h = al
	o = am
J:
	bu = m.G1
	if bu == 0 {
		goto K
	}
	Q = l
	p = n
	q = h
L:
	bw = m.G1
	if bw == 0 {
		goto M
	}
	S = Q
N:
	bx = m.G1
	aq = 0
	if base.B2i32(bx == aq)|base.B2i32(A == aq) != 0 {
		goto O
	}
P:
	bz = m.G1
	if bz == 0 {
		goto Q
	}
	ar = S
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	r = ar
	s = p
	t = q
b:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(A == 1) != 0 {
		goto T
	}
U:
	bF = m.G1
	if bF == 0 {
		goto V
	}
	au = r
	av = s
	aw = t
W:
	bG = m.G1
	if bG == 0 {
		goto X
	}
	T = au
Y:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(A == 2) != 0 {
		goto Z
	}
aa:
	bL = m.G1
	if bL == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bV = m.G1
	if bV == 1 {
		G = z
		N = ae
		H = P
		I = 0
		goto a
	}
	Y = ax
	goto n
E:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d = bg
	l = bh
	n = bk
	al = bi
	am = bj
	goto F
c:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = X
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = V
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 20
	ax = 0
	goto f
G:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	A = br
	goto H
I:
	bt = m.G0
	an = bt - 16
	m.G0 = an
	h = base.B2i32(d == 0)
	o = an
	goto J
K:
	if h != 0 {
		r = l
		s = n
		t = h
		goto b
	}
	if d&3 != 0 {
		r = l
		s = n
		t = h
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if bv&31 != 12 {
		r = l
		s = n
		t = h
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ap = ao & -2
	Q = ap
	p = ao
	q = ap
	goto L
M:
	B = Q
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 27878784 {
		ar = B
		goto R
	}
	R = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if R != 0 {
		B = R
		goto ac
	}
	S = R
	goto N
O:
	m.StepsLeft = b - 1
	Fn5139(m, q, 27878784)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		U = S
		V = p
		W = q
		X = 0
		goto c
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	as = d + 20
	if p&1 == 0 {
		goto ad
	}
	C = as
ae:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(C+28))))
	if bC&14336 == 6144 {
		au = C
		av = p
		aw = q
		goto W
	}
	m.G0 = o + 16
	ax = C
	goto f
ad:
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	C = bB
	goto ae
T:
	m.StepsLeft = b - 1
	Fn5140(m, d, 25267674)
	a = m.M
	b = m.StepsLeft
	at = 1
	bE = m.G1
	if bE == at {
		U = r
		V = s
		W = t
		X = at
		goto c
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bH = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	bI = Fn7656(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o))) = bI
	T = bH
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5099(m, T, 25387114, o)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		U = T
		V = av
		W = aw
		X = 2
		goto c
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aO = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(c))) = aO
	D = c + 24
	af = aP
	v = c + 8
	goto p
q:
	m.StepsLeft = b - 1
	Fn10487(m, D, v, c)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bY = m.G1
	if bY == ay {
		G = D
		N = af
		H = v
		I = ay
		goto a
	}
	goto r
s:
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	E = base.B2i32(aQ&1 == 0)
	K = aQ
	goto t
u:
	if E != 0 {
		aL = E
		ag = K
		goto y
	}
	L = K >> 1
	az = base.B2i32(2147483647 < uint64(L+1073741824))
	if az != 0 {
		Z = az
		x = L
		goto v
	}
	aA = 1
	w = base.I32_wrap_i64(L)<<(uint(aA)%32) | aA
	ah = L
	goto e
w:
	aB = 0
	b2 = m.G1
	if b2 == 2 {
		goto af
	}
	g = x
	aC = aB
	aR = 0
ag:
	b8 = m.G1
	if b8 == 2 {
		goto ah
	}
	aD = aB
ai:
	cf = m.G1
	if cf == 0 {
		goto aj
	}
	F = aC
	f = aR
ak:
	ch = m.G1
	aF = 0
	if base.B2i32(ch == aF)|base.B2i32(aD == aF) != 0 {
		goto al
	}
	e = F
am:
	ck = m.G1
	if ck == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cw = m.G1
	if cw == 1 {
		G = Z
		N = x
		H = v
		I = 2
		goto a
	}
	ad = ac
	goto x
af:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 20
	b6 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(b6)))
	cN = *(*int64)(unsafe.Add(a, uint32(aa)))
	cO = *(*int64)(unsafe.Add(a, uint32(aa)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	g = cN
	aC = b7
	aR = cO
	goto ag
ao:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = g
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(ab)+12)) = f
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 20
	ac = 0
	goto d
ah:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aD = ce
	goto ai
aj:
	if !(uint64(g+1073741824) <= 2147483647) {
		aS = g >> 63
		cg = *(*int32)(unsafe.Add(a, _consts[19]))
		F = cg
		f = aS ^ g - aS
		goto ak
	}
	aE = 1
	ac = base.I32_wrap_i64(g)<<(uint(aE)%32) | aE
	goto d
al:
	aG = 1
	m.StepsLeft = b - 1
	ci = Fn4236(m, F, 2, aG)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == aG {
		goto ao
	}
	e = ci
	goto am
an:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH&16384 != 0 {
		goto ap
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(cl))) = f
	if 4294967296 <= uint64(f) {
		goto aq
	}
	aK = base.B2i32(base.I32_wrap_i64(f) != 0)
ar:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aK
as:
	if g < 0 {
		goto at
	}
au:
	ac = e
	goto d
ap:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = f
	if base.I32_wrap_i64(f) != 0 {
		goto av
	}
	aI = 0
aw:
	if 4294967296 <= uint64(f) {
		goto ax
	}
	aJ = aI
ay:
	*(*int32)(unsafe.Add(a, uint32(e))) = aH&-16744449 | aJ
	goto as
av:
	aI = 32768
	goto aw
ax:
	aJ = 65536
	goto ay
aq:
	aK = 2
	goto ar
at:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cm & -8193
	goto au
z:
	aM = aL
	goto A
B:
	m.StepsLeft = b - 1
	cA = Fn7704(m, w)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		G = w
		N = ah
		H = v
		I = 3
		goto a
	}
	aN = cA
	goto C
D:
	m.G0 = c + 32
	m.StepsLeft = b
	return aN
}
func Fn10583(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ab, ac, ad, ae, af, v, ag, ah, ai, c, h, E, aj, ak, al int32
	var am, an, ao, ap, i, aq, d, ar, as, F, G, H, e, f, at, w int32
	var I, au, J, av, aw, ax, K, ay, o, L, p, az, N, aA, aB, aC int32
	var aD, aE, O, aF, aG, q, P, aH, aI, aJ, aK, aL, aM, aN, Q, aO int32
	var aP, R, j, aQ, aR, x, S, aS, y, T, z, aT, U, aU, aV, A int32
	var aW, aX, aY, aZ, a0, a1, a2, V, a3, a4, a5, W, X, a6, B, a7 int32
	var g, k, l, a8, a9, ba, Y, Z, aa, bb, bc, C, bd, be, bf, r int32
	var s, t, u, bg, bh, bi, bj, bk, bl, D, bm, bn, bo int32
	n = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	c = l0
	h = n
	E = n
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	i = n
h:
	aq = m.G1
	if aq != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	H = n
	e = h
	f = d
l:
	at = m.G1
	if at == 0 {
		goto m
	}
n:
	au = m.G1
	J = 0
	if base.B2i32(au == J)|base.B2i32(i == J) != 0 {
		goto o
	}
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	p = c
t:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	B = p
v:
	a7 = m.G1
	if a7 == 0 {
		goto w
	}
	g = B
	k = e
	l = f
b:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	ba = m.G1
	if ba == 0 {
		goto z
	}
	Y = g
	Z = k
	aa = l
A:
	bb = m.G1
	if bb == 0 {
		goto B
	}
	C = Y
C:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
E:
	bf = m.G1
	if bf == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c = ag
	h = ai
	E = ah
	goto f
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = u
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = s
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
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
	i = ap
	goto h
i:
	d = E
	goto j
k:
	if d != 0 {
		g = c
		k = h
		l = d
		goto b
	}
	if c&3 != 0 {
		g = c
		k = h
		l = d
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as&31 != 12 {
		g = c
		k = h
		l = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = F & -2
	H = G
	e = F
	f = G
	goto l
m:
	w = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 27880960 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if I != 0 {
		w = I
		goto G
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn5139(m, f, 27880960)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		r = c
		s = e
		t = f
		u = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	K = c + 20
	if e&1 == 0 {
		goto H
	}
	o = K
I:
	if o == 0 {
		Y = o
		Z = e
		aa = f
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(o+100)))
	if L == 0 {
		goto J
	}
	p = L
	goto t
H:
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	o = ay
	goto I
J:
	m.StepsLeft = b
	return 2
u:
	N = 0
	aA = m.G1
	if aA == 2 {
		goto K
	}
	q = p
	P = N
L:
	aH = m.G1
	if aH == 2 {
		goto M
	}
	Q = N
N:
	aO = m.G1
	if aO == 0 {
		goto O
	}
	j = P
P:
	aQ = m.G1
	if aQ == 0 {
		goto Q
	}
	z = q
R:
	aT = m.G1
	U = 0
	if base.B2i32(aT == U)|base.B2i32(Q == U) != 0 {
		goto S
	}
T:
	aV = m.G1
	if aV == 0 {
		goto U
	}
	A = z
c:
	aW = m.G1
	if aW == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = 1
	a6 = m.G1
	if a6 == X {
		r = p
		s = e
		t = f
		u = X
		goto a
	}
	B = W
	goto v
K:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 8
	aE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	aG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	q = aF
	P = aG
	goto L
W:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = j
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	W = 0
	goto d
M:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	Q = aN
	goto N
O:
	aP = m.G0
	R = aP - 16
	m.G0 = R
	j = R
	goto P
Q:
	if q == 0 {
		goto X
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q+68)))
	x = aR & 16777215
	S = base.B2i32(255 < uint32(x))
	if S == 0 {
		goto Y
	}
	T = S
Z:
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	z = T
	goto R
X:
	A = 2
	goto c
Y:
	aS = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	y = Fn4056(m, aS, x)
	a = m.M
	b = m.StepsLeft
	if y != 2 {
		A = y
		goto c
	}
	T = y
	goto Z
S:
	m.StepsLeft = b - 1
	Fn5129(m, 25184161, j)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto W
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.G0 = j + 16
	W = A
	goto d
w:
	m.StepsLeft = b
	return B
x:
	m.StepsLeft = b - 1
	Fn5140(m, g, 25172694)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		r = g
		s = k
		t = l
		u = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bc = *(*int32)(unsafe.Add(a, _consts[5]))
	C = bc
	goto C
D:
	m.StepsLeft = b - 1
	Fn5099(m, C, 25215606, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		r = C
		s = Z
		t = aa
		u = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10584(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ab, ac, ad, ae, af, v, ag, ah, ai, c, h, E, aj, ak, al int32
	var am, an, ao, ap, i, aq, d, ar, as, F, G, H, e, f, at, w int32
	var I, au, J, av, aw, ax, K, ay, o, L, p, az, N, aA, aB, aC int32
	var aD, aE, O, aF, aG, q, P, aH, aI, aJ, aK, aL, aM, aN, Q, aO int32
	var aP, R, j, aQ, aR, x, S, aS, y, T, z, aT, U, aU, aV, A int32
	var aW, aX, aY, aZ, a0, a1, a2, V, a3, a4, a5, W, X, a6, B, a7 int32
	var g, k, l, a8, a9, ba, Y, Z, aa, bb, bc, C, bd, be, bf, r int32
	var s, t, u, bg, bh, bi, bj, bk, bl, D, bm, bn, bo int32
	n = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	c = l0
	h = n
	E = n
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	i = n
h:
	aq = m.G1
	if aq != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	H = n
	e = h
	f = d
l:
	at = m.G1
	if at == 0 {
		goto m
	}
n:
	au = m.G1
	J = 0
	if base.B2i32(au == J)|base.B2i32(i == J) != 0 {
		goto o
	}
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	p = c
t:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	B = p
v:
	a7 = m.G1
	if a7 == 0 {
		goto w
	}
	g = B
	k = e
	l = f
b:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	ba = m.G1
	if ba == 0 {
		goto z
	}
	Y = g
	Z = k
	aa = l
A:
	bb = m.G1
	if bb == 0 {
		goto B
	}
	C = Y
C:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
E:
	bf = m.G1
	if bf == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c = ag
	h = ai
	E = ah
	goto f
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = u
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = s
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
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
	i = ap
	goto h
i:
	d = E
	goto j
k:
	if d != 0 {
		g = c
		k = h
		l = d
		goto b
	}
	if c&3 != 0 {
		g = c
		k = h
		l = d
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as&31 != 12 {
		g = c
		k = h
		l = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = F & -2
	H = G
	e = F
	f = G
	goto l
m:
	w = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 27880960 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if I != 0 {
		w = I
		goto G
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn5139(m, f, 27880960)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		r = c
		s = e
		t = f
		u = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	K = c + 20
	if e&1 == 0 {
		goto H
	}
	o = K
I:
	if o == 0 {
		Y = o
		Z = e
		aa = f
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(o+104)))
	if L == 0 {
		goto J
	}
	p = L
	goto t
H:
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	o = ay
	goto I
J:
	m.StepsLeft = b
	return 2
u:
	N = 0
	aA = m.G1
	if aA == 2 {
		goto K
	}
	q = p
	P = N
L:
	aH = m.G1
	if aH == 2 {
		goto M
	}
	Q = N
N:
	aO = m.G1
	if aO == 0 {
		goto O
	}
	j = P
P:
	aQ = m.G1
	if aQ == 0 {
		goto Q
	}
	z = q
R:
	aT = m.G1
	U = 0
	if base.B2i32(aT == U)|base.B2i32(Q == U) != 0 {
		goto S
	}
T:
	aV = m.G1
	if aV == 0 {
		goto U
	}
	A = z
c:
	aW = m.G1
	if aW == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = 1
	a6 = m.G1
	if a6 == X {
		r = p
		s = e
		t = f
		u = X
		goto a
	}
	B = W
	goto v
K:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 8
	aE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	aG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	q = aF
	P = aG
	goto L
W:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = j
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	W = 0
	goto d
M:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	Q = aN
	goto N
O:
	aP = m.G0
	R = aP - 16
	m.G0 = R
	j = R
	goto P
Q:
	if q == 0 {
		goto X
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q+68)))
	x = aR & 16777215
	S = base.B2i32(255 < uint32(x))
	if S == 0 {
		goto Y
	}
	T = S
Z:
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	z = T
	goto R
X:
	A = 2
	goto c
Y:
	aS = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	y = Fn4056(m, aS, x)
	a = m.M
	b = m.StepsLeft
	if y != 2 {
		A = y
		goto c
	}
	T = y
	goto Z
S:
	m.StepsLeft = b - 1
	Fn5129(m, 25184161, j)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto W
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.G0 = j + 16
	W = A
	goto d
w:
	m.StepsLeft = b
	return B
x:
	m.StepsLeft = b - 1
	Fn5140(m, g, 25172694)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		r = g
		s = k
		t = l
		u = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bc = *(*int32)(unsafe.Add(a, _consts[5]))
	C = bc
	goto C
D:
	m.StepsLeft = b - 1
	Fn5099(m, C, 25215606, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		r = C
		s = Z
		t = aa
		u = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, z, f, j, A, B, C, h, i, N, g, O, D, p, q, E int32
	var k, d, c, l, F, P, r, s, t, G, H, I, u, J, v, w int32
	var Q, x, y, n, o, K, L int32
	e = 0
	if l2 < e {
		goto e
	}
	if l2 == 1 {
		goto b
	}
	if 36 < uint32(l2) {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if z != 0 {
		goto f
	}
	p = l0
	q = e
c:
	if l2 != 0 {
		goto g
	}
	E = 10
h:
	k = l0
	d = E
	c = p
	l = q
a:
	F = 1
	P = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	r = int32(*(*int8)(unsafe.Add(b, uint32(P)+uint32(_consts[68]))))
	if r == -1 {
		goto i
	}
	if d <= r {
		y = F
		n = c
		o = e
		goto d
	}
	s = 0
	t = r
	G = c
	H = e
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 1
	u = t + d*s
	if uint32(u) < uint32(t) {
		goto k
	}
	J = H
l:
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(d)*base.I64_extend_i32_u(s))>>32)) != 0 {
		goto m
	}
	v = J
n:
	w = G + 1
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	x = int32(*(*int8)(unsafe.Add(b, uint32(Q)+uint32(_consts[68]))))
	if x == -1 {
		goto o
	}
	if x < d {
		s = u
		t = x
		G = w
		H = v
		goto j
	}
o:
	y = base.B2i32(v == 0)
	n = w
	o = u
d:
	if l1 != 0 {
		goto p
	}
q:
	if y == 0 {
		goto r
	}
	if l != 0 {
		goto s
	}
	L = o
t:
	m.StepsLeft = a
	return L
e:
	*(*int32)(unsafe.Add(b, _consts[33])) = 28
	m.StepsLeft = a
	return 0
f:
	f = l0 + 1
	j = z
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j&255 != 32 {
		goto v
	}
w:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	B = f + 1
	if A != 0 {
		f = B
		j = A
		goto u
	}
	p = B - 1
	q = e
	goto c
b:
	*(*int32)(unsafe.Add(b, _consts[33])) = 28
	m.StepsLeft = a
	return 0
x:
	switch j&255 - 43 {
	case 0:
		C = f
		goto y
	default:
	case 2:
		goto z
	}
	C = f - 1
y:
	h = C
	i = 0
A:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if N != 48 {
		goto B
	}
	g = h + 1
	switch l2 {
	case 0, 16:
		goto C
	default:
		k = g
		d = l2
		c = g
		l = i
		goto a
	}
v:
	if uint32(base.I32_extend8_s(j)-14) < 4294967291 {
		goto x
	}
	goto w
z:
	h = f
	i = 1
	goto A
B:
	p = h
	q = i
	goto c
C:
	O = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if O|32 == 120 {
		goto D
	}
	if l2 != 0 {
		goto E
	}
	D = 8
F:
	k = g
	d = D
	c = g
	l = i
	goto a
D:
	k = g
	d = 16
	c = h + 2
	l = i
	goto a
E:
	D = 16
	goto F
g:
	E = l2
	goto h
i:
	y = F
	n = c
	o = e
	goto d
k:
	J = I
	goto l
m:
	v = I
	goto n
p:
	if c == n {
		goto G
	}
	K = n
H:
	*(*int32)(unsafe.Add(b, uint32(l1))) = K
	goto q
G:
	K = k
	goto H
r:
	*(*int32)(unsafe.Add(b, _consts[33])) = 68
	m.StepsLeft = a
	return -1
s:
	L = 0 - o
	goto t
}
func Fn10640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, T, U, V, W, X, d, Y, Z, aa, ab, ac, ad, ae, c, k int32
	var l, v, D, E, w, af, ag, ah, ai, aj, ak, al, n, am, an, F int32
	var f, o, ao, G, ap, aq, p, ar, q, as, r, at, H, I, au, J int32
	var K, j, s, av, L, x, aw, N, y, O, ax, ay, t, u, az, aA int32
	var P, aB, Q, g, h, aC, aD, aE, aF, aG, R, S, aH, z, A, B int32
	var C, aI, aJ, aK, aL, aM, aN, e, aO, aP, aQ int32
	i = 0
	T = m.G1
	if T == 2 {
		goto e
	}
	c = l0
	k = l1
	l = l2
	v = i
	D = i
	E = i
	w = i
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	n = i
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	f = D
	o = E
j:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(n == G) != 0 {
		goto k
	}
	p = v
l:
	ar = m.G1
	if ar != 0 {
		goto m
	}
	q = base.B2i32(p != 2)
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	r = p
p:
	at = m.G1
	if at == 0 {
		goto q
	}
	t = r
	u = f
r:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	Q = u
t:
	g = t
	h = Q
a:
	aC = m.G1
	if aC == 0 {
		goto u
	}
v:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
	R = g
x:
	S = R
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 28
	X = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = Y
	k = ae
	l = Z
	v = aa
	D = ab
	E = ac
	w = ad
	goto f
c:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = C
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 28
	m.StepsLeft = b
	return 0
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	n = al
	goto h
i:
	an = m.G0
	F = an - 16
	m.G0 = F
	f = 2
	o = F
	goto j
k:
	m.StepsLeft = b - 1
	ap = Fn10634(m, c, k)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		z = v
		A = f
		B = w
		C = 0
		goto c
	}
	p = ap
	goto l
m:
	q = w
	goto n
o:
	if q != 0 {
		S = p
		goto y
	}
	r = base.B2i32(c == 0)
	goto p
q:
	if r != 0 {
		g = r
		h = f
		goto a
	}
	H = c & 3
	if H != 0 {
		g = H
		h = f
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	au = base.B2i32(I&31 != 3)
	if I&31 != 3 {
		g = au
		h = f
		goto a
	}
	J = 0
	if c == J {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	j = c + 4
b:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s == 0 {
		goto A
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if av&8220 != 0 {
		goto B
	}
	N = s
C:
	y = N
D:
	O = *(*int32)(unsafe.Add(a, _consts[69]))
	ax = base.B2i32(y == O)
	if y == O {
		g = ax
		h = J
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+4)))
	t = o + 15
	u = ay
	goto r
d:
	switch c {
	case 0:
		j = 28518452
		goto b
	default:
	case 2:
		goto E
	case 6:
		goto F
	}
	if c&1 != 0 {
		goto G
	}
	K = 28520028
H:
	j = K
	goto b
F:
	j = 28518448
	goto b
E:
	j = 28518444
	goto b
G:
	K = 28518380
	goto H
A:
	y = 0
	goto D
B:
	L = s
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(L+20)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if aw&8220 != 0 {
		L = x
		goto I
	}
	N = x
	goto C
s:
	m.StepsLeft = b - 1
	aA = Fn10640(m, u, t, l)
	a = m.M
	b = m.StepsLeft
	P = 1
	aB = m.G1
	if aB == P {
		z = t
		A = u
		B = q
		C = P
		goto c
	}
	Q = aA
	goto t
u:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aD)
	goto v
w:
	m.StepsLeft = b - 1
	aF = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		z = g
		A = h
		B = q
		C = 2
		goto c
	}
	R = aF
	goto x
z:
	m.G0 = o + 16
	m.StepsLeft = b
	return S
}
func Fn10679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, R, S, T, U, V, c, W, X, Y, Z, aa, ab, ac, i, f int32
	var j, k, C, D, p, ad, ae, af, ag, ah, ai, aj, l, ak, al, q int32
	var am, r, d, s, an, E, ao, ap, g, aq, n, ar, t, as, at, u int32
	var au, av, aw, F, G, ax, v, ay, az, aA, aB, aC, H, aD, aE, I int32
	var J, aF, aG, aH, aI, aJ, aK, aL, K, aM, aN, w, aO, aP, x, y int32
	var aQ, L, aR, aS, aT, aU, aV, aW, aX, aY, N, aZ, a0, a1, a2, a3 int32
	var a4, o, O, P, Q, z, A, B, a5, a6, a7, a8, a9, ba, e, bb int32
	var bc, bd int32
	h = 0
	R = m.G1
	if R == 2 {
		goto b
	}
	i = l0
	f = l1
	j = l2
	k = l3
	C = h
	D = h
	p = h
c:
	ad = m.G1
	if ad == 2 {
		goto d
	}
	l = h
e:
	ak = m.G1
	if ak == 0 {
		goto f
	}
	d = C
	s = D
g:
	an = m.G1
	E = 0
	if base.B2i32(an == E)|base.B2i32(l == E) != 0 {
		goto h
	}
	g = s
i:
	aq = m.G1
	if aq != 0 {
		goto j
	}
	n = d + 15
k:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
	u = n
m:
	au = m.G1
	av = m.G1
	if av != 0 {
		goto n
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	F = base.B2i32(aw != 1)
o:
	if F != 0 {
		goto p
	}
	G = 1
q:
	if G != 0 {
		goto r
	}
s:
	a4 = m.G1
	if a4 == 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return
b:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 28
	V = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = W
	f = ac
	j = X
	k = Y
	C = Z
	D = aa
	p = ab
	goto c
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = B
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 28
	m.StepsLeft = b
	return
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	l = aj
	goto e
f:
	al = m.G0
	q = al - 16
	m.G0 = q
	if f != 0 {
		goto v
	}
	r = 2
w:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	d = q
	s = r
	goto g
v:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	r = am
	goto w
h:
	m.StepsLeft = b - 1
	ao = Fn10680(m, i)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		z = i
		A = s
		B = 0
		goto a
	}
	g = ao
	goto i
j:
	n = i
	goto k
l:
	t = 1
	m.StepsLeft = b - 1
	as = Fn10665(m, g, t, n)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == t {
		z = n
		A = g
		B = t
		goto a
	}
	u = as
	goto m
n:
	F = p
	goto o
p:
	G = au
	goto q
r:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	a3 = m.G1
	if a3 == 0 {
		goto z
	}
	goto s
x:
	v = 0
	ay = m.G1
	if ay == 2 {
		goto A
	}
	I = v
	J = v
B:
	aF = m.G1
	if aF == 2 {
		goto C
	}
	K = v
D:
	aM = m.G1
	if aM == 0 {
		goto E
	}
	x = I
	y = J
F:
	aQ = m.G1
	L = 0
	if base.B2i32(aQ == L)|base.B2i32(K == L) != 0 {
		goto G
	}
H:
	aS = m.G1
	if aS == 0 {
		goto I
	}
J:
	a2 = m.G1
	if a2 == 1 {
		z = u
		A = g
		B = 2
		goto a
	}
	goto y
A:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 8
	aC = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	aE = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = aE
	J = aD
	goto B
K:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(N))) = y
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = x
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 8
	goto J
C:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	K = aL
	goto D
E:
	aN = m.G0
	w = aN - 16
	m.G0 = w
	aO = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	aP = Fn10037(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	x = aO
	y = w
	goto F
G:
	m.StepsLeft = b - 1
	Fn5099(m, x, 25210994, y)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto K
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	o = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(o+20))) = 4985
	if k != 0 {
		goto L
	}
	O = 4986
M:
	*(*int32)(unsafe.Add(a, uint32(o+16))) = O
	if j != 0 {
		goto N
	}
	P = 4987
O:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = P
	Q = 8
	*(*int32)(unsafe.Add(a, uint32(o+Q))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + Q
	m.G0 = d + 16
	goto u
L:
	O = k
	goto M
N:
	P = j
	goto O
}
func Fn10755(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ao, ap, aq, ar, as, n, at, au, av, aw, c, f, C, D, ax int32
	var ay, az, aA, aB, aC, aD, z, aE, aF, E, o, g, aG, F, G, p int32
	var H, aH, I, aI, h, aJ, J, aK, aL, q, aM, K, r, s, aN, aO int32
	var L, aP, A, aQ, N, O, t, P, aR, i, u, aS, aT, Q, R, S int32
	var aU, d, v, j, w, T, aV, U, V, k, W, X, Y, aW, Z, aa int32
	var ab, ac, B, aX, ad, ae, af, ag, ah, aY, aZ, ai, a0, e, aj, ak int32
	var x, a1, al, am, an, a2, a3, a4, a5, a6, a7, y, a8, a9, ba int32
	l = 0
	ao = m.G1
	if ao == 2 {
		goto g
	}
	c = l0
	f = l1
	C = l
	D = l
h:
	ax = m.G1
	if ax == 2 {
		goto i
	}
	z = l
j:
	aE = m.G1
	if aE == 0 {
		goto k
	}
	o = C
	g = D
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	p = o
	H = l
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	h = p
p:
	aJ = m.G1
	J = 0
	if base.B2i32(aJ == J)|base.B2i32(z == J) != 0 {
		goto q
	}
	q = c
r:
	aM = m.G1
	if aM == 0 {
		goto s
	}
	r = q
	s = h
t:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(z == 1) != 0 {
		goto u
	}
	A = r
v:
	aQ = m.G1
	if aQ == 0 {
		goto w
	}
	O = A
	t = s
x:
	if t&131072 != 0 {
		goto y
	}
	P = 1610612736
z:
	aR = m.G1
	if aR == 0 {
		R = t
		S = P
		goto A
	}
	i = O
	u = t
b:
	aS = m.G1
	if aS != 0 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	Q = aT
C:
	R = u
	S = Q
A:
	aU = m.G1
	if aU == 0 {
		goto D
	}
	ak = R
E:
	x = ak
c:
	a1 = m.G1
	if a1 == 0 {
		goto F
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
	au = *(*int32)(unsafe.Add(a, uint32(n)+4))
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = at
	f = au
	C = av
	D = aw
	goto h
d:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = an
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(y))) = al
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = g
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 16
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
	z = aD
	goto j
k:
	aF = m.G0
	E = aF - 16
	m.G0 = E
	o = base.B2i32(c == 0)
	g = E
	goto l
m:
	if o != 0 {
		i = c
		u = o
		goto b
	}
	F = c & 3
	if F != 0 {
		i = c
		u = F
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	p = G
	H = base.B2i32(G&31 != 26)
	goto n
o:
	if base.B2i32(H == 0)&base.B2i32(p&127002 != 53274) != 0 {
		O = c
		t = p
		goto x
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	aI = base.B2i32(I&4 == 0)
	if I&4 == 0 {
		i = c
		u = aI
		goto b
	}
	h = 0
	goto p
q:
	m.StepsLeft = b - 1
	aK = Fn10710(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		al = c
		am = h
		an = 0
		goto d
	}
	q = aK
	goto r
s:
	if q == 0 {
		x = h
		goto c
	}
	K = q + 12
	if K == 0 {
		x = h
		goto c
	}
	r = K
	s = g + 12
	goto t
u:
	m.StepsLeft = b - 1
	aO = Fn9464(m, r, f, s)
	a = m.M
	b = m.StepsLeft
	L = 1
	aP = m.G1
	if aP == L {
		al = r
		am = s
		an = L
		goto d
	}
	A = aO
	goto v
w:
	if A != 0 {
		goto G
	}
	N = 0
H:
	x = N
	goto c
G:
	N = 6
	goto H
y:
	P = 1879048193
	goto z
B:
	Q = i
	goto C
D:
	d = 0
	if 174 < uint32(f) {
		goto I
	}
	v = f
J:
	j = *(*int32)(unsafe.Add(a, _consts[71]))
	w = j + S&524287*20
	T = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if T == 0 {
		goto e
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if uint32(aV) < 10 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, _consts[72]))
	V = U + T<<4 - 16
	if V == 0 {
		e = d
		goto a
	}
	k = V
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if v != W {
		goto L
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ag = j + aW&524287*20
M:
	ah = 20
	aY = base.I32_div_s(ag-j, ah)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j+aY&524287*ah+16))))
	ai = 1
	a0 = aZ - ai
	*(*uint8)(unsafe.Add(a, uint32(g+11))) = uint8(a0)
	e = ai
a:
	if e != 0 {
		goto N
	}
	aj = d
O:
	ak = aj
	goto E
I:
	v = int32(uint32(f) >> 4)
	goto J
e:
	ab = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if ab == 524287 {
		e = d
		goto a
	}
	ac = ab
	B = w
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if aX == v {
		ag = B
		goto M
	}
	ad = 524287
	ae = j + ac&ad*20
	af = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if af != ad {
		ac = af
		B = ae
		goto P
	}
	e = d
	goto a
Q:
	e = d
	goto a
f:
	aa = U + Z<<4 - 16
	if aa != 0 {
		k = aa
		goto K
	}
	goto Q
L:
	if uint32(v) < uint32(W) {
		goto R
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if Y != 0 {
		Z = Y
		goto f
	}
	e = d
	goto a
R:
	X = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if X == 0 {
		e = d
		goto a
	}
	Z = X
	goto f
N:
	aj = 6
	goto O
F:
	m.G0 = g + 16
	m.StepsLeft = b
	return x
}
func Fn10827(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aA, aB, aC, aD, aE, f, aF, aG, aH, aI, aJ, c, d, V, W int32
	var X, aK, aL, aM, aN, aO, aP, aQ, i, aR, aS, Y, e, D, aT, aU int32
	var aV, E, aW, aX, F, aY, aZ, Z, a0, a1, j, k, G, H, a2, aa int32
	var l, a3, a4, a5, a6, a7, n, a8, a9, ba, bb, I, ab, ac, ad, bc int32
	var bd, be, bf, bg, bh, bi, J, bj, bk, K, bl, o, p, L, q, bm int32
	var ae, bn, bo, r, bp, bq, af, ag, br, bs, ah, bt, ai, aj, bu, ak int32
	var al, bv, bw, bx, by, bz, bA, s, bB, bC, bD, am, bE, t, bF, bG int32
	var bH, u, v, bI, w, bJ, bK, bL, bM, bN, x, bO, bP, bQ, bR, N int32
	var an, ao, ap, bS, bT, bU, bV, bW, bX, bY, O, bZ, b0, P, b1, y int32
	var z, Q, A, b2, aq, b3, b4, B, b5, b6, ar, as, b7, b8, at, b9 int32
	var au, av, ca, aw, ax, cb, cc, cd, ce, cf, cg, C, ch, ci, cj, ay int32
	var az, ck, R, cl, cm, cn, co, cp, S, T, U, cq, cr, cs, ct, cu int32
	var cv, g, cw, cx, cy int32
	h = 0
	aA = m.G1
	if aA == 2 {
		goto k
	}
	c = l0
	d = l1
	V = h
	W = h
	X = h
l:
	aK = m.G1
	if aK == 2 {
		goto m
	}
	i = h
n:
	aR = m.G1
	if aR == 0 {
		goto o
	}
	e = W
	D = X
p:
	aT = m.G1
	if aT == 0 {
		goto q
	}
	k = c
	G = V
	H = D
r:
	a2 = m.G1
	aa = 0
	if base.B2i32(a2 == aa)|base.B2i32(i == aa) != 0 {
		goto s
	}
	t = k
t:
	bF = m.G1
	if bF == 0 {
		goto u
	}
	v = d
v:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	R = v
x:
	cl = m.G1
	if cl == 0 {
		goto y
	}
z:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
B:
	co = m.G1
	if co == 0 {
		goto C
	}
a:
	cp = m.G1
	if cp == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
k:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = aF
	d = aG
	V = aJ
	W = aH
	X = aI
	goto l
b:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = U
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	m.StepsLeft = b
	return
m:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	i = aQ
	goto n
o:
	aS = m.G0
	Y = aS - 16
	m.G0 = Y
	e = Y
	D = base.B2i32(c == 0)
	goto p
q:
	if D != 0 {
		goto a
	}
	if c == d {
		goto a
	}
	if c&3 != 0 {
		E = c
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&31 != 28 {
		E = c
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+4)))
	E = aV
e:
	if d&3 != 0 {
		F = d
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW&31 != 28 {
		F = d
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+4)))
	F = aX
f:
	if E == F {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[62]))
	if l2&1 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	aZ = Fn10035(m, l2)
	a = m.M
	b = m.StepsLeft
	Z = aZ
G:
	if c == 0 {
		j = c
		goto c
	}
	if c&3 != 0 {
		j = c
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0&31 != 28 {
		j = c
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	j = a1
c:
	k = j
	G = Z
	H = aY
	goto r
F:
	Z = l2<<8 | 14
	goto G
s:
	l = 0
	a3 = m.G1
	if a3 == 2 {
		goto H
	}
	I = k
	ab = l
	ac = l
	ad = l
I:
	bc = m.G1
	if bc == 2 {
		goto J
	}
	J = l
K:
	bj = m.G1
	if bj == 0 {
		goto L
	}
	o = I
	p = ab
	L = ac
	q = ad
M:
	bm = m.G1
	ae = 0
	if base.B2i32(bm == ae)|base.B2i32(J == ae) != 0 {
		goto N
	}
	r = o
O:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto P
	}
	af = base.B2i32(r == 2)
Q:
	if af != 0 {
		goto R
	}
	ag = 1
S:
	if ag != 0 {
		goto T
	}
	aj = p
U:
	bu = m.G1
	if bu == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bE = m.G1
	if bE == 1 {
		S = k
		T = d
		U = 0
		goto b
	}
	t = am
	goto t
H:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	I = a8
	ab = ba
	ac = bb
	ad = a9
	goto I
h:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = al
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	am = 0
	goto g
J:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	J = bi
	goto K
L:
	bk = m.G0
	K = bk - 16
	m.G0 = K
	m.StepsLeft = b - 1
	bl = Fn7655(m, I)
	a = m.M
	b = m.StepsLeft
	o = bl
	p = 2
	L = K
	q = K + 15
	goto M
N:
	m.StepsLeft = b - 1
	bn = Fn10640(m, o, q, 4972)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		ak = o
		al = 0
		goto h
	}
	r = bn
	goto O
P:
	af = q
	goto Q
R:
	ag = bp
	goto S
T:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(J == 1) != 0 {
		goto W
	}
	ai = p
X:
	aj = ai
	goto U
W:
	m.StepsLeft = b - 1
	bs = Fn9594(m, r)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bt = m.G1
	if bt == ah {
		ak = r
		al = ah
		goto h
	}
	ai = bs
	goto X
V:
	m.G0 = L + 16
	am = aj
	goto g
u:
	if d == 0 {
		u = d
		goto d
	}
	if d&3 != 0 {
		u = d
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if bG&31 != 28 {
		u = d
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d+4)))
	u = bH
d:
	v = u
	goto v
w:
	w = 0
	bJ = m.G1
	if bJ == 2 {
		goto Y
	}
	N = v
	an = w
	ao = w
	ap = w
Z:
	bS = m.G1
	if bS == 2 {
		goto aa
	}
	O = w
ab:
	bZ = m.G1
	if bZ == 0 {
		goto ac
	}
	y = N
	z = an
	Q = ao
	A = ap
ad:
	b2 = m.G1
	aq = 0
	if base.B2i32(b2 == aq)|base.B2i32(O == aq) != 0 {
		goto ae
	}
	B = y
af:
	b5 = m.G1
	b6 = m.G1
	if b6 != 0 {
		goto ag
	}
	ar = base.B2i32(B == 2)
ah:
	if ar != 0 {
		goto ai
	}
	as = 1
aj:
	if as != 0 {
		goto ak
	}
	av = z
al:
	ca = m.G1
	if ca == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	az = 1
	ck = m.G1
	if ck == az {
		S = t
		T = v
		U = az
		goto b
	}
	R = ay
	goto x
Y:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 16
	bN = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(x)))
	bP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	N = bO
	an = bQ
	ao = bR
	ap = bP
	goto Z
j:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ax
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aw
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	ay = 0
	goto i
aa:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	O = bY
	goto ab
ac:
	b0 = m.G0
	P = b0 - 16
	m.G0 = P
	m.StepsLeft = b - 1
	b1 = Fn7655(m, N)
	a = m.M
	b = m.StepsLeft
	y = b1
	z = 2
	Q = P
	A = P + 15
	goto ad
ae:
	m.StepsLeft = b - 1
	b3 = Fn10640(m, y, A, 4972)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		aw = y
		ax = 0
		goto j
	}
	B = b3
	goto af
ag:
	ar = A
	goto ah
ai:
	as = b5
	goto aj
ak:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(O == 1) != 0 {
		goto an
	}
	au = z
ao:
	av = au
	goto al
an:
	m.StepsLeft = b - 1
	b8 = Fn9594(m, B)
	a = m.M
	b = m.StepsLeft
	at = 1
	b9 = m.G1
	if b9 == at {
		aw = B
		ax = at
		goto j
	}
	au = b8
	goto ao
am:
	m.G0 = Q + 16
	ay = av
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	goto z
A:
	m.StepsLeft = b - 1
	Fn5099(m, H, 25385966, e)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		S = t
		T = R
		U = 2
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = e + 16
	goto E
}
func Fn10867(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, Y, Z, aa, ab, ac, f, ad, ae, af, ag, ah, D, E, F, G int32
	var l, ai, aj, ak, al, am, an, ao, h, ap, aq, n, o, ar, p, d int32
	var q, i, as, H, I, at, au, av, aw, ax, r, ay, az, aA, s, t int32
	var u, aB, aC, aD, aE, aF, aG, aH, J, aI, j, aJ, K, aK, aL, L int32
	var aM, aN, aO, aP, aQ, aR, aS, v, aT, aU, aV, N, aW, b, aX, k int32
	var aY, aZ, O, a0, a1, a2, P, Q, w, a3, a4, a5, R, a6, S, x int32
	var T, U, a7, V, y, a8, a9, W, X, ba, z, A, B, C, bb, bc int32
	var bd, be, bf, bg, g, bh, bi, bj int32
	e = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	D = e
	E = e
	F = e
	G = e
	l = e
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	h = e
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	p = D
	d = E
	q = F
	i = G
i:
	as = m.G1
	H = 0
	if base.B2i32(as == H)|base.B2i32(h == H) != 0 {
		goto j
	}
	b = p
k:
	aX = m.G1
	if aX != 0 {
		goto l
	}
	k = base.B2i32(d == 0)
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
o:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
q:
	a1 = m.G1
	if a1 == 0 {
		w = d
		goto b
	}
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	Q = d
t:
	w = Q
b:
	a3 = m.G1
	a4 = m.G1
	if a4 != 0 {
		goto u
	}
	a5 = 2
	*(*uint8)(unsafe.Add(a, uint32(b+16))) = uint8(a5)
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = R
	a6 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	S = *(*int32)(unsafe.Add(a, uint32(a6+156)))
	x = S
	T = base.B2i32(S == R)
v:
	if T != 0 {
		goto w
	}
	U = 1
x:
	if U != 0 {
		goto y
	}
	X = b
z:
	ba = m.G1
	if ba == 0 {
		goto A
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
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = ad
	E = ah
	F = ae
	G = af
	l = ag
	goto e
a:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = C
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 20
	m.StepsLeft = c
	return 0
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	h = ao
	goto g
h:
	aq = m.G0
	n = aq - 16
	m.G0 = n
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	p = o
	d = ar
	q = n
	i = o
	goto i
j:
	I = 2
	at = m.G1
	if at == I {
		goto B
	}
	s = 1
	t = I
	u = 20
C:
	aB = m.G1
	if aB == 2 {
		goto D
	}
	J = 0
E:
	aI = m.G1
	if aI == 0 {
		goto F
	}
	j = s
G:
	aJ = m.G1
	K = 0
	if base.B2i32(aJ == K)|base.B2i32(J == K) != 0 {
		goto H
	}
	L = j
I:
	aM = m.G1
	if aM == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aW = m.G1
	if aW == 1 {
		z = p
		A = d
		B = l
		C = 0
		goto a
	}
	b = N
	goto k
B:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 12
	ax = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = ay
	t = az
	u = aA
	goto C
K:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 12
	N = 0
	goto c
D:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	J = aH
	goto E
F:
	j = s<<12 | 0 | 26
	goto G
H:
	m.StepsLeft = c - 1
	aK = Fn5665(m, t, j, u)
	a = m.M
	c = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto K
	}
	L = aK
	goto I
J:
	N = L
	goto c
l:
	k = l
	goto m
n:
	if k != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	if d&3 != 0 {
		w = d
		goto b
	}
	goto o
p:
	m.StepsLeft = c - 1
	Fn5669(m, b, d)
	a = m.M
	c = m.StepsLeft
	O = 1
	a0 = m.G1
	if a0 == O {
		z = b
		A = d
		B = k
		C = O
		goto a
	}
	goto q
s:
	P = b + 8
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = P
	goto t
u:
	x = w
	T = i
	goto v
w:
	U = a3
	goto x
y:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	W = b
M:
	X = W
	goto z
L:
	V = 2
	y = 0
	m.StepsLeft = c - 1
	a8 = Fn10864(m, x, V, y, b, y, y)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		z = b
		A = x
		B = k
		C = V
		goto a
	}
	W = a8
	goto M
A:
	m.G0 = q + 16
	m.StepsLeft = c
	return X
}
func Fn11117(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ab, ac, ad, ae, af, e, ag, ah, ai, aj, ak, l, n, E, F int32
	var G, al, am, an, ao, ap, aq, ar, o, as, at, H, p, q, au, I int32
	var J, K, L, d, r, s, t, N, av, O, aw, u, P, i, v, w int32
	var f, x, ax, Q, R, S, ay, az, aA, aB, aC, y, aD, aE, aF, j int32
	var z, A, aG, aH, aI, aJ, aK, aL, aM, B, aN, T, aO, aP, C, aQ int32
	var U, aR, aS, V, W, aT, aU, aV, aW, aX, aY, D, aZ, a0, a1, a2 int32
	var a3, k, a4, g, a5, X, a6, Y, a7, Z, aa, a8, a9, ba, bb, bc int32
	var bd, h, be, bf, bg int32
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
	k = x
o:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	Y = k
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
	h = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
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
	q = *(*int32)(unsafe.Add(a, _consts[17]))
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
	i = d
	v = s
t:
	if v == 858980353 {
		f = i
		goto a
	}
	if v == 1145307137 {
		f = i
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(i-4)))
	if w != 0 {
		k = w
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
	i = u
	v = P & 2147418113
	goto t
l:
	R = 2
	S = 0
	ay = m.G1
	if ay == R {
		goto v
	}
	j = 25235692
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
	C = j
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
	j = aD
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
	aO = Fn11213(m, j, z, A)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		V = j
		W = 0
		goto c
	}
	C = aO
	goto A
B:
	m.StepsLeft = b - 1
	Fn5273(m, C)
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
	g = 0
	m.StepsLeft = b - 1
	a5 = Fn11113(m, r, k, l, n, g, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	X = 1
	a6 = m.G1
	if a6 == X {
		Z = k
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
func Fn11119(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ag, ah, ai, aj, ak, i, al, am, an, ao, s, I, J, K, ap int32
	var aq, ar, as, at, au, av, t, aw, ax, L, j, u, ay, N, O, P int32
	var d, e, Q, v, k, R, az, S, aA, w, T, l, f, x, y, g int32
	var h, z, A, aB, U, V, W, aC, aD, aE, aF, aG, B, aH, aI, aJ int32
	var n, C, D, aK, aL, aM, aN, aO, aP, aQ, E, aR, X, aS, aT, F int32
	var aU, Y, aV, aW, Z, aa, aX, aY, aZ, a0, a1, a2, G, a3, a4, a5 int32
	var a6, a7, o, ab, a8, H, a9, p, q, ba, bb, ac, bc, ad, ae, af int32
	var bd, be, bf, bg, bh, bi, r, bj, bk, bl int32
	c = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	s = l0
	I = c
	J = c
	K = c
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	t = c
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	d = s
	e = I
	Q = c
	v = J
	k = K
	R = c
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	z = d
	A = e
k:
	aB = m.G1
	U = 0
	if base.B2i32(aB == U)|base.B2i32(t == U) != 0 {
		goto l
	}
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	o = z
	ab = A
o:
	a8 = m.G1
	if a8 != 0 {
		goto p
	}
	H = k + 12
q:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
	ac = o
s:
	bc = m.G1
	if bc == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = al
	I = am
	J = ao
	K = an
	goto e
b:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = af
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = v
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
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
	t = av
	goto g
h:
	ax = m.G0
	L = 16
	j = ax - L
	m.G0 = j
	u = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	ay = *(*int32)(unsafe.Add(a, uint32(u+8)))
	N = *(*int32)(unsafe.Add(a, uint32(ay+L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = O & 2147418113
	d = N
	e = P
	Q = base.B2i32(P == 858980353)
	v = u
	k = j
	R = O
	goto i
j:
	if Q != 0 {
		g = d
		h = e
		goto a
	}
	if e == 1145307137 {
		g = d
		h = e
		goto a
	}
	if R&2 == 0 {
		goto u
	}
	l = d
	f = e
v:
	if f == 858980353 {
		g = l
		h = f
		goto a
	}
	x = base.B2i32(f == 1145307137)
	if f == 1145307137 {
		g = l
		h = x
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l-4)))
	if y != 0 {
		o = y
		ab = x
		goto o
	}
	g = y
	h = x
a:
	z = g
	A = h
	goto k
u:
	S = d
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(S-4)))
	w = aA & -4
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if T&2 == 0 {
		S = w
		goto w
	}
	l = w
	f = T & 2147418113
	goto v
l:
	V = 2
	W = 0
	aC = m.G1
	if aC == V {
		goto x
	}
	n = 25235692
	C = V
	D = W
y:
	aK = m.G1
	if aK == 2 {
		goto z
	}
	E = W
A:
	aR = m.G1
	X = 0
	if base.B2i32(aR == X)|base.B2i32(E == X) != 0 {
		goto B
	}
	F = n
C:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(E == 1) != 0 {
		goto D
	}
E:
	aW = m.G1
	if aW == 0 {
		goto F
	}
G:
	a6 = m.G1
	if a6 == 1 {
		ad = z
		ae = A
		af = 0
		goto b
	}
	goto m
x:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 12
	aG = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	aI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = aH
	C = aI
	D = aJ
	goto y
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aa
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 12
	goto G
z:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	E = aQ
	goto A
B:
	m.StepsLeft = b - 1
	aS = Fn11213(m, n, C, D)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		Z = n
		aa = 0
		goto c
	}
	F = aS
	goto C
D:
	m.StepsLeft = b - 1
	Fn5273(m, F)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aV = m.G1
	if aV == Y {
		Z = F
		aa = Y
		goto c
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	H = ab
	goto q
r:
	p = 1
	q = 0
	m.StepsLeft = b - 1
	ba = Fn11113(m, v, o, p, H, q, q, q, q, p)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == p {
		ad = o
		ae = H
		af = p
		goto b
	}
	ac = ba
	goto s
t:
	m.G0 = k + 16
	m.StepsLeft = b
	return ac
}
func Fn11185(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bE, bF, bG, bH, bI, B, bJ, bK, bL, bM, h, aa, ab, aE, bN int32
	var bO, bP, bQ, bR, bS, bT, i, bU, bV, aF, j, bW, aG, ac, bX, bY int32
	var bZ, b0, b1, aH, b2, b3, aI, ad, b4, b5, b6, b7, b8, b9, ca, ae int32
	var cb, cc, C, cd, aJ, ce, cf, d, cg, ch, af, ci, cj, aK, ck, cl int32
	var cm, aL, aM, aN, cn, co, cp, cq, cr, cs, aO, ct, cu, cv, aP, cw int32
	var e, cx, D, cy, q, cz, cA, cB, cC, cD, k, cE, cF, cG, cH, cI int32
	var cJ, E, ag, aQ, aR, aS, aT, cK, cL, cM, cN, cO, cP, cQ, aU, cR int32
	var aV, aW, cS, aX, aY, aZ, ah, a0, F, ai, a1, aj, cT, cU, a2, f int32
	var ak, cV, cW, cX, cY, cZ, a3, al, am, c0, a4, a5, c1, c2, c3, an int32
	var a6, a7, c4, c5, c6, c7, c8, c9, da, db, l, dc, dd, de, G, a8 int32
	var df, ao, dg, dh, H, a9, ap, ba, di, bb, dj, dk, bc, r, I, dl int32
	var s, dm, dn, do, dp, dq, n, dr, ds, dt, du, dv, dw, J, aq, bd int32
	var be, bf, bg, dx, dy, dz, dA, dB, dC, dD, bh, dE, bi, bj, dF, bk int32
	var bl, bm, ar, bn, K, as, bo, at, dG, dH, bp, g, au, dI, dJ, dK int32
	var dL, dM, bq, av, aw, dN, br, bs, dO, dP, dQ, ax, bt, bu, dR, dS int32
	var dT, dU, dV, dW, dX, dY, o, dZ, d0, d1, L, d2, N, d3, bv, ay int32
	var az, d4, d5, d6, aA, d7, aB, d8, d9, ea, eb, ec, aC, ed, ee, ef int32
	var c, bw, t, eg, eh, ei, ej, ek, el, em, u, en, v, eo, O, P int32
	var Q, ep, bx, eq, by, er, es, et, bz, p, eu, ev, R, bA, ew, bB int32
	var ex, ey, ez, bC, eA, S, T, eB, bD, eC, eD, eE, U, V, eF, eG int32
	var eH, W, X, Y, eI, eJ, eK, eL, eM, eN, aD, eO, eP, eQ, eR, eS int32
	var w, x, y, z, eT, eU, eV, eW, eX, eY, Z, eZ, e0, e1 int32
	_, _, _ = cj, c1, dO
	A = 0
	bE = m.G1
	if bE == 2 {
		goto k
	}
	h = l0
	aa = A
	ab = A
	aE = A
l:
	bN = m.G1
	if bN == 2 {
		goto m
	}
	i = A
n:
	bU = m.G1
	if bU == 0 {
		goto o
	}
	j = aE
p:
	bW = m.G1
	aG = 0
	if base.B2i32(bW == aG)|base.B2i32(i == aG) != 0 {
		goto q
	}
	e = ab
r:
	cx = m.G1
	if cx == 0 {
		goto s
	}
	D = aa
t:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	ao = D
v:
	dg = m.G1
	dh = m.G1
	if dh != 0 {
		goto w
	}
	H = base.B2i32(ao == 0)
x:
	if H != 0 {
		goto y
	}
	a9 = 1
z:
	if a9 != 0 {
		goto A
	}
	ay = h
	az = H
B:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
	aA = ay
D:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(i == 4) != 0 {
		goto E
	}
F:
	eS = m.G1
	if eS == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 16
	bI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	bK = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	h = bJ
	aa = bM
	ab = bL
	aE = bK
	goto l
a:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = z
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = w
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = y
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 16
	m.StepsLeft = b
	return 0
m:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	i = bT
	goto n
o:
	bV = m.G0
	aF = bV - 16
	m.G0 = aF
	j = aF
	goto p
q:
	ac = 0
	bX = m.G1
	if bX == 2 {
		goto H
	}
	aI = ac
	ad = ac
I:
	b4 = m.G1
	if b4 == 2 {
		goto J
	}
	ae = ac
K:
	cb = m.G1
	if cb == 0 {
		goto L
	}
	C = aI
M:
	cd = m.G1
	aJ = 0
	if base.B2i32(cd == aJ)|base.B2i32(ae == aJ) != 0 {
		goto N
	}
	d = C
O:
	cg = m.G1
	if cg == 0 {
		goto P
	}
	af = ad
Q:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(ae == 1) != 0 {
		goto R
	}
S:
	cl = m.G1
	if cl == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cw = m.G1
	if cw == 1 {
		w = h
		x = aa
		y = ab
		z = 0
		goto a
	}
	e = aP
	goto r
H:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 8
	b1 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = b2
	ad = b3
	goto I
j:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aN
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	aP = 0
	goto i
J:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	ae = ca
	goto K
L:
	cc = *(*int32)(unsafe.Add(a, _consts[2]))
	C = cc
	goto M
N:
	m.StepsLeft = b - 1
	ce = Fn5665(m, C, 8, 40)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aL = C
		aM = ad
		aN = 0
		goto j
	}
	d = ce
	goto O
P:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 2
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ch | 16777216
	af = d + 16
	goto Q
R:
	m.StepsLeft = b - 1
	cj = Fn9448(m, af, 27761600, 0)
	a = m.M
	b = m.StepsLeft
	aK = 1
	ck = m.G1
	if ck == aK {
		aL = d
		aM = af
		aN = aK
		goto j
	}
	goto S
T:
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cm | 32768
	m.StepsLeft = b - 1
	Fn5671(m, d)
	a = m.M
	b = m.StepsLeft
	aP = d
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	D = j + 12
	goto t
u:
	q = 0
	cz = m.G1
	if cz == 2 {
		goto U
	}
	E = h
	ag = D
	aQ = q
	aR = q
	aS = q
	aT = q
V:
	cK = m.G1
	if cK == 2 {
		goto W
	}
	aU = q
X:
	cR = m.G1
	if cR == 0 {
		goto Y
	}
	aY = E
	aZ = aQ
	ah = aR
	a0 = aT
Z:
	F = aY
	ai = aZ
	a1 = aS
	aj = a0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = m.G1
	if cT == 0 {
		goto ab
	}
	f = ai
	ak = a1
ac:
	cV = m.G1
	if cV == 0 {
		goto ad
	}
	al = f
	am = ak
ae:
	c0 = m.G1
	a4 = 0
	if base.B2i32(c0 == a4)|base.B2i32(aU == a4) != 0 {
		goto af
	}
b:
	c3 = m.G1
	if c3 == 0 {
		goto ag
	}
ah:
	c5 = m.G1
	if c5 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a8 = 1
	df = m.G1
	if df == a8 {
		w = h
		x = D
		y = e
		z = a8
		goto a
	}
	ao = G
	goto v
U:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 24
	cD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	E = cE
	ag = cF
	aQ = cG
	aR = cJ
	aS = cH
	aT = cI
	goto V
aj:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = a5
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ah
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 24
	G = 0
	goto c
W:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aU = cQ
	goto X
Y:
	if E == 0 {
		goto ak
	}
	aV = E + 4
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	cS = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	if cS == 0 {
		goto al
	}
	aX = 0
	aY = aX
	aZ = aW
	ah = aV
	a0 = aX
	goto Z
ak:
	G = 0
	goto c
al:
	G = 1
	goto c
ab:
	cU = *(*int32)(unsafe.Add(a, uint32(ai+24)))
	a2 = *(*int32)(unsafe.Add(a, uint32(cU+F)))
	f = a2
	ak = base.B2i32(a2 == 0)
	goto ac
ad:
	if ak != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	cW = Fn10047(m, f)
	a = m.M
	b = m.StepsLeft
	if cW == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	cX = Fn8125(m, f)
	a = m.M
	b = m.StepsLeft
	if cX != 0 {
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if f&1 != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	cZ = Fn10035(m, f)
	a = m.M
	b = m.StepsLeft
	a3 = cZ
an:
	al = a3
	am = cY
	goto ae
am:
	a3 = f<<8 | 14
	goto an
af:
	a5 = 0
	m.StepsLeft = b - 1
	c1 = Fn6038(m, am, al, 5089, a5)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto aj
	}
	goto b
ag:
	an = aj + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	c4 = base.B2i32(uint32(an) < uint32(a7))
	if uint32(an) < uint32(a7) {
		F = F + 4
		ai = a6
		a1 = c4
		aj = an
		goto aa
	}
	goto ah
ai:
	G = 1
	goto c
w:
	H = ao
	goto x
y:
	a9 = dg
	goto z
A:
	ap = h
	ba = H
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = m.G1
	if di == 0 {
		goto ap
	}
	r = ap
	I = ba
aq:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(i == 2) != 0 {
		goto ar
	}
	N = I
as:
	d3 = m.G1
	if N != 0 {
		goto at
	}
	bv = 1
au:
	if bv == 0 {
		ap = r
		ba = N
		goto ao
	}
	ay = r
	az = N
	goto B
ap:
	bb = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bb+86))))
	if dj&32 != 0 {
		goto av
	}
	bc = 0
aw:
	r = bc
	I = j + 12
	goto aq
av:
	dk = *(*int32)(unsafe.Add(a, uint32(bb+104)))
	bc = dk
	goto aw
ar:
	s = 0
	dm = m.G1
	if dm == 2 {
		goto ax
	}
	J = r
	aq = I
	bd = s
	be = s
	bf = s
	bg = s
ay:
	dx = m.G1
	if dx == 2 {
		goto az
	}
	bh = s
aA:
	dE = m.G1
	if dE == 0 {
		goto aB
	}
	bl = J
	bm = bd
	ar = be
	bn = bg
aC:
	K = bl
	as = bm
	bo = bf
	at = bn
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = m.G1
	if dG == 0 {
		goto aE
	}
	g = as
	au = bo
aF:
	dI = m.G1
	if dI == 0 {
		goto aG
	}
	av = g
	aw = au
aH:
	dN = m.G1
	br = 0
	if base.B2i32(dN == br)|base.B2i32(bh == br) != 0 {
		goto aI
	}
d:
	dQ = m.G1
	if dQ == 0 {
		goto aJ
	}
aK:
	dS = m.G1
	if dS == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d2 = m.G1
	if d2 == 1 {
		w = r
		x = I
		y = e
		z = 2
		goto a
	}
	N = L
	goto as
ax:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 24
	dq = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(n)))
	ds = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(n)+8))
	du = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(n)+20))
	J = dr
	aq = ds
	bd = dt
	be = dw
	bf = du
	bg = dv
	goto ay
aM:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = bs
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ar
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 24
	L = 0
	goto e
az:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bh = dD
	goto aA
aB:
	if J == 0 {
		goto aN
	}
	bi = J + 4
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	dF = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	if dF == 0 {
		goto aO
	}
	bk = 0
	bl = bk
	bm = bj
	ar = bi
	bn = bk
	goto aC
aN:
	L = 0
	goto e
aO:
	L = 1
	goto e
aE:
	dH = *(*int32)(unsafe.Add(a, uint32(as+24)))
	bp = *(*int32)(unsafe.Add(a, uint32(dH+K)))
	g = bp
	au = base.B2i32(bp == 0)
	goto aF
aG:
	if au != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	dJ = Fn10047(m, g)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	dK = Fn8125(m, g)
	a = m.M
	b = m.StepsLeft
	if dK != 0 {
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if g&1 != 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	dM = Fn10035(m, g)
	a = m.M
	b = m.StepsLeft
	bq = dM
aQ:
	av = bq
	aw = dL
	goto aH
aP:
	bq = g<<8 | 14
	goto aQ
aI:
	bs = 0
	m.StepsLeft = b - 1
	dO = Fn6038(m, aw, av, 5089, bs)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto aM
	}
	goto d
aJ:
	ax = at + 1
	bt = *(*int32)(unsafe.Add(a, uint32(ar)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	dR = base.B2i32(uint32(ax) < uint32(bu))
	if uint32(ax) < uint32(bu) {
		K = K + 4
		as = bt
		bo = dR
		at = ax
		goto aD
	}
	goto aK
aL:
	L = 1
	goto e
at:
	bv = d3
	goto au
C:
	m.StepsLeft = b - 1
	d5 = Fn6078(m, e)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		w = ay
		x = az
		y = e
		z = 3
		goto a
	}
	aA = d5
	goto D
E:
	aB = 0
	d8 = m.G1
	if d8 == 2 {
		goto aR
	}
	c = e
	bw = aB
	t = aB
aS:
	eg = m.G1
	if eg == 2 {
		goto aT
	}
	u = aB
aU:
	en = m.G1
	if en != 0 {
		goto aV
	}
	v = base.B2i32(c == 0)
aW:
	eo = m.G1
	if eo == 0 {
		goto aX
	}
	P = v
	Q = t
aY:
	ep = m.G1
	if Q != 0 {
		goto aZ
	}
	bx = 1
a0:
	if bx != 0 {
		goto a1
	}
	p = P
a2:
	eu = m.G1
	ev = m.G1
	if ev != 0 {
		goto a3
	}
	R = base.B2i32(uint32(p) < 33554432)
a4:
	if R != 0 {
		goto a5
	}
	bA = 1
a6:
	if bA != 0 {
		goto a7
	}
a8:
	ez = m.G1
	if ez == 0 {
		goto a9
	}
	S = p
	T = R
ba:
	eB = m.G1
	if T != 0 {
		goto bb
	}
	bD = 1
bc:
	if bD != 0 {
		goto bd
	}
be:
	eE = m.G1
	if eE == 0 {
		goto f
	}
	U = S
	V = T
h:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(u == 3) != 0 {
		goto bf
	}
bg:
	eH = m.G1
	if eH == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eR = m.G1
	if eR == 1 {
		w = aA
		x = az
		y = e
		z = 4
		goto a
	}
	goto F
aR:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 12
	ec = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(aC)))
	ee = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	c = ed
	bw = ee
	t = ef
	goto aS
g:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = Y
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = c
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = X
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 12
	goto f
aT:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	u = em
	goto aU
aV:
	v = bw
	goto aW
aX:
	if v != 0 {
		U = v
		V = t
		goto h
	}
	if c&3 != 0 {
		U = v
		V = t
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O&2048 != 0 {
		U = O
		V = t
		goto h
	}
	P = O
	Q = base.B2i32(O&16415 != 16389)
	goto aY
aZ:
	bx = ep
	goto a0
a1:
	eq = m.G1
	by = 0
	if base.B2i32(eq == by)|base.B2i32(u == by) != 0 {
		goto bi
	}
bj:
	es = m.G1
	if es != 0 {
		goto bk
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = et
bl:
	p = bz
	goto a2
bi:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		W = P
		X = Q
		Y = 0
		goto g
	}
	goto bj
bk:
	bz = P
	goto bl
a3:
	R = Q
	goto a4
a5:
	bA = eu
	goto a6
a7:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(u == 1) != 0 {
		goto bm
	}
bn:
	ey = m.G1
	if ey == 0 {
		goto f
	}
	goto a8
bm:
	m.StepsLeft = b - 1
	Fn6021(m, c, 2946, 0)
	a = m.M
	b = m.StepsLeft
	bB = 1
	ex = m.G1
	if ex == bB {
		W = p
		X = R
		Y = bB
		goto g
	}
	goto bn
a9:
	if p&32768 != 0 {
		bC = c + 16
		m.StepsLeft = b - 1
		Fn9459(m, bC)
		a = m.M
		b = m.StepsLeft
		eA = *(*int32)(unsafe.Add(a, uint32(c)))
		S = bC
		T = base.B2i32(eA&-33521664 != 32768)
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p & 16809983
	goto f
bb:
	bD = eB
	goto bc
bd:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(u == 2) != 0 {
		goto bo
	}
bp:
	goto be
bo:
	m.StepsLeft = b - 1
	Fn9502(m, S)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		W = S
		X = T
		Y = 2
		goto g
	}
	goto bp
bf:
	m.StepsLeft = b - 1
	Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		W = U
		X = V
		Y = 3
		goto g
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.G0 = j + 16
	m.StepsLeft = b
	return aA
}
func Fn11212(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aq, ar, as, at, au, v, av, aw, ax, K, L, N, ay, az, aA int32
	var aB, aC, aD, aE, k, aF, aG, w, l, aH, aI, O, P, n, x, y int32
	var z, aJ, o, Q, aK, A, aL, R, aM, B, p, aN, S, T, aO, aP int32
	var g, U, aQ, aR, C, q, aS, V, aT, W, aU, D, aV, X, d, h int32
	var aW, Y, aX, aY, r, aZ, Z, a0, a1, c, i, s, e, a2, a3, a4 int32
	var a5, j, aa, ab, a6, a7, a8, a9, ba, bb, bc, bd, t, be, bf, bg int32
	var bh, bi, bj, bk, bl, ac, ad, bm, bn, ae, bo, bp, bq, br, bs, bt int32
	var af, bu, bv, bw, bx, by, ag, ah, bz, ai, E, bA, aj, bB, ak, bC int32
	var bD, bE, bF, bG, al, bH, bI, F, u, bJ, bK, bL, bM, bN, bO, bP int32
	var am, bQ, bR, an, bS, ao, bT, bU, bV, bW, bX, bY, bZ, b0, ap, b1 int32
	var b2, b3, b4, b5, G, H, I, b6, b7, b8, b9, ca, cb, J, cc, cd int32
	var ce int32
	f = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	K = f
	L = f
	N = f
g:
	ay = m.G1
	if ay == 2 {
		goto h
	}
	k = f
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	n = K
	x = L
	y = N
	z = f
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	B = n
	p = x
m:
	aN = m.G1
	S = 0
	if base.B2i32(aN == S)|base.B2i32(k == S) != 0 {
		goto n
	}
o:
	aP = m.G1
	if aP == 0 {
		goto p
	}
	g = B
	U = p
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	s = g
	e = U
s:
	a2 = m.G1
	a3 = m.G1
	if a3 != 0 {
		goto t
	}
	if s != 0 {
		aj = s
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	j = a4
	aa = base.B2i32(a5&32 == 0)
v:
	if aa != 0 {
		goto w
	}
	ab = 1
x:
	if ab != 0 {
		goto y
	}
	E = j
z:
	bA = m.G1
	if bA == 0 {
		goto A
	}
	aj = E
u:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
C:
	b5 = m.G1
	if b5 == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 12
	au = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	aw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+4))
	K = ax
	L = av
	N = aw
	goto g
b:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = I
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(J))) = H
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = y
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	m.StepsLeft = b
	return 0
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	k = aE
	goto i
j:
	aG = m.G0
	w = aG - 16
	m.G0 = w
	l = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	aI = *(*int32)(unsafe.Add(a, uint32(l+4)))
	O = aH + aI<<2
	P = *(*int32)(unsafe.Add(a, uint32(l+8)))
	n = base.B2i32(uint32(O) <= uint32(P))
	x = P
	y = w
	z = O
	goto k
l:
	if n == 0 {
		goto E
	}
	R = n
F:
	aM = *(*int32)(unsafe.Add(a, _consts[62]))
	B = R
	p = aM
	goto m
E:
	o = x
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aK&128 == 0 {
		g = Q
		U = o
		goto q
	}
	A = o + 28
	aL = base.B2i32(uint32(A) < uint32(z))
	if uint32(A) < uint32(z) {
		o = A
		goto G
	}
	R = aL
	goto F
n:
	T = 0
	m.StepsLeft = b - 1
	Fn5099(m, p, 25294468, T)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		G = B
		H = p
		I = T
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aR&2 == 0 {
		goto H
	}
	X = g
I:
	d = 0
	h = *(*int32)(unsafe.Add(a, uint32(X-8)))
	if h == d {
		c = d
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	switch int32(uint32(aW)>>12)&31 - 1 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		c = d
	case 5:
		goto L
	}
a:
	i = c
c:
	s = base.B2i32(i == 0)
	e = i
	goto s
H:
	C = g
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(C-8)))
	if q == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	switch int32(uint32(aS)>>12)&31 - 1 {
	case 0:
		c = q
		goto a
	default:
	case 5:
		goto N
	}
d:
	aU = *(*int32)(unsafe.Add(a, uint32(C-4)))
	D = aU & -4
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aV&2 == 0 {
		C = D
		goto M
	}
	X = D
	goto I
N:
	V = *(*int32)(unsafe.Add(a, uint32(q+8)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aT&15 != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if W != 0 {
		c = W
		goto a
	}
	goto d
K:
	r = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if r == 0 {
		c = d
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	switch int32(uint32(aZ)>>12)&31 - 1 {
	case 0:
		goto O
	default:
		c = d
		goto a
	case 5:
		goto P
	}
J:
	i = h
	goto c
L:
	Y = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aX&15 != 0 {
		c = d
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	i = aY
	goto c
O:
	c = r
	goto a
P:
	Z = *(*int32)(unsafe.Add(a, uint32(r+8)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if a0&15 != 0 {
		c = d
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	i = a1
	goto c
t:
	j = s
	aa = e
	goto v
w:
	ab = a2
	goto x
y:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(k == 1) != 0 {
		goto Q
	}
	ai = j
R:
	E = ai
	goto z
Q:
	a7 = m.G1
	if a7 == 2 {
		goto S
	}
	t = j
T:
	be = m.G1
	bf = m.G1
	if bf == 2 {
		goto U
	}
	ac = 0
V:
	if base.B2i32(be == 0)|base.B2i32(ac == 0) != 0 {
		goto W
	}
	ae = t
X:
	bo = m.G1
	if bo == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = 1
	bz = m.G1
	if bz == ah {
		G = j
		H = e
		I = ah
		goto b
	}
	ai = ag
	goto R
S:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	t = bd
	goto T
Z:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + af
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = t
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + af
	ag = 0
	goto e
U:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ac = bl
	goto V
W:
	ad = 1
	m.StepsLeft = b - 1
	bm = Fn4464(m, t, ad, 10)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == ad {
		goto Z
	}
	ae = bm
	goto X
Y:
	ag = ae
	goto e
A:
	m.G0 = y + 16
	m.StepsLeft = b
	return E
B:
	ak = 0
	bC = m.G1
	if bC == 2 {
		goto aa
	}
	F = 25272984
	u = ak
ab:
	bJ = m.G1
	if bJ == 2 {
		goto ac
	}
	am = ak
ad:
	bQ = m.G1
	if bQ == 0 {
		goto ae
	}
af:
	bS = m.G1
	ao = 0
	if base.B2i32(bS == ao)|base.B2i32(am == ao) != 0 {
		goto ag
	}
ah:
	bU = m.G1
	if bU == 0 {
		goto ai
	}
aj:
	b4 = m.G1
	if b4 == 1 {
		G = aj
		H = e
		I = 2
		goto b
	}
	goto C
aa:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 8
	bG = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(al)))
	bI = *(*int32)(unsafe.Add(a, uint32(al)+4))
	F = bH
	u = bI
	goto ab
ak:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = F
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = u
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 8
	goto aj
ac:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	am = bP
	goto ad
ae:
	bR = m.G0
	an = bR - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = u
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5127(m, F, u)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto ak
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11221(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, Z, aa, ab, ac, ad, f, ae, af, ag, ah, ai, n, d, A, B int32
	var J, aj, ak, al, am, an, ao, ap, g, aq, ar, K, h, as, L, at int32
	var au, c, av, o, aw, ax, i, ay, az, aA, aB, p, j, aC, aD, N int32
	var aE, O, aF, aG, q, aH, aI, aJ, aK, r, s, aL, t, aM, C, k int32
	var aN, D, P, aO, aP, E, Q, aQ, aR, F, R, aS, aT, S, u, G int32
	var H, T, aU, aV, e, aW, aX, aY, aZ, a0, a1, U, a2, a3, I, v int32
	var a4, a5, a6, a7, a8, a9, ba, V, bb, bc, W, bd, X, be, bf, bg int32
	var bh, bi, bj, bk, bl, Y, bm, bn, bo, bp, bq, w, x, y, br, bs int32
	var bt, bu, bv, bw, l, bx, by, bz int32
	_ = aI
	z = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	n = l0
	d = l1
	A = l2
	B = z
	J = z
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	g = z
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	h = J
j:
	as = m.G1
	L = 0
	if base.B2i32(as == L)|base.B2i32(g == L) != 0 {
		goto k
	}
	c = n
l:
	av = m.G1
	if av != 0 {
		goto m
	}
	o = base.B2i32(c == 0)
n:
	aw = m.G1
	if aw == 0 {
		goto o
	}
	p = c
	j = o
p:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	O = p
r:
	aF = m.G1
	if aF == 0 {
		goto s
	}
	q = O
t:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
v:
	aK = m.G1
	if aK == 0 {
		goto w
	}
	r = q
	s = j
c:
	aL = m.G1
	if aL == 0 {
		goto x
	}
y:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(g == 3) != 0 {
		goto z
	}
A:
	bq = m.G1
	if bq == 0 {
		goto B
	}
	m.StepsLeft = b
	return
e:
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
	n = ae
	d = ai
	A = af
	B = ag
	J = ah
	goto f
b:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = y
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = h
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 20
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
	g = ap
	goto h
i:
	ar = m.G0
	K = ar - 16
	m.G0 = K
	h = K
	goto j
k:
	m.StepsLeft = b - 1
	at = Fn11032(m, n, d)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		w = n
		x = B
		y = 0
		goto b
	}
	c = at
	goto l
m:
	o = B
	goto n
o:
	if o != 0 {
		r = c
		s = o
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+12)))
	i = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if ax != ay {
		r = c
		s = i
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if az&16 == 0 {
		goto C
	}
D:
	aB = *(*int32)(unsafe.Add(a, _consts[75]))
	p = aB
	j = i
	goto p
C:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if (aA&15-1)&-9 != 0 {
		r = c
		s = i
		goto c
	}
	goto D
q:
	m.StepsLeft = b - 1
	aD = Fn9467(m, p, j, A)
	a = m.M
	b = m.StepsLeft
	N = 1
	aE = m.G1
	if aE == N {
		w = p
		x = j
		y = N
		goto b
	}
	O = aD
	goto r
s:
	aG = *(*int32)(unsafe.Add(a, _consts[76]))
	q = aG
	goto t
u:
	m.StepsLeft = b - 1
	aI = Fn9467(m, q, d, 6)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		w = q
		x = j
		y = 2
		goto b
	}
	goto v
w:
	m.G0 = h + 16
	m.StepsLeft = b
	return
x:
	t = 0
	aM = m.G0
	C = aM - 16
	if 174 < uint32(d) {
		goto E
	}
	k = d
F:
	if k == 0 {
		e = t
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(aN) <= uint32(k) {
		e = t
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	P = D + 20
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if aO&1 == 0 {
		goto G
	}
	E = P
H:
	Q = int32(uint32(k) >> 9)
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(aQ) <= uint32(Q) {
		u = t
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = *(*int32)(unsafe.Add(a, uint32(aR+Q<<2)))
	if F == 0 {
		u = t
		goto d
	}
	R = F + 20
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(F+16))))
	if aS&1 == 0 {
		goto I
	}
	S = R
J:
	u = S + k&511<<3 + 8
d:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = C + 12
	G = 0
	if u == G {
		e = G
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if H == 0 {
		e = G
		goto a
	}
	T = H + 16
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if aU&32 == 0 {
		e = T
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	e = aV
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	goto y
E:
	k = int32(uint32(d) >> 4)
	goto F
G:
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	E = aP
	goto H
I:
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aT
	goto J
z:
	aX = m.G1
	if aX == 2 {
		goto K
	}
	I = 25207730
	v = h
L:
	a4 = m.G1
	if a4 == 2 {
		goto M
	}
	V = 0
N:
	bb = m.G1
	if bb == 0 {
		goto O
	}
P:
	bd = m.G1
	X = 0
	if base.B2i32(bd == X)|base.B2i32(V == X) != 0 {
		goto Q
	}
R:
	bf = m.G1
	if bf == 0 {
		goto S
	}
T:
	bp = m.G1
	if bp == 1 {
		w = r
		x = s
		y = 3
		goto b
	}
	goto A
K:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	a3 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	I = a2
	v = a3
	goto L
U:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = I
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = v
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 8
	goto T
M:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	V = ba
	goto N
O:
	bc = m.G0
	W = bc - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = v
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5127(m, I, v)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto U
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11238(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, R, S, T, U, V, d, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var t, u, v, w, x, y, z, A, B, af, ag, ah, ai, aj, ak, al int32
	var C, am, an, g, f, D, E, F, G, H, I, J, i, ao, K, ap int32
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
	w = Y
	x = Z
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
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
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
	f = *(*int32)(unsafe.Add(a, _consts[54]))
	D = 0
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
	as = *(*int32)(unsafe.Add(a, _consts[54]))
	N = as + 720
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = at<<3 + 16 - 16
	k = int32(int64(int32(12)<<(uint(j)%32))+int64(L)) + 24
	l = aq<<3 + 16
	h = g
	n = J
	o = int32(int64(int32(12)<<(uint(i)%32))+int64(K)) + 24
	p = N
	q = g + 12
	r = 260
	s = ap
	goto f
k:
	F = D
	G = E
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = F + 8
	I = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if I != 0 {
		F = H
		G = I
		goto q
	}
	J = H
	goto l
m:
	ao = *(*int32)(unsafe.Add(a, uint32(i<<3)+uint32(_consts[77])))
	K = ao << 2
	goto n
o:
	ar = *(*int32)(unsafe.Add(a, uint32(j<<3)+uint32(_consts[77])))
	L = ar << 2
	goto p
g:
	m.StepsLeft = b - 1
	Fn10073(m, p, 5094, q)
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
	return ax + (l + (n + r + o) + k + Q) + 4792
r:
	Q = P
	goto s
}
func Fn11315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, T, U, V, W, X, d, Y, Z, aa, ab, ac, ad, h, i, j int32
	var o, c, x, ae, af, ag, ah, ai, aj, ak, p, al, y, e, z, am int32
	var q, A, B, C, D, an, E, r, ao, f, k, ap, F, G, aq, ar int32
	var s, as, H, t, at, I, au, av, aw, ax, ay, J, az, aA, u, K int32
	var aB, aC, aD, aE, aF, aG, aH, L, aI, aJ, l, aK, v, w, aL, N int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, O, aU, aV, aW, P, aX, aY, Q int32
	var R, S, aZ, a0, a1, a2, a3, a4, g, a5, a6, a7 int32
	n = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	h = l0
	i = l1
	j = l2
	o = l3
	c = l4
	x = n
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	p = n
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	e = x
	z = n
i:
	am = m.G1
	if am == 0 {
		goto j
	}
	k = e
k:
	ap = m.G1
	F = 0
	if base.B2i32(ap == F)|base.B2i32(p == F) != 0 {
		goto l
	}
	s = h
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	H = s
	t = k
o:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 24
	X = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = Y
	i = Z
	j = aa
	o = ab
	c = ac
	x = ad
	goto e
b:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = S
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = R
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 24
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
	p = ak
	goto g
h:
	y = *(*int32)(unsafe.Add(a, uint32(j+16)))
	e = y
	z = base.B2i32(y <= 0)
	goto i
j:
	if z != 0 {
		goto c
	}
	if 1073741824 <= uint32(e) {
		H = h
		t = e
		goto o
	}
	q = e << 2
	if q == 0 {
		goto c
	}
	A = 4
	B = *(*int32)(unsafe.Add(a, uint32(i+A)))
	base.MemoryCopy(m, B-q-A, (0-e)<<2+B, q)
c:
	C = 4
	D = i + C
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = an - C
	E = c & 3
	switch E - 1 {
	case 0:
		goto s
	default:
	case 2:
		f = 5034
		goto a
	}
	if c&255 != 14 {
		goto t
	}
u:
	f = 5037
a:
	k = f
	goto k
s:
	f = 5035
	goto a
t:
	r = 5036
	if c == 0 {
		f = r
		goto a
	}
	if E != 0 {
		f = r
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao&31 != 20 {
		f = r
		goto a
	}
	goto u
l:
	G = 0
	m.StepsLeft = b - 1
	aq = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, h, i, j, o, G, c)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		Q = h
		R = k
		S = G
		goto b
	}
	s = aq
	goto m
n:
	m.StepsLeft = b
	return s
p:
	I = 0
	au = m.G1
	if au == 2 {
		goto v
	}
	u = 4
	K = I
w:
	aB = m.G1
	if aB == 2 {
		goto x
	}
	L = I
y:
	aI = m.G1
	if aI == 0 {
		goto z
	}
	v = u
	w = K
A:
	aL = m.G1
	N = 0
	if base.B2i32(aL == N)|base.B2i32(L == N) != 0 {
		goto B
	}
C:
	aN = m.G1
	if aN == 0 {
		goto D
	}
E:
	P = 1
	aX = m.G1
	if aX == P {
		Q = H
		R = t
		S = P
		goto b
	}
	goto q
v:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	aA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	u = az
	K = aA
	goto w
F:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = w
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 8
	goto E
x:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	L = aH
	goto y
z:
	aJ = m.G0
	l = aJ - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	v = aK
	w = l
	goto A
B:
	m.StepsLeft = b - 1
	Fn5099(m, v, 25350631, w)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		goto F
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn11403(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, Z, aa, ab, ac, ad, e, ae, af, ag, ah, c, E, f, F, ai int32
	var aj, ak, al, am, an, ao, g, ap, G, aq, h, i, ar, H, as, at int32
	var au, j, k, av, l, I, J, d, K, n, aw, ax, o, ay, L, az int32
	var aA, N, p, O, P, Q, R, S, aB, q, u, T, U, aC, v, V int32
	var W, r, X, w, aD, aE, x, aF, aG, aH, y, Y, aI, aJ, z, A int32
	var B, C, D, aK, aL, aM, aN, aO, aP, s, aQ, aR, aS int32
	t = 0
	Z = m.G1
	if Z == 2 {
		goto c
	}
	c = l0
	E = l1
	f = t
	F = t
d:
	ai = m.G1
	if ai == 2 {
		goto e
	}
	g = t
f:
	ap = m.G1
	if ap == 0 {
		goto g
	}
	h = E
	i = F
h:
	ar = m.G1
	H = 0
	if base.B2i32(ar == H)|base.B2i32(g == H) != 0 {
		goto i
	}
j:
	at = m.G1
	if at == 0 {
		goto k
	}
	j = h
	k = i
l:
	av = m.G1
	if av == 0 {
		goto m
	}
	l = c
	I = j
	J = k
n:
	d = I
	K = f
	n = J
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = m.G1
	if aw == 0 {
		goto p
	}
	o = K
q:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	aA = m.G1
	if aA == 0 {
		goto t
	}
	Q = d
	R = o
	S = n
u:
	aB = m.G1
	if aB == 0 {
		goto a
	}
	q = l
	u = Q
	T = R
	U = S
v:
	aC = m.G1
	if aC == 0 {
		goto w
	}
	v = q
	V = u
	W = U
x:
	r = V
	X = T
	w = W
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = m.G1
	if aD == 0 {
		goto z
	}
	x = X
A:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	aH = m.G1
	if aH == 0 {
		goto D
	}
a:
	aJ = m.G1
	if aJ == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = ae
	E = af
	f = ah
	F = ag
	goto d
b:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = D
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(s))) = z
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = B
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 16
	m.StepsLeft = b
	return 0
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	g = ao
	goto f
g:
	G = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aq = *(*int32)(unsafe.Add(a, uint32(G)))
	h = G
	i = aq
	goto h
i:
	m.StepsLeft = b - 1
	Fn5728(m, h)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		z = c
		A = h
		B = f
		C = i
		D = 0
		goto b
	}
	goto j
k:
	au = *(*int32)(unsafe.Add(a, uint32(c+4)))
	j = au
	k = base.B2i32(i&8388608 == 0)
	goto l
m:
	if k != 0 {
		q = c
		u = j
		T = f
		U = k
		goto v
	}
	if j <= 0 {
		goto a
	}
	l = c + 4
	I = c + 12
	J = 0
	goto n
p:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	o = ax
	goto q
r:
	m.StepsLeft = b - 1
	Fn5728(m, o)
	a = m.M
	b = m.StepsLeft
	L = 1
	az = m.G1
	if az == L {
		z = l
		A = d
		B = o
		C = n
		D = L
		goto b
	}
	goto s
t:
	N = d + 12
	p = n + 1
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = base.B2i32(p < O)
	if p < O {
		d = N
		K = P
		n = p
		goto o
	}
	Q = N
	R = P
	S = p
	goto u
w:
	if u <= 0 {
		goto a
	}
	v = q + 4
	V = q + 12
	W = 0
	goto x
z:
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	x = aE
	goto A
B:
	m.StepsLeft = b - 1
	Fn5728(m, x)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		z = v
		A = r
		B = x
		C = w
		D = 2
		goto b
	}
	goto C
D:
	y = w + 1
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	aI = base.B2i32(y < Y)
	if y < Y {
		r = r + 12
		X = aI
		w = y
		goto y
	}
	goto a
E:
	m.StepsLeft = b
	return 0
}
func Fn11522(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, X, Y, Z, aa, ab, i, ac, ad, ae, af, y, z, A, B, ag int32
	var ah, ai, aj, ak, al, am, C, an, ao, l, D, E, F, G, H, ap int32
	var n, o, p, q, r, aq, I, g, ar, as, at, au, av, c, aw, ax int32
	var ay, az, aA, aB, aC, h, d, s, t, u, J, K, aD, aE, aF, aG int32
	var aH, aI, aJ, L, aK, aL, N, j, aM, O, P, aN, aO, Q, aP, R int32
	var S, aQ, T, v, w, x, aR, U, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var V, a0, W, a1, a2, a3, a4, a5, a6, e, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, k, bi, bj, bk int32
	_ = aS
	f = 0
	X = m.G1
	if X == 2 {
		goto e
	}
	y = f
	z = f
	A = f
	B = f
f:
	ag = m.G1
	if ag == 2 {
		goto g
	}
	C = f
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	o = y
	p = z
	q = A
	r = B
j:
	aq = m.G1
	I = 0
	if base.B2i32(aq == I)|base.B2i32(C == I) != 0 {
		goto k
	}
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 16
	ab = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	y = af
	z = ac
	A = ad
	B = ae
	goto f
o:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = o
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	m.StepsLeft = b
	return
g:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	C = am
	goto h
i:
	ao = m.G0
	l = ao - 16
	m.G0 = l
	D = *(*int32)(unsafe.Add(a, _consts[54]))
	E = *(*int32)(unsafe.Add(a, _consts[37]))
	if E != 0 {
		n = E
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = F
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(F+28)))
	if H == G {
		n = G
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(H+12)))
	n = ap
b:
	o = D
	p = D + 48
	q = l
	r = n
	goto j
k:
	g = 0
	ar = m.G1
	if ar == 2 {
		goto p
	}
	h = r
	d = o
	s = g
	t = g
	u = p
	J = g
	K = g
q:
	aD = m.G1
	if aD == 2 {
		goto r
	}
	L = g
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	j = J
u:
	aM = m.G1
	if aM == 0 {
		goto v
	}
	P = s
w:
	aN = m.G1
	if aN == 0 {
		goto x
	}
	v = P
	w = t
	x = K
y:
	aR = m.G1
	U = 0
	if base.B2i32(aR == U)|base.B2i32(L == U) != 0 {
		goto z
	}
A:
	aU = m.G1
	if aU == 0 {
		goto B
	}
a:
	aY = m.G1
	if aY == 0 {
		goto C
	}
c:
	aZ = m.G1
	if aZ == 0 {
		goto D
	}
d:
	ba = m.G1
	if ba == 1 {
		goto o
	}
	goto l
p:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 28
	av = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h = aw
	d = ax
	s = ay
	t = az
	u = aA
	J = aC
	K = aB
	goto q
E:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 28
	goto d
r:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	L = aJ
	goto s
t:
	aL = m.G0
	N = aL - 16
	m.G0 = N
	j = N
	goto u
v:
	if s != 0 {
		goto c
	}
	O = d + 40
	m.StepsLeft = b - 1
	Fn10114(m, O)
	a = m.M
	b = m.StepsLeft
	P = O
	goto w
x:
	if t != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+184)))
	if aO == 0 {
		goto a
	}
	Q = d + 168
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aP == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	R = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = R
	S = R + 28
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(aQ+24)))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[78]))) = 0
	v = Q
	w = S
	x = T + 112
	goto y
z:
	m.StepsLeft = b - 1
	aS = Fn12442(m, x)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto E
	}
	goto A
B:
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+24)))
	m.StepsLeft = b - 1
	Fn10231(m, aW+104)
	a = m.M
	b = m.StepsLeft
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn10132(m, d, h)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if aX != 0 {
		goto F
	}
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = h
	goto c
D:
	V = d + 48
	a0 = *(*int32)(unsafe.Add(a, uint32(V)))
	W = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	m.G0 = j + 16
	goto d
m:
	m.G0 = q + 16
	goto n
}
func Fn11599(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, L, N, O, P, Q, f, R, S, T, U, V, c, s, g, z int32
	var A, W, X, Y, Z, aa, ab, ac, l, ad, ae, B, d, h, af, ag int32
	var C, D, E, i, n, ah, t, F, ai, G, aj, ak, al, H, am, I int32
	var an, o, p, ao, ap, J, aq, u, ar, as, K, j, q, r, at, au int32
	var av, v, w, x, y, aw, ax, ay, az, aA, aB, k, aC, aD, aE int32
	e = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	c = l0
	s = l1
	g = e
	z = e
	A = e
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	l = e
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	d = z
	h = A
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	E = e
	i = g
	n = d
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
l:
	ai = m.G1
	G = 0
	if base.B2i32(ai == G)|base.B2i32(l == G) != 0 {
		goto m
	}
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	o = c
	p = n
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	u = o
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	j = u
	q = i
	r = p
a:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
w:
	av = m.G1
	if av == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 20
	Q = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = R
	s = S
	g = V
	z = T
	A = U
	goto d
b:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = y
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 20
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
	l = ac
	goto f
g:
	ae = m.G0
	B = ae - 16
	m.G0 = B
	d = base.B2i32(c == 0)
	h = B
	goto h
i:
	if d != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	if c&3 != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		j = c
		q = g
		r = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	i = C
	n = D
	goto j
k:
	t = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 27884612 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if F != 0 {
		t = F
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, n, 27884612)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		v = c
		w = i
		x = n
		y = 0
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
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	I = am
A:
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	o = h + 12
	p = an
	goto r
z:
	I = H
	goto A
s:
	m.StepsLeft = b - 1
	ap = Fn9464(m, p, s, o)
	a = m.M
	b = m.StepsLeft
	J = 1
	aq = m.G1
	if aq == J {
		v = o
		w = i
		x = p
		y = J
		goto b
	}
	u = ap
	goto t
u:
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	if u != 0 {
		goto B
	}
	K = 10
C:
	m.StepsLeft = b
	return K
B:
	K = as
	goto C
v:
	m.StepsLeft = b - 1
	Fn5140(m, j, 25223763)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		v = j
		w = q
		x = r
		y = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11605(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, N, O, P, Q, R, f, S, T, U, V, W, c, s, g, z int32
	var A, X, Y, Z, aa, ab, ac, ad, l, ae, af, B, d, h, ag, ah int32
	var C, D, E, i, n, ai, t, F, aj, G, ak, al, am, H, an, I int32
	var ao, o, p, ap, aq, J, ar, u, as, at, K, L, j, q, r, au int32
	var av, aw, v, w, x, y, ax, ay, az, aA, aB, aC, k, aD, aE, aF int32
	e = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	s = l1
	g = e
	z = e
	A = e
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	l = e
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	d = z
	h = A
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	E = e
	i = g
	n = d
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
l:
	aj = m.G1
	G = 0
	if base.B2i32(aj == G)|base.B2i32(l == G) != 0 {
		goto m
	}
n:
	al = m.G1
	if al == 0 {
		goto o
	}
p:
	am = m.G1
	if am == 0 {
		goto q
	}
	o = c
	p = n
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	u = o
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	j = u
	q = i
	r = p
a:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 20
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = S
	s = T
	g = W
	z = U
	A = V
	goto d
b:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = y
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 20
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
	l = ad
	goto f
g:
	af = m.G0
	B = af - 16
	m.G0 = B
	d = base.B2i32(c == 0)
	h = B
	goto h
i:
	if d != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	if c&3 != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 != 12 {
		j = c
		q = g
		r = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	i = C
	n = D
	goto j
k:
	t = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 27884612 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if F != 0 {
		t = F
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, n, 27884612)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		v = c
		w = i
		x = n
		y = 0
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
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	I = an
A:
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	o = h + 12
	p = ao
	goto r
z:
	I = H
	goto A
s:
	m.StepsLeft = b - 1
	aq = Fn9464(m, p, s, o)
	a = m.M
	b = m.StepsLeft
	J = 1
	ar = m.G1
	if ar == J {
		v = o
		w = i
		x = p
		y = J
		goto b
	}
	u = aq
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	if at != 10 {
		goto B
	}
	K = 0
C:
	if u != 0 {
		goto D
	}
	L = 0
E:
	m.StepsLeft = b
	return L
B:
	K = 6
	goto C
D:
	L = K
	goto E
v:
	m.StepsLeft = b - 1
	Fn5140(m, j, 25223763)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		v = j
		w = q
		x = r
		y = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11610(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, an, ao, ap, aq, ar, o, as, at, au, av, c, f, S, g, aw int32
	var ax, ay, az, aA, aB, aC, h, aD, d, aE, aF, T, U, G, p, e int32
	var aG, q, H, I, aH, V, aI, aJ, J, aK, W, aL, K, aM, aN, r int32
	var i, aO, X, aP, aQ, aR, aS, aT, Y, aU, aV, s, Z, aW, aX, aY int32
	var aZ, a0, a1, a2, aa, a3, a4, L, a5, ab, a6, a7, ac, a8, a9, ba int32
	var bb, bc, bd, be, ad, bf, bg, bh, ae, af, bi, j, bj, bk, t, bl int32
	var ag, bm, bn, bo, bp, bq, u, br, bs, bt, bu, N, O, v, ah, bv int32
	var bw, bx, by, bz, bA, bB, ai, bC, bD, k, P, Q, bE, aj, R, bF int32
	var bG, ak, bH, bI, bJ, bK, bL, bM, bN, w, bO, bP, bQ, al, bR, am int32
	var bS, l, x, y, z, bT, bU, bV, A, B, C, D, E, bW, bX, bY int32
	var bZ, b0, b1, F, b2, b3, b4 int32
	n = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	c = l0
	f = n
	S = n
	g = n
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	h = n
h:
	aD = m.G1
	if aD != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	aE = m.G1
	if aE == 0 {
		goto k
	}
	G = f
	p = d
	e = g
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	I = G
n:
	aH = m.G1
	V = 0
	if base.B2i32(aH == V)|base.B2i32(h == V) != 0 {
		goto o
	}
p:
	aJ = m.G1
	if aJ == 0 {
		goto q
	}
	J = I
r:
	aK = m.G1
	if aK == 0 {
		goto s
	}
	r = c
	i = p
t:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	j = J
v:
	bj = m.G1
	if bj == 0 {
		goto w
	}
	t = r
x:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	am = t
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	l = am
	x = j
	y = i
	z = e
b:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	bV = m.G1
	if bV == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	at = *(*int32)(unsafe.Add(a, uint32(o)+12))
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = as
	f = au
	S = av
	g = at
	goto f
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = E
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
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
	d = S
	goto j
k:
	if d != 0 {
		l = c
		x = f
		y = d
		z = g
		goto b
	}
	if c&3 != 0 {
		l = c
		x = f
		y = d
		z = g
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF&31 != 12 {
		l = c
		x = f
		y = d
		z = g
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = T & -2
	G = U
	p = U
	e = T
	goto l
m:
	q = G
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 27884612 {
		J = q
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if H != 0 {
		q = H
		goto E
	}
	I = H
	goto n
o:
	m.StepsLeft = b - 1
	Fn5139(m, p, 27884612)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		A = c
		B = I
		C = p
		D = e
		E = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	W = c + 20
	if e&1 == 0 {
		goto F
	}
	K = W
G:
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	r = K
	i = aN
	goto t
F:
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	K = aL
	goto G
u:
	X = 0
	aP = m.G1
	if aP == 2 {
		goto H
	}
	s = i
	Z = X
I:
	aW = m.G1
	if aW == 2 {
		goto J
	}
	aa = X
K:
	a3 = m.G1
	if a3 == 0 {
		goto L
	}
	L = Z
M:
	a5 = m.G1
	ab = 0
	if base.B2i32(a5 == ab)|base.B2i32(aa == ab) != 0 {
		goto N
	}
	ac = s
O:
	a8 = m.G1
	if a8 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	af = 1
	bi = m.G1
	if bi == af {
		A = r
		B = J
		C = i
		D = e
		E = af
		goto a
	}
	j = ae
	goto v
H:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 8
	aT = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	s = aU
	Z = aV
	goto I
Q:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = L
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 8
	ae = 0
	goto c
J:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	aa = a2
	goto K
L:
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	L = a4
	goto M
N:
	m.StepsLeft = b - 1
	a6 = Fn4026(m, L, s)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto Q
	}
	ac = a6
	goto O
P:
	ae = ac
	goto c
w:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	t = bk
	goto x
y:
	ag = 0
	bm = m.G1
	if bm == 2 {
		goto R
	}
	N = t
	O = 5312
	v = j
	ah = ag
S:
	bv = m.G1
	if bv == 2 {
		goto T
	}
	ai = ag
U:
	bC = m.G1
	if bC == 0 {
		goto V
	}
	P = O
	Q = ah
W:
	bE = m.G1
	aj = 0
	if base.B2i32(bE == aj)|base.B2i32(ai == aj) != 0 {
		goto X
	}
	ak = v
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
		A = t
		B = j
		C = i
		D = e
		E = 2
		goto a
	}
	am = al
	goto z
R:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+12))
	N = br
	O = bs
	v = bt
	ah = bu
	goto S
aa:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = R
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(w))) = N
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = Q
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
	al = 0
	goto d
T:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ai = bB
	goto U
V:
	bD = m.G0
	k = bD - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = O
	P = k + 8
	Q = k
	goto W
X:
	R = 0
	m.StepsLeft = b - 1
	bF = Fn9484(m, N, 4482, R, P, R)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto aa
	}
	ak = bF
	goto Y
Z:
	m.G0 = Q + 16
	al = ak
	goto d
A:
	m.StepsLeft = b
	return j
B:
	m.StepsLeft = b - 1
	Fn5140(m, l, 25223763)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		A = l
		B = x
		C = y
		D = z
		E = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11611(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, an, ao, ap, aq, ar, o, as, at, au, av, c, f, S, g, aw int32
	var ax, ay, az, aA, aB, aC, h, aD, d, aE, aF, T, U, G, p, e int32
	var aG, q, H, I, aH, V, aI, aJ, J, aK, W, aL, K, aM, aN, r int32
	var i, aO, X, aP, aQ, aR, aS, aT, Y, aU, aV, s, Z, aW, aX, aY int32
	var aZ, a0, a1, a2, aa, a3, a4, L, a5, ab, a6, a7, ac, a8, a9, ba int32
	var bb, bc, bd, be, ad, bf, bg, bh, ae, af, bi, j, bj, bk, t, bl int32
	var ag, bm, bn, bo, bp, bq, u, br, bs, bt, bu, N, O, v, ah, bv int32
	var bw, bx, by, bz, bA, bB, ai, bC, bD, k, P, Q, bE, aj, R, bF int32
	var bG, ak, bH, bI, bJ, bK, bL, bM, bN, w, bO, bP, bQ, al, bR, am int32
	var bS, l, x, y, z, bT, bU, bV, A, B, C, D, E, bW, bX, bY int32
	var bZ, b0, b1, F, b2, b3, b4 int32
	n = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	c = l0
	f = n
	S = n
	g = n
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	h = n
h:
	aD = m.G1
	if aD != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	aE = m.G1
	if aE == 0 {
		goto k
	}
	G = f
	p = d
	e = g
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	I = G
n:
	aH = m.G1
	V = 0
	if base.B2i32(aH == V)|base.B2i32(h == V) != 0 {
		goto o
	}
p:
	aJ = m.G1
	if aJ == 0 {
		goto q
	}
	J = I
r:
	aK = m.G1
	if aK == 0 {
		goto s
	}
	r = c
	i = p
t:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	j = J
v:
	bj = m.G1
	if bj == 0 {
		goto w
	}
	t = r
x:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	am = t
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	l = am
	x = j
	y = i
	z = e
b:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	bV = m.G1
	if bV == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	at = *(*int32)(unsafe.Add(a, uint32(o)+12))
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = as
	f = au
	S = av
	g = at
	goto f
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = E
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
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
	d = S
	goto j
k:
	if d != 0 {
		l = c
		x = f
		y = d
		z = g
		goto b
	}
	if c&3 != 0 {
		l = c
		x = f
		y = d
		z = g
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF&31 != 12 {
		l = c
		x = f
		y = d
		z = g
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = T & -2
	G = U
	p = U
	e = T
	goto l
m:
	q = G
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 27884612 {
		J = q
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if H != 0 {
		q = H
		goto E
	}
	I = H
	goto n
o:
	m.StepsLeft = b - 1
	Fn5139(m, p, 27884612)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		A = c
		B = I
		C = p
		D = e
		E = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	W = c + 20
	if e&1 == 0 {
		goto F
	}
	K = W
G:
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	r = K
	i = aN
	goto t
F:
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	K = aL
	goto G
u:
	X = 0
	aP = m.G1
	if aP == 2 {
		goto H
	}
	s = i
	Z = X
I:
	aW = m.G1
	if aW == 2 {
		goto J
	}
	aa = X
K:
	a3 = m.G1
	if a3 == 0 {
		goto L
	}
	L = Z
M:
	a5 = m.G1
	ab = 0
	if base.B2i32(a5 == ab)|base.B2i32(aa == ab) != 0 {
		goto N
	}
	ac = s
O:
	a8 = m.G1
	if a8 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	af = 1
	bi = m.G1
	if bi == af {
		A = r
		B = J
		C = i
		D = e
		E = af
		goto a
	}
	j = ae
	goto v
H:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 8
	aT = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	s = aU
	Z = aV
	goto I
Q:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = L
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 8
	ae = 0
	goto c
J:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	aa = a2
	goto K
L:
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	L = a4
	goto M
N:
	m.StepsLeft = b - 1
	a6 = Fn4026(m, L, s)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto Q
	}
	ac = a6
	goto O
P:
	ae = ac
	goto c
w:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	t = bk
	goto x
y:
	ag = 0
	bm = m.G1
	if bm == 2 {
		goto R
	}
	N = t
	O = 5313
	v = j
	ah = ag
S:
	bv = m.G1
	if bv == 2 {
		goto T
	}
	ai = ag
U:
	bC = m.G1
	if bC == 0 {
		goto V
	}
	P = O
	Q = ah
W:
	bE = m.G1
	aj = 0
	if base.B2i32(bE == aj)|base.B2i32(ai == aj) != 0 {
		goto X
	}
	ak = v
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
		A = t
		B = j
		C = i
		D = e
		E = 2
		goto a
	}
	am = al
	goto z
R:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+12))
	N = br
	O = bs
	v = bt
	ah = bu
	goto S
aa:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = R
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(w))) = N
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = Q
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
	al = 0
	goto d
T:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ai = bB
	goto U
V:
	bD = m.G0
	k = bD - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = O
	P = k + 8
	Q = k
	goto W
X:
	R = 0
	m.StepsLeft = b - 1
	bF = Fn9484(m, N, 4482, R, P, R)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto aa
	}
	ak = bF
	goto Y
Z:
	m.G0 = Q + 16
	al = ak
	goto d
A:
	m.StepsLeft = b
	return j
B:
	m.StepsLeft = b - 1
	Fn5140(m, l, 25223763)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		A = l
		B = x
		C = y
		D = z
		E = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11618(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, N, O, P, Q, R, f, S, T, U, V, W, c, s, g, z int32
	var A, X, Y, Z, aa, ab, ac, ad, l, ae, af, B, d, h, ag, ah int32
	var C, D, E, i, n, ai, t, F, aj, G, ak, al, am, H, an, I int32
	var ao, o, p, ap, aq, J, ar, u, as, at, K, L, j, q, r, au int32
	var av, aw, v, w, x, y, ax, ay, az, aA, aB, aC, k, aD, aE, aF int32
	e = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	s = l1
	g = e
	z = e
	A = e
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	l = e
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	d = z
	h = A
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	E = e
	i = g
	n = d
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
l:
	aj = m.G1
	G = 0
	if base.B2i32(aj == G)|base.B2i32(l == G) != 0 {
		goto m
	}
n:
	al = m.G1
	if al == 0 {
		goto o
	}
p:
	am = m.G1
	if am == 0 {
		goto q
	}
	o = c
	p = n
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	u = o
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	j = u
	q = i
	r = p
a:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 20
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = S
	s = T
	g = W
	z = U
	A = V
	goto d
b:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = y
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 20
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
	l = ad
	goto f
g:
	af = m.G0
	B = af - 16
	m.G0 = B
	d = base.B2i32(c == 0)
	h = B
	goto h
i:
	if d != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	if c&3 != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 != 12 {
		j = c
		q = g
		r = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	i = C
	n = D
	goto j
k:
	t = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 27884684 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if F != 0 {
		t = F
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, n, 27884684)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		v = c
		w = i
		x = n
		y = 0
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
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	I = an
A:
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	o = h + 12
	p = ao
	goto r
z:
	I = H
	goto A
s:
	m.StepsLeft = b - 1
	aq = Fn9464(m, p, s, o)
	a = m.M
	b = m.StepsLeft
	J = 1
	ar = m.G1
	if ar == J {
		v = o
		w = i
		x = p
		y = J
		goto b
	}
	u = aq
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	if at != 10 {
		goto B
	}
	K = 0
C:
	if u != 0 {
		goto D
	}
	L = 0
E:
	m.StepsLeft = b
	return L
B:
	K = 6
	goto C
D:
	L = K
	goto E
v:
	m.StepsLeft = b - 1
	Fn5140(m, j, 25223672)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		v = j
		w = q
		x = r
		y = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	aa = Fn11646(m, g, 48, 4)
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
func Fn11893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	aa = Fn11646(m, g, 48, 4)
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
func Fn11895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	aa = Fn11646(m, g, 48, 4)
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
func Fn11902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	aa = Fn11646(m, g, 48, 4)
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
	ad = 151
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
func Fn11983(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var e, l, f, w, P, n, c, o, x, y, g, d, h, z, A, Q int32
	var B, C, p, D, q, E, F, G, H, R, i, j, r, I, s, J int32
	var K int32
	var S, T, t, L, U, V, W, u, N, X, Y, Z, v, O, aa, ab int64
	var k int64
	e = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(f) < uint32(l) {
		goto c
	}
	c = l
	o = f
d:
	if c == 0 {
		goto a
	}
	x = 4
	y = *(*int32)(unsafe.Add(a, uint32(l1+x)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	if c != 1 {
		goto e
	}
	E = e
	F = e
f:
	G = F << 2
	H = g + G
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(G+y))))
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	v = Y + (Z + base.I64_extend_i32_u(E))
	R = base.B2i32(999999999 < uint64(v))
	if 999999999 < uint64(v) {
		goto g
	}
	O = 0
h:
	aa = O + v
	*(*uint32)(unsafe.Add(a, uint32(H))) = uint32(aa)
	i = R
i:
	if uint32(o) <= uint32(c) {
		s = i
		goto b
	}
	if i == 0 {
		s = i
		goto b
	}
	j = g + c<<2
	r = c + 1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	k = ab + 1
	if k != 1000000000 {
		goto k
	}
	I = 0
l:
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if k != 1000000000 {
		goto m
	}
	if uint32(r) < uint32(o) {
		j = j + 4
		r = r + 1
		goto j
	}
m:
	s = base.B2i32(k == 1000000000)
b:
	if s == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = J + K
	*(*int32)(unsafe.Add(a, uint32(g+J<<2))) = K
a:
	m.StepsLeft = b
	return
c:
	w = (l - f) << 2
	if w != 0 {
		goto n
	}
o:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	c = n
	o = n
	goto d
n:
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	base.MemoryFill(m, P+f<<2, int32(0), w)
	goto o
e:
	d = g
	h = y
	z = e
	A = e
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	T = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	t = S + (T + base.I64_extend_i32_u(z))
	Q = base.B2i32(999999999 < uint64(t))
	if 999999999 < uint64(t) {
		goto q
	}
	L = 0
r:
	U = L + t
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(U)
	B = 4
	C = d + B
	V = int64(*(*uint32)(unsafe.Add(a, uint32(h+B))))
	W = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	u = V + (W + base.I64_extend_i32_u(Q))
	p = base.B2i32(999999999 < uint64(u))
	if 999999999 < uint64(u) {
		goto s
	}
	N = 0
t:
	X = N + u
	*(*uint32)(unsafe.Add(a, uint32(C))) = uint32(X)
	D = 8
	q = A + 2
	if c&-2 != q {
		d = d + D
		h = h + D
		z = p
		A = q
		goto p
	}
	if c&1 == 0 {
		i = p
		goto i
	}
	E = p
	F = q
	goto f
q:
	L = 3294967296
	goto r
s:
	N = 3294967296
	goto t
g:
	O = 3294967296
	goto h
k:
	I = base.I32_wrap_i64(k)
	goto l
}
func Fn12176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var w, E, F, G, H, I, f, J, K, L, N, O, P, e, c, r int32
	var h, j, x, Q, R, S, T, U, V, W, y, X, Y, Z, s, b int32
	var aa, t, ab, k, ac, ad, ae, af, l, u, v, n, ag, z, ah, o int32
	var p, ai, A, q, aj, ak, B, C, D, i, al, am, an, ao, ap, aq int32
	var ar, g, as, at, au int32
	w = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	e = l0
	c = l1
	r = l2
	h = l3
	j = l4
	x = w
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	y = w
f:
	X = m.G1
	if X == 0 {
		goto g
	}
	s = r
	b = x
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	t = s
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
	l = c
	u = t
	v = j
	n = b
l:
	ag = m.G1
	z = 0
	if base.B2i32(ag == z)|base.B2i32(y == z) != 0 {
		goto m
	}
n:
	o = l
	p = n
b:
	ai = m.G1
	if ai == 0 {
		goto o
	}
	A = o
	q = p
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	i = q
a:
	al = m.G1
	if al == 0 {
		goto r
	}
s:
	m.StepsLeft = d
	return
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 24
	I = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = *(*int32)(unsafe.Add(a, uint32(f)+20))
	e = J
	c = K
	r = L
	h = N
	j = O
	x = P
	goto d
t:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = n
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 24
	m.StepsLeft = d
	return
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	y = W
	goto f
g:
	Y = *(*int32)(unsafe.Add(a, uint32(j+44)))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = Z - 4
	b = Y
	goto h
i:
	switch s {
	case 0:
	case 1:
		A = c
		q = b
		goto p
	default:
		i = b
		goto a
	}
	t = base.B2i32(b == 0)
	goto j
k:
	if t != 0 {
		o = c
		p = b
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j+36)))
	if k == 0 {
		i = b
		goto a
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if ac != 14 {
		i = b
		goto a
	}
	if b != 3 {
		o = c
		p = b
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+472)))
	if 3 < uint32(ad) {
		o = c
		p = b
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k+8)))
	af = *(*int32)(unsafe.Add(a, uint32(k+12)))
	l = c + 276
	u = c + 4
	v = af
	n = ae
	goto l
m:
	m.StepsLeft = d - 1
	Fn11712(m, u, l, n, v, 24)
	a = m.M
	d = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto t
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	m.StepsLeft = d
	return
q:
	if q != 0 {
		i = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	ak = *(*int32)(unsafe.Add(a, uint32(A+196)))
	B = *(*int32)(unsafe.Add(a, uint32(ak*12)+uint32(_consts[79])))
	if 8 < uint32(B) {
		goto u
	}
	C = 0
v:
	if B == 50 {
		goto w
	}
	D = C
x:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	m.StepsLeft = d
	return
u:
	C = 2
	goto v
w:
	D = 5
	goto x
r:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	goto s
}
func Fn12239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var l, ah, ai, aj, ak, al, h, am, an, ao, ap, aq, ar, k, n, o int32
	var I, J, K, as, at, au, av, aw, ax, ay, L, az, p, b, N, aA int32
	var O, P, Q, R, u, S, T, aB, U, aC, q, v, w, r, x, y int32
	var aD, V, i, aE, aF, aG, aH, aI, d, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, s, z, A, B, C, D, E, F, G, W, aT, aU, aV int32
	var aW, aX, aY, aZ, X, a0, Y, f, Z, a1, a2, H, aa, ab, t, a3 int32
	var ac, a4, a5, ad, c, a6, a7, a8, a9, ba, bb, bc, bd, e, be, bf int32
	var bg, ae, bh, af, bi, bj, bk, bl, bm, bn, bo, j, bp, bq, br int32
	var ag, bs, bt, bu, bv, bw, bx, by int64
	l = 0
	ah = m.G1
	if ah == 2 {
		goto c
	}
	k = l0
	n = l1
	o = l2
	I = l
	J = l
	K = l
d:
	as = m.G1
	if as == 2 {
		goto e
	}
	L = l
f:
	az = m.G1
	if az == 0 {
		goto g
	}
	q = k
	v = n
	w = o
	r = I
	x = J
	y = K
h:
	aD = m.G1
	V = 0
	if base.B2i32(aD == V)|base.B2i32(L == V) != 0 {
		goto i
	}
	af = q
j:
	bi = m.G1
	if bi == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 24
	al = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k = am
	n = ar
	o = an
	I = ao
	J = ap
	K = aq
	goto d
l:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = y
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
	m.StepsLeft = g
	return 0
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	L = ay
	goto f
g:
	p = m.G0
	b = p + -64
	m.G0 = b
	N = k + 28
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aA + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	P = 8
	Q = *(*int32)(unsafe.Add(a, uint32(o+P)))
	R = 4
	u = *(*int32)(unsafe.Add(a, uint32(n+R)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q - u
	S = *(*int32)(unsafe.Add(a, uint32(k+172)))
	T = u - S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	aB = *(*int32)(unsafe.Add(a, uint32(n+P)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB - u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int32)(unsafe.Add(a, uint32(o+R)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q - U
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U - S
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	bs = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	q = aC
	v = p + -40
	w = p + -48
	r = b
	x = p + -56
	y = O
	goto h
i:
	i = 0
	aE = m.G1
	if aE == 2 {
		goto m
	}
	s = q
	z = y
	A = i
	B = v
	C = i
	D = w
	E = i
	F = x
	G = r
	W = i
n:
	aT = m.G1
	if aT == 2 {
		goto o
	}
	X = i
p:
	a0 = m.G1
	if a0 == 0 {
		goto q
	}
	f = W
	Z = i
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
t:
	a3 = m.G1
	ac = 0
	if base.B2i32(a3 == ac)|base.B2i32(X == ac) != 0 {
		goto u
	}
	ad = f
v:
	c = ad
w:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bh = m.G1
	if bh == 1 {
		goto l
	}
	af = ae
	goto j
m:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 40
	aI = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = aJ
	z = aS
	A = aK
	B = aL
	C = aM
	D = aN
	E = aO
	F = aP
	G = aQ
	W = aR
	goto n
y:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = f
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 40
	ae = 0
	goto a
o:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	X = aZ
	goto p
q:
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	f = Y
	Z = base.B2i32(Y == 0)
	goto r
s:
	if Z != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	H = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aa = a2 - H
	ab = f + H
	t = (-12 - ab) & 3
	if uint32(aa) < uint32(t) {
		goto b
	}
	if !(uint32(aa-t) < 48) {
		*(*int32)(unsafe.Add(a, uint32(f+8))) = t + H + 48
		c = t + (ab + 12)
		goto w
	}
b:
	goto t
u:
	m.StepsLeft = g - 1
	a4 = Fn11646(m, s, 48, 4)
	a = m.M
	g = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto y
	}
	ad = a4
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(A)
	a7 = 67
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(a7)
	bv = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = by
	ae = c
	goto a
k:
	m.G0 = r - -64
	m.StepsLeft = g
	return af
}
func Fn12257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12267(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, H, I, J, K, L, g, N, O, P, Q, h, c, i, A, R int32
	var S, T, U, V, W, X, e, Y, j, Z, B, C, aa, k, y, ab int32
	var D, ac, ad, l, E, ae, n, af, o, ag, F, ah, ai, d, aj, G int32
	var ak, f, p, al, am, q, an, ao, ap, r, aq, z, ar, as, at, au int32
	var s, t, u, v, av, aw, ax, ay, az, aA, w, aB, aC, aD int32
	_ = as
	x = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	h = l0
	c = l1
	i = x
	A = x
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	e = x
f:
	Y = m.G1
	if Y != 0 {
		goto g
	}
	j = base.B2i32(1114111 < uint32(c))
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	k = h
	y = j
j:
	ab = m.G1
	D = 0
	if base.B2i32(ab == D)|base.B2i32(e == D) != 0 {
		goto k
	}
l:
	ad = m.G1
	if ad == 0 {
		goto m
	}
	l = k
	E = y
n:
	ae = m.G1
	if ae != 0 {
		goto o
	}
	n = base.B2i32(127 < uint32(c))
p:
	af = m.G1
	if af == 0 {
		goto q
	}
	o = l
r:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
t:
	ai = m.G1
	if ai == 0 {
		goto u
	}
	d = o
v:
	aj = m.G1
	if aj == 0 {
		goto w
	}
	f = i
	p = n
x:
	al = m.G1
	if al == 0 {
		goto y
	}
	q = d
z:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	ap = m.G1
	if ap == 0 {
		goto C
	}
	r = q
b:
	aq = m.G1
	if aq != 0 {
		goto D
	}
	z = r + 20
E:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
G:
	au = m.G1
	if au == 0 {
		goto H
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
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = N
	c = O
	i = Q
	A = P
	goto d
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = v
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 16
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
	e = X
	goto f
g:
	j = A
	goto h
i:
	if j == 0 {
		goto I
	}
	C = j
J:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	k = aa
	y = C
	goto j
I:
	B = base.B2i32(c&-2048 != 55296)
	if c&-2048 != 55296 {
		l = h
		E = B
		goto n
	}
	C = B
	goto J
k:
	m.StepsLeft = b - 1
	Fn12253(m, k, 251)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		s = k
		t = i
		u = y
		v = 0
		goto a
	}
	goto l
m:
	m.StepsLeft = b
	return 0
o:
	n = E
	goto p
q:
	if n != 0 {
		d = l
		goto v
	}
	o = l + 20
	goto r
s:
	m.StepsLeft = b - 1
	Fn11661(m, o, c)
	a = m.M
	b = m.StepsLeft
	F = 1
	ah = m.G1
	if ah == F {
		s = o
		t = i
		u = n
		v = F
		goto a
	}
	goto t
u:
	m.StepsLeft = b
	return 1
w:
	G = d + 12
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	f = ak
	p = G
	goto x
y:
	if f == 0 {
		goto K
	}
	if f == 27891552 {
		r = d
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	q = am
	goto z
K:
	*(*int32)(unsafe.Add(a, uint32(p))) = 27891552
	r = d
	goto b
A:
	m.StepsLeft = b - 1
	Fn12253(m, q, 257)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		s = q
		t = f
		u = p
		v = 2
		goto a
	}
	goto B
C:
	m.StepsLeft = b
	return 0
D:
	z = r
	goto E
F:
	m.StepsLeft = b - 1
	as = Fn11671(m, z, c)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		s = z
		t = f
		u = p
		v = 3
		goto a
	}
	goto G
H:
	m.StepsLeft = b
	return 1
}
func Fn12581(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ae, af, ag, ah, ai, o, aj, ak, al, am, L, N, O, h, an int32
	var ao, ap, aq, ar, as, at, i, au, av, p, q, j, k, aw, P, ax int32
	var ay, r, az, Q, R, c, s, aA, aB, d, y, S, T, U, V, l int32
	var e, aC, z, A, B, C, D, E, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var F, aL, aM, aN, aO, aP, aQ, aR, aS, W, aT, aU, aV, aW, aX, aY int32
	var aZ, X, a0, a1, a2, a3, a4, Y, a5, a6, f, n, G, a7, a8, a9 int32
	var H, ba, I, Z, aa, bb, bc, bd, be, bf, bg, bh, bi, J, bj, bk int32
	var bl, bm, bn, bo, bp, bq, ab, br, bs, bt, bu, bv, bw, bx, ac, by int32
	var bz, bA, bB, bC, bD, bE, K, bF, t, u, v, w, bG, bH, bI, bJ int32
	var bK, bL, x, bM, bN, bO int32
	var ad int64
	g = 0
	ae = m.G1
	if ae == 2 {
		goto f
	}
	L = g
	N = g
	O = g
	h = g
g:
	an = m.G1
	if an == 2 {
		goto h
	}
	i = g
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	q = L
	j = N
	k = O
k:
	aw = m.G1
	P = 0
	if base.B2i32(aw == P)|base.B2i32(i == P) != 0 {
		goto l
	}
	r = q
m:
	az = m.G1
	if az == 0 {
		goto n
	}
	c = r
	s = j
o:
	aA = m.G1
	if aA == 0 {
		goto p
	}
	C = c
	D = s
	E = h
q:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
s:
	a6 = m.G1
	if a6 == 0 {
		goto t
	}
	f = C
	n = D
	G = E
u:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
	H = G
w:
	ba = m.G1
	if ba == 0 {
		goto x
	}
y:
	I = f
	Z = n
	aa = H
z:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
	K = I
c:
	bF = m.G1
	if bF == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+8))
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	L = aj
	N = am
	O = ak
	h = al
	goto g
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = w
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	m.StepsLeft = b
	return
h:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	i = at
	goto i
j:
	av = m.G0
	p = av - 16
	m.G0 = p
	q = p + 12
	j = p + 8
	k = p
	goto k
l:
	m.StepsLeft = b - 1
	ax = Fn12524(m, q, j)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		t = q
		u = j
		v = h
		w = 0
		goto a
	}
	r = ax
	goto m
n:
	if r != 0 {
		I = r
		Z = j
		aa = h
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if Q != 0 {
		R = Q + 1
		c = R
		s = base.B2i32(R == 0)
		goto o
	}
	K = 28757644
	goto c
p:
	if s != 0 {
		z = c
		A = s
		B = h
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	d = Fn12768(m, aB)
	a = m.M
	b = m.StepsLeft
	y = base.B2i32(d == 0)
	if d == 0 {
		z = c
		A = d
		B = y
		goto d
	}
	S = 4
	T = 0
	if c == T {
		l = T
		goto e
	}
	ad = base.I64_extend_i32_u(c) * base.I64_extend_i32_u(S)
	U = base.I32_wrap_i64(ad)
	if uint32(c|S) < 65536 {
		l = U
		goto e
	}
	if base.I32_wrap_i64(int64(uint64(ad)>>32)) != 0 {
		goto F
	}
	V = U
G:
	l = V
e:
	m.StepsLeft = b - 1
	e = Fn12768(m, l)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e-4))))
	if aC&3 == 0 {
		goto b
	}
	if l == 0 {
		goto b
	}
	base.MemoryFill(m, e, int32(0), l)
b:
	if e != 0 {
		f = e
		n = d
		G = y
		goto u
	}
	m.StepsLeft = b - 1
	Fn12771(m, d)
	a = m.M
	b = m.StepsLeft
	z = e
	A = d
	B = y
d:
	C = z
	D = A
	E = B
	goto q
F:
	V = -1
	goto G
r:
	aE = m.G1
	if aE == 2 {
		goto H
	}
	F = 70
I:
	aL = m.G1
	aM = m.G1
	if aM == 2 {
		goto J
	}
	W = 0
K:
	if base.B2i32(aL == 0)|base.B2i32(W == 0) != 0 {
		goto L
	}
M:
	aU = m.G1
	if aU == 0 {
		goto N
	}
O:
	Y = 1
	a5 = m.G1
	if a5 == Y {
		t = C
		u = D
		v = E
		w = Y
		goto a
	}
	goto s
H:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	F = aK
	goto I
P:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + X
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = F
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + X
	goto O
J:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	W = aS
	goto K
L:
	m.StepsLeft = b - 1
	Fn12556(m, F)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto P
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	a8 = Fn12523(m, f, n)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		t = f
		u = n
		v = G
		w = 2
		goto a
	}
	H = a8
	goto w
x:
	if H == 0 {
		K = f
		goto c
	}
	m.StepsLeft = b - 1
	Fn12771(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12771(m, f)
	a = m.M
	b = m.StepsLeft
	goto y
A:
	bc = m.G1
	if bc == 2 {
		goto Q
	}
	J = 71
R:
	bj = m.G1
	bk = m.G1
	if bk == 2 {
		goto S
	}
	ab = 0
T:
	if base.B2i32(bj == 0)|base.B2i32(ab == 0) != 0 {
		goto U
	}
V:
	bs = m.G1
	if bs == 0 {
		goto W
	}
X:
	bD = m.G1
	if bD == 1 {
		t = I
		u = Z
		v = aa
		w = 3
		goto a
	}
	goto B
Q:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	J = bi
	goto R
Y:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + ac
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = J
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + ac
	goto X
S:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ab = bq
	goto T
U:
	m.StepsLeft = b - 1
	Fn12556(m, J)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto Y
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, _consts[80])) = K
	m.G0 = k + 16
	goto E
}
func Fn12673(m *base.Module, l0 float64) float64 {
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
func Fn12716(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, a7, a8, a9, ba, bb, n, bc, bd, be, bf, bg, c, ai, aj, ak int32
	var al, bh, bi, bj, bk, bl, bm, bn, h, bo, am, an, ao, ap, aq, bp int32
	var bq, br, bs, bt, o, d, G, H, bu, bv, bw, x, bx, y, by, ar int32
	var z, bz, I, i, as, at, au, av, J, aw, ax, ay, K, az, aA, bA int32
	var p, aB, j, bB, aC, aD, bC, bD, L, bE, aE, bF, bG, bH, bI, bJ int32
	var N, bK, bL, bM, q, e, aF, bN, bO, bP, bQ, bR, bS, bT, aG, bU int32
	var O, bV, P, bW, Q, bX, aH, bY, bZ, aI, b0, b1, b2, b3, b4, b5 int32
	var b6, R, b7, b8, b9, S, aJ, ca, T, cb, aK, cc, cd, ce, cf, cg int32
	var U, ch, ci, cj, r, f, aL, ck, cl, cm, cn, co, cp, cq, aM, cr int32
	var V, cs, W, ct, X, cu, aN, cv, cw, aO, cx, cy, cz, cA, cB, cC int32
	var cD, Y, cE, cF, cG, Z, cH, aP, aa, A, cI, cJ, B, cK, C, cL int32
	var aQ, D, cM, ab, k, aR, aS, aT, aU, ac, aV, aW, aX, ad, aY, aZ int32
	var cN, s, a0, E, cO, a1, cP, cQ, cR, a2, cS, cT, cU, cV, cW, ae int32
	var cX, cY, cZ, F, g, a3, c0, c1, c2, c3, c4, c5, c6, a4, c7, a5 int32
	var c8, af, c9, ag, da, a6, db, dc, dd, de, df, dg, dh, di, dj, ah int32
	var dk, dl, dm, dn, do, t, u, v, dp, dq, dr, ds, dt, du, w, dv int32
	var dw, dx int32
	_, _ = cP, db
	l = 0
	a7 = m.G1
	if a7 == 2 {
		goto j
	}
	c = l0
	ai = l
	aj = l
	ak = l
	al = l
k:
	bh = m.G1
	if bh == 2 {
		goto l
	}
	h = l
m:
	bo = m.G1
	if bo == 0 {
		goto n
	}
	o = ai
	d = aj
	G = ak
	H = al
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
	j = o
q:
	bB = m.G1
	aC = 0
	if base.B2i32(bB == aC)|base.B2i32(h == aC) != 0 {
		goto r
	}
	L = c
s:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	T = L
u:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	aP = T
w:
	aa = aP
	A = j
i:
	cI = m.G1
	if cI == 0 {
		goto x
	}
	E = aa
y:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
A:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(h == 4) != 0 {
		goto B
	}
C:
	do = m.G1
	if do == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
j:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 20
	bb = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	be = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = bc
	ai = bg
	aj = bd
	ak = be
	al = bf
	goto k
a:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = v
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(w))) = t
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = H
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 20
	m.StepsLeft = b
	return
l:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	h = bn
	goto m
n:
	am = *(*int32)(unsafe.Add(a, _consts[33]))
	an = *(*int32)(unsafe.Add(a, _consts[81]))
	if an == 0 {
		goto F
	}
	ap = an
G:
	if uint32(am) <= 76 {
		goto H
	}
	aq = 0
I:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[82]))))
	bq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	m.StepsLeft = b - 1
	br = Fn12635(m, bp+28457888, bq)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, _consts[83]))
	bt = *(*int32)(unsafe.Add(a, _consts[84]))
	o = base.B2i32(c == 0)
	d = br
	G = bs
	H = bt
	goto o
F:
	ao = 28757700
	*(*int32)(unsafe.Add(a, _consts[81])) = ao
	ap = ao
	goto G
H:
	aq = am
	goto I
p:
	if o != 0 {
		aa = c
		A = o
		goto i
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bv == 0 {
		aa = c
		A = o
		goto i
	}
	if c&3 == 0 {
		i = c
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bw == 0 {
		goto J
	}
	x = c + 1
	if x&3 == 0 {
		i = x
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bx == 0 {
		p = x
		goto c
	}
	y = c + 2
	if y&3 == 0 {
		i = y
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if by == 0 {
		p = y
		goto c
	}
	ar = 3
	z = c + ar
	if z&ar == 0 {
		i = z
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bz == 0 {
		p = z
		goto c
	}
	I = c + 4
	if I&3 != 0 {
		p = I
		goto c
	}
	i = I
b:
	as = i - 5
	at = i - 4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 4
	av = as + au
	J = at + au
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	ax = -2139062144
	if (16843008-aw|aw)&ax == ax {
		as = av
		at = J
		goto K
	}
	ay = av
	K = J
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = 1
	aA = ay + az
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bA != 0 {
		ay = aA
		K = K + az
		goto L
	}
	p = aA
c:
	aB = p - c
M:
	j = aB
	goto q
J:
	aB = 0
	goto M
r:
	aD = 1
	m.StepsLeft = b - 1
	bC = Fn12712(m, c, j, aD, 28487072)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == aD {
		t = c
		u = j
		v = 0
		goto a
	}
	L = bC
	goto s
t:
	aE = 0
	bF = m.G1
	if bF == 2 {
		goto N
	}
	q = 58
	e = 28487072
	aF = aE
O:
	bN = m.G1
	if bN == 2 {
		goto P
	}
	aG = aE
Q:
	bU = m.G1
	if bU == 0 {
		goto R
	}
	Q = aF
S:
	bX = m.G1
	aH = 0
	if base.B2i32(bX == aH)|base.B2i32(aG == aH) != 0 {
		goto T
	}
	aI = q
U:
	b0 = m.G1
	if b0 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aJ = 1
	ca = m.G1
	if ca == aJ {
		t = L
		u = j
		v = aJ
		goto a
	}
	T = S
	goto u
N:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 12
	bJ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	bL = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	q = bK
	e = bM
	aF = bL
	goto O
W:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(R))) = q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Q
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 12
	S = 0
	goto f
P:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aG = bT
	goto Q
R:
	O = q & 255
	bV = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if O == bV {
		goto X
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if P != bW {
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = P + 1
		*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(q)
		S = O
		goto f
	}
X:
	Q = O
	goto S
T:
	m.StepsLeft = b - 1
	bY = Fn12707(m, e, Q)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto W
	}
	aI = bY
	goto U
V:
	S = aI
	goto f
v:
	aK = 0
	cc = m.G1
	if cc == 2 {
		goto Y
	}
	r = 32
	f = 28487072
	aL = aK
Z:
	ck = m.G1
	if ck == 2 {
		goto aa
	}
	aM = aK
ab:
	cr = m.G1
	if cr == 0 {
		goto ac
	}
	X = aL
ad:
	cu = m.G1
	aN = 0
	if base.B2i32(cu == aN)|base.B2i32(aM == aN) != 0 {
		goto ae
	}
	aO = r
af:
	cx = m.G1
	if cx == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cH = m.G1
	if cH == 1 {
		t = T
		u = j
		v = 2
		goto a
	}
	aP = Z
	goto w
Y:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 12
	cg = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	ci = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(U)+4))
	r = ch
	f = cj
	aL = ci
	goto Z
ah:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = r
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
	Z = 0
	goto g
aa:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aM = cq
	goto ab
ac:
	V = r & 255
	cs = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if V == cs {
		goto ai
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if W != ct {
		*(*int32)(unsafe.Add(a, uint32(f)+20)) = W + 1
		*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(r)
		Z = V
		goto g
	}
ai:
	X = V
	goto ad
ae:
	m.StepsLeft = b - 1
	cv = Fn12707(m, f, X)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto ah
	}
	aO = cv
	goto af
ag:
	Z = aO
	goto g
x:
	if d&3 == 0 {
		k = d
		goto d
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cJ == 0 {
		goto aj
	}
	B = d + 1
	if B&3 == 0 {
		k = B
		goto d
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cK == 0 {
		s = B
		goto e
	}
	C = d + 2
	if C&3 == 0 {
		k = C
		goto d
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if cL == 0 {
		s = C
		goto e
	}
	aQ = 3
	D = d + aQ
	if D&aQ == 0 {
		k = D
		goto d
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cM == 0 {
		s = D
		goto e
	}
	ab = d + 4
	if ab&3 != 0 {
		s = ab
		goto e
	}
	k = ab
d:
	aR = k - 5
	aS = k - 4
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = 4
	aU = aR + aT
	ac = aS + aT
	aV = *(*int32)(unsafe.Add(a, uint32(ac)))
	aW = -2139062144
	if (16843008-aV|aV)&aW == aW {
		aR = aU
		aS = ac
		goto ak
	}
	aX = aU
	ad = ac
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = 1
	aZ = aX + aY
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cN != 0 {
		aX = aZ
		ad = ad + aY
		goto al
	}
	s = aZ
e:
	a0 = s - d
am:
	E = a0
	goto y
aj:
	a0 = 0
	goto am
z:
	a1 = 1
	m.StepsLeft = b - 1
	cP = Fn12712(m, d, E, a1, 28487072)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == a1 {
		t = E
		u = A
		v = 3
		goto a
	}
	goto A
B:
	a2 = 0
	cS = m.G1
	if cS == 2 {
		goto an
	}
	F = 10
	g = 28487072
	a3 = a2
ao:
	c0 = m.G1
	if c0 == 2 {
		goto ap
	}
	a4 = a2
aq:
	c7 = m.G1
	if c7 == 0 {
		goto ar
	}
	ag = a3
as:
	da = m.G1
	a6 = 0
	if base.B2i32(da == a6)|base.B2i32(a4 == a6) != 0 {
		goto at
	}
au:
	dd = m.G1
	if dd == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dn = m.G1
	if dn == 1 {
		t = E
		u = A
		v = 4
		goto a
	}
	goto C
an:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(ae)))
	cY = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	F = cX
	g = cZ
	a3 = cY
	goto ao
av:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = F
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 12
	goto h
ap:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	a4 = c6
	goto aq
ar:
	a5 = F & 255
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if a5 == c8 {
		goto aw
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if af != c9 {
		*(*int32)(unsafe.Add(a, uint32(g)+20)) = af + 1
		*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(F)
		goto h
	}
aw:
	ag = a5
	goto as
at:
	m.StepsLeft = b - 1
	db = Fn12707(m, g, ag)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto av
	}
	goto au
D:
	*(*int32)(unsafe.Add(a, _consts[84])) = H
	*(*int32)(unsafe.Add(a, _consts[83])) = G
	goto E
}
