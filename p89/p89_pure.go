package p89

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p79"
	"math"
	"unsafe"
)

func Fn75(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aO, aP, aQ, aR, aS, t, aT, aU, aV, aW, aX, aY, d, e, c int32
	var J, ao, q, aZ, a0, a1, a2, a3, a4, a5, g, a6, u, a7, K, L int32
	var B, a8, ap, a9, aq, ba, bb, bc, ar, N, bd, as, at, W, f, v int32
	var be, O, X, Y, bf, au, bg, bh, av, bi, aw, bj, h, bk, bl, r int32
	var bm, C, D, bn, Z, bo, bp, bq, br, bs, ax, bt, bu, w, ay, bv int32
	var bw, bx, by, bz, bA, bB, aa, bC, az, P, aA, bD, Q, bE, aB, bF int32
	var bG, aC, bH, R, aD, bI, bJ, ab, bK, bL, aE, bM, bN, aF, aG, aH int32
	var bO, bP, bQ, bR, bS, bT, aI, bU, bV, bW, bX, bY, ac, bZ, E, F int32
	var G, b0, b1, b2, ad, ae, af, b3, b4, b5, ag, ah, ai, b6, b7, S int32
	var b8, b9, ca, T, aj, ak, aJ, cb, aK, aL, s, x, y, z, cc, aM int32
	var cd, ce, al, am, H, U, an, V, cf, aN, cg, ch, i, j, k, l int32
	var n, o, p, ci, cj, ck, cl, cm, cn, A, co, cp, cq int32
	_ = bL
	I = 0
	aO = m.G1
	if aO == 2 {
		goto g
	}
	d = l0
	e = l1
	c = l2
	J = I
	ao = I
	q = I
h:
	aZ = m.G1
	if aZ == 2 {
		goto i
	}
	g = I
j:
	a6 = m.G1
	if a6 != 0 {
		goto k
	}
	u = base.B2i32(c == 0)
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	L = J
	B = u
n:
	a8 = m.G1
	if B != 0 {
		goto o
	}
	ap = 1
p:
	if ap != 0 {
		goto q
	}
	N = L
r:
	bd = m.G1
	if bd == 0 {
		goto s
	}
	W = N
	f = B
	v = q
t:
	be = m.G1
	if be == 0 {
		goto u
	}
	Y = W
v:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	bh = m.G1
	if bh == 0 {
		goto y
	}
	av = Y
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	C = av
	D = v
B:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
D:
	bY = m.G1
	if bY == 0 {
		goto E
	}
	E = C
	F = f
	G = D
c:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	b2 = m.G1
	if b2 == 0 {
		goto H
	}
	ad = E
	ae = F
	af = G
I:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
K:
	b5 = m.G1
	if b5 == 0 {
		goto L
	}
	ag = ad
	ah = ae
	ai = af
M:
	b6 = m.G1
	if b6 == 0 {
		goto N
	}
	S = d
O:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
Q:
	ca = m.G1
	if ca == 0 {
		goto R
	}
	T = S
	aj = ag
	ak = ah
	aJ = ai
S:
	cb = m.G1
	if cb == 0 {
		goto T
	}
	aL = aJ
U:
	s = T
	x = aj
	y = ak
	z = aL
b:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	ce = m.G1
	if ce == 0 {
		goto X
	}
	al = s
	am = e
	H = c
	U = x
	an = y
	V = z
e:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 7) != 0 {
		goto Y
	}
Z:
	ch = m.G1
	if ch == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	aU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+20))
	d = aT
	e = aU
	c = aV
	J = aW
	ao = aY
	q = aX
	goto h
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = p
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
	m.StepsLeft = b
	return 0
i:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	g = a5
	goto j
k:
	u = ao
	goto l
m:
	if u != 0 {
		E = J
		F = u
		G = q
		goto c
	}
	if c&3 != 0 {
		E = J
		F = u
		G = q
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K&2048 != 0 {
		E = K
		F = u
		G = q
		goto c
	}
	L = K
	B = base.B2i32(K&16415 != 16389)
	goto n
o:
	ap = a8
	goto p
q:
	a9 = m.G1
	aq = 0
	if base.B2i32(a9 == aq)|base.B2i32(g == aq) != 0 {
		goto ab
	}
ac:
	bb = m.G1
	if bb != 0 {
		goto ad
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = bc
ae:
	N = ar
	goto r
ab:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		i = d
		j = e
		k = c
		l = L
		n = B
		o = q
		p = 0
		goto a
	}
	goto ac
ad:
	ar = L
	goto ae
s:
	if N&31 != 12 {
		ad = N
		ae = B
		af = q
		goto I
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = as & -2
	W = at
	f = at
	v = as
	goto t
u:
	O = W
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 17161200 {
		av = O
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(O)+52))
	if X != 0 {
		O = X
		goto af
	}
	Y = X
	goto v
w:
	m.StepsLeft = b - 1
	Fn2371(m, f, 17161200)
	a = m.M
	b = m.StepsLeft
	au = 1
	bg = m.G1
	if bg == au {
		i = d
		j = e
		k = c
		l = Y
		n = f
		o = v
		p = au
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aw = c + 20
	if v&1 == 0 {
		goto ag
	}
	h = aw
ah:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+382)))
	if bk == 1 {
		ag = h
		ah = f
		ai = v
		goto M
	}
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+382)) = uint8(bl)
	if d <= 0 {
		T = d
		aj = h
		ak = f
		aJ = v
		goto S
	}
	r = *(*int32)(unsafe.Add(a, uint32(d<<2+e-4)))
	if r == 0 {
		s = d
		x = h
		y = f
		z = r
		goto b
	}
	if r&3 != 0 {
		s = d
		x = h
		y = f
		z = r
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if bm&31 != 8 {
		s = d
		x = h
		y = f
		z = r
		goto b
	}
	C = h
	D = r
	goto B
ag:
	bj = *(*int32)(unsafe.Add(a, uint32(aw)))
	h = bj
	goto ah
C:
	Z = 0
	bo = m.G1
	if bo == 2 {
		goto ai
	}
	w = D
	ay = Z
aj:
	bv = m.G1
	if bv == 2 {
		goto ak
	}
	aa = Z
al:
	bC = m.G1
	if bC == 0 {
		goto am
	}
	P = ay
	aA = Z
an:
	bD = m.G1
	if bD == 0 {
		goto ao
	}
	Q = P
ap:
	bE = m.G1
	aB = 0
	if base.B2i32(bE == aB)|base.B2i32(aa == aB) != 0 {
		goto aq
	}
	aC = w
ar:
	bH = m.G1
	if bH == 0 {
		goto d
	}
	R = aC
	aD = Q
as:
	bI = m.G1
	if bI == 0 {
		goto at
	}
	ab = aD
au:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(aa == 1) != 0 {
		goto av
	}
aw:
	bN = m.G1
	if bN == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bX = m.G1
	if bX == 1 {
		i = d
		j = e
		k = c
		l = C
		n = f
		o = D
		p = 2
		goto a
	}
	goto D
ai:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 8
	bs = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(ax)))
	bu = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	w = bt
	ay = bu
	goto aj
f:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aH
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aF
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aG
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	goto d
ak:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aa = bB
	goto al
am:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	P = az
	aA = az & 32768
	goto an
ao:
	if aA != 0 {
		R = w
		aD = P
		goto as
	}
	Q = int32(uint32(P)>>16) & 15
	goto ap
aq:
	m.StepsLeft = b - 1
	bF = Fn3097(m, w, Q)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		aF = w
		aG = Q
		aH = 0
		goto f
	}
	aC = bF
	goto ar
at:
	bJ = *(*int32)(unsafe.Add(a, uint32(R+28)))
	ab = bJ
	goto au
av:
	m.StepsLeft = b - 1
	bL = Fn3097(m, R, ab)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bM = m.G1
	if bM == aE {
		aF = R
		aG = ab
		aH = aE
		goto f
	}
	goto aw
E:
	ac = d - 1
	if ac != 0 {
		s = ac
		x = C
		y = f
		z = D
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	al = ac
	am = e
	H = c
	U = C
	an = f
	V = bZ
	goto e
F:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		i = d
		j = e
		k = c
		l = E
		n = F
		o = G
		p = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16818215)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		i = d
		j = e
		k = c
		l = ad
		n = ae
		o = af
		p = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	S = b7
	goto O
P:
	m.StepsLeft = b - 1
	Fn2345(m, S, 16818188, 0)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		i = S
		j = e
		k = c
		l = ag
		n = ah
		o = ai
		p = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aK = 2
	if 0 <= T {
		al = T
		am = e
		H = c
		U = aj
		an = ak
		V = aK
		goto e
	}
	aL = aK
	goto U
V:
	aM = 0
	m.StepsLeft = b - 1
	Fn6954(m, s, aM, aM)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		i = s
		j = e
		k = c
		l = x
		n = y
		o = z
		p = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aN = 1
	m.StepsLeft = b - 1
	Fn86(m, U, V, H, aN)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == aN {
		i = al
		j = am
		k = H
		l = U
		n = an
		o = V
		p = 7
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b
	return H
}
func Fn149(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, av, aw, ax, ay, az, h, aA, aB, aC, aD, aE, aF, aG, c, d int32
	var Z, H, i, aa, j, aH, aI, aJ, aK, aL, aM, aN, e, aO, aP, ab int32
	var v, w, aQ, I, D, J, aR, ac, aS, ad, aT, aU, aV, ae, f, aW int32
	var af, ag, K, P, g, aX, L, Q, R, aY, ah, aZ, a0, ai, a1, aj int32
	var a2, ak, N, k, a3, O, a4, a5, a6, a7, al, E, a8, am, a9, an int32
	var ao, F, G, x, ba, bb, ap, aq, bc, bd, be, y, z, A, B, C int32
	var bf, bg, bh, S, T, U, V, W, bi, bj, bk, X, ar, as, at, au int32
	var bl, bm, Y, bn, bo, bp, l, n, o, p, q, r, s, bq, br, bs int32
	var bt, bu, bv, t, bw, bx, by int32
	u = 0
	av = m.G1
	if av == 2 {
		goto c
	}
	c = l0
	d = l1
	Z = u
	H = u
	i = u
	aa = u
	j = u
d:
	aH = m.G1
	if aH == 2 {
		goto e
	}
	e = u
f:
	aO = m.G1
	if aO == 0 {
		goto g
	}
	v = Z
	w = aa
h:
	aQ = m.G1
	if aQ == 0 {
		goto i
	}
	D = v
	J = H
j:
	aR = m.G1
	if D != 0 {
		goto k
	}
	ac = 1
l:
	if ac != 0 {
		goto m
	}
	f = J
n:
	aW = m.G1
	if aW == 0 {
		goto o
	}
	K = D
	P = i
	g = j
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
	R = P
r:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
t:
	a0 = m.G1
	if a0 == 0 {
		goto u
	}
	ai = R
v:
	a1 = m.G1
	if a1 == 0 {
		goto w
	}
	N = K
	k = ai
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	O = N
z:
	a4 = m.G1
	if a4|O == 0 {
		E = d >> 1
		goto A
	}
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	al = d
C:
	E = al
A:
	a8 = m.G1
	if a8 == 0 {
		goto D
	}
	an = O
	ao = f
E:
	F = E
	G = an
	x = ao
F:
	ba = m.G1
	bb = m.G1
	if bb != 0 {
		goto G
	}
	if x&2048 != 0 {
		y = F
		z = G
		A = x
		B = k
		C = g
		goto b
	}
	ap = base.B2i32(x&16415 != 16389)
H:
	if ap != 0 {
		goto I
	}
	aq = 1
J:
	if aq != 0 {
		goto K
	}
L:
	be = m.G1
	if be == 0 {
		goto M
	}
	y = F
	z = G
	A = x
	B = k
	C = g
b:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
O:
	bh = m.G1
	if bh == 0 {
		goto P
	}
	S = y
	T = z
	U = A
	V = B
	W = C
Q:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
S:
	bk = m.G1
	if bk == 0 {
		goto T
	}
	X = S
	ar = T
	as = U
	at = V
	au = W
U:
	bl = m.G1
	if bl == 0 {
		goto V
	}
	Y = c
W:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
Y:
	bp = m.G1
	if bp == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 28
	az = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aA
	d = aG
	Z = aB
	H = aC
	i = aD
	aa = aE
	j = aF
	goto d
a:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = s
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = r
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 28
	m.StepsLeft = b
	return 0
e:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	e = aN
	goto f
g:
	aP = m.G0
	ab = aP - 16
	m.G0 = ab
	v = base.B2i32(c == 0)
	w = ab
	goto h
i:
	if v != 0 {
		y = d
		z = v
		A = H
		B = i
		C = j
		goto b
	}
	if c&3 != 0 {
		y = d
		z = v
		A = H
		B = i
		C = j
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&2048 != 0 {
		y = d
		z = v
		A = I
		B = i
		C = j
		goto b
	}
	D = base.B2i32(I&16415 != 16389)
	J = I
	goto j
k:
	ac = aR
	goto l
m:
	aS = m.G1
	ad = 0
	if base.B2i32(aS == ad)|base.B2i32(e == ad) != 0 {
		goto aa
	}
ab:
	aU = m.G1
	if aU != 0 {
		goto ac
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = aV
ad:
	f = ae
	goto n
aa:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		l = c
		n = d
		o = D
		p = J
		q = i
		r = j
		s = 0
		goto a
	}
	goto ab
ac:
	ae = J
	goto ad
o:
	if f&31 != 12 {
		S = d
		T = D
		U = f
		V = i
		W = j
		goto Q
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = af & -2
	K = ag
	P = ag
	g = af
	goto p
q:
	L = P
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 17161264 {
		ai = L
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(L)+52))
	if Q != 0 {
		L = Q
		goto ae
	}
	R = Q
	goto r
s:
	m.StepsLeft = b - 1
	Fn2371(m, K, 17161264)
	a = m.M
	b = m.StepsLeft
	ah = 1
	aZ = m.G1
	if aZ == ah {
		l = c
		n = d
		o = K
		p = f
		q = R
		r = g
		s = ah
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aj = c + 20
	if g&1 == 0 {
		goto af
	}
	ak = aj
ag:
	N = d & -3
	k = ak
	goto x
af:
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = a2
	goto ag
y:
	if N != 0 {
		O = base.B2i32(d&1 == 0)
		goto z
	}
	F = 0
	G = N
	x = f
	goto F
B:
	m.StepsLeft = b - 1
	a6 = Fn4254(m, d)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		l = c
		n = d
		o = O
		p = f
		q = k
		r = g
		s = 2
		goto a
	}
	al = a6
	goto C
D:
	am = base.B2i32(E < 0)
	if E < 0 {
		X = E
		ar = am
		as = f
		at = k
		au = g
		goto U
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	an = am
	ao = a9
	goto E
G:
	ap = G
	goto H
I:
	aq = ba
	goto J
K:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 3) != 0 {
		goto ah
	}
ai:
	goto L
ah:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		l = c
		n = F
		o = G
		p = x
		q = k
		r = g
		s = 3
		goto a
	}
	goto ai
M:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = F
	m.G0 = w + 16
	m.StepsLeft = b
	return 2
N:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		l = c
		n = y
		o = z
		p = A
		q = B
		r = C
		s = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16852670)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		l = c
		n = S
		o = T
		p = U
		q = V
		r = W
		s = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(w))) = 16844264
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = X
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = bm
	goto W
X:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16939124, w)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		l = Y
		n = X
		o = ar
		p = as
		q = at
		r = au
		s = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn160(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, av, aw, ax, ay, az, h, aA, aB, aC, aD, aE, aF, aG, c, d int32
	var Z, H, i, aa, j, aH, aI, aJ, aK, aL, aM, aN, e, aO, aP, ab int32
	var v, w, aQ, I, D, J, aR, ac, aS, ad, aT, aU, aV, ae, f, aW int32
	var af, ag, K, P, g, aX, L, Q, R, aY, ah, aZ, a0, ai, a1, aj int32
	var a2, ak, N, k, a3, O, a4, a5, a6, a7, al, E, a8, am, a9, an int32
	var ao, F, G, x, ba, bb, ap, aq, bc, bd, be, y, z, A, B, C int32
	var bf, bg, bh, S, T, U, V, W, bi, bj, bk, X, ar, as, at, au int32
	var bl, bm, Y, bn, bo, bp, l, n, o, p, q, r, s, bq, br, bs int32
	var bt, bu, bv, t, bw, bx, by int32
	u = 0
	av = m.G1
	if av == 2 {
		goto c
	}
	c = l0
	d = l1
	Z = u
	H = u
	i = u
	aa = u
	j = u
d:
	aH = m.G1
	if aH == 2 {
		goto e
	}
	e = u
f:
	aO = m.G1
	if aO == 0 {
		goto g
	}
	v = Z
	w = aa
h:
	aQ = m.G1
	if aQ == 0 {
		goto i
	}
	D = v
	J = H
j:
	aR = m.G1
	if D != 0 {
		goto k
	}
	ac = 1
l:
	if ac != 0 {
		goto m
	}
	f = J
n:
	aW = m.G1
	if aW == 0 {
		goto o
	}
	K = D
	P = i
	g = j
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
	R = P
r:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
t:
	a0 = m.G1
	if a0 == 0 {
		goto u
	}
	ai = R
v:
	a1 = m.G1
	if a1 == 0 {
		goto w
	}
	N = K
	k = ai
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	O = N
z:
	a4 = m.G1
	if a4|O == 0 {
		E = d >> 1
		goto A
	}
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	al = d
C:
	E = al
A:
	a8 = m.G1
	if a8 == 0 {
		goto D
	}
	an = O
	ao = f
E:
	F = E
	G = an
	x = ao
F:
	ba = m.G1
	bb = m.G1
	if bb != 0 {
		goto G
	}
	if x&2048 != 0 {
		y = F
		z = G
		A = x
		B = k
		C = g
		goto b
	}
	ap = base.B2i32(x&16415 != 16389)
H:
	if ap != 0 {
		goto I
	}
	aq = 1
J:
	if aq != 0 {
		goto K
	}
L:
	be = m.G1
	if be == 0 {
		goto M
	}
	y = F
	z = G
	A = x
	B = k
	C = g
b:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
O:
	bh = m.G1
	if bh == 0 {
		goto P
	}
	S = y
	T = z
	U = A
	V = B
	W = C
Q:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
S:
	bk = m.G1
	if bk == 0 {
		goto T
	}
	X = S
	ar = T
	as = U
	at = V
	au = W
U:
	bl = m.G1
	if bl == 0 {
		goto V
	}
	Y = c
W:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
Y:
	bp = m.G1
	if bp == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 28
	az = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aA
	d = aG
	Z = aB
	H = aC
	i = aD
	aa = aE
	j = aF
	goto d
a:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = s
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = r
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 28
	m.StepsLeft = b
	return 0
e:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	e = aN
	goto f
g:
	aP = m.G0
	ab = aP - 16
	m.G0 = ab
	v = base.B2i32(c == 0)
	w = ab
	goto h
i:
	if v != 0 {
		y = d
		z = v
		A = H
		B = i
		C = j
		goto b
	}
	if c&3 != 0 {
		y = d
		z = v
		A = H
		B = i
		C = j
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&2048 != 0 {
		y = d
		z = v
		A = I
		B = i
		C = j
		goto b
	}
	D = base.B2i32(I&16415 != 16389)
	J = I
	goto j
k:
	ac = aR
	goto l
m:
	aS = m.G1
	ad = 0
	if base.B2i32(aS == ad)|base.B2i32(e == ad) != 0 {
		goto aa
	}
ab:
	aU = m.G1
	if aU != 0 {
		goto ac
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = aV
ad:
	f = ae
	goto n
aa:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		l = c
		n = d
		o = D
		p = J
		q = i
		r = j
		s = 0
		goto a
	}
	goto ab
ac:
	ae = J
	goto ad
o:
	if f&31 != 12 {
		S = d
		T = D
		U = f
		V = i
		W = j
		goto Q
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = af & -2
	K = ag
	P = ag
	g = af
	goto p
q:
	L = P
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 17161264 {
		ai = L
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(L)+52))
	if Q != 0 {
		L = Q
		goto ae
	}
	R = Q
	goto r
s:
	m.StepsLeft = b - 1
	Fn2371(m, K, 17161264)
	a = m.M
	b = m.StepsLeft
	ah = 1
	aZ = m.G1
	if aZ == ah {
		l = c
		n = d
		o = K
		p = f
		q = R
		r = g
		s = ah
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aj = c + 20
	if g&1 == 0 {
		goto af
	}
	ak = aj
ag:
	N = d & -3
	k = ak
	goto x
af:
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = a2
	goto ag
y:
	if N != 0 {
		O = base.B2i32(d&1 == 0)
		goto z
	}
	F = 0
	G = N
	x = f
	goto F
B:
	m.StepsLeft = b - 1
	a6 = Fn4254(m, d)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		l = c
		n = d
		o = O
		p = f
		q = k
		r = g
		s = 2
		goto a
	}
	al = a6
	goto C
D:
	am = base.B2i32(E < 0)
	if E < 0 {
		X = E
		ar = am
		as = f
		at = k
		au = g
		goto U
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	an = am
	ao = a9
	goto E
G:
	ap = G
	goto H
I:
	aq = ba
	goto J
K:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 3) != 0 {
		goto ah
	}
ai:
	goto L
ah:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		l = c
		n = F
		o = G
		p = x
		q = k
		r = g
		s = 3
		goto a
	}
	goto ai
M:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = F
	m.G0 = w + 16
	m.StepsLeft = b
	return 2
N:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		l = c
		n = y
		o = z
		p = A
		q = B
		r = C
		s = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16852670)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		l = c
		n = S
		o = T
		p = U
		q = V
		r = W
		s = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(w))) = 16841556
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = X
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = bm
	goto W
X:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16939124, w)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		l = Y
		n = X
		o = ar
		p = as
		q = at
		r = au
		s = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bm, bn, bo, bp, bq, c, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var d, i, R, aB, aC, F, G, S, j, bA, bB, bC, bD, bE, bF, bG int32
	var k, bH, bI, aD, T, f, bJ, U, bK, bL, aE, V, aF, bM, bN, W int32
	var aG, H, X, bO, aH, Y, bP, bQ, bR, bS, bT, aI, bU, bV, l, aJ int32
	var bW, bX, bY, bZ, b0, b1, b2, Z, b3, aK, I, aL, b4, J, b5, aM int32
	var b6, b7, aa, b8, q, aN, b9, ca, ab, cb, cc, aO, cd, aP, ce, aQ int32
	var aR, aS, cf, cg, ch, ci, cj, ck, aT, cl, cm, cn, ac, co, ad, cp int32
	var aU, aV, aW, ae, af, ag, aX, cq, ah, ai, aj, cr, cs, aY, aZ, g int32
	var ak, al, n, ct, cu, am, r, cv, an, ao, cw, a0, a1, a2, K, ap int32
	var aq, ar, as, at, cx, a3, cy, cz, au, L, s, t, o, p, cA, N int32
	var O, cB, a4, cC, cD, cE, cF, cG, av, cH, cI, cJ, P, aw, a5, cK int32
	var cL, cM, cN, cO, cP, cQ, a6, cR, cS, ax, cT, a7, a8, cU, cV, a9 int32
	var cW, cX, cY, cZ, c0, c1, c2, ay, c3, c4, c5, ba, c6, az, c7, bb int32
	var bc, bd, c8, be, bf, bg, bh, c9, bi, u, v, w, da, bj, bk, Q int32
	var x, db, dc, dd, aA, de, df, dg, bl, dh, y, z, A, B, C, D int32
	var E, di, dj, dk, dl, dm, dn, e, do, dp, dq int32
	h = 0
	bm = m.G1
	if bm == 2 {
		goto g
	}
	d = l0
	i = l1
	R = l2
	aB = h
	aC = h
	F = h
	G = h
	S = h
	j = h
h:
	bA = m.G1
	if bA == 2 {
		goto i
	}
	k = h
j:
	bH = m.G1
	if bH == 0 {
		goto k
	}
	T = aB
	f = aC
l:
	bJ = m.G1
	if bJ == 0 {
		goto m
	}
	H = T
	X = S
n:
	bO = m.G1
	aH = 0
	if base.B2i32(bO == aH)|base.B2i32(k == aH) != 0 {
		goto o
	}
	ad = X
p:
	cp = m.G1
	if cp == 0 {
		goto q
	}
	aV = H
	aW = j
r:
	ae = aV
	af = ad
	ag = aW
s:
	aX = 0
	cq = m.G1
	if cq == aX {
		g = ae
		ak = af
		al = ag
		n = aX
		goto t
	}
	ah = ae
	ai = af
	aj = ag
c:
	cr = m.G1
	if cr != 0 {
		goto u
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	aY = cs
	aZ = 1
v:
	g = ah
	ak = ai
	al = aY
	n = aZ
t:
	ct = m.G1
	if ct == 0 {
		goto w
	}
	a0 = n
	a1 = F
	a2 = G
x:
	K = a0
	ap = g
	aq = a1
	ar = a2
	as = ak
	at = al
y:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
A:
	cz = m.G1
	if cz == 0 {
		goto B
	}
	au = K
	L = ap
	s = aq
	t = ar
	o = as
	p = at
C:
	cA = m.G1
	if cA == 0 {
		goto D
	}
	N = s
	O = t
E:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
	az = p
G:
	c7 = m.G1
	if c7 == 0 {
		u = N
		v = O
		w = az
		goto d
	}
	bb = N
	bc = O
	bd = az
H:
	c8 = m.G1
	if c8 != 0 {
		goto I
	}
	be = 6
J:
	bf = bb
	bg = be
	bh = bd
K:
	c9 = m.G1
	if c9 != 0 {
		goto L
	}
	bi = 4598323
M:
	u = bi
	v = bg
	w = bh
d:
	da = m.G1
	if da == 0 {
		goto N
	}
	Q = au
	x = L
O:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(k == 3) != 0 {
		goto P
	}
	aA = Q
Q:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(k == 4) != 0 {
		goto R
	}
	bl = x
S:
	dh = m.G1
	if dh == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 36
	bq = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	by = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = br
	i = bz
	R = bs
	aB = bt
	aC = bu
	F = bv
	G = bw
	S = bx
	j = by
	goto h
a:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = E
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 36
	m.StepsLeft = b
	return 0
i:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	k = bG
	goto j
k:
	bI = m.G0
	aD = bI - 16
	m.G0 = aD
	T = base.B2i32(d <= 0)
	f = aD
	goto l
m:
	if T == 0 {
		goto U
	}
	W = 0
	if d < W {
		K = d
		ap = W
		aq = F
		ar = G
		as = S
		at = j
		goto y
	}
	aG = 2
	ae = W
	af = aG
	ag = aG
	goto s
V:
	H = bK
	X = U
	goto n
U:
	U = 2
	bK = *(*int32)(unsafe.Add(a, uint32(d<<(uint(U)%32)+i-4)))
	bL = m.G0
	aE = 16
	V = bL - aE
	m.G0 = V
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aF
	bM = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	m.StepsLeft = b - 1
	bN = Fn6940(m, bM)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + aE
	if bN != 0 {
		goto V
	}
	ah = d
	ai = U
	aj = j
	goto c
o:
	Y = 0
	bP = m.G1
	if bP == 2 {
		goto W
	}
	l = H
	aJ = Y
X:
	bW = m.G1
	if bW == 2 {
		goto Y
	}
	Z = Y
Z:
	b3 = m.G1
	if b3 == 0 {
		goto aa
	}
	I = aJ
	aL = Y
ab:
	b4 = m.G1
	if b4 == 0 {
		goto ac
	}
	J = I
ad:
	b5 = m.G1
	aM = 0
	if base.B2i32(b5 == aM)|base.B2i32(Z == aM) != 0 {
		goto ae
	}
	aa = l
af:
	b8 = m.G1
	if b8 == 0 {
		goto ag
	}
	q = aa
	aN = J
ah:
	b9 = m.G1
	if b9 == 0 {
		goto ai
	}
	ab = aN
aj:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(Z == 1) != 0 {
		goto ak
	}
	aP = q
al:
	ce = m.G1
	if ce == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	co = m.G1
	if co == 1 {
		y = d
		z = H
		A = F
		B = G
		C = X
		D = j
		E = 0
		goto a
	}
	ad = ac
	goto p
W:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aI)))
	bV = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	l = bU
	aJ = bV
	goto X
e:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aS
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aR
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 8
	ac = 0
	goto b
Y:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	Z = b2
	goto Z
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	I = aK
	aL = aK & 32768
	goto ab
ac:
	if aL != 0 {
		q = l
		aN = I
		goto ah
	}
	J = int32(uint32(I)>>16) & 15
	goto ad
ae:
	m.StepsLeft = b - 1
	b6 = Fn3097(m, l, J)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		aQ = l
		aR = J
		aS = 0
		goto e
	}
	aa = b6
	goto af
ag:
	ac = aa
	goto b
ai:
	ca = *(*int32)(unsafe.Add(a, uint32(q+28)))
	ab = ca
	goto aj
ak:
	m.StepsLeft = b - 1
	cc = Fn3097(m, q, ab)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cd = m.G1
	if cd == aO {
		aQ = q
		aR = ab
		aS = aO
		goto e
	}
	aP = cc
	goto al
am:
	ac = aP
	goto b
q:
	aU = d - 1
	if aU != 0 {
		ah = aU
		ai = ad
		aj = j
		goto c
	}
	aV = 0
	aW = 2
	goto r
u:
	aY = aj
	aZ = d
	goto v
w:
	if uint32(g) <= uint32(n) {
		goto an
	}
	cu = *(*int32)(unsafe.Add(a, uint32(i+n<<2)))
	am = cu
	r = n + 1
ao:
	if uint32(g) <= uint32(r) {
		goto ap
	}
	cv = *(*int32)(unsafe.Add(a, uint32(r<<2+i)))
	an = cv
	ao = r + 1
aq:
	cw = base.B2i32(ao == g)
	if ao == g {
		au = cw
		L = g
		s = an
		t = am
		o = ak
		p = al
		goto C
	}
	a0 = g
	a1 = an
	a2 = am
	goto x
an:
	am = 2
	r = n
	goto ao
ap:
	an = 2
	ao = r
	goto aq
z:
	m.StepsLeft = b - 1
	Fn6954(m, K, 0, 3)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cy = m.G1
	if cy == a3 {
		y = K
		z = ap
		A = aq
		B = ar
		C = as
		D = at
		E = a3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	switch L {
	case 0:
	case 1:
		bb = s
		bc = t
		bd = p
		goto H
	case 2:
		bf = s
		bg = t
		bh = p
		goto K
	default:
		u = s
		v = t
		w = p
		goto d
	}
	N = 4598323
	O = 6
	goto E
F:
	a4 = 0
	cC = m.G1
	if cC == 2 {
		goto ar
	}
	P = 16921315
	aw = 11
	a5 = a4
as:
	cK = m.G1
	if cK == 2 {
		goto at
	}
	a6 = a4
au:
	cR = m.G1
	if cR == 0 {
		goto av
	}
	ax = a5
aw:
	cT = m.G1
	a7 = 0
	if base.B2i32(cT == a7)|base.B2i32(a6 == a7) != 0 {
		goto ax
	}
	a9 = P
ay:
	cW = m.G1
	if cW == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c6 = m.G1
	if c6 == 1 {
		y = au
		z = L
		A = N
		B = O
		C = o
		D = p
		E = 2
		goto a
	}
	az = ba
	goto G
ar:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 12
	cG = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(av)))
	cI = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(av)+8))
	P = cH
	aw = cI
	a5 = cJ
	goto as
aA:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = a8
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = P
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	ba = 0
	goto f
at:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	a6 = cQ
	goto au
av:
	cS = *(*int32)(unsafe.Add(a, _consts[3]))
	ax = cS
	goto aw
ax:
	a8 = 0
	m.StepsLeft = b - 1
	cU = Fn5906(m, ax, P, aw, a8)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto aA
	}
	a9 = cU
	goto ay
az:
	ba = a9
	goto f
I:
	be = bc
	goto J
L:
	bi = bf
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	bj = 2
	if o != bj {
		goto aB
	}
	bk = bj
aC:
	Q = f + 4
	x = bk
	goto O
aB:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	bk = 3
	goto aC
P:
	m.StepsLeft = b - 1
	dc = Fn232(m, x, Q, f)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		y = Q
		z = x
		A = u
		B = v
		C = o
		D = w
		E = 3
		goto a
	}
	aA = dc
	goto Q
R:
	m.StepsLeft = b - 1
	df = Fn351(m, R, aA, u)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		y = aA
		z = x
		A = u
		B = v
		C = o
		D = w
		E = 4
		goto a
	}
	bl = df
	goto S
T:
	m.G0 = f + 16
	m.StepsLeft = b
	return bl
}
func Fn317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bs, bt, bu, bv, bw, c, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var d, e, S, aF, aG, G, H, T, j, bG, bH, bI, bJ, bK, bL, bM int32
	var k, bN, bO, aH, U, g, bP, V, bQ, bR, aI, W, aJ, bS, bT, X int32
	var aK, I, Y, bU, aL, Z, bV, bW, bX, bY, bZ, aM, b0, b1, l, aN int32
	var b2, b3, b4, b5, b6, b7, b8, aa, b9, aO, J, aP, ca, K, cb, aQ int32
	var cc, cd, ab, ce, r, aR, cf, cg, ac, ch, ci, aS, cj, aT, ck, aU int32
	var aV, aW, cl, cm, cn, co, cp, cq, aX, cr, cs, ct, ad, cu, ae, cv int32
	var aY, aZ, a0, af, ag, ah, a1, cw, ai, aj, ak, cx, cy, a2, a3, h int32
	var al, am, n, cz, cA, an, s, a4, cB, ao, ap, aq, cC, a5, a6, a7 int32
	var a8, L, ar, as, at, au, av, aw, cD, a9, cE, cF, ax, ay, o, t int32
	var u, p, q, cG, N, O, cH, ba, cI, cJ, cK, cL, cM, az, cN, cO int32
	var cP, P, aA, bb, cQ, cR, cS, cT, cU, cV, cW, bc, cX, cY, aB, cZ int32
	var bd, be, c0, c1, bf, c2, c3, c4, c5, c6, c7, c8, aC, c9, da, db int32
	var bg, dc, aD, dd, bh, bi, bj, de, bk, bl, bm, bn, df, bo, v, w int32
	var x, dg, bp, bq, Q, R, dh, di, dj, aE, dk, dl, dm, br, dn, y int32
	var z, A, B, C, D, E, F, do, dp, dq, dr, ds, dt, f, du, dv int32
	var dw int32
	i = 0
	bs = m.G1
	if bs == 2 {
		goto g
	}
	d = l0
	e = l1
	S = l2
	aF = i
	aG = i
	G = i
	H = i
	T = i
	j = i
h:
	bG = m.G1
	if bG == 2 {
		goto i
	}
	k = i
j:
	bN = m.G1
	if bN == 0 {
		goto k
	}
	U = aF
	g = aG
l:
	bP = m.G1
	if bP == 0 {
		goto m
	}
	I = U
	Y = T
n:
	bU = m.G1
	aL = 0
	if base.B2i32(bU == aL)|base.B2i32(k == aL) != 0 {
		goto o
	}
	ae = Y
p:
	cv = m.G1
	if cv == 0 {
		goto q
	}
	aZ = I
	a0 = j
r:
	af = aZ
	ag = ae
	ah = a0
s:
	a1 = 0
	cw = m.G1
	if cw == a1 {
		h = af
		al = ag
		am = ah
		n = a1
		goto t
	}
	ai = af
	aj = ag
	ak = ah
c:
	cx = m.G1
	if cx != 0 {
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = cy
	a3 = 1
v:
	h = ai
	al = aj
	am = a2
	n = a3
t:
	cz = m.G1
	if cz == 0 {
		goto w
	}
	a5 = n
	a6 = e
	a7 = G
	a8 = H
x:
	L = a5
	ar = a6
	as = h
	at = a7
	au = a8
	av = al
	aw = am
y:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
A:
	cF = m.G1
	if cF == 0 {
		goto B
	}
	ax = L
	ay = ar
	o = as
	t = at
	u = au
	p = av
	q = aw
C:
	cG = m.G1
	if cG == 0 {
		goto D
	}
	N = t
	O = u
E:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
	aD = q
G:
	dd = m.G1
	if dd == 0 {
		v = N
		w = O
		x = aD
		goto d
	}
	bh = N
	bi = O
	bj = aD
H:
	de = m.G1
	if de != 0 {
		goto I
	}
	bk = 6
J:
	bl = bh
	bm = bk
	bn = bj
K:
	df = m.G1
	if df != 0 {
		goto L
	}
	bo = 4598323
M:
	v = bo
	w = bm
	x = bn
d:
	dg = m.G1
	if dg == 0 {
		goto N
	}
	Q = ax
	R = ay
O:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 3) != 0 {
		goto P
	}
	aE = Q
Q:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(k == 4) != 0 {
		goto R
	}
	br = o
S:
	dn = m.G1
	if dn == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 36
	bw = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = bx
	e = bF
	S = by
	aF = bz
	aG = bA
	G = bB
	H = bC
	T = bD
	j = bE
	goto h
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = F
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = E
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 36
	m.StepsLeft = b
	return 0
i:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	k = bM
	goto j
k:
	bO = m.G0
	aH = bO - 16
	m.G0 = aH
	U = base.B2i32(d <= 0)
	g = aH
	goto l
m:
	if U == 0 {
		goto U
	}
	X = 0
	if d < X {
		L = d
		ar = e
		as = X
		at = G
		au = H
		av = T
		aw = j
		goto y
	}
	aK = 2
	af = X
	ag = aK
	ah = aK
	goto s
V:
	I = bQ
	Y = V
	goto n
U:
	V = 2
	bQ = *(*int32)(unsafe.Add(a, uint32(d<<(uint(V)%32)+e-4)))
	bR = m.G0
	aI = 16
	W = bR - aI
	m.G0 = W
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aJ
	bS = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	m.StepsLeft = b - 1
	bT = Fn6940(m, bS)
	a = m.M
	b = m.StepsLeft
	m.G0 = W + aI
	if bT != 0 {
		goto V
	}
	ai = d
	aj = V
	ak = j
	goto c
o:
	Z = 0
	bV = m.G1
	if bV == 2 {
		goto W
	}
	l = I
	aN = Z
X:
	b2 = m.G1
	if b2 == 2 {
		goto Y
	}
	aa = Z
Z:
	b9 = m.G1
	if b9 == 0 {
		goto aa
	}
	J = aN
	aP = Z
ab:
	ca = m.G1
	if ca == 0 {
		goto ac
	}
	K = J
ad:
	cb = m.G1
	aQ = 0
	if base.B2i32(cb == aQ)|base.B2i32(aa == aQ) != 0 {
		goto ae
	}
	ab = l
af:
	ce = m.G1
	if ce == 0 {
		goto ag
	}
	r = ab
	aR = K
ah:
	cf = m.G1
	if cf == 0 {
		goto ai
	}
	ac = aR
aj:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(aa == 1) != 0 {
		goto ak
	}
	aT = r
al:
	ck = m.G1
	if ck == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cu = m.G1
	if cu == 1 {
		y = d
		z = e
		A = I
		B = G
		C = H
		D = Y
		E = j
		F = 0
		goto a
	}
	ae = ad
	goto p
W:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	l = b0
	aN = b1
	goto X
e:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aW
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	ad = 0
	goto b
Y:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aa = b8
	goto Z
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	J = aO
	aP = aO & 32768
	goto ab
ac:
	if aP != 0 {
		r = l
		aR = J
		goto ah
	}
	K = int32(uint32(J)>>16) & 15
	goto ad
ae:
	m.StepsLeft = b - 1
	cc = Fn3097(m, l, K)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		aU = l
		aV = K
		aW = 0
		goto e
	}
	ab = cc
	goto af
ag:
	ad = ab
	goto b
ai:
	cg = *(*int32)(unsafe.Add(a, uint32(r+28)))
	ac = cg
	goto aj
ak:
	m.StepsLeft = b - 1
	ci = Fn3097(m, r, ac)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cj = m.G1
	if cj == aS {
		aU = r
		aV = ac
		aW = aS
		goto e
	}
	aT = ci
	goto al
am:
	ad = aT
	goto b
q:
	aY = d - 1
	if aY != 0 {
		ai = aY
		aj = ae
		ak = j
		goto c
	}
	aZ = 0
	a0 = 2
	goto r
u:
	a2 = ak
	a3 = d
	goto v
w:
	if uint32(h) <= uint32(n) {
		goto an
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e+n<<2)))
	an = cA
	s = n + 1
ao:
	if uint32(h) <= uint32(s) {
		goto ap
	}
	a4 = s<<2 + e
	cB = *(*int32)(unsafe.Add(a, uint32(a4)))
	ao = a4
	ap = cB
	aq = s + 1
aq:
	cC = base.B2i32(aq == h)
	if aq == h {
		ax = cC
		ay = ao
		o = h
		t = ap
		u = an
		p = al
		q = am
		goto C
	}
	a5 = h
	a6 = ao
	a7 = ap
	a8 = an
	goto x
an:
	an = 2
	s = n
	goto ao
ap:
	ao = e
	ap = 2
	aq = s
	goto aq
z:
	m.StepsLeft = b - 1
	Fn6954(m, L, 0, 3)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cE = m.G1
	if cE == a9 {
		y = L
		z = ar
		A = as
		B = at
		C = au
		D = av
		E = aw
		F = a9
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	switch o {
	case 0:
	case 1:
		bh = t
		bi = u
		bj = q
		goto H
	case 2:
		bl = t
		bm = u
		bn = q
		goto K
	default:
		v = t
		w = u
		x = q
		goto d
	}
	N = 4598323
	O = 6
	goto E
F:
	ba = 0
	cI = m.G1
	if cI == 2 {
		goto ar
	}
	P = 16921844
	aA = 26
	bb = ba
as:
	cQ = m.G1
	if cQ == 2 {
		goto at
	}
	bc = ba
au:
	cX = m.G1
	if cX == 0 {
		goto av
	}
	aB = bb
aw:
	cZ = m.G1
	bd = 0
	if base.B2i32(cZ == bd)|base.B2i32(bc == bd) != 0 {
		goto ax
	}
	bf = P
ay:
	c2 = m.G1
	if c2 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dc = m.G1
	if dc == 1 {
		y = ax
		z = ay
		A = o
		B = N
		C = O
		D = p
		E = q
		F = 2
		goto a
	}
	aD = bg
	goto G
ar:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(az)))
	cO = *(*int32)(unsafe.Add(a, uint32(az)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(az)+8))
	P = cN
	aA = cO
	bb = cP
	goto as
aA:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = be
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = P
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aB
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	bg = 0
	goto f
at:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bc = cW
	goto au
av:
	cY = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = cY
	goto aw
ax:
	be = 0
	m.StepsLeft = b - 1
	c0 = Fn5906(m, aB, P, aA, be)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aA
	}
	bf = c0
	goto ay
az:
	bg = bf
	goto f
I:
	bk = bi
	goto J
L:
	bo = bl
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	bp = 2
	if p == bp {
		goto aB
	}
	bq = 3
aC:
	Q = bq
	R = g + 4
	goto O
aB:
	bq = bp
	goto aC
P:
	m.StepsLeft = b - 1
	di = Fn232(m, Q, R, g)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		y = Q
		z = R
		A = o
		B = v
		C = w
		D = p
		E = x
		F = 3
		goto a
	}
	aE = di
	goto Q
R:
	m.StepsLeft = b - 1
	dl = Fn379(m, S, aE, v)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		y = aE
		z = R
		A = o
		B = v
		C = w
		D = p
		E = x
		F = 4
		goto a
	}
	br = dl
	goto S
T:
	m.G0 = g + 16
	m.StepsLeft = b
	return br
}
func Fn376(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ar, as, at, au, av, o, aw, ax, ay, az, aA, c, x, T, U int32
	var V, aB, aC, aD, aE, aF, aG, aH, e, aI, aJ, W, X, I, j, d int32
	var aK, y, aL, Y, aM, Z, aa, ab, ac, J, p, aN, K, q, aO, ad int32
	var aP, ae, aQ, aR, L, aS, z, aT, A, aU, N, aV, aW, k, aX, B int32
	var aY, af, aZ, a0, l, a1, a2, r, a3, ag, a4, ah, a5, a6, O, a7 int32
	var C, a8, a9, ai, ba, bb, P, bc, n, Q, s, bd, be, t, bf, aj int32
	var bg, bh, bi, R, bj, S, bk, ak, bl, bm, al, D, E, bn, f, g int32
	var h, i, bo, bp, bq, br, bs, bt, u, bu, bv, bw int32
	var v, F, G, am, H, an, ao, ap float64
	var aq int64
	w = 0
	ar = m.G1
	if ar == 2 {
		goto f
	}
	c = l0
	x = l1
	T = w
	U = w
	V = w
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	e = w
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	I = T
	j = U
	d = V
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	y = I
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	K = y
	q = j
o:
	aO = m.G1
	if q != 0 {
		goto p
	}
	ad = 1
q:
	if ad != 0 {
		goto r
	}
	z = q
s:
	aT = m.G1
	if aT == 0 {
		goto t
	}
	A = K
u:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	k = A
w:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	B = z
y:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	l = B
A:
	a1 = m.G1
	if a1 == 0 {
		goto B
	}
	r = c
C:
	a3 = m.G1
	if r != 0 {
		goto D
	}
	ag = 1
E:
	if ag != 0 {
		goto F
	}
	C = r
G:
	a8 = m.G1
	if a8 == 0 {
		goto H
	}
I:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
	P = l
K:
	bc = m.G1
	if bc == 0 {
		goto L
	}
	n = C
	Q = k
	s = P
d:
	bd = m.G1
	if bd == 0 {
		goto M
	}
	t = Q
N:
	bf = m.G1
	if t != 0 {
		goto O
	}
	aj = 1
P:
	if aj != 0 {
		goto Q
	}
	S = t
R:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	al = n
T:
	D = al
	E = s
c:
	bn = m.G1
	if bn == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = aw
	x = aA
	T = ax
	U = ay
	V = az
	goto g
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = i
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
	m.StepsLeft = b
	return 0
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	e = aH
	goto i
j:
	aJ = m.G0
	W = aJ - 48
	m.G0 = W
	X = 1
	I = c & X
	j = X
	d = W
	goto k
l:
	if I != 0 {
		D = c
		E = j
		goto c
	}
	y = base.B2i32(c == 0)
	goto m
n:
	if y != 0 {
		p = y
		goto b
	}
	Y = c & 2
	if Y != 0 {
		p = Y
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aM&31 - 4
	switch Z {
	case 0:
		goto V
	default:
		p = Z
	case 6:
		D = c
		E = j
		goto c
	case 11:
		goto W
	}
b:
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	K = p
	q = aN
	goto o
V:
	v = *(*float64)(unsafe.Add(a, uint32(c+12)))
	aq = base.I64_reinterpret_f64(v)
	ac = base.I32_wrap_i64(int64(uint64(aq)>>52)) & 2047
	if uint32(ac) <= 1074 {
		goto X
	}
	ao = v
Y:
	ap = ao
Z:
	J = base.F64_eq(v, ap)
	if J != 0 {
		n = c
		Q = J
		s = j
		goto d
	}
	p = J
	goto b
W:
	aa = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ab = base.B2i32(aa != 3)
	if aa != 3 {
		p = ab
		goto b
	}
	n = c
	Q = ab
	s = j
	goto d
X:
	if uint32(ac) <= 1021 {
		goto aa
	}
	F = base.F64_abs(v)
	G = base.F64_sub(base.F64_add(base.F64_add(F, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), F)
	if base.F64_gt(G, float64(0.5)) != 0 {
		goto ab
	}
	am = base.F64_add(F, G)
	if base.F64_le(G, float64(-0.5)) == 0 {
		H = am
		goto e
	}
	H = base.F64_add(am, float64(1))
e:
	if aq < 0 {
		goto ac
	}
	an = H
ad:
	ao = an
	goto Y
aa:
	ap = base.F64_mul(v, float64(0))
	goto Z
ab:
	H = base.F64_add(base.F64_add(F, G), float64(-1))
	goto e
ac:
	an = base.F64_neg(H)
	goto ad
p:
	ad = aO
	goto q
r:
	aP = m.G1
	ae = 0
	if base.B2i32(aP == ae)|base.B2i32(e == ae) != 0 {
		goto ae
	}
	L = q
af:
	aS = m.G1
	if aS == 0 {
		goto ag
	}
ah:
	z = L
	goto s
ae:
	m.StepsLeft = b - 1
	aQ = Fn6292(m, 16783044, 3)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		f = c
		g = K
		h = q
		i = 0
		goto a
	}
	L = aQ
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[4])) = L
	goto ah
t:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 3
	A = d + 32
	goto u
v:
	N = 1
	m.StepsLeft = b - 1
	aV = Fn6978(m, c, z, N, A)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == N {
		f = c
		g = A
		h = z
		i = N
		goto a
	}
	k = aV
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 3
	B = d + 16
	goto y
z:
	af = 1
	m.StepsLeft = b - 1
	aZ = Fn6978(m, c, 37, af, B)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == af {
		f = c
		g = k
		h = B
		i = 2
		goto a
	}
	l = aZ
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	a2 = *(*int32)(unsafe.Add(a, _consts[5]))
	r = a2
	goto C
D:
	ag = a3
	goto E
F:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 3) != 0 {
		goto ai
	}
	O = r
aj:
	a7 = m.G1
	if a7 == 0 {
		goto ak
	}
al:
	C = O
	goto G
ai:
	ah = 3
	m.StepsLeft = b - 1
	a5 = Fn6292(m, 16824192, ah)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		f = r
		g = k
		h = l
		i = ah
		goto a
	}
	O = a5
	goto aj
ak:
	*(*int32)(unsafe.Add(a, _consts[5])) = O
	goto al
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = 172801
	goto I
J:
	ai = 1
	m.StepsLeft = b - 1
	ba = Fn6978(m, l, C, ai, d)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == ai {
		f = C
		g = k
		h = l
		i = 4
		goto a
	}
	P = ba
	goto K
L:
	D = k
	E = P
	goto c
M:
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	t = be
	goto N
O:
	aj = bf
	goto P
Q:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(e == 5) != 0 {
		goto am
	}
	R = t
an:
	bj = m.G1
	if bj == 0 {
		goto ao
	}
ap:
	S = R
	goto R
am:
	m.StepsLeft = b - 1
	bh = Fn6292(m, 16841346, 4)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		f = n
		g = t
		h = s
		i = 5
		goto a
	}
	R = bh
	goto an
ao:
	*(*int32)(unsafe.Add(a, _consts[6])) = R
	goto ap
S:
	ak = 0
	m.StepsLeft = b - 1
	bl = Fn6978(m, n, S, ak, ak)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		f = n
		g = S
		h = s
		i = 6
		goto a
	}
	al = bl
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(x))) = E
	m.G0 = d + 48
	m.StepsLeft = b
	return D
}
func Fn377(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ar, as, at, au, av, o, aw, ax, ay, az, aA, c, x, T, U int32
	var V, aB, aC, aD, aE, aF, aG, aH, e, aI, aJ, W, X, I, j, d int32
	var aK, y, aL, Y, aM, Z, aa, ab, ac, J, p, aN, K, q, aO, ad int32
	var aP, ae, aQ, aR, L, aS, z, aT, A, aU, N, aV, aW, k, aX, B int32
	var aY, af, aZ, a0, l, a1, a2, r, a3, ag, a4, ah, a5, a6, O, a7 int32
	var C, a8, a9, ai, ba, bb, P, bc, n, Q, s, bd, be, t, bf, aj int32
	var bg, bh, bi, R, bj, S, bk, ak, bl, bm, al, D, E, bn, f, g int32
	var h, i, bo, bp, bq, br, bs, bt, u, bu, bv, bw int32
	var v, F, G, am, H, an, ao, ap float64
	var aq int64
	w = 0
	ar = m.G1
	if ar == 2 {
		goto f
	}
	c = l0
	x = l1
	T = w
	U = w
	V = w
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	e = w
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	I = T
	j = U
	d = V
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	y = I
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	K = y
	q = j
o:
	aO = m.G1
	if q != 0 {
		goto p
	}
	ad = 1
q:
	if ad != 0 {
		goto r
	}
	z = q
s:
	aT = m.G1
	if aT == 0 {
		goto t
	}
	A = K
u:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	k = A
w:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	B = z
y:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	l = B
A:
	a1 = m.G1
	if a1 == 0 {
		goto B
	}
	r = c
C:
	a3 = m.G1
	if r != 0 {
		goto D
	}
	ag = 1
E:
	if ag != 0 {
		goto F
	}
	C = r
G:
	a8 = m.G1
	if a8 == 0 {
		goto H
	}
I:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
	P = l
K:
	bc = m.G1
	if bc == 0 {
		goto L
	}
	n = C
	Q = k
	s = P
d:
	bd = m.G1
	if bd == 0 {
		goto M
	}
	t = Q
N:
	bf = m.G1
	if t != 0 {
		goto O
	}
	aj = 1
P:
	if aj != 0 {
		goto Q
	}
	S = t
R:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	al = n
T:
	D = al
	E = s
c:
	bn = m.G1
	if bn == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = aw
	x = aA
	T = ax
	U = ay
	V = az
	goto g
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = i
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
	m.StepsLeft = b
	return 0
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	e = aH
	goto i
j:
	aJ = m.G0
	W = aJ - 48
	m.G0 = W
	X = 1
	I = c & X
	j = X
	d = W
	goto k
l:
	if I != 0 {
		D = c
		E = j
		goto c
	}
	y = base.B2i32(c == 0)
	goto m
n:
	if y != 0 {
		p = y
		goto b
	}
	Y = c & 2
	if Y != 0 {
		p = Y
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aM&31 - 4
	switch Z {
	case 0:
		goto V
	default:
		p = Z
	case 6:
		D = c
		E = j
		goto c
	case 11:
		goto W
	}
b:
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	K = p
	q = aN
	goto o
V:
	v = *(*float64)(unsafe.Add(a, uint32(c+12)))
	aq = base.I64_reinterpret_f64(v)
	ac = base.I32_wrap_i64(int64(uint64(aq)>>52)) & 2047
	if uint32(ac) <= 1074 {
		goto X
	}
	ao = v
Y:
	ap = ao
Z:
	J = base.F64_eq(v, ap)
	if J != 0 {
		n = c
		Q = J
		s = j
		goto d
	}
	p = J
	goto b
W:
	aa = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ab = base.B2i32(aa != 3)
	if aa != 3 {
		p = ab
		goto b
	}
	n = c
	Q = ab
	s = j
	goto d
X:
	if uint32(ac) <= 1021 {
		goto aa
	}
	F = base.F64_abs(v)
	G = base.F64_sub(base.F64_add(base.F64_add(F, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), F)
	if base.F64_gt(G, float64(0.5)) != 0 {
		goto ab
	}
	am = base.F64_add(F, G)
	if base.F64_le(G, float64(-0.5)) == 0 {
		H = am
		goto e
	}
	H = base.F64_add(am, float64(1))
e:
	if aq < 0 {
		goto ac
	}
	an = H
ad:
	ao = an
	goto Y
aa:
	ap = base.F64_mul(v, float64(0))
	goto Z
ab:
	H = base.F64_add(base.F64_add(F, G), float64(-1))
	goto e
ac:
	an = base.F64_neg(H)
	goto ad
p:
	ad = aO
	goto q
r:
	aP = m.G1
	ae = 0
	if base.B2i32(aP == ae)|base.B2i32(e == ae) != 0 {
		goto ae
	}
	L = q
af:
	aS = m.G1
	if aS == 0 {
		goto ag
	}
ah:
	z = L
	goto s
ae:
	m.StepsLeft = b - 1
	aQ = Fn6292(m, 16783044, 3)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		f = c
		g = K
		h = q
		i = 0
		goto a
	}
	L = aQ
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[7])) = L
	goto ah
t:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 3
	A = d + 32
	goto u
v:
	N = 1
	m.StepsLeft = b - 1
	aV = Fn6978(m, c, z, N, A)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == N {
		f = c
		g = A
		h = z
		i = N
		goto a
	}
	k = aV
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 3
	B = d + 16
	goto y
z:
	af = 1
	m.StepsLeft = b - 1
	aZ = Fn6978(m, c, 37, af, B)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == af {
		f = c
		g = k
		h = B
		i = 2
		goto a
	}
	l = aZ
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	r = a2
	goto C
D:
	ag = a3
	goto E
F:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 3) != 0 {
		goto ai
	}
	O = r
aj:
	a7 = m.G1
	if a7 == 0 {
		goto ak
	}
al:
	C = O
	goto G
ai:
	ah = 3
	m.StepsLeft = b - 1
	a5 = Fn6292(m, 16824192, ah)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		f = r
		g = k
		h = l
		i = ah
		goto a
	}
	O = a5
	goto aj
ak:
	*(*int32)(unsafe.Add(a, _consts[8])) = O
	goto al
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2881
	goto I
J:
	ai = 1
	m.StepsLeft = b - 1
	ba = Fn6978(m, l, C, ai, d)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == ai {
		f = C
		g = k
		h = l
		i = 4
		goto a
	}
	P = ba
	goto K
L:
	D = k
	E = P
	goto c
M:
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	t = be
	goto N
O:
	aj = bf
	goto P
Q:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(e == 5) != 0 {
		goto am
	}
	R = t
an:
	bj = m.G1
	if bj == 0 {
		goto ao
	}
ap:
	S = R
	goto R
am:
	m.StepsLeft = b - 1
	bh = Fn6292(m, 16841346, 4)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		f = n
		g = t
		h = s
		i = 5
		goto a
	}
	R = bh
	goto an
ao:
	*(*int32)(unsafe.Add(a, _consts[6])) = R
	goto ap
S:
	ak = 0
	m.StepsLeft = b - 1
	bl = Fn6978(m, n, S, ak, ak)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		f = n
		g = S
		h = s
		i = 6
		goto a
	}
	al = bl
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(x))) = E
	m.G0 = d + 48
	m.StepsLeft = b
	return D
}
func Fn378(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ar, as, at, au, av, o, aw, ax, ay, az, aA, c, x, T, U int32
	var V, aB, aC, aD, aE, aF, aG, aH, e, aI, aJ, W, X, I, j, d int32
	var aK, y, aL, Y, aM, Z, aa, ab, ac, J, p, aN, K, q, aO, ad int32
	var aP, ae, aQ, aR, L, aS, z, aT, A, aU, N, aV, aW, k, aX, B int32
	var aY, af, aZ, a0, l, a1, a2, r, a3, ag, a4, ah, a5, a6, O, a7 int32
	var C, a8, a9, ai, ba, bb, P, bc, n, Q, s, bd, be, t, bf, aj int32
	var bg, bh, bi, R, bj, S, bk, ak, bl, bm, al, D, E, bn, f, g int32
	var h, i, bo, bp, bq, br, bs, bt, u, bu, bv, bw int32
	var v, F, G, am, H, an, ao, ap float64
	var aq int64
	w = 0
	ar = m.G1
	if ar == 2 {
		goto f
	}
	c = l0
	x = l1
	T = w
	U = w
	V = w
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	e = w
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	I = T
	j = U
	d = V
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	y = I
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	K = y
	q = j
o:
	aO = m.G1
	if q != 0 {
		goto p
	}
	ad = 1
q:
	if ad != 0 {
		goto r
	}
	z = q
s:
	aT = m.G1
	if aT == 0 {
		goto t
	}
	A = K
u:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	k = A
w:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	B = z
y:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	l = B
A:
	a1 = m.G1
	if a1 == 0 {
		goto B
	}
	r = c
C:
	a3 = m.G1
	if r != 0 {
		goto D
	}
	ag = 1
E:
	if ag != 0 {
		goto F
	}
	C = r
G:
	a8 = m.G1
	if a8 == 0 {
		goto H
	}
I:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
	P = l
K:
	bc = m.G1
	if bc == 0 {
		goto L
	}
	n = C
	Q = k
	s = P
d:
	bd = m.G1
	if bd == 0 {
		goto M
	}
	t = Q
N:
	bf = m.G1
	if t != 0 {
		goto O
	}
	aj = 1
P:
	if aj != 0 {
		goto Q
	}
	S = t
R:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	al = n
T:
	D = al
	E = s
c:
	bn = m.G1
	if bn == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = aw
	x = aA
	T = ax
	U = ay
	V = az
	goto g
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = i
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
	m.StepsLeft = b
	return 0
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	e = aH
	goto i
j:
	aJ = m.G0
	W = aJ - 48
	m.G0 = W
	X = 1
	I = c & X
	j = X
	d = W
	goto k
l:
	if I != 0 {
		D = c
		E = j
		goto c
	}
	y = base.B2i32(c == 0)
	goto m
n:
	if y != 0 {
		p = y
		goto b
	}
	Y = c & 2
	if Y != 0 {
		p = Y
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aM&31 - 4
	switch Z {
	case 0:
		goto V
	default:
		p = Z
	case 6:
		D = c
		E = j
		goto c
	case 11:
		goto W
	}
b:
	aN = *(*int32)(unsafe.Add(a, _consts[9]))
	K = p
	q = aN
	goto o
V:
	v = *(*float64)(unsafe.Add(a, uint32(c+12)))
	aq = base.I64_reinterpret_f64(v)
	ac = base.I32_wrap_i64(int64(uint64(aq)>>52)) & 2047
	if uint32(ac) <= 1074 {
		goto X
	}
	ao = v
Y:
	ap = ao
Z:
	J = base.F64_eq(v, ap)
	if J != 0 {
		n = c
		Q = J
		s = j
		goto d
	}
	p = J
	goto b
W:
	aa = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ab = base.B2i32(aa != 3)
	if aa != 3 {
		p = ab
		goto b
	}
	n = c
	Q = ab
	s = j
	goto d
X:
	if uint32(ac) <= 1021 {
		goto aa
	}
	F = base.F64_abs(v)
	G = base.F64_sub(base.F64_add(base.F64_add(F, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), F)
	if base.F64_gt(G, float64(0.5)) != 0 {
		goto ab
	}
	am = base.F64_add(F, G)
	if base.F64_le(G, float64(-0.5)) == 0 {
		H = am
		goto e
	}
	H = base.F64_add(am, float64(1))
e:
	if aq < 0 {
		goto ac
	}
	an = H
ad:
	ao = an
	goto Y
aa:
	ap = base.F64_mul(v, float64(0))
	goto Z
ab:
	H = base.F64_add(base.F64_add(F, G), float64(-1))
	goto e
ac:
	an = base.F64_neg(H)
	goto ad
p:
	ad = aO
	goto q
r:
	aP = m.G1
	ae = 0
	if base.B2i32(aP == ae)|base.B2i32(e == ae) != 0 {
		goto ae
	}
	L = q
af:
	aS = m.G1
	if aS == 0 {
		goto ag
	}
ah:
	z = L
	goto s
ae:
	m.StepsLeft = b - 1
	aQ = Fn6292(m, 16783044, 3)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		f = c
		g = K
		h = q
		i = 0
		goto a
	}
	L = aQ
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[9])) = L
	goto ah
t:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 3
	A = d + 32
	goto u
v:
	N = 1
	m.StepsLeft = b - 1
	aV = Fn6978(m, c, z, N, A)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == N {
		f = c
		g = A
		h = z
		i = N
		goto a
	}
	k = aV
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 3
	B = d + 16
	goto y
z:
	af = 1
	m.StepsLeft = b - 1
	aZ = Fn6978(m, c, 37, af, B)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == af {
		f = c
		g = k
		h = B
		i = 2
		goto a
	}
	l = aZ
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	a2 = *(*int32)(unsafe.Add(a, _consts[10]))
	r = a2
	goto C
D:
	ag = a3
	goto E
F:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 3) != 0 {
		goto ai
	}
	O = r
aj:
	a7 = m.G1
	if a7 == 0 {
		goto ak
	}
al:
	C = O
	goto G
ai:
	ah = 3
	m.StepsLeft = b - 1
	a5 = Fn6292(m, 16824192, ah)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		f = r
		g = k
		h = l
		i = ah
		goto a
	}
	O = a5
	goto aj
ak:
	*(*int32)(unsafe.Add(a, _consts[10])) = O
	goto al
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = 49
	goto I
J:
	ai = 1
	m.StepsLeft = b - 1
	ba = Fn6978(m, l, C, ai, d)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == ai {
		f = C
		g = k
		h = l
		i = 4
		goto a
	}
	P = ba
	goto K
L:
	D = k
	E = P
	goto c
M:
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	t = be
	goto N
O:
	aj = bf
	goto P
Q:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(e == 5) != 0 {
		goto am
	}
	R = t
an:
	bj = m.G1
	if bj == 0 {
		goto ao
	}
ap:
	S = R
	goto R
am:
	m.StepsLeft = b - 1
	bh = Fn6292(m, 16841346, 4)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		f = n
		g = t
		h = s
		i = 5
		goto a
	}
	R = bh
	goto an
ao:
	*(*int32)(unsafe.Add(a, _consts[6])) = R
	goto ap
S:
	ak = 0
	m.StepsLeft = b - 1
	bl = Fn6978(m, n, S, ak, ak)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		f = n
		g = S
		h = s
		i = 6
		goto a
	}
	al = bl
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(x))) = E
	m.G0 = d + 48
	m.StepsLeft = b
	return D
}
func Fn524(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, cU, cV, cW, cX, cY, W, cZ, c0, c1, c2, l, bx, X, by, c3 int32
	var c4, c5, c6, c7, c8, c9, j, da, db, bz, Y, D, dc, dd, de, n int32
	var df, bA, aL, dg, dh, di, dj, dk, E, dl, dm, dn, do, dp, aM, Z int32
	var aN, bB, bC, dq, dr, ds, dt, du, dv, dw, bD, dx, dy, aO, aP, aa int32
	var dz, bE, dA, dB, bF, dC, dD, bG, dE, dF, dG, dH, dI, dJ, F, dK int32
	var dL, dM, bH, dN, c, dO, bI, ab, dP, dQ, bJ, bK, dR, bL, G, dS int32
	var aQ, dT, dU, bM, ac, dV, aR, bN, dW, dX, aS, bO, dY, dZ, aT, bP int32
	var d0, d1, bQ, ad, d2, aU, aV, bR, bS, aW, aX, d3, bT, d4, d5, d6 int32
	var d7, d8, d9, ea, f, eb, ec, ed, ee, ef, eg, eh, bU, ei, bV, ej int32
	var ek, el, bW, em, en, bX, bY, eo, ep, eq, er, es, et, bZ, eu, ev int32
	var ew, ex, ey, b0, b1, ez, H, eA, b2, b3, aY, d, eB, b4, eC, eD int32
	var k, eE, b5, b6, b7, b8, aZ, o, a0, p, a1, eF, eG, a2, b9, ca int32
	var cb, ae, af, eH, eI, eJ, cc, cd, ce, cf, a3, q, a4, r, a5, eK int32
	var eL, a6, cg, ch, ci, ag, ah, eM, eN, eO, cj, ck, a7, s, a8, t int32
	var a9, eP, eQ, ba, cl, cm, cn, ai, aj, co, eR, cp, eS, cq, cr, cs int32
	var ak, I, u, eT, eU, al, eV, eW, eX, bb, bc, J, eY, eZ, ct, bd int32
	var cu, e0, e1, e2, am, an, e3, cv, e4, e5, e6, e7, e8, be, e9, fa int32
	var fb, ao, ap, cw, fc, fd, fe, ff, fg, fh, fi, cx, fj, fk, cy, K int32
	var fl, cz, fm, fn, bf, fo, fp, fq, fr, cA, fs, ft, cB, bg, fu, fv int32
	var fw, fx, fy, fz, bh, fA, fB, fC, cC, fD, aq, fE, ar, fF, fG, cD int32
	var bi, cE, fH, fI, fJ, as, at, fK, bj, fL, fM, fN, fO, fP, L, fQ int32
	var fR, fS, fT, fU, e, N, g, cF, v, fV, fW, fX, fY, fZ, f0, f1 int32
	var O, f2, P, f3, f4, bk, bl, f5, cG, f6, f7, w, f8, cH, f9, h int32
	var Q, ga, gb, gc, cI, gd, ge, cJ, gf, bm, gg, gh, au, gi, gj, gk int32
	var cK, cL, gl, R, av, aw, gm, gn, gp, ax, ay, az, aA, gq, gr, gs int32
	var gt, gu, gv, S, gw, gx, gy, aB, gz, cM, gA, aC, cN, gB, bn, gC int32
	var gD, gE, gF, gG, bo, gH, gI, gJ, aD, cO, cP, gK, gL, gM, gN, gO int32
	var gP, gQ, aE, gR, gS, bp, i, aF, gT, cQ, gU, gV, x, gW, gX, aG int32
	var gY, gZ, aH, aI, g0, cR, g1, g2, T, y, g3, g4, aJ, g5, g6, g7 int32
	var bq, br, g8, bs, bt, bu, bv, g9, ha, hb, hc, hd, he, bw, hf, hg int32
	var hh, cS, hi, cT, U, hj, z, A, B, C, hk, hl, hm, hn, ho, hp int32
	var aK, hq, hr, hs int32
	_ = gb
	V = 0
	cU = m.G1
	if cU == 2 {
		goto y
	}
	l = l0
	bx = V
	X = V
	by = V
z:
	c3 = m.G1
	if c3 == 2 {
		goto A
	}
	j = V
B:
	da = m.G1
	if da == 0 {
		goto C
	}
	Y = bx
	D = by
D:
	dc = m.G1
	if dc == 0 {
		goto E
	}
	n = Y
F:
	df = m.G1
	bA = 0
	if base.B2i32(df == bA)|base.B2i32(j == bA) != 0 {
		goto G
	}
	c = X
H:
	dO = m.G1
	if dO == 0 {
		goto I
	}
	ab = l
J:
	dP = m.G1
	if dP == 0 {
		goto K
	}
	aX = ab
L:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(j == 1) != 0 {
		goto M
	}
	H = n
N:
	eA = m.G1
	if eA == 0 {
		goto O
	}
	b3 = aX
P:
	aY = b3
	d = H
m:
	eB = m.G1
	if eB == 0 {
		goto Q
	}
	cq = aY
	cr = d
	cs = c
R:
	ak = cq
	I = cr
	u = cs
e:
	eT = m.G1
	if eT == 0 {
		goto S
	}
	al = ak
T:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(j == 2) != 0 {
		goto U
	}
V:
	eX = m.G1
	if eX == 0 {
		goto W
	}
	bb = al
	bc = I
	J = u
n:
	eY = m.G1
	if eY == 0 {
		goto X
	}
	am = bb
	an = bc
Y:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(j == 3) != 0 {
		goto Z
	}
	aq = am
aa:
	fE = m.G1
	if fE != 0 {
		goto ab
	}
	ar = base.B2i32(aq != 2)
ac:
	fF = m.G1
	if fF == 0 {
		goto ad
	}
	as = aq
	at = ar
ae:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(j == 4) != 0 {
		goto af
	}
	cM = as
ag:
	gA = m.G1
	if gA == 0 {
		goto ah
	}
	aC = cM
	cN = at
ai:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(j == 5) != 0 {
		goto aj
	}
	cT = aC
ak:
	U = cT
b:
	hj = m.G1
	if hj == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 16
	cY = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(W)))
	c0 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	l = cZ
	bx = c0
	X = c2
	by = c1
	goto z
a:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = C
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = z
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = D
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 16
	m.StepsLeft = b
	return 0
A:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	j = c9
	goto B
C:
	db = m.G0
	bz = db - 16
	m.G0 = bz
	Y = base.B2i32(l == 2)
	D = bz
	goto D
E:
	if Y != 0 {
		bb = l
		bc = Y
		J = X
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	de = Fn6298(m, dd)
	a = m.M
	b = m.StepsLeft
	n = de
	goto F
G:
	aL = 0
	dg = m.G1
	if dg == 2 {
		goto am
	}
	aM = l
	Z = n
	aN = 10
	bB = aL
	bC = aL
an:
	dq = m.G1
	if dq == 2 {
		goto ao
	}
	bD = aL
ap:
	dx = m.G1
	if dx == 0 {
		goto aq
	}
	aP = bB
	aa = bC
ar:
	dz = m.G1
	bE = 0
	if base.B2i32(dz == bE)|base.B2i32(bD == bE) != 0 {
		goto as
	}
	bF = Z
at:
	dC = m.G1
	if dC == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dN = m.G1
	if dN == 1 {
		z = l
		A = n
		B = X
		C = 0
		goto a
	}
	c = bH
	goto H
am:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 20
	dk = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(E)))
	dm = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(E)+8))
	do = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(E)+16))
	aM = dl
	Z = dm
	aN = dn
	bB = dp
	bC = do
	goto an
av:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aP
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 20
	bH = 0
	goto o
ao:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bD = dw
	goto ap
aq:
	dy = m.G0
	aO = dy - 16
	m.G0 = aO
	aP = aO + 12
	aa = aO
	goto ar
as:
	m.StepsLeft = b - 1
	dA = Fn3111(m, aM, Z, aP)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto av
	}
	bF = dA
	goto at
au:
	dD = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	m.G0 = aa + 16
	if bF != 0 {
		goto aw
	}
	bG = aN
ax:
	bH = bG
	goto o
aw:
	bG = dD
	goto ax
I:
	bI = c - 2
	switch bI {
	case 0, 8:
		bb = bI
		bc = n
		J = c
		goto n
	default:
	}
	ab = base.B2i32(c&255 == 14)
	goto J
K:
	if ab == 0 {
		goto ay
	}
	bL = ab
az:
	G = 0
	dS = m.G0
	aQ = dS - 16
	if c == G {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if dT&31 != 20 {
		goto f
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aV = dU
p:
	aY = bL
	d = aV
	goto m
g:
	aX = aW
	goto L
aA:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	bS = base.B2i32(bR&31 != 5)
	if bR&31 != 5 {
		aW = bS
		goto g
	}
	aY = bS
	d = c
	goto m
ay:
	dQ = base.B2i32(c == 0)
	if c == 0 {
		aW = dQ
		goto g
	}
	bJ = c & 3
	if bJ != 0 {
		aW = bJ
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	dR = base.B2i32(bK&31 != 20)
	if bK&31 != 20 {
		goto aA
	}
	bL = dR
	goto az
f:
	if 44799 < uint32(c) {
		goto aB
	}
	bM = 8
aC:
	ac = int32(uint32(c) >> (uint(bM) % 32))
	if ac == 0 {
		aU = G
		goto q
	}
	dV = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(dV) <= uint32(ac) {
		aU = G
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aR
	bN = aR + 20
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aR+16))))
	if dW&1 == 0 {
		goto aD
	}
	aS = bN
aE:
	bO = int32(uint32(ac) >> 9)
	dY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(dY) <= uint32(bO) {
		ad = G
		goto r
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(dZ+bO<<2)))
	if aT == 0 {
		ad = G
		goto r
	}
	bP = aT + 20
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(aT+16))))
	if d0&1 != 0 {
		goto aF
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = d1
aG:
	ad = bQ + ac&511<<3 + 8
r:
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aQ + 12
	if ad == 0 {
		goto aH
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	aU = d2
q:
	aV = aU
	goto p
aB:
	bM = 12
	goto aC
aD:
	dX = *(*int32)(unsafe.Add(a, uint32(bN)))
	aS = dX
	goto aE
aF:
	bQ = bP
	goto aG
aH:
	aV = 0
	goto p
M:
	bT = 0
	d4 = m.G1
	if d4 == 2 {
		goto aI
	}
	f = c
aJ:
	eb = m.G1
	if eb == 2 {
		goto aK
	}
	bU = bT
aL:
	ei = m.G1
	if ei != 0 {
		goto aM
	}
	bV = base.B2i32(f == 0)
aN:
	ej = m.G1
	if ej == 0 {
		goto aO
	}
aP:
	el = m.G1
	bW = 0
	if base.B2i32(el == bW)|base.B2i32(bU == bW) != 0 {
		goto aQ
	}
	bX = f
aR:
	bY = bX
aS:
	eo = m.G1
	if eo == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b1 = 1
	ez = m.G1
	if ez == b1 {
		z = aX
		A = n
		B = c
		C = b1
		goto a
	}
	H = b0
	goto N
aI:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	f = ea
	goto aJ
aU:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bZ = 4
	*(*int32)(unsafe.Add(a, uint32(er))) = et + bZ
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = f
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + bZ
	b0 = 0
	goto s
aK:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bU = eh
	goto aL
aM:
	bV = bT
	goto aN
aO:
	if bV != 0 {
		goto t
	}
	if f&3 != 0 {
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	if ek&31 == 5 {
		bY = f
		goto aS
	}
t:
	goto aP
aQ:
	m.StepsLeft = b - 1
	em = Fn4449(m, f, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto aU
	}
	bX = em
	goto aR
aT:
	b0 = bY
	goto s
O:
	b2 = base.B2i32(H == 2)
	if H == 2 {
		ak = b2
		I = H
		u = c
		goto e
	}
	b3 = b2
	goto P
Q:
	b4 = d + 16
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eC&32 != 0 {
		goto aV
	}
	k = b4
aW:
	eE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b5 = eE - 2
	switch b5 {
	case 0:
		goto aX
	default:
		ak = b5
		I = d
		u = d
		goto e
	case 2:
		goto aY
	}
aV:
	eD = *(*int32)(unsafe.Add(a, uint32(b4)))
	k = eD
	goto aW
aY:
	cd = 4
	ce = 16832582
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cf != 0 {
		goto aZ
	}
	ci = ce
a0:
	ag = ci
	ah = 0
h:
	m.StepsLeft = b - 1
	eM = Fn8194(m, ah)
	a = m.M
	b = m.StepsLeft
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	m.StepsLeft = b - 1
	eO = Fn8194(m, eN)
	a = m.M
	b = m.StepsLeft
	if eM-eO == 0 {
		goto a1
	}
	cj = 16825722
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ck != 0 {
		goto a2
	}
	cn = cj
a3:
	ai = cn
	aj = 0
i:
	m.StepsLeft = b - 1
	co = Fn8194(m, aj)
	a = m.M
	b = m.StepsLeft
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	m.StepsLeft = b - 1
	cp = Fn8194(m, eR)
	a = m.M
	b = m.StepsLeft
	eS = base.B2i32(co-cp == 0)
	if co-cp == 0 {
		U = cd
		goto b
	}
	cq = cd
	cr = eS
	cs = d
	goto R
aX:
	b6 = 16822078
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if b7 != 0 {
		goto a4
	}
	cb = b6
a5:
	ae = cb
	af = 0
j:
	m.StepsLeft = b - 1
	eH = Fn8194(m, af)
	a = m.M
	b = m.StepsLeft
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	m.StepsLeft = b - 1
	eJ = Fn8194(m, eI)
	a = m.M
	b = m.StepsLeft
	cc = eH - eJ
	if cc != 0 {
		ak = cc
		I = d
		u = d
		goto e
	}
	U = 3
	goto b
a4:
	b8 = 1
	aZ = k + b8
	o = b6
	a0 = b8
	p = b7
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a1 == 0 {
		ae = o
		af = p
		goto j
	}
	if a0 == 0 {
		ae = o
		af = p
		goto j
	}
	if p != a1 {
		goto a7
	}
a8:
	a2 = 1
	b9 = o + a2
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if ca != 0 {
		aZ = aZ + a2
		o = b9
		a0 = a0 - a2
		p = ca
		goto a6
	}
	cb = b9
	goto a5
a7:
	m.StepsLeft = b - 1
	eF = Fn8194(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eG = Fn8194(m, a1)
	a = m.M
	b = m.StepsLeft
	if eF != eG {
		ae = o
		af = p
		goto j
	}
	goto a8
aZ:
	a3 = k + 1
	q = ce
	a4 = 3
	r = cf
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a5 == 0 {
		ag = q
		ah = r
		goto h
	}
	if a4 == 0 {
		ag = q
		ah = r
		goto h
	}
	if r != a5 {
		goto ba
	}
bb:
	a6 = 1
	cg = q + a6
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if ch != 0 {
		a3 = a3 + a6
		q = cg
		a4 = a4 - a6
		r = ch
		goto a9
	}
	ci = cg
	goto a0
ba:
	m.StepsLeft = b - 1
	eK = Fn8194(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eL = Fn8194(m, a5)
	a = m.M
	b = m.StepsLeft
	if eK != eL {
		ag = q
		ah = r
		goto h
	}
	goto bb
a1:
	U = 7
	goto b
a2:
	a7 = k + 1
	s = cj
	a8 = 3
	t = ck
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a9 == 0 {
		ai = s
		aj = t
		goto i
	}
	if a8 == 0 {
		ai = s
		aj = t
		goto i
	}
	if t != a9 {
		goto bd
	}
be:
	ba = 1
	cl = s + ba
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if cm != 0 {
		a7 = a7 + ba
		s = cl
		a8 = a8 - ba
		t = cm
		goto bc
	}
	cn = cl
	goto a3
bd:
	m.StepsLeft = b - 1
	eP = Fn8194(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eQ = Fn8194(m, a9)
	a = m.M
	b = m.StepsLeft
	if eP != eQ {
		ai = s
		aj = t
		goto i
	}
	goto be
S:
	*(*int32)(unsafe.Add(a, uint32(D))) = u
	eU = *(*int32)(unsafe.Add(a, _consts[1]))
	al = eU
	goto T
U:
	m.StepsLeft = b - 1
	Fn2345(m, al, 16942364, D)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		z = al
		A = I
		B = u
		C = 2
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	eZ = m.G0
	ct = 16
	bd = eZ - ct
	m.G0 = bd
	cu = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = cu
	e0 = *(*int32)(unsafe.Add(a, uint32(cu+28)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0+8)))
	m.G0 = bd + ct
	e2 = *(*int32)(unsafe.Add(a, _consts[14]))
	am = e2
	an = e1
	goto Y
Z:
	cv = 0
	e4 = m.G1
	if e4 == 2 {
		goto bf
	}
	ao = an
	ap = am
	cw = cv
bg:
	fc = m.G1
	if fc == 2 {
		goto bh
	}
	cx = cv
bi:
	fj = m.G1
	if fj == 0 {
		goto bj
	}
	K = cw
bk:
	fl = m.G1
	cz = 0
	if base.B2i32(fl == cz)|base.B2i32(cx == cz) != 0 {
		goto bl
	}
	bf = ao
bm:
	fo = m.G1
	if fo == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fD = m.G1
	if fD == 1 {
		z = am
		A = an
		B = J
		C = 3
		goto a
	}
	aq = cC
	goto aa
bf:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 12
	e8 = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(be)))
	fa = *(*int32)(unsafe.Add(a, uint32(be)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ao = e9
	ap = fa
	cw = fb
	goto bg
bo:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ao
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = K
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 12
	cC = 0
	goto u
bh:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	cx = fi
	goto bi
bj:
	fk = m.G0
	cy = fk - 16
	m.G0 = cy
	K = cy
	goto bk
bl:
	m.StepsLeft = b - 1
	fm = Fn2373(m, ao, 18012304)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		goto bo
	}
	bf = fm
	goto bm
bn:
	if ap == 3249 {
		goto bp
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bf+24)))
	cA = *(*int32)(unsafe.Add(a, uint32(fr+48)))
	if cA == 0 {
		bg = 2
		goto v
	}
	m.StepsLeft = b - 1
	fs = Fn6327(m, cA, ap, K+12)
	a = m.M
	b = m.StepsLeft
	ft = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if fs != 0 {
		goto bq
	}
	cB = 2
br:
	bg = cB
v:
	m.G0 = K + 16
	cC = bg
	goto u
bp:
	fp = *(*int32)(unsafe.Add(a, uint32(bf+24)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp+52)))
	bg = fq
	goto v
bq:
	cB = ft
	goto br
ab:
	ar = an
	goto ac
ad:
	if ar != 0 {
		aC = aq
		cN = ar
		goto ai
	}
	fG = m.G0
	cD = 16
	bi = fG - cD
	m.G0 = bi
	cE = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = cE
	fH = *(*int32)(unsafe.Add(a, uint32(cE+28)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH+8)))
	m.G0 = bi + cD
	fJ = *(*int32)(unsafe.Add(a, _consts[14]))
	as = fJ
	at = fI
	goto ae
af:
	bj = 0
	fL = m.G1
	if fL == 2 {
		goto bs
	}
	e = at
	N = as
	g = 7
	cF = bj
	v = bj
bt:
	fV = m.G1
	if fV == 2 {
		goto bu
	}
	O = bj
bv:
	f2 = m.G1
	if f2 != 0 {
		goto bw
	}
	P = base.B2i32(e == 0)
bx:
	f3 = m.G1
	if f3 == 0 {
		goto by
	}
	bl = P
bz:
	f5 = m.G1
	cG = 0
	if base.B2i32(f5 == cG)|base.B2i32(O == cG) != 0 {
		goto bA
	}
	w = bl
bB:
	f8 = m.G1
	if f8 == 0 {
		goto bC
	}
	h = e
	Q = v
bD:
	ga = m.G1
	if ga|Q == 0 {
		goto bE
	}
	gc = m.G1
	if h != 0 {
		goto bF
	}
	cI = 1
bG:
	if cI != 0 {
		goto bH
	}
	au = h
bI:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(O == 2) != 0 {
		goto bJ
	}
	cK = au
bK:
	cL = cK
bL:
	gl = m.G1
	if gl == 0 {
		goto bM
	}
	R = cL
	av = w
	aw = Q
k:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(O == 3) != 0 {
		goto bN
	}
bO:
	gp = m.G1
	if gp == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	gz = m.G1
	if gz == 1 {
		z = as
		A = at
		B = J
		C = 4
		goto a
	}
	cM = aB
	goto ag
bs:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 20
	fP = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(L)))
	fR = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(L)+16))
	fU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	e = fQ
	N = fU
	g = fR
	cF = fS
	v = fT
	goto bt
d:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = aA
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(S))) = ax
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = az
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 20
	aB = 0
	goto c
bu:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	O = f1
	goto bv
bw:
	P = cF
	goto bx
by:
	if P != 0 {
		R = e
		av = P
		aw = v
		goto k
	}
	if e&3 != 0 {
		R = e
		av = P
		aw = v
		goto k
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bk = f4 & 8
	if bk != 0 {
		R = e
		av = bk
		aw = v
		goto k
	}
	bl = bk
	goto bz
bA:
	m.StepsLeft = b - 1
	f6 = Fn2373(m, e, 18012304)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		ax = e
		ay = bl
		az = v
		aA = 0
		goto d
	}
	w = f6
	goto bB
bC:
	cH = *(*int32)(unsafe.Add(a, uint32(w+24)))
	if N != 3249 {
		f9 = *(*int32)(unsafe.Add(a, uint32(cH+48)))
		h = f9
		Q = base.B2i32(g != 2)
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cH+52))) = g
	aB = g
	goto c
bE:
	if h == 0 {
		cL = h
		goto bL
	}
	m.StepsLeft = b - 1
	gb = Fn6330(m, h, N)
	a = m.M
	b = m.StepsLeft
	aB = g
	goto c
bF:
	cI = gc
	goto bG
bH:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(O == 1) != 0 {
		goto bQ
	}
	bm = h
bR:
	gg = m.G1
	if gg == 0 {
		goto bS
	}
bT:
	au = bm
	goto bI
bQ:
	m.StepsLeft = b - 1
	ge = Fn6322(m, 0)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	gf = m.G1
	if gf == cJ {
		ax = h
		ay = w
		az = Q
		aA = cJ
		goto d
	}
	bm = ge
	goto bR
bS:
	gh = *(*int32)(unsafe.Add(a, uint32(w+24)))
	*(*int32)(unsafe.Add(a, uint32(gh+48))) = bm
	goto bT
bJ:
	m.StepsLeft = b - 1
	gj = Fn6328(m, au, N, g)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		ax = au
		ay = w
		az = Q
		aA = 2
		goto d
	}
	cK = gj
	goto bK
bM:
	aB = g
	goto c
bN:
	m.StepsLeft = b - 1
	Fn2454(m, R)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		ax = R
		ay = av
		az = aw
		aA = 3
		goto d
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	U = 3
	goto b
aj:
	bn = 0
	gC = m.G1
	if gC == 2 {
		goto bU
	}
	aD = aC
	cO = bn
	cP = bn
bV:
	gK = m.G1
	if gK == 2 {
		goto bW
	}
	aE = bn
bX:
	gR = m.G1
	if gR == 0 {
		goto bY
	}
	i = cO
	aF = cP
bZ:
	gT = m.G1
	cQ = 0
	if base.B2i32(gT == cQ)|base.B2i32(aE == cQ) != 0 {
		goto b0
	}
	x = aD
b1:
	gW = m.G1
	if gW == 0 {
		goto b2
	}
	aG = aF
b3:
	gY = m.G1
	if gY == 0 {
		goto b4
	}
	aH = x
	aI = i
b5:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(aE == 1) != 0 {
		goto b6
	}
b7:
	g2 = m.G1
	if g2 == 0 {
		goto b8
	}
	T = aH
	y = aI
b9:
	g3 = m.G1
	if g3 == 0 {
		goto ca
	}
	aJ = T
cb:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(aE == 2) != 0 {
		goto cc
	}
cd:
	g7 = m.G1
	if g7 == 0 {
		goto ce
	}
	bq = aJ
	br = y
w:
	g8 = m.G1
	if g8 == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hi = m.G1
	if hi == 1 {
		z = aC
		A = cN
		B = J
		C = 5
		goto a
	}
	cT = cS
	goto ak
bU:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 12
	gG = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(bo)))
	gI = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	aD = gH
	cO = gJ
	cP = gI
	goto bV
l:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = bv
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bs
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bu
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	cS = 0
	goto x
bW:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	aE = gQ
	goto bX
bY:
	gS = m.G0
	bp = gS - 32
	m.G0 = bp
	i = bp
	aF = bp + 28
	goto bZ
b0:
	m.StepsLeft = b - 1
	gU = Fn4279(m, aD, aF)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		bs = aD
		bt = i
		bu = aF
		bv = 0
		goto l
	}
	x = gU
	goto b1
b2:
	gX = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aG = base.B2i32(gX == 0)
	goto b3
b4:
	if aG != 0 {
		T = x
		y = i
		goto b9
	}
	if 4294934527 < uint32(x) {
		bq = x
		br = i
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	gZ = *(*int32)(unsafe.Add(a, _consts[15]))
	aH = gZ
	aI = i + 16
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn2345(m, aH, 16943302, aI)
	a = m.M
	b = m.StepsLeft
	cR = 1
	g1 = m.G1
	if g1 == cR {
		bs = aH
		bt = aI
		bu = aG
		bv = cR
		goto l
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	if uint32(T) < 65536 {
		bq = T
		br = y
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = T
	g4 = *(*int32)(unsafe.Add(a, _consts[15]))
	aJ = g4
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn2345(m, aJ, 16943355, y)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		bs = aJ
		bt = y
		bu = aG
		bv = 2
		goto l
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	m.G0 = br + 32
	cS = bq & 65535
	goto x
al:
	m.G0 = D + 16
	m.StepsLeft = b
	return U
}
func Fn567(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aL, aM, aN, aO, aP, h, aQ, aR, aS, aT, aU, aV, i, W, X int32
	var H, n, e, aW, aX, aY, aZ, a0, a1, a2, j, a3, a4, Y, a5, x int32
	var c, a6, Z, I, a7, a8, o, a9, ba, k, bb, aa, bc, ab, bd, ac int32
	var be, y, bf, J, bg, bh, bi, bj, bk, ad, bl, bm, z, ae, bn, bo int32
	var bp, bq, br, bs, bt, af, bu, ag, f, ah, bv, bw, bx, ai, by, bz int32
	var K, bA, aj, bB, bC, bD, bE, bF, bG, bH, ak, bI, bJ, bK, al, bL int32
	var am, bM, L, an, bN, bO, ao, ap, d, A, p, bP, B, bQ, C, bR int32
	var bS, bT, bU, bV, D, bW, bX, bY, bZ, E, N, aq, ar, b0, b1, b2 int32
	var b3, b4, b5, b6, as, b7, b8, b9, O, P, ca, at, cb, cc, au, cd int32
	var ce, cf, cg, ch, ci, cj, F, ck, cl, cm, av, cn, q, co, aw, cp int32
	var cq, Q, ax, ay, R, S, G, az, aA, aB, aC, cr, T, cs, aD, ct int32
	var aE, cu, aF, aG, U, aH, aI, cv, cw, aJ, aK, cx, cy, V, cz, cA int32
	var cB, r, s, t, u, v, w, cC, cD, cE, cF, cG, cH, l, cI, cJ int32
	var cK int32
	g = 0
	aL = m.G1
	if aL == 2 {
		goto f
	}
	i = l0
	W = g
	X = g
	H = g
	n = g
	e = g
g:
	aW = m.G1
	if aW == 2 {
		goto h
	}
	j = g
i:
	a3 = m.G1
	if a3 == 0 {
		goto j
	}
	x = W
	c = X
k:
	a6 = m.G1
	Z = 0
	if base.B2i32(a6 == Z)|base.B2i32(j == Z) != 0 {
		goto l
	}
	o = x
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	k = H
o:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	ac = i
q:
	be = m.G1
	if be == 0 {
		goto r
	}
	y = ac
s:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
	am = y
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	d = am
	A = o
	p = n
w:
	bP = m.G1
	if bP == 0 {
		goto x
	}
	B = A
y:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
	q = e
A:
	co = m.G1
	if co == 0 {
		goto B
	}
	aJ = B
	aK = q
C:
	cx = m.G1
	if cx == 0 {
		goto D
	}
	V = d
E:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(j == 4) != 0 {
		goto F
	}
G:
	cB = m.G1
	if cB == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 24
	aP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = aQ
	W = aV
	X = aR
	H = aS
	n = aT
	e = aU
	goto g
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = w
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = v
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	m.StepsLeft = b
	return 0
h:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	j = a2
	goto i
j:
	a4 = m.G0
	Y = a4 - 16
	m.G0 = Y
	a5 = *(*int32)(unsafe.Add(a, _consts[16]))
	x = a5
	c = Y
	goto k
l:
	I = 0
	m.StepsLeft = b - 1
	a7 = Fn6978(m, i, x, I, I)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		r = i
		s = x
		t = H
		u = n
		v = e
		w = I
		goto a
	}
	o = a7
	goto m
n:
	ba = *(*int32)(unsafe.Add(a, _consts[17]))
	k = ba
	goto o
p:
	aa = 0
	m.StepsLeft = b - 1
	bc = Fn6978(m, i, k, aa, aa)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bd = m.G1
	if bd == ab {
		r = i
		s = o
		t = k
		u = n
		v = e
		w = ab
		goto a
	}
	ac = bc
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	y = c + 12
	goto s
t:
	J = 0
	bg = m.G1
	if bg == 2 {
		goto I
	}
	z = y
	ae = J
J:
	bn = m.G1
	if bn == 2 {
		goto K
	}
	af = J
L:
	bu = m.G1
	if bu == 0 {
		goto M
	}
	f = ae
	ah = J
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
P:
	bx = m.G1
	ai = 0
	if base.B2i32(bx == ai)|base.B2i32(af == ai) != 0 {
		goto Q
	}
	K = f
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
T:
	aj = K
U:
	bB = m.G1
	if bB == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bL = m.G1
	if bL == 1 {
		r = y
		s = o
		t = k
		u = n
		v = e
		w = 2
		goto a
	}
	am = al
	goto u
I:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 8
	bk = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(ad)))
	bm = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	z = bl
	ae = bm
	goto J
W:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = z
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = f
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	al = 0
	goto b
K:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	af = bt
	goto L
M:
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	f = ag
	ah = base.B2i32(ag == 0)
	goto N
O:
	if ah != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if bw&31 == 5 {
		aj = f
		goto U
	}
c:
	goto P
Q:
	m.StepsLeft = b - 1
	by = Fn4447(m, f, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto W
	}
	K = by
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(z))) = K
	goto T
V:
	al = aj
	goto b
v:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = L + 16
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if bN&32 != 0 {
		goto X
	}
	ao = an
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(L)+12))
	d = ap
	A = base.B2i32(1073741824 <= uint32(ap))
	p = ao
	goto w
X:
	bO = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bO
	goto Y
x:
	if A != 0 {
		aJ = A
		aK = e
		goto C
	}
	B = d << 1
	goto y
z:
	C = 0
	bR = m.G1
	if bR == 2 {
		goto Z
	}
	E = C
	N = B
	aq = C
	ar = C
aa:
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	as = C
ac:
	b7 = m.G1
	if b7 == 0 {
		goto ad
	}
	O = aq
	P = ar
ae:
	ca = m.G1
	at = 0
	if base.B2i32(ca == at)|base.B2i32(as == at) != 0 {
		goto af
	}
	au = E
ag:
	cd = m.G1
	if cd == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cn = m.G1
	if cn == 1 {
		r = d
		s = B
		t = k
		u = p
		v = e
		w = 3
		goto a
	}
	q = av
	goto A
Z:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 16
	bV = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	bX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bW
	N = bX
	aq = bZ
	ar = bY
	goto aa
ai:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = O
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	av = 0
	goto d
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	as = b6
	goto ac
ad:
	b8 = *(*int32)(unsafe.Add(a, _consts[18]))
	b9 = *(*int32)(unsafe.Add(a, _consts[3]))
	O = b9
	P = b8
	goto ae
af:
	m.StepsLeft = b - 1
	cb = Fn5881(m, O, E, N, P)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto ai
	}
	au = cb
	goto ag
ah:
	av = au
	goto d
B:
	aw = q + 16
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if cp&32 != 0 {
		goto aj
	}
	Q = aw
ak:
	if d == 0 {
		goto e
	}
	ax = 0
	if d != 1 {
		goto al
	}
	U = ax
am:
	aH = Q + U<<1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(U+p))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aI&15)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(aH)+1)) = uint8(cv)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aI)>>4))+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(cw)
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.G0 = c + 16
	m.StepsLeft = b
	return q
aj:
	cq = *(*int32)(unsafe.Add(a, uint32(aw)))
	Q = cq
	goto ak
al:
	ay = 1
	R = ax
	S = 0
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = Q + S
	az = 1
	aA = R + p
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aC = 15
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aB&aC)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(G+az))) = uint8(cr)
	T = 4
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(T)%32)))+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(cs)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aA+az))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aD&aC)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(G+3))) = uint8(ct)
	aE = 2
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(T)%32)))+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(G+aE))) = uint8(cu)
	aF = R + aE
	aG = S + T
	if d<<(uint(ay)%32)&2147483644 != aG {
		R = aF
		S = aG
		goto an
	}
	if d&ay == 0 {
		goto e
	}
	U = aF
	goto am
D:
	cy = *(*int32)(unsafe.Add(a, _consts[20]))
	V = cy
	goto E
F:
	m.StepsLeft = b - 1
	Fn2345(m, V, 16844040, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		r = V
		s = aJ
		t = k
		u = p
		v = aK
		w = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aL, aM, aN, aO, aP, l, aQ, aR, aS, aT, aU, x, f, g, af int32
	var ag, aV, aW, aX, aY, aZ, a0, a1, h, a2, a3, ah, c, y, a4, a5 int32
	var z, a6, ai, aj, a7, a8, n, a9, ba, i, bb, H, bc, bd, be, bf int32
	var bg, ak, bh, bi, A, al, bj, bk, bl, bm, bn, bo, bp, am, bq, an int32
	var j, ao, br, bs, bt, ap, bu, bv, aq, bw, bx, by, bz, bA, bB, bC int32
	var bD, ar, bE, bF, bG, as, bH, bI, bJ, bK, o, bL, B, C, bM, bN int32
	var bO, bP, bQ, bR, D, bS, bT, bU, bV, I, at, J, K, bW, bX, bY int32
	var bZ, b0, b1, b2, au, b3, b4, av, L, N, aw, b5, E, O, ax, P int32
	var ay, b6, Q, az, aA, R, b7, p, b8, aB, b9, S, ca, aC, q, cb int32
	var cc, cd, ce, cf, d, cg, ch, ci, cj, ck, cl, cm, cn, T, U, V int32
	var W, X, aD, aE, aF, co, cp, cq, cr, cs, ct, cu, aG, cv, cw, Y int32
	var Z, cx, cy, aH, aa, ab, ac, ad, cz, aI, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, e, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, F int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, G, ae, c2, aJ, c3, c4, aK, c5 int32
	var r, s, t, u, v, c6, c7, c8, c9, da, db, w, dc, dd, de int32
	_ = cA
	k = 0
	aL = m.G1
	if aL == 2 {
		goto h
	}
	x = l0
	f = l1
	g = l2
	af = k
	ag = k
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	h = k
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	c = af
	y = ag
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	z = x
o:
	a6 = m.G1
	ai = 0
	if base.B2i32(a6 == ai)|base.B2i32(h == ai) != 0 {
		goto p
	}
q:
	a8 = m.G1
	if a8 == 0 {
		goto r
	}
	n = z
s:
	a9 = m.G1
	if a9 == 0 {
		goto t
	}
	i = y
u:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
w:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	o = g
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
	B = n
	C = f
A:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	cY = m.G1
	if cY == 0 {
		goto D
	}
	G = B
	ae = C
E:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
	aK = G
G:
	c5 = m.G1
	if c5 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	x = aQ
	f = aU
	g = aR
	af = aS
	ag = aT
	goto i
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = v
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 20
	m.StepsLeft = b
	return 0
j:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	h = a1
	goto k
l:
	a3 = m.G0
	ah = a3 - 16
	m.G0 = ah
	c = ah
	y = base.B2i32(0 < x)
	goto m
n:
	if y != 0 {
		n = x
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	z = a5
	goto o
p:
	aj = 0
	m.StepsLeft = b - 1
	Fn2345(m, z, 16832489, aj)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		r = z
		s = f
		t = g
		u = y
		v = aj
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	i = c + 12
	goto u
v:
	H = 0
	bc = m.G1
	if bc == 2 {
		goto I
	}
	A = i
	al = H
J:
	bj = m.G1
	if bj == 2 {
		goto K
	}
	am = H
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
	j = al
	ao = H
N:
	br = m.G1
	if br == 0 {
		goto O
	}
P:
	bt = m.G1
	ap = 0
	if base.B2i32(bt == ap)|base.B2i32(am == ap) != 0 {
		goto Q
	}
	aq = j
R:
	bw = m.G1
	if bw == 0 {
		goto S
	}
c:
	bx = m.G1
	if bx == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = 1
	bH = m.G1
	if bH == as {
		r = n
		s = f
		t = g
		u = i
		v = as
		goto a
	}
	goto w
I:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(ak)))
	bi = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	A = bh
	al = bi
	goto J
T:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = A
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = j
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	goto d
K:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	am = bp
	goto L
M:
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	j = an
	ao = base.B2i32(an == 0)
	goto N
O:
	if ao != 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if bs&31 == 5 {
		goto c
	}
e:
	goto P
Q:
	m.StepsLeft = b - 1
	bu = Fn4447(m, j, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto T
	}
	aq = bu
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(A))) = aq
	goto c
x:
	m.StepsLeft = b - 1
	bJ = Fn4421(m, g)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		r = n
		s = f
		t = g
		u = i
		v = 2
		goto a
	}
	o = bJ
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	B = n - 1
	C = f + 4
	goto A
B:
	bN = m.G1
	if bN == 2 {
		goto U
	}
	I = o
	at = k
	J = B
	K = C
V:
	bW = m.G1
	if bW == 2 {
		goto W
	}
	au = k
X:
	b3 = m.G1
	if b3 == 0 {
		goto Y
	}
	S = at
Z:
	ca = m.G1
	aC = 0
	if base.B2i32(ca == aC)|base.B2i32(au == aC) != 0 {
		goto aa
	}
ab:
	cN = m.G1
	if cN == 0 {
		goto ac
	}
f:
	cX = m.G1
	if cX == 1 {
		r = B
		s = C
		t = o
		u = i
		v = 3
		goto a
	}
	goto C
U:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 16
	bR = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	bT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(D)+12))
	I = bS
	at = bV
	J = bT
	K = bU
	goto V
ad:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(F))) = I
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = S
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	goto f
W:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	au = b2
	goto X
Y:
	b4 = m.G0
	av = 16
	L = b4 - av
	m.G0 = L
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = N
	aw = N + 8
	b5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	E = 0
	O = *(*int32)(unsafe.Add(a, uint32(b5+av)))
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	P = ax & 2147418113
	if P == 858980353 {
		p = E
		goto b
	}
	if P == 1145307137 {
		p = E
		goto b
	}
	if ax&2 == 0 {
		goto ae
	}
	aA = O
	R = P
af:
	if R == 858980353 {
		p = E
		goto b
	}
	if R == 1145307137 {
		p = E
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aA-4)))
	p = b7
b:
	*(*int32)(unsafe.Add(a, uint32(N+80))) = p
	b8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	aB = *(*int32)(unsafe.Add(a, uint32(b8+16)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = b9 | 2048
	S = L
	goto Z
ae:
	ay = O
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ay-4)))
	Q = b6 & -4
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	if az&2 == 0 {
		ay = Q
		goto ag
	}
	aA = Q
	R = az & 2147418113
	goto af
aa:
	q = 0
	cb = m.G1
	if cb == 2 {
		goto ah
	}
	T = I
	U = 3281
	V = J
	W = K
	X = q
	aD = q
	aE = q
	aF = q
ai:
	co = m.G1
	if co == 2 {
		goto aj
	}
	aG = q
ak:
	cv = m.G1
	if cv == 0 {
		goto al
	}
	aa = X
	ab = aD
	ac = aE
	ad = aF
am:
	cz = m.G1
	aI = 0
	if base.B2i32(cz == aI)|base.B2i32(aG == aI) != 0 {
		goto an
	}
ao:
	cC = m.G1
	if cC == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cM = m.G1
	if cM == 1 {
		goto ad
	}
	goto ab
ah:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 32
	cf = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	T = cg
	U = ch
	V = ci
	W = cj
	X = ck
	aD = cn
	aE = cl
	aF = cm
	goto ai
aq:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ab
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 32
	goto g
aj:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aG = cu
	goto ak
al:
	cw = m.G0
	Y = cw - 16
	m.G0 = Y
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = Z
	cx = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+12)))
	if X != 0 {
		goto ar
	}
	aH = 1
as:
	aa = aH
	ab = cy
	ac = Y
	ad = Z
	goto am
ar:
	aH = 4
	goto as
an:
	m.StepsLeft = b - 1
	cA = Fn7121(m, ad, T, U, V, W, aa, ab)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto aq
	}
	goto ao
ap:
	m.G0 = ac + 16
	goto g
ac:
	m.G0 = S + 16
	goto f
D:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c1 = *(*int32)(unsafe.Add(a, _consts[21]))
	G = c1
	ae = c0
	goto E
F:
	aJ = 1
	m.StepsLeft = b - 1
	c3 = Fn6978(m, ae, G, aJ, c)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == aJ {
		r = G
		s = ae
		t = o
		u = i
		v = 4
		goto a
	}
	aK = c3
	goto G
H:
	m.G0 = c + 16
	m.StepsLeft = b
	return aK
}
func Fn659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, br, bs, bt, bu, bv, f, bw, bx, by, bz, bA, bB, bC, bD, K int32
	var B, aA, aB, L, N, ai, O, bE, bF, bG, bH, bI, bJ, bK, d, bL int32
	var bM, aC, e, P, bN, aD, aE, bO, bP, bQ, bR, bS, aF, bT, bU, g int32
	var x, bV, bW, bX, bY, bZ, b0, b1, C, b2, aj, b3, aG, b4, D, b5 int32
	var aH, aI, aJ, ak, b6, Q, al, b7, aK, aL, b8, b9, am, an, ca, cb int32
	var aM, cc, ao, cd, h, ap, ce, cf, aq, cg, aN, ar, aO, aP, ch, ci int32
	var cj, R, as, ck, aQ, cl, cm, S, T, U, cn, co, cp, cq, cr, cs int32
	var aR, ct, cu, cv, at, cw, c, cx, V, cy, aS, cz, cA, aT, aU, u int32
	var i, y, aV, W, X, cB, cC, E, cD, aW, cE, cF, cG, F, cH, aX int32
	var v, Y, aY, cI, cJ, aZ, cK, cL, cM, cN, cO, a0, cP, cQ, Z, a1 int32
	var cR, cS, cT, cU, cV, cW, cX, a2, cY, cZ, aa, c0, a3, au, c1, c2 int32
	var z, c3, a4, c4, a5, c5, c6, c7, c8, c9, da, a6, db, dc, dd, a7 int32
	var de, a8, ab, df, av, dg, dh, di, j, a9, G, H, dj, ba, ac, bb int32
	var aw, bc, ad, dk, dl, I, dm, bd, dn, be, do, dp, ax, dq, J, dr int32
	var ds, bf, ae, af, dt, du, bg, dv, dw, dx, dy, dz, bh, dA, dB, ag int32
	var bi, dC, dD, dE, dF, dG, dH, dI, bj, dJ, dK, ah, dL, bk, ay, dM int32
	var dN, A, dO, bl, dP, bm, dQ, dR, dS, dT, dU, dV, bn, dW, dX, dY int32
	var bo, dZ, bp, bq, az, d0, d1, d2, d3, k, l, n, o, p, q, r int32
	var s, d4, d5, d6, d7, d8, d9, t, ea, eb, ec int32
	_, _ = dh, d1
	w = 0
	br = m.G1
	if br == 2 {
		goto h
	}
	K = l0
	B = l1
	aA = l2
	aB = w
	L = w
	N = w
	ai = w
	O = w
i:
	bE = m.G1
	if bE == 2 {
		goto j
	}
	d = w
k:
	bL = m.G1
	if bL == 0 {
		goto l
	}
	e = aA
	P = aB
m:
	bN = m.G1
	aD = 0
	if base.B2i32(bN == aD)|base.B2i32(d == aD) != 0 {
		goto n
	}
	c = ai
o:
	cx = m.G1
	if cx == 0 {
		goto p
	}
	V = K
q:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
s:
	cA = m.G1
	if cA == 0 {
		goto t
	}
	aT = V
	aU = B
u:
	u = aT
	i = aU
	y = P
	aV = L
	W = N
	X = O
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = m.G1
	if cB == 0 {
		goto w
	}
	E = aV
x:
	cD = m.G1
	if E != 0 {
		goto y
	}
	aW = 1
z:
	if aW != 0 {
		goto A
	}
	j = y
	a9 = E
	G = W
	H = X
B:
	dj = m.G1
	if dj == 0 {
		goto C
	}
	aw = u
	bc = i
	ad = a9
D:
	dk = m.G1
	if dk == 0 {
		goto E
	}
	I = bc
F:
	dm = m.G1
	if I != 0 {
		goto G
	}
	bd = 1
H:
	if bd != 0 {
		goto I
	}
	J = I
J:
	dr = m.G1
	if dr == 0 {
		goto K
	}
	ae = aw
	af = J
L:
	dt = m.G1
	if dt|ae != 0 {
		goto M
	}
	bq = 1
	az = j<<(uint(bq)%32) | bq
N:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(d == 7) != 0 {
		goto O
	}
P:
	d3 = m.G1
	if d3 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 32
	bv = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	by = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = bw
	B = bD
	aA = bx
	aB = by
	L = bz
	N = bA
	ai = bB
	O = bC
	goto i
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = s
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = r
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 32
	m.StepsLeft = b
	return 0
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	d = bK
	goto k
l:
	bM = m.G0
	aC = bM - 144
	m.G0 = aC
	e = aC
	P = 0
	goto m
n:
	aE = 0
	bO = m.G1
	if bO == 2 {
		goto R
	}
	g = K
	x = B
S:
	bV = m.G1
	if bV == 2 {
		goto T
	}
	C = aE
U:
	b2 = m.G1
	if b2 != 0 {
		goto V
	}
	aj = base.B2i32(g < 0)
W:
	b3 = m.G1
	if b3 == 0 {
		goto X
	}
	aG = aj
Y:
	b4 = m.G1
	if b4 == 0 {
		goto Z
	}
	Q = g
	al = x
aa:
	b7 = m.G1
	aK = 0
	if base.B2i32(b7 == aK)|base.B2i32(C == aK) != 0 {
		goto ab
	}
ac:
	b9 = m.G1
	if b9 == 0 {
		goto ad
	}
	am = Q
	an = al
ae:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(C == 1) != 0 {
		goto af
	}
	ao = am
ag:
	cd = m.G1
	if cd == 0 {
		goto ah
	}
	h = ao
	ap = an
ai:
	ce = m.G1
	cf = m.G1
	if cf != 0 {
		goto aj
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if aq&32768 == 0 {
		goto ak
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aN = cg
al:
	ar = aq
	aO = base.B2i32(aN == 0)
am:
	if aO != 0 {
		goto an
	}
	aP = 1
ao:
	if aP != 0 {
		goto ap
	}
aq:
	cj = m.G1
	if cj == 0 {
		goto ar
	}
	R = h
	as = ar
d:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(C == 3) != 0 {
		goto as
	}
at:
	cm = m.G1
	if cm == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cw = m.G1
	if cw == 1 {
		k = K
		l = B
		n = P
		o = L
		p = N
		q = ai
		r = O
		s = 0
		goto a
	}
	c = at
	goto o
R:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 8
	bS = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(aF)))
	bU = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	g = bT
	x = bU
	goto S
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = U
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = S
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = T
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	at = 0
	goto c
T:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	C = b1
	goto U
V:
	aj = aE
	goto W
X:
	if aj != 0 {
		R = g
		as = x
		goto d
	}
	aG = base.B2i32(g == 0)
	goto Y
Z:
	if aG != 0 {
		am = g
		an = x
		goto ae
	}
	if g != 1 {
		R = g
		as = x
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	b5 = base.B2i32(D == 0)
	if D == 0 {
		ak = b5
		goto e
	}
	aH = D & 3
	if aH != 0 {
		ak = aH
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	aJ = base.B2i32(aI&31 == 8)
	if aI&31 == 8 {
		h = D
		ap = aJ
		goto ai
	}
	ak = aJ
e:
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = b6
	al = ak
	goto aa
ab:
	aL = 0
	m.StepsLeft = b - 1
	Fn2345(m, Q, 16832100, aL)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		S = Q
		T = al
		U = aL
		goto b
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	cb = Fn3094(m)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cc = m.G1
	if cc == aM {
		S = am
		T = an
		U = aM
		goto b
	}
	ao = cb
	goto ag
ah:
	at = ao
	goto c
aj:
	ar = ap
	aO = ap
	goto am
ak:
	aN = int32(uint32(aq)>>16) & 15
	goto al
an:
	aP = ce
	goto ao
ap:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(C == 2) != 0 {
		goto av
	}
aw:
	goto aq
av:
	m.StepsLeft = b - 1
	Fn3086(m, h, 492, h)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		S = h
		T = ar
		U = 2
		goto b
	}
	goto aw
ar:
	at = h
	goto c
as:
	aQ = 1
	m.StepsLeft = b - 1
	Fn6954(m, R, 0, aQ)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == aQ {
		S = R
		T = as
		U = 3
		goto b
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.MemoryFill(m, e, int32(0), int32(128))
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = 485
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = e
	V = e + 136
	goto q
r:
	m.StepsLeft = b - 1
	Fn2909(m, 484, V)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cz = m.G1
	if cz == aS {
		k = V
		l = B
		n = P
		o = L
		p = N
		q = c
		r = O
		s = aS
		goto a
	}
	goto s
t:
	aT = 0
	aU = e
	goto u
w:
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	E = base.B2i32(cC == 0)
	goto x
y:
	aW = cD
	goto z
A:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(d == 2) != 0 {
		goto ax
	}
	F = X
ay:
	cH = m.G1
	if cH == 0 {
		goto az
	}
	v = E
	Y = W
aA:
	aY = 1
	cI = m.G1
	if cI|Y == 0 {
		ab = v<<(uint(aY)%32) | aY
		goto aB
	}
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(d == 3) != 0 {
		goto aC
	}
	a8 = Y
aD:
	ab = a8
aB:
	df = m.G1
	if df != 0 {
		goto aE
	}
	av = y + v
aF:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(d == 4) != 0 {
		goto aG
	}
aH:
	j = av
	a9 = v
	G = ab
	H = F
	goto B
ax:
	m.StepsLeft = b - 1
	cF = Fn674(m, u)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		k = u
		l = i
		n = y
		o = E
		p = W
		q = c
		r = X
		s = 2
		goto a
	}
	F = cF
	goto ay
az:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	v = aX
	Y = base.B2i32(1073741823 < uint32(aX))
	goto aA
aC:
	aZ = 0
	cK = m.G1
	if cK == 2 {
		goto aI
	}
	Z = v
	a1 = aZ
aJ:
	cR = m.G1
	if cR == 2 {
		goto aK
	}
	a2 = aZ
aL:
	cY = m.G1
	if cY == 0 {
		goto aM
	}
	aa = a1
aN:
	c0 = m.G1
	a3 = 0
	if base.B2i32(c0 == a3)|base.B2i32(a2 == a3) != 0 {
		goto aO
	}
	z = aa
aP:
	c3 = m.G1
	if c3 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	de = m.G1
	if de == 1 {
		k = u
		l = i
		n = y
		o = v
		p = Y
		q = c
		r = F
		s = 3
		goto a
	}
	a8 = a7
	goto aD
aI:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 8
	cO = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(a0)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Z = cP
	a1 = cQ
	goto aJ
aR:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = Z
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = aa
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 8
	a7 = 0
	goto f
aK:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	a2 = cX
	goto aL
aM:
	cZ = *(*int32)(unsafe.Add(a, _consts[22]))
	aa = cZ
	goto aN
aO:
	au = 1
	m.StepsLeft = b - 1
	c1 = Fn1604(m, aa, au, au)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == au {
		goto aR
	}
	z = c1
	goto aP
aQ:
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if a4&16384 != 0 {
		goto aS
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = Z
	a5 = 1
aT:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = a5
	a7 = z
	goto f
aS:
	*(*int32)(unsafe.Add(a, uint32(z))) = a4&-16744449 | 32768
	a5 = Z
	goto aT
aE:
	av = y
	goto aF
aG:
	m.StepsLeft = b - 1
	dh = Fn3127(m, c, F, ab)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		k = u
		l = i
		n = av
		o = v
		p = ab
		q = c
		r = F
		s = 4
		goto a
	}
	goto aH
C:
	ba = i + 4
	ac = u + 1
	bb = base.B2i32(ac != 32)
	if ac != 32 {
		u = ac
		i = ba
		y = j
		aV = bb
		W = G
		X = H
		goto v
	}
	aw = ac
	bc = ba
	ad = bb
	goto D
E:
	dl = *(*int32)(unsafe.Add(a, _consts[23]))
	I = dl
	goto F
G:
	bd = dm
	goto H
I:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 5) != 0 {
		goto aU
	}
	ax = I
aV:
	dq = m.G1
	if dq == 0 {
		goto aW
	}
aX:
	J = ax
	goto J
aU:
	be = 5
	m.StepsLeft = b - 1
	do = Fn6292(m, 16900884, be)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		k = aw
		l = I
		n = j
		o = ad
		p = G
		q = c
		r = H
		s = be
		goto a
	}
	ax = do
	goto aV
aW:
	*(*int32)(unsafe.Add(a, _consts[23])) = ax
	goto aX
K:
	if J&1 != 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	ds = Fn6298(m, J)
	a = m.M
	b = m.StepsLeft
	bf = ds
aZ:
	ae = base.B2i32(1073741823 < uint32(j))
	af = bf
	goto L
aY:
	bf = J<<8 | 14
	goto aZ
M:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(d == 6) != 0 {
		goto a0
	}
	bp = ae
a1:
	az = bp
	goto N
a0:
	bg = 0
	dv = m.G1
	if dv == 2 {
		goto a2
	}
	ag = j
	bi = bg
a3:
	dC = m.G1
	if dC == 2 {
		goto a4
	}
	bj = bg
a5:
	dJ = m.G1
	if dJ == 0 {
		goto a6
	}
	ah = bi
a7:
	dL = m.G1
	bk = 0
	if base.B2i32(dL == bk)|base.B2i32(bj == bk) != 0 {
		goto a8
	}
	A = ah
a9:
	dO = m.G1
	if dO == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dZ = m.G1
	if dZ == 1 {
		k = ae
		l = af
		n = j
		o = ad
		p = G
		q = c
		r = H
		s = 6
		goto a
	}
	bp = bo
	goto a1
a2:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 8
	dz = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(bh)))
	dB = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ag = dA
	bi = dB
	goto a3
bb:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ag
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = ah
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	bo = 0
	goto g
a4:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bj = dI
	goto a5
a6:
	dK = *(*int32)(unsafe.Add(a, _consts[22]))
	ah = dK
	goto a7
a8:
	ay = 1
	m.StepsLeft = b - 1
	dM = Fn1604(m, ah, ay, ay)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == ay {
		goto bb
	}
	A = dM
	goto a9
ba:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if bl&16384 != 0 {
		goto bc
	}
	dP = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = ag
	bm = 1
bd:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = bm
	bo = A
	goto g
bc:
	*(*int32)(unsafe.Add(a, uint32(A))) = bl&-16744449 | 32768
	bm = ag
	goto bd
O:
	m.StepsLeft = b - 1
	d1 = Fn3127(m, c, af, az)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		k = az
		l = af
		n = j
		o = ad
		p = G
		q = c
		r = H
		s = 7
		goto a
	}
	goto P
Q:
	m.G0 = e + 144
	m.StepsLeft = b
	return c
}
func Fn975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, aq, ar, as, at, au, d, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, b, g, r, L, s, t, u, v, w, x, aF, aG, aH, aI, aJ int32
	var aK, aL, y, aM, aN, h, aO, N, aP, O, P, aQ, aR, j, aS, z int32
	var aT, Q, R, A, S, T, aU, U, V, k, W, l, n, B, C, X int32
	var aV, Y, aW, aX, aY, o, aZ, a0, Z, aa, D, ab, i, ac, E, p int32
	var F, q, a1, ad, a2, G, a3, a4, ae, a5, a6, af, H, a7, I, J int32
	var ag, K, a8, ah, a9, ba, bb, bc, ai, aj, ak, al, am, an, ao, ap int32
	var bd, be, bf, bg, bh, bi, e, bj, bk, bl int32
	var bm, bn, bo, bp int64
	f = 0
	aq = m.G1
	if aq == 2 {
		goto d
	}
	b = l0
	g = l1
	r = l2
	L = f
	s = f
	t = f
	u = f
	v = f
	w = f
	x = f
e:
	aF = m.G1
	if aF == 2 {
		goto f
	}
	y = f
g:
	aM = m.G1
	if aM == 0 {
		goto h
	}
	h = L
i:
	aO = m.G1
	if h != 0 {
		goto j
	}
	N = 1
k:
	if N == 0 {
		z = h
		goto b
	}
	aP = m.G1
	O = 0
	if base.B2i32(aP == O)|base.B2i32(y == O) != 0 {
		goto l
	}
	j = h
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
	z = j
b:
	aT = m.G1
	if aT == 0 {
		goto o
	}
	A = z
	S = s
	T = v
p:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	U = t
	V = u
	k = w
r:
	W = A
	l = S
	n = U
	B = V
	C = T
	X = x
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aV = m.G1
	if aV == 0 {
		goto t
	}
	E = W
	p = l
	F = B
	q = X
u:
	a1 = m.G1
	if q != 0 {
		goto v
	}
	ad = 1
w:
	if ad != 0 {
		goto x
	}
	H = p
y:
	a7 = m.G1
	if a7 == 0 {
		goto z
	}
	ah = n
A:
	a9 = m.G1
	if a9 == 0 {
		goto B
	}
C:
	ba = m.G1
	if ba == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 40
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = av
	g = aE
	r = aw
	L = ax
	s = ay
	t = az
	u = aC
	v = aA
	w = aB
	x = aD
	goto e
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ap
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ao
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 40
	m.StepsLeft = c
	return 0
f:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	y = aL
	goto g
h:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = aN
	goto i
j:
	N = aO
	goto k
l:
	P = 1
	m.StepsLeft = c - 1
	aQ = Fn759(m, b, P)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == P {
		ai = h
		aj = s
		ak = t
		al = u
		am = v
		an = w
		ao = x
		ap = 0
		goto c
	}
	j = aQ
	goto m
n:
	if j != 0 {
		z = j
		goto b
	}
	m.StepsLeft = c
	return 0
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	A = base.B2i32(uint32((R-58)&255) < 246)
	S = Q
	T = R
	goto p
q:
	if A != 0 {
		goto C
	}
	U = 0
	V = 10
	k = b + 112
	goto r
t:
	Y = B - 1
	if Y == 0 {
		goto E
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY + o
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aZ + o
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Z = a0 - o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if 0 <= aa {
		i = o
		goto a
	}
	D = aa & 255
	if D&224 == 192 {
		i = 2
		goto a
	}
	if D&240 == 224 {
		i = 3
		goto a
	}
	if D&248 == 240 {
		goto F
	}
	ab = 0
G:
	i = ab
a:
	ac = l + i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	E = i
	p = ac
	F = Y
	q = Z
	goto u
E:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16850075
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16819903
	bm = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aW
	bn = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	aX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	m.StepsLeft = c
	return 0
F:
	ab = 4
	goto G
v:
	ad = a1
	goto w
x:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(y == 1) != 0 {
		goto H
	}
	ae = E
I:
	a5 = m.G1
	if a5 != 0 {
		goto J
	}
	if ae == 0 {
		goto K
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	af = a6
L:
	H = af
	goto y
H:
	G = 1
	m.StepsLeft = c - 1
	a3 = Fn759(m, b, G)
	a = m.M
	c = m.StepsLeft
	a4 = m.G1
	if a4 == G {
		ai = E
		aj = p
		ak = n
		al = F
		am = C
		an = k
		ao = q
		ap = G
		goto c
	}
	ae = a3
	goto I
J:
	af = p
	goto L
K:
	m.StepsLeft = c
	return 0
z:
	I = 10
	J = 48
	ag = C + n*I - J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a8 = base.B2i32(uint32((K-J)&255) < uint32(I))
	if uint32((K-J)&255) < uint32(I) {
		W = a8
		l = H
		n = ag
		B = F
		C = K
		X = q
		goto s
	}
	ah = ag
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	m.StepsLeft = c
	return 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16850075
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16819939
	bo = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	bp = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	bc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bc
	m.StepsLeft = c
	return 0
}
func Fn995(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, b9, ca, cb, cc, cd, u, ce, cf, cg, ch, ci, o, s, A, n int32
	var ae, cj, ck, cl, cm, cn, co, cp, d, cq, aX, cr, cs, c, ct, B int32
	var cu, cv, cw, cx, cy, C, cz, cA, cB, cC, v, aY, aZ, a0, cD, cE int32
	var cF, cG, cH, cI, cJ, af, cK, cL, t, cM, ag, ah, ai, cN, a1, a2 int32
	var cO, cP, D, cQ, aj, cR, cS, a3, cT, a4, a5, cU, cV, cW, cX, cY int32
	var cZ, E, c0, c1, c2, a6, a7, c3, ak, c4, c5, c6, c7, c8, c9, da int32
	var db, F, dc, dd, de, df, dg, dh, di, al, dj, a8, dk, dl, G, dm int32
	var dn, a9, do, ba, dp, bb, bc, dq, dr, ds, dt, du, bd, dv, dw, dx int32
	var dy, dz, be, dA, e, dB, dC, dD, H, dE, dF, dG, dH, dI, dJ, bf int32
	var dK, dL, I, am, dM, dN, dO, dP, dQ, dR, dS, dT, bg, an, bh, dU int32
	var dV, bi, dW, dX, dY, dZ, d0, d1, d2, bj, d3, d4, d5, bk, d6, l int32
	var d7, d8, d9, J, ea, eb, ec, ed, ee, ef, ao, eg, eh, ei, ap, aq int32
	var K, ej, ek, el, em, en, eo, ep, ar, eq, bl, er, es, L, et, bm int32
	var eu, ev, bn, bo, ew, ex, ey, ez, eA, eB, as, eC, eD, eE, bp, eF int32
	var w, eG, eH, eI, eJ, eK, eL, eM, eN, N, eO, eP, eQ, eR, eS, eT int32
	var eU, at, eV, bq, br, eW, eX, O, eY, eZ, bs, e0, bt, e1, bu, bv int32
	var e2, e3, e4, e5, e6, bw, e7, e8, e9, fa, fb, bx, fc, p, fd, fe int32
	var ff, fg, fh, fi, au, fj, fk, fl, P, av, Q, fm, fn, fo, fp, fq int32
	var fr, fs, aw, ft, by, fu, fv, fw, bz, fx, fy, bA, fz, fA, fB, fC int32
	var fD, fE, ax, fF, fG, fH, bB, fI, ay, fJ, fK, fL, R, fM, fN, fO int32
	var fP, fQ, fR, az, fS, fT, fU, aA, aB, S, fV, fW, fX, fY, fZ, f0 int32
	var f1, aC, f2, bC, f3, f4, T, f5, bD, f6, f7, bE, bF, f8, f9, ga int32
	var gb, gc, gd, aD, ge, gf, gg, bG, gh, x, gi, gj, gk, gl, gm, gn int32
	var gp, gq, U, gr, gs, gt, gu, gv, gw, gx, aE, gy, bH, bI, gz, gA int32
	var V, gB, gC, bJ, gD, bK, gE, bL, bM, gF, gG, gH, gI, gJ, bN, gK int32
	var gL, gM, gN, gO, bO, gP, q, gQ, gR, gS, gT, gU, gV, aF, gW, gX int32
	var gY, W, aG, X, gZ, g0, g1, g2, g3, g4, g5, aH, g6, bP, g7, g8 int32
	var g9, bQ, ha, hb, bR, hc, hd, he, hf, hg, hh, aI, hi, hj, hk, bS int32
	var hl, aJ, hm, hn, ho, y, hp, hq, hr, hs, ht, hu, aK, hv, hw, hx int32
	var aL, aM, Y, hy, hz, hA, hB, hC, hD, hE, aN, hF, bT, hG, hH, Z int32
	var hI, bU, hJ, hK, bV, bW, hL, hM, hN, hO, hP, hQ, aO, hR, hS, hT int32
	var bX, hU, aa, hV, hW, hX, hY, hZ, h0, h1, h2, ab, h3, h4, h5, h6 int32
	var h7, h8, h9, aP, ia, bY, bZ, ib, ic, ac, id, ie, b0, ig, b1, ih int32
	var b2, b3, ii, ij, ik, il, im, b4, in, io, ip, iq, ir, b5, is, aQ int32
	var it, iu, iv, iw, ix, iy, aR, iz, iA, iB, ad, aS, aT, iC, iD, iE int32
	var iF, iG, iH, iI, aU, iJ, b6, iK, iL, iM, b7, iN, iO, b8, iP, iQ int32
	var iR, iS, iT, iU, aV, iV, iW, iX, iY, f, g, h, i, j, k, iZ int32
	var i0, i1, i2, i3, i4, z, i5, i6, i7 int32
	var aW int64
	_, _, _ = fw, g9, iM
	r = 0
	b9 = m.G1
	if b9 == 2 {
		goto y
	}
	o = r
	s = r
	A = r
	n = r
	ae = r
z:
	cj = m.G1
	if cj == 2 {
		goto A
	}
	d = r
B:
	cq = m.G1
	aX = 0
	if base.B2i32(cq == aX)|base.B2i32(d == aX) != 0 {
		goto C
	}
	c = ae
D:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(d == 1) != 0 {
		goto E
	}
	ak = A
F:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(d == 2) != 0 {
		goto G
	}
	e = ak
H:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
	H = s
J:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
	l = H
L:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
	J = o
N:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 6) != 0 {
		goto O
	}
	w = J
P:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(d == 7) != 0 {
		goto Q
	}
	p = n
R:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(d == 8) != 0 {
		goto S
	}
	ay = w
T:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(d == 9) != 0 {
		goto U
	}
	R = ay
V:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 10) != 0 {
		goto W
	}
	x = R
X:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(d == 11) != 0 {
		goto Y
	}
	q = p
Z:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(d == 12) != 0 {
		goto aa
	}
	aJ = x
ab:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(d == 13) != 0 {
		goto ac
	}
	y = aJ
ad:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(d == 14) != 0 {
		goto ae
	}
	aa = e
af:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(d == 15) != 0 {
		goto ag
	}
	aQ = l
ah:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(d == 16) != 0 {
		goto ai
	}
aj:
	m.StepsLeft = b
	return
y:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 20
	cd = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	cf = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(u)+8))
	o = ce
	s = ci
	A = ch
	n = cg
	ae = cf
	goto z
a:
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = k
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 4
	i4 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = i
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 20
	m.StepsLeft = b
	return
A:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	d = cp
	goto B
C:
	m.StepsLeft = b - 1
	cr = Fn6292(m, 16887410, 8)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		f = o
		g = s
		h = A
		i = n
		j = ae
		k = 0
		goto a
	}
	c = cr
	goto D
E:
	B = 0
	cu = m.G1
	if cu == 2 {
		goto ak
	}
	v = 16785781
	aY = B
	aZ = B
	a0 = B
al:
	cD = m.G1
	if cD == 2 {
		goto am
	}
	af = B
an:
	cK = m.G1
	if cK == 0 {
		goto ao
	}
	ag = aY
	ah = aZ
	ai = a0
ap:
	cN = m.G1
	a1 = 0
	if base.B2i32(cN == a1)|base.B2i32(af == a1) != 0 {
		goto aq
	}
	D = v
ar:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(af == 1) != 0 {
		goto as
	}
	a3 = D
at:
	cT = m.G1
	if cT == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a7 = 1
	c3 = m.G1
	if c3 == a7 {
		f = o
		g = s
		h = A
		i = n
		j = c
		k = a7
		goto a
	}
	ak = a6
	goto F
ak:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(C)))
	cA = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	v = cz
	aY = cC
	aZ = cA
	a0 = cB
	goto al
d:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = a5
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ai
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 16
	a6 = 0
	goto c
am:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	af = cJ
	goto an
ao:
	cL = m.G0
	t = cL - 32
	m.G0 = t
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aW
	m.StepsLeft = b - 1
	cM = Fn8202(m, v)
	a = m.M
	b = m.StepsLeft
	ag = t
	ah = t + 8
	ai = cM
	goto ap
aq:
	a2 = 0
	m.StepsLeft = b - 1
	cO = Fn5889(m, ah, v, ai, a2)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		a4 = v
		a5 = a2
		goto d
	}
	D = cO
	goto ar
as:
	aj = 1
	m.StepsLeft = b - 1
	cR = Fn4092(m, D, aj)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == aj {
		a4 = D
		a5 = aj
		goto d
	}
	a3 = cR
	goto at
au:
	m.G0 = ag + 32
	a6 = a3
	goto c
G:
	c5 = m.G1
	if c5 == 2 {
		goto av
	}
	F = 16785788
aw:
	dc = m.G1
	if dc == 2 {
		goto ax
	}
	al = 0
ay:
	dj = m.G1
	a8 = 0
	if base.B2i32(dj == a8)|base.B2i32(al == a8) != 0 {
		goto az
	}
	G = F
aA:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(al == 1) != 0 {
		goto aB
	}
	ba = G
aC:
	dp = m.G1
	if dp == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dA = m.G1
	if dA == 1 {
		f = o
		g = s
		h = ak
		i = n
		j = c
		k = 2
		goto a
	}
	e = be
	goto H
av:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	F = db
	goto aw
f:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bc
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bd = 4
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + bd
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bb
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + bd
	be = 0
	goto e
ax:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	al = di
	goto ay
az:
	m.StepsLeft = b - 1
	dk = Fn5901(m, F)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		bb = F
		bc = 0
		goto f
	}
	G = dk
	goto aA
aB:
	m.StepsLeft = b - 1
	dn = Fn6788(m, G)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	do = m.G1
	if do == a9 {
		bb = G
		bc = a9
		goto f
	}
	ba = dn
	goto aC
aD:
	be = ba
	goto e
I:
	m.StepsLeft = b - 1
	dC = Fn6292(m, 16856597, 4)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		f = o
		g = s
		h = e
		i = n
		j = c
		k = 3
		goto a
	}
	H = dC
	goto J
K:
	dF = m.G1
	if dF == 2 {
		goto aE
	}
	I = e
	am = H
aF:
	dM = m.G1
	dN = m.G1
	if dN == 2 {
		goto aG
	}
	bg = 0
aH:
	if base.B2i32(dM == 0)|base.B2i32(bg == 0) != 0 {
		goto aI
	}
	bi = I
aJ:
	dW = m.G1
	if dW == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d6 = m.G1
	if d6 == 1 {
		f = o
		g = H
		h = e
		i = n
		j = c
		k = 4
		goto a
	}
	l = bk
	goto L
aE:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 8
	dJ = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(bf)))
	dL = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	I = dK
	am = dL
	goto aF
aL:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = an
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = I
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = am
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 8
	bk = 0
	goto g
aG:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bg = dT
	goto aH
aI:
	an = 0
	bh = 1
	m.StepsLeft = b - 1
	dU = Fn6891(m, I, am, an, bh, an)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == bh {
		goto aL
	}
	bi = dU
	goto aJ
aK:
	bk = bi
	goto g
M:
	m.StepsLeft = b - 1
	d8 = Fn6292(m, 16919141, 6)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		f = o
		g = l
		h = e
		i = n
		j = c
		k = 5
		goto a
	}
	J = d8
	goto N
O:
	eb = m.G1
	if eb == 2 {
		goto aM
	}
	ap = e
	aq = J
	K = l
aN:
	ej = m.G1
	if ej == 2 {
		goto aO
	}
	ar = 0
aP:
	eq = m.G1
	bl = 0
	if base.B2i32(eq == bl)|base.B2i32(ar == bl) != 0 {
		goto aQ
	}
	L = K
aR:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(ar == 1) != 0 {
		goto aS
	}
aT:
	ev = m.G1
	if ev == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eF = m.G1
	if eF == 1 {
		f = J
		g = l
		h = e
		i = n
		j = c
		k = 6
		goto a
	}
	w = bp
	goto P
aM:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 12
	ef = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(ao)))
	eh = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ap = eg
	aq = eh
	K = ei
	goto aN
i:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = bo
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bn
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 12
	bp = 0
	goto h
aO:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	ar = ep
	goto aP
aQ:
	m.StepsLeft = b - 1
	er = Fn1774(m, ap, aq, K)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		bn = K
		bo = 0
		goto i
	}
	L = er
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn7157(m, L)
	a = m.M
	b = m.StepsLeft
	bm = 1
	eu = m.G1
	if eu == bm {
		bn = L
		bo = bm
		goto i
	}
	goto aT
aU:
	bp = L
	goto h
Q:
	eH = m.G1
	if eH == 2 {
		goto aV
	}
	N = 17276912
aW:
	eO = m.G1
	if eO == 2 {
		goto aX
	}
	at = 0
aY:
	eV = m.G1
	bq = 0
	if base.B2i32(eV == bq)|base.B2i32(at == bq) != 0 {
		goto aZ
	}
	O = N
a0:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(at == 1) != 0 {
		goto a1
	}
	bt = O
a2:
	e1 = m.G1
	if e1 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fc = m.G1
	if fc == 1 {
		f = w
		g = l
		h = e
		i = n
		j = c
		k = 7
		goto a
	}
	p = bx
	goto R
aV:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	N = eN
	goto aW
k:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = bv
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bw = 4
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + bw
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bu
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + bw
	bx = 0
	goto j
aX:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	at = eU
	goto aY
aZ:
	br = 0
	m.StepsLeft = b - 1
	eW = Fn2822(m, br, N, 17175912)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		bu = N
		bv = br
		goto k
	}
	O = eW
	goto a0
a1:
	m.StepsLeft = b - 1
	eZ = Fn4430(m, O)
	a = m.M
	b = m.StepsLeft
	bs = 1
	e0 = m.G1
	if e0 == bs {
		bu = O
		bv = bs
		goto k
	}
	bt = eZ
	goto a2
a3:
	bx = bt
	goto j
S:
	fe = m.G1
	if fe == 2 {
		goto a4
	}
	P = w
	av = c
	Q = p
a5:
	fm = m.G1
	if fm == 2 {
		goto a6
	}
	aw = 0
a7:
	ft = m.G1
	by = 0
	if base.B2i32(ft == by)|base.B2i32(aw == by) != 0 {
		goto a8
	}
a9:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(aw == 1) != 0 {
		goto ba
	}
bb:
	fy = m.G1
	if fy == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fI = m.G1
	if fI == 1 {
		f = w
		g = l
		h = e
		i = p
		j = c
		k = 8
		goto a
	}
	ay = bB
	goto T
a4:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 12
	fi = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(au)))
	fk = *(*int32)(unsafe.Add(a, uint32(au)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(au)+8))
	P = fj
	av = fk
	Q = fl
	goto a5
m:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = bA
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = P
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = Q
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 12
	bB = 0
	goto l
a6:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	aw = fs
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn6851(m, P)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		bA = 0
		goto m
	}
	goto a9
ba:
	m.StepsLeft = b - 1
	fw = Fn6854(m, P, av, Q)
	a = m.M
	b = m.StepsLeft
	bz = 1
	fx = m.G1
	if fx == bz {
		bA = bz
		goto m
	}
	goto bb
bc:
	bB = Q
	goto l
U:
	m.StepsLeft = b - 1
	fK = Fn6292(m, 16919601, 6)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		f = ay
		g = l
		h = e
		i = p
		j = c
		k = 9
		goto a
	}
	R = fK
	goto V
W:
	fN = m.G1
	if fN == 2 {
		goto bd
	}
	aA = e
	aB = R
	S = l
be:
	fV = m.G1
	if fV == 2 {
		goto bf
	}
	aC = 0
bg:
	f2 = m.G1
	bC = 0
	if base.B2i32(f2 == bC)|base.B2i32(aC == bC) != 0 {
		goto bh
	}
	T = S
bi:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(aC == 1) != 0 {
		goto bj
	}
bk:
	f7 = m.G1
	if f7 == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gh = m.G1
	if gh == 1 {
		f = R
		g = l
		h = e
		i = p
		j = c
		k = 10
		goto a
	}
	x = bG
	goto X
bd:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 12
	fR = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(az)))
	fT = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aA = fS
	aB = fT
	S = fU
	goto be
o:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = bF
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bE
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 12
	bG = 0
	goto n
bf:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	aC = f1
	goto bg
bh:
	m.StepsLeft = b - 1
	f3 = Fn1774(m, aA, aB, S)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		bE = S
		bF = 0
		goto o
	}
	T = f3
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn7157(m, T)
	a = m.M
	b = m.StepsLeft
	bD = 1
	f6 = m.G1
	if f6 == bD {
		bE = T
		bF = bD
		goto o
	}
	goto bk
bl:
	bG = T
	goto n
Y:
	gj = m.G1
	if gj == 2 {
		goto bm
	}
	U = 17276940
bn:
	gr = m.G1
	if gr == 2 {
		goto bo
	}
	aE = 0
bp:
	gy = m.G1
	bH = 0
	if base.B2i32(gy == bH)|base.B2i32(aE == bH) != 0 {
		goto bq
	}
	V = U
br:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(aE == 1) != 0 {
		goto bs
	}
	bK = V
bt:
	gE = m.G1
	if gE == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gP = m.G1
	if gP == 1 {
		f = x
		g = l
		h = e
		i = p
		j = c
		k = 11
		goto a
	}
	q = bO
	goto Z
bm:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	U = gq
	goto bn
q:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = bM
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	bN = 4
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + bN
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = bL
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + bN
	bO = 0
	goto p
bo:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	aE = gx
	goto bp
bq:
	bI = 0
	m.StepsLeft = b - 1
	gz = Fn2822(m, bI, U, 17175912)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		bL = U
		bM = bI
		goto q
	}
	V = gz
	goto br
bs:
	m.StepsLeft = b - 1
	gC = Fn4430(m, V)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	gD = m.G1
	if gD == bJ {
		bL = V
		bM = bJ
		goto q
	}
	bK = gC
	goto bt
bu:
	bO = bK
	goto p
aa:
	gR = m.G1
	if gR == 2 {
		goto bv
	}
	W = x
	aG = c
	X = q
bw:
	gZ = m.G1
	if gZ == 2 {
		goto bx
	}
	aH = 0
by:
	g6 = m.G1
	bP = 0
	if base.B2i32(g6 == bP)|base.B2i32(aH == bP) != 0 {
		goto bz
	}
bA:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(aH == 1) != 0 {
		goto bB
	}
bC:
	hb = m.G1
	if hb == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hl = m.G1
	if hl == 1 {
		f = x
		g = l
		h = e
		i = q
		j = c
		k = 12
		goto a
	}
	aJ = bS
	goto ab
bv:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 12
	gV = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(aF)))
	gX = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	W = gW
	aG = gX
	X = gY
	goto bw
s:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = bR
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = W
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = X
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 12
	bS = 0
	goto r
bx:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	aH = g5
	goto by
bz:
	m.StepsLeft = b - 1
	Fn6851(m, W)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		bR = 0
		goto s
	}
	goto bA
bB:
	m.StepsLeft = b - 1
	g9 = Fn6854(m, W, aG, X)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	ha = m.G1
	if ha == bQ {
		bR = bQ
		goto s
	}
	goto bC
bD:
	bS = X
	goto r
ac:
	m.StepsLeft = b - 1
	hn = Fn6292(m, 16920877, 6)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		f = aJ
		g = l
		h = e
		i = q
		j = c
		k = 13
		goto a
	}
	y = hn
	goto ad
ae:
	hq = m.G1
	if hq == 2 {
		goto bE
	}
	aL = e
	aM = y
	Y = l
bF:
	hy = m.G1
	if hy == 2 {
		goto bG
	}
	aN = 0
bH:
	hF = m.G1
	bT = 0
	if base.B2i32(hF == bT)|base.B2i32(aN == bT) != 0 {
		goto bI
	}
	Z = Y
bJ:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(aN == 1) != 0 {
		goto bK
	}
bL:
	hK = m.G1
	if hK == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hU = m.G1
	if hU == 1 {
		f = y
		g = l
		h = e
		i = q
		j = c
		k = 14
		goto a
	}
	aa = bX
	goto af
bE:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 12
	hu = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(aK)))
	hw = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	aL = hv
	aM = hw
	Y = hx
	goto bF
u:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = bW
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = bV
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 12
	bX = 0
	goto t
bG:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	aN = hE
	goto bH
bI:
	m.StepsLeft = b - 1
	hG = Fn1774(m, aL, aM, Y)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		bV = Y
		bW = 0
		goto u
	}
	Z = hG
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn7157(m, Z)
	a = m.M
	b = m.StepsLeft
	bU = 1
	hJ = m.G1
	if hJ == bU {
		bV = Z
		bW = bU
		goto u
	}
	goto bL
bM:
	bX = Z
	goto t
ag:
	hW = m.G1
	if hW == 2 {
		goto bN
	}
	ab = 17276968
bO:
	h3 = m.G1
	if h3 == 2 {
		goto bP
	}
	aP = 0
bQ:
	ia = m.G1
	bY = 0
	if base.B2i32(ia == bY)|base.B2i32(aP == bY) != 0 {
		goto bR
	}
	ac = ab
bS:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(aP == 1) != 0 {
		goto bT
	}
	b1 = ac
bU:
	ih = m.G1
	if ih == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	is = m.G1
	if is == 1 {
		f = y
		g = l
		h = aa
		i = q
		j = c
		k = 15
		goto a
	}
	aQ = b5
	goto ah
bN:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 4
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	ab = h2
	goto bO
w:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = b3
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + b4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = b2
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + b4
	b5 = 0
	goto v
bP:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	aP = h9
	goto bQ
bR:
	bZ = 0
	m.StepsLeft = b - 1
	ib = Fn2822(m, bZ, ab, 17175912)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		b2 = ab
		b3 = bZ
		goto w
	}
	ac = ib
	goto bS
bT:
	m.StepsLeft = b - 1
	ie = Fn4430(m, ac)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	ig = m.G1
	if ig == b0 {
		b2 = ac
		b3 = b0
		goto w
	}
	b1 = ie
	goto bU
bV:
	b5 = b1
	goto v
ai:
	iu = m.G1
	if iu == 2 {
		goto bW
	}
	ad = aa
	aS = c
	aT = aQ
bX:
	iC = m.G1
	if iC == 2 {
		goto bY
	}
	aU = 0
bZ:
	iJ = m.G1
	b6 = 0
	if base.B2i32(iJ == b6)|base.B2i32(aU == b6) != 0 {
		goto b0
	}
b1:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(aU == 1) != 0 {
		goto b2
	}
b3:
	iO = m.G1
	if iO == 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	iY = m.G1
	if iY == 1 {
		f = y
		g = aQ
		h = aa
		i = q
		j = c
		k = 16
		goto a
	}
	goto aj
bW:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 12
	iy = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = *(*int32)(unsafe.Add(a, uint32(aR)))
	iA = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	ad = iz
	aS = iA
	aT = iB
	goto bX
x:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = b8
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ad
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aT
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 12
	goto b
bY:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	aU = iI
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn6851(m, ad)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		b8 = 0
		goto x
	}
	goto b1
b2:
	m.StepsLeft = b - 1
	iM = Fn6854(m, ad, aS, aT)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	iN = m.G1
	if iN == b7 {
		b8 = b7
		goto x
	}
	goto b3
	goto b
}
func Fn1115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, a6, a7, a8, a9, ba, g, bb, bc, bd, be, bf, bg, bh, d, e int32
	var J, aC, z, A, aD, bi, bj, bk, bl, bm, bn, bo, h, bp, aE, aF int32
	var ag, K, bq, aG, L, br, bs, bt, bu, bv, N, bw, bx, by, bz, f int32
	var l, B, aH, bA, bB, bC, bD, bE, bF, bG, ah, bH, n, bI, bJ, aI int32
	var aJ, aK, O, P, bK, ai, aL, bL, aM, bM, bN, bO, aN, bP, aO, Q int32
	var R, bQ, bR, aj, bS, aP, bT, bU, aQ, aR, aS, aT, bV, bW, bX, bY int32
	var bZ, b0, S, b1, b2, b3, aU, b4, c, b5, b6, C, b7, b8, o, i int32
	var D, b9, T, aV, ak, U, al, ca, cb, aW, cc, aX, V, W, p, cd int32
	var ce, cf, j, cg, X, ch, Y, ci, Z, cj, am, aY, ck, cl, aZ, an int32
	var ao, a0, cm, cn, E, ap, F, aq, aa, a1, co, cp, a2, ab, ac, ad int32
	var ar, cq, cr, cs, a3, G, q, H, I, ct, a4, as, at, au, av, aw int32
	var cu, cv, ae, cw, cx, cy, af, ax, ay, az, aA, aB, cz, a5, cA, cB int32
	var r, s, t, u, v, w, x, cC, cD, cE, cF, cG, cH, k, cI, cJ int32
	var cK int32
	y = 0
	a6 = m.G1
	if a6 == 2 {
		goto h
	}
	d = l0
	e = l1
	J = l2
	aC = y
	z = y
	A = y
	aD = y
i:
	bi = m.G1
	if bi == 2 {
		goto j
	}
	h = y
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	ag = aC
	K = aD
m:
	bq = m.G1
	aG = 0
	if base.B2i32(bq == aG)|base.B2i32(h == aG) != 0 {
		goto n
	}
	c = J
o:
	b5 = m.G1
	if b5 == 0 {
		goto p
	}
	C = ag
q:
	b7 = m.G1
	if b7 == 0 {
		goto r
	}
	o = C
	i = z
	D = A
s:
	b9 = m.G1
	if b9 == 0 {
		goto t
	}
	U = d
	al = e
u:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	aX = D
w:
	V = U
	W = al
	p = aX
d:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	j = o
y:
	cg = m.G1
	if cg != 0 {
		goto z
	}
	X = base.B2i32(0 <= j)
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	ab = X
	ac = W
	ad = c
	ar = i
C:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
	a3 = ac
E:
	G = ab
	q = a3
	H = ad
	I = ar
b:
	ct = m.G1
	if ct == 0 {
		goto F
	}
	a4 = G
	as = q
	at = H
	au = j
	av = I
	aw = p
G:
	cu = m.G1
	if cu == 0 {
		goto H
	}
	ae = a4
I:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	cy = m.G1
	if cy == 0 {
		goto L
	}
	af = ae
	ax = as
	ay = at
	az = au
	aA = av
	aB = aw
e:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 5) != 0 {
		goto M
	}
N:
	cB = m.G1
	if cB == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 28
	ba = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bb
	e = bh
	J = bc
	aC = bd
	z = be
	A = bf
	aD = bg
	goto i
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = x
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = K
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 28
	m.StepsLeft = b
	return 0
j:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	h = bo
	goto k
l:
	aE = m.G0
	aF = aE - 16
	m.G0 = aF
	ag = aE
	K = aF
	goto m
n:
	L = 0
	br = m.G1
	if br == 2 {
		goto P
	}
	f = J
	l = 17280060
	B = L
	aH = L
Q:
	bA = m.G1
	if bA == 2 {
		goto R
	}
	ah = L
S:
	bH = m.G1
	if bH != 0 {
		goto T
	}
	n = base.B2i32(f == 0)
U:
	bI = m.G1
	if bI == 0 {
		goto V
	}
	aK = L
	O = B
	P = n
W:
	bK = m.G1
	if bK == 0 {
		goto X
	}
Y:
	bL = m.G1
	aM = 0
	if base.B2i32(bL == aM)|base.B2i32(ah == aM) != 0 {
		goto Z
	}
aa:
	bN = m.G1
	if bN == 0 {
		goto ab
	}
ac:
	bO = m.G1
	if bO == 0 {
		goto ad
	}
	Q = O
	R = P
c:
	bQ = m.G1
	if bQ == 0 {
		goto ae
	}
	aj = l
af:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(ah == 1) != 0 {
		goto ag
	}
ah:
	bU = m.G1
	if bU == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b4 = m.G1
	if b4 == 1 {
		r = d
		s = e
		t = J
		u = ag
		v = z
		w = A
		x = 0
		goto a
	}
	c = aU
	goto o
P:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 16
	bv = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	bx = *(*int32)(unsafe.Add(a, uint32(N)+4))
	by = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	f = bw
	l = bx
	B = bz
	aH = by
	goto Q
g:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aT
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(S))) = f
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aR
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	aU = 0
	goto f
R:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ah = bG
	goto S
T:
	n = aH
	goto U
V:
	if n != 0 {
		Q = B
		R = n
		goto c
	}
	if f&3 != 0 {
		Q = B
		R = n
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if bJ&31 != 12 {
		Q = B
		R = n
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aJ = aI & -2
	aK = aJ
	O = aI
	P = aJ
	goto W
X:
	ai = aK
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == ai {
		goto ac
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ai+52)))
	if aL != 0 {
		ai = aL
		goto aj
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2371(m, P, l)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aQ = l
		aR = O
		aS = P
		aT = 0
		goto g
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aN = f + 20
	if O&1 != 0 {
		goto ak
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = bP
al:
	aU = aO
	goto f
ak:
	aO = aN
	goto al
ae:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = bR
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2372(m, f, aj)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bT = m.G1
	if bT == aP {
		aQ = aj
		aR = Q
		aS = R
		aT = aP
		goto g
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = base.B2i32(b6 == 2)
	goto q
r:
	if C != 0 {
		a4 = d
		as = e
		at = c
		au = C
		av = z
		aw = A
		goto G
	}
	if d <= 0 {
		af = d
		ax = e
		ay = c
		az = C
		aA = z
		aB = A
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	o = b8
	i = base.B2i32(d == 1)
	D = 10
	goto s
t:
	if i != 0 {
		V = d
		W = e
		p = D
		goto d
	}
	if d != 2 {
		af = d
		ax = e
		ay = c
		az = o
		aA = i
		aB = D
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = 0
	ak = base.B2i32(T&1 == aV)
	if ak != aV {
		U = T
		al = ak
		goto u
	}
	V = T
	W = ak
	p = T >> 1
	goto d
v:
	m.StepsLeft = b - 1
	cb = Fn4254(m, U)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cc = m.G1
	if cc == aW {
		r = U
		s = al
		t = c
		u = o
		v = i
		w = D
		x = aW
		goto a
	}
	aX = cb
	goto w
x:
	m.StepsLeft = b - 1
	ce = Fn1128(m, c, o)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		r = V
		s = W
		t = c
		u = o
		v = i
		w = p
		x = 2
		goto a
	}
	j = ce
	goto y
z:
	X = V
	goto A
B:
	if X == 0 {
		goto am
	}
	Y = 2
	ci = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(ci+j<<(uint(Y)%32))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if cj == 1 {
		goto an
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = aZ + Z
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if a0 < an {
		G = an
		q = Y
		H = c
		I = ao
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+j<<2)))
	E = an
	ap = a0
	F = ao
	aq = aZ + cn
ao:
	if aq < ap {
		goto ap
	}
	aa = ap
aq:
	if aa == E {
		G = E
		q = Y
		H = aa
		I = F
		goto b
	}
	a1 = F + 16
	co = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if co&32 != 0 {
		goto ar
	}
	a2 = a1
as:
	ab = a2 + E
	ac = K + 12
	ad = aa - E
	ar = F
	goto C
am:
	G = X
	q = 2
	H = c
	I = i
	goto b
an:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if aY < Z {
		G = Z
		q = Y
		H = c
		I = am
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+j<<2)))
	E = Z
	ap = aY
	F = am
	aq = cl
	goto ao
ap:
	aa = aq
	goto aq
ar:
	cp = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = cp
	goto as
D:
	m.StepsLeft = b - 1
	cr = Fn1633(m, ab, ad, ac, 0, p, 7)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		r = ab
		s = ac
		t = ad
		u = j
		v = ar
		w = p
		x = 3
		goto a
	}
	a3 = cr
	goto E
F:
	m.G0 = K + 16
	m.StepsLeft = b
	return q
H:
	cv = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = cv
	goto I
J:
	m.StepsLeft = b - 1
	Fn2345(m, ae, 16794769, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		r = ae
		s = as
		t = at
		u = au
		v = av
		w = aw
		x = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	a5 = 1
	m.StepsLeft = b - 1
	Fn6954(m, af, a5, 2)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == a5 {
		r = af
		s = ax
		t = ay
		u = az
		v = aA
		w = aB
		x = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1290(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bc, bd, be, bf, bg, s, bh, bi, bj, bk, bl, bm, c, K, z int32
	var ax, ay, A, bn, bo, bp, bq, br, bs, bt, d, bu, bv, az, t, e int32
	var bw, bx, aA, aB, Z, B, j, by, L, aa, ab, bz, aC, bA, bB, C int32
	var bC, aD, bD, N, bE, f, O, bF, ac, bG, bH, bI, bJ, bK, aE, bL int32
	var bM, P, aF, bN, bO, bP, bQ, bR, bS, bT, aG, bU, aH, q, aI, bV int32
	var bW, bX, aJ, bY, bZ, ad, b0, aK, b1, b2, b3, b4, b5, b6, b7, aL int32
	var b8, b9, ca, aM, aN, cb, ae, cc, cd, ce, Q, u, cf, af, cg, ch int32
	var ci, cj, ck, aO, cl, cm, R, aP, cn, co, cp, cq, cr, cs, ct, aQ int32
	var cu, aR, r, aS, cv, cw, cx, aT, cy, cz, ag, cA, aU, cB, cC, cD int32
	var cE, cF, cG, cH, aV, cI, cJ, cK, aW, cL, aX, cM, ah, aY, cN, cO int32
	var aZ, cP, S, D, cQ, ai, cR, cS, cT, cU, cV, E, cW, cX, cY, cZ int32
	var c0, g, T, F, a0, a1, c1, c2, c3, c4, c5, c6, c7, a2, c8, aj int32
	var h, c9, da, db, v, dc, U, dd, de, a3, ak, df, dg, dh, a4, al int32
	var V, am, di, a5, dj, dk, a6, dl, a7, i, dm, dn, do, dp, dq, dr int32
	var ds, G, dt, du, dv, an, dw, W, dx, w, H, I, J, dy, dz, dA int32
	var a8, ao, ap, aq, dB, dC, X, dD, dE, dF, a9, ar, as, at, dG, dH int32
	var Y, dI, dJ, dK, au, av, ba, bb, dL, dM, aw, dN, dO, dP, k, l int32
	var n, o, p, dQ, dR, dS, dT, dU, dV, x, dW, dX, dY int32
	y = 0
	bc = m.G1
	if bc == 2 {
		goto i
	}
	c = l0
	K = l1
	z = y
	ax = y
	ay = y
	A = y
j:
	bn = m.G1
	if bn == 2 {
		goto k
	}
	d = y
l:
	bu = m.G1
	if bu == 0 {
		goto m
	}
	t = ax
	e = ay
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	Z = z
	B = t
	j = A
p:
	by = m.G1
	if by == 0 {
		goto q
	}
	ab = Z
r:
	bz = m.G1
	aC = 0
	if base.B2i32(bz == aC)|base.B2i32(d == aC) != 0 {
		goto s
	}
t:
	bB = m.G1
	if bB == 0 {
		goto u
	}
	C = ab
v:
	bC = m.G1
	if bC == 0 {
		goto w
	}
	f = c
	O = B
x:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	ae = O
z:
	cc = m.G1
	if cc == 0 {
		goto A
	}
	Q = C
	u = ae
B:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	aX = Q
D:
	cM = m.G1
	if cM == 0 {
		goto E
	}
	S = aX
	D = j
F:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
	W = S
H:
	dx = m.G1
	if dx == 0 {
		goto I
	}
	w = f
	H = W
	I = u
	J = D
c:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
K:
	dA = m.G1
	if dA == 0 {
		goto L
	}
	a8 = w
	ao = H
	ap = I
	aq = J
M:
	dB = m.G1
	if dB == 0 {
		goto N
	}
	X = a8
O:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
Q:
	dF = m.G1
	if dF == 0 {
		goto R
	}
	a9 = X
	ar = ao
	as = ap
	at = aq
S:
	dG = m.G1
	if dG == 0 {
		goto T
	}
	Y = a9
U:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(d == 6) != 0 {
		goto V
	}
W:
	dK = m.G1
	if dK == 0 {
		goto X
	}
	au = Y
	av = ar
	ba = as
	bb = at
Y:
	dL = m.G1
	if dL == 0 {
		goto Z
	}
	aw = au
aa:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(d == 7) != 0 {
		goto ab
	}
ac:
	dP = m.G1
	if dP == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 24
	bg = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bh
	K = bm
	z = bi
	ax = bj
	ay = bk
	A = bl
	goto j
a:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = p
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = o
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 24
	m.StepsLeft = b
	return 0
k:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	d = bt
	goto l
m:
	bv = m.G0
	az = bv - 16
	m.G0 = az
	t = base.B2i32(c == 0)
	e = az
	goto n
o:
	if t != 0 {
		w = c
		H = z
		I = t
		J = A
		goto c
	}
	if c&3 != 0 {
		w = c
		H = z
		I = t
		J = A
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx&31 != 12 {
		w = c
		H = z
		I = t
		J = A
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = aA & -2
	Z = aB
	B = aB
	j = aA
	goto p
q:
	L = Z
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 17887224 {
		C = L
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(L)+52))
	if aa != 0 {
		L = aa
		goto ae
	}
	ab = aa
	goto r
s:
	m.StepsLeft = b - 1
	Fn2371(m, B, 17887224)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		k = c
		l = ab
		n = B
		o = j
		p = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aD = c + 20
	if j&1 == 0 {
		goto af
	}
	N = aD
ag:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bE&1 == 0 {
		a8 = N
		ao = C
		ap = B
		aq = j
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	f = N
	O = e + 8
	goto x
af:
	bD = *(*int32)(unsafe.Add(a, uint32(aD)))
	N = bD
	goto ag
y:
	ac = 0
	bG = m.G1
	if bG == 2 {
		goto ah
	}
	P = O
	aF = ac
ai:
	bN = m.G1
	if bN == 2 {
		goto aj
	}
	aG = ac
ak:
	bU = m.G1
	if bU == 0 {
		goto al
	}
	q = aF
	aI = ac
am:
	bV = m.G1
	if bV == 0 {
		goto an
	}
ao:
	bX = m.G1
	aJ = 0
	if base.B2i32(bX == aJ)|base.B2i32(aG == aJ) != 0 {
		goto ap
	}
	ad = q
aq:
	b0 = m.G1
	if b0 == 0 {
		goto ar
	}
as:
	aK = ad
at:
	b1 = m.G1
	if b1 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = 1
	cb = m.G1
	if cb == aN {
		k = f
		l = C
		n = O
		o = j
		p = aN
		goto a
	}
	ae = aM
	goto z
ah:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 8
	bK = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(aE)))
	bM = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	P = bL
	aF = bM
	goto ai
av:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = P
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = q
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	aM = 0
	goto e
aj:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aG = bT
	goto ak
al:
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	q = aH
	aI = base.B2i32(aH == 0)
	goto am
an:
	if aI != 0 {
		goto f
	}
	if q&3 != 0 {
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if bW&31 == 5 {
		aK = q
		goto at
	}
f:
	goto ao
ap:
	m.StepsLeft = b - 1
	bY = Fn4447(m, q, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto av
	}
	ad = bY
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(P))) = ad
	goto as
au:
	aM = aK
	goto e
A:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cd&64 != 0 {
		a9 = f
		ar = C
		as = ae
		at = j
		goto S
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ce
	Q = e + 12
	u = f + 20
	goto B
C:
	af = 0
	cg = m.G1
	if cg == 2 {
		goto aw
	}
	R = Q
	aP = af
ax:
	cn = m.G1
	if cn == 2 {
		goto ay
	}
	aQ = af
az:
	cu = m.G1
	if cu == 0 {
		goto aA
	}
	r = aP
	aS = af
aB:
	cv = m.G1
	if cv == 0 {
		goto aC
	}
aD:
	cx = m.G1
	aT = 0
	if base.B2i32(cx == aT)|base.B2i32(aQ == aT) != 0 {
		goto aE
	}
	ag = r
aF:
	cA = m.G1
	if cA == 0 {
		goto aG
	}
aH:
	aU = ag
aI:
	cB = m.G1
	if cB == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cL = m.G1
	if cL == 1 {
		k = f
		l = Q
		n = u
		o = j
		p = 2
		goto a
	}
	aX = aW
	goto D
aw:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 8
	ck = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(aO)))
	cm = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	R = cl
	aP = cm
	goto ax
aK:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = R
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = r
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	aW = 0
	goto g
ay:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aQ = ct
	goto az
aA:
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	r = aR
	aS = base.B2i32(aR == 0)
	goto aB
aC:
	if aS != 0 {
		goto h
	}
	if r&3 != 0 {
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if cw&31 == 5 {
		aU = r
		goto aI
	}
h:
	goto aD
aE:
	m.StepsLeft = b - 1
	cy = Fn4447(m, r, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto aK
	}
	ag = cy
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(R))) = ag
	goto aH
aJ:
	aW = aU
	goto g
E:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aY = ah + 16
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if cN&32 != 0 {
		goto aL
	}
	aZ = aY
aM:
	cP = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	S = cP
	D = aZ
	goto F
aL:
	cO = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = cO
	goto aM
G:
	ai = 0
	cR = m.G1
	if cR == 2 {
		goto aN
	}
	g = u
	T = D
	F = S
	a0 = ai
	a1 = ai
aO:
	c1 = m.G1
	if c1 == 2 {
		goto aP
	}
	a2 = ai
aQ:
	c8 = m.G1
	if c8 == 0 {
		goto aR
	}
	aj = a0
	h = a1
aS:
	c9 = m.G1
	if c9 == 0 {
		goto aT
	}
	al = T
	V = aj
	am = h
aU:
	di = m.G1
	a5 = 0
	if base.B2i32(di == a5)|base.B2i32(a2 == a5) != 0 {
		goto aV
	}
	a6 = g
aW:
	dl = m.G1
	if dl == 0 {
		goto aX
	}
	a7 = am
aY:
	i = a7
b:
	dm = m.G1
	if dm == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dw = m.G1
	if dw == 1 {
		k = f
		l = S
		n = u
		o = D
		p = 3
		goto a
	}
	W = an
	goto H
aN:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 20
	cV = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(E)))
	cX = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(E)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	g = cW
	T = c0
	F = cX
	a0 = cY
	a1 = cZ
	goto aO
a0:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = am
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 20
	an = 0
	goto d
aP:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a2 = c7
	goto aQ
aR:
	aj = base.B2i32(g == 0)
	h = -2
	goto aS
aT:
	if aj != 0 {
		i = h
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if da == 0 {
		i = h
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if db == 0 {
		i = h
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if v == 0 {
		i = h
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(v)))
	if dc != g {
		i = h
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if 31 < uint32(U-16180) {
		i = h
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if dd != 0 {
		goto a1
	}
	de = base.B2i32(U != 16190)
	if U != 16190 {
		a4 = de
		goto a2
	}
a3:
	a3 = -3
	ak = 0
	m.StepsLeft = b - 1
	df = Fn1222(m, ak, ak, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dg = Fn1222(m, df, T, F)
	a = m.M
	b = m.StepsLeft
	dh = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if dg != dh {
		i = a3
		goto b
	}
	a4 = a3
a2:
	al = T + F
	V = v
	am = a4
	goto aU
a1:
	if U == 16190 {
		goto a3
	}
	i = h
	goto b
aV:
	m.StepsLeft = b - 1
	dj = Fn1238(m, g, al, F)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto a0
	}
	a6 = dj
	goto aW
aX:
	if a6 == 0 {
		*(*int32)(unsafe.Add(a, uint32(V)+16)) = 1
		a7 = 0
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 16210
	an = -4
	goto d
aZ:
	an = i
	goto d
I:
	if W != 0 {
		au = f
		av = W
		ba = u
		bb = D
		goto Y
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return K
J:
	m.StepsLeft = b - 1
	Fn2372(m, w, 16834528)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		k = w
		l = H
		n = I
		o = J
		p = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	dC = *(*int32)(unsafe.Add(a, _consts[24]))
	X = dC
	goto O
P:
	m.StepsLeft = b - 1
	Fn2345(m, X, 16780507, 0)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		k = X
		l = ao
		n = ap
		o = aq
		p = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dH = *(*int32)(unsafe.Add(a, _consts[25]))
	Y = dH
	goto U
V:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16798448, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		k = Y
		l = ar
		n = as
		o = at
		p = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	dM = *(*int32)(unsafe.Add(a, uint32(au)+44))
	aw = dM
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1343(m, av, aw)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		k = aw
		l = av
		n = ba
		o = bb
		p = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cn, co, cp, cq, cr, g, cs, ct, cu, cv, cw, cx, cy, cz, q int32
	var P, Q, a3, R, am, an, S, cA, cB, cC, cD, cE, cF, cG, i, cH int32
	var cI, a4, c, cJ, a5, T, cK, cL, cM, cN, cO, ao, cP, cQ, cR, d int32
	var F, a6, cS, cT, cU, cV, cW, cX, cY, G, cZ, r, c0, c1, a7, a8 int32
	var a9, s, t, c2, ap, ba, c3, bb, c4, c5, c6, bc, c7, H, bd, I int32
	var J, c8, be, c9, da, bf, aq, ar, db, dc, U, dd, de, df, bg, bh int32
	var bi, dg, dh, as, di, dj, dk, V, W, X, Y, dl, dm, dn, do, dp int32
	var dq, at, dr, ds, dt, bj, du, e, dv, Z, dw, bk, bl, bm, j, bn int32
	var au, k, l, dx, av, n, aa, dy, bo, bp, bq, aw, ax, dz, ay, dA int32
	var dB, dC, dD, dE, az, dF, dG, dH, f, br, aA, dI, dJ, dK, dL, dM int32
	var dN, dO, aB, dP, dQ, bs, bt, dR, aC, aD, dS, bu, aE, dT, dU, o int32
	var dV, aF, dW, dX, dY, dZ, bv, d0, bw, bx, d1, by, bz, bA, d2, d3 int32
	var d4, d5, d6, d7, aG, d8, d9, ea, aH, bB, eb, aI, ec, aJ, bC, ed int32
	var bD, K, ab, ee, bE, ac, bF, u, aK, aL, ef, bG, eg, eh, ei, ej int32
	var ek, bH, el, em, ad, bI, en, aM, eo, ep, eq, er, es, et, eu, ev int32
	var bJ, ew, ex, aN, ey, bK, ez, eA, aO, eB, eC, eD, eE, eF, eG, bL int32
	var eH, eI, eJ, bM, eK, ae, eL, eM, af, eN, eO, eP, eQ, eR, eS, aP int32
	var eT, eU, eV, ag, aQ, aR, eW, eX, eY, eZ, e0, e1, e2, e3, bN, bO int32
	var e4, e5, bP, e6, e7, e8, e9, fa, fb, fc, aS, fd, fe, ff, bQ, fg int32
	var aT, fh, v, aU, aV, fi, bR, fj, bS, bT, fk, bU, fl, ah, L, ai int32
	var N, fm, fn, fo, fp, fq, bV, bW, bX, aW, aj, bY, bZ, aX, O, aY int32
	var fr, b0, b1, b2, b3, b4, b5, aZ, b6, b7, fs, a0, b8, b9, ca, a1 int32
	var cb, ft, cc, fu, fv, fw, fx, fy, cd, fz, fA, ak, ce, fB, fC, fD int32
	var fE, fF, fG, fH, cf, fI, fJ, al, fK, cg, a2, fL, fM, w, fN, ch int32
	var fO, ci, fP, fQ, fR, fS, fT, fU, cj, fV, fW, fX, ck, fY, cl, cm int32
	var fZ, x, y, z, A, B, C, D, E, f0, f1, f2, f3, f4, f5, h int32
	var f6, f7, f8 int32
	p = 0
	cn = m.G1
	if cn == 2 {
		goto o
	}
	q = l0
	P = l1
	Q = l2
	a3 = p
	R = p
	am = p
	an = p
	S = p
p:
	cA = m.G1
	if cA == 2 {
		goto q
	}
	i = p
r:
	cH = m.G1
	if cH == 0 {
		goto s
	}
	c = a3
t:
	cJ = m.G1
	a5 = 0
	if base.B2i32(cJ == a5)|base.B2i32(i == a5) != 0 {
		goto u
	}
	e = an
v:
	dv = m.G1
	if dv != 0 {
		goto w
	}
	Z = base.B2i32(0 < q)
x:
	dw = m.G1
	if dw == 0 {
		goto y
	}
	bk = am
	bl = S
z:
	bm = q
	j = P
	bn = Z
	au = R
	k = bk
	l = bl
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = m.G1
	if dx == 0 {
		goto B
	}
	n = bm
	aa = bn
C:
	dy = m.G1
	if dy == 0 {
		goto D
	}
	ax = aa
E:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
	aI = n
G:
	ec = m.G1
	if ec == 0 {
		goto H
	}
I:
	aJ = aI
	bC = ax
J:
	ed = m.G1
	if ed == 0 {
		goto K
	}
	K = bC
	ab = au
L:
	ee = m.G1
	if ee == 0 {
		goto M
	}
	u = aJ
	aK = K
	aL = ab
N:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(i == 2) != 0 {
		goto O
	}
	ae = aK
P:
	eL = m.G1
	if eL == 0 {
		goto Q
	}
	af = aL
R:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(i == 3) != 0 {
		goto S
	}
	aT = u
T:
	fh = m.G1
	if fh == 0 {
		goto U
	}
V:
	v = aT
	aU = ae
	aV = af
f:
	fi = m.G1
	if fi == 0 {
		goto W
	}
	ah = v
	L = j
	ai = aU
	N = aV
X:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(i == 4) != 0 {
		goto Y
	}
Z:
	fo = m.G1
	if fo == 0 {
		goto aa
	}
	bZ = ah
	aX = ai
	O = k
	aY = l
ab:
	fr = m.G1
	if fr == 0 {
		goto ac
	}
	b1 = bZ
ad:
	b2 = b1
	b3 = L
	b4 = aX
	b5 = N
	aZ = O
	b6 = aY
ae:
	b7 = 1
	fs = m.G1
	if fs == 0 {
		cm = aZ<<(uint(b7)%32) | b7
		goto af
	}
	a0 = b2
	b8 = b3
	b9 = b4
	ca = b5
	a1 = aZ
	cb = b6
ag:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(i == 5) != 0 {
		goto ah
	}
	cl = a0
ai:
	cm = cl
af:
	fZ = m.G1
	if fZ == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 32
	cr = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	ct = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = cs
	P = cz
	Q = ct
	a3 = cu
	R = cv
	am = cw
	an = cx
	S = cy
	goto p
a:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = E
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = D
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 32
	m.StepsLeft = b
	return 0
q:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	i = cG
	goto r
s:
	cI = m.G0
	a4 = cI - 16
	m.G0 = a4
	c = a4
	goto t
u:
	T = 0
	cK = m.G1
	if cK == 2 {
		goto ak
	}
	d = Q
	F = T
	a6 = T
al:
	cS = m.G1
	if cS == 2 {
		goto am
	}
	G = T
an:
	cZ = m.G1
	if cZ != 0 {
		goto ao
	}
	r = base.B2i32(d == 0)
ap:
	c0 = m.G1
	if c0 == 0 {
		goto aq
	}
	a9 = T
	s = F
	t = r
ar:
	c2 = m.G1
	if c2 == 0 {
		goto as
	}
at:
	c3 = m.G1
	bb = 0
	if base.B2i32(c3 == bb)|base.B2i32(G == bb) != 0 {
		goto au
	}
av:
	c5 = m.G1
	if c5 == 0 {
		goto aw
	}
ax:
	c6 = m.G1
	if c6 == 0 {
		goto ay
	}
	I = s
	J = t
c:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(G == 1) != 0 {
		goto az
	}
aA:
	da = m.G1
	if da == 0 {
		goto aB
	}
	bf = d
	aq = I
	ar = J
aC:
	db = m.G1
	if db == 0 {
		goto aD
	}
	U = bf
aE:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(G == 2) != 0 {
		goto aF
	}
aG:
	df = m.G1
	if df == 0 {
		goto aH
	}
	bg = U
	bh = aq
	bi = ar
aI:
	dg = m.G1
	if dg == 0 {
		goto aJ
	}
	as = bg
aK:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(G == 3) != 0 {
		goto aL
	}
aM:
	dk = m.G1
	if dk == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	du = m.G1
	if du == 1 {
		x = q
		y = P
		z = Q
		A = R
		B = am
		C = an
		D = S
		E = 0
		goto a
	}
	e = bj
	goto v
ak:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(ao)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	d = cP
	F = cR
	a6 = cQ
	goto al
b:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = Y
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(at))) = V
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = W
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 12
	bj = 0
	goto g
am:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	G = cY
	goto an
ao:
	r = a6
	goto ap
aq:
	if r != 0 {
		I = F
		J = r
		goto c
	}
	if d&3 != 0 {
		I = F
		J = r
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c1&31 != 12 {
		I = F
		J = r
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = a7 & -2
	a9 = a8
	s = a7
	t = a8
	goto ar
as:
	ap = a9
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 17887312 {
		goto ax
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	if ba != 0 {
		ap = ba
		goto aO
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn2371(m, t, 17887312)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		V = d
		W = s
		X = t
		Y = 0
		goto b
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bc = d + 20
	if s&1 == 0 {
		goto aP
	}
	H = bc
aQ:
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if bd&1 == 0 {
		bf = H
		aq = s
		ar = t
		goto aC
	}
	if bd&64 != 0 {
		bg = H
		bh = s
		bi = t
		goto aI
	}
	bj = H
	goto g
aP:
	c7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	H = c7
	goto aQ
az:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16861593)
	a = m.M
	b = m.StepsLeft
	be = 1
	c9 = m.G1
	if c9 == be {
		V = d
		W = I
		X = J
		Y = be
		goto b
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	dc = *(*int32)(unsafe.Add(a, _consts[26]))
	U = dc
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn2345(m, U, 16834585, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		V = U
		W = aq
		X = ar
		Y = 2
		goto b
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	dh = *(*int32)(unsafe.Add(a, _consts[25]))
	as = dh
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn2345(m, as, 16798448, 0)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		V = as
		W = bh
		X = bi
		Y = 3
		goto b
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Z = Q
	goto x
y:
	if Z != 0 {
		bk = 0
		bl = q + 1
		goto z
	}
	b2 = q
	b3 = P
	b4 = Z
	b5 = R
	aZ = 0
	b6 = S
	goto ae
B:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	n = av
	aa = base.B2i32(av == 0)
	goto C
D:
	if aa != 0 {
		aw = aa
		goto h
	}
	bo = n & 3
	if bo != 0 {
		aw = bo
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	bq = base.B2i32(bp&31 == 5)
	if bp&31 == 5 {
		aJ = n
		bC = bq
		goto J
	}
	aw = bq
h:
	ax = aw
	goto E
F:
	ay = 0
	dA = m.G1
	if dA == 2 {
		goto aR
	}
	f = n
	br = ay
	aA = ay
aS:
	dI = m.G1
	if dI == 2 {
		goto aT
	}
	aB = ay
aU:
	dP = m.G1
	if dP == 0 {
		goto aV
	}
	aD = br
aW:
	dS = m.G1
	bu = 0
	if base.B2i32(dS == bu)|base.B2i32(aB == bu) != 0 {
		goto aX
	}
	o = aD
aY:
	dV = m.G1
	if dV != 0 {
		goto aZ
	}
	aF = base.B2i32(o == 0)
a0:
	dW = m.G1
	if dW == 0 {
		goto a1
	}
a2:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(aB == 1) != 0 {
		goto a3
	}
	bw = o
a4:
	bx = bw
a5:
	d1 = m.G1
	if d1 == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bB = 1
	eb = m.G1
	if eb == bB {
		x = n
		y = j
		z = ax
		A = au
		B = k
		C = e
		D = l
		E = bB
		goto a
	}
	aI = aH
	goto G
aR:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 12
	dE = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(az)))
	dG = *(*int32)(unsafe.Add(a, uint32(az)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(az)+4))
	f = dF
	br = dH
	aA = dG
	goto aS
i:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bA
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = f
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bz
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 12
	aH = 0
	goto d
aT:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aB = dO
	goto aU
aV:
	dQ = base.B2i32(f == 0)
	if f == 0 {
		aC = dQ
		goto e
	}
	bs = f & 3
	if bs != 0 {
		aC = bs
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	dR = base.B2i32(bt&31 != 5)
	if bt&31 != 5 {
		aC = dR
		goto e
	}
	aH = f
	goto d
e:
	aD = aC
	goto aW
aX:
	aE = 0
	m.StepsLeft = b - 1
	dT = Fn6978(m, f, 3473, aE, aE)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		by = aD
		bz = aA
		bA = aE
		goto i
	}
	o = dT
	goto aY
aZ:
	aF = aA
	goto a0
a1:
	if aF != 0 {
		goto j
	}
	if o&3 != 0 {
		goto j
	}
	dX = *(*int32)(unsafe.Add(a, uint32(o)))
	if dX&31 == 5 {
		bx = o
		goto a5
	}
j:
	goto a2
a3:
	m.StepsLeft = b - 1
	dZ = Fn4425(m, f)
	a = m.M
	b = m.StepsLeft
	bv = 1
	d0 = m.G1
	if d0 == bv {
		by = o
		bz = aF
		bA = bv
		goto i
	}
	bw = dZ
	goto a4
a6:
	aH = bx
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI
	goto I
K:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+136))
	K = bD
	ab = base.B2i32(bD == 0)
	goto L
M:
	if ab != 0 {
		v = aJ
		aU = K
		aV = ab
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, _consts[27]))
	bF = base.B2i32(ac == K)
	if ac == K {
		v = bE
		aU = bF
		aV = ac
		goto f
	}
	u = bE
	aK = bF
	aL = ac
	goto N
O:
	bG = 0
	eg = m.G1
	if eg == 2 {
		goto a7
	}
	ad = u
	bI = bG
a8:
	en = m.G1
	if en != 0 {
		goto a9
	}
	aM = 0
ba:
	eo = m.G1
	ep = m.G1
	if ep == 2 {
		goto bb
	}
	bJ = bG
bc:
	if base.B2i32(eo == 0)|base.B2i32(bJ == 0) != 0 {
		goto bd
	}
	aN = ad
be:
	ey = m.G1
	if ey == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eK = m.G1
	if eK == 1 {
		x = u
		y = j
		z = aK
		A = aL
		B = k
		C = e
		D = l
		E = 2
		goto a
	}
	ae = bM
	goto P
bg:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ad
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aM
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 8
	bM = 0
	goto k
a7:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 8
	ek = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(bH)))
	em = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	ad = el
	bI = em
	goto a8
a9:
	aM = bI
	goto ba
bb:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bJ = ev
	goto bc
bd:
	m.StepsLeft = b - 1
	ew = Fn1919(m, ad)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		goto bg
	}
	aN = ew
	goto be
bf:
	if aN < 0 {
		aO = aM
		goto l
	}
	bK = aN & 16777215
	ez = *(*int32)(unsafe.Add(a, _consts[28]))
	if ez <= bK {
		aO = 0
		goto l
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bK<<4)+uint32(_consts[29])))
	aO = eA
l:
	bM = aO
	goto k
Q:
	eM = *(*int32)(unsafe.Add(a, uint32(e)+136))
	af = eM
	goto R
S:
	eO = m.G1
	if eO == 2 {
		goto bh
	}
	ag = u
	aQ = ae
	aR = af
bi:
	eW = m.G1
	eX = m.G1
	if eX == 2 {
		goto bj
	}
	bN = 0
bk:
	if base.B2i32(eW == 0)|base.B2i32(bN == 0) != 0 {
		goto bl
	}
	bP = ag
bm:
	e6 = m.G1
	if e6 == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fg = m.G1
	if fg == 1 {
		x = u
		y = j
		z = ae
		A = af
		B = k
		C = e
		D = l
		E = 3
		goto a
	}
	aT = bQ
	goto T
bh:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 12
	eS = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(aP)))
	eU = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ag = eT
	aQ = eU
	aR = eV
	goto bi
bo:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bO
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ag
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aR
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 12
	bQ = 0
	goto m
bj:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	bN = e3
	goto bk
bl:
	bO = 0
	m.StepsLeft = b - 1
	e4 = Fn5910(m, ag, aQ, aR, bO, 2)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		goto bo
	}
	bP = e4
	goto bm
bn:
	bQ = bP
	goto m
U:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	goto V
W:
	bR = v + 16
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	bS = 0
	bT = base.B2i32(fj&32 == bS)
	if bT == bS {
		goto bp
	}
	bU = bR
bq:
	fl = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ah = fl
	L = j + 4
	ai = bU
	N = bT
	goto X
bp:
	fk = *(*int32)(unsafe.Add(a, uint32(bR)))
	bU = fk
	goto bq
Y:
	m.StepsLeft = b - 1
	Fn1367(m, e, ai, ah)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		x = ah
		y = L
		z = ai
		A = N
		B = k
		C = e
		D = l
		E = 4
		goto a
	}
	goto Z
aa:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	bV = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = fq + k
	aW = 1
	aj = l - aW
	bY = base.B2i32(uint32(aW) < uint32(aj))
	if uint32(aW) < uint32(aj) {
		bm = bY
		j = L
		bn = bW
		au = N
		k = bX
		l = aj
		goto A
	}
	bZ = bY
	aX = bW
	O = bX
	aY = aj
	goto ab
ac:
	b0 = base.B2i32(1073741823 < uint32(O))
	if 1073741823 < uint32(O) {
		a0 = b0
		b8 = L
		b9 = aX
		ca = N
		a1 = O
		cb = aY
		goto ag
	}
	b1 = b0
	goto ad
ah:
	cc = 0
	fu = m.G1
	if fu == 2 {
		goto br
	}
	ak = a1
	ce = cc
bs:
	fB = m.G1
	if fB == 2 {
		goto bt
	}
	cf = cc
bu:
	fI = m.G1
	if fI == 0 {
		goto bv
	}
	al = ce
bw:
	fK = m.G1
	cg = 0
	if base.B2i32(fK == cg)|base.B2i32(cf == cg) != 0 {
		goto bx
	}
	w = al
by:
	fN = m.G1
	if fN == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fY = m.G1
	if fY == 1 {
		x = a0
		y = b8
		z = b9
		A = ca
		B = a1
		C = e
		D = cb
		E = 5
		goto a
	}
	cl = ck
	goto ai
br:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 8
	fy = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(cd)))
	fA = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ak = fz
	ce = fA
	goto bs
bA:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = 0
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ak
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = al
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 8
	ck = 0
	goto n
bt:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	cf = fH
	goto bu
bv:
	fJ = *(*int32)(unsafe.Add(a, _consts[22]))
	al = fJ
	goto bw
bx:
	a2 = 1
	m.StepsLeft = b - 1
	fL = Fn1604(m, al, a2, a2)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == a2 {
		goto bA
	}
	w = fL
	goto by
bz:
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	if ch&16384 != 0 {
		goto bB
	}
	fO = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = ak
	ci = 1
bC:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = ci
	ck = w
	goto n
bB:
	*(*int32)(unsafe.Add(a, uint32(w))) = ch&-16744449 | 32768
	ci = ak
	goto bC
aj:
	m.G0 = c + 16
	m.StepsLeft = b
	return cm
}
func Fn1427(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, au, av, aw, ax, ay, f, az, aA, aB, aC, aD, aE, b, d, P int32
	var Q, R, S, aF, aG, aH, aI, aJ, aK, aL, l, aM, T, z, U, aN int32
	var A, V, aO, aP, W, X, n, g, h, o, aQ, p, aR, Y, aS, Z int32
	var aT, aU, k, aV, q, r, B, aW, aa, aX, ab, aY, aZ, s, t, u int32
	var a0, a1, ac, a2, C, a3, ad, ae, af, a4, ag, D, ah, a5, v, w int32
	var a6, e, ai, aj, E, ak, x, F, al, am, an, a7, ao, a8, a9, ba int32
	var bb, bc, ap, bd, be, G, aq, bf, bg, bh, bi, bj, bk, bl, ar, bm int32
	var bn, y, bo, H, I, bp, as, bq, br, bs, bt, bu, bv, bw, bx, at int32
	var by, bz, bA, bB, bC, J, K, L, N, O, bD, bE, bF, bG, bH, bI int32
	var i, bJ, bK, bL int32
	j = 0
	au = m.G1
	if au == 2 {
		goto g
	}
	b = l0
	d = l1
	P = j
	Q = j
	R = j
	S = j
h:
	aF = m.G1
	if aF == 2 {
		goto i
	}
	l = j
j:
	aM = m.G1
	if aM == 0 {
		goto k
	}
	n = P
	g = Q
	h = R
	o = S
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
	p = n
n:
	aR = m.G1
	if p != 0 {
		goto o
	}
	Y = 1
p:
	if Y != 0 {
		goto q
	}
	aa = g
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	s = p
	t = aa
	u = h
t:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	C = u
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
x:
	ad = s
	ae = t
	af = C
y:
	a4 = m.G1
	if a4 == 0 {
		goto z
	}
	ag = ad
	D = ae
	ah = af
A:
	a5 = m.G1
	if a5 == 0 {
		goto B
	}
	F = d
	al = ag
	am = D
	an = ah
C:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(l == 2) != 0 {
		goto D
	}
E:
	bC = m.G1
	if bC == 0 {
		goto F
	}
	m.StepsLeft = c
	return
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = az
	d = aE
	P = aA
	Q = aC
	R = aB
	S = aD
	goto h
b:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = O
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 24
	m.StepsLeft = c
	return
i:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	l = aL
	goto j
k:
	T = b & 3
	if b == 0 {
		goto a
	}
	if T != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z&31 != 26 {
		goto a
	}
	if z&127002 == 53274 {
		goto a
	}
	if z&131072 != 0 {
		goto G
	}
	U = 1610612736
H:
	A = U
I:
	V = 66584576
	if A&V != V {
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO+16))))
	W = aP - 12
K:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	n = base.B2i32(d <= int32(uint32(W)>>2))
	g = X & 8192
	h = X
	o = T
	goto l
a:
	aN = *(*int32)(unsafe.Add(a, uint32(b+8)))
	A = aN
	goto I
G:
	U = 1879048193
	goto H
J:
	W = int32(uint32(A)>>17) & 508
	goto K
m:
	if n != 0 {
		ag = n
		D = g
		ah = h
		goto A
	}
	p = base.B2i32(g == 0)
	goto n
o:
	Y = aR
	goto p
q:
	aS = m.G1
	Z = 0
	if base.B2i32(aS == Z)|base.B2i32(l == Z) != 0 {
		goto L
	}
	k = g
M:
	aV = m.G1
	if aV == 0 {
		goto N
	}
	aa = k
	goto r
L:
	m.StepsLeft = c - 1
	aT = Fn2889(m, d, 4)
	a = m.M
	c = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		J = d
		K = p
		L = g
		N = h
		O = 0
		goto b
	}
	k = aT
	goto M
N:
	q = int32(uint32(h)>>15) & 127
	if q == 0 {
		B = h
		goto c
	}
	r = q << 2
	if r == 0 {
		B = r
		goto c
	}
	base.MemoryCopy(m, k, b+12, r)
	B = r
c:
	if b == 0 {
		goto d
	}
	if o != 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW & -4169729
d:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = k
	ad = q
	ae = k
	af = B
	goto y
s:
	ab = b + 20
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	s = ab
	t = aZ
	u = aY
	goto t
u:
	m.StepsLeft = c - 1
	a1 = Fn2965(m, u, d, 4, t)
	a = m.M
	c = m.StepsLeft
	ac = 1
	a2 = m.G1
	if a2 == ac {
		J = d
		K = s
		L = t
		N = u
		O = ac
		goto b
	}
	C = a1
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(s))) = C
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	m.StepsLeft = c
	return
B:
	if D == 0 {
		goto O
	}
P:
	m.StepsLeft = c
	return
Q:
	F = e
	al = w
	am = a6
	an = v
	goto C
O:
	v = b + 12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	a6 = base.B2i32(w < d)
	if w < d {
		goto R
	}
	e = d
S:
	if 1073741824 <= uint32(e) {
		goto Q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if e == 0 {
		goto e
	}
	aj = e << 2
	if aj == 0 {
		goto e
	}
	base.MemoryCopy(m, v, ai, aj)
e:
	m.StepsLeft = c - 1
	Fn2967(m, ai)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if b == 0 {
		x = E
		goto f
	}
	if o != 0 {
		x = E
		goto f
	}
	ak = E | 8192
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	x = ak
f:
	if x&8192 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	goto P
R:
	e = w
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(b))) = x&-4161537 | e<<15
	m.StepsLeft = c
	return
D:
	ao = 0
	a8 = m.G1
	if a8 == 2 {
		goto U
	}
	G = 4
	aq = ao
V:
	bf = m.G1
	if bf == 2 {
		goto W
	}
	ar = ao
X:
	bm = m.G1
	if bm == 0 {
		goto Y
	}
	H = G
	I = aq
Z:
	bp = m.G1
	as = 0
	if base.B2i32(bp == as)|base.B2i32(ar == as) != 0 {
		goto aa
	}
ab:
	br = m.G1
	if br == 0 {
		goto ac
	}
ad:
	bB = m.G1
	if bB == 1 {
		J = F
		K = al
		L = am
		N = an
		O = 2
		goto b
	}
	goto E
U:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 8
	bc = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(ap)))
	be = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	G = bd
	aq = be
	goto V
ae:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(at))) = H
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = I
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 8
	goto ad
W:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ar = bl
	goto X
Y:
	bn = m.G0
	y = bn - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y))) = G
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = F
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	H = bo
	I = y
	goto Z
aa:
	m.StepsLeft = c - 1
	Fn2345(m, H, 16929902, I)
	a = m.M
	c = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto ae
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, cl, cm, cn, co, cp, y, cq, cr, cs, ct, cu, cv, cw, ap, bl int32
	var P, i, Q, R, j, cx, cy, cz, cA, cB, cC, cD, h, cE, cF, aq int32
	var bm, cG, bn, bo, cH, cI, cJ, cK, cL, aN, cM, cN, cO, ar, aO, bp int32
	var cP, cQ, cR, cS, cT, cU, cV, bq, cW, cX, aP, cY, br, cZ, c0, bs int32
	var c1, c2, c3, c4, c5, c6, c7, aQ, c8, c9, da, bt, db, aR, dc, c int32
	var dd, d, de, S, df, dg, dh, di, dj, T, dk, dl, dm, dn, do, as int32
	var bu, bv, bw, bx, dp, dq, dr, ds, dt, du, dv, at, dw, dx, by, bz int32
	var bA, aS, dy, dz, U, V, W, au, dA, bB, av, dB, bC, dC, dD, X int32
	var dE, bD, I, bE, dF, bF, aw, dG, dH, bG, dI, J, dJ, aT, dK, bH int32
	var dL, dM, aU, dN, dO, bI, dP, aV, aW, aX, aY, dQ, dR, dS, dT, dU int32
	var dV, Y, dW, dX, dY, bJ, bK, dZ, ax, d0, bL, d1, d2, e, d3, bM int32
	var Z, aa, d4, d5, d6, aZ, d7, ay, ab, d8, a0, d9, ea, eb, ec, ed int32
	var a1, ee, ef, eg, az, aA, ac, eh, ei, ej, ek, el, em, en, v, eo int32
	var bN, a2, ep, eq, aB, er, es, bO, et, f, eu, ev, ad, ew, bP, ex int32
	var ey, ez, bQ, K, eA, eB, a3, eC, bR, bS, aC, eD, eE, eF, aD, eG int32
	var ae, a4, eH, eI, eJ, af, eK, eL, a5, eM, eN, eO, a6, eP, bT, bU int32
	var bV, eQ, eR, eS, bW, aE, eT, z, A, B, C, eU, eV, eW, eX, eY int32
	var eZ, a7, e0, e1, e2, bX, e3, L, e4, e5, e6, e7, e8, e9, bY, fa int32
	var fb, a8, aF, fc, fd, fe, ff, fg, fh, fi, a9, fj, bZ, fk, fl, ba int32
	var fm, fn, b0, fo, b1, b2, fp, fq, fr, fs, ft, fu, b3, fv, fw, fx int32
	var fy, fz, fA, fB, b4, fC, b5, b6, w, k, bb, u, fD, b7, fE, fF int32
	var b8, fG, aG, fH, bc, fI, fJ, fK, fL, fM, bd, fN, fO, fP, aH, aI int32
	var ag, fQ, fR, fS, fT, fU, fV, fW, x, fX, b9, be, fY, fZ, aJ, f0 int32
	var f1, ca, f2, g, f3, f4, ah, f5, cb, f6, f7, f8, cc, N, f9, ga int32
	var bf, gb, cd, ce, aK, gc, gd, ge, aL, gf, ai, bg, gg, gh, gi, aj int32
	var gj, gk, bh, gl, gm, gn, bi, gp, cf, cg, ch, gq, gr, gs, ci, aM int32
	var gt, D, E, F, G, gu, gv, gw, gx, gy, gz, bj, gA, gB, gC, cj int32
	var gD, ak, gE, gF, gG, gH, gI, gJ, bk, gK, al, am, an, ao, gL, ck int32
	var gM, gN, gO, l, n, o, p, q, r, s, t, gP, gQ, gR, gS, gT int32
	var gU, H, gV, gW, gX int32
	_, _, _ = fn, gF, gM
	O = 0
	cl = m.G1
	if cl == 2 {
		goto n
	}
	ap = l0
	bl = l1
	P = l2
	i = O
	Q = O
	R = O
	j = O
o:
	cx = m.G1
	if cx == 2 {
		goto p
	}
	h = O
q:
	cE = m.G1
	cF = m.G1
	if cF != 0 {
		goto r
	}
	aq = base.B2i32(P == 0)
s:
	if aq != 0 {
		goto t
	}
	bm = 1
u:
	if bm != 0 {
		goto v
	}
	c = ap
w:
	dd = m.G1
	if dd != 0 {
		goto x
	}
	d = c + 12
y:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	ax = P
A:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
	e = R
C:
	d3 = m.G1
	if d3 == 0 {
		goto D
	}
	Z = ax
	aa = Q
E:
	d4 = m.G1
	if d4 == 0 {
		goto F
	}
	ay = Z
	ab = aa
G:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	L = ay
I:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
	b4 = L
M:
	fC = m.G1
	if fC == 0 {
		goto N
	}
	b5 = b4
	b6 = ab
	w = j
O:
	k = b5
	bb = i
	u = b6
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = m.G1
	if fD == 0 {
		goto Q
	}
	aG = bb
R:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(h == 6) != 0 {
		goto S
	}
	ak = aG
T:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(h == 7) != 0 {
		goto U
	}
V:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(h == 8) != 0 {
		goto W
	}
	bk = ak
X:
	gK = m.G1
	if gK == 0 {
		goto Y
	}
	al = k
	am = bk
	an = u
	ao = w
d:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(h == 9) != 0 {
		goto Z
	}
aa:
	gO = m.G1
	if gO == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 28
	cp = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(y)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(y)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ap = cq
	bl = cw
	P = cr
	i = cs
	Q = ct
	R = cu
	j = cv
	goto o
a:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = t
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = s
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 28
	m.StepsLeft = b
	return 0
p:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	h = cD
	goto q
r:
	aq = bl
	goto s
t:
	bm = cE
	goto u
v:
	cG = m.G1
	bn = 0
	if base.B2i32(cG == bn)|base.B2i32(h == bn) != 0 {
		goto ac
	}
	aR = ap
ad:
	dc = m.G1
	if dc == 0 {
		goto ae
	}
	c = aR
	goto w
ac:
	bo = 0
	cH = m.G1
	if cH == 2 {
		goto af
	}
	ar = 16890490
	aO = 5
	bp = bo
ag:
	cP = m.G1
	if cP == 2 {
		goto ah
	}
	bq = bo
ai:
	cW = m.G1
	if cW == 0 {
		goto aj
	}
	aP = bp
ak:
	cY = m.G1
	br = 0
	if base.B2i32(cY == br)|base.B2i32(bq == br) != 0 {
		goto al
	}
	bs = ar
am:
	c1 = m.G1
	if c1 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	db = m.G1
	if db == 1 {
		l = ap
		n = aq
		o = P
		p = i
		q = Q
		r = R
		s = j
		t = 0
		goto a
	}
	aR = bt
	goto ad
af:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 12
	cL = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aN)))
	cN = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ar = cM
	aO = cN
	bp = cO
	goto ag
ao:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ar
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aP
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 12
	bt = 0
	goto h
ah:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	bq = cV
	goto ai
aj:
	cX = *(*int32)(unsafe.Add(a, _consts[3]))
	aP = cX
	goto ak
al:
	m.StepsLeft = b - 1
	cZ = Fn5906(m, aP, ar, aO, 2)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto ao
	}
	bs = cZ
	goto am
an:
	bt = bs
	goto h
ae:
	m.StepsLeft = b
	return aR
x:
	d = aq
	goto y
z:
	S = 0
	df = m.G1
	if df == 2 {
		goto ap
	}
	as = 1
	bu = S
	bv = S
	bw = S
	bx = S
aq:
	dp = m.G1
	if dp == 2 {
		goto ar
	}
	at = S
as:
	dw = m.G1
	if dw == 0 {
		goto at
	}
	U = bu
	V = bv
	W = bw
	au = bx
au:
	dA = m.G1
	if dA == 0 {
		goto av
	}
	av = as
aw:
	dB = m.G1
	bC = 0
	if base.B2i32(dB == bC)|base.B2i32(at == bC) != 0 {
		goto ax
	}
	X = U
ay:
	dE = m.G1
	if dE == 0 {
		goto az
	}
	I = av
	bE = X
aA:
	dF = m.G1
	if dF == 0 {
		goto aB
	}
	aw = bE
aC:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(at == 1) != 0 {
		goto aD
	}
	J = aw
aE:
	dJ = m.G1
	if dJ == 0 {
		goto aF
	}
	aT = V
aG:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(at == 2) != 0 {
		goto aH
	}
	aU = I
aI:
	dN = m.G1
	if dN == 0 {
		goto aJ
	}
aK:
	bI = J
aL:
	dP = m.G1
	if dP == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bK = 1
	dZ = m.G1
	if dZ == bK {
		l = c
		n = d
		o = P
		p = i
		q = Q
		r = R
		s = j
		t = bK
		goto a
	}
	ax = bJ
	goto A
ap:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 20
	dj = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(T)))
	dl = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(T)+16))
	do = *(*int32)(unsafe.Add(a, uint32(T)+4))
	as = dk
	bu = do
	bv = dl
	bw = dm
	bx = dn
	goto aq
e:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = aY
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aV
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = au
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 20
	bJ = 0
	goto i
ar:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	at = dv
	goto as
at:
	dx = m.G0
	by = dx - 16
	m.G0 = by
	bz = as + 17
	bA = 24
	if uint32(bA) < uint32(bz) {
		goto aN
	}
	aS = bA
aO:
	m.StepsLeft = b - 1
	dy = Fn2931(m, aS)
	a = m.M
	b = m.StepsLeft
	dz = *(*int32)(unsafe.Add(a, _consts[3]))
	U = base.B2i32(dy == 0)
	V = aS
	W = by
	au = dz
	goto au
aN:
	aS = bz
	goto aO
av:
	if U != 0 {
		I = as
		bE = U
		goto aA
	}
	bB = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bB
	av = bB
	goto aw
ax:
	m.StepsLeft = b - 1
	dC = Fn2814(m, av, au, 5, V)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		aV = av
		aW = U
		aX = V
		aY = 0
		goto e
	}
	X = dC
	goto ay
az:
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(X+16))) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(X+12))) = bD
	bI = X
	goto aL
aB:
	bF = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bF
	aw = bF
	goto aC
aD:
	m.StepsLeft = b - 1
	dH = Fn2814(m, aw, au, 8197, 24)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dI = m.G1
	if dI == bG {
		aV = I
		aW = aw
		aX = V
		aY = bG
		goto e
	}
	J = dH
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(J+20))) = I
	*(*int64)(unsafe.Add(a, uint32(J+12))) = 0
	aT = J + 16
	goto aG
aH:
	bH = 1
	m.StepsLeft = b - 1
	dL = Fn2969(m, I, bH)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == bH {
		aV = I
		aW = J
		aX = aT
		aY = 2
		goto e
	}
	aU = dL
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(dO)
	goto aK
aM:
	m.G0 = W + 16
	bJ = bI
	goto i
B:
	bL = 1
	m.StepsLeft = b - 1
	d1 = Fn5919(m, ax, 16890544, bL)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == bL {
		l = c
		n = d
		o = ax
		p = i
		q = Q
		r = R
		s = j
		t = 2
		goto a
	}
	e = d1
	goto C
D:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = bM
	aa = base.B2i32(bM&8192 == 0)
	goto E
F:
	if aa == 0 {
		goto aP
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d5 <= 0 {
		al = Z
		am = i
		an = aa
		ao = j
		goto d
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aZ = d6
aQ:
	d7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ay = d7
	ab = aZ
	goto G
aP:
	if Z&4161536 != 0 {
		aZ = d
		goto aQ
	}
	al = Z
	am = i
	an = aa
	ao = j
	goto d
H:
	a0 = 0
	d9 = m.G1
	if d9 == 2 {
		goto aR
	}
	az = ay
	aA = a0
	ac = a0
aS:
	eh = m.G1
	if eh == 2 {
		goto aT
	}
	v = a0
aU:
	eo = m.G1
	bN = 0
	if base.B2i32(eo == bN)|base.B2i32(v == bN) != 0 {
		goto aV
	}
	aB = az
aW:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(v == 1) != 0 {
		goto aX
	}
	f = aB
aY:
	eu = m.G1
	if eu == 0 {
		goto aZ
	}
	ad = aA
a0:
	ew = m.G1
	if ad != 0 {
		goto a1
	}
	bP = 1
a2:
	if bP != 0 {
		goto a3
	}
	K = ad
a4:
	eA = m.G1
	if eA == 0 {
		goto a5
	}
	a3 = ac
a6:
	eC = m.G1
	if eC|a3 == 0 {
		goto a7
	}
	aC = a3
a8:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(v == 3) != 0 {
		goto a9
	}
	aD = K
ba:
	eG = m.G1
	if eG == 0 {
		goto bb
	}
	ae = aD
	a4 = aC
bc:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(v == 4) != 0 {
		goto bd
	}
	af = a4
be:
	eK = m.G1
	if eK == 0 {
		goto bf
	}
	a5 = ae
bg:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(v == 5) != 0 {
		goto bh
	}
	a6 = a5
bi:
	eP = m.G1
	if a6 != 0 {
		goto bj
	}
	bT = 1
bk:
	if bT == 0 {
		aE = f
		goto f
	}
	bU = a6
	bV = af
bl:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(v == 6) != 0 {
		goto bm
	}
	bW = f
bn:
	aE = bW
f:
	eT = m.G1
	if eT == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e3 = m.G1
	if e3 == 1 {
		l = c
		n = d
		o = ay
		p = i
		q = ab
		r = e
		s = j
		t = 3
		goto a
	}
	L = bX
	goto I
aR:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 12
	ed = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(a1)))
	ef = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	az = ee
	aA = eg
	ac = ef
	goto aS
b:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = C
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = z
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = B
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 12
	bX = 0
	goto j
aT:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	v = en
	goto aU
aV:
	a2 = 0
	m.StepsLeft = b - 1
	ep = Fn7065(m, az, 2865, a2, a2)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		z = az
		A = aA
		B = ac
		C = a2
		goto b
	}
	aB = ep
	goto aW
aX:
	m.StepsLeft = b - 1
	es = Fn5940(m, aB)
	a = m.M
	b = m.StepsLeft
	bO = 1
	et = m.G1
	if et == bO {
		z = aB
		A = aA
		B = ac
		C = bO
		goto b
	}
	f = es
	goto aY
aZ:
	m.StepsLeft = b - 1
	ev = Fn1972(m)
	a = m.M
	b = m.StepsLeft
	ad = ev
	goto a0
a1:
	bP = ew
	goto a2
a3:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(v == 2) != 0 {
		goto bp
	}
	bQ = ad
bq:
	K = bQ
	goto a4
bp:
	m.StepsLeft = b - 1
	ey = Fn1968(m)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		z = f
		A = ad
		B = ac
		C = 2
		goto b
	}
	bQ = ey
	goto bq
a5:
	eB = *(*int32)(unsafe.Add(a, uint32(K+12)))
	a3 = base.B2i32(eB != 1)
	goto a6
a7:
	m.StepsLeft = b - 1
	bR = Fn1916(m, K)
	a = m.M
	b = m.StepsLeft
	bS = base.B2i32(bR == 0)
	if bR == 0 {
		ae = K
		a4 = bS
		goto bc
	}
	aC = bS
	goto a8
a9:
	m.StepsLeft = b - 1
	eE = Fn5896(m, f)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		z = f
		A = K
		B = aC
		C = 3
		goto b
	}
	aD = eE
	goto ba
bb:
	if aD == 0 {
		bU = aD
		bV = aC
		goto bl
	}
	aE = f
	goto f
bd:
	m.StepsLeft = b - 1
	eI = Fn1921(m, f)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		z = f
		A = ae
		B = a4
		C = 4
		goto b
	}
	af = eI
	goto be
bf:
	eL = base.B2i32(ae == af)
	if ae == af {
		aE = f
		goto f
	}
	a5 = eL
	goto bg
bh:
	m.StepsLeft = b - 1
	eN = Fn5896(m, f)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		z = f
		A = a5
		B = af
		C = 5
		goto b
	}
	a6 = eN
	goto bi
bj:
	bT = eP
	goto bk
bm:
	m.StepsLeft = b - 1
	eR = Fn6013(m, f)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		z = f
		A = bU
		B = bV
		C = 6
		goto b
	}
	bW = eR
	goto bn
bo:
	bX = aE
	goto j
J:
	e5 = m.G1
	if e5 == 2 {
		goto br
	}
	a8 = e
	aF = L
bs:
	fc = m.G1
	if fc == 2 {
		goto bt
	}
	a9 = 0
bu:
	fj = m.G1
	bZ = 0
	if base.B2i32(fj == bZ)|base.B2i32(a9 == bZ) != 0 {
		goto bv
	}
	ba = aF
bw:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(a9 == 1) != 0 {
		goto bx
	}
k:
	fy = m.G1
	if fy == 1 {
		l = c
		n = d
		o = L
		p = i
		q = ab
		r = e
		s = j
		t = 4
		goto a
	}
	goto K
br:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 8
	e9 = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(bY)))
	fb = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	a8 = fa
	aF = fb
	goto bs
l:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = b2
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = a8
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = b1
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 8
	goto k
bt:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	a9 = fi
	goto bu
bv:
	m.StepsLeft = b - 1
	fk = Fn1919(m, aF)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		b1 = aF
		b2 = 0
		goto l
	}
	ba = fk
	goto bw
bx:
	m.StepsLeft = b - 1
	fn = Fn1948(m, a8, ba)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	fo = m.G1
	if fo == b0 {
		b1 = ba
		b2 = b0
		goto l
	}
	goto k
L:
	m.StepsLeft = b - 1
	fA = Fn5987(m, e, L)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		l = c
		n = d
		o = L
		p = i
		q = ab
		r = e
		s = j
		t = 5
		goto a
	}
	b4 = fA
	goto M
N:
	b5 = 1
	b6 = 4
	w = c + 20
	goto O
Q:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b7&8192 == 0 {
		goto by
	}
	if uint32(int32(uint32(b7)>>15)&127) <= uint32(k) {
		al = k
		am = d
		an = u
		ao = w
		goto d
	}
	b8 = d
bz:
	fG = *(*int32)(unsafe.Add(a, uint32(b8+u)))
	aG = fG
	goto R
by:
	fE = *(*int32)(unsafe.Add(a, uint32(d)))
	if fE <= k {
		al = k
		am = bb
		an = u
		ao = w
		goto d
	}
	fF = *(*int32)(unsafe.Add(a, uint32(w)))
	b8 = fF
	goto bz
S:
	bc = 0
	fI = m.G1
	if fI == 2 {
		goto bA
	}
	aH = aG
	aI = bc
	ag = bc
bB:
	fQ = m.G1
	if fQ == 2 {
		goto bC
	}
	x = bc
bD:
	fX = m.G1
	b9 = 0
	if base.B2i32(fX == b9)|base.B2i32(x == b9) != 0 {
		goto bE
	}
	aJ = aH
bF:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(x == 1) != 0 {
		goto bG
	}
	g = aJ
bH:
	f3 = m.G1
	if f3 == 0 {
		goto bI
	}
	ah = aI
bJ:
	f5 = m.G1
	if ah != 0 {
		goto bK
	}
	cb = 1
bL:
	if cb != 0 {
		goto bM
	}
	N = ah
bN:
	f9 = m.G1
	if f9 == 0 {
		goto bO
	}
	bf = ag
bP:
	gb = m.G1
	if gb|bf == 0 {
		goto bQ
	}
	aK = bf
bR:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(x == 3) != 0 {
		goto bS
	}
	aL = N
bT:
	gf = m.G1
	if gf == 0 {
		goto bU
	}
	ai = aL
	bg = aK
bV:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(x == 4) != 0 {
		goto bW
	}
	aj = bg
bX:
	gj = m.G1
	if gj == 0 {
		goto bY
	}
	bh = ai
bZ:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(x == 5) != 0 {
		goto b0
	}
	bi = bh
b1:
	gp = m.G1
	if bi != 0 {
		goto b2
	}
	cf = 1
b3:
	if cf == 0 {
		aM = g
		goto g
	}
	cg = bi
	ch = aj
b4:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(x == 6) != 0 {
		goto b5
	}
	ci = g
b6:
	aM = ci
g:
	gt = m.G1
	if gt == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gD = m.G1
	if gD == 1 {
		l = c
		n = d
		o = k
		p = aG
		q = u
		r = e
		s = w
		t = 6
		goto a
	}
	ak = cj
	goto T
bA:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 12
	fM = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(bd)))
	fO = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	aH = fN
	aI = fP
	ag = fO
	goto bB
c:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = G
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = D
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = F
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 12
	cj = 0
	goto m
bC:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	x = fW
	goto bD
bE:
	be = 0
	m.StepsLeft = b - 1
	fY = Fn7065(m, aH, 2865, be, be)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		D = aH
		E = aI
		F = ag
		G = be
		goto c
	}
	aJ = fY
	goto bF
bG:
	m.StepsLeft = b - 1
	f1 = Fn5940(m, aJ)
	a = m.M
	b = m.StepsLeft
	ca = 1
	f2 = m.G1
	if f2 == ca {
		D = aJ
		E = aI
		F = ag
		G = ca
		goto c
	}
	g = f1
	goto bH
bI:
	m.StepsLeft = b - 1
	f4 = Fn1972(m)
	a = m.M
	b = m.StepsLeft
	ah = f4
	goto bJ
bK:
	cb = f5
	goto bL
bM:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(x == 2) != 0 {
		goto b8
	}
	cc = ah
b9:
	N = cc
	goto bN
b8:
	m.StepsLeft = b - 1
	f7 = Fn1968(m)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		D = g
		E = ah
		F = ag
		G = 2
		goto c
	}
	cc = f7
	goto b9
bO:
	ga = *(*int32)(unsafe.Add(a, uint32(N+12)))
	bf = base.B2i32(ga != 1)
	goto bP
bQ:
	m.StepsLeft = b - 1
	cd = Fn1916(m, N)
	a = m.M
	b = m.StepsLeft
	ce = base.B2i32(cd == 0)
	if cd == 0 {
		ai = N
		bg = ce
		goto bV
	}
	aK = ce
	goto bR
bS:
	m.StepsLeft = b - 1
	gd = Fn5896(m, g)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		D = g
		E = N
		F = aK
		G = 3
		goto c
	}
	aL = gd
	goto bT
bU:
	if aL == 0 {
		cg = aL
		ch = aK
		goto b4
	}
	aM = g
	goto g
bW:
	m.StepsLeft = b - 1
	gh = Fn1921(m, g)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		D = g
		E = ai
		F = bg
		G = 4
		goto c
	}
	aj = gh
	goto bX
bY:
	gk = base.B2i32(ai == aj)
	if ai == aj {
		aM = g
		goto g
	}
	bh = gk
	goto bZ
b0:
	m.StepsLeft = b - 1
	gm = Fn5896(m, g)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		D = g
		E = bh
		F = aj
		G = 5
		goto c
	}
	bi = gm
	goto b1
b2:
	cf = gp
	goto b3
b5:
	m.StepsLeft = b - 1
	gr = Fn6013(m, g)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		D = g
		E = cg
		F = ch
		G = 6
		goto c
	}
	ci = gr
	goto b6
b7:
	cj = aM
	goto m
U:
	m.StepsLeft = b - 1
	gF = Fn5919(m, e, 16957001, 2)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		l = c
		n = d
		o = k
		p = ak
		q = u
		r = e
		s = w
		t = 7
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	gI = Fn5987(m, e, ak)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		l = c
		n = d
		o = k
		p = ak
		q = u
		r = e
		s = w
		t = 8
		goto a
	}
	bk = gI
	goto X
Y:
	k = k + 1
	bb = bk
	u = u + 4
	goto P
Z:
	ck = 1
	m.StepsLeft = b - 1
	gM = Fn5919(m, e, 16890504, ck)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == ck {
		l = c
		n = d
		o = al
		p = am
		q = an
		r = e
		s = ao
		t = 9
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b
	return e
}
func Fn1612(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, aa, ab, ac, ad, ae, f, af, ag, ah, ai, aj, b, c, I, J int32
	var K, ak, al, am, an, ao, ap, aq, k, ar, s, L, as, t, N, at int32
	var au, u, O, l, v, g, P, av, aw, h, w, ax, Q, ay, az, n int32
	var aA, x, y, aB, R, o, z, aC, S, T, A, U, aD, p, q, aE int32
	var r, aF, aG, V, aH, B, aI, i, W, aJ, X, aK, C, D, aL, aM int32
	var aN, Y, aO, aP, Z, E, F, G, H, aQ, aR, aS, aT, aU, aV, j int32
	var aW, aX, aY int32
	e = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	b = l0
	c = l1
	I = e
	J = e
	K = e
g:
	ak = m.G1
	if ak == 2 {
		goto h
	}
	k = e
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	l = I
	v = J
	g = K
	P = e
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	h = v
	w = g
m:
	ax = m.G1
	Q = 0
	if base.B2i32(ax == Q)|base.B2i32(k == Q) != 0 {
		goto n
	}
	n = w
o:
	aA = m.G1
	if aA == 0 {
		goto p
	}
	o = h
	z = n
q:
	aC = m.G1
	if aC == 0 {
		goto r
	}
	p = l
	q = z
s:
	aE = m.G1
	if aE == 0 {
		goto t
	}
	r = p
u:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	B = q
w:
	aI = m.G1
	if aI == 0 {
		goto x
	}
	i = r
	W = B
y:
	aJ = m.G1
	if aJ == 0 {
		goto z
	}
	C = o
	D = W
A:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
	Y = i
C:
	aO = m.G1
	if aO == 0 {
		goto D
	}
a:
	aP = m.G1
	if aP == 0 {
		goto E
	}
F:
	m.StepsLeft = d
	return
f:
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
	b = af
	c = ag
	I = ah
	J = aj
	K = ai
	goto g
c:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = H
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = F
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 20
	m.StepsLeft = d
	return
h:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	k = aq
	goto i
j:
	if b == 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s&31 != 26 {
		goto b
	}
	if s&127002 == 53274 {
		goto b
	}
	if s&131072 != 0 {
		goto G
	}
	L = 1610612736
H:
	t = L
I:
	N = 66584576
	if t&N != N {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(at+16))))
	u = au - 12
K:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	l = u
	v = O
	g = int32(uint32(u) >> 2)
	P = base.B2i32(O&16384 == 0)
	goto k
b:
	as = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = as
	goto I
G:
	L = 1879048193
	goto H
J:
	u = int32(uint32(t)>>17) & 508
	goto K
l:
	if P != 0 {
		o = v
		z = g
		goto q
	}
	aw = base.B2i32(uint32(c) <= uint32(g))
	if uint32(c) <= uint32(g) {
		goto a
	}
	h = b + 12
	w = aw
	goto m
n:
	m.StepsLeft = d - 1
	ay = Fn2889(m, c, 4)
	a = m.M
	d = m.StepsLeft
	az = m.G1
	if az == 1 {
		E = l
		F = h
		G = w
		H = 0
		goto c
	}
	n = ay
	goto o
p:
	x = l & -4
	if x == 0 {
		goto d
	}
	if x == 0 {
		goto d
	}
	base.MemoryCopy(m, n, h, x)
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y&16384 == 0 {
		goto L
	}
	R = int32(uint32(y)>>15) & 511
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = n
	*(*int32)(unsafe.Add(a, uint32(b+12))) = R
	*(*int32)(unsafe.Add(a, uint32(b))) = y & -16385
	goto a
L:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	R = aB
	goto M
r:
	S = b + 12
	T = base.B2i32(uint32(z) < uint32(c))
	if T != 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(S)))
		p = aD
		q = T
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o&-16760833 | c<<15 | 16384
	A = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if A == 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	U = c << 2
	if U == 0 {
		goto e
	}
	base.MemoryCopy(m, S, A, U)
e:
	m.StepsLeft = d - 1
	Fn2967(m, A)
	a = m.M
	d = m.StepsLeft
	goto a
t:
	if p != 0 {
		i = p
		W = q
		goto y
	}
	r = b + 16
	goto u
v:
	m.StepsLeft = d - 1
	aG = Fn2889(m, c, 4)
	a = m.M
	d = m.StepsLeft
	V = 1
	aH = m.G1
	if aH == V {
		E = r
		F = o
		G = q
		H = V
		goto c
	}
	B = aG
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	goto a
z:
	if c == i {
		goto a
	}
	X = b + 16
	aK = *(*int32)(unsafe.Add(a, uint32(X)))
	C = aK
	D = X
	goto A
B:
	m.StepsLeft = d - 1
	aM = Fn2965(m, C, c, 4, i)
	a = m.M
	d = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		E = i
		F = C
		G = D
		H = 2
		goto c
	}
	Y = aM
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(D))) = Y
	goto a
E:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z&16384 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b+12))) = c
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z&-16744449 | c<<15
	m.StepsLeft = d
	return
}
func Fn1656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, ar, as, at, au, av, k, aw, ax, ay, az, f, e, c, L, aA int32
	var aB, aC, aD, aE, aF, aG, l, aH, aI, U, u, V, aJ, aK, aL, W int32
	var aM, aN, N, aO, v, aP, aQ, X, D, O, Y, Z, P, aa, Q, aR int32
	var aS, ab, aT, E, aU, aV, aW, F, aX, aY, aZ, w, a0, ac, n, a1 int32
	var a2, G, a3, a4, a5, R, a6, ad, S, a7, o, x, a8, g, p, a9 int32
	var ae, H, af, ag, ah, ai, aj, ak, al, h, ba, y, z, A, bb, bc int32
	var bd, be, bf, bg, q, bh, bi, bj int32
	var am, bk, bl, r, s, d, an, I, ao, bm, t, i, J, K, B, C float64
	var j, ap, aq int64
	T = 0
	am = float64(0)
	ar = m.G1
	if ar == 2 {
		goto g
	}
	f = l0
	e = l1
	c = l2
	L = T
	r = am
	s = am
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	l = T
j:
	aH = m.G1
	if aH != 0 {
		goto k
	}
	aI = m.G0
	U = aI - 16
	m.G0 = U
	u = U
	V = e & 1
l:
	aJ = m.G1
	if V|aJ == 0 {
		goto m
	}
n:
	aL = m.G1
	W = 0
	if base.B2i32(aL == W)|base.B2i32(l == W) != 0 {
		goto o
	}
	N = e
p:
	aO = m.G1
	if aO == 0 {
		o = N
		x = c
		goto d
	}
	v = N
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	Q = v
	t = r
	i = s
s:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	E = Q
u:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
	F = E
w:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(l == 3) != 0 {
		goto x
	}
	w = F
y:
	a0 = m.G1
	if a0 == 0 {
		goto z
	}
	n = w
	J = t
	K = i
e:
	a1 = m.G1
	if a1 == 0 {
		goto A
	}
	G = c
B:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(l == 4) != 0 {
		goto C
	}
	R = n
D:
	a6 = m.G1
	if a6 == 0 {
		h = R
		goto a
	}
	ad = R
	S = G
E:
	a7 = m.G1
	if a7 == 0 {
		goto F
	}
	o = ad
	x = S
d:
	a8 = m.G1
	if a8 == 0 {
		goto G
	}
	g = o
	p = x
b:
	a9 = m.G1
	if a9 == 0 {
		goto H
	}
	al = g
I:
	h = al
a:
	ba = m.G1
	if ba == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 32
	av = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bk = *(*float64)(unsafe.Add(a, uint32(k)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bl = *(*float64)(unsafe.Add(a, uint32(k)+24))
	az = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = aw
	e = az
	c = ax
	L = ay
	r = bk
	s = bl
	goto h
c:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = A
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(q)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = u
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = C
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 32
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
	u = L
	V = L
	goto l
m:
	if e == 0 {
		n = e
		J = r
		K = s
		goto e
	}
	if e&2 != 0 {
		n = e
		J = r
		K = s
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK&31 != 10 {
		v = e
		goto q
	}
	goto n
o:
	m.StepsLeft = b - 1
	aM = Fn1653(m, f, e)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		y = e
		z = c
		B = r
		C = s
		A = 0
		goto c
	}
	N = aM
	goto p
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if aQ&31 != 4 {
		n = v
		J = r
		K = s
		goto e
	}
	d = *(*float64)(unsafe.Add(a, uint32(v+12)))
	if base.F64_ne(d, d) != 0 {
		goto K
	}
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto L
	}
	D = u + 8
	j = base.I64_reinterpret_f64(d)
	O = base.I32_wrap_i64(int64(uint64(j)>>52)) & 2047
	Y = O - 1023
	if 1075 <= uint32(O) {
		goto M
	}
	if uint32(O) <= 1022 {
		goto N
	}
	ap = base.I64_extend_i32_u(Y)
	if j<<(uint(ap)%64)&4503599627370495 == 0 {
		goto O
	}
	aq = int64(-4503599627370496) >> (uint(ap) % 64) & j
	*(*int64)(unsafe.Add(a, uint32(D))) = aq
	an = base.F64_sub(d, base.F64_reinterpret_i64(aq))
P:
	I = an
f:
	Z = 0
	P = base.B2i32(f&1 == Z)
	if P == Z {
		goto Q
	}
	bm = *(*float64)(unsafe.Add(a, uint32(u)+8))
	Q = P
	t = bm
	i = I
	goto s
K:
	h = 0
	goto a
L:
	if base.F64_gt(d, float64(0)) != 0 {
		goto R
	}
	X = 3
S:
	g = X
	p = c
	goto b
R:
	X = -1
	goto S
M:
	*(*float64)(unsafe.Add(a, uint32(D))) = d
	if base.B2i32(Y == 1024)&base.B2i32(j&4503599627370495 != 0) != 0 {
		an = d
		goto P
	}
	I = base.F64_reinterpret_i64(j & int64(-9223372036854775807-1))
	goto f
N:
	*(*int64)(unsafe.Add(a, uint32(D))) = j & int64(-9223372036854775807-1)
	I = d
	goto f
O:
	*(*float64)(unsafe.Add(a, uint32(D))) = d
	I = base.F64_reinterpret_i64(j & int64(-9223372036854775807-1))
	goto f
Q:
	ao = base.F64_convert_i32_s(f >> 1)
	if base.F64_lt(ao, d) != 0 {
		ad = P
		S = c
		goto E
	}
	if base.F64_lt(d, ao) != 0 {
		goto T
	}
	aa = 1
U:
	g = aa
	p = c
	goto b
T:
	aa = 3
	goto U
t:
	m.StepsLeft = b - 1
	aS = Fn1649(m, t)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aT = m.G1
	if aT == ab {
		y = Q
		z = c
		B = t
		C = i
		A = ab
		goto c
	}
	E = aS
	goto u
v:
	m.StepsLeft = b - 1
	aV = Fn1619(m, E)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		y = E
		z = c
		B = t
		C = i
		A = 2
		goto c
	}
	F = aV
	goto w
x:
	m.StepsLeft = b - 1
	aY = Fn1653(m, f, F)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		y = F
		z = c
		B = t
		C = i
		A = 3
		goto c
	}
	w = aY
	goto y
z:
	if base.F64_eq(i, float64(0)) != 0 {
		o = w
		x = c
		goto d
	}
	if w != 1 {
		o = w
		x = c
		goto d
	}
	if base.F64_lt(i, float64(0)) != 0 {
		goto V
	}
	ac = -1
W:
	g = ac
	p = c
	goto b
V:
	ac = 3
	goto W
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[30])))
	G = a2
	goto B
C:
	m.StepsLeft = b - 1
	a4 = Fn4239(m, f, n, G)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		y = n
		z = G
		B = J
		C = K
		A = 4
		goto c
	}
	R = a4
	goto D
F:
	g = -1
	p = S
	goto b
G:
	if o != 2 {
		g = o
		p = x
		goto b
	}
	h = 0
	goto a
H:
	ae = 1
	H = g >> (uint(ae) % 32)
	switch p - ae {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
	af = 0
	if af < H {
		goto aa
	}
	ag = af
ab:
	h = ag
	goto a
Z:
	aj = 0
	if H <= aj {
		goto ac
	}
	ak = aj
ad:
	al = ak
	goto I
Y:
	h = H >> 31 & 6
	goto a
X:
	ah = 0
	if ah <= H {
		goto ae
	}
	ai = ah
af:
	h = ai
	goto a
aa:
	ag = 6
	goto ab
ae:
	ai = 6
	goto af
ac:
	ak = 6
	goto ad
J:
	m.G0 = u + 16
	m.StepsLeft = b
	return h
}
func Fn1660(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aL, aM, aN, aO, aP, d, aQ, aR, aS, aT, aU, aV, aW, g, l int32
	var ac, ad, ae, af, y, aX, aY, aZ, a0, a1, a2, a3, p, a4, a5, z int32
	var A, ag, a6, a7, ah, ai, aj, ak, n, B, al, h, e, a8, am, a9 int32
	var q, r, ba, an, bb, bc, c, bd, ao, be, ap, s, i, t, bf, aq int32
	var bg, u, bh, ar, v, C, w, D, as, E, bi, at, au, av, F, aw int32
	var ax, G, H, I, ay, J, K, L, bj, az, bk, bl, bm, aA, aB, N int32
	var O, P, bn, aC, bo, aD, aE, aF, Q, bp, bq, br, aG, aH, bs, R int32
	var S, T, U, V, W, bt, bu, bv, bw, bx, by, f, bz, bA, bB int32
	var bC, X, bD, j, x, Y, bE, aI, aJ, o, Z, aa, aK, ab int64
	k = 0
	aL = m.G1
	if aL == 2 {
		goto c
	}
	g = l0
	l = l1
	ac = k
	ad = k
	ae = k
	af = k
	y = k
	X = 0
d:
	aX = m.G1
	if aX == 2 {
		goto e
	}
	p = k
f:
	a4 = m.G1
	if a4 == 0 {
		goto g
	}
	n = g
	B = ac
	al = ad
	h = ae
	e = af
h:
	a8 = m.G1
	if a8 == 0 {
		goto i
	}
	q = B
	r = al
j:
	ba = m.G1
	an = 0
	if base.B2i32(ba == an)|base.B2i32(p == an) != 0 {
		goto k
	}
	c = r
l:
	bd = m.G1
	if bd == 0 {
		goto m
	}
	s = l
	i = q
	t = y
	j = X
n:
	bf = m.G1
	if bf == 0 {
		goto o
	}
	u = s
	x = j
p:
	bh = m.G1
	if bh == 0 {
		goto q
	}
	J = n
	K = u
	L = i
	Z = x
r:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
t:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	aB = J
v:
	N = aB
	O = K
	P = L
	aa = Z
b:
	bn = m.G1
	if bn != 0 {
		goto w
	}
	aC = h + 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aC
	bo = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bo
x:
	aE = O
	aF = P
	aK = aa
	Q = aD
y:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(p == 2) != 0 {
		goto z
	}
	aG = Q
A:
	aH = aG
B:
	bs = m.G1
	if bs == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 36
	aP = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = aQ
	l = aW
	ac = aR
	ad = aS
	ae = aT
	af = aU
	y = aV
	X = bC
	goto d
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = W
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = V
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 36
	m.StepsLeft = b
	return 0
e:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	p = a3
	goto f
g:
	a5 = m.G0
	z = a5 - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = g
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A&16384 == 0 {
		goto D
	}
	ah = int32(uint32(A) >> 15)
	ai = ah
	aj = ah & 511
	ak = g + 12
E:
	n = ak
	B = A
	al = ai
	h = z
	e = aj
	goto h
D:
	ag = g + 12
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ai = ag
	aj = a6
	ak = a7
	goto E
i:
	am = 1
	if e == 0 {
		aH = am - l<<(uint(am)%32)
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[22]))
	q = int32(uint32(B)>>13) & 1
	r = a9
	goto j
k:
	m.StepsLeft = b - 1
	bb = Fn1604(m, r, e, q)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		R = n
		S = l
		T = q
		U = r
		V = y
		ab = X
		W = 0
		goto a
	}
	c = bb
	goto l
m:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao&16384 != 0 {
		goto F
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ap = be
G:
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	s = base.B2i32(e != 1)
	i = ap
	t = ao
	j = bD - base.I64_extend_i32_u(l)
	goto n
F:
	ap = c + 12
	goto G
o:
	if s != 0 {
		goto H
	}
	if !(0 <= j) {
		*(*int32)(unsafe.Add(a, uint32(c))) = t ^ 8192
		*(*int32)(unsafe.Add(a, uint32(i))) = 0 - base.I32_wrap_i64(j)
		aq = h + 12
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = aq
		bg = *(*int32)(unsafe.Add(a, uint32(aq)))
		aE = s
		aF = i
		aK = j
		Q = bg
		goto y
	}
H:
	*(*uint32)(unsafe.Add(a, uint32(i))) = uint32(j)
	u = base.B2i32(e < 2)
	x = j >> 32
	goto p
q:
	if u == 0 {
		goto I
	}
	H = u
	I = i
	o = x
J:
	ay = base.B2i32(0 <= o)
	if 0 <= o {
		N = ay
		O = H
		P = I
		aa = o
		goto b
	}
	J = ay
	K = H
	L = I
	Z = o
	goto r
I:
	ar = 4
	v = n + ar
	C = 1
	w = i + ar
	Y = x
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 0 {
		goto L
	}
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	aI = bE - 1
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(aI)
	aw = 4
	ax = w + aw
	aJ = aI >> 32
	G = C + 1
	if e != G {
		v = v + aw
		C = G
		w = ax
		Y = aJ
		goto K
	}
	H = G
	I = ax
	o = aJ
	goto J
L:
	D = v
	as = C
	E = w
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	at = 4
	au = D + at
	av = E + at
	F = as + 1
	if F < e {
		D = au
		as = F
		E = av
		goto M
	}
	N = au
	O = F
	P = av
	aa = Y
	goto b
s:
	m.StepsLeft = b - 1
	Fn1617(m, c)
	a = m.M
	b = m.StepsLeft
	az = 1
	bk = m.G1
	if bk == az {
		R = J
		S = K
		T = L
		U = c
		V = t
		ab = Z
		W = az
		goto a
	}
	goto t
u:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bm ^ 8192
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	aB = aA
	goto v
w:
	aD = N
	goto x
z:
	m.StepsLeft = b - 1
	bq = Fn1619(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		R = Q
		S = aE
		T = aF
		U = c
		V = t
		ab = aK
		W = 2
		goto a
	}
	aG = bq
	goto A
C:
	m.G0 = h + 16
	m.StepsLeft = b
	return aH
}
func Fn1677(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aC, aD, aE, aF, aG, e, aH, aI, aJ, aK, aL, aM, aN, aO, c int32
	var I, J, ac, ad, ae, af, ag, aP, aQ, aR, aS, aT, aU, aV, l, aW int32
	var aX, ah, K, ai, aY, aZ, aj, L, n, s, t, j, o, ak, a0, i int32
	var N, a1, a2, p, al, O, P, u, a3, am, a4, a5, a6, an, Q, R int32
	var S, k, a7, a8, a9, T, ao, ba, ap, U, aq, V, v, g, W, bb int32
	var X, ar, as, w, x, y, bc, bd, at, be, au, z, av, Y, Z, bf int32
	var A, bg, bh, bi, bj, aa, bk, bl, bm, d, aw, ax, ay, az, q, B int32
	var C, D, E, F, G, bn, bo, bp, bq, br, bs, f, bt, bu, bv int32
	var bw, ab, bx, H, aA, aB, r float64
	h = 0
	aC = m.G1
	if aC == 2 {
		goto d
	}
	c = l0
	I = l1
	J = l2
	ac = h
	ad = h
	ae = h
	af = h
	ag = h
	ab = float64(0)
e:
	aP = m.G1
	if aP == 2 {
		goto f
	}
	l = h
g:
	aW = m.G1
	if aW == 0 {
		goto h
	}
	n = ac
	s = ad
	t = ae
	j = af
	o = ag
	ak = h
i:
	a0 = m.G1
	if a0 == 0 {
		goto j
	}
	O = n
	P = s
	u = t
k:
	a3 = m.G1
	am = 0
	if base.B2i32(a3 == am)|base.B2i32(l == am) != 0 {
		goto l
	}
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	an = j
o:
	Q = O
	R = P
	S = u
	k = an
c:
	a7 = m.G1
	if a7 == 0 {
		goto p
	}
	v = Q
	g = R
	W = S
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	w = v
	x = W
	y = k
s:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	au = c
u:
	z = au
	av = w
	Y = x
	Z = y
v:
	bf = m.G1
	if bf != 0 {
		goto w
	}
	A = o + 12
x:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	aa = z
B:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
	H = ab
D:
	bm = m.G1
	if bm == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 40
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bw = *(*float64)(unsafe.Add(a, uint32(e)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aH
	I = aO
	J = aI
	ac = aJ
	ad = aK
	ae = aL
	af = aM
	ag = aN
	ab = bw
	goto e
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = G
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = o
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = ab
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 40
	m.StepsLeft = b
	return float64(0)
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	l = aV
	goto g
h:
	aX = m.G0
	ah = aX - 16
	m.G0 = ah
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = K & 16384
	if ai != 0 {
		goto F
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aj = aY
	L = aZ
G:
	n = L
	s = aj
	t = base.B2i32(L == 0)
	j = K
	o = ah
	ak = ai
	goto i
F:
	aj = c + 12
	L = int32(uint32(K)>>15) & 511
	goto G
j:
	if t != 0 {
		Q = n
		R = s
		S = t
		k = j
		goto c
	}
	i = n
	N = n<<2 + s - 4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 1 {
		goto I
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a1 == 0 {
		i = i - 1
		N = N - 4
		goto H
	}
I:
	if ak == 0 {
		goto J
	}
	p = int32(uint32(j)>>15) & 511
K:
	al = base.B2i32(uint32(p) <= uint32(i))
	if uint32(p) <= uint32(i) {
		Q = al
		R = p
		S = i
		k = j
		goto c
	}
	O = al
	P = p
	u = i
	goto k
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	p = a2
	goto K
l:
	m.StepsLeft = b - 1
	Fn1612(m, c, u)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		B = c
		C = O
		D = P
		E = u
		F = j
		G = 0
		goto a
	}
	goto m
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	an = a6
	goto o
p:
	if k&16384 != 0 {
		goto L
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	T = a8
	ao = a9
M:
	ba = *(*int32)(unsafe.Add(a, uint32(T<<2+ao-4)))
	ap = T<<5 - base.I32_clz(ba)
	U = ap - 128
	aq = U & (U >> 31)
	if 32 < U {
		goto N
	}
	V = aq
O:
	v = base.B2i32(V == 0)
	g = V
	W = aq
	goto q
L:
	T = int32(uint32(k)>>15) & 511
	ao = c + 12
	goto M
N:
	V = ap - 160
	goto O
r:
	if v != 0 {
		z = c
		av = v
		Y = W
		Z = k
		goto v
	}
	X = 31
	ar = g >> (uint(X) % 32)
	as = g ^ ar - ar
	w = as & X
	x = int32(uint32(g) >> (uint(X) % 32))
	y = int32(uint32(as) >> 5)
	goto s
t:
	m.StepsLeft = b - 1
	bd = Fn1678(m, c, x, y, w)
	a = m.M
	b = m.StepsLeft
	at = 1
	be = m.G1
	if be == at {
		B = c
		C = w
		D = g
		E = x
		F = y
		G = at
		goto a
	}
	au = bd
	goto u
w:
	A = av
	goto x
y:
	m.StepsLeft = b - 1
	Fn1673(m, z, I, A, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		B = z
		C = A
		D = g
		E = Y
		F = Z
		G = 2
		goto a
	}
	goto z
A:
	bj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aa = bj
	goto B
C:
	m.StepsLeft = b - 1
	bx = Fn1651(m, aa)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		B = aa
		C = A
		D = g
		E = Y
		F = Z
		G = 3
		goto a
	}
	H = bx
	goto D
E:
	d = g - J
	if 1024 <= d {
		goto P
	}
	if -1023 < d {
		r = H
		q = d
		goto b
	}
	aB = base.F64_mul(H, float64(2.004168360008973e-292))
	if 4294965304 < uint32(d) {
		goto Q
	}
	ay = -2960
	if uint32(d) <= uint32(ay) {
		goto R
	}
	az = d
S:
	r = base.F64_mul(aB, float64(2.004168360008973e-292))
	q = az + 1938
b:
	m.G0 = o + 16
	m.StepsLeft = b
	return base.F64_mul(r, base.F64_reinterpret_i64(base.I64_extend_i32_u(q+1023)<<52))
P:
	aA = base.F64_mul(H, float64(8.98846567431158e+307))
	if uint32(d) < 2047 {
		goto T
	}
	aw = 3069
	if uint32(aw) <= uint32(d) {
		goto U
	}
	ax = d
V:
	r = base.F64_mul(aA, float64(8.98846567431158e+307))
	q = ax - 2046
	goto b
T:
	r = aA
	q = d - 1023
	goto b
U:
	ax = aw
	goto V
Q:
	r = aB
	q = d + 969
	goto b
R:
	az = ay
	goto S
}
func Fn1795(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bi, bj, bk, bl, bm, f, bn, bo, bp, bq, br, bs, bt, bu, v int32
	var at, au, X, Y, w, av, x, bv, bw, bx, by, bz, bA, bB, n, bC int32
	var bD, i, aw, bE, ax, bF, c, d, j, bG, ay, bH, bI, Z, y, bJ int32
	var az, aA, aB, o, z, A, aC, aD, bK, aE, B, p, bL, aF, bM, aG int32
	var bN, bO, bP, aH, q, bQ, aI, C, aJ, aK, aL, aM, aa, r, k, l int32
	var D, bR, bS, E, bT, aN, bU, bV, bW, bX, bY, aO, bZ, b0, F, aP int32
	var b1, b2, b3, b4, b5, b6, b7, aQ, b8, b9, ab, ca, aR, cb, cc, aS int32
	var cd, ce, cf, cg, ch, ci, cj, aT, ck, cl, cm, aU, aV, cn, ac, co int32
	var aW, G, cp, ad, aX, ae, aY, cq, H, cr, af, cs, ct, aZ, cu, cv int32
	var ag, g, I, cw, a0, cx, cy, ah, ai, a1, a2, a3, s, J, K, a4 int32
	var a5, cz, a6, L, t, cA, a7, cB, cC, cD, cE, a8, u, cF, a9, N int32
	var ba, bb, bc, bd, aj, ak, al, am, an, cG, ao, cH, ap, be, aq, bf int32
	var cI, O, cJ, ar, cK, cL, bg, cM, as, cN, bh, cO, cP, cQ, cR, cS int32
	var P, Q, R, S, T, U, V, W, cT, cU, cV, cW, cX, cY, h, cZ int32
	var c0, c1 int32
	e = 0
	bi = m.G1
	if bi == 2 {
		goto g
	}
	v = l0
	at = e
	au = e
	X = e
	Y = e
	w = e
	av = e
	x = e
h:
	bv = m.G1
	if bv == 2 {
		goto i
	}
	n = e
j:
	bC = m.G1
	if bC == 0 {
		goto k
	}
	c = at
	d = au
	j = av
l:
	bG = m.G1
	if bG == 0 {
		goto m
	}
	az = v
	aA = X
	aB = Y
n:
	o = az
	z = aA
	A = aB
	aC = w
	aD = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = m.G1
	if bK == 0 {
		goto p
	}
	B = aC
	p = aD
q:
	bL = m.G1
	if p != 0 {
		goto r
	}
	aF = 1
s:
	if aF != 0 {
		goto t
	}
	q = z
u:
	bQ = m.G1
	if bQ == 0 {
		goto v
	}
	aK = o
	aL = A
	aM = B
w:
	aa = aK
	r = q
	k = aL
	l = aM
	D = p
b:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	E = aa
y:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
	ac = E
A:
	co = m.G1
	if co == 0 {
		goto B
	}
	ag = ac
	g = d
	I = D
C:
	cw = m.G1
	if cw == 0 {
		goto D
	}
	a1 = ag
	a2 = r
	a3 = k
E:
	s = a1
	J = a2
	K = a3
	a4 = l
	a5 = j
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = m.G1
	if cz == 0 {
		goto G
	}
	L = a4
	t = a5
H:
	cA = m.G1
	if t != 0 {
		goto I
	}
	a7 = 1
J:
	if a7 != 0 {
		goto K
	}
	u = J
L:
	cF = m.G1
	if cF == 0 {
		goto M
	}
	bb = s
	bc = K
	bd = L
N:
	aj = bb
	ak = u
	al = bc
	am = bd
	an = t
c:
	cG = m.G1
	if cG == 0 {
		goto O
	}
	as = aj
P:
	cN = m.G1
	if as != 0 {
		goto Q
	}
	bh = 1
R:
	if bh != 0 {
		goto S
	}
T:
	cR = m.G1
	if cR == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 32
	bm = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	br = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = bn
	at = bu
	au = bo
	X = bp
	Y = bq
	w = br
	av = bs
	x = bt
	goto h
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = W
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = V
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 32
	m.StepsLeft = b
	return 0
i:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	n = bB
	goto j
k:
	bD = m.G0
	i = bD - 16
	m.G0 = i
	aw = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+13)) = uint16(aw)
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(aw)
	ax = v + 56
	bF = *(*int32)(unsafe.Add(a, uint32(ax)))
	c = i
	d = bF
	j = ax
	goto l
m:
	switch d {
	case 0, 6:
		aa = v
		r = X
		k = Y
		l = w
		D = x
		goto b
	default:
	}
	ay = d + 12
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if bH&4 != 0 {
		goto V
	}
	Z = ay
W:
	y = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bJ = base.B2i32(y == 0)
	if y == 0 {
		aa = Z
		r = y
		k = bJ
		l = w
		D = x
		goto b
	}
	az = Z
	aA = y
	aB = 0
	goto n
V:
	bI = *(*int32)(unsafe.Add(a, uint32(ay)))
	Z = bI
	goto W
p:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	B = aE
	p = base.B2i32(aE == 0)
	goto q
r:
	aF = bL
	goto s
t:
	bM = m.G1
	aG = 0
	if base.B2i32(bM == aG)|base.B2i32(n == aG) != 0 {
		goto X
	}
Y:
	bO = m.G1
	if bO != 0 {
		goto Z
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aH = bP
aa:
	q = aH
	goto u
X:
	m.StepsLeft = b - 1
	Fn1796(m, B, c)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		P = o
		Q = d
		R = z
		S = A
		T = B
		U = j
		V = p
		W = 0
		goto a
	}
	goto Y
Z:
	aH = z
	goto aa
v:
	aI = o + 4
	C = A + 1
	aJ = base.B2i32(uint32(C) < uint32(q))
	if uint32(C) < uint32(q) {
		o = aI
		z = q
		A = C
		aC = aJ
		aD = p
		goto o
	}
	aK = aI
	aL = C
	aM = aJ
	goto w
x:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = bS
	goto y
z:
	aN = 0
	bU = m.G1
	if bU == 2 {
		goto ab
	}
	F = E
	aP = aN
ac:
	b1 = m.G1
	if b1 == 2 {
		goto ad
	}
	aQ = aN
ae:
	b8 = m.G1
	if b8 == 0 {
		goto af
	}
	ab = aP
ag:
	ca = m.G1
	aR = 0
	if base.B2i32(ca == aR)|base.B2i32(aQ == aR) != 0 {
		goto ah
	}
	aS = F
ai:
	cd = m.G1
	if cd == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aV = 1
	cn = m.G1
	if cn == aV {
		P = E
		Q = d
		R = r
		S = k
		T = l
		U = j
		V = D
		W = aV
		goto a
	}
	ac = aU
	goto A
ab:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 8
	bY = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	F = bZ
	aP = b0
	goto ac
ak:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = F
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = ab
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 8
	aU = 0
	goto d
ad:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aQ = b7
	goto ae
af:
	b9 = *(*int32)(unsafe.Add(a, _consts[31]))
	ab = b9
	goto ag
ah:
	m.StepsLeft = b - 1
	cb = Fn1414(m, ab, F)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto ak
	}
	aS = cb
	goto ai
aj:
	aU = aS
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW
	cp = m.G0
	ad = cp - 16
	m.G0 = ad
	aX = *(*int32)(unsafe.Add(a, _consts[32]))
	if aX == G {
		goto al
	}
	H = aX
am:
	if H != 0 {
		goto an
	}
ao:
	af = H
e:
	m.StepsLeft = b - 1
	cs = Fn2800(m, af)
	a = m.M
	b = m.StepsLeft
	aZ = cs
ap:
	cu = *(*int32)(unsafe.Add(a, uint32(aZ+712)))
	m.G0 = ad + 16
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = aW
	g = cv
	I = cu
	goto C
aq:
	ct = *(*int32)(unsafe.Add(a, uint32(H+328)))
	aZ = ct
	goto ap
al:
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ae
	if ae == 0 {
		af = G
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	if aY == 0 {
		af = G
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	H = cq
	goto am
an:
	cr = *(*int32)(unsafe.Add(a, _consts[33]))
	if cr == 0 {
		goto aq
	}
	goto ao
D:
	switch g {
	case 0, 6:
		aj = ag
		ak = r
		al = k
		am = l
		an = j
		goto c
	default:
	}
	a0 = g + 12
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if cx&4 != 0 {
		goto ar
	}
	ah = a0
as:
	ai = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ai == 0 {
		aj = ah
		ak = ai
		al = k
		am = l
		an = j
		goto c
	}
	a1 = ah
	a2 = ai
	a3 = 0
	goto E
ar:
	cy = *(*int32)(unsafe.Add(a, uint32(a0)))
	ah = cy
	goto as
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	L = a6
	t = base.B2i32(a6 == 0)
	goto H
I:
	a7 = cA
	goto J
K:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(n == 2) != 0 {
		goto at
	}
au:
	cD = m.G1
	if cD != 0 {
		goto av
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	a8 = cE
aw:
	u = a8
	goto L
at:
	m.StepsLeft = b - 1
	Fn1796(m, L, c)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		P = s
		Q = g
		R = J
		S = K
		T = L
		U = t
		V = I
		W = 2
		goto a
	}
	goto au
av:
	a8 = J
	goto aw
M:
	a9 = s + 4
	N = K + 1
	ba = base.B2i32(uint32(N) < uint32(u))
	if uint32(N) < uint32(u) {
		s = a9
		J = u
		K = N
		a4 = ba
		a5 = t
		goto F
	}
	bb = a9
	bc = N
	bd = ba
	goto N
O:
	ao = 0
	cH = m.G0
	ap = cH - 16
	m.G0 = ap
	be = *(*int32)(unsafe.Add(a, _consts[32]))
	if be == ao {
		goto ax
	}
	O = be
ay:
	if O != 0 {
		goto az
	}
aA:
	ar = O
f:
	m.StepsLeft = b - 1
	cK = Fn2800(m, ar)
	a = m.M
	b = m.StepsLeft
	bg = cK
aB:
	cM = *(*int32)(unsafe.Add(a, uint32(bg+712)))
	m.G0 = ap + 16
	as = base.B2i32(cM == I)
	goto P
aC:
	cL = *(*int32)(unsafe.Add(a, uint32(O+328)))
	bg = cL
	goto aB
ax:
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aq
	if aq == 0 {
		ar = ao
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aq+28)))
	if bf == 0 {
		ar = ao
		goto f
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	O = cI
	goto ay
az:
	cJ = *(*int32)(unsafe.Add(a, _consts[33]))
	if cJ == 0 {
		goto aC
	}
	goto aA
Q:
	bh = cN
	goto R
S:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(n == 3) != 0 {
		goto aD
	}
aE:
	cQ = m.G1
	if cQ == 0 {
		goto aF
	}
	goto T
aD:
	m.StepsLeft = b - 1
	Fn2365(m, 16797453, 0)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		P = as
		Q = g
		R = ak
		S = al
		T = am
		U = an
		V = I
		W = 3
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	m.G0 = c + 16
	m.StepsLeft = b
	return cS
}
func Fn2141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ba, bb, bc, bd, be, q, bf, bg, bh, bi, bj, av, h, r, i, aw int32
	var bk, bl, bm, bn, bo, bp, bq, f, br, bs, ax, ay, X, bt, Y, az int32
	var Z, aA, bu, y, bv, aa, bw, bx, aB, by, aC, bz, aD, z, d, c int32
	var bA, bB, bC, aE, ab, bD, bE, bF, bG, bH, A, bI, bJ, bK, bL, j int32
	var B, aF, ac, bM, bN, bO, bP, bQ, bR, bS, ad, bT, bU, C, bV, aG int32
	var bW, bX, e, bY, ae, bZ, b0, aH, b1, b2, aI, b3, aJ, aK, aL, b4 int32
	var b5, b6, b7, b8, b9, D, ca, cb, cc, af, cd, aM, E, ce, aN, s int32
	var F, cf, t, cg, ch, ci, cj, ck, cl, G, cm, cn, co, cp, H, ag int32
	var ah, ai, cq, cr, cs, ct, cu, cv, cw, cx, aO, aP, cy, cz, aQ, cA int32
	var cB, cC, cD, cE, cF, cG, I, cH, cI, cJ, aR, aS, cK, aj, cL, aT int32
	var ak, cM, cN, J, K, cO, cP, cQ, cR, cS, cT, L, cU, cV, cW, cX int32
	var N, al, am, an, cY, cZ, c0, c1, c2, c3, c4, c5, aU, aV, c6, c7 int32
	var aW, c8, c9, da, db, dc, dd, de, O, df, dg, dh, aX, di, aY, aZ int32
	var a0, ao, dj, a1, dk, P, g, u, dl, Q, dm, dn, R, do, dp, dq int32
	var dr, ds, dt, S, du, dv, dw, dx, T, ap, aq, ar, dy, dz, dA, dB int32
	var dC, dD, dE, dF, a2, a3, dG, dH, a4, dI, dJ, dK, dL, dM, dN, dO int32
	var U, dP, dQ, dR, a5, dS, a6, a7, dT, dU, V, dV, a8, dW, dX, as int32
	var dY, v, dZ, d0, w, W, d1, d2, a9, d3, d4, at, d5, au, d6, d7 int32
	var d8, d9, k, l, n, o, p, ea, eb, ec, ed, ee, ef, x, eg, eh int32
	var ei int32
	_ = d7
	ba = m.G1
	if ba == 2 {
		goto k
	}
	av = l0
	h = l1
	r = l2
	i = l3
	aw = l4
l:
	bk = m.G1
	if bk == 2 {
		goto m
	}
	f = 0
n:
	br = m.G1
	if br == 0 {
		goto o
	}
	z = av
	d = h
	c = aw
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
r:
	bC = m.G1
	aE = 0
	if base.B2i32(bC == aE)|base.B2i32(f == aE) != 0 {
		goto s
	}
	aM = z
t:
	E = aM
e:
	ce = m.G1
	if ce == 0 {
		goto u
	}
	s = E
	F = r
v:
	cf = m.G1
	if cf == 0 {
		goto w
	}
	t = F
x:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	aj = i
z:
	cL = m.G1
	if cL == 0 {
		aZ = s
		a0 = t
		ao = aj
		goto A
	}
	aT = t
	ak = aj
B:
	cM = m.G1
	if cM == 0 {
		goto C
	}
	J = s
	K = aT
D:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	aY = ak
F:
	aZ = J
	a0 = K
	ao = aY
A:
	dj = m.G1
	if dj == 0 {
		goto G
	}
	P = aZ
	g = a0
	u = ao
H:
	dl = m.G1
	if dl == 0 {
		goto I
	}
	Q = P
J:
	dm = m.G1
	if dm == 0 {
		goto K
	}
	R = Q
L:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
	a6 = R
N:
	a7 = a6
O:
	dT = m.G1
	if dT == 0 {
		goto P
	}
	V = a7
Q:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	as = V
S:
	dY = m.G1
	if dY == 0 {
		goto T
	}
	v = as
U:
	dZ = m.G1
	if dZ == 0 {
		goto V
	}
	w = d
	W = u
W:
	d1 = m.G1
	if d1 == 0 {
		goto X
	}
Y:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
	at = v
aa:
	d5 = m.G1
	if d5 == 0 {
		goto ab
	}
	au = at
ac:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
b:
	d9 = m.G1
	if d9 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	bg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+16))
	av = bf
	h = bg
	r = bh
	i = bi
	aw = bj
	goto l
a:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = p
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = c
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 20
	m.StepsLeft = b
	return 0
m:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	f = bq
	goto n
o:
	bs = m.G0
	ax = bs - 32
	m.G0 = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if ay&2048 != 0 {
		goto af
	}
	X = 0
	bt = m.G0
	Y = bt - 16
	m.G0 = Y
	az = *(*int32)(unsafe.Add(a, _consts[32]))
	if az == X {
		goto ag
	}
	y = az
ah:
	if y != 0 {
		goto ai
	}
aj:
	aa = y
f:
	m.StepsLeft = b - 1
	bw = Fn2800(m, aa)
	a = m.M
	b = m.StepsLeft
	aB = bw
ak:
	m.StepsLeft = b - 1
	Fn2895(m, aB, h)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + 16
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = by
al:
	if aC&8192 != 0 {
		goto am
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aD = bz
an:
	z = 2
	d = aD
	c = ax
	goto p
af:
	aC = ay
	goto al
ao:
	bx = *(*int32)(unsafe.Add(a, uint32(y+328)))
	aB = bx
	goto ak
ag:
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = Z
	if Z == 0 {
		aa = X
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	if aA == 0 {
		aa = X
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	y = bu
	goto ah
ai:
	bv = *(*int32)(unsafe.Add(a, _consts[33]))
	if bv == 0 {
		goto ao
	}
	goto aj
am:
	aD = h + 12
	goto an
q:
	switch r {
	case 0:
		E = z
		goto e
	case 1:
		goto ap
	default:
	}
	goto r
ap:
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	E = bB
	goto e
s:
	ab = 0
	bD = m.G1
	if bD == 2 {
		goto aq
	}
	j = r
	B = i
	aF = ab
	ac = ab
ar:
	bM = m.G1
	if bM == 2 {
		goto as
	}
	ad = ab
at:
	bT = m.G1
	if bT == 0 {
		goto au
	}
	C = aF
av:
	bV = m.G1
	aG = 0
	if base.B2i32(bV == aG)|base.B2i32(ad == aG) != 0 {
		goto aw
	}
	e = C
ax:
	bY = m.G1
	if bY != 0 {
		goto ay
	}
	ae = base.B2i32(j <= 0)
az:
	bZ = m.G1
	if bZ == 0 {
		goto aA
	}
aB:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(ad == 1) != 0 {
		goto aC
	}
aD:
	b2 = m.G1
	if b2 == 0 {
		goto aE
	}
c:
	b3 = m.G1
	if b3 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cd = m.G1
	if cd == 1 {
		k = z
		l = d
		n = r
		o = i
		p = 0
		goto a
	}
	aM = af
	goto t
aq:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j = bI
	B = bL
	aF = bJ
	ac = bK
	goto ar
g:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aL
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aK
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	af = 0
	goto d
as:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ad = bS
	goto at
au:
	bU = *(*int32)(unsafe.Add(a, _consts[31]))
	C = bU
	goto av
aw:
	m.StepsLeft = b - 1
	bW = Fn1414(m, C, j)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		aJ = C
		aK = ac
		aL = 0
		goto g
	}
	e = bW
	goto ax
ay:
	ae = ac
	goto az
aA:
	if ae != 0 {
		goto c
	}
	if B == 0 {
		goto c
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn1418(m, e, 0, j, B, e)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b1 = m.G1
	if b1 == aH {
		aJ = e
		aK = ae
		aL = aH
		goto g
	}
	goto aD
aE:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e+12))) = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI&-4161537 | j<<15
	af = e
	goto d
aF:
	af = e
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	aN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = aN
	F = base.B2i32(aN == 2)
	goto v
w:
	if F != 0 {
		aT = F
		ak = i
		goto B
	}
	t = c + 28
	goto x
y:
	ch = m.G1
	if ch == 2 {
		goto aG
	}
	H = s
	ag = 141
	ah = 1
	ai = t
aH:
	cq = m.G1
	cr = m.G1
	if cr == 2 {
		goto aI
	}
	aO = 0
aJ:
	if base.B2i32(cq == 0)|base.B2i32(aO == 0) != 0 {
		goto aK
	}
	aQ = H
aL:
	cA = m.G1
	if cA == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aS = 1
	cK = m.G1
	if cK == aS {
		k = s
		l = d
		n = t
		o = i
		p = aS
		goto a
	}
	aj = aR
	goto z
aG:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 16
	cl = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(G)))
	cn = *(*int32)(unsafe.Add(a, uint32(G)+4))
	co = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = cm
	ag = cn
	ah = co
	ai = cp
	goto aH
aN:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ai
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 16
	aR = 0
	goto h
aI:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aO = cx
	goto aJ
aK:
	aP = 1
	m.StepsLeft = b - 1
	cy = Fn7002(m, H, ag, ah, ai, aP)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == aP {
		goto aN
	}
	aQ = cy
	goto aL
aM:
	aR = aQ
	goto h
C:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	J = cN
	K = c + 28
	goto D
E:
	cP = m.G1
	if cP == 2 {
		goto aO
	}
	N = J
	al = 3569
	am = 1
	an = K
aP:
	cY = m.G1
	cZ = m.G1
	if cZ == 2 {
		goto aQ
	}
	aU = 0
aR:
	if base.B2i32(cY == 0)|base.B2i32(aU == 0) != 0 {
		goto aS
	}
	aW = N
aT:
	c8 = m.G1
	if c8 == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	di = m.G1
	if di == 1 {
		k = J
		l = d
		n = K
		o = ak
		p = 2
		goto a
	}
	aY = aX
	goto F
aO:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 16
	cT = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(L)))
	cV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = cU
	al = cV
	am = cW
	an = cX
	goto aP
aV:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = an
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 16
	aX = 0
	goto i
aQ:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aU = c5
	goto aR
aS:
	aV = 1
	m.StepsLeft = b - 1
	c6 = Fn7002(m, N, al, am, an, aV)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == aV {
		goto aV
	}
	aW = c6
	goto aT
aU:
	aX = aW
	goto i
G:
	a1 = d + 8
	dk = *(*int32)(unsafe.Add(a, uint32(a1)))
	P = dk
	g = a1
	u = base.B2i32(ao&-3 == 0)
	goto H
I:
	if u != 0 {
		v = P
		goto U
	}
	Q = base.B2i32(P == 2)
	goto J
K:
	if Q != 0 {
		a7 = Q
		goto O
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d+12)))
	R = dn
	goto L
M:
	dp = m.G1
	if dp == 2 {
		goto aW
	}
	T = R
	ap = 136
	aq = 1
	ar = g
aX:
	dy = m.G1
	dz = m.G1
	if dz == 2 {
		goto aY
	}
	a2 = 0
aZ:
	if base.B2i32(dy == 0)|base.B2i32(a2 == 0) != 0 {
		goto a0
	}
	a4 = T
a1:
	dI = m.G1
	if dI == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dS = m.G1
	if dS == 1 {
		k = R
		l = d
		n = g
		o = u
		p = 3
		goto a
	}
	a6 = a5
	goto N
aW:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(S)))
	dv = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = du
	ap = dv
	aq = dw
	ar = dx
	goto aX
a3:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ar
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 16
	a5 = 0
	goto j
aY:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	a2 = dF
	goto aZ
a0:
	a3 = 1
	m.StepsLeft = b - 1
	dG = Fn7002(m, T, ap, aq, ar, a3)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == a3 {
		goto a3
	}
	a4 = dG
	goto a1
a2:
	a5 = a4
	goto j
P:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dU
	V = c + 16
	goto Q
R:
	a8 = 1
	m.StepsLeft = b - 1
	dW = Fn1416(m, a8, V)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == a8 {
		k = V
		l = d
		n = g
		o = u
		p = 4
		goto a
	}
	as = dW
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	goto b
V:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = d0
	W = base.B2i32(v != 2)
	goto W
X:
	if W != 0 {
		au = v
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	goto Y
Z:
	a9 = 1
	m.StepsLeft = b - 1
	d3 = Fn1416(m, a9, c)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == a9 {
		k = v
		l = w
		n = g
		o = W
		p = 5
		goto a
	}
	at = d3
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	goto b
ad:
	m.StepsLeft = b - 1
	d7 = Fn1428(m, au, w)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		k = au
		l = w
		n = g
		o = W
		p = 6
		goto a
	}
	goto b
ae:
	m.G0 = c + 32
	m.StepsLeft = b
	return 2
}
func Fn2175(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aX, aY, aZ, a0, a1, s, a2, a3, a4, a5, a6, a7, c, h, aw int32
	var q, e, d, a8, a9, ba, bb, bc, bd, be, f, bf, bg, B, bh, ax int32
	var ad, bi, ay, az, bj, bk, T, bl, bm, bn, bo, bp, ae, bq, br, bs int32
	var g, C, aA, bt, bu, bv, bw, bx, by, bz, D, bA, t, bB, bC, aB int32
	var aC, u, v, aD, bD, af, aE, bE, aF, bF, bG, bH, aG, bI, E, bJ int32
	var aH, bK, F, G, bL, aI, bM, bN, aJ, ag, ah, bO, bP, U, bQ, bR int32
	var bS, aK, aL, aM, bT, bU, ai, bV, bW, bX, V, W, X, Y, bY, bZ int32
	var b0, b1, b2, b3, aj, b4, b5, b6, aN, b7, b8, r, b9, H, ak, al int32
	var am, ca, cb, w, x, cc, cd, ce, p, cf, cg, aO, aP, I, an, J int32
	var ch, Z, ao, ap, ci, cj, ck, aq, cl, aQ, cm, aa, K, L, N, O int32
	var cn, co, ab, cp, cq, cr, aR, ar, as, at, au, cs, ct, ac, cu, cv int32
	var cw, y, P, Q, R, S, cx, cy, cz, aS, aT, aU, aV, aW, cA, cB int32
	var av, cC, cD, cE, i, j, k, l, n, o, cF, cG, cH, cI, cJ, cK int32
	var z, cL, cM, cN int32
	A = 0
	aX = m.G1
	if aX == 2 {
		goto g
	}
	c = l0
	h = l1
	aw = A
	q = A
	e = A
	d = A
h:
	a8 = m.G1
	if a8 == 2 {
		goto i
	}
	f = A
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	B = aw
l:
	bh = m.G1
	if B != 0 {
		goto m
	}
	ax = 1
n:
	ad = 0
	bi = m.G1
	if base.B2i32(bi == ad)|base.B2i32(f == ad) != 0 {
		goto o
	}
	ay = ad
p:
	if ay != 0 {
		goto q
	}
r:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
t:
	b8 = m.G1
	if b8 != 0 {
		goto u
	}
	r = base.B2i32(h == 2)
v:
	b9 = m.G1
	if b9 == 0 {
		goto w
	}
	al = r
	am = q
x:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
z:
	w = al
	x = am
A:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	p = e
C:
	cf = m.G1
	if cf == 0 {
		goto D
	}
	I = w
	an = x
	J = d
E:
	ch = m.G1
	if ch == 0 {
		goto F
	}
	ap = an
G:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	ck = m.G1
	if ck == 0 {
		goto J
	}
	aq = ap
K:
	cl = m.G1
	if cl == 0 {
		goto L
	}
	K = I
	L = aq
	N = p
	O = J
c:
	cn = m.G1
	if cn == 0 {
		goto M
	}
	ab = c
N:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	cr = m.G1
	if cr == 0 {
		goto Q
	}
	aR = ab
	ar = K
	as = L
	at = N
	au = O
R:
	cs = m.G1
	if cs == 0 {
		goto S
	}
	ac = aR
T:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
V:
	cw = m.G1
	if cw == 0 {
		goto W
	}
	y = ac
	P = ar
	Q = as
	R = at
	S = au
d:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
Y:
	cz = m.G1
	if cz == 0 {
		goto Z
	}
	aS = y
	aT = P
	aU = Q
	aV = R
	aW = S
aa:
	cA = m.G1
	if cA == 0 {
		goto ab
	}
	av = aS
ac:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 8) != 0 {
		goto ad
	}
ae:
	cE = m.G1
	if cE == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 24
	a1 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = a2
	h = a7
	aw = a3
	q = a4
	e = a5
	d = a6
	goto h
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = o
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 24
	m.StepsLeft = b
	return 0
i:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	f = be
	goto j
k:
	bg = *(*int32)(unsafe.Add(a, _consts[34]))
	B = base.B2i32(base.B2i32(int32(uint32(bg)>>2)&1 == 0) == 0)
	goto l
m:
	ax = bh
	goto n
o:
	ay = ax
	goto p
q:
	az = 0
	m.StepsLeft = b - 1
	Fn2356(m, 2, 16949781, az)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		i = c
		j = B
		k = q
		l = e
		n = d
		o = az
		goto a
	}
	goto r
s:
	T = 0
	bl = m.G1
	if bl == 2 {
		goto ag
	}
	g = c
	C = T
	aA = T
ah:
	bt = m.G1
	if bt == 2 {
		goto ai
	}
	D = T
aj:
	bA = m.G1
	if bA != 0 {
		goto ak
	}
	t = base.B2i32(g == 0)
al:
	bB = m.G1
	if bB == 0 {
		goto am
	}
	u = C
	v = t
	aD = T
an:
	bD = m.G1
	if bD == 0 {
		goto ao
	}
ap:
	bE = m.G1
	aF = 0
	if base.B2i32(bE == aF)|base.B2i32(D == aF) != 0 {
		goto aq
	}
ar:
	bG = m.G1
	if bG == 0 {
		goto as
	}
at:
	bH = m.G1
	if bH == 0 {
		goto au
	}
	F = u
	G = v
e:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(D == 1) != 0 {
		goto av
	}
aw:
	bN = m.G1
	if bN == 0 {
		goto ax
	}
	aJ = g
	ag = F
	ah = G
ay:
	bO = m.G1
	if bO == 0 {
		goto az
	}
	U = aJ
aA:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(D == 2) != 0 {
		goto aB
	}
aC:
	bS = m.G1
	if bS == 0 {
		goto aD
	}
	aK = U
	aL = ag
	aM = ah
aE:
	bT = m.G1
	if bT == 0 {
		goto aF
	}
	ai = aK
aG:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(D == 3) != 0 {
		goto aH
	}
aI:
	bX = m.G1
	if bX == 0 {
		goto aJ
	}
f:
	aN = 1
	b7 = m.G1
	if b7 == aN {
		i = c
		j = B
		k = q
		l = e
		n = d
		o = aN
		goto a
	}
	goto t
ag:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 12
	bp = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(ae)))
	br = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	g = bq
	C = bs
	aA = br
	goto ah
b:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = Y
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = V
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = W
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
	goto f
ai:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	D = bz
	goto aj
ak:
	t = aA
	goto al
am:
	if t != 0 {
		F = C
		G = t
		goto e
	}
	if g&3 != 0 {
		F = C
		G = t
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if bC&31 != 12 {
		F = C
		G = t
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aC = aB & -2
	u = aB
	v = aC
	aD = aC
	goto an
ao:
	af = aD
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 17888916 {
		goto at
	}
	aE = *(*int32)(unsafe.Add(a, uint32(af+52)))
	if aE != 0 {
		af = aE
		goto aK
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2371(m, v, 17888916)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		V = g
		W = u
		X = v
		Y = 0
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	aG = g + 20
	if u&1 == 0 {
		goto aL
	}
	E = aG
aM:
	if E == 0 {
		aJ = E
		ag = u
		ah = v
		goto ay
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[2]))
	aH = *(*int32)(unsafe.Add(a, uint32(bJ+24)))
	bK = base.B2i32(aH != E)
	if aH != E {
		aK = bK
		aL = u
		aM = v
		goto aE
	}
	goto f
aL:
	bI = *(*int32)(unsafe.Add(a, uint32(aG)))
	E = bI
	goto aM
av:
	m.StepsLeft = b - 1
	Fn2372(m, g, 16820554)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bM = m.G1
	if bM == aI {
		V = g
		W = F
		X = G
		Y = aI
		goto b
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	bP = *(*int32)(unsafe.Add(a, _consts[35]))
	U = bP
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2345(m, U, 16820463, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		V = U
		W = ag
		X = ah
		Y = 2
		goto b
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = bU
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn2345(m, ai, 16824208, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		V = ai
		W = aL
		X = aM
		Y = 3
		goto b
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	r = B
	goto v
w:
	if r != 0 {
		w = r
		x = q
		goto A
	}
	if h == 0 {
		K = r
		L = q
		N = e
		O = d
		goto c
	}
	if h&3 != 0 {
		K = r
		L = q
		N = e
		O = d
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if H&31 != 8 {
		K = r
		L = H
		N = e
		O = d
		goto c
	}
	ak = H & 2048
	if ak != 0 {
		aR = c
		ar = ak
		as = H
		at = e
		au = d
		goto R
	}
	al = ak
	am = H
	goto x
y:
	m.StepsLeft = b - 1
	Fn3086(m, h, 1366, 10)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		i = c
		j = al
		k = am
		l = e
		n = d
		o = 2
		goto a
	}
	goto z
B:
	m.StepsLeft = b - 1
	cd = Fn4420(m, h)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		i = c
		j = w
		k = x
		l = e
		n = d
		o = 3
		goto a
	}
	p = cd
	goto C
D:
	if c == 0 {
		y = c
		P = w
		Q = x
		R = p
		S = d
		goto d
	}
	if c&3 != 0 {
		y = c
		P = w
		Q = x
		R = p
		S = d
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if cg&31 != 12 {
		y = c
		P = w
		Q = x
		R = p
		S = d
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aP = aO & -2
	I = aP
	an = aP
	J = aO
	goto E
F:
	Z = an
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 17888916 {
		aq = Z
		goto K
	}
	ao = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if ao != 0 {
		Z = ao
		goto aN
	}
	ap = ao
	goto G
H:
	m.StepsLeft = b - 1
	Fn2371(m, I, 17888916)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		i = c
		j = I
		k = ap
		l = p
		n = J
		o = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aQ = c + 20
	if J&1 == 0 {
		goto aO
	}
	aa = aQ
aP:
	if aa == 0 {
		aS = aa
		aT = I
		aU = aq
		aV = p
		aW = J
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa+108))) = p
	m.StepsLeft = b
	return h
aO:
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aa = cm
	goto aP
M:
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = co
	goto N
O:
	m.StepsLeft = b - 1
	Fn2345(m, ab, 16842935, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		i = ab
		j = K
		k = L
		l = N
		n = O
		o = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ct = *(*int32)(unsafe.Add(a, _consts[36]))
	ac = ct
	goto T
U:
	m.StepsLeft = b - 1
	Fn2345(m, ac, 16831797, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		i = ac
		j = ar
		k = as
		l = at
		n = au
		o = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	Fn2372(m, y, 16820554)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		i = y
		j = P
		k = Q
		l = R
		n = S
		o = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cB = *(*int32)(unsafe.Add(a, _consts[35]))
	av = cB
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2345(m, av, 16820463, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		i = av
		j = aT
		k = aU
		l = aV
		n = aW
		o = 8
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bK, bL, bM, bN, bO, e, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var f, F, am, aF, w, G, aG, Q, x, bY, bZ, b0, b1, b2, b3, b4 int32
	var g, b5, b6, an, aH, b7, ao, aI, b8, b9, y, H, ca, aJ, cb, aK int32
	var cc, cd, ce, cf, cg, aL, ch, ci, R, ap, cj, ck, cl, cm, cn, co int32
	var cp, cq, aM, aN, cr, cs, aO, ct, cu, cv, cw, cx, cy, cz, aP, cA int32
	var cB, cC, aQ, cD, aq, cE, S, cF, T, cG, aR, cH, cI, cJ, cK, cL int32
	var aS, cM, cN, U, aT, cO, cP, cQ, cR, cS, cT, cU, aU, cV, cW, ar int32
	var cX, aV, cY, cZ, aW, c0, c1, c2, c3, c4, c5, c6, aX, c7, c8, c9 int32
	var aY, aZ, da, c, db, V, dc, a0, i, z, j, a1, W, as, dd, de int32
	var X, df, a2, dg, dh, di, dj, dk, dl, dm, k, dn, do, dp, dq, dr int32
	var ds, dt, a3, du, a4, dv, dw, dx, a5, dy, dz, a6, a7, dA, dB, dC int32
	var dD, dE, dF, a8, dG, dH, dI, dJ, dK, a9, dL, Y, dM, d, dN, ba int32
	var bb, bc, A, B, bd, l, C, dO, dP, Z, dQ, at, dR, dS, dT, dU int32
	var dV, aa, dW, dX, dY, dZ, au, ab, be, bf, d0, d1, d2, d3, d4, d5 int32
	var d6, bg, d7, d8, av, bh, aw, ax, d9, bi, bj, ea, eb, bk, ec, ed int32
	var ee, ef, eg, eh, ei, ac, ej, ek, el, bl, em, ad, en, eo, ae, ep int32
	var eq, er, af, es, bm, ay, az, aA, et, D, ag, ah, ai, aj, eu, ev int32
	var ew, ex, bn, ak, bo, bp, bq, br, I, J, K, L, E, N, ey, bs int32
	var ez, eA, bt, bu, aB, bv, bw, bx, by, bz, eB, bA, aC, bB, bC, bD int32
	var bE, bF, eC, eD, O, bG, P, al, eE, bH, aD, eF, bI, bJ, aE, eG int32
	var eH, eI, n, o, p, q, r, s, t, u, eJ, eK, eL, eM, eN, eO int32
	var h, eP, eQ, eR int32
	_ = ev
	v = 0
	bK = m.G1
	if bK == 2 {
		goto j
	}
	f = l0
	F = l1
	am = l2
	aF = v
	w = v
	G = v
	aG = v
	Q = v
	x = v
k:
	bY = m.G1
	if bY == 2 {
		goto l
	}
	g = v
m:
	b5 = m.G1
	if b5 == 0 {
		goto n
	}
	y = aF
	H = aG
o:
	ca = m.G1
	if y != 0 {
		goto p
	}
	aJ = 1
q:
	if aJ != 0 {
		goto r
	}
	S = F
s:
	cF = m.G1
	if cF != 0 {
		goto t
	}
	T = 17889500
u:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	c = G
w:
	db = m.G1
	if db != 0 {
		goto x
	}
	V = base.B2i32(f <= 0)
y:
	dc = m.G1
	if dc == 0 {
		goto z
	}
	a0 = V
A:
	i = f
	z = S
	j = a0
	a1 = w
	W = T
	as = x
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = m.G1
	if dd == 0 {
		goto C
	}
	X = a1
D:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	Y = X
F:
	dM = m.G1
	if dM != 0 {
		goto G
	}
	d = base.B2i32(Y != 2)
H:
	dN = m.G1
	if dN == 0 {
		goto I
	}
	bc = j
	A = Y
	B = W
J:
	bd = i
	l = z
	C = bc
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = m.G1
	if dO == 0 {
		goto L
	}
	Z = bd
M:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
	ad = Z
O:
	en = m.G1
	if en == 0 {
		goto P
	}
	ae = ad
Q:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	af = ae
S:
	es = m.G1
	if es == 0 {
		goto T
	}
	az = l
	aA = C
U:
	et = m.G1
	if et == 0 {
		I = af
		J = az
		K = aA
		L = A
		E = B
		N = d
		goto c
	}
	D = af
	ag = az
	ah = aA
	ai = A
	aj = B
V:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
X:
	ex = m.G1
	if ex == 0 {
		goto Y
	}
	bp = ag
	bq = ah
	br = ai
Z:
	I = D
	J = bp
	K = bq
	L = br
	E = aj
	N = d
c:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
	bt = J
ab:
	bu = I
	aB = bt
	bv = K
	bw = L
	bx = c
	by = E
	bz = N
ac:
	eB = m.G1
	if eB == 0 {
		goto ad
	}
	bA = bu
	aC = aB
	bB = bv
	bC = bw
	bD = bx
	bE = by
	bF = bz
ae:
	eC = m.G1
	if eC == 0 {
		goto af
	}
	aE = bB
ag:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(g == 7) != 0 {
		goto ah
	}
ai:
	eI = m.G1
	if eI == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 36
	bO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = bP
	F = bX
	am = bQ
	aF = bR
	w = bS
	G = bT
	aG = bU
	Q = bV
	x = bW
	goto k
a:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = u
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = t
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 36
	m.StepsLeft = b
	return 0
l:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	g = b4
	goto m
n:
	b6 = m.G0
	an = 16
	aH = b6 - an
	m.G0 = aH
	b7 = m.G0
	ao = b7 - an
	m.G0 = ao
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aI
	b8 = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	m.StepsLeft = b - 1
	b9 = Fn6941(m, b8)
	a = m.M
	b = m.StepsLeft
	m.G0 = ao + an
	y = base.B2i32(base.B2i32(b9 != 0) == 0)
	H = aH
	goto o
p:
	aJ = ca
	goto q
r:
	cb = m.G1
	aK = 0
	if base.B2i32(cb == aK)|base.B2i32(g == aK) != 0 {
		goto ak
	}
	aq = F
al:
	cE = m.G1
	if cE == 0 {
		bu = f
		aB = aq
		bv = y
		bw = w
		bx = G
		by = Q
		bz = x
		goto ac
	}
	S = aq
	goto s
ak:
	cc = m.G1
	if cc == 2 {
		goto am
	}
	R = f
	ap = F
an:
	cj = m.G1
	ck = m.G1
	if ck == 2 {
		goto ao
	}
	aM = 0
ap:
	if base.B2i32(cj == 0)|base.B2i32(aM == 0) != 0 {
		goto aq
	}
	aO = R
ar:
	ct = m.G1
	if ct == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cD = m.G1
	if cD == 1 {
		n = f
		o = F
		p = y
		q = w
		r = G
		s = Q
		t = x
		u = 0
		goto a
	}
	aq = aQ
	goto al
am:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 8
	cg = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(aL)))
	ci = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	R = ch
	ap = ci
	goto an
at:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aN
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = R
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ap
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	aQ = 0
	goto d
ao:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aM = cq
	goto ap
aq:
	aN = 0
	m.StepsLeft = b - 1
	cr = Fn7050(m, R, ap, aN)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto at
	}
	aO = cr
	goto ar
as:
	aQ = aO
	goto d
t:
	T = Q
	goto u
v:
	aR = 0
	cH = m.G1
	if cH == 2 {
		goto au
	}
	U = f
	aT = aR
av:
	cO = m.G1
	if cO == 2 {
		goto aw
	}
	aU = aR
ax:
	cV = m.G1
	if cV == 0 {
		goto ay
	}
	ar = aT
az:
	cX = m.G1
	aV = 0
	if base.B2i32(cX == aV)|base.B2i32(aU == aV) != 0 {
		goto aA
	}
	aW = U
aB:
	c0 = m.G1
	if c0 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aZ = 1
	da = m.G1
	if da == aZ {
		n = f
		o = S
		p = y
		q = w
		r = G
		s = T
		t = x
		u = aZ
		goto a
	}
	c = aY
	goto w
au:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 8
	cL = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aS)))
	cN = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	U = cM
	aT = cN
	goto av
aD:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = U
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ar
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	aY = 0
	goto e
aw:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aU = cU
	goto ax
ay:
	cW = *(*int32)(unsafe.Add(a, _consts[31]))
	ar = cW
	goto az
aA:
	m.StepsLeft = b - 1
	cY = Fn1414(m, ar, U)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aD
	}
	aW = cY
	goto aB
aC:
	aY = aW
	goto e
x:
	V = y
	goto y
z:
	if V != 0 {
		I = f
		J = S
		K = V
		L = w
		E = T
		N = x
		goto c
	}
	a0 = 0
	goto A
C:
	de = *(*int32)(unsafe.Add(a, uint32(z)))
	X = de
	goto D
E:
	a2 = 0
	dg = m.G1
	if dg == 2 {
		goto aE
	}
	k = X
aF:
	dn = m.G1
	if dn == 2 {
		goto aG
	}
	a3 = a2
aH:
	du = m.G1
	if du != 0 {
		goto aI
	}
	a4 = base.B2i32(k == 0)
aJ:
	dv = m.G1
	if dv == 0 {
		goto aK
	}
aL:
	dx = m.G1
	a5 = 0
	if base.B2i32(dx == a5)|base.B2i32(a3 == a5) != 0 {
		goto aM
	}
	a6 = k
aN:
	a7 = a6
aO:
	dA = m.G1
	if dA == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dL = m.G1
	if dL == 1 {
		n = i
		o = z
		p = j
		q = X
		r = c
		s = W
		t = as
		u = 2
		goto a
	}
	Y = a9
	goto F
aE:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	k = dm
	goto aF
aQ:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	a8 = 4
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + a8
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = k
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + a8
	a9 = 0
	goto f
aG:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	a3 = dt
	goto aH
aI:
	a4 = a2
	goto aJ
aK:
	if a4 != 0 {
		goto g
	}
	if k&3 != 0 {
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(k)))
	if dw&31 == 7 {
		a7 = k
		goto aO
	}
g:
	goto aL
aM:
	m.StepsLeft = b - 1
	dy = Fn4449(m, k, 7, 16780924, 3361)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto aQ
	}
	a6 = dy
	goto aN
aP:
	a9 = a7
	goto f
G:
	d = as
	goto H
I:
	if d != 0 {
		D = i
		ag = z
		ah = j
		ai = Y
		aj = W
		goto V
	}
	ba = 17889488
	bb = base.B2i32(i <= j)
	if i <= j {
		I = i
		J = z
		K = j
		L = bb
		E = ba
		N = d
		goto c
	}
	bc = i - j
	A = bb
	B = ba
	goto J
L:
	dP = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = dP
	goto M
N:
	at = 0
	dR = m.G1
	if dR == 2 {
		goto aR
	}
	au = Z
	ab = 3169
	be = at
	bf = at
aS:
	d0 = m.G1
	if d0 == 2 {
		goto aT
	}
	bg = at
aU:
	d7 = m.G1
	if d7 == 0 {
		goto aV
	}
	aw = be
	ax = bf
aW:
	d9 = m.G1
	bi = 0
	if base.B2i32(d9 == bi)|base.B2i32(bg == bi) != 0 {
		goto aX
	}
	bk = ab
aY:
	ec = m.G1
	if ec == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	em = m.G1
	if em == 1 {
		n = Z
		o = l
		p = C
		q = A
		r = c
		s = B
		t = d
		u = 3
		goto a
	}
	ad = bl
	goto O
aR:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 16
	dV = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(aa)))
	dX = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	au = dW
	ab = dX
	be = dZ
	bf = dY
	goto aS
a0:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bj
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = au
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aw
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 16
	bl = 0
	goto h
aT:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bg = d6
	goto aU
aV:
	d8 = m.G0
	av = d8 - 16
	m.G0 = av
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bh
	aw = bh
	ax = av
	goto aW
aX:
	bj = 0
	m.StepsLeft = b - 1
	ea = Fn6988(m, aw, au, ab, bj)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto a0
	}
	bk = ea
	goto aY
aZ:
	m.G0 = ax + 16
	bl = bk
	goto h
P:
	if ad == 0 {
		bA = ad
		aC = l
		bB = C
		bC = A
		bD = c
		bE = B
		bF = d
		goto ae
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = eo
	goto Q
R:
	m.StepsLeft = b - 1
	eq = Fn1428(m, c, ae)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		n = ae
		o = l
		p = C
		q = A
		r = c
		s = B
		t = d
		u = 4
		goto a
	}
	af = eq
	goto S
T:
	bm = l + 4
	ay = C - 1
	if ay != 0 {
		bd = af
		l = bm
		C = ay
		goto K
	}
	az = bm
	aA = ay
	goto U
W:
	m.StepsLeft = b - 1
	ev = Fn1428(m, c, ai)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		n = D
		o = ag
		p = ah
		q = ai
		r = c
		s = aj
		t = d
		u = 5
		goto a
	}
	goto X
Y:
	bn = ag + 4
	ak = ah + 1
	bo = base.B2i32(ak != D)
	if ak != D {
		i = D
		z = bn
		j = ak
		a1 = bo
		W = aj
		as = d
		goto B
	}
	bp = bn
	bq = ak
	br = bo
	goto Z
aa:
	bs = 0
	m.StepsLeft = b - 1
	ez = Fn2288(m, am, bs, bs, c, c, E)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		n = I
		o = J
		p = K
		q = L
		r = c
		s = E
		t = N
		u = 6
		goto a
	}
	bt = ez
	goto ab
ad:
	m.G0 = H + 16
	m.StepsLeft = b
	return aB
af:
	eD = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(aC)))
	if O == 0 {
		goto i
	}
	if O&3 != 0 {
		goto i
	}
	P = O + 4
b:
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if al == 0 {
		goto a1
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if eE&8220 != 0 {
		goto a2
	}
	bI = al
a3:
	bJ = bI
a4:
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	aE = eD
	goto ag
i:
	switch O {
	case 0:
		P = 18652948
		goto b
	default:
	case 2:
		goto a5
	case 6:
		goto a6
	}
	if O&1 != 0 {
		goto a7
	}
	bG = 18654428
a8:
	P = bG
	goto b
a6:
	P = 18652944
	goto b
a5:
	P = 18652940
	goto b
a7:
	bG = 18652876
	goto a8
a1:
	bJ = 0
	goto a4
a2:
	bH = al
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(bH+20)))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if eF&8220 != 0 {
		bH = aD
		goto a9
	}
	bI = aD
	goto a3
ah:
	m.StepsLeft = b - 1
	Fn2345(m, aE, 16935662, H)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		n = bA
		o = aC
		p = aE
		q = bC
		r = bD
		s = bE
		t = bF
		u = 7
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2272(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a6, a7, a8, a9, ba, t, bb, bc, bd, be, bf, c, ar, u, v int32
	var as, bg, bh, bi, bj, bk, bl, bm, d, bn, bo, at, o, n, bp, bq int32
	var au, av, U, D, p, br, E, V, W, bs, aw, bt, bu, ax, bv, ay int32
	var bw, bx, az, e, F, by, bz, bA, bB, bC, bD, aA, bE, bF, G, X int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, aB, bO, bP, aC, bQ, bR, bS, bT int32
	var bU, bV, bW, aD, bX, bY, bZ, aE, aF, b0, H, b1, b2, b3, aG, f int32
	var I, b4, b5, b6, Y, b7, Z, aH, aa, ab, ac, b8, J, b9, ca, cb int32
	var cc, cd, w, ce, cf, cg, ch, ci, ad, K, aI, ae, aJ, cj, ck, cl int32
	var cm, cn, co, cp, af, cq, aK, ag, ah, ai, cr, aL, cs, ct, q, cu int32
	var aM, cv, cw, aN, aj, cx, aO, cy, cz, aP, aQ, aR, cA, cB, cC, cD int32
	var cE, cF, x, cG, cH, cI, aS, cJ, l, cK, aT, ak, L, cL, al, y int32
	var cM, am, aU, cN, cO, an, aV, cP, cQ, ao, aW, cR, cS, aX, N, cT int32
	var ap, aY, O, cU, cV, cW, aZ, cX, cY, r, cZ, c0, c1, c2, c3, c4 int32
	var a0, c5, c6, P, aq, c7, c8, c9, da, db, dc, dd, de, a1, df, dg int32
	var a2, dh, di, dj, dk, dl, dm, dn, a3, do, dp, dq, a4, dr, Q, ds int32
	var dt, z, du, dv, dw, A, dx, a5, dy, dz, dA, B, R, S, T, dB int32
	var dC, dD, g, h, i, j, k, dE, dF, dG, dH, dI, dJ, C, dK, dL int32
	var dM int32
	_ = dy
	s = 0
	a6 = m.G1
	if a6 == 2 {
		goto i
	}
	c = l0
	ar = s
	u = s
	v = s
	as = s
j:
	bg = m.G1
	if bg == 2 {
		goto k
	}
	d = s
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	o = ar
	n = as
n:
	bp = m.G1
	if bp == 0 {
		goto o
	}
	U = o
	D = u
	p = v
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	W = U
r:
	bs = m.G1
	aw = 0
	if base.B2i32(bs == aw)|base.B2i32(d == aw) != 0 {
		goto s
	}
t:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	ax = W
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	e = ax
	F = D
x:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	H = c
z:
	b1 = m.G1
	if b1 == 0 {
		goto A
	}
	f = H
	I = F
B:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	Y = p
D:
	b7 = m.G1
	if b7 == 0 {
		goto E
	}
	ab = I
	ac = Y
F:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
	l = ac
H:
	cK = m.G1
	if cK == 0 {
		goto I
	}
	O = ab
J:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
	aZ = O
L:
	cX = m.G1
	if cX == 0 {
		goto M
	}
	r = aZ
N:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
	Q = f
P:
	ds = m.G1
	if ds == 0 {
		goto Q
	}
	z = e
R:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(d == 6) != 0 {
		goto S
	}
	A = Q
T:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(d == 7) != 0 {
		goto U
	}
V:
	dA = m.G1
	if dA == 0 {
		goto W
	}
	B = A
	R = z
	S = r
	T = l
b:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(d == 8) != 0 {
		goto X
	}
Y:
	dD = m.G1
	if dD == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 20
	ba = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	be = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c = bb
	ar = bc
	u = bd
	v = bf
	as = be
	goto j
a:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = k
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 20
	m.StepsLeft = b
	return 0
k:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	d = bm
	goto l
m:
	bo = m.G0
	at = bo - 16
	m.G0 = at
	o = base.B2i32(c == 0)
	n = at
	goto n
o:
	if o != 0 {
		B = c
		R = o
		S = u
		T = v
		goto b
	}
	if c&3 != 0 {
		B = c
		R = o
		S = u
		T = v
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq&31 != 12 {
		B = c
		R = o
		S = u
		T = v
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = au & -2
	U = av
	D = av
	p = au
	goto p
q:
	E = U
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 17889008 {
		ax = E
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if V != 0 {
		E = V
		goto aa
	}
	W = V
	goto r
s:
	m.StepsLeft = b - 1
	Fn2371(m, D, 17889008)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		g = c
		h = W
		i = D
		j = p
		k = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ay = c + 20
	bw = *(*int32)(unsafe.Add(a, _consts[37]))
	if p&1 != 0 {
		goto ab
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bx
ac:
	e = az
	F = bw
	goto x
ab:
	az = ay
	goto ac
y:
	bz = m.G1
	if bz == 2 {
		goto ad
	}
	G = c
	X = F
ae:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto af
	}
	aB = 0
ag:
	if base.B2i32(bG == 0)|base.B2i32(aB == 0) != 0 {
		goto ah
	}
	aC = G
ai:
	bQ = m.G1
	if bQ == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aF = 1
	b0 = m.G1
	if b0 == aF {
		g = c
		h = e
		i = F
		j = p
		k = aF
		goto a
	}
	H = aE
	goto z
ad:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(aA)))
	bF = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	G = bE
	X = bF
	goto ae
ak:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = G
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = X
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	aE = 0
	goto c
af:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aB = bN
	goto ag
ah:
	m.StepsLeft = b - 1
	bO = Fn6838(m, G, X, 2)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto ak
	}
	aC = bO
	goto ai
aj:
	aE = aC
	goto c
A:
	b2 = *(*int32)(unsafe.Add(a, _consts[38]))
	if H == 2 {
		goto al
	}
	aG = H
am:
	f = aG
	I = b2
	goto B
al:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = b3
	goto am
C:
	m.StepsLeft = b - 1
	b5 = Fn4428(m, f, I)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		g = f
		h = e
		i = I
		j = p
		k = 2
		goto a
	}
	Y = b5
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	Z = Y & -3
	if Z != 0 {
		goto an
	}
	aH = 16976656
ao:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aH
	if Z != 0 {
		goto ap
	}
	aa = 16976656
aq:
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	ab = aa
	ac = Z
	goto F
an:
	aH = 16943024
	goto ao
ap:
	aa = 16943073
	goto aq
G:
	J = 0
	b9 = m.G1
	if b9 == 2 {
		goto ar
	}
	ad = 16924709
	K = n
	aI = J
	ae = J
	aJ = J
as:
	cj = m.G1
	if cj == 2 {
		goto at
	}
	af = J
au:
	cq = m.G1
	if cq == 0 {
		goto av
	}
	ah = aI
	ai = aJ
aw:
	cr = m.G1
	aL = 0
	if base.B2i32(cr == aL)|base.B2i32(af == aL) != 0 {
		goto ax
	}
	q = ah
ay:
	cu = m.G1
	if cu == 0 {
		goto az
	}
	aj = ae
aA:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(af == 1) != 0 {
		goto aB
	}
aC:
	cz = m.G1
	if cz == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cJ = m.G1
	if cJ == 1 {
		g = f
		h = e
		i = ab
		j = ac
		k = 3
		goto a
	}
	l = aS
	goto H
ar:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 20
	cd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	cf = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ad = ce
	K = ci
	aI = cf
	ae = cg
	aJ = ch
	goto as
e:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aR
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ad
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ai
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 20
	aS = 0
	goto d
at:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	af = cp
	goto au
av:
	aK = m.G0
	ag = aK - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = K
	ah = aK
	ai = ag
	goto aw
ax:
	m.StepsLeft = b - 1
	cs = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		aP = ah
		aQ = ae
		aR = 0
		goto e
	}
	q = cs
	goto ay
az:
	aM = q + 16
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if cv&32 != 0 {
		goto aE
	}
	aN = aM
aF:
	aj = aN
	goto aA
aE:
	cw = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = cw
	goto aF
aB:
	m.StepsLeft = b - 1
	Fn5799(m, q, aj, ad, K)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cy = m.G1
	if cy == aO {
		aP = q
		aQ = aj
		aR = aO
		goto e
	}
	goto aC
aD:
	m.G0 = ai + 16
	aS = q
	goto d
I:
	aT = 4
	ak = *(*int32)(unsafe.Add(a, uint32(e+aT)))
	L = 0
	cL = m.G0
	al = cL - 16
	if 174 < uint32(ak) {
		goto aG
	}
	y = ak
aH:
	if y == 0 {
		ap = L
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(cM) <= uint32(y) {
		ap = L
		goto f
	}
	am = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	aU = am + 20
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(am+16))))
	if cN&1 == 0 {
		goto aI
	}
	an = aU
aJ:
	aV = int32(uint32(y) >> 9)
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(cP) <= uint32(aV) {
		N = L
		goto g
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(an+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(cQ+aV<<2)))
	if ao == 0 {
		N = L
		goto g
	}
	aW = ao + 20
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(ao+16))))
	if cR&1 != 0 {
		goto aK
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = cS
aL:
	N = aX + y&511<<3 + 8
g:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = al + 12
	if N == 0 {
		goto aM
	}
	cT = *(*int32)(unsafe.Add(a, uint32(N+4)))
	ap = cT
f:
	aY = ap
aN:
	O = aY
	goto J
aG:
	y = int32(uint32(ak) >> (uint(aT) % 32))
	goto aH
aI:
	cO = *(*int32)(unsafe.Add(a, uint32(aU)))
	an = cO
	goto aJ
aK:
	aX = aW
	goto aL
aM:
	aY = 0
	goto aN
K:
	m.StepsLeft = b - 1
	cV = Fn5987(m, l, O)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		g = f
		h = e
		i = O
		j = l
		k = 4
		goto a
	}
	aZ = cV
	goto L
M:
	cY = *(*int32)(unsafe.Add(a, _consts[39]))
	r = cY
	goto N
O:
	c0 = m.G1
	if c0 == 2 {
		goto aO
	}
	P = f
	aq = r
aP:
	c7 = m.G1
	c8 = m.G1
	if c8 == 2 {
		goto aQ
	}
	a1 = 0
aR:
	if base.B2i32(c7 == 0)|base.B2i32(a1 == 0) != 0 {
		goto aS
	}
	a2 = P
aT:
	dh = m.G1
	if dh == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dr = m.G1
	if dr == 1 {
		g = f
		h = e
		i = r
		j = l
		k = 5
		goto a
	}
	Q = a4
	goto P
aO:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	c6 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	P = c5
	aq = c6
	goto aP
aV:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = P
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = aq
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 8
	a4 = 0
	goto h
aQ:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a1 = de
	goto aR
aS:
	m.StepsLeft = b - 1
	df = Fn6838(m, P, aq, 2)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aV
	}
	a2 = df
	goto aT
aU:
	a4 = a2
	goto h
Q:
	dt = *(*int32)(unsafe.Add(a, uint32(e+8)))
	z = dt
	goto R
S:
	m.StepsLeft = b - 1
	dv = Fn2300(m, Q, l, z)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		g = Q
		h = z
		i = r
		j = l
		k = 6
		goto a
	}
	A = dv
	goto T
U:
	a5 = 1
	m.StepsLeft = b - 1
	dy = Fn5919(m, A, 16943024, a5)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == a5 {
		g = A
		h = z
		i = r
		j = l
		k = 7
		goto a
	}
	goto V
W:
	m.G0 = n + 16
	m.StepsLeft = b
	return A
X:
	m.StepsLeft = b - 1
	Fn2372(m, B, 16813977)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		g = B
		h = R
		i = S
		j = T
		k = 8
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, bK, bL, bM, bN, bO, q, bP, bQ, bR, bS, bT, bU, aT, c, y int32
	var z, aU, A, bV, bW, bX, bY, bZ, b0, b1, d, b2, b3, aV, O, B int32
	var b4, aW, aX, b5, aY, aZ, ag, C, n, b6, D, a0, ah, ai, aj, b7 int32
	var a1, b8, b9, a2, E, ca, a3, cb, r, a4, a5, e, ak, cc, P, cd int32
	var ce, cf, cg, ch, s, ci, cj, ck, cl, cm, cn, al, Q, am, F, an int32
	var a6, co, cp, cq, cr, cs, ct, cu, ao, cv, cw, o, ap, R, aq, G int32
	var cx, a7, ar, cy, a8, a9, cz, cA, as, cB, ba, at, au, cC, cD, bb int32
	var cE, bc, cF, bd, be, bf, bg, cG, cH, cI, cJ, cK, cL, t, cM, cN int32
	var cO, bh, bi, cP, p, cQ, cR, S, T, cS, bj, cT, cU, cV, cW, cX int32
	var U, cY, cZ, c0, c1, av, V, W, bk, c2, c3, c4, c5, c6, c7, c8 int32
	var aw, c9, da, bl, H, db, bm, dc, dd, ax, de, ay, df, az, dg, dh int32
	var bn, di, bo, bp, dj, dk, dl, dm, dn, do, X, dp, dq, dr, bq, ds int32
	var f, dt, u, du, dv, dw, dx, br, dy, bs, bt, aA, v, dz, dA, Y int32
	var dB, dC, dD, dE, dF, dG, aB, dH, dI, dJ, Z, aC, aa, dK, dL, dM int32
	var dN, dO, dP, dQ, aD, dR, bu, dS, dT, dU, bv, dV, dW, bw, dX, dY int32
	var dZ, d0, d1, d2, aE, d3, d4, d5, bx, d6, by, d7, ab, d8, aF, d9 int32
	var ea, eb, ec, ed, ac, ee, ef, eg, eh, aG, aH, bz, bA, ei, ej, ek int32
	var el, em, en, eo, aI, ep, eq, bB, er, aJ, I, es, et, ad, eu, bC int32
	var bD, ev, ew, ae, ex, bE, ey, bF, aK, ez, eA, bG, eB, bH, bI, eC int32
	var eD, eE, eF, eG, eH, af, eI, eJ, eK, bJ, eL, aL, eM, J, w, K int32
	var L, N, eN, eO, eP, aM, aN, aO, aP, aQ, eQ, eR, aR, eS, eT, eU int32
	var g, h, i, j, k, l, eV, eW, eX, eY, eZ, e0, x, e1, e2, e3 int32
	_ = dU
	aS = 0
	bK = m.G1
	if bK == 2 {
		goto m
	}
	aT = l0
	c = l1
	y = l2
	z = l3
	aU = l4
	A = aS
n:
	bV = m.G1
	if bV == 2 {
		goto o
	}
	d = aS
p:
	b2 = m.G1
	if b2 == 0 {
		goto q
	}
	O = aT
	B = aU
r:
	b4 = m.G1
	if b4 == 0 {
		goto s
	}
	ag = O
	C = y
	n = z
t:
	b6 = m.G1
	if b6 == 0 {
		goto u
	}
	ai = ag
	aj = A
v:
	b7 = m.G1
	a1 = 0
	if base.B2i32(b7 == a1)|base.B2i32(d == a1) != 0 {
		goto w
	}
x:
	b9 = m.G1
	if b9 == 0 {
		goto y
	}
	a2 = ai
	E = aj
z:
	ca = m.G1
	if ca == 0 {
		goto A
	}
	e = a2
	ak = C
B:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 1) != 0 {
		goto C
	}
	p = ak
D:
	cQ = m.G1
	if cQ == 0 {
		goto E
	}
	S = n
	T = E
F:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(d == 2) != 0 {
		goto G
	}
	f = S
H:
	dt = m.G1
	if dt == 0 {
		goto I
	}
	u = T
J:
	du = m.G1
	if du == 0 {
		goto K
	}
L:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
N:
	dx = m.G1
	if dx == 0 {
		goto O
	}
	bs = e
	bt = f
P:
	aA = bs
	v = bt
c:
	dz = m.G1
	if dz == 0 {
		goto Q
	}
	Y = aA
R:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	by = Y
T:
	d7 = m.G1
	if d7 != 0 {
		goto U
	}
	ab = B + 12
V:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(d == 5) != 0 {
		goto W
	}
	aL = c
X:
	eM = m.G1
	if eM == 0 {
		goto Y
	}
	J = ab
	w = aL
	K = p
	L = v
	N = u
b:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(d == 6) != 0 {
		goto Z
	}
aa:
	eP = m.G1
	if eP == 0 {
		goto ab
	}
	aM = J
	aN = w
	aO = K
	aP = L
	aQ = N
d:
	eQ = m.G1
	if eQ == 0 {
		goto ac
	}
	aR = aM
ad:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
af:
	eU = m.G1
	if eU == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 24
	bO = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aT = bP
	c = bU
	y = bQ
	z = bR
	aU = bS
	A = bT
	goto n
a:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = l
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = k
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 24
	m.StepsLeft = b
	return 0
o:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	d = b1
	goto p
q:
	b3 = m.G0
	aV = b3 - 16
	m.G0 = aV
	O = base.B2i32(c == 0)
	B = aV
	goto r
s:
	if O != 0 {
		J = O
		w = c
		K = y
		L = z
		N = A
		goto b
	}
	aW = c & 3
	if aW != 0 {
		J = aW
		w = c
		K = y
		L = z
		N = A
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	b5 = base.B2i32(aX&31 != 12)
	if aX&31 != 12 {
		J = b5
		w = c
		K = y
		L = z
		N = A
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aZ = aY & -2
	ag = aZ
	C = aZ
	n = aY
	goto t
u:
	D = ag
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = base.B2i32(D == 17889008)
	if D == 17889008 {
		a2 = D
		E = a0
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if ah != 0 {
		D = ah
		goto ah
	}
	ai = ah
	aj = a0
	goto v
w:
	m.StepsLeft = b - 1
	Fn2371(m, C, 17889008)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		g = ai
		h = c
		i = C
		j = n
		k = aj
		l = 0
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a3 = c + 20
	if n&1 == 0 {
		goto ai
	}
	r = a3
aj:
	if r == 0 {
		aM = r
		aN = c
		aO = C
		aP = n
		aQ = E
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	a5 = base.B2i32(a4 == 10)
	if a4 == 10 {
		aM = r
		aN = c
		aO = a5
		aP = n
		aQ = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 2
	e = r
	ak = a5
	goto B
ai:
	cb = *(*int32)(unsafe.Add(a, uint32(a3)))
	r = cb
	goto aj
C:
	P = 0
	cd = m.G1
	if cd == 2 {
		goto ak
	}
	al = c
	Q = 3169
	am = P
	F = 1500
	an = c
	a6 = P
al:
	co = m.G1
	if co == 2 {
		goto am
	}
	ao = P
an:
	cv = m.G1
	if cv == 0 {
		goto ao
	}
	R = al
	aq = am
	G = a6
ap:
	cx = m.G1
	if R != 0 {
		goto aq
	}
	a7 = 1
ar:
	ar = 0
	cy = m.G1
	if base.B2i32(cy == ar)|base.B2i32(ao == ar) != 0 {
		goto as
	}
	a8 = ar
at:
	if a8 != 0 {
		goto au
	}
	as = aq
av:
	cB = m.G1
	if cB == 0 {
		goto aw
	}
	at = R
	au = Q
ax:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(ao == 1) != 0 {
		goto ay
	}
	bc = F
az:
	cF = m.G1
	if cF == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bi = 1
	cP = m.G1
	if cP == bi {
		g = e
		h = c
		i = ak
		j = n
		k = E
		l = bi
		goto a
	}
	p = bh
	goto D
ak:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 24
	ch = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(s)))
	cj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(s)+20))
	al = ci
	Q = cj
	am = ck
	F = cl
	an = cm
	a6 = cn
	goto al
f:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = bg
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = G
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 24
	bh = 0
	goto e
am:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	ao = cu
	goto an
ao:
	cw = m.G0
	o = cw - 32
	m.G0 = o
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = al
	R = base.B2i32(F == ap)
	aq = ap
	G = o
	goto ap
aq:
	a7 = cx
	goto ar
as:
	a8 = a7
	goto at
au:
	a9 = 0
	m.StepsLeft = b - 1
	cz = Fn4766(m, F, an, a9, -1)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		bd = R
		be = Q
		bf = aq
		bg = a9
		goto f
	}
	as = cz
	goto av
aw:
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = ba
	at = G + 8
	au = ba
	goto ax
ay:
	m.StepsLeft = b - 1
	cD = Fn7136(m, 4055, at, as, au)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cE = m.G1
	if cE == bb {
		bd = at
		be = au
		bf = as
		bg = bb
		goto f
	}
	bc = cD
	goto az
aA:
	m.G0 = G + 32
	bh = bc
	goto e
E:
	cR = *(*int32)(unsafe.Add(a, _consts[40]))
	S = cR
	T = e + 28
	goto F
G:
	bj = 0
	cT = m.G1
	if cT == 2 {
		goto aB
	}
	av = S
	V = 16873839
	W = 24
	bk = bj
aC:
	c2 = m.G1
	if c2 == 2 {
		goto aD
	}
	aw = bj
aE:
	c9 = m.G1
	if c9 == 0 {
		goto aF
	}
	H = bk
aG:
	db = m.G1
	bm = 0
	if base.B2i32(db == bm)|base.B2i32(aw == bm) != 0 {
		goto aH
	}
	ax = V
aI:
	de = m.G1
	if de == 0 {
		goto aJ
	}
	ay = ax
aK:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(aw == 1) != 0 {
		goto aL
	}
	bn = W
aM:
	di = m.G1
	if di == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ds = m.G1
	if ds == 1 {
		g = e
		h = c
		i = p
		j = S
		k = T
		l = 2
		goto a
	}
	f = bq
	goto H
aB:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(U)))
	cZ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	av = cY
	V = c1
	W = cZ
	bk = c0
	goto aC
h:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bp
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(X))) = av
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = H
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	bq = 0
	goto g
aD:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	aw = c8
	goto aE
aF:
	da = m.G0
	bl = da - 16
	m.G0 = bl
	H = bl
	goto aG
aH:
	m.StepsLeft = b - 1
	dc = Fn5897(m, V, W)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		bo = V
		bp = 0
		goto h
	}
	ax = dc
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ax
	ay = H + 12
	goto aK
aL:
	az = 1
	m.StepsLeft = b - 1
	dg = Fn4440(m, az, ay, av)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == az {
		bo = ay
		bp = az
		goto h
	}
	bn = dg
	goto aM
aN:
	m.G0 = H + 16
	bq = bn
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(T))) = f
	u = base.B2i32(f == 0)
	goto J
K:
	if u != 0 {
		aA = e
		v = f
		goto c
	}
	if f&3 != 0 {
		aA = e
		v = f
		goto c
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn2819(m, c, f)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		g = e
		h = c
		i = p
		j = f
		k = u
		l = 3
		goto a
	}
	goto N
O:
	br = e + 28
	dy = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = br
	bt = dy
	goto P
Q:
	dA = *(*int32)(unsafe.Add(a, _consts[41]))
	Y = dA
	goto R
S:
	dC = m.G1
	if dC == 2 {
		goto aO
	}
	Z = v
	aC = Y
	aa = p
aP:
	dK = m.G1
	if dK == 2 {
		goto aQ
	}
	aD = 0
aR:
	dR = m.G1
	bu = 0
	if base.B2i32(dR == bu)|base.B2i32(aD == bu) != 0 {
		goto aS
	}
aT:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(aD == 1) != 0 {
		goto aU
	}
aV:
	dW = m.G1
	if dW == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d6 = m.G1
	if d6 == 1 {
		g = Y
		h = c
		i = p
		j = v
		k = u
		l = 4
		goto a
	}
	by = bx
	goto T
aO:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 12
	dG = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(aB)))
	dI = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	Z = dH
	aC = dI
	aa = dJ
	goto aP
j:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bw
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = Z
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aa
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	bx = 0
	goto i
aQ:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	aD = dQ
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn6851(m, Z)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bw = 0
		goto j
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	dU = Fn6854(m, Z, aC, aa)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dV = m.G1
	if dV == bv {
		bw = bv
		goto j
	}
	goto aV
aW:
	bx = aa
	goto i
U:
	ab = by
	goto V
W:
	aF = 0
	d9 = m.G1
	if d9 == 2 {
		goto aX
	}
	aG = ab
	aH = 1
	bz = aF
	bA = aF
aY:
	ei = m.G1
	if ei == 2 {
		goto aZ
	}
	aI = aF
a0:
	ep = m.G1
	if ep == 0 {
		goto a1
	}
	aJ = bz
	I = bA
a2:
	es = m.G1
	if es == 0 {
		goto a3
	}
	ad = aH
a4:
	eu = m.G1
	bC = 0
	if base.B2i32(eu == bC)|base.B2i32(aI == bC) != 0 {
		goto a5
	}
a6:
	ew = m.G1
	if ew == 0 {
		goto a7
	}
	ae = ad
a8:
	ex = m.G1
	if ex == 0 {
		goto a9
	}
ba:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(aI == 1) != 0 {
		goto bb
	}
	bG = ae
bc:
	eB = m.G1
	if eB == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eL = m.G1
	if eL == 1 {
		g = ab
		h = c
		i = p
		j = v
		k = u
		l = 5
		goto a
	}
	aL = bJ
	goto X
aX:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 16
	ed = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(ac)))
	ef = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	aG = ef
	aH = ee
	bz = eh
	bA = eg
	goto aY
l:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = bI
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bH
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aJ
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 16
	bJ = 0
	goto k
aZ:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	aI = eo
	goto a0
a1:
	eq = *(*int32)(unsafe.Add(a, _consts[2]))
	bB = *(*int32)(unsafe.Add(a, uint32(eq+24)))
	er = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[42])))
	aJ = bB + 49372
	I = er
	goto a2
a3:
	if I != 0 {
		ae = aH
		goto a8
	}
	et = *(*int32)(unsafe.Add(a, _consts[35]))
	ad = et
	goto a4
a5:
	bD = 0
	m.StepsLeft = b - 1
	Fn2345(m, ad, 16820520, bD)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		bH = ad
		bI = bD
		goto l
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[43]))) = bE
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bE
	goto ba
bb:
	bF = 0
	aK = 1
	m.StepsLeft = b - 1
	ez = Fn2153(m, I, ae, aG, bF, bF, aK)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == aK {
		bH = ae
		bI = aK
		goto l
	}
	bG = ez
	goto bc
bd:
	bJ = bG
	goto k
Y:
	m.G0 = B + 16
	m.StepsLeft = b
	return aL
Z:
	m.StepsLeft = b - 1
	Fn2372(m, w, 16813977)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		g = J
		h = w
		i = K
		j = L
		k = N
		l = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	eR = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = eR
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2345(m, aR, 16813940, 0)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		g = aR
		h = aN
		i = aO
		j = aP
		k = aQ
		l = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2404(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cq, cr, cs, ct, cu, F, cv, cw, cx, cy, j, a3, a4, a5, cz int32
	var cA, cB, cC, cD, cE, cF, e, cG, cH, a6, a7, p, cI, k, aj, t int32
	var cJ, a8, ak, cK, cL, cM, cN, cO, al, cP, cQ, cR, l, a9, am, cS int32
	var cT, cU, cV, cW, cX, cY, an, cZ, c0, ba, bb, c1, ao, ap, c2, bc int32
	var aq, c3, c4, o, c5, ar, c6, c7, c8, c9, bd, da, be, bf, db, bg int32
	var bh, bi, dc, dd, de, df, dg, dh, as, di, dj, dk, at, dl, d, dm int32
	var dn, u, do, bj, dp, G, dq, dr, ds, dt, du, H, dv, dw, dx, dy int32
	var au, bk, bl, bm, dz, dA, dB, dC, dD, dE, dF, av, dG, dH, aw, dI int32
	var I, J, ax, K, dJ, bn, dK, dL, L, dM, dN, bo, bp, dO, dP, bq int32
	var dQ, br, bs, dR, bt, bu, dS, dT, dU, dV, dW, dX, N, dY, dZ, d0 int32
	var bv, bw, d1, ay, d2, az, d3, bx, v, d4, d5, d6, d7, d8, w, d9 int32
	var ea, eb, ec, ed, O, by, bz, bA, bB, ee, ef, eg, eh, ei, ej, ek int32
	var P, el, em, bC, bD, bE, aA, en, eo, x, y, z, Q, ep, bF, R int32
	var eq, bG, er, es, A, et, bH, q, bI, eu, bJ, S, ev, ew, bK, ex int32
	var r, ey, aB, ez, bL, eA, eB, aC, eC, eD, bM, eE, aD, aE, aF, aG int32
	var eF, eG, eH, eI, eJ, eK, B, eL, eM, eN, bN, eO, T, eP, eQ, eR int32
	var c, eS, U, eT, eU, eV, eW, eX, V, eY, eZ, e0, e1, aH, bO, bP int32
	var bQ, e2, e3, e4, e5, e6, e7, e8, aI, e9, fa, aJ, fb, W, X, aK int32
	var Y, fc, bR, fd, fe, Z, ff, fg, bS, bT, fh, fi, bU, fj, bV, bW int32
	var fk, bX, bY, fl, fm, fn, fo, fp, fq, aa, fr, fs, ft, bZ, fu, ab int32
	var fv, fw, fx, aL, fy, b0, fz, fA, fB, fC, fD, aM, fE, fF, fG, ac int32
	var aN, b1, fH, fI, fJ, fK, fL, fM, fN, b2, fO, fP, aO, fQ, b3, b4 int32
	var fR, fS, b5, fT, fU, fV, fW, fX, fY, fZ, aP, f0, f1, f2, b6, f3 int32
	var ad, f4, aQ, f5, f6, f7, f8, f9, aR, ga, gb, gc, aS, n, b7, gd int32
	var ge, gf, gg, gh, gi, gj, aT, gk, gl, aU, b8, ae, gm, gn, gp, b9 int32
	var gq, gr, aV, gs, af, gt, ca, gu, cb, gv, cc, gw, cd, ce, cf, gx int32
	var gy, gz, gA, gB, gC, aW, gD, gE, gF, cg, gG, aX, gH, s, gI, gJ int32
	var ch, gK, gL, gM, gN, gO, ag, gP, gQ, gR, gS, aY, aZ, C, ci, gT int32
	var gU, gV, gW, gX, gY, gZ, cj, g0, g1, a0, a1, g2, ck, g3, g4, cl int32
	var g5, g6, g7, g8, g9, ha, hb, ah, hc, hd, he, cm, hf, a2, hg, D int32
	var hh, hi, hj, hk, hl, hm, cn, hn, co, ho, hp, cp, hq, f, g, h int32
	var i, hr, hs, ht, hu, hv, hw, ai, hx, hy, hz int32
	_, _, _ = hi, hl, ho
	E = 0
	cq = m.G1
	if cq == 2 {
		goto s
	}
	j = l0
	a3 = E
	a4 = E
	a5 = E
t:
	cz = m.G1
	if cz == 2 {
		goto u
	}
	e = E
v:
	cG = m.G1
	if cG == 0 {
		goto w
	}
	k = a3
	aj = a4
	t = a5
x:
	cJ = m.G1
	a8 = 0
	if base.B2i32(cJ == a8)|base.B2i32(e == a8) != 0 {
		goto y
	}
	d = aj
z:
	dm = m.G1
	if dm == 0 {
		goto A
	}
	u = j
B:
	do = m.G1
	if u != 0 {
		goto C
	}
	bj = 1
D:
	if bj != 0 {
		goto E
	}
	az = u
F:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	T = az
H:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	c = T
J:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	ab = k
L:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
	aL = ab
N:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(e == 6) != 0 {
		goto O
	}
	ad = aL
P:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(e == 7) != 0 {
		goto Q
	}
	aX = ad
R:
	gH = m.G1
	if gH != 0 {
		goto S
	}
	s = base.B2i32(aX&-3 == 0)
T:
	gI = m.G1
	if gI == 0 {
		goto U
	}
V:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(e == 8) != 0 {
		goto W
	}
	a2 = d
X:
	hg = m.G1
	if hg == 0 {
		cn = a2
		goto Y
	}
	D = a2
Z:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(e == 9) != 0 {
		goto aa
	}
ab:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(e == 10) != 0 {
		goto ac
	}
ad:
	cn = D
Y:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(e == 11) != 0 {
		goto ae
	}
af:
	cp = c
ag:
	hq = m.G1
	if hq == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	cw = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(F)+4))
	j = cv
	a3 = cy
	a4 = cw
	a5 = cx
	goto t
a:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = i
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = f
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = t
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 16
	m.StepsLeft = b
	return 0
u:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	e = cF
	goto v
w:
	cH = m.G0
	a6 = cH - 16
	m.G0 = a6
	if j == 0 {
		goto f
	}
	if j&3 != 0 {
		goto f
	}
	p = j + 4
b:
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	k = cI
	aj = p
	t = a6
	goto x
f:
	switch j {
	case 0:
		p = 18652948
		goto b
	default:
	case 2:
		goto ai
	case 6:
		goto aj
	}
	if j&1 != 0 {
		goto ak
	}
	a7 = 18654428
al:
	p = a7
	goto b
aj:
	p = 18652944
	goto b
ai:
	p = 18652940
	goto b
ak:
	a7 = 18652876
	goto al
y:
	ak = 0
	cK = m.G1
	if cK == 2 {
		goto am
	}
	l = j
	a9 = ak
	am = ak
an:
	cS = m.G1
	if cS == 2 {
		goto ao
	}
	an = ak
ap:
	cZ = m.G1
	if cZ == 0 {
		goto aq
	}
	ap = a9
ar:
	c2 = m.G1
	bc = 0
	if base.B2i32(c2 == bc)|base.B2i32(an == bc) != 0 {
		goto as
	}
	o = ap
at:
	c5 = m.G1
	if c5 != 0 {
		goto au
	}
	ar = base.B2i32(o == 0)
av:
	c6 = m.G1
	if c6 == 0 {
		goto aw
	}
ax:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(an == 1) != 0 {
		goto ay
	}
	be = o
az:
	bf = be
aA:
	db = m.G1
	if db == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dl = m.G1
	if dl == 1 {
		f = j
		g = k
		h = aj
		i = 0
		goto a
	}
	d = at
	goto z
am:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(al)))
	cQ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(al)+4))
	l = cP
	a9 = cR
	am = cQ
	goto an
g:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = bi
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(as))) = l
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bh
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	at = 0
	goto c
ao:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	an = cY
	goto ap
aq:
	c0 = base.B2i32(l == 0)
	if l == 0 {
		ao = c0
		goto d
	}
	ba = l & 3
	if ba != 0 {
		ao = ba
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	c1 = base.B2i32(bb&31 != 5)
	if bb&31 != 5 {
		ao = c1
		goto d
	}
	at = l
	goto c
d:
	ap = ao
	goto ar
as:
	aq = 0
	m.StepsLeft = b - 1
	c3 = Fn6978(m, l, 3473, aq, aq)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		bg = ap
		bh = am
		bi = aq
		goto g
	}
	o = c3
	goto at
au:
	ar = am
	goto av
aw:
	if ar != 0 {
		goto h
	}
	if o&3 != 0 {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if c7&31 == 5 {
		bf = o
		goto aA
	}
h:
	goto ax
ay:
	m.StepsLeft = b - 1
	c9 = Fn4425(m, l)
	a = m.M
	b = m.StepsLeft
	bd = 1
	da = m.G1
	if da == bd {
		bg = o
		bh = ar
		bi = bd
		goto g
	}
	be = c9
	goto az
aB:
	at = bf
	goto c
A:
	dn = *(*int32)(unsafe.Add(a, uint32(d+12)))
	u = dn
	goto B
C:
	bj = do
	goto D
E:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 1) != 0 {
		goto aC
	}
	ay = u
aD:
	d2 = m.G1
	if d2 == 0 {
		cp = ay
		goto ag
	}
	az = ay
	goto F
aC:
	G = 0
	dq = m.G1
	if dq == 2 {
		goto aE
	}
	au = k
	bk = G
	bl = G
	bm = G
aF:
	dz = m.G1
	if dz == 2 {
		goto aG
	}
	av = G
aH:
	dG = m.G1
	if dG == 0 {
		goto aI
	}
	I = au
	J = bk
	ax = bl
	K = bm
aJ:
	dJ = m.G1
	bn = 0
	if base.B2i32(dJ == bn)|base.B2i32(av == bn) != 0 {
		goto aK
	}
	L = I
aL:
	dM = m.G1
	dN = m.G1
	if dN != 0 {
		goto aM
	}
	bo = base.B2i32(L == 2)
aN:
	if bo != 0 {
		goto aO
	}
	bp = 1
aP:
	if bp != 0 {
		goto aQ
	}
	bs = J
aR:
	dR = m.G1
	if dR == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bw = 1
	d1 = m.G1
	if d1 == bw {
		f = u
		g = k
		h = d
		i = bw
		goto a
	}
	ay = bv
	goto aD
aE:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 16
	du = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(H)))
	dw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(H)+8))
	au = dv
	bk = dy
	bl = dw
	bm = dx
	goto aF
j:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bu
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = K
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	bv = 0
	goto i
aG:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	av = dF
	goto aH
aI:
	dH = m.G0
	aw = dH - 16
	m.G0 = aw
	m.StepsLeft = b - 1
	dI = Fn4409(m, au)
	a = m.M
	b = m.StepsLeft
	I = dI
	J = 2
	ax = aw
	K = aw + 15
	goto aJ
aK:
	m.StepsLeft = b - 1
	dK = Fn6783(m, I, K, 3956)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bt = I
		bu = 0
		goto j
	}
	L = dK
	goto aL
aM:
	bo = K
	goto aN
aO:
	bp = dM
	goto aP
aQ:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(av == 1) != 0 {
		goto aT
	}
	br = J
aU:
	bs = br
	goto aR
aT:
	m.StepsLeft = b - 1
	dP = Fn5914(m, L)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dQ = m.G1
	if dQ == bq {
		bt = L
		bu = bq
		goto j
	}
	br = dP
	goto aU
aS:
	m.G0 = ax + 16
	bv = bs
	goto i
G:
	bx = 2
	v = 0
	d4 = m.G1
	if d4 == bx {
		goto aV
	}
	O = bx
	by = v
	bz = v
	bA = v
	bB = v
aW:
	ee = m.G1
	if ee == 2 {
		goto aX
	}
	P = v
aY:
	el = m.G1
	if el == 0 {
		goto aZ
	}
	x = by
	y = bz
	z = bA
	Q = bB
a0:
	ep = m.G1
	if ep == 0 {
		goto a1
	}
	R = O
a2:
	eq = m.G1
	bG = 0
	if base.B2i32(eq == bG)|base.B2i32(P == bG) != 0 {
		goto a3
	}
	A = x
a4:
	et = m.G1
	if et == 0 {
		goto a5
	}
	q = R
	bI = A
a6:
	eu = m.G1
	if eu == 0 {
		goto a7
	}
	S = bI
a8:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(P == 1) != 0 {
		goto a9
	}
	r = S
ba:
	ey = m.G1
	if ey == 0 {
		goto bb
	}
	aB = y
bc:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(P == 2) != 0 {
		goto bd
	}
	aC = q
be:
	eC = m.G1
	if eC == 0 {
		goto bf
	}
bg:
	bM = r
bh:
	eE = m.G1
	if eE == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eO = m.G1
	if eO == 1 {
		f = az
		g = k
		h = d
		i = 2
		goto a
	}
	T = bN
	goto H
aV:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 20
	d8 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(w)))
	ea = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(w)+4))
	O = d9
	by = ed
	bz = ea
	bA = eb
	bB = ec
	goto aW
e:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = aG
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = Q
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 20
	bN = 0
	goto k
aX:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	P = ek
	goto aY
aZ:
	em = m.G0
	bC = em - 16
	m.G0 = bC
	bD = O + 17
	bE = 24
	if uint32(bE) < uint32(bD) {
		goto bj
	}
	aA = bE
bk:
	m.StepsLeft = b - 1
	en = Fn2931(m, aA)
	a = m.M
	b = m.StepsLeft
	eo = *(*int32)(unsafe.Add(a, _consts[3]))
	x = base.B2i32(en == 0)
	y = aA
	z = bC
	Q = eo
	goto a0
bj:
	aA = bD
	goto bk
a1:
	if x != 0 {
		q = O
		bI = x
		goto a6
	}
	bF = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bF
	R = bF
	goto a2
a3:
	m.StepsLeft = b - 1
	er = Fn2814(m, R, Q, 5, y)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		aD = R
		aE = x
		aF = y
		aG = 0
		goto e
	}
	A = er
	goto a4
a5:
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(A+16))) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(A+12))) = bH
	bM = A
	goto bh
a7:
	bJ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bJ
	S = bJ
	goto a8
a9:
	m.StepsLeft = b - 1
	ew = Fn2814(m, S, Q, 8197, 24)
	a = m.M
	b = m.StepsLeft
	bK = 1
	ex = m.G1
	if ex == bK {
		aD = q
		aE = S
		aF = y
		aG = bK
		goto e
	}
	r = ew
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(r+20))) = q
	*(*int64)(unsafe.Add(a, uint32(r+12))) = 0
	aB = r + 16
	goto bc
bd:
	bL = 1
	m.StepsLeft = b - 1
	eA = Fn2969(m, q, bL)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == bL {
		aD = q
		aE = r
		aF = aB
		aG = 2
		goto e
	}
	aC = eA
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(eD)
	goto bg
bi:
	m.G0 = z + 16
	bN = bM
	goto k
I:
	m.StepsLeft = b - 1
	eQ = Fn5919(m, T, 16915547, 2)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		f = T
		g = k
		h = d
		i = 3
		goto a
	}
	c = eQ
	goto J
K:
	U = 0
	eT = m.G1
	if eT == 2 {
		goto bl
	}
	aH = k
	bO = U
	bP = U
	bQ = U
bm:
	e2 = m.G1
	if e2 == 2 {
		goto bn
	}
	aI = U
bo:
	e9 = m.G1
	if e9 == 0 {
		goto bp
	}
	W = aH
	X = bO
	aK = bP
	Y = bQ
bq:
	fc = m.G1
	bR = 0
	if base.B2i32(fc == bR)|base.B2i32(aI == bR) != 0 {
		goto br
	}
	Z = W
bs:
	ff = m.G1
	fg = m.G1
	if fg != 0 {
		goto bt
	}
	bS = base.B2i32(Z == 2)
bu:
	if bS != 0 {
		goto bv
	}
	bT = 1
bw:
	if bT != 0 {
		goto bx
	}
	bW = X
by:
	fk = m.G1
	if fk == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fu = m.G1
	if fu == 1 {
		f = c
		g = k
		h = d
		i = 4
		goto a
	}
	ab = bZ
	goto L
bl:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 16
	eX = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(V)))
	eZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aH = eY
	bO = e1
	bP = eZ
	bQ = e0
	goto bm
m:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = bY
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bX
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = Y
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	bZ = 0
	goto l
bn:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	aI = e8
	goto bo
bp:
	fa = m.G0
	aJ = fa - 16
	m.G0 = aJ
	m.StepsLeft = b - 1
	fb = Fn4409(m, aH)
	a = m.M
	b = m.StepsLeft
	W = fb
	X = 2
	aK = aJ
	Y = aJ + 15
	goto bq
br:
	m.StepsLeft = b - 1
	fd = Fn6783(m, W, Y, 3956)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		bX = W
		bY = 0
		goto m
	}
	Z = fd
	goto bs
bt:
	bS = Y
	goto bu
bv:
	bT = ff
	goto bw
bx:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(aI == 1) != 0 {
		goto bA
	}
	bV = X
bB:
	bW = bV
	goto by
bA:
	m.StepsLeft = b - 1
	fi = Fn5914(m, Z)
	a = m.M
	b = m.StepsLeft
	bU = 1
	fj = m.G1
	if fj == bU {
		bX = Z
		bY = bU
		goto m
	}
	bV = fi
	goto bB
bz:
	m.G0 = aK + 16
	bZ = bW
	goto l
M:
	m.StepsLeft = b - 1
	fw = Fn5987(m, c, ab)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		f = c
		g = ab
		h = d
		i = 5
		goto a
	}
	aL = fw
	goto N
O:
	b0 = 0
	fz = m.G1
	if fz == 2 {
		goto bC
	}
	ac = 16976653
	aN = 1
	b1 = b0
bD:
	fH = m.G1
	if fH == 2 {
		goto bE
	}
	b2 = b0
bF:
	fO = m.G1
	if fO == 0 {
		goto bG
	}
	aO = b1
bH:
	fQ = m.G1
	b3 = 0
	if base.B2i32(fQ == b3)|base.B2i32(b2 == b3) != 0 {
		goto bI
	}
	b5 = ac
bJ:
	fT = m.G1
	if fT == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f3 = m.G1
	if f3 == 1 {
		f = c
		g = aL
		h = d
		i = 6
		goto a
	}
	ad = b6
	goto P
bC:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 12
	fD = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(aM)))
	fF = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	ac = fE
	aN = fF
	b1 = fG
	goto bD
bL:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = b4
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = ac
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aO
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 12
	b6 = 0
	goto n
bE:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	b2 = fN
	goto bF
bG:
	fP = *(*int32)(unsafe.Add(a, _consts[3]))
	aO = fP
	goto bH
bI:
	b4 = 0
	m.StepsLeft = b - 1
	fR = Fn5906(m, aO, ac, aN, b4)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		goto bL
	}
	b5 = fR
	goto bJ
bK:
	b6 = b5
	goto n
Q:
	aQ = 0
	f5 = m.G1
	if f5 == 2 {
		goto bM
	}
	aS = d
	n = ad
	b7 = aQ
bN:
	gd = m.G1
	if gd == 2 {
		goto bO
	}
	aT = aQ
bP:
	gk = m.G1
	if gk == 0 {
		goto bQ
	}
	b8 = aQ
	ae = b7
bR:
	gm = m.G1
	if gm == 0 {
		goto bS
	}
bT:
	gp = m.G1
	b9 = 0
	if base.B2i32(gp == b9)|base.B2i32(aT == b9) != 0 {
		goto bU
	}
	aV = n
bV:
	gs = m.G1
	if gs == 0 {
		goto bW
	}
bX:
	af = aV
bY:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(aT == 1) != 0 {
		goto bZ
	}
	cc = af
b0:
	gw = m.G1
	if gw == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gG = m.G1
	if gG == 1 {
		f = c
		g = ad
		h = d
		i = 7
		goto a
	}
	aX = cg
	goto R
bM:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 12
	f9 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(aR)))
	gb = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	aS = ga
	n = gb
	b7 = gc
	goto bN
p:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = cf
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aS
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = ae
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 12
	cg = 0
	goto o
bO:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	aT = gj
	goto bP
bQ:
	gl = m.G0
	aU = gl - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = n
	b8 = base.B2i32(n == 0)
	ae = aU
	goto bR
bS:
	if b8 != 0 {
		goto q
	}
	if n&3 != 0 {
		goto q
	}
	gn = *(*int32)(unsafe.Add(a, uint32(n)))
	if gn&31 == 5 {
		af = n
		goto bY
	}
q:
	goto bT
bU:
	m.StepsLeft = b - 1
	gq = Fn4447(m, n, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		ce = n
		cf = 0
		goto p
	}
	aV = gq
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aV
	goto bX
bZ:
	ca = 0
	m.StepsLeft = b - 1
	gu = Fn6012(m, aS, af, ca, ca)
	a = m.M
	b = m.StepsLeft
	cb = 1
	gv = m.G1
	if gv == cb {
		ce = af
		cf = cb
		goto p
	}
	cc = gu
	goto b0
b1:
	m.G0 = ae + 16
	if cc != -1 {
		goto b2
	}
	cd = 0
b3:
	cg = cd
	goto o
b2:
	cd = 6
	goto b3
S:
	s = aX
	goto T
U:
	if s != 0 {
		D = d
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	goto V
W:
	ch = 0
	gK = m.G1
	if gK == 2 {
		goto b4
	}
	aY = c
	aZ = 16957141
	C = t
	ci = ch
b5:
	gT = m.G1
	if gT == 2 {
		goto b6
	}
	cj = ch
b7:
	g0 = m.G1
	if g0 == 0 {
		goto b8
	}
	a1 = ci
b9:
	g2 = m.G1
	ck = 0
	if base.B2i32(g2 == ck)|base.B2i32(cj == ck) != 0 {
		goto ca
	}
	cl = C
cb:
	g5 = m.G1
	if g5 == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hf = m.G1
	if hf == 1 {
		f = c
		g = s
		h = d
		i = 8
		goto a
	}
	a2 = cm
	goto X
b4:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 16
	gO = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(ag)))
	gQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aY = gP
	aZ = gQ
	C = gR
	ci = gS
	goto b5
cd:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = a1
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 16
	cm = 0
	goto r
b6:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	cj = gZ
	goto b7
b8:
	g1 = m.G0
	a0 = g1 - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = C
	a1 = a0
	goto b9
ca:
	m.StepsLeft = b - 1
	g3 = Fn5794(m, aY, aZ, C)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		goto cd
	}
	cl = g3
	goto cb
cc:
	m.G0 = a1 + 16
	cm = cl
	goto r
aa:
	m.StepsLeft = b - 1
	hi = Fn5919(m, c, 16956812, 2)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		f = c
		g = s
		h = D
		i = 9
		goto a
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	hl = Fn5987(m, c, D)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		f = c
		g = s
		h = D
		i = 10
		goto a
	}
	goto ad
ae:
	co = 1
	m.StepsLeft = b - 1
	ho = Fn5919(m, c, 16914741, co)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == co {
		f = c
		g = s
		h = cn
		i = 11
		goto a
	}
	goto af
ah:
	m.G0 = t + 16
	m.StepsLeft = b
	return cp
}
func Fn2549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bd, be, bf, bg, bh, d, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, h, p, k, l, w, x, q, ay, az, aA, S, T int32
	var U, bv, bw, bx, by, bz, bA, bB, y, bC, bD, aB, aC, r, e, z int32
	var bE, aD, A, V, W, bF, aE, aF, bG, bH, X, bI, aG, aH, aI, aJ int32
	var bJ, aK, B, g, aL, c, bK, Y, C, bL, D, bM, E, bN, aM, F int32
	var bO, Z, n, aN, aO, aP, aQ, aa, aR, aS, aT, ab, aU, aV, bP, s int32
	var ac, ad, i, ae, af, aW, G, aX, bQ, H, bR, I, bS, aY, J, bT int32
	var ag, o, aZ, a0, a1, a2, ah, a3, a4, a5, ai, a6, a7, bU, t, a8 int32
	var K, L, N, u, v, O, bV, bW, a9, bX, P, bY, aj, bZ, ak, Q int32
	var al, b0, b1, b2, am, b3, ba, R, bb, bc, an, b4, ao, b5, ap, aq int32
	var ar, as, at, au, av, aw, ax, b6, b7, b8, b9, ca, cb, f, cc, cd int32
	var ce int32
	j = 0
	bd = m.G1
	if bd == 2 {
		goto j
	}
	h = l0
	p = l1
	k = l2
	l = l3
	w = l4
	x = l5
	q = l6
	ay = j
	az = j
	aA = j
	S = j
	T = j
	U = j
k:
	bv = m.G1
	if bv == 2 {
		goto l
	}
	y = j
m:
	bC = m.G1
	if bC == 0 {
		goto n
	}
	r = ay
	e = az
	z = aA
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	A = p
	V = r
	W = z
q:
	bF = m.G1
	aE = 0
	if base.B2i32(bF == aE)|base.B2i32(y == aE) != 0 {
		goto r
	}
	X = k
s:
	bI = m.G1
	if bI == 0 {
		ao = X
		goto f
	}
	aG = A
	aH = X
	aI = V
	aJ = W
t:
	bJ = m.G1
	if bJ != 0 {
		goto u
	}
	aK = h + 1
v:
	B = aG
	g = aH
	aL = aI
	c = aK
w:
	bK = m.G1
	if bK == 0 {
		goto x
	}
	K = h
	L = g
	N = aL
	u = S
	v = T
	O = U
y:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(y == 1) != 0 {
		goto z
	}
	P = K
A:
	bY = m.G1
	if bY == 0 {
		goto B
	}
	aj = P
C:
	bZ = m.G1
	if bZ == 0 {
		goto D
	}
	ak = aj
	Q = L
	al = N
E:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(y == 2) != 0 {
		goto F
	}
	am = Q
G:
	b3 = m.G1
	if b3 == 0 {
		goto H
	}
I:
	an = am
g:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
K:
	ao = an
f:
	b5 = m.G1
	if b5 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 52
	bh = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	br = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = bi
	p = bu
	k = bj
	l = bk
	w = bl
	x = bm
	q = bn
	ay = bo
	az = bp
	aA = bq
	S = br
	T = bs
	U = bt
	goto k
e:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ax
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aw
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 52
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
	y = bB
	goto m
n:
	bD = m.G0
	aB = bD - 32
	m.G0 = aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = aC
	e = aB
	z = base.B2i32(aC == 47)
	goto o
p:
	if z != 0 {
		aG = p
		aH = k
		aI = r
		aJ = z
		goto t
	}
	aD = base.B2i32(r != 123)
	if r != 123 {
		B = p
		g = k
		aL = aD
		c = h
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	A = e + 12
	V = aD
	W = h
	goto q
r:
	aF = 0
	m.StepsLeft = b - 1
	bG = Fn2551(m, h, l, 1635, A, q, aF)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		ap = h
		aq = A
		ar = k
		as = V
		at = W
		au = S
		av = T
		aw = U
		ax = aF
		goto e
	}
	X = bG
	goto s
u:
	aK = aJ
	goto v
x:
	Y = c - h
	C = 0
	if g == C {
		ad = h
		i = Y
		ae = C
		af = C
		goto h
	}
	if Y != 0 {
		ad = h
		i = Y
		ae = C
		af = 0
		goto h
	}
	if g&3 == 0 {
		n = g
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bL == 0 {
		goto M
	}
	D = g + 1
	if D&3 == 0 {
		n = D
		goto a
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bM == 0 {
		s = D
		goto b
	}
	E = g + 2
	if E&3 == 0 {
		n = E
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bN == 0 {
		s = E
		goto b
	}
	aM = 3
	F = g + aM
	if F&aM == 0 {
		n = F
		goto a
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bO == 0 {
		s = F
		goto b
	}
	Z = g + 4
	if Z&3 != 0 {
		s = Z
		goto b
	}
	n = Z
a:
	aN = n - 5
	aO = n - 4
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = 4
	aQ = aN + aP
	aa = aO + aP
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	aS = -2139062144
	if (16843008-aR|aR)&aS == aS {
		aN = aQ
		aO = aa
		goto N
	}
	aT = aQ
	ab = aa
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = 1
	aV = aT + aU
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bP != 0 {
		aT = aV
		ab = ab + aU
		goto O
	}
	s = aV
b:
	ac = s - g
P:
	ad = g
	i = ac
	ae = ac
	af = 1
h:
	aW = -1
	m.StepsLeft = b - 1
	G = Fn8209(m, i+1)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		ao = aW
		goto f
	}
	if i == 0 {
		goto i
	}
	if i == 0 {
		goto i
	}
	base.MemoryCopy(m, G, ad, i)
i:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(i+G))) = uint8(aX)
	if c&3 == aX {
		o = c
		goto c
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bQ == 0 {
		goto Q
	}
	H = c + 1
	if H&3 == 0 {
		o = H
		goto c
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bR == 0 {
		t = H
		goto d
	}
	I = c + 2
	if I&3 == 0 {
		o = I
		goto c
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bS == 0 {
		t = I
		goto d
	}
	aY = 3
	J = c + aY
	if J&aY == 0 {
		o = J
		goto c
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bT == 0 {
		t = J
		goto d
	}
	ag = c + 4
	if ag&3 != 0 {
		t = ag
		goto d
	}
	o = ag
c:
	aZ = o - 5
	a0 = o - 4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 4
	a2 = aZ + a1
	ah = a0 + a1
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a4 = -2139062144
	if (16843008-a3|a3)&a4 == a4 {
		aZ = a2
		a0 = ah
		goto R
	}
	a5 = a2
	ai = ah
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 1
	a7 = a5 + a6
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bU != 0 {
		a5 = a7
		ai = ai + a6
		goto S
	}
	t = a7
d:
	a8 = t - c
T:
	K = a8 + c
	L = aW
	N = i
	u = G
	v = ae
	O = af
	goto y
M:
	ac = 0
	goto P
Q:
	a8 = 0
	goto T
z:
	m.StepsLeft = b - 1
	bW = Fn2552(m, c, K, l, q)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	bX = m.G1
	if bX == a9 {
		ap = K
		aq = B
		ar = L
		as = N
		at = c
		au = u
		av = v
		aw = O
		ax = a9
		goto e
	}
	P = bW
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	aj = base.B2i32(P == 0)
	goto C
D:
	if aj != 0 {
		an = L
		goto g
	}
	ak = N - v
	Q = e + 12
	al = e + 16
	goto E
F:
	m.StepsLeft = b - 1
	b1 = Fn2553(m, B, u, v, ak, O, -2, Q, al, 0, l, w, x, q)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		ap = ak
		aq = B
		ar = Q
		as = al
		at = c
		au = u
		av = v
		aw = O
		ax = 2
		goto e
	}
	am = b1
	goto G
H:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ba == 0 {
		an = am
		goto g
	}
	R = ba
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(R+12)))
	bc = *(*int32)(unsafe.Add(a, uint32(R)))
	if bc != 0 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn8210(m, R)
	a = m.M
	b = m.StepsLeft
	if bb != 0 {
		R = bb
		goto U
	}
	goto I
V:
	m.StepsLeft = b - 1
	Fn8210(m, bc)
	a = m.M
	b = m.StepsLeft
	goto W
J:
	m.StepsLeft = b - 1
	Fn8210(m, u)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	m.G0 = e + 32
	m.StepsLeft = b
	return ao
}
func Fn2589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aK, aL, aM, aN, aO, l, aP, aQ, aR, aS, aT, aU, aV, aW, B int32
	var q, u, ag, ah, ai, U, V, aX, aY, aZ, a0, a1, a2, a3, y, a4 int32
	var a5, aj, a6, a7, n, ak, a8, v, o, C, a9, ba, bb, bc, bd, al int32
	var am, an, be, bf, W, D, d, e, f, bg, ao, X, bh, bi, bj, bk int32
	var bl, w, bm, bn, bo, bp, bq, br, Y, E, F, Z, aa, ap, bs, bt int32
	var bu, bv, bw, bx, by, ab, bz, bA, r, G, s, bB, aq, ar, bC, bD int32
	var H, bE, ac, bF, bG, ad, bH, bI, as, bJ, bK, at, au, av, bL, bM int32
	var bN, bO, bP, bQ, x, bR, bS, bT, aw, bU, I, bV, bW, k, bX, bY int32
	var bZ, b0, b1, b2, b3, ax, ay, j, c, g, h, i, b4, z, b5, b6 int32
	var b7, az, b8, ae, b9, A, ca, aA, cb, cc, cd, ce, cf, aB, cg, ch int32
	var J, aC, ci, cj, ck, cl, cm, cn, co, aD, cp, cq, K, L, cr, aE int32
	var cs, ct, aF, cu, cv, cw, cx, cy, cz, cA, aG, cB, cC, cD, aH, cE int32
	var af, cF, cG, cH, aI, aJ, cI, N, O, P, Q, R, S, T, cJ, cK int32
	var cL, cM, cN, cO, p, cP, cQ, cR int32
	_ = bI
	t = 0
	aK = m.G1
	if aK == 2 {
		goto i
	}
	B = l0
	q = l1
	u = l2
	ag = t
	ah = t
	ai = t
	U = t
	V = t
j:
	aX = m.G1
	if aX == 2 {
		goto k
	}
	y = t
l:
	a4 = m.G1
	if a4 == 0 {
		goto m
	}
	v = ag
	o = ah
	C = ai
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
	D = u
	d = C
	e = U
	f = V
p:
	bg = m.G1
	ao = 0
	if base.B2i32(bg == ao)|base.B2i32(y == ao) != 0 {
		goto q
	}
	I = D
r:
	bV = m.G1
	if bV == 0 {
		goto s
	}
	ax = I
	ay = v
t:
	j = ax
	c = ay
	g = d
	h = e
	i = f
a:
	b4 = m.G1
	if b4 != 0 {
		goto u
	}
	z = base.B2i32(B != 2)
v:
	b5 = m.G1
	if b5 == 0 {
		goto w
	}
x:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(y == 1) != 0 {
		goto y
	}
	ae = c
z:
	b9 = m.G1
	if b9 == 0 {
		aJ = ae
		goto A
	}
	A = ae
B:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(y == 2) != 0 {
		goto C
	}
	af = q
D:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(y == 3) != 0 {
		goto E
	}
	aI = A
F:
	aJ = aI
A:
	cI = m.G1
	if cI == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 32
	aO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	B = aP
	q = aW
	u = aQ
	ag = aR
	ah = aS
	ai = aT
	U = aU
	V = aV
	goto j
c:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = T
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = S
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 32
	m.StepsLeft = b
	return 0
k:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	y = a3
	goto l
m:
	a5 = m.G0
	aj = a5 - 160
	m.G0 = aj
	a6 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+8))))
	switch a7 - 1 {
	case 0:
		n = 18648248
		goto b
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	default:
	case 5:
		goto K
	case 6:
		goto L
	case 19:
		goto M
	}
	n = 18648240
b:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	a8 = *(*int32)(unsafe.Add(a, _consts[44]))
	v = ak
	o = aj
	C = base.B2i32(ak != a8)
	goto n
M:
	n = 18648272
	goto b
J:
	n = 18648232
	goto b
L:
	n = 18648224
	goto b
K:
	n = 18648264
	goto b
I:
	n = 18648216
	goto b
H:
	n = 18648256
	goto b
o:
	if C != 0 {
		j = u
		c = v
		g = C
		h = U
		i = V
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(u+4)))
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[45]))
	if am < al {
		W = al
		goto e
	}
	an = am & 16777215
	be = *(*int32)(unsafe.Add(a, _consts[28]))
	if be <= an {
		W = 0
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(an<<4)+uint32(_consts[29])))
	W = bf
e:
	D = bd + 9
	d = bc
	e = o + 16
	f = W
	goto p
q:
	X = 0
	bh = m.G1
	if bh == 2 {
		goto N
	}
	Y = d
	E = D
	F = e
	Z = X
	aa = f
	ap = X
O:
	bs = m.G1
	if bs == 2 {
		goto P
	}
	ab = X
Q:
	bz = m.G1
	if bz == 0 {
		goto R
	}
	G = Y
	s = ap
S:
	bB = m.G1
	aq = 0
	if base.B2i32(bB == aq)|base.B2i32(ab == aq) != 0 {
		goto T
	}
	H = F
U:
	bE = m.G1
	if bE != 0 {
		goto V
	}
	ac = base.B2i32(0 <= H)
W:
	bF = m.G1
	if bF == 0 {
		goto X
	}
	ad = ac
Y:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(ab == 1) != 0 {
		goto Z
	}
d:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bU = m.G1
	if bU == 1 {
		N = q
		O = D
		P = v
		Q = d
		R = e
		S = f
		T = 0
		goto c
	}
	I = aw
	goto r
N:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 24
	bl = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+20))
	br = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Y = bm
	E = br
	F = bn
	Z = bo
	aa = bp
	ap = bq
	goto O
g:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = av
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = s
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 24
	aw = 0
	goto f
P:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ab = by
	goto Q
R:
	bA = m.G0
	r = bA - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	G = r + 4
	s = r
	goto S
T:
	ar = 0
	m.StepsLeft = b - 1
	bC = Fn6445(m, 1690, G, -1, ar, 4)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		at = G
		au = F
		av = ar
		goto g
	}
	H = bC
	goto U
V:
	ac = G
	goto W
X:
	if ac != 0 {
		goto d
	}
	if 0 <= Z {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, _consts[46]))
	switch bG - 44 {
	case 0, 10:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 16795492
	ad = s + 20
	goto Y
Z:
	m.StepsLeft = b - 1
	bI = Fn2500(m, 1638, ad, 0)
	a = m.M
	b = m.StepsLeft
	as = 1
	bJ = m.G1
	if bJ == as {
		at = ad
		au = H
		av = as
		goto g
	}
	goto d
aa:
	m.G0 = s + 32
	aw = H
	goto f
s:
	if I != 0 {
		j = I
		c = v
		g = d
		h = e
		i = f
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)+40))
	k = int32(uint32(bW&61440-4096) >> 12)
	switch k {
	case 0:
		goto ab
	case 1:
	default:
		j = k
		c = v
		g = d
		h = e
		i = f
		goto a
	case 3:
		goto ac
	case 5:
		goto ad
	case 7:
		goto ae
	case 9:
		goto af
	case 11:
		goto ag
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[47]))
	ax = k
	ay = b3
	goto t
ad:
	b2 = *(*int32)(unsafe.Add(a, _consts[48]))
	j = k
	c = b2
	g = d
	h = e
	i = f
	goto a
ab:
	b1 = *(*int32)(unsafe.Add(a, _consts[49]))
	j = k
	c = b1
	g = d
	h = e
	i = f
	goto a
ag:
	b0 = *(*int32)(unsafe.Add(a, _consts[50]))
	j = k
	c = b0
	g = d
	h = e
	i = f
	goto a
ae:
	bZ = *(*int32)(unsafe.Add(a, _consts[51]))
	j = k
	c = bZ
	g = d
	h = e
	i = f
	goto a
af:
	bY = *(*int32)(unsafe.Add(a, _consts[52]))
	j = k
	c = bY
	g = d
	h = e
	i = f
	goto a
ac:
	bX = *(*int32)(unsafe.Add(a, _consts[53]))
	j = k
	c = bX
	g = d
	h = e
	i = f
	goto a
u:
	z = j
	goto v
w:
	if z != 0 {
		A = c
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	goto x
y:
	m.StepsLeft = b - 1
	b7 = Fn7131(m, 2, o)
	a = m.M
	b = m.StepsLeft
	az = 1
	b8 = m.G1
	if b8 == az {
		N = q
		O = z
		P = c
		Q = g
		R = h
		S = i
		T = az
		goto c
	}
	ae = b7
	goto z
C:
	aA = 0
	cb = m.G1
	if cb == 2 {
		goto ah
	}
	J = A
	aC = aA
ai:
	ci = m.G1
	if ci == 2 {
		goto aj
	}
	aD = aA
ak:
	cp = m.G1
	if cp == 0 {
		goto al
	}
	L = aC
am:
	cr = m.G1
	aE = 0
	if base.B2i32(cr == aE)|base.B2i32(aD == aE) != 0 {
		goto an
	}
	aF = J
ao:
	cu = m.G1
	if cu == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cE = m.G1
	if cE == 1 {
		N = q
		O = z
		P = A
		Q = g
		R = h
		S = i
		T = 2
		goto c
	}
	af = aH
	goto D
ah:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aB)))
	ch = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	J = cg
	aC = ch
	goto ai
aq:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = J
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = L
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
	aH = 0
	goto h
aj:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aD = co
	goto ak
al:
	cq = m.G0
	K = cq - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	L = K
	goto am
an:
	m.StepsLeft = b - 1
	cs = Fn1416(m, 2, L)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto aq
	}
	aF = cs
	goto ao
ap:
	m.G0 = L + 16
	aH = aF
	goto h
E:
	m.StepsLeft = b - 1
	cG = Fn1428(m, B, af)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		N = af
		O = z
		P = A
		Q = g
		R = h
		S = i
		T = 3
		goto c
	}
	aI = cG
	goto F
G:
	m.G0 = o + 160
	m.StepsLeft = b
	return aJ
}
func Fn2613(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, a2, a3, a4, a5, a6, ak, a7, a8, al, am, a9, ba, bb, bc, bd int32
	var be, bf, an, bg, bh, O, bi, P, C, bj, ao, bk, bl, bm, bn, bo int32
	var f, bp, bq, br, bs, bt, bu, bv, i, p, ap, aq, ar, Q, g, bw int32
	var bx, by, bz, bA, bB, bC, j, bD, bE, as, at, bF, au, av, aw, ax int32
	var bG, R, bH, c, S, bI, bJ, q, D, bK, ay, k, bL, bM, bN, bO int32
	var bP, r, bQ, bR, bS, bT, bU, l, az, aA, aB, aC, bV, bW, bX, bY int32
	var bZ, b0, b1, aD, b2, b3, T, E, b4, b5, aE, aF, U, V, s, W int32
	var aG, b6, F, b7, b8, aH, aI, G, H, b9, aJ, ca, aK, cb, cc, aL int32
	var cd, ce, cf, X, aM, cg, ch, aN, t, ci, cj, ck, cl, cm, cn, co int32
	var u, cp, cq, cr, aO, cs, n, ct, cu, o, cv, cw, aP, cx, e, cy int32
	var cz, I, cA, cB, cC, cD, aQ, cE, aR, Y, cF, aS, cG, cH, cI, cJ int32
	var cK, J, cL, cM, cN, cO, Z, aa, v, aT, cP, cQ, cR, cS, cT, cU int32
	var cV, aU, cW, cX, ab, ac, cY, aV, cZ, c0, aW, c1, c2, c3, c4, c5 int32
	var c6, c7, K, c8, c9, da, aX, db, aY, dc, dd, de, ad, ae, af, df int32
	var dg, dh, di, dj, dk, L, dl, dm, dn, do, ag, ah, ai, aj, dp, dq int32
	var dr, ds, dt, du, dv, dw, aZ, a0, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, N, dG, dH, dI, dJ, dK, dL, w, x, y, z, A, B, dM, dN int32
	var dO, dP, dQ, dR, h, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var a1, d3, d4, d5 int32
	var d6 int64
	_ = dx
	d = 0
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	al = d
	am = d
j:
	a9 = m.G1
	if a9 == 2 {
		goto k
	}
	an = d
l:
	bg = m.G1
	if bg == 0 {
		goto m
	}
	P = al
	C = am
n:
	bj = m.G1
	ao = 0
	if base.B2i32(bj == ao)|base.B2i32(an == ao) != 0 {
		goto o
	}
p:
	dW = m.G1
	if dW == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = a8
	am = a7
	goto j
r:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = C
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = P
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 8
	m.StepsLeft = b
	return 0
k:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	an = bf
	goto l
m:
	bh = m.G0
	O = bh - 16
	m.G0 = O
	bi = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(O))) = d6
	P = bi
	C = O
	goto n
o:
	bk = m.G1
	if bk == 2 {
		goto s
	}
	i = C
	p = P
	ap = d
	aq = d
	ar = d
	Q = d
	g = 16807865
t:
	bw = m.G1
	if bw == 2 {
		goto u
	}
	j = d
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	c = ap
	S = aq
x:
	bI = m.G1
	if bI == 0 {
		goto y
	}
	q = S
	D = ar
z:
	bK = m.G1
	ay = 0
	if base.B2i32(bK == ay)|base.B2i32(j == ay) != 0 {
		goto A
	}
	n = D
B:
	ct = m.G1
	if ct == 0 {
		goto C
	}
	o = Q
D:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(j == 1) != 0 {
		goto E
	}
	e = i
F:
	cy = m.G1
	if cy == 0 {
		goto G
	}
	I = p
H:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(j == 2) != 0 {
		goto I
	}
J:
	cC = m.G1
	if cC == 0 {
		goto K
	}
	Y = I
L:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(j == 3) != 0 {
		goto M
	}
	aY = Y
N:
	dc = m.G1
	if dc == 0 {
		goto O
	}
	ad = e
	ae = aY
	af = g
P:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(j == 4) != 0 {
		goto Q
	}
R:
	dK = m.G1
	if dK == 0 {
		goto S
	}
c:
	dL = m.G1
	if dL == 0 {
		goto T
	}
d:
	dV = m.G1
	if dV == 1 {
		goto r
	}
	goto p
s:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 28
	bo = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	br = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = bv
	p = bp
	ap = bq
	aq = br
	ar = bs
	Q = bt
	g = bu
	goto t
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = B
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = z
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 28
	goto d
u:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	j = bC
	goto v
w:
	bE = m.G0
	as = 16
	at = bE - as
	m.G0 = at
	bF = m.G0
	au = *(*int32)(unsafe.Add(a, _consts[32]))
	if au != 0 {
		R = au
		goto e
	}
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bF-as)+12)) = av
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if ax == aw {
		R = aw
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	R = bG
e:
	bH = *(*int32)(unsafe.Add(a, uint32(R+312)))
	c = at
	S = base.B2i32(bH&-3 == 0)
	goto x
y:
	if S != 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	q = bJ
	D = c + 12
	goto z
A:
	k = 0
	bL = m.G1
	if bL == 2 {
		goto U
	}
	l = D
	az = k
	aA = k
	aB = k
	aC = k
V:
	bV = m.G1
	if bV == 2 {
		goto W
	}
	aD = k
X:
	b2 = m.G1
	if b2 == 0 {
		goto Y
	}
	U = az
	V = aA
	s = aB
	W = aC
	aG = k
Z:
	b6 = m.G1
	if b6 == 0 {
		goto aa
	}
	G = U
	H = V
ab:
	b9 = m.G1
	if H != 0 {
		goto ac
	}
	aJ = 1
ad:
	if aJ != 0 {
		goto ae
	}
af:
	ce = m.G1
	if ce == 0 {
		goto ag
	}
	aN = s
ah:
	t = aN
b:
	ci = m.G1
	if ci == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cs = m.G1
	if cs == 1 {
		w = i
		x = p
		y = D
		z = Q
		A = g
		B = 0
		goto a
	}
	n = aO
	goto B
U:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	bR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	l = bQ
	az = bR
	aA = bU
	aB = bS
	aC = bT
	goto V
aj:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = W
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 20
	aO = 0
	goto f
W:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aD = b1
	goto X
Y:
	b3 = m.G0
	T = b3 - 16
	m.G0 = T
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = E
	b4 = *(*int32)(unsafe.Add(a, uint32(E)))
	b5 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	aE = b4 + b5<<2
	aF = *(*int32)(unsafe.Add(a, uint32(E+8)))
	U = aF
	V = aE
	s = 0
	W = T
	aG = base.B2i32(uint32(aE) <= uint32(aF))
	goto Z
aa:
	if aG == 0 {
		goto ak
	}
al:
	if l == 0 {
		t = s
		goto b
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	t = aI
	goto b
am:
	G = F
	H = base.B2i32(l == 0)
	goto ab
ak:
	F = U
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(F+16)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if b8&128 == 0 {
		goto am
	}
	aH = F + 28
	if uint32(aH) < uint32(V) {
		F = aH
		goto an
	}
	goto al
ac:
	aJ = b9
	goto ad
ae:
	ca = m.G1
	aK = 0
	if base.B2i32(ca == aK)|base.B2i32(aD == aK) != 0 {
		goto ao
	}
	aL = H
ap:
	cd = m.G1
	if cd == 0 {
		goto aq
	}
ar:
	goto af
ao:
	m.StepsLeft = b - 1
	cb = Fn7396(m, G)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto aj
	}
	aL = cb
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	goto ar
ag:
	cf = *(*int32)(unsafe.Add(a, uint32(G+8)))
	m.StepsLeft = b - 1
	X = Fn4020(m, cf)
	a = m.M
	b = m.StepsLeft
	if X == 2 {
		t = s
		goto b
	}
	aM = X + 16
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if cg&32 == 0 {
		t = aM
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = ch
	goto ah
ai:
	m.G0 = W + 16
	aO = t
	goto f
C:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = cu
	goto D
E:
	m.StepsLeft = b - 1
	cw = Fn2352(m, p, n, o, g, i)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cx = m.G1
	if cx == aP {
		w = i
		x = p
		y = n
		z = o
		A = g
		B = aP
		goto a
	}
	e = cw
	goto F
G:
	cz = *(*int32)(unsafe.Add(a, uint32(e+12)))
	I = cz - 1
	goto H
I:
	m.StepsLeft = b - 1
	Fn5915(m, e, I)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		w = e
		x = I
		y = n
		z = o
		A = g
		B = 2
		goto a
	}
	goto J
K:
	cD = *(*int32)(unsafe.Add(a, _consts[54]))
	if cD != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 18818372
as:
	if uint32(q) <= 76 {
		goto at
	}
	aQ = 0
au:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[55]))))
	aR = cE + 18587856
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	Y = aR
	goto L
at:
	aQ = q
	goto au
M:
	aS = 0
	cG = m.G1
	if cG == 2 {
		goto av
	}
	Z = e
	aa = 16963808
	v = c
	aT = aS
aw:
	cP = m.G1
	if cP == 2 {
		goto ax
	}
	aU = aS
ay:
	cW = m.G1
	if cW == 0 {
		goto az
	}
	ac = aT
aA:
	cY = m.G1
	aV = 0
	if base.B2i32(cY == aV)|base.B2i32(aU == aV) != 0 {
		goto aB
	}
	aW = v
aC:
	c1 = m.G1
	if c1 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	db = m.G1
	if db == 1 {
		w = e
		x = Y
		y = n
		z = o
		A = g
		B = 3
		goto a
	}
	aY = aX
	goto N
av:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 16
	cK = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(J)))
	cM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Z = cL
	aa = cM
	v = cN
	aT = cO
	goto aw
aE:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(K))) = Z
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ac
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	aX = 0
	goto g
ax:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aU = cV
	goto ay
az:
	cX = m.G0
	ab = cX - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = v
	ac = ab
	goto aA
aB:
	m.StepsLeft = b - 1
	cZ = Fn5794(m, Z, aa, v)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aE
	}
	aW = cZ
	goto aC
aD:
	m.G0 = ac + 16
	aX = aW
	goto g
O:
	dd = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	de = *(*int32)(unsafe.Add(a, _consts[57]))
	ad = c + 12
	ae = de
	af = dd
	goto P
Q:
	dg = m.G1
	if dg == 2 {
		goto aF
	}
	ag = af
	ah = ae
	ai = 1
	aj = ad
aG:
	dp = m.G1
	dq = m.G1
	if dq == 2 {
		goto aH
	}
	aZ = 0
aI:
	if base.B2i32(dp == 0)|base.B2i32(aZ == 0) != 0 {
		goto aJ
	}
aK:
	dz = m.G1
	if dz == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dJ = m.G1
	if dJ == 1 {
		w = ad
		x = ae
		y = n
		z = o
		A = af
		B = 4
		goto a
	}
	goto R
aF:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 16
	dk = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(L)))
	dm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(L)+8))
	do = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ag = dl
	ah = dm
	ai = dn
	aj = do
	goto aG
aL:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ag
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aj
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 16
	goto h
aH:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	aZ = dw
	goto aI
aJ:
	a0 = 1
	m.StepsLeft = b - 1
	dx = Fn7002(m, ag, ah, ai, aj, a0)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == a0 {
		goto aL
	}
	goto aK
S:
	*(*int32)(unsafe.Add(a, _consts[46])) = q
	goto c
T:
	m.G0 = c + 16
	goto d
q:
	m.G0 = C + 16
	m.StepsLeft = b
	return 2
}
func Fn2624(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, a4, a5, a6, a7, a8, P, a9, ba, bb, ao, ap, aq, bc, bd, be int32
	var bf, bg, bh, bi, ar, bj, bk, Q, bl, bm, bn, R, E, S, bo, as int32
	var bp, bq, br, bs, bt, f, bu, bv, bw, bx, by, bz, bA, j, at, au int32
	var g, q, T, h, bB, bC, bD, bE, bF, bG, bH, k, bI, bJ, av, aw int32
	var bK, ax, ay, az, aA, bL, U, bM, c, V, bN, F, bO, aB, l, bP int32
	var bQ, bR, bS, bT, r, bU, bV, bW, bX, bY, n, aC, aD, aE, aF, bZ int32
	var b0, b1, b2, b3, b4, b5, aG, b6, b7, W, G, b8, b9, aH, aI, X int32
	var Y, s, Z, aJ, ca, H, cb, cc, aK, aL, I, J, cd, aM, ce, aN int32
	var cf, cg, aO, ch, ci, cj, aa, aP, ck, cl, aQ, t, cm, cn, co, cp int32
	var cq, cr, cs, u, ct, cu, cv, aR, cw, o, cx, cy, p, cz, cA, aS int32
	var cB, e, cC, cD, v, cE, cF, cG, cH, aT, cI, aU, ab, cJ, aV, cK int32
	var cL, cM, cN, cO, K, cP, cQ, cR, cS, ac, ad, w, aW, cT, cU, cV int32
	var cW, cX, cY, cZ, aX, c0, c1, ae, af, c2, aY, c3, c4, aZ, c5, c6 int32
	var c7, c8, c9, da, db, L, dc, dd, de, a0, df, a1, dg, dh, di, ag int32
	var ah, ai, dj, dk, dl, dm, dn, do, N, dp, dq, dr, ds, aj, ak, al int32
	var am, dt, du, dv, dw, dx, dy, dz, dA, a2, a3, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, O, dK, dL, dM, dN, dO, x, y, z, A, B, C int32
	var D, dP, dQ, dR, dS, dT, dU, i, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, an, d6, d7, d8 int32
	_ = dB
	d = 0
	a4 = m.G1
	if a4 == 2 {
		goto i
	}
	ao = d
	ap = d
	aq = d
j:
	bc = m.G1
	if bc == 2 {
		goto k
	}
	ar = d
l:
	bj = m.G1
	if bj == 0 {
		goto m
	}
	R = ao
	E = ap
	S = aq
n:
	bo = m.G1
	as = 0
	if base.B2i32(bo == as)|base.B2i32(ar == as) != 0 {
		goto o
	}
p:
	dZ = m.G1
	if dZ == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 12
	a8 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	ba = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ao = bb
	ap = a9
	aq = ba
	goto j
r:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(an))) = E
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = R
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 12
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
	ar = bi
	goto l
m:
	bk = m.G0
	Q = bk - 16
	m.G0 = Q
	bl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bn
	R = bm
	E = Q
	S = bl
	goto n
o:
	bp = m.G1
	if bp == 2 {
		goto s
	}
	j = E
	at = d
	au = d
	g = R
	q = S
	T = d
	h = 16810140
t:
	bB = m.G1
	if bB == 2 {
		goto u
	}
	k = d
v:
	bI = m.G1
	if bI == 0 {
		goto w
	}
	c = at
	V = au
x:
	bN = m.G1
	if bN == 0 {
		goto y
	}
	F = V
z:
	bO = m.G1
	aB = 0
	if base.B2i32(bO == aB)|base.B2i32(k == aB) != 0 {
		goto A
	}
	o = F
B:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	p = T
D:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(k == 1) != 0 {
		goto E
	}
	e = j
F:
	cC = m.G1
	if cC == 0 {
		goto G
	}
	v = q
H:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(k == 2) != 0 {
		goto I
	}
J:
	cG = m.G1
	if cG == 0 {
		goto K
	}
	ab = g
L:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(k == 3) != 0 {
		goto M
	}
	a1 = ab
N:
	dg = m.G1
	if dg == 0 {
		goto O
	}
	ag = a1
	ah = v
	ai = h
P:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(k == 4) != 0 {
		goto Q
	}
c:
	dO = m.G1
	if dO == 0 {
		goto R
	}
d:
	dY = m.G1
	if dY == 1 {
		goto r
	}
	goto p
s:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 28
	bt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+20))
	by = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = bA
	at = bw
	au = bx
	g = bu
	q = bz
	T = by
	h = bv
	goto t
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = D
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = B
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 28
	goto d
u:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	k = bH
	goto v
w:
	bJ = m.G0
	av = 16
	aw = bJ - av
	m.G0 = aw
	bK = m.G0
	ax = *(*int32)(unsafe.Add(a, _consts[32]))
	if ax != 0 {
		U = ax
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bK-av)+12)) = ay
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if aA == az {
		U = az
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	U = bL
e:
	bM = *(*int32)(unsafe.Add(a, uint32(U+312)))
	c = aw
	V = base.B2i32(bM&-3 == 0)
	goto x
y:
	if V != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	F = c + 12
	goto z
A:
	l = 0
	bP = m.G1
	if bP == 2 {
		goto S
	}
	n = F
	aC = l
	aD = l
	aE = l
	aF = l
T:
	bZ = m.G1
	if bZ == 2 {
		goto U
	}
	aG = l
V:
	b6 = m.G1
	if b6 == 0 {
		goto W
	}
	X = aC
	Y = aD
	s = aE
	Z = aF
	aJ = l
X:
	ca = m.G1
	if ca == 0 {
		goto Y
	}
	I = X
	J = Y
Z:
	cd = m.G1
	if J != 0 {
		goto aa
	}
	aM = 1
ab:
	if aM != 0 {
		goto ac
	}
ad:
	ci = m.G1
	if ci == 0 {
		goto ae
	}
	aQ = s
af:
	t = aQ
b:
	cm = m.G1
	if cm == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cw = m.G1
	if cw == 1 {
		x = j
		y = F
		z = g
		A = q
		B = T
		C = h
		D = 0
		goto a
	}
	o = aR
	goto B
S:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 20
	bT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	bV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	n = bU
	aC = bV
	aD = bY
	aE = bW
	aF = bX
	goto T
ah:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = Z
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 20
	aR = 0
	goto f
U:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aG = b5
	goto V
W:
	b7 = m.G0
	W = b7 - 16
	m.G0 = W
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = G
	b8 = *(*int32)(unsafe.Add(a, uint32(G)))
	b9 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	aH = b8 + b9<<2
	aI = *(*int32)(unsafe.Add(a, uint32(G+8)))
	X = aI
	Y = aH
	s = 0
	Z = W
	aJ = base.B2i32(uint32(aH) <= uint32(aI))
	goto X
Y:
	if aJ == 0 {
		goto ai
	}
aj:
	if n == 0 {
		t = s
		goto b
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	t = aL
	goto b
ak:
	I = H
	J = base.B2i32(n == 0)
	goto Z
ai:
	H = X
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(H+16)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if cc&128 == 0 {
		goto ak
	}
	aK = H + 28
	if uint32(aK) < uint32(Y) {
		H = aK
		goto al
	}
	goto aj
aa:
	aM = cd
	goto ab
ac:
	ce = m.G1
	aN = 0
	if base.B2i32(ce == aN)|base.B2i32(aG == aN) != 0 {
		goto am
	}
	aO = J
an:
	ch = m.G1
	if ch == 0 {
		goto ao
	}
ap:
	goto ad
am:
	m.StepsLeft = b - 1
	cf = Fn7396(m, I)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto ah
	}
	aO = cf
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	goto ap
ae:
	cj = *(*int32)(unsafe.Add(a, uint32(I+8)))
	m.StepsLeft = b - 1
	aa = Fn4020(m, cj)
	a = m.M
	b = m.StepsLeft
	if aa == 2 {
		t = s
		goto b
	}
	aP = aa + 16
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if ck&32 == 0 {
		t = aP
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cl
	goto af
ag:
	m.G0 = Z + 16
	aR = t
	goto f
C:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = cy
	goto D
E:
	m.StepsLeft = b - 1
	cA = Fn2352(m, q, o, p, h, j)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cB = m.G1
	if cB == aS {
		x = j
		y = o
		z = g
		A = q
		B = p
		C = h
		D = aS
		goto a
	}
	e = cA
	goto F
G:
	cD = *(*int32)(unsafe.Add(a, uint32(e+12)))
	v = cD - 1
	goto H
I:
	m.StepsLeft = b - 1
	Fn5915(m, e, v)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		x = e
		y = o
		z = g
		A = v
		B = p
		C = h
		D = 2
		goto a
	}
	goto J
K:
	cH = *(*int32)(unsafe.Add(a, _consts[54]))
	if cH != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 18818372
aq:
	if uint32(g) <= 76 {
		goto ar
	}
	aT = 0
as:
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[55]))))
	aU = cI + 18587856
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	ab = aU
	goto L
ar:
	aT = g
	goto as
M:
	aV = 0
	cK = m.G1
	if cK == 2 {
		goto at
	}
	ac = e
	ad = 16963808
	w = c
	aW = aV
au:
	cT = m.G1
	if cT == 2 {
		goto av
	}
	aX = aV
aw:
	c0 = m.G1
	if c0 == 0 {
		goto ax
	}
	af = aW
ay:
	c2 = m.G1
	aY = 0
	if base.B2i32(c2 == aY)|base.B2i32(aX == aY) != 0 {
		goto az
	}
	aZ = w
aA:
	c5 = m.G1
	if c5 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	df = m.G1
	if df == 1 {
		x = e
		y = o
		z = ab
		A = v
		B = p
		C = h
		D = 3
		goto a
	}
	a1 = a0
	goto N
at:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(K)))
	cQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ac = cP
	ad = cQ
	w = cR
	aW = cS
	goto au
aC:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ac
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = af
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 16
	a0 = 0
	goto g
av:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	aX = cZ
	goto aw
ax:
	c1 = m.G0
	ae = c1 - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = w
	af = ae
	goto ay
az:
	m.StepsLeft = b - 1
	c3 = Fn5794(m, ac, ad, w)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto aC
	}
	aZ = c3
	goto aA
aB:
	m.G0 = af + 16
	a0 = aZ
	goto g
O:
	dh = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	di = *(*int32)(unsafe.Add(a, _consts[57]))
	ag = di
	ah = c + 12
	ai = dh
	goto P
Q:
	dk = m.G1
	if dk == 2 {
		goto aD
	}
	aj = ai
	ak = ag
	al = 1
	am = ah
aE:
	dt = m.G1
	du = m.G1
	if du == 2 {
		goto aF
	}
	a2 = 0
aG:
	if base.B2i32(dt == 0)|base.B2i32(a2 == 0) != 0 {
		goto aH
	}
aI:
	dD = m.G1
	if dD == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dN = m.G1
	if dN == 1 {
		x = e
		y = o
		z = ag
		A = ah
		B = p
		C = ai
		D = 4
		goto a
	}
	goto c
aD:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(N)))
	dq = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aj = dp
	ak = dq
	al = dr
	am = ds
	goto aE
aJ:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aj
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = am
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	goto h
aF:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	a2 = dA
	goto aG
aH:
	a3 = 1
	m.StepsLeft = b - 1
	dB = Fn7002(m, aj, ak, al, am, a3)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == a3 {
		goto aJ
	}
	goto aI
R:
	m.G0 = c + 16
	goto d
q:
	m.G0 = E + 16
	m.StepsLeft = b
	return 2
}
func Fn2652(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bn, bo, bp, bq, br, h, bs, bt, bu, bv, bw, bx, by, d, i int32
	var at, au, V, av, W, bz, bA, bB, bC, bD, bE, bF, j, bG, bH, aw int32
	var ax, ay, az, bI, bJ, aA, X, A, B, bK, aB, aC, bL, bM, bN, bO int32
	var bP, aD, bQ, bR, I, aE, bS, Y, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var aF, b1, b2, Z, b3, aG, b4, b5, aa, b6, b7, b8, b9, ca, cb, aH int32
	var cc, cd, ce, aI, cf, q, cg, aJ, aK, aL, ch, ci, J, K, k, cj int32
	var ck, cl, cm, cn, co, cp, ab, cq, cr, cs, L, ac, ad, ct, cu, cv int32
	var cw, cx, cy, cz, cA, aM, aN, cB, cC, aO, cD, cE, cF, cG, cH, cI int32
	var cJ, ae, cK, cL, cM, aP, aQ, cN, N, cO, aR, aS, aT, cP, aU, aV int32
	var af, g, cQ, e, r, cR, aW, l, C, ag, D, aX, aY, aZ, a0, a1 int32
	var O, s, a2, ah, a3, cS, E, cT, cU, cV, cW, cX, cY, cZ, n, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, a4, c8, c9, a5, ai, da, aj, a6, ak int32
	var al, db, a7, dc, a8, F, dd, de, df, dg, dh, a9, di, dj, dk, dl int32
	var dm, am, dn, c, do, dp, P, dq, Q, dr, ba, R, ds, an, t, bb int32
	var bc, bd, be, ao, bf, bg, bh, ap, bi, bj, dt, G, bk, o, du, dv int32
	var dw, dx, bl, dy, dz, aq, dA, S, ar, dB, dC, dD, bm, dE, H, T int32
	var U, dF, dG, as, dH, dI, dJ, u, v, w, x, y, z, dK, dL, dM int32
	var dN, dO, dP, p, dQ, dR, dS int32
	_ = dv
	f = 0
	bn = m.G1
	if bn == 2 {
		goto o
	}
	d = l0
	i = l1
	at = f
	au = f
	V = f
	av = f
	W = f
p:
	bz = m.G1
	if bz == 2 {
		goto q
	}
	j = f
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	X = at
	A = au
	B = av
t:
	bK = m.G1
	aB = 0
	if base.B2i32(bK == aB)|base.B2i32(j == aB) != 0 {
		goto u
	}
	q = X
v:
	cg = m.G1
	if cg == 0 {
		goto w
	}
	K = V
	k = W
x:
	cj = m.G1
	if k&base.B2i32(cj == 0) != 0 {
		af = q
		g = A
		goto h
	}
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	N = q
z:
	cO = m.G1
	if cO == 0 {
		goto A
	}
	aU = N
	aV = A
B:
	af = aU
	g = aV
h:
	cQ = m.G1
	if cQ == 0 {
		goto C
	}
	e = af
	r = K
D:
	cR = m.G1
	if cR == 0 {
		goto E
	}
F:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	c = g
H:
	do = m.G1
	if do == 0 {
		goto I
	}
	o = d
J:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(j == 3) != 0 {
		goto K
	}
L:
	dx = m.G1
	if dx == 0 {
		goto M
	}
	S = o
	ar = e
N:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(j == 4) != 0 {
		goto O
	}
	bm = S
P:
	dE = m.G1
	if dE == 0 {
		goto Q
	}
	H = bm
	T = ar
	U = c
e:
	dF = m.G1
	if dF == 0 {
		goto R
	}
	as = H
S:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(j == 5) != 0 {
		goto T
	}
U:
	dJ = m.G1
	if dJ == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 28
	br = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+24))
	by = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = bs
	i = by
	at = bt
	au = bu
	V = bv
	av = bw
	W = bx
	goto p
a:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = z
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = y
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 28
	m.StepsLeft = b
	return 0
q:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	j = bF
	goto r
s:
	bH = m.G0
	aw = 16
	ax = bH - aw
	m.G0 = ax
	ay = d + aw
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bI = base.B2i32(az&32 == 0)
	if az&32 == 0 {
		goto W
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = bJ
X:
	X = bI
	A = aA
	B = ax
	goto t
W:
	aA = ay
	goto X
u:
	aC = 0
	bL = m.G1
	if bL == 2 {
		goto Y
	}
	I = d
	aE = aC
Z:
	bS = m.G1
	if bS != 0 {
		goto aa
	}
	Y = 0
ab:
	bT = m.G1
	bU = m.G1
	if bU == 2 {
		goto ac
	}
	aF = aC
ad:
	if base.B2i32(bT == 0)|base.B2i32(aF == 0) != 0 {
		goto ae
	}
	Z = I
af:
	b3 = m.G1
	if b3 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cf = m.G1
	if cf == 1 {
		u = d
		v = X
		w = A
		x = V
		y = W
		z = 0
		goto a
	}
	q = aI
	goto v
ah:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = I
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = Y
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 8
	aI = 0
	goto i
Y:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	bR = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	I = bQ
	aE = bR
	goto Z
aa:
	Y = aE
	goto ab
ac:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aF = b0
	goto ad
ae:
	m.StepsLeft = b - 1
	b1 = Fn1919(m, I)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto ah
	}
	Z = b1
	goto af
ag:
	if Z < 0 {
		aa = Y
		goto j
	}
	aG = Z & 16777215
	b4 = *(*int32)(unsafe.Add(a, _consts[28]))
	if b4 <= aG {
		aa = 0
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aG<<4)+uint32(_consts[29])))
	aa = b5
j:
	aI = aa
	goto i
w:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[45]))
	if aK < aJ {
		J = aJ
		goto k
	}
	aL = aK & 16777215
	ch = *(*int32)(unsafe.Add(a, _consts[28]))
	if ch <= aL {
		J = 0
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aL<<4)+uint32(_consts[29])))
	J = ci
k:
	K = J
	k = base.B2i32(J == q)
	goto x
y:
	cl = m.G1
	if cl == 2 {
		goto ai
	}
	L = d
	ac = q
	ad = K
aj:
	ct = m.G1
	cu = m.G1
	if cu == 2 {
		goto ak
	}
	aM = 0
al:
	if base.B2i32(ct == 0)|base.B2i32(aM == 0) != 0 {
		goto am
	}
	aO = L
an:
	cD = m.G1
	if cD == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aQ = 1
	cN = m.G1
	if cN == aQ {
		u = d
		v = q
		w = A
		x = K
		y = k
		z = aQ
		goto a
	}
	N = aP
	goto z
ai:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 12
	cp = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	cr = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	L = cq
	ac = cr
	ad = cs
	goto aj
ap:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aN
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = L
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ad
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
	aP = 0
	goto l
ak:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aM = cA
	goto al
am:
	aN = 0
	m.StepsLeft = b - 1
	cB = Fn5910(m, L, ac, ad, aN, 2)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto ap
	}
	aO = cB
	goto an
ao:
	aP = aO
	goto l
A:
	aR = N + 16
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	aT = base.B2i32(aS&32 == 0)
	if aS&32 == 0 {
		af = aT
		g = aR
		goto h
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aR)))
	aU = aT
	aV = cP
	goto B
C:
	*(*int32)(unsafe.Add(a, _consts[46])) = 58
	e = 0
	r = 1
	goto D
E:
	if r != 0 {
		H = d
		T = e
		U = g
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aW == 0 {
		O = e
		s = f
		goto f
	}
	l = aW
	C = e
	ag = g + 1
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D == 0 {
		goto ar
	}
	if l == D {
		goto m
	}
	if uint32(l-65) < 26 {
		goto as
	}
	aX = l
at:
	if uint32(D-65) < 26 {
		goto au
	}
	aY = D
av:
	if aX == aY {
		goto m
	}
	O = C
	s = l
f:
	if uint32(s-65) < 26 {
		goto aw
	}
	a2 = s
ax:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32(ah-65) < 26 {
		goto ay
	}
	a3 = ah
az:
	if a2-a3 != 0 {
		H = d
		T = e
		U = g
		goto e
	}
	goto F
aA:
	O = a0
	s = f
	goto f
ar:
	O = C
	s = l
	goto f
m:
	aZ = 1
	a0 = C + aZ
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if a1 != 0 {
		l = a1
		C = a0
		ag = ag + aZ
		goto aq
	}
	goto aA
as:
	aX = l | 32
	goto at
au:
	aY = D | 32
	goto av
aw:
	a2 = s | 32
	goto ax
ay:
	a3 = ah | 32
	goto az
G:
	E = 0
	cT = m.G1
	if cT == 2 {
		goto aB
	}
	n = 16904049
aC:
	c0 = m.G1
	c1 = m.G1
	if c1 == 2 {
		goto aD
	}
	a4 = E
aE:
	if base.B2i32(c0 == 0)|base.B2i32(a4 == 0) != 0 {
		goto aF
	}
aG:
	c9 = m.G1
	if c9 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dn = m.G1
	if dn == 1 {
		u = d
		v = e
		w = g
		x = r
		y = k
		z = 2
		goto a
	}
	c = am
	goto H
aB:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	n = cZ
	goto aC
aI:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	a9 = 4
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + a9
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = n
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + a9
	am = 0
	goto g
aD:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a4 = c7
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn8079(m)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aI
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	a5 = Fn8196(m, n, 61)
	a = m.M
	b = m.StepsLeft
	if n == a5 {
		goto aJ
	}
	ai = a5 - n
	da = int32(*(*uint8)(unsafe.Add(a, uint32(ai+n))))
	if da != 0 {
		F = E
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[58]))
	if aj == 0 {
		F = E
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if a6 == 0 {
		F = E
		goto b
	}
	ak = a6
	al = aj + 4
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	db = Fn8204(m, n, ak, ai)
	a = m.M
	b = m.StepsLeft
	if db == 0 {
		goto aL
	}
aM:
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if a8 != 0 {
		ak = a8
		al = al + 4
		goto aK
	}
	F = E
b:
	am = F
	goto g
aJ:
	am = 0
	goto g
aN:
	F = a7 + 1
	goto b
aL:
	a7 = ak + ai
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if dc == 61 {
		goto aN
	}
	goto aM
I:
	if c == 0 {
		H = d
		T = e
		U = c
		goto e
	}
	if c&3 == 0 {
		t = c
		goto c
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dp == 0 {
		goto aO
	}
	P = c + 1
	if P&3 == 0 {
		t = P
		goto c
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dq == 0 {
		G = P
		goto d
	}
	Q = c + 2
	if Q&3 == 0 {
		t = Q
		goto c
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dr == 0 {
		G = Q
		goto d
	}
	ba = 3
	R = c + ba
	if R&ba == 0 {
		t = R
		goto c
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ds == 0 {
		G = R
		goto d
	}
	an = c + 4
	if an&3 != 0 {
		G = an
		goto d
	}
	t = an
c:
	bb = t - 5
	bc = t - 4
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = 4
	be = bb + bd
	ao = bc + bd
	bf = *(*int32)(unsafe.Add(a, uint32(ao)))
	bg = -2139062144
	if (16843008-bf|bf)&bg == bg {
		bb = be
		bc = ao
		goto aP
	}
	bh = be
	ap = ao
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = 1
	bj = bh + bi
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if dt != 0 {
		bh = bj
		ap = ap + bi
		goto aQ
	}
	G = bj
d:
	bk = G - c
aR:
	o = bk
	goto J
aO:
	bk = 0
	goto aR
K:
	m.StepsLeft = b - 1
	dv = Fn5882(m, i, o)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		u = o
		v = e
		w = c
		x = r
		y = k
		z = 3
		goto a
	}
	goto L
M:
	bl = i + 16
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if dy&32 != 0 {
		goto aS
	}
	aq = bl
aT:
	if o == 0 {
		goto n
	}
	if o == 0 {
		goto n
	}
	base.MemoryCopy(m, aq, c, o)
n:
	dA = *(*int32)(unsafe.Add(a, _consts[45]))
	S = dA
	ar = aq
	goto N
aS:
	dz = *(*int32)(unsafe.Add(a, uint32(bl)))
	aq = dz
	goto aT
O:
	m.StepsLeft = b - 1
	dC = Fn1948(m, i, S)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		u = S
		v = ar
		w = c
		x = r
		y = k
		z = 4
		goto a
	}
	bm = dC
	goto P
Q:
	m.G0 = B + 16
	m.StepsLeft = b
	return i
R:
	*(*int32)(unsafe.Add(a, uint32(B))) = H
	dG = *(*int32)(unsafe.Add(a, _consts[1]))
	as = dG
	goto S
T:
	m.StepsLeft = b - 1
	Fn2345(m, as, 16784993, B)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		u = as
		v = T
		w = U
		x = r
		y = k
		z = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bv, bw, bx, by, bz, f, bA, bB, bC, bD, bE, bF, bG, J, K int32
	var aD, r, aE, aF, s, bH, bI, bJ, bK, bL, bM, bN, e, bO, bP, ah int32
	var bQ, bR, aG, ai, aH, bS, bT, aj, L, c, bU, aI, bV, d, N, bW int32
	var aJ, ak, bX, bY, bZ, b0, b1, aK, b2, b3, t, aL, b4, b5, b6, b7 int32
	var b8, b9, ca, al, cb, aM, O, aN, cc, P, cd, aO, ce, cf, am, cg int32
	var z, aP, ch, ci, an, cj, ck, aQ, cl, aR, cm, aS, aT, aU, cn, co int32
	var cp, cq, cr, cs, aV, ct, cu, cv, ao, cw, u, cx, cy, A, cz, aW int32
	var cA, cB, aX, cC, ap, cD, aq, cE, cF, B, cG, aY, cH, cI, cJ, ar int32
	var cK, as, cL, C, Q, R, cM, cN, cO, aZ, cP, a0, S, T, g, cQ int32
	var a1, cR, at, cS, cT, cU, cV, cW, U, cX, cY, cZ, c0, v, V, a2 int32
	var a3, c1, c2, c3, c4, c5, c6, c7, au, c8, c9, a4, D, h, da, db int32
	var a5, dc, dd, a6, W, de, a7, df, dg, av, aw, dh, a8, di, dj, a9 int32
	var ba, bb, bc, dk, dl, dm, dn, do, dp, X, dq, dr, ds, bd, dt, Y int32
	var du, be, bf, bg, bh, E, F, dv, ax, Z, dw, ay, dx, dy, dz, dA int32
	var dB, aa, dC, dD, dE, dF, w, ab, bi, bj, dG, dH, dI, dJ, dK, dL int32
	var dM, az, dN, dO, bk, G, i, dP, dQ, bl, dR, dS, bm, ac, dT, bn int32
	var dU, dV, aA, aB, dW, bo, dX, dY, bp, bq, br, bs, dZ, d0, d1, d2 int32
	var d3, d4, ad, d5, d6, d7, bt, d8, ae, d9, ea, x, H, af, I, ag int32
	var eb, aC, ec, ed, ee, bu, ef, j, k, l, n, o, p, eg, eh, ei int32
	var ej, ek, el, q, em, en, eo int32
	y = 0
	bv = m.G1
	if bv == 2 {
		goto k
	}
	J = l0
	K = l1
	aD = l2
	r = y
	aE = y
	aF = y
	s = y
l:
	bH = m.G1
	if bH == 2 {
		goto m
	}
	e = y
n:
	bO = m.G1
	if bO == 0 {
		goto o
	}
	aj = aD
	L = aE
	c = aF
p:
	bU = m.G1
	if bU == 0 {
		goto q
	}
	d = J
	N = aj
r:
	bW = m.G1
	aJ = 0
	if base.B2i32(bW == aJ)|base.B2i32(e == aJ) != 0 {
		goto s
	}
	u = L
t:
	cx = m.G1
	if cx == 0 {
		goto u
	}
	A = N
v:
	cz = m.G1
	if A != 0 {
		goto w
	}
	aW = 1
x:
	if aW != 0 {
		goto y
	}
	aq = A
z:
	cE = m.G1
	if cE == 0 {
		goto A
	}
	B = aq
B:
	cG = m.G1
	if B != 0 {
		goto C
	}
	aY = 1
D:
	if aY != 0 {
		goto E
	}
	as = B
F:
	cL = m.G1
	if cL == 0 {
		goto G
	}
	C = as
	Q = r
	R = s
H:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	aZ = u
J:
	cP = m.G1
	if cP == 0 {
		goto K
	}
	S = Q
	T = aZ
	g = R
L:
	cQ = m.G1
	if g != 0 {
		goto M
	}
	a1 = 1
N:
	if a1 != 0 {
		goto O
	}
	E = C
	F = T
P:
	dv = m.G1
	if dv == 0 {
		goto Q
	}
	Z = S
R:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	ae = Z
T:
	d9 = m.G1
	if d9 == 0 {
		goto U
	}
V:
	x = d
	H = E
	af = ae
	I = F
	ag = g
b:
	eb = m.G1
	if eb != 0 {
		goto W
	}
	aC = c + 30
X:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 6) != 0 {
		goto Y
	}
	bu = x
Z:
	ef = m.G1
	if ef == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 28
	bz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = bA
	K = bG
	aD = bB
	r = bD
	aE = bE
	aF = bC
	s = bF
	goto l
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = p
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(q))) = j
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 28
	m.StepsLeft = b
	return 0
m:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	e = bN
	goto n
o:
	bP = m.G0
	ah = bP - 32
	m.G0 = ah
	bQ = 0
	*(*uint16)(unsafe.Add(a, uint32(ah)+30)) = uint16(bQ)
	bR = m.G0
	aG = 16
	ai = bR - aG
	m.G0 = ai
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aH
	bS = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	m.StepsLeft = b - 1
	bT = Fn6940(m, bS)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + aG
	aj = 0
	L = bT
	c = ah
	goto p
q:
	if L != 0 {
		aI = J - 1
		bV = *(*int32)(unsafe.Add(a, uint32(aI<<2+K)))
		d = aI
		N = bV
		goto r
	}
	x = J
	H = aj
	af = r
	I = 1819
	ag = s
	goto b
s:
	ak = 0
	bX = m.G1
	if bX == 2 {
		goto ab
	}
	t = N
	aL = ak
ac:
	b4 = m.G1
	if b4 == 2 {
		goto ad
	}
	al = ak
ae:
	cb = m.G1
	if cb == 0 {
		goto af
	}
	O = aL
	aN = ak
ag:
	cc = m.G1
	if cc == 0 {
		goto ah
	}
	P = O
ai:
	cd = m.G1
	aO = 0
	if base.B2i32(cd == aO)|base.B2i32(al == aO) != 0 {
		goto aj
	}
	am = t
ak:
	cg = m.G1
	if cg == 0 {
		goto al
	}
	z = am
	aP = P
am:
	ch = m.G1
	if ch == 0 {
		goto an
	}
	an = aP
ao:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(al == 1) != 0 {
		goto ap
	}
	aR = z
aq:
	cm = m.G1
	if cm == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cw = m.G1
	if cw == 1 {
		j = d
		k = N
		l = r
		n = L
		o = s
		p = 0
		goto a
	}
	u = ao
	goto t
ab:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 8
	b1 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	t = b2
	aL = b3
	goto ac
d:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aU
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aT
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	ao = 0
	goto c
ad:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	al = ca
	goto ae
af:
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	O = aM
	aN = aM & 32768
	goto ag
ah:
	if aN != 0 {
		z = t
		aP = O
		goto am
	}
	P = int32(uint32(O)>>16) & 15
	goto ai
aj:
	m.StepsLeft = b - 1
	ce = Fn3097(m, t, P)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aS = t
		aT = P
		aU = 0
		goto d
	}
	am = ce
	goto ak
al:
	ao = am
	goto c
an:
	ci = *(*int32)(unsafe.Add(a, uint32(z+28)))
	an = ci
	goto ao
ap:
	m.StepsLeft = b - 1
	ck = Fn3097(m, z, an)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cl = m.G1
	if cl == aQ {
		aS = z
		aT = an
		aU = aQ
		goto d
	}
	aR = ck
	goto aq
ar:
	ao = aR
	goto c
u:
	cy = *(*int32)(unsafe.Add(a, _consts[59]))
	A = cy
	goto v
w:
	aW = cz
	goto x
y:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 1) != 0 {
		goto as
	}
	ap = A
at:
	cD = m.G1
	if cD == 0 {
		goto au
	}
av:
	aq = ap
	goto z
as:
	m.StepsLeft = b - 1
	cB = Fn6292(m, 16850415, 9)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cC = m.G1
	if cC == aX {
		j = d
		k = A
		l = r
		n = u
		o = s
		p = aX
		goto a
	}
	ap = cB
	goto at
au:
	*(*int32)(unsafe.Add(a, _consts[59])) = ap
	goto av
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aq
	cF = *(*int32)(unsafe.Add(a, _consts[60]))
	B = cF
	goto B
C:
	aY = cG
	goto D
E:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 2) != 0 {
		goto aw
	}
	ar = B
ax:
	cK = m.G1
	if cK == 0 {
		goto ay
	}
az:
	as = ar
	goto F
aw:
	m.StepsLeft = b - 1
	cI = Fn6292(m, 16834305, 15)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		j = d
		k = B
		l = r
		n = u
		o = s
		p = 2
		goto a
	}
	ar = cI
	goto ax
ay:
	*(*int32)(unsafe.Add(a, _consts[60])) = ar
	goto az
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	C = 0
	Q = c + 20
	R = c + 12
	goto H
I:
	m.StepsLeft = b - 1
	cN = Fn1828(m, u, Q, 2, R)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		j = d
		k = C
		l = Q
		n = u
		o = R
		p = 3
		goto a
	}
	aZ = cN
	goto J
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = a0
	T = 1819
	g = base.B2i32(a0 == 10)
	goto L
M:
	a1 = cQ
	goto N
O:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(e == 4) != 0 {
		goto aA
	}
	Y = C
aB:
	du = m.G1
	if du != 0 {
		goto aC
	}
	if Y != 0 {
		goto aD
	}
	be = 1819
aE:
	if Y != 0 {
		goto aF
	}
	bf = 0
aG:
	bg = be
	bh = bf
aH:
	E = bh
	F = bg
	goto P
aA:
	at = 0
	cS = m.G1
	if cS == 2 {
		goto aI
	}
	v = S
	V = 16850415
	a2 = at
	a3 = at
aJ:
	c1 = m.G1
	if c1 == 2 {
		goto aK
	}
	au = at
aL:
	c8 = m.G1
	if c8 == 0 {
		goto aM
	}
	D = a2
	h = a3
aN:
	da = m.G1
	if da == 0 {
		goto aO
	}
	db = m.G1
	a5 = 0
	if base.B2i32(db == a5)|base.B2i32(au == a5) != 0 {
		goto aP
	}
aQ:
	dd = m.G1
	if dd != 0 {
		goto aR
	}
	a6 = base.B2i32(v != 2)
aS:
	W = a6
e:
	de = m.G1
	if de == 0 {
		goto aT
	}
	a7 = W
aU:
	df = m.G1
	if df == 0 {
		goto aV
	}
	av = v
	aw = V
aW:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(au == 1) != 0 {
		goto aX
	}
aY:
	dj = m.G1
	if dj == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dt = m.G1
	if dt == 1 {
		j = d
		k = C
		l = S
		n = T
		o = g
		p = 4
		goto a
	}
	Y = bd
	goto aB
aI:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 16
	cW = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(U)))
	cY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	v = cX
	V = cY
	a2 = c0
	a3 = cZ
	goto aJ
g:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bc
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(X))) = a9
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bb
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	bd = 0
	goto f
aK:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	au = c7
	goto aL
aM:
	c9 = m.G0
	a4 = c9 - 32
	m.G0 = a4
	D = 1
	h = a4
	goto aN
aO:
	switch v {
	case 0:
		goto a0
	default:
	case 6:
		W = D
		goto e
	}
	a7 = D
	goto aU
a0:
	W = 0
	goto e
aP:
	m.StepsLeft = b - 1
	Fn2358(m, 17900416, h)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		a9 = v
		ba = V
		bb = D
		bc = 0
		goto g
	}
	goto aQ
aR:
	a6 = D
	goto aS
aT:
	m.G0 = h + 32
	bd = W
	goto f
aV:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	dg = *(*int32)(unsafe.Add(a, _consts[1]))
	av = dg
	aw = h + 16
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn2345(m, av, 17900416, aw)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	di = m.G1
	if di == a8 {
		a9 = av
		ba = aw
		bb = a7
		bc = a8
		goto g
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	bg = T
	bh = Y
	goto aH
aD:
	be = 1820
	goto aE
aF:
	bf = 1821
	goto aG
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ax == 10 {
		x = d
		H = E
		af = ax
		I = F
		ag = g
		goto b
	}
	Z = ax
	goto R
S:
	ay = 0
	dx = m.G1
	if dx == 2 {
		goto a1
	}
	w = Z
	ab = 16834305
	bi = ay
	bj = ay
a2:
	dG = m.G1
	if dG == 2 {
		goto a3
	}
	az = ay
a4:
	dN = m.G1
	if dN == 0 {
		goto a5
	}
	G = bi
	i = bj
a6:
	dP = m.G1
	if dP == 0 {
		goto a7
	}
	dQ = m.G1
	bl = 0
	if base.B2i32(dQ == bl)|base.B2i32(az == bl) != 0 {
		goto a8
	}
a9:
	dS = m.G1
	if dS != 0 {
		goto ba
	}
	bm = base.B2i32(w != 2)
bb:
	ac = bm
h:
	dT = m.G1
	if dT == 0 {
		goto bc
	}
	bn = ac
bd:
	dU = m.G1
	if dU == 0 {
		goto be
	}
	aA = w
	aB = ab
bf:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(az == 1) != 0 {
		goto bg
	}
bh:
	dY = m.G1
	if dY == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d8 = m.G1
	if d8 == 1 {
		j = d
		k = E
		l = Z
		n = F
		o = g
		p = 5
		goto a
	}
	ae = bt
	goto T
a1:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 16
	dB = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aa)))
	dD = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	w = dC
	ab = dD
	bi = dF
	bj = dE
	goto a2
j:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bs
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bp
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = br
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	bt = 0
	goto i
a3:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	az = dM
	goto a4
a5:
	dO = m.G0
	bk = dO - 32
	m.G0 = bk
	G = 1
	i = bk
	goto a6
a7:
	switch w {
	case 0:
		goto bj
	default:
	case 6:
		ac = G
		goto h
	}
	bn = G
	goto bd
bj:
	ac = 0
	goto h
a8:
	m.StepsLeft = b - 1
	Fn2358(m, 17900416, i)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		bp = w
		bq = ab
		br = G
		bs = 0
		goto j
	}
	goto a9
ba:
	bm = G
	goto bb
bc:
	m.G0 = i + 32
	bt = ac
	goto i
be:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	dV = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = dV
	aB = i + 16
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn2345(m, aA, 17900416, aB)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dX = m.G1
	if dX == bo {
		bp = aA
		bq = aB
		br = bn
		bs = bo
		goto j
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if ae != 0 {
		x = d
		H = E
		af = ae
		I = F
		ag = g
		goto b
	}
	ea = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(ea)
	goto V
W:
	aC = af
	goto X
Y:
	m.StepsLeft = b - 1
	ed = Fn2779(m, I, x, K, aC, H)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		j = x
		k = H
		l = aC
		n = I
		o = ag
		p = 6
		goto a
	}
	bu = ed
	goto Z
aa:
	m.G0 = c + 32
	m.StepsLeft = b
	return bu
}
func Fn2756(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a3, a4, a5, a6, a7, t, a8, a9, ba, bb, bc, c, av, u, v int32
	var w, bd, be, bf, bg, bh, bi, bj, f, bk, p, bl, bm, aw, ax, T int32
	var d, g, bn, x, ay, U, V, W, bo, az, bp, bq, h, L, br, X int32
	var bs, Y, bt, bu, N, bv, bw, bx, by, bz, Z, bA, bB, bC, e, y int32
	var aA, bD, bE, bF, bG, bH, bI, bJ, O, bK, q, bL, bM, aB, aC, z int32
	var A, aD, bN, aa, aE, bO, aF, bP, bQ, bR, aG, bS, P, bT, bU, aH int32
	var B, C, bV, aI, bW, bX, aJ, aK, aL, bY, bZ, ab, b0, b1, b2, ac int32
	var ad, ae, af, b3, b4, b5, b6, b7, b8, ag, b9, ca, cb, aM, aN, cc int32
	var ah, cd, D, ce, cf, aO, aP, ai, E, F, cg, Q, aj, ak, ch, ci int32
	var cj, aQ, ck, cl, aR, aS, cm, aT, aU, aV, al, cn, co, aW, r, G int32
	var H, I, J, cp, cq, cr, aX, am, an, ao, ap, cs, ct, R, cu, cv int32
	var cw, S, aq, ar, as, at, cx, cy, cz, aY, aZ, a0, a1, a2, cA, cB int32
	var au, cC, cD, cE, i, j, k, l, n, o, cF, cG, cH, cI, cJ, cK int32
	var K, cL, cM, cN int32
	s = 0
	a3 = m.G1
	if a3 == 2 {
		goto f
	}
	c = l0
	av = s
	u = s
	v = s
	w = s
g:
	bd = m.G1
	if bd == 2 {
		goto h
	}
	f = s
i:
	bk = m.G1
	if bk != 0 {
		goto j
	}
	p = base.B2i32(c == 0)
k:
	bl = m.G1
	if bl == 0 {
		goto l
	}
	T = p
	d = v
	g = w
m:
	bn = m.G1
	if bn == 0 {
		goto n
	}
	V = T
	W = u
o:
	bo = m.G1
	az = 0
	if base.B2i32(bo == az)|base.B2i32(f == az) != 0 {
		goto p
	}
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	h = V
	L = W
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	ah = L
v:
	cd = m.G1
	if cd != 0 {
		goto w
	}
	D = base.B2i32(ah == 0)
x:
	ce = m.G1
	if ce == 0 {
		goto y
	}
	ai = c
	E = D
	F = g
z:
	cg = m.G1
	if cg == 0 {
		goto A
	}
	ak = ai
B:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	cj = m.G1
	if cj == 0 {
		goto E
	}
	aQ = ak
F:
	ck = m.G1
	if ck != 0 {
		goto G
	}
	if F&1 != 0 {
		goto H
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = cl
I:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+144))))
	cm = base.B2i32(aS == 0)
	if aS == 0 {
		aY = cm
		aZ = h
		a0 = E
		a1 = d
		a2 = F
		goto J
	}
	aT = 4
K:
	aU = E
	aV = F
	al = aT
L:
	cn = m.G1
	if cn == 0 {
		goto M
	}
	r = al
	G = h
	H = aU
	I = d
	J = aV
b:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
O:
	cr = m.G1
	if cr == 0 {
		goto P
	}
	aX = r
	am = G
	an = H
	ao = I
	ap = J
Q:
	cs = m.G1
	if cs == 0 {
		goto R
	}
	R = aX
S:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
U:
	cw = m.G1
	if cw == 0 {
		goto V
	}
	S = R
	aq = am
	ar = an
	as = ao
	at = ap
W:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	cz = m.G1
	if cz == 0 {
		goto Z
	}
	aY = S
	aZ = aq
	a0 = ar
	a1 = as
	a2 = at
J:
	cA = m.G1
	if cA == 0 {
		goto aa
	}
	au = aY
ab:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
ad:
	cE = m.G1
	if cE == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = a8
	av = a9
	u = bc
	v = ba
	w = bb
	goto g
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = o
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = n
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 20
	m.StepsLeft = b
	return 0
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	f = bj
	goto i
j:
	p = av
	goto k
l:
	if p != 0 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	if c&3 != 0 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm&31 != 12 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ax = aw & -2
	T = ax
	d = ax
	g = aw
	goto m
n:
	x = T
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = base.B2i32(x == 17890920)
	if x == 17890920 {
		h = x
		L = ay
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if U != 0 {
		x = U
		goto af
	}
	V = U
	W = ay
	goto o
p:
	m.StepsLeft = b - 1
	Fn2371(m, d, 17890920)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		i = c
		j = V
		k = W
		l = d
		n = g
		o = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	X = c + 20
	if g&1 == 0 {
		goto ag
	}
	Y = X
ah:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(Y+144))))
	if bt == 0 {
		aX = c
		am = Y
		an = L
		ao = X
		ap = g
		goto Q
	}
	m.StepsLeft = b
	return 6
ag:
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bs
	goto ah
u:
	N = 0
	bv = m.G1
	if bv == 2 {
		goto ai
	}
	e = c
	y = N
	aA = N
aj:
	bD = m.G1
	if bD == 2 {
		goto ak
	}
	O = N
al:
	bK = m.G1
	if bK != 0 {
		goto am
	}
	q = base.B2i32(e == 0)
an:
	bL = m.G1
	if bL == 0 {
		goto ao
	}
	z = y
	A = q
	aD = N
ap:
	bN = m.G1
	if bN == 0 {
		goto aq
	}
ar:
	bO = m.G1
	aF = 0
	if base.B2i32(bO == aF)|base.B2i32(O == aF) != 0 {
		goto as
	}
at:
	bQ = m.G1
	if bQ == 0 {
		goto au
	}
av:
	bR = m.G1
	if bR == 0 {
		goto aw
	}
	B = z
	C = A
c:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(O == 1) != 0 {
		goto ax
	}
ay:
	bX = m.G1
	if bX == 0 {
		goto az
	}
	aJ = e
	aK = B
	aL = C
aA:
	bY = m.G1
	if bY == 0 {
		goto aB
	}
	ab = aJ
aC:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(O == 2) != 0 {
		goto aD
	}
aE:
	b2 = m.G1
	if b2 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = 1
	cc = m.G1
	if cc == aN {
		i = c
		j = h
		k = L
		l = d
		n = g
		o = aN
		goto a
	}
	ah = aM
	goto v
ai:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 12
	bz = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	bB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	e = bA
	y = bC
	aA = bB
	goto aj
d:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = af
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ad
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	aM = 0
	goto e
ak:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	O = bJ
	goto al
am:
	q = aA
	goto an
ao:
	if q != 0 {
		B = y
		C = q
		goto c
	}
	if e&3 != 0 {
		B = y
		C = q
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if bM&31 != 12 {
		B = y
		C = q
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aC = aB & -2
	z = aB
	A = aC
	aD = aC
	goto ap
aq:
	aa = aD
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 17890920 {
		goto av
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if aE != 0 {
		aa = aE
		goto aG
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2371(m, A, 17890920)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		ac = e
		ad = z
		ae = A
		af = 0
		goto d
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	aG = e + 20
	if z&1 == 0 {
		goto aH
	}
	P = aG
aI:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(P+144))))
	if bT == 0 {
		aJ = P
		aK = z
		aL = A
		goto aA
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P+28)))
	if bU != 0 {
		goto aJ
	}
	aH = 6
aK:
	aM = aH
	goto e
aH:
	bS = *(*int32)(unsafe.Add(a, uint32(aG)))
	P = bS
	goto aI
aJ:
	aH = 0
	goto aK
ax:
	m.StepsLeft = b - 1
	Fn2372(m, e, 16795558)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bW = m.G1
	if bW == aI {
		ac = e
		ad = B
		ae = C
		af = aI
		goto d
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = bZ
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2345(m, ab, 16795563, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		ac = ab
		ad = aK
		ae = aL
		af = 2
		goto d
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	D = ah
	goto x
y:
	if D == 0 {
		aU = D
		aV = g
		al = 256
		goto L
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if cf&31 != 12 {
		S = c
		aq = h
		ar = D
		as = d
		at = g
		goto W
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aP = aO & -2
	ai = aP
	E = aP
	F = aO
	goto z
A:
	Q = ai
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 17890920 {
		aQ = Q
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if aj != 0 {
		Q = aj
		goto aL
	}
	ak = aj
	goto B
C:
	m.StepsLeft = b - 1
	Fn2371(m, E, 17890920)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		i = ak
		j = h
		k = E
		l = d
		n = F
		o = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aT = aQ
	goto K
H:
	aR = d
	goto I
M:
	co = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if co&al != 0 {
		goto aM
	}
	aW = 0
aN:
	m.StepsLeft = b
	return aW
aM:
	aW = 6
	goto aN
N:
	m.StepsLeft = b - 1
	Fn2372(m, r, 16795558)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		i = r
		j = G
		k = H
		l = I
		n = J
		o = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	R = ct
	goto S
T:
	m.StepsLeft = b - 1
	Fn2345(m, R, 16795563, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		i = R
		j = am
		k = an
		l = ao
		n = ap
		o = 4
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	Fn2372(m, S, 16795558)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		i = S
		j = aq
		k = ar
		l = as
		n = at
		o = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	au = cB
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2345(m, au, 16795563, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		i = au
		j = aZ
		k = a0
		l = a1
		n = a2
		o = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2758(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a3, a4, a5, a6, a7, t, a8, a9, ba, bb, bc, c, av, u, v int32
	var w, bd, be, bf, bg, bh, bi, bj, f, bk, p, bl, bm, aw, ax, T int32
	var d, g, bn, x, ay, U, V, W, bo, az, bp, bq, h, L, br, X int32
	var bs, Y, bt, bu, N, bv, bw, bx, by, bz, Z, bA, bB, bC, e, y int32
	var aA, bD, bE, bF, bG, bH, bI, bJ, O, bK, q, bL, bM, aB, aC, z int32
	var A, aD, bN, aa, aE, bO, aF, bP, bQ, bR, aG, bS, P, bT, bU, aH int32
	var B, C, bV, aI, bW, bX, aJ, aK, aL, bY, bZ, ab, b0, b1, b2, ac int32
	var ad, ae, af, b3, b4, b5, b6, b7, b8, ag, b9, ca, cb, aM, aN, cc int32
	var ah, cd, D, ce, cf, aO, aP, ai, E, F, cg, Q, aj, ak, ch, ci int32
	var cj, aQ, ck, cl, aR, aS, cm, aT, aU, aV, al, cn, co, aW, r, G int32
	var H, I, J, cp, cq, cr, aX, am, an, ao, ap, cs, ct, R, cu, cv int32
	var cw, S, aq, ar, as, at, cx, cy, cz, aY, aZ, a0, a1, a2, cA, cB int32
	var au, cC, cD, cE, i, j, k, l, n, o, cF, cG, cH, cI, cJ, cK int32
	var K, cL, cM, cN int32
	s = 0
	a3 = m.G1
	if a3 == 2 {
		goto f
	}
	c = l0
	av = s
	u = s
	v = s
	w = s
g:
	bd = m.G1
	if bd == 2 {
		goto h
	}
	f = s
i:
	bk = m.G1
	if bk != 0 {
		goto j
	}
	p = base.B2i32(c == 0)
k:
	bl = m.G1
	if bl == 0 {
		goto l
	}
	T = p
	d = v
	g = w
m:
	bn = m.G1
	if bn == 0 {
		goto n
	}
	V = T
	W = u
o:
	bo = m.G1
	az = 0
	if base.B2i32(bo == az)|base.B2i32(f == az) != 0 {
		goto p
	}
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	h = V
	L = W
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	ah = L
v:
	cd = m.G1
	if cd != 0 {
		goto w
	}
	D = base.B2i32(ah == 0)
x:
	ce = m.G1
	if ce == 0 {
		goto y
	}
	ai = c
	E = D
	F = g
z:
	cg = m.G1
	if cg == 0 {
		goto A
	}
	ak = ai
B:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	cj = m.G1
	if cj == 0 {
		goto E
	}
	aQ = ak
F:
	ck = m.G1
	if ck != 0 {
		goto G
	}
	if F&1 != 0 {
		goto H
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = cl
I:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+144))))
	cm = base.B2i32(aS == 0)
	if aS == 0 {
		aY = cm
		aZ = h
		a0 = E
		a1 = d
		a2 = F
		goto J
	}
	aT = 2
K:
	aU = E
	aV = F
	al = aT
L:
	cn = m.G1
	if cn == 0 {
		goto M
	}
	r = al
	G = h
	H = aU
	I = d
	J = aV
b:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
O:
	cr = m.G1
	if cr == 0 {
		goto P
	}
	aX = r
	am = G
	an = H
	ao = I
	ap = J
Q:
	cs = m.G1
	if cs == 0 {
		goto R
	}
	R = aX
S:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
U:
	cw = m.G1
	if cw == 0 {
		goto V
	}
	S = R
	aq = am
	ar = an
	as = ao
	at = ap
W:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	cz = m.G1
	if cz == 0 {
		goto Z
	}
	aY = S
	aZ = aq
	a0 = ar
	a1 = as
	a2 = at
J:
	cA = m.G1
	if cA == 0 {
		goto aa
	}
	au = aY
ab:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
ad:
	cE = m.G1
	if cE == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = a8
	av = a9
	u = bc
	v = ba
	w = bb
	goto g
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = o
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = n
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 20
	m.StepsLeft = b
	return 0
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	f = bj
	goto i
j:
	p = av
	goto k
l:
	if p != 0 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	if c&3 != 0 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm&31 != 12 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ax = aw & -2
	T = ax
	d = ax
	g = aw
	goto m
n:
	x = T
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = base.B2i32(x == 17890920)
	if x == 17890920 {
		h = x
		L = ay
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if U != 0 {
		x = U
		goto af
	}
	V = U
	W = ay
	goto o
p:
	m.StepsLeft = b - 1
	Fn2371(m, d, 17890920)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		i = c
		j = V
		k = W
		l = d
		n = g
		o = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	X = c + 20
	if g&1 == 0 {
		goto ag
	}
	Y = X
ah:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(Y+144))))
	if bt == 0 {
		aX = c
		am = Y
		an = L
		ao = X
		ap = g
		goto Q
	}
	m.StepsLeft = b
	return 6
ag:
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bs
	goto ah
u:
	N = 0
	bv = m.G1
	if bv == 2 {
		goto ai
	}
	e = c
	y = N
	aA = N
aj:
	bD = m.G1
	if bD == 2 {
		goto ak
	}
	O = N
al:
	bK = m.G1
	if bK != 0 {
		goto am
	}
	q = base.B2i32(e == 0)
an:
	bL = m.G1
	if bL == 0 {
		goto ao
	}
	z = y
	A = q
	aD = N
ap:
	bN = m.G1
	if bN == 0 {
		goto aq
	}
ar:
	bO = m.G1
	aF = 0
	if base.B2i32(bO == aF)|base.B2i32(O == aF) != 0 {
		goto as
	}
at:
	bQ = m.G1
	if bQ == 0 {
		goto au
	}
av:
	bR = m.G1
	if bR == 0 {
		goto aw
	}
	B = z
	C = A
c:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(O == 1) != 0 {
		goto ax
	}
ay:
	bX = m.G1
	if bX == 0 {
		goto az
	}
	aJ = e
	aK = B
	aL = C
aA:
	bY = m.G1
	if bY == 0 {
		goto aB
	}
	ab = aJ
aC:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(O == 2) != 0 {
		goto aD
	}
aE:
	b2 = m.G1
	if b2 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = 1
	cc = m.G1
	if cc == aN {
		i = c
		j = h
		k = L
		l = d
		n = g
		o = aN
		goto a
	}
	ah = aM
	goto v
ai:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 12
	bz = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	bB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	e = bA
	y = bC
	aA = bB
	goto aj
d:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = af
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ad
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	aM = 0
	goto e
ak:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	O = bJ
	goto al
am:
	q = aA
	goto an
ao:
	if q != 0 {
		B = y
		C = q
		goto c
	}
	if e&3 != 0 {
		B = y
		C = q
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if bM&31 != 12 {
		B = y
		C = q
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aC = aB & -2
	z = aB
	A = aC
	aD = aC
	goto ap
aq:
	aa = aD
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 17890920 {
		goto av
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if aE != 0 {
		aa = aE
		goto aG
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2371(m, A, 17890920)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		ac = e
		ad = z
		ae = A
		af = 0
		goto d
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	aG = e + 20
	if z&1 == 0 {
		goto aH
	}
	P = aG
aI:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(P+144))))
	if bT == 0 {
		aJ = P
		aK = z
		aL = A
		goto aA
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P+28)))
	if bU != 0 {
		goto aJ
	}
	aH = 6
aK:
	aM = aH
	goto e
aH:
	bS = *(*int32)(unsafe.Add(a, uint32(aG)))
	P = bS
	goto aI
aJ:
	aH = 0
	goto aK
ax:
	m.StepsLeft = b - 1
	Fn2372(m, e, 16795558)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bW = m.G1
	if bW == aI {
		ac = e
		ad = B
		ae = C
		af = aI
		goto d
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = bZ
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2345(m, ab, 16795563, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		ac = ab
		ad = aK
		ae = aL
		af = 2
		goto d
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	D = ah
	goto x
y:
	if D == 0 {
		aU = D
		aV = g
		al = 128
		goto L
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if cf&31 != 12 {
		S = c
		aq = h
		ar = D
		as = d
		at = g
		goto W
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aP = aO & -2
	ai = aP
	E = aP
	F = aO
	goto z
A:
	Q = ai
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 17890920 {
		aQ = Q
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if aj != 0 {
		Q = aj
		goto aL
	}
	ak = aj
	goto B
C:
	m.StepsLeft = b - 1
	Fn2371(m, E, 17890920)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		i = ak
		j = h
		k = E
		l = d
		n = F
		o = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aT = aQ
	goto K
H:
	aR = d
	goto I
M:
	co = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if co&al != 0 {
		goto aM
	}
	aW = 0
aN:
	m.StepsLeft = b
	return aW
aM:
	aW = 6
	goto aN
N:
	m.StepsLeft = b - 1
	Fn2372(m, r, 16795558)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		i = r
		j = G
		k = H
		l = I
		n = J
		o = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	R = ct
	goto S
T:
	m.StepsLeft = b - 1
	Fn2345(m, R, 16795563, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		i = R
		j = am
		k = an
		l = ao
		n = ap
		o = 4
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	Fn2372(m, S, 16795558)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		i = S
		j = aq
		k = ar
		l = as
		n = at
		o = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	au = cB
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2345(m, au, 16795563, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		i = au
		j = aZ
		k = a0
		l = a1
		n = a2
		o = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2760(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a5, a6, a7, a8, a9, t, ba, bb, bc, bd, be, c, az, u, v int32
	var w, bf, bg, bh, bi, bj, bk, bl, f, bm, p, bn, bo, aA, aB, X int32
	var N, e, bp, x, aC, Y, Z, aa, bq, aD, br, bs, aE, ab, bt, O int32
	var bu, P, bv, h, y, g, bw, bx, Q, by, bz, bA, bB, bC, ac, bD int32
	var bE, bF, d, z, aF, bG, bH, bI, bJ, bK, bL, bM, R, bN, q, bO int32
	var bP, aG, aH, A, B, aI, bQ, ad, aJ, bR, aK, bS, bT, bU, aL, bV int32
	var S, bW, bX, aM, C, D, bY, aN, bZ, b0, aO, aP, aQ, b1, b2, ae int32
	var b3, b4, b5, af, ag, ah, ai, b6, b7, b8, b9, ca, cb, aj, cc, cd int32
	var ce, aR, aS, cf, E, cg, ch, aT, aU, ak, F, G, ci, T, al, am int32
	var cj, ck, cl, aV, cm, an, cn, aW, co, aX, U, ao, ap, cp, cq, aY int32
	var r, H, I, J, K, cr, cs, ct, aZ, aq, ar, as, at, cu, cv, V int32
	var cw, cx, cy, W, au, av, aw, ax, cz, cA, cB, a0, a1, a2, a3, a4 int32
	var cC, cD, ay, cE, cF, cG, i, j, k, l, n, o, cH, cI, cJ, cK int32
	var cL, cM, L, cN, cO, cP int32
	s = 0
	a5 = m.G1
	if a5 == 2 {
		goto g
	}
	c = l0
	az = s
	u = s
	v = s
	w = s
h:
	bf = m.G1
	if bf == 2 {
		goto i
	}
	f = s
j:
	bm = m.G1
	if bm != 0 {
		goto k
	}
	p = base.B2i32(c == 0)
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	X = p
	N = v
	e = w
n:
	bp = m.G1
	if bp == 0 {
		goto o
	}
	Z = X
	aa = u
p:
	bq = m.G1
	aD = 0
	if base.B2i32(bq == aD)|base.B2i32(f == aD) != 0 {
		goto q
	}
r:
	bs = m.G1
	if bs == 0 {
		goto s
	}
	aE = Z
	ab = aa
t:
	bt = m.G1
	if bt == 0 {
		goto u
	}
	h = aE
	y = ab
	g = N
v:
	bw = m.G1
	if bw|y == 0 {
		goto w
	}
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	E = y
y:
	cg = m.G1
	if cg == 0 {
		goto z
	}
	ak = c
	F = E
	G = e
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	am = ak
C:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
E:
	cl = m.G1
	if cl == 0 {
		goto F
	}
	aV = am
G:
	cm = m.G1
	if cm == 0 {
		goto H
	}
	aX = aV
I:
	U = aX
	ao = F
	ap = G
e:
	cp = m.G1
	if cp == 0 {
		goto J
	}
	r = U
	H = h
	I = ao
	J = g
	K = ap
b:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
L:
	ct = m.G1
	if ct == 0 {
		goto M
	}
	aZ = r
	aq = H
	ar = I
	as = J
	at = K
N:
	cu = m.G1
	if cu == 0 {
		goto O
	}
	V = aZ
P:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
R:
	cy = m.G1
	if cy == 0 {
		goto S
	}
	W = V
	au = aq
	av = ar
	aw = as
	ax = at
T:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
V:
	cB = m.G1
	if cB == 0 {
		goto W
	}
	a0 = W
	a1 = au
	a2 = av
	a3 = aw
	a4 = ax
X:
	cC = m.G1
	if cC == 0 {
		goto Y
	}
	ay = a0
Z:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
ab:
	cG = m.G1
	if cG == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	c = ba
	az = bb
	u = be
	v = bc
	w = bd
	goto h
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = o
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(L))) = i
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = n
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 20
	m.StepsLeft = b
	return 0
i:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	f = bl
	goto j
k:
	p = az
	goto l
m:
	if p != 0 {
		r = c
		H = p
		I = u
		J = v
		K = w
		goto b
	}
	if c&3 != 0 {
		r = c
		H = p
		I = u
		J = v
		K = w
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo&31 != 12 {
		r = c
		H = p
		I = u
		J = v
		K = w
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aB = aA & -2
	X = aB
	N = aB
	e = aA
	goto n
o:
	x = X
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = base.B2i32(x == 17890920)
	if x == 17890920 {
		aE = x
		ab = aC
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if Y != 0 {
		x = Y
		goto ad
	}
	Z = Y
	aa = aC
	goto p
q:
	m.StepsLeft = b - 1
	Fn2371(m, N, 17890920)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		i = c
		j = Z
		k = aa
		l = N
		n = e
		o = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	O = c + 20
	if e&1 == 0 {
		goto ae
	}
	P = O
af:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(P+144))))
	if bv == 0 {
		aZ = c
		aq = P
		ar = ab
		as = O
		at = e
		goto N
	}
	h = P
	y = 0
	g = O
	goto v
ae:
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bu
	goto af
w:
	U = 73
	ao = y
	ap = e
	goto e
x:
	Q = 0
	by = m.G1
	if by == 2 {
		goto ag
	}
	d = c
	z = Q
	aF = Q
ah:
	bG = m.G1
	if bG == 2 {
		goto ai
	}
	R = Q
aj:
	bN = m.G1
	if bN != 0 {
		goto ak
	}
	q = base.B2i32(d == 0)
al:
	bO = m.G1
	if bO == 0 {
		goto am
	}
	A = z
	B = q
	aI = Q
an:
	bQ = m.G1
	if bQ == 0 {
		goto ao
	}
ap:
	bR = m.G1
	aK = 0
	if base.B2i32(bR == aK)|base.B2i32(R == aK) != 0 {
		goto aq
	}
ar:
	bT = m.G1
	if bT == 0 {
		goto as
	}
at:
	bU = m.G1
	if bU == 0 {
		goto au
	}
	C = A
	D = B
c:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(R == 1) != 0 {
		goto av
	}
aw:
	b0 = m.G1
	if b0 == 0 {
		goto ax
	}
	aO = d
	aP = C
	aQ = D
ay:
	b1 = m.G1
	if b1 == 0 {
		goto az
	}
	ae = aO
aA:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(R == 2) != 0 {
		goto aB
	}
aC:
	b5 = m.G1
	if b5 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = 1
	cf = m.G1
	if cf == aS {
		i = c
		j = h
		k = y
		l = g
		n = e
		o = aS
		goto a
	}
	E = aR
	goto y
ag:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(ac)))
	bE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	d = bD
	z = bF
	aF = bE
	goto ah
d:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ai
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ag
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	aR = 0
	goto f
ai:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	R = bM
	goto aj
ak:
	q = aF
	goto al
am:
	if q != 0 {
		C = z
		D = q
		goto c
	}
	if d&3 != 0 {
		C = z
		D = q
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if bP&31 != 12 {
		C = z
		D = q
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = aG & -2
	A = aG
	B = aH
	aI = aH
	goto an
ao:
	ad = aI
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 17890920 {
		goto at
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if aJ != 0 {
		ad = aJ
		goto aE
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2371(m, B, 17890920)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		af = d
		ag = A
		ah = B
		ai = 0
		goto d
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	aL = d + 20
	if A&1 == 0 {
		goto aF
	}
	S = aL
aG:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(S+144))))
	if bW == 0 {
		aO = S
		aP = A
		aQ = B
		goto ay
	}
	bX = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if bX != 0 {
		goto aH
	}
	aM = 6
aI:
	aR = aM
	goto f
aF:
	bV = *(*int32)(unsafe.Add(a, uint32(aL)))
	S = bV
	goto aG
aH:
	aM = 0
	goto aI
av:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16795558)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bZ = m.G1
	if bZ == aN {
		af = d
		ag = C
		ah = D
		ai = aN
		goto d
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = b2
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2345(m, ae, 16795563, 0)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		af = ae
		ag = aP
		ah = aQ
		ai = 2
		goto d
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if E != 0 {
		goto aJ
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if ch&31 != 12 {
		W = c
		au = h
		av = E
		aw = g
		ax = e
		goto T
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aU = aT & -2
	ak = aU
	F = aU
	G = aT
	goto A
aJ:
	U = 64
	ao = E
	ap = e
	goto e
B:
	T = ak
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 17890920 {
		aV = T
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(T+52)))
	if al != 0 {
		T = al
		goto aK
	}
	am = al
	goto C
D:
	m.StepsLeft = b - 1
	Fn2371(m, F, 17890920)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		i = am
		j = h
		k = F
		l = g
		n = G
		o = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	an = 1
	if G&an != 0 {
		goto aL
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = cn
aM:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aW+144))))
	if co == 0 {
		a0 = an
		a1 = h
		a2 = F
		a3 = g
		a4 = G
		goto X
	}
	aX = an
	goto I
aL:
	aW = g
	goto aM
J:
	cq = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if cq&U != 0 {
		goto aN
	}
	aY = 0
aO:
	m.StepsLeft = b
	return aY
aN:
	aY = 6
	goto aO
K:
	m.StepsLeft = b - 1
	Fn2372(m, r, 16795558)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		i = r
		j = H
		k = I
		l = J
		n = K
		o = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	V = cv
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2345(m, V, 16795563, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		i = V
		j = aq
		k = ar
		l = as
		n = at
		o = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn2372(m, W, 16795558)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		i = W
		j = au
		k = av
		l = aw
		n = ax
		o = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = cD
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2345(m, ay, 16795563, 0)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		i = ay
		j = a1
		k = a2
		l = a3
		n = a4
		o = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3013(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ar, as, at, au, av, I, aw, ax, J, K, ay, az, aA, aB, aC int32
	var aD, aE, h, aF, L, N, p, O, q, P, Q, d, R, aG, r, aH int32
	var e, i, S, T, aI, j, s, aJ, t, U, V, f, W, X, aK, k int32
	var u, aL, v, Y, Z, w, aa, x, aM, ab, ac, aN, aO, y, aP, ad int32
	var aQ, aR, l, aS, ae, af, aT, aU, ag, n, g, z, A, ah, ai, aV int32
	var aj, o, B, aW, aX, ak, C, D, E, al, am, an, ao, ap, aY, aZ int32
	var a0, F, G, H, a1, a2, a3, a4, a5, a6, aq, a7, a8, a9 int32
	c = 0
	ar = m.G1
	if ar == 2 {
		goto c
	}
	J = c
	K = c
d:
	ay = m.G1
	if ay == 2 {
		goto e
	}
	h = c
f:
	aF = m.G1
	if aF == 0 {
		goto g
	}
	q = J
	P = c
	Q = c
	d = K
	R = c
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	r = q
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	x = r
l:
	aM = m.G1
	ab = 0
	if base.B2i32(aM == ab)|base.B2i32(h == ab) != 0 {
		goto m
	}
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	y = x
p:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
	l = y
b:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	ao = l
	ap = d
u:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
w:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
	m.StepsLeft = b
	return
c:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 8
	av = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	ax = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = aw
	K = ax
	goto d
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = H
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = F
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = G
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 8
	m.StepsLeft = b
	return
e:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	h = aE
	goto f
g:
	L = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = L
	N = *(*int32)(unsafe.Add(a, _consts[62]))
	p = N + 8
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	q = L
	P = base.B2i32(O == p)
	Q = O
	d = N
	R = p
	goto h
i:
	if P != 0 {
		l = q
		goto b
	}
	r = 0
	goto j
k:
	e = r
	i = Q
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(i+60)))
	if S == 0 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, _consts[63]))
	aI = *(*int32)(unsafe.Add(a, _consts[64]))
	if aI == e {
		goto A
	}
	t = e
	U = T
B:
	V = t + 1
	*(*int32)(unsafe.Add(a, _consts[61])) = V
	*(*int32)(unsafe.Add(a, uint32(U+t<<2))) = S
	f = V
C:
	W = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	if W == 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, _consts[63]))
	aK = *(*int32)(unsafe.Add(a, _consts[64]))
	if f == aK {
		goto E
	}
	v = f
	Y = X
F:
	Z = v + 1
	*(*int32)(unsafe.Add(a, _consts[61])) = Z
	*(*int32)(unsafe.Add(a, uint32(Y+v<<2))) = W
	w = Z
G:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if R != aa {
		e = w
		i = aa
		goto y
	}
	l = w
	goto b
H:
	x = j
	goto l
z:
	f = e
	goto C
A:
	if e != 0 {
		goto I
	}
	j = 16
J:
	m.StepsLeft = b - 1
	s = Fn8212(m, T, j<<2)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = j
	*(*int32)(unsafe.Add(a, _consts[63])) = s
	aJ = *(*int32)(unsafe.Add(a, _consts[61]))
	t = aJ
	U = s
	goto B
I:
	j = e << 1
	goto J
D:
	w = f
	goto G
E:
	if f != 0 {
		goto K
	}
	k = 16
L:
	m.StepsLeft = b - 1
	u = Fn8212(m, X, k<<2)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		y = k
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = k
	*(*int32)(unsafe.Add(a, _consts[63])) = u
	aL = *(*int32)(unsafe.Add(a, _consts[61]))
	v = aL
	Y = u
	goto F
K:
	k = f << 1
	goto L
m:
	ac = 0
	m.StepsLeft = b - 1
	Fn2365(m, 16880564, ac)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		F = x
		G = d
		H = ac
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	Fn2365(m, 16880564, 0)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aQ = m.G1
	if aQ == ad {
		F = y
		G = d
		H = ad
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ae = d + 584
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af != 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
O:
	ao = n
	ap = aj
	goto u
M:
	aT = *(*int32)(unsafe.Add(a, _consts[63]))
	aU = *(*int32)(unsafe.Add(a, _consts[64]))
	ag = 0
	n = l
	g = aU
	z = ag
	A = aT
	ah = ag
	ai = af
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d+580)))
	aj = *(*int32)(unsafe.Add(a, uint32(z+aV)))
	if n != g {
		goto Q
	}
	if g != 0 {
		goto R
	}
	o = 16
S:
	m.StepsLeft = b - 1
	B = Fn8212(m, A, o<<2)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = o
	*(*int32)(unsafe.Add(a, _consts[63])) = B
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	aX = *(*int32)(unsafe.Add(a, _consts[61]))
	ak = o
	C = B
	D = aW
	E = aX
T:
	al = 1
	am = E + al
	*(*int32)(unsafe.Add(a, _consts[61])) = am
	*(*int32)(unsafe.Add(a, uint32(C+E<<2))) = aj
	an = ah + al
	if uint32(an) < uint32(D) {
		n = am
		g = ak
		z = z + 12
		A = C
		ah = an
		ai = D
		goto P
	}
	goto N
Q:
	ak = g
	C = A
	D = ai
	E = n
	goto T
R:
	o = g << 1
	goto S
v:
	m.StepsLeft = b - 1
	Fn2365(m, 16880564, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		F = ao
		G = ap
		H = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3158(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bs, bt, bu, bv, bw, u, bx, by, bz, bA, bB, bC, c, e, ay int32
	var az, aA, f, bD, bE, bF, bG, bH, bI, bJ, h, bK, bL, Y, aB, Z int32
	var aa, r, bM, bN, aC, ab, aD, aE, bO, bP, ac, ad, v, d, bQ, bR int32
	var aF, bS, bT, K, bU, aG, aH, aI, bV, ae, bW, aJ, L, bX, bY, bZ int32
	var b0, b1, b2, aK, b3, b4, D, E, b5, b6, b7, b8, b9, ca, cb, af int32
	var cc, aL, cd, aM, aN, ce, cf, ag, cg, N, ch, ci, ah, cj, ck, aO int32
	var cl, aP, cm, aQ, aR, aS, cn, co, cp, cq, cr, cs, aT, ct, cu, cv int32
	var ai, aU, cw, aj, cx, i, aV, cy, cz, O, cA, cB, ak, al, cC, cD int32
	var cE, P, cF, aW, Q, cG, cH, cI, cJ, cK, cL, aX, cM, cN, F, G int32
	var cO, cP, cQ, cR, cS, cT, cU, am, cV, aY, cW, aZ, a0, cX, cY, an int32
	var cZ, R, c0, c1, ao, c2, c3, a1, c4, a2, c5, a3, a4, a5, c6, c7 int32
	var c8, c9, da, db, a6, dc, dd, de, ap, df, aq, dg, g, S, dh, H int32
	var di, T, dj, dk, dl, dm, dn, U, do, dp, dq, dr, V, ar, as, a7 int32
	var ds, dt, du, dv, dw, dx, dy, a8, dz, dA, dB, at, au, dC, a9, dD int32
	var dE, ba, dF, dG, dH, dI, dJ, dK, dL, W, dM, dN, dO, bb, dP, j int32
	var dQ, dR, dS, dT, bc, X, w, dU, dV, dW, x, dX, dY, bd, be, dZ int32
	var d0, d1, d2, d3, d4, bf, d5, d6, I, J, d7, d8, d9, ea, eb, ec int32
	var ed, av, ee, bg, ef, bh, bi, eg, eh, bj, ei, aw, ej, ek, ax, el int32
	var em, bk, en, eo, bl, bm, bn, ep, eq, er, es, et, eu, bo, ev, ew int32
	var ex, ey, ez, eA, bp, s, y, z, t, A, eB, eC, eD, eE, eF, bq int32
	var br, eG, k, l, n, o, p, q, eH, eI, eJ, eK, eL, eM, B, eN int32
	var eO, eP int32
	_, _ = em, eC
	C = 0
	bs = m.G1
	if bs == 2 {
		goto l
	}
	c = l0
	e = l1
	ay = C
	az = C
	aA = C
	f = C
m:
	bD = m.G1
	if bD == 2 {
		goto n
	}
	h = C
o:
	bK = m.G1
	if bK == 0 {
		goto p
	}
	Z = ay
	aa = az
	r = aA
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	v = Z
	d = aa
s:
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
u:
	bR = m.G1
	aF = 0
	if base.B2i32(bR == aF)|base.B2i32(h == aF) != 0 {
		goto v
	}
	K = v
w:
	bU = m.G1
	if bU == 0 {
		goto x
	}
	aH = K
y:
	aI = aH
z:
	bV = m.G1
	if bV != 0 {
		goto A
	}
	ae = base.B2i32(d == 0)
B:
	bW = m.G1
	if ae|bW == 0 {
		goto C
	}
	L = ae
D:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	aj = e
F:
	cx = m.G1
	if cx == 0 {
		s = c
		y = aj
		z = L
		t = d
		A = f
		goto b
	}
	i = aj
	aV = L
G:
	cy = m.G1
	if cy == 0 {
		goto H
	}
	O = aV
I:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	al = O
K:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	P = al
M:
	cF = m.G1
	if cF == 0 {
		goto N
	}
	Q = P
O:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 3) != 0 {
		goto P
	}
	aq = i
Q:
	dg = m.G1
	if dg == 0 {
		s = c
		y = aq
		z = Q
		t = d
		A = f
		goto b
	}
	g = aq
	S = Q
c:
	dh = m.G1
	if dh != 0 {
		goto R
	}
	H = c + 16
S:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
	j = d
U:
	dQ = m.G1
	if dQ == 0 {
		goto V
	}
	X = H
	w = f
W:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
	x = X
Y:
	dX = m.G1
	dY = m.G1
	if dY != 0 {
		goto Z
	}
	bd = base.B2i32(x != 2)
aa:
	if bd != 0 {
		goto ab
	}
	be = 1
ac:
	if be != 0 {
		goto ad
	}
ae:
	eA = m.G1
	if eA == 0 {
		goto af
	}
	bp = c
ag:
	s = bp
	y = g
	z = x
	t = j
	A = w
b:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(h == 7) != 0 {
		goto ah
	}
ai:
	eE = m.G1
	if eE == 0 {
		goto aj
	}
	bq = t
ak:
	br = bq
al:
	eG = m.G1
	if eG == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 24
	bw = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	by = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bx
	e = bC
	ay = by
	az = bz
	aA = bA
	f = bB
	goto m
a:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = q
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 24
	m.StepsLeft = b
	return 0
n:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	h = bJ
	goto o
p:
	bL = m.G0
	Y = bL - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = c
	aB = 2
	Z = base.B2i32(c == aB)
	aa = aB
	r = Y
	goto q
r:
	if Z != 0 {
		br = aa
		goto al
	}
	if e == 0 {
		goto an
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e+68)))
	aC = bN & 16777215
ao:
	ab = *(*int32)(unsafe.Add(a, _consts[65]))
	if ab != 0 {
		ad = ab
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, _consts[66]))
	if aD < 0 {
		ad = ab
		goto g
	}
	aE = aD & 16777215
	bO = *(*int32)(unsafe.Add(a, _consts[28]))
	if aE < bO {
		goto ap
	}
	ac = 0
aq:
	*(*int32)(unsafe.Add(a, _consts[65])) = ac
	ad = ac
g:
	v = aC
	d = ad
	goto s
an:
	aC = 0
	goto ao
ap:
	bP = *(*int32)(unsafe.Add(a, uint32(aE<<4)+uint32(_consts[29])))
	ac = bP
	goto aq
t:
	switch v {
	case 0:
		s = c
		y = e
		z = v
		t = d
		A = f
		goto b
	default:
		aI = v
		goto z
	case 2:
	}
	goto u
v:
	m.StepsLeft = b - 1
	bS = Fn5896(m, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		k = c
		l = e
		n = v
		o = d
		p = f
		q = 0
		goto a
	}
	K = bS
	goto w
x:
	aG = base.B2i32(K == 0)
	if K == 0 {
		s = c
		y = e
		z = aG
		t = d
		A = f
		goto b
	}
	aH = aG
	goto y
A:
	ae = aI
	goto B
C:
	aJ = base.B2i32(e != d)
	if e != d {
		i = e
		aV = aJ
		goto G
	}
	L = aJ
	goto D
E:
	bY = m.G1
	if bY == 2 {
		goto ar
	}
	D = c
	E = e
as:
	b5 = m.G1
	if b5 == 2 {
		goto at
	}
	af = 0
au:
	cc = m.G1
	if E != 0 {
		goto av
	}
	aL = 1
aw:
	if aL != 0 {
		goto ax
	}
	N = D
ay:
	ch = m.G1
	if ch == 0 {
		goto az
	}
	ah = E
aA:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(af == 1) != 0 {
		goto aB
	}
	aP = N
aC:
	cm = m.G1
	if cm == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = 1
	cw = m.G1
	if cw == aU {
		k = c
		l = e
		n = L
		o = d
		p = f
		q = aU
		goto a
	}
	aj = ai
	goto F
ar:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 8
	b2 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	D = b3
	E = b4
	goto as
h:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aS
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aR
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	ai = 0
	goto d
at:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	af = cb
	goto au
av:
	aL = cc
	goto aw
ax:
	cd = m.G1
	aM = 0
	if base.B2i32(cd == aM)|base.B2i32(af == aM) != 0 {
		goto aE
	}
	ag = D
aF:
	cg = m.G1
	if cg == 0 {
		goto aG
	}
	N = ag
	goto ay
aE:
	aN = 0
	m.StepsLeft = b - 1
	ce = Fn1948(m, D, aN)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aQ = D
		aR = E
		aS = aN
		goto h
	}
	ag = ce
	goto aF
aG:
	ai = ag
	goto d
az:
	ci = *(*int32)(unsafe.Add(a, uint32(E+68)))
	ah = ci & 16777215
	goto aA
aB:
	m.StepsLeft = b - 1
	ck = Fn1948(m, N, ah)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cl = m.G1
	if cl == aO {
		aQ = N
		aR = ah
		aS = aO
		goto h
	}
	aP = ck
	goto aC
aD:
	ai = aP
	goto d
H:
	cz = *(*int32)(unsafe.Add(a, uint32(i+12)))
	O = base.B2i32(cz != 1)
	goto I
J:
	if O != 0 {
		g = i
		S = O
		goto c
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(i+71))))
	ak = cB & 1
	if ak != 0 {
		g = i
		S = ak
		goto c
	}
	al = ak
	goto K
L:
	m.StepsLeft = b - 1
	cD = Fn5896(m, c)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		k = c
		l = i
		n = al
		o = d
		p = f
		q = 2
		goto a
	}
	P = cD
	goto M
N:
	aW = base.B2i32(P == 0)
	if P == 0 {
		g = i
		S = aW
		goto c
	}
	Q = aW
	goto O
P:
	cH = m.G1
	if cH == 2 {
		goto aH
	}
	F = c
	G = d
aI:
	cO = m.G1
	if cO == 2 {
		goto aJ
	}
	am = 0
aK:
	cV = m.G1
	if G != 0 {
		goto aL
	}
	aY = 1
aM:
	if aY != 0 {
		goto aN
	}
	R = F
aO:
	c0 = m.G1
	if c0 == 0 {
		goto aP
	}
	ao = G
aQ:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(am == 1) != 0 {
		goto aR
	}
	a2 = R
aS:
	c5 = m.G1
	if c5 == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	df = m.G1
	if df == 1 {
		k = c
		l = i
		n = Q
		o = d
		p = f
		q = 3
		goto a
	}
	aq = ap
	goto Q
aH:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 8
	cL = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aX)))
	cN = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	F = cM
	G = cN
	goto aI
i:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = a5
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a4
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 8
	ap = 0
	goto e
aJ:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	am = cU
	goto aK
aL:
	aY = cV
	goto aM
aN:
	cW = m.G1
	aZ = 0
	if base.B2i32(cW == aZ)|base.B2i32(am == aZ) != 0 {
		goto aU
	}
	an = F
aV:
	cZ = m.G1
	if cZ == 0 {
		goto aW
	}
	R = an
	goto aO
aU:
	a0 = 0
	m.StepsLeft = b - 1
	cX = Fn1948(m, F, a0)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		a3 = F
		a4 = G
		a5 = a0
		goto i
	}
	an = cX
	goto aV
aW:
	ap = an
	goto e
aP:
	c1 = *(*int32)(unsafe.Add(a, uint32(G+68)))
	ao = c1 & 16777215
	goto aQ
aR:
	m.StepsLeft = b - 1
	c3 = Fn1948(m, R, ao)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	c4 = m.G1
	if c4 == a1 {
		a3 = R
		a4 = ao
		a5 = a1
		goto i
	}
	a2 = c3
	goto aS
aT:
	ap = a2
	goto e
R:
	H = S
	goto S
T:
	T = 0
	dj = m.G1
	if dj == 2 {
		goto aX
	}
	V = T
	ar = T
	as = d
	a7 = T
aY:
	ds = m.G1
	if ds == 2 {
		goto aZ
	}
	a8 = T
a0:
	dz = m.G1
	if dz == 0 {
		goto a1
	}
	at = as
	au = a7
a2:
	dC = m.G1
	a9 = 0
	if base.B2i32(dC == a9)|base.B2i32(a8 == a9) != 0 {
		goto a3
	}
	ba = V
a4:
	dF = m.G1
	if dF == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dP = m.G1
	if dP == 1 {
		k = c
		l = g
		n = H
		o = d
		p = f
		q = 4
		goto a
	}
	j = bb
	goto U
aX:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 16
	dn = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(U)))
	dp = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = do
	ar = dp
	as = dq
	a7 = dr
	goto aY
a6:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = au
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	bb = 0
	goto j
aZ:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	a8 = dy
	goto a0
a1:
	dA = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	dB = Fn1915(m, as)
	a = m.M
	b = m.StepsLeft
	at = dB
	au = dA
	goto a2
a3:
	m.StepsLeft = b - 1
	dD = Fn5906(m, au, V, ar, at)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto a6
	}
	ba = dD
	goto a4
a5:
	bb = ba
	goto j
V:
	dR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dS&32 != 0 {
		goto a7
	}
	bc = H
a8:
	X = bc
	w = dR
	goto W
a7:
	dT = *(*int32)(unsafe.Add(a, uint32(H)))
	bc = dT
	goto a8
X:
	m.StepsLeft = b - 1
	dV = Fn5916(m, j, 0, X, w, g)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		k = c
		l = g
		n = X
		o = j
		p = w
		q = 5
		goto a
	}
	x = dV
	goto Y
Z:
	bd = x
	goto aa
ab:
	be = dX
	goto ac
ad:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(h == 6) != 0 {
		goto a9
	}
ba:
	ez = m.G1
	if ez == 0 {
		s = c
		y = g
		z = x
		t = j
		A = w
		goto b
	}
	goto ae
a9:
	d0 = m.G1
	if d0 == 2 {
		goto bb
	}
	I = c
	J = g
bc:
	d7 = m.G1
	if d7 == 2 {
		goto bd
	}
	av = 0
be:
	ee = m.G1
	if J != 0 {
		goto bf
	}
	bg = 1
bg:
	if bg != 0 {
		goto bh
	}
	aw = I
bi:
	ej = m.G1
	if ej == 0 {
		goto bj
	}
	ax = J
bk:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(av == 1) != 0 {
		goto bl
	}
bm:
	eo = m.G1
	if eo == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ey = m.G1
	if ey == 1 {
		k = c
		l = g
		n = x
		o = j
		p = w
		q = 6
		goto a
	}
	goto ba
bb:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	I = d5
	J = d6
	goto bc
k:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bn
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bl
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bm
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 8
	goto f
bd:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	av = ed
	goto be
bf:
	bg = ee
	goto bg
bh:
	ef = m.G1
	bh = 0
	if base.B2i32(ef == bh)|base.B2i32(av == bh) != 0 {
		goto bn
	}
	bj = I
bo:
	ei = m.G1
	if ei == 0 {
		goto f
	}
	aw = bj
	goto bi
bn:
	bi = 0
	m.StepsLeft = b - 1
	eg = Fn1948(m, I, bi)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		bl = I
		bm = J
		bn = bi
		goto k
	}
	bj = eg
	goto bo
bj:
	ek = *(*int32)(unsafe.Add(a, uint32(J+68)))
	ax = ek & 16777215
	goto bk
bl:
	m.StepsLeft = b - 1
	em = Fn1948(m, aw, ax)
	a = m.M
	b = m.StepsLeft
	bk = 1
	en = m.G1
	if en == bk {
		bl = aw
		bm = ax
		bn = bk
		goto k
	}
	goto bm
af:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = r + 12
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	bp = j
	goto ag
ah:
	m.StepsLeft = b - 1
	eC = Fn4430(m, s)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		k = s
		l = y
		n = z
		o = t
		p = A
		q = 7
		goto a
	}
	goto ai
aj:
	eF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bq = eF
	goto ak
am:
	m.G0 = r + 16
	m.StepsLeft = b
	return br
}
func Fn3225(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bt, bu, bv, bw, bx, d, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, P, aE, ah, aF, G, H, Q, I, J, K, bI, bJ, bK, bL, bM int32
	var bN, bO, l, bP, bQ, ai, aG, bR, aj, aH, bS, bT, R, g, bU, bV int32
	var ak, aI, bW, aJ, bX, bY, S, aK, aL, aM, bZ, aN, aO, al, T, b0 int32
	var aP, U, b1, b2, b3, b4, b5, o, b6, b7, b8, b9, ca, cb, V, am int32
	var an, ao, ap, aQ, cc, cd, ce, cf, cg, ch, ci, aR, cj, ck, aq, cl int32
	var aS, cm, cn, aT, co, cp, cq, cr, cs, ct, cu, p, cv, cw, cx, aU int32
	var cy, ar, cz, W, aV, as, cA, cB, X, Y, cC, Z, cD, cE, cF, cG int32
	var cH, q, cI, cJ, cK, cL, cM, cN, r, aa, ab, aW, aX, aY, cO, cP int32
	var cQ, cR, cS, cT, cU, at, cV, cW, ac, aZ, a0, cX, cY, cZ, ad, L int32
	var au, c0, a1, a2, c1, c2, j, c3, c4, a3, s, av, ae, aw, c5, a4 int32
	var a5, a6, a7, c6, a8, a9, ba, bb, bc, c7, bd, c8, c9, be, bf, bg int32
	var bh, bi, da, db, dc, dd, de, df, t, dg, dh, di, bj, bk, dj, h int32
	var dk, bl, ax, dl, dm, dn, k, do, bm, u, N, i, bn, v, bo, ay int32
	var dp, af, dq, dr, ds, bp, bq, dt, e, az, du, dv, dw, n, dx, O int32
	var dy, dz, dA, dB, ag, dC, br, aA, dD, dE, dF, bs, aB, aC, dG, aD int32
	var dH, w, x, y, z, A, B, C, D, E, F, dI, dJ, dK, dL, dM int32
	var dN, f, dO, dP, dQ int32
	c = 0
	bt = m.G1
	if bt == 2 {
		goto i
	}
	P = l0
	aE = c
	ah = c
	aF = c
	G = c
	H = c
	Q = c
	I = c
	J = c
	K = c
j:
	bI = m.G1
	if bI == 2 {
		goto k
	}
	l = c
l:
	bP = m.G1
	if bP == 0 {
		goto m
	}
	R = aE
	g = aF
n:
	bU = m.G1
	if bU == 0 {
		goto o
	}
	al = R
	T = ah
p:
	b0 = m.G1
	aP = 0
	if base.B2i32(b0 == aP)|base.B2i32(l == aP) != 0 {
		goto q
	}
	ar = Q
r:
	cz = m.G1
	if cz == 0 {
		aD = ar
		goto c
	}
	W = al
	aV = T
	as = ar
s:
	cA = m.G1
	if cA == 0 {
		goto t
	}
	X = P
	Y = aV
u:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
	h = as
w:
	dk = m.G1
	if dk == 0 {
		goto x
	}
	ax = X
y:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
	k = I
A:
	do = m.G1
	if do == 0 {
		goto B
	}
	bm = ax
	u = J
	N = K
C:
	i = bm
	bn = W
	v = Y
	bo = G
	ay = H
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = m.G1
	if dp == 0 {
		goto E
	}
	e = bn
	az = bo
F:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
	n = az
H:
	dx = m.G1
	if dx != 0 {
		goto I
	}
	O = base.B2i32(n == 2)
J:
	dy = m.G1
	if dy == 0 {
		goto K
	}
L:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(l == 4) != 0 {
		goto M
	}
	ag = O
N:
	dC = m.G1
	if dC == 0 {
		goto O
	}
	aA = ag
P:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(l == 5) != 0 {
		goto Q
	}
	bs = e
R:
	aB = bs
	aC = aA
d:
	dG = m.G1
	if dG == 0 {
		goto S
	}
	aD = h
c:
	dH = m.G1
	if dH == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 40
	bx = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = by
	aE = bH
	ah = bz
	aF = bA
	G = bB
	H = bC
	Q = bG
	I = bD
	J = bE
	K = bF
	goto j
a:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = F
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = E
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 40
	m.StepsLeft = b
	return 0
k:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	l = bO
	goto l
m:
	bQ = m.G0
	ai = 16
	aG = bQ - ai
	m.G0 = aG
	bR = m.G0
	aj = bR - ai
	m.G0 = aj
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aH
	bS = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	m.StepsLeft = b - 1
	bT = Fn6941(m, bS)
	a = m.M
	b = m.StepsLeft
	m.G0 = aj + ai
	R = base.B2i32(bT != 0)
	g = aG
	goto n
o:
	if R != 0 {
		W = R
		aV = ah
		as = Q
		goto s
	}
	bV = m.G0
	ak = bV - 16
	m.G0 = ak
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aI
	bW = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	m.StepsLeft = b - 1
	aJ = Fn6958(m, bW)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto U
	}
	S = 0
V:
	m.G0 = ak + 16
	aK = 0
	aL = base.B2i32(S&1 == aK)
	if aL == aK {
		goto W
	}
	m.StepsLeft = b - 1
	bZ = Fn6298(m, S)
	a = m.M
	b = m.StepsLeft
	aN = aL
	aO = bZ
X:
	al = aN
	T = aO
	goto p
U:
	bX = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+32)))
	S = bY
	goto V
W:
	aM = S << 8
	aN = aM
	aO = aM | 14
	goto X
q:
	U = 0
	b1 = m.G1
	if b1 == 2 {
		goto Y
	}
	V = P
	am = T
	an = U
	ao = U
	ap = 2082
	aQ = U
Z:
	cc = m.G1
	if cc == 2 {
		goto aa
	}
	aR = U
ab:
	cj = m.G1
	if cj == 0 {
		goto ac
	}
	aq = aQ
ad:
	cl = m.G1
	aS = 0
	if base.B2i32(cl == aS)|base.B2i32(aR == aS) != 0 {
		goto ae
	}
	aT = V
af:
	co = m.G1
	if co == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cy = m.G1
	if cy == 1 {
		w = P
		x = al
		y = T
		z = G
		A = H
		B = Q
		C = I
		D = J
		E = K
		F = 0
		goto a
	}
	ar = aU
	goto r
Y:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 24
	b5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(o)+20))
	V = b6
	am = b7
	an = b8
	ao = b9
	ap = ca
	aQ = cb
	goto Z
ah:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aq
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 24
	aU = 0
	goto e
aa:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aR = ci
	goto ab
ac:
	m.StepsLeft = b - 1
	ck = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	aq = ck
	goto ad
ae:
	m.StepsLeft = b - 1
	cm = Fn2194(m, V, am, an, ao, ap, aq)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto ah
	}
	aT = cm
	goto af
ag:
	aU = aT
	goto e
t:
	cB = *(*int32)(unsafe.Add(a, _consts[67]))
	X = cB
	Y = 0
	goto u
v:
	Z = 0
	cD = m.G1
	if cD == 2 {
		goto ai
	}
	r = X
	aa = 8
	ab = 40
	aW = Z
	aX = Z
	aY = Z
aj:
	cO = m.G1
	if cO == 2 {
		goto ak
	}
	at = Z
al:
	cV = m.G1
	if cV == 0 {
		goto am
	}
	ad = aW
	L = aX
	au = aY
an:
	c0 = m.G1
	a1 = 0
	if base.B2i32(c0 == a1)|base.B2i32(at == a1) != 0 {
		goto ao
	}
	j = ab
ap:
	c3 = m.G1
	c4 = m.G1
	if c4 != 0 {
		goto aq
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if j&3 != 0 {
		av = r
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s&31 != 26 {
		av = s
		goto b
	}
	if s&127002 == 53274 {
		av = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = s & -131078
	a5 = s
	a6 = a3
	a7 = L
ar:
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	a8 = a5
	a9 = a6
	ba = a7
	bb = base.B2i32(c6&64 == 0)
as:
	if bb != 0 {
		goto at
	}
	bc = 1
au:
	if bc != 0 {
		goto av
	}
aw:
	c9 = m.G1
	if c9 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bk = 1
	dj = m.G1
	if dj == bk {
		w = X
		x = W
		y = Y
		z = G
		A = H
		B = as
		C = I
		D = J
		E = K
		F = bk
		goto a
	}
	h = bj
	goto w
ai:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 24
	cH = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = cI
	aa = cN
	ab = cJ
	aW = cK
	aX = cL
	aY = cM
	goto aj
g:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bi
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = au
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 24
	bj = 0
	goto f
ak:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	at = cU
	goto al
am:
	cW = m.G0
	ac = cW - 16
	m.G0 = ac
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aZ
	a0 = 12
	cX = *(*int32)(unsafe.Add(a, uint32(aZ+28)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+a0)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+328)))
	ad = ac
	L = cZ
	au = ac + a0
	goto an
ao:
	a2 = 1
	m.StepsLeft = b - 1
	c1 = Fn2812(m, L, r, aa, a2, ab, au)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == a2 {
		be = r
		bf = aa
		bg = ab
		bh = L
		bi = 0
		goto g
	}
	j = c1
	goto ap
aq:
	a8 = r
	a9 = aa
	ba = L
	bb = r
	goto as
b:
	ae = int32(uint32(a3-12) >> 2)
	aw = 127
	c5 = base.B2i32(uint32(ae) < uint32(aw))
	if uint32(ae) < uint32(aw) {
		goto ay
	}
	a4 = aw
az:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = a4<<19 | 1610612736
	a5 = av
	a6 = ae
	a7 = c5
	goto ar
ay:
	a4 = ae
	goto az
at:
	bc = c3
	goto au
av:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(at == 1) != 0 {
		goto aA
	}
aB:
	goto aw
aA:
	m.StepsLeft = b - 1
	Fn2813(m, j)
	a = m.M
	b = m.StepsLeft
	bd = 1
	c8 = m.G1
	if c8 == bd {
		be = a8
		bf = a9
		bg = j
		bh = ba
		bi = bd
		goto g
	}
	goto aB
ax:
	m.G0 = ad + 16
	bj = j
	goto f
x:
	bl = h + 12
	*(*int64)(unsafe.Add(a, uint32(bl))) = 2
	ax = bl
	goto y
z:
	m.StepsLeft = b - 1
	dm = Fn3157(m, 0)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		w = ax
		x = W
		y = Y
		z = G
		A = H
		B = h
		C = I
		D = J
		E = K
		F = 2
		goto a
	}
	k = dm
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	bm = 0
	u = k + 12
	N = k + 20
	goto C
E:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if af&8192 == 0 {
		goto aC
	}
	ds = base.B2i32(uint32(i) < uint32(int32(uint32(af)>>15)&127))
	if uint32(i) < uint32(int32(uint32(af)>>15)&127) {
		bp = u
		bq = ds
		goto h
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	aD = h
	goto c
h:
	dt = *(*int32)(unsafe.Add(a, uint32(bp+v)))
	e = dt
	az = bq
	goto F
aC:
	dq = *(*int32)(unsafe.Add(a, uint32(u)))
	if dq <= i {
		goto aD
	}
	dr = *(*int32)(unsafe.Add(a, uint32(N)))
	bp = dr
	bq = af
	goto h
G:
	m.StepsLeft = b - 1
	dv = Fn3210(m, i, e)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		w = i
		x = e
		y = v
		z = az
		A = ay
		B = h
		C = k
		D = u
		E = N
		F = 3
		goto a
	}
	n = dv
	goto H
I:
	O = ay
	goto J
K:
	if O != 0 {
		aB = e
		aC = O
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	goto L
M:
	m.StepsLeft = b - 1
	dA = Fn7131(m, 2, g)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		w = i
		x = e
		y = v
		z = n
		A = O
		B = h
		C = k
		D = u
		E = N
		F = 4
		goto a
	}
	ag = dA
	goto N
O:
	br = base.B2i32(ag&-3 == 0)
	if ag&-3 == 0 {
		aB = e
		aC = br
		goto d
	}
	aA = br
	goto P
Q:
	m.StepsLeft = b - 1
	dE = Fn3127(m, h, e, n)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		w = i
		x = e
		y = v
		z = n
		A = aA
		B = h
		C = k
		D = u
		E = N
		F = 5
		goto a
	}
	bs = dE
	goto R
S:
	i = i + 1
	bn = aB
	v = v + 4
	bo = n
	ay = aC
	goto D
T:
	m.G0 = g + 16
	m.StepsLeft = b
	return aD
}
func Fn3299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bI, bJ, bK, bL, bM, e, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var K, L, N, am, aI, aJ, an, aK, aL, bW, bX, bY, bZ, b0, b1, b2 int32
	var l, b3, b4, aM, b5, b6, aN, b7, h, O, i, d, n, ao, b8, aO int32
	var b9, ap, j, x, ca, cb, P, cc, aP, cd, ce, cf, cg, ch, aQ, ci int32
	var cj, Q, aq, ck, cl, cm, cn, co, cp, cq, cr, aR, cs, ct, aS, cu int32
	var cv, cw, cx, cy, cz, cA, aT, cB, cC, cD, aU, cE, ar, cF, aV, R int32
	var cG, cH, S, as, cI, aW, cJ, cK, y, aX, cL, aY, aZ, a0, a1, a2 int32
	var at, cM, a3, cN, T, U, cO, cP, cQ, cR, cS, cT, au, cU, cV, cW int32
	var av, aw, ax, cX, cY, cZ, c0, c1, c2, c3, c4, a4, c5, c6, c7, c8 int32
	var c9, da, db, dc, ay, dd, de, df, dg, a5, V, dh, a6, di, z, dj int32
	var a7, dk, dl, W, dm, A, dn, do, dp, dq, dr, B, ds, dt, du, dv int32
	var dw, C, a8, a9, ba, X, dx, dy, dz, dA, dB, dC, dD, D, dE, bb int32
	var bc, Y, E, r, dF, dG, Z, dH, bd, be, dI, dJ, f, dK, dL, aa int32
	var dM, dN, bf, dO, F, dP, dQ, bg, G, ab, ac, dR, ad, dS, dT, dU int32
	var az, dV, dW, dX, bh, dY, dZ, bi, bj, bk, bl, d0, ae, af, ag, ah int32
	var ai, aj, d1, d2, d3, d4, d5, d6, H, d7, d8, d9, ea, eb, ec, aA int32
	var k, bm, bn, ed, ee, bo, I, ak, ef, bp, aB, eg, bq, br, eh, ei int32
	var bs, aC, ej, bt, ek, el, em, en, eo, ep, eq, c, er, es, et, eu int32
	var ev, ew, ex, aD, ey, bu, al, ez, eA, bv, bw, aE, J, bx, eB, by int32
	var aF, bz, eC, bA, eD, eE, eF, bB, eG, eH, aG, eI, o, eJ, eK, bC int32
	var eL, bD, eM, bE, bF, eN, eO, eP, eQ, eR, bG, eS, eT, eU, eV, eW int32
	var aH, eX, bH, eY, p, eZ, s, t, u, v, w, e0, e1, e2, e3, e4 int32
	var e5, g, e6, e7, e8 int32
	_ = c5
	q = 0
	bI = m.G1
	if bI == 2 {
		goto o
	}
	K = l0
	L = l1
	N = l2
	am = l3
	aI = q
	aJ = q
	an = q
	aK = q
	aL = q
p:
	bW = m.G1
	if bW == 2 {
		goto q
	}
	l = q
r:
	b3 = m.G1
	if b3 == 0 {
		goto s
	}
	h = N
	O = am
	i = aI
	d = aJ
	n = aK
	ao = aL
t:
	b8 = m.G1
	if b8 == 0 {
		goto u
	}
	ap = K
	j = O
	x = an
v:
	ca = m.G1
	if ca == 0 {
		goto w
	}
	P = ap
x:
	cc = m.G1
	aP = 0
	if base.B2i32(cc == aP)|base.B2i32(l == aP) != 0 {
		goto y
	}
	ar = P
z:
	cF = m.G1
	if cF == 0 {
		goto A
	}
	S = ar
	as = x
B:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(l == 1) != 0 {
		goto C
	}
D:
	cK = m.G1
	if cK == 0 {
		goto E
	}
	y = S
	aX = as
F:
	cL = m.G1
	if cL == 0 {
		goto G
	}
	a0 = y
	a1 = aX
H:
	a2 = a0
	at = a1
I:
	cM = m.G1
	if cM == 0 {
		goto J
	}
	T = a2
	U = at
K:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(l == 2) != 0 {
		goto L
	}
M:
	a5 = T
	V = U
N:
	dh = m.G1
	if dh == 0 {
		goto O
	}
	z = a5
P:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(l == 3) != 0 {
		goto Q
	}
	W = h
R:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(l == 4) != 0 {
		goto S
	}
T:
	eb = m.G1
	if eb == 0 {
		goto U
	}
	aA = z
	k = W
	bm = j
	bn = V
V:
	ed = m.G1
	if ed == 0 {
		goto W
	}
	aC = bm
X:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(l == 5) != 0 {
		goto Y
	}
	bH = aC
Z:
	eY = m.G1
	if eY == 0 {
		goto aa
	}
ab:
	p = k
a:
	eZ = m.G1
	if eZ == 0 {
		goto ac
	}
ad:
	m.StepsLeft = b
	return
o:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 36
	bM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = bN
	L = bV
	N = bO
	am = bP
	aI = bQ
	aJ = bR
	an = bS
	aK = bT
	aL = bU
	goto p
b:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = w
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ao
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 36
	m.StepsLeft = b
	return
q:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	l = b2
	goto r
s:
	b4 = m.G0
	aM = b4 - 16
	m.G0 = aM
	b5 = *(*int32)(unsafe.Add(a, uint32(N+8)))
	b6 = *(*int32)(unsafe.Add(a, uint32(K)))
	aN = *(*int32)(unsafe.Add(a, uint32(N)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	h = b7
	O = base.B2i32(am == 0)
	i = b5
	d = b6
	n = aM
	ao = aN
	goto t
u:
	if O != 0 {
		aA = K
		k = h
		bm = O
		bn = an
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ap = aO
	j = b9
	x = base.B2i32(uint32(aO) < 4261412864)
	goto v
w:
	if x != 0 {
		y = ap
		aX = x
		goto F
	}
	cb = *(*int32)(unsafe.Add(a, _consts[69]))
	P = cb
	goto x
y:
	cd = m.G1
	if cd == 2 {
		goto ae
	}
	Q = i
	aq = P
af:
	ck = m.G1
	cl = m.G1
	if cl == 2 {
		goto ag
	}
	aR = 0
ah:
	if base.B2i32(ck == 0)|base.B2i32(aR == 0) != 0 {
		goto ai
	}
	aS = Q
aj:
	cu = m.G1
	if cu == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cE = m.G1
	if cE == 1 {
		s = P
		t = h
		u = j
		v = x
		w = 0
		goto b
	}
	ar = aU
	goto z
ae:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 8
	ch = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cj = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	Q = ci
	aq = cj
	goto af
al:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = Q
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aq
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
	aU = 0
	goto k
ag:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aR = cr
	goto ah
ai:
	m.StepsLeft = b - 1
	cs = Fn6838(m, Q, aq, 2)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto al
	}
	aS = cs
	goto aj
ak:
	aU = aS
	goto k
A:
	aV = 1
	R = ar>>(uint(aV)%32) + aV
	cG = base.B2i32(uint32(R) < 1073741824)
	if uint32(R) < 1073741824 {
		a2 = cG
		at = R
		goto I
	}
	cH = *(*int32)(unsafe.Add(a, _consts[20]))
	S = cH
	as = R
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, S, 16801105, 0)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cJ = m.G1
	if cJ == aW {
		s = S
		t = h
		u = j
		v = as
		w = aW
		goto b
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + 33554432
	aY = 127
	aZ = base.B2i32(uint32(y) < 4227858432)
	if uint32(y) < 4227858432 {
		a5 = aZ
		V = aY
		goto N
	}
	a0 = aZ
	a1 = aY
	goto H
J:
	a3 = 1
	cN = *(*int32)(unsafe.Add(a, _consts[69]))
	T = cN
	U = at<<(uint(a3)%32) | a3
	goto K
L:
	cP = m.G1
	if cP == 2 {
		goto am
	}
	av = i
	aw = T
	ax = U
an:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto ao
	}
	a4 = 0
ap:
	if base.B2i32(cX == 0)|base.B2i32(a4 == 0) != 0 {
		goto aq
	}
l:
	dg = m.G1
	if dg == 1 {
		s = T
		t = h
		u = j
		v = U
		w = 2
		goto b
	}
	goto M
am:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 12
	cT = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(au)))
	cV = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(au)+8))
	av = cU
	aw = cV
	ax = cW
	goto an
ar:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
	goto l
ao:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	a4 = c4
	goto ap
aq:
	m.StepsLeft = b - 1
	c5 = Fn6854(m, av, aw, ax)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto ar
	}
	goto l
O:
	a6 = ao + 17
	di = 1
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(di)
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	z = a6
	goto P
Q:
	a7 = 3
	m.StepsLeft = b - 1
	dk = Fn7131(m, a7, n)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		s = z
		t = h
		u = j
		v = V
		w = a7
		goto b
	}
	W = dk
	goto R
S:
	A = 0
	dn = m.G1
	if dn == 2 {
		goto as
	}
	C = i
	a8 = A
	a9 = A
	ba = A
	X = A
at:
	dx = m.G1
	if dx == 2 {
		goto au
	}
	D = A
av:
	dE = m.G1
	if dE == 0 {
		goto aw
	}
	Y = a8
	E = a9
	r = ba
ax:
	dF = m.G1
	if dF == 0 {
		goto ay
	}
	Z = C
az:
	dH = m.G1
	bd = 0
	if base.B2i32(dH == bd)|base.B2i32(D == bd) != 0 {
		goto aA
	}
aB:
	dJ = m.G1
	if dJ == 0 {
		goto aC
	}
	f = Z
aD:
	dK = m.G1
	if dK == 0 {
		goto aE
	}
	aa = Y
aF:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(D == 1) != 0 {
		goto aG
	}
	F = aa
aH:
	dP = m.G1
	if dP == 0 {
		goto aI
	}
	G = E
	ab = r
	ac = X
aJ:
	dR = m.G1
	if dR == 0 {
		goto aK
	}
	ad = F
aL:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(D == 2) != 0 {
		goto aM
	}
aN:
	dU = m.G1
	if dU == 0 {
		goto g
	}
	az = ad
aO:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(D == 3) != 0 {
		goto aP
	}
	bh = az
aQ:
	dY = m.G1
	if dY == 0 {
		goto aR
	}
	bi = bh
aS:
	bj = f
	bk = bi
	bl = ab
aT:
	d0 = m.G1
	if d0 == 0 {
		goto aU
	}
g:
	ea = m.G1
	if ea == 1 {
		s = z
		t = W
		u = j
		v = V
		w = 4
		goto b
	}
	goto T
as:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 20
	dr = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(B)))
	dt = *(*int32)(unsafe.Add(a, uint32(B)+8))
	du = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = ds
	a8 = dw
	a9 = dt
	ba = du
	X = dv
	goto at
c:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = aj
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ae
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ai
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 20
	goto g
au:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	D = dD
	goto av
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	bc = int32(uint32(bb) >> 25)
	Y = bb
	E = base.B2i32(bc == 127)
	r = bc
	goto ax
ay:
	if E != 0 {
		f = C
		goto aD
	}
	if r != 0 {
		bj = C
		bk = Y
		bl = r
		goto aT
	}
	dG = *(*int32)(unsafe.Add(a, _consts[20]))
	Z = dG
	goto az
aA:
	be = 0
	m.StepsLeft = b - 1
	Fn2345(m, Z, 16782742, be)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		ae = Z
		af = Y
		ag = E
		ah = r
		ai = X
		aj = be
		goto c
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	dL = *(*int32)(unsafe.Add(a, _consts[69]))
	aa = dL
	goto aF
aG:
	m.StepsLeft = b - 1
	dN = Fn6840(m, f, aa)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dO = m.G1
	if dO == bf {
		ae = f
		af = aa
		ag = E
		ah = r
		ai = X
		aj = bf
		goto c
	}
	F = dN
	goto aH
aI:
	dQ = *(*int32)(unsafe.Add(a, _consts[69]))
	bg = F >> 1
	G = dQ
	ab = bg
	ac = base.B2i32(uint32(bg) < 128)
	goto aJ
aK:
	if ac != 0 {
		az = F
		goto aO
	}
	ad = F | 1 - 2
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn6858(m, f, G, ad)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		ae = f
		af = ad
		ag = G
		ah = ab
		ai = ac
		aj = 2
		goto c
	}
	goto aN
aP:
	m.StepsLeft = b - 1
	dW = Fn6841(m, f, G)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		ae = f
		af = az
		ag = G
		ah = ab
		ai = ac
		aj = 3
		goto c
	}
	bh = dW
	goto aQ
aR:
	dZ = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = dZ
	goto aS
aU:
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk&33554431 | bl<<25 - 33554432
	goto g
U:
	ec = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ec)
	p = W
	goto a
W:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if ee&1 != 0 {
		p = k
		goto a
	}
	if d == 0 {
		goto m
	}
	if d&3 != 0 {
		goto m
	}
	I = d + 4
d:
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	if ak == 0 {
		goto aV
	}
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if ef&8220 != 0 {
		goto aW
	}
	bq = ak
aX:
	br = bq
aY:
	eh = *(*int32)(unsafe.Add(a, _consts[3]))
	if br != eh {
		p = k
		goto a
	}
	if d == 0 {
		p = k
		goto a
	}
	if d&3 != 0 {
		p = k
		goto a
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bs = ei & 8
	if bs != 0 {
		p = k
		goto a
	}
	aC = bs
	goto X
m:
	switch d {
	case 0:
		I = 18652948
		goto d
	default:
	case 2:
		goto aZ
	case 6:
		goto a0
	}
	if d&1 != 0 {
		goto a1
	}
	bo = 18654428
a2:
	I = bo
	goto d
a0:
	I = 18652944
	goto d
aZ:
	I = 18652940
	goto d
a1:
	bo = 18652876
	goto a2
aV:
	br = 0
	goto aY
aW:
	bp = ak
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(bp+20)))
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if eg&8220 != 0 {
		bp = aB
		goto a3
	}
	bq = aB
	goto aX
Y:
	bt = 0
	ek = m.G1
	if ek == 2 {
		goto a4
	}
	c = d
a5:
	er = m.G1
	if er == 2 {
		goto a6
	}
	aD = bt
a7:
	ey = m.G1
	if ey == 0 {
		goto a8
	}
	al = bt
a9:
	ez = m.G1
	if ez == 0 {
		goto ba
	}
bb:
	eF = m.G1
	bB = 0
	if base.B2i32(eF == bB)|base.B2i32(aD == bB) != 0 {
		goto bc
	}
	aG = c
bd:
	eI = m.G1
	if eI == 0 {
		goto be
	}
	o = aG
e:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(aD == 1) != 0 {
		goto bf
	}
	bD = o
bg:
	eM = m.G1
	if eM == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eX = m.G1
	if eX == 1 {
		s = aA
		t = k
		u = aC
		v = bn
		w = 5
		goto b
	}
	bH = aH
	goto Z
a4:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	c = eq
	goto a5
n:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = bF
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bG = 4
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + bG
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = bE
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + bG
	aH = 0
	goto h
a6:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	aD = ex
	goto a7
a8:
	bu = 0
	al = base.B2i32(c == bu) | base.B2i32(c&3 != bu)
	goto a9
ba:
	if al == 0 {
		goto bi
	}
	bv = base.I32_rotl(c, int32(31))
	if int32(1)<<(uint(bv)%32)&43 != 0 {
		goto bj
	}
	bw = 0
bk:
	if bw != 0 {
		goto f
	}
	aE = c&1 | 20
bl:
	if uint32(aE) < 4 {
		goto i
	}
	if aE == 26 {
		goto bm
	}
	if al != 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF&31 != 26 {
		goto f
	}
	if aF&127002 == 53274 {
		goto f
	}
	if aF&131072 != 0 {
		goto bn
	}
	bz = 1610612736
bo:
	bA = bz
bp:
	if bA&67633151 != 0 {
		o = c
		goto e
	}
i:
	eD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	eE = *(*int32)(unsafe.Add(a, _consts[3]))
	if eD != eE {
		o = c
		goto e
	}
	goto bb
bq:
	if J&131072 != 0 {
		o = c
		goto e
	}
	goto i
f:
	eC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bA = eC
	goto bp
bi:
	eA = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = eA & 31
	goto bl
bj:
	bw = base.B2i32(uint32(bv) <= 5)
	goto bk
bm:
	if al != 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J&127007 == 53274 {
		goto bq
	}
	if J&31 != 26 {
		goto j
	}
	if J&127002 == 53274 {
		goto j
	}
	if J&131072 != 0 {
		goto br
	}
	bx = 1610612736
bs:
	by = bx
bt:
	if by&67633151 == 0 {
		goto i
	}
	o = c
	goto e
j:
	eB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	by = eB
	goto bt
br:
	bx = 1879048193
	goto bs
bn:
	bz = 1879048193
	goto bo
bc:
	m.StepsLeft = b - 1
	eG = Fn5880(m, c)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		bE = c
		bF = 0
		goto n
	}
	aG = eG
	goto bd
be:
	aH = aG
	goto h
bf:
	m.StepsLeft = b - 1
	eK = Fn5926(m, o)
	a = m.M
	b = m.StepsLeft
	bC = 1
	eL = m.G1
	if eL == bC {
		bE = o
		bF = bC
		goto n
	}
	bD = eK
	goto bg
bh:
	aH = bD
	goto h
aa:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bH
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(L))) = p
	m.G0 = n + 16
	goto ad
}
func Fn3352(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, a7, a8, a9, ba, bb, bc, C, bd, be, bf, bg, bh, bi, bj, ab int32
	var bk, ac, q, bl, ad, r, bm, bn, bo, bp, bq, s, br, bs, bt, bu int32
	var c, ae, f, af, bv, bw, bx, by, bz, bA, bB, D, bC, g, e, bD int32
	var bE, ag, ah, E, k, l, bF, t, F, G, bG, ai, bH, bI, aj, bJ int32
	var ak, H, bK, al, am, I, u, J, K, bL, n, v, w, x, bM, an int32
	var bN, bO, ao, ap, aq, ar, as, bP, bQ, bR, bS, bT, bU, y, bV, bW int32
	var bX, at, bY, L, bZ, au, N, o, av, aw, O, ax, b0, ay, az, P int32
	var Q, aA, aB, R, b1, aC, aD, S, T, z, aE, aF, aG, aH, aI, h int32
	var aJ, b2, d, b3, b4, b5, b6, b7, aK, b8, b9, ca, cb, cc, cd, U int32
	var V, aL, aM, aN, W, aO, ce, aP, cf, cg, aQ, aR, i, X, A, aS int32
	var aT, aU, aV, aW, j, aX, ch, p, ci, cj, ck, aY, cl, cm, cn, co int32
	var Y, Z, aZ, a0, a1, aa, a2, cp, cq, a3, a4, B, cr, cs, ct, cu int32
	var cv, a5, cw, cx, cy, cz, cA int32
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	C = l0
h:
	bd = m.G1
	if bd == 2 {
		goto i
	}
	ab = 0
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	q = C
l:
	bl = m.G1
	ad = 0
	if base.B2i32(bl == ad)|base.B2i32(ab == ad) != 0 {
		goto m
	}
	L = q
n:
	bZ = m.G1
	if bZ == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	C = bc
	goto h
p:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + a5
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = q
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + a5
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
	ab = bj
	goto j
k:
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if ac != 0 {
		q = ac
		goto l
	}
	m.StepsLeft = b
	return 8
m:
	r = 0
	bm = m.G1
	if bm == 2 {
		goto q
	}
	c = q
	ae = r
	f = r
	af = r
r:
	bv = m.G1
	if bv == 2 {
		goto s
	}
	D = r
t:
	bC = m.G1
	if bC == 0 {
		goto u
	}
	g = ae
	e = af
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	E = g
	k = f
	l = e
x:
	bF = m.G1
	if bF == 0 {
		goto y
	}
	G = E
z:
	bG = m.G1
	ai = 0
	if base.B2i32(bG == ai)|base.B2i32(D == ai) != 0 {
		goto A
	}
B:
	bI = m.G1
	if bI == 0 {
		goto C
	}
	aj = G
D:
	bJ = m.G1
	if bJ == 0 {
		goto E
	}
	al = c
	am = aj
F:
	I = al
	u = am
	J = k
	K = l
d:
	bL = m.G1
	if bL == 0 {
		goto G
	}
	n = I
	v = u
	w = J
	x = K
b:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(D == 1) != 0 {
		goto H
	}
I:
	bO = m.G1
	if bO == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bY = m.G1
	if bY == 1 {
		goto p
	}
	L = at
	goto n
q:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	bs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c = br
	ae = bs
	f = bu
	af = bt
	goto r
f:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = as
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aq
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 16
	at = 0
	goto e
s:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	D = bB
	goto t
u:
	g = 0
	e = base.B2i32(c == 2)
	goto v
w:
	if e != 0 {
		I = c
		u = g
		J = f
		K = e
		goto d
	}
	if c == 0 {
		n = c
		v = g
		w = f
		x = e
		goto b
	}
	if c&3 != 0 {
		n = c
		v = g
		w = f
		x = e
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if bE&31 != 12 {
		n = c
		v = g
		w = f
		x = e
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ah = ag & -2
	E = ah
	k = ag
	l = ah
	goto x
y:
	t = E
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 18003964 {
		aj = t
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if F != 0 {
		t = F
		goto K
	}
	G = F
	goto z
A:
	m.StepsLeft = b - 1
	Fn2371(m, l, 18003964)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		ao = c
		ap = G
		aq = k
		ar = l
		as = 0
		goto f
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ak = c + 20
	H = k & 1
	if H != 0 {
		I = H
		u = ak
		J = k
		K = l
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = H
	am = bK
	goto F
G:
	at = u
	goto e
H:
	m.StepsLeft = b - 1
	Fn2372(m, n, 16892669)
	a = m.M
	b = m.StepsLeft
	an = 1
	bN = m.G1
	if bN == an {
		ao = n
		ap = v
		aq = w
		ar = x
		as = an
		goto f
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	au = 0
	N = *(*int32)(unsafe.Add(a, uint32(L+12)))
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	if o == au {
		goto L
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	aw = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if av == aw {
		goto M
	}
	O = av
	ax = au
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	ay = ax + b0
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if az != aw {
		O = az
		ax = ay + 20
		goto N
	}
	P = ay + 68
O:
	Q = *(*int32)(unsafe.Add(a, uint32(o+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if aA != 0 {
		goto P
	}
	S = P
Q:
	if Q == 0 {
		i = S
		goto a
	}
	T = S + 16
	z = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if z <= 0 {
		i = T
		goto a
	}
	aE = z & 3
	aF = 4
	aG = *(*int32)(unsafe.Add(a, uint32(Q+aF)))
	aH = 0
	if uint32(aF) <= uint32(z) {
		goto R
	}
	aL = T
	aM = aH
S:
	aN = aL
	W = aG + aM<<2
	aO = aE
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	aP = 8
	cf = *(*int32)(unsafe.Add(a, uint32(ce+aP)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+aP)))
	aQ = aN + cg + 45
	aR = aO - 1
	if aR != 0 {
		aN = aQ
		W = W + 4
		aO = aR
		goto T
	}
	i = aQ
a:
	if N == 0 {
		B = i
		goto c
	}
	X = i + 16
	A = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if A <= 0 {
		B = X
		goto c
	}
	aS = A & 3
	aT = 4
	aU = *(*int32)(unsafe.Add(a, uint32(N+aT)))
	aV = 0
	if uint32(aT) <= uint32(A) {
		goto U
	}
	aZ = X
	a0 = aV
V:
	a1 = aZ
	aa = aU + a0<<2
	a2 = aS
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aa)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	a3 = a1 + cq + 17
	a4 = a2 - 1
	if a4 != 0 {
		a1 = a3
		aa = aa + 4
		a2 = a4
		goto W
	}
	B = a3
c:
	m.StepsLeft = b
	return B + 8
L:
	i = 32
	goto a
M:
	P = 48
	goto O
P:
	aB = P
	R = aA
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	aC = aB + b1<<2 + 8
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if aD != 0 {
		aB = aC
		R = aD
		goto X
	}
	S = aC
	goto Q
R:
	aI = T
	h = aG
	aJ = aH
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	d = 8
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+d)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+d)))
	b5 = *(*int32)(unsafe.Add(a, uint32(h+d)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+d)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+d)))
	aK = 4
	b8 = *(*int32)(unsafe.Add(a, uint32(h+aK)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+d)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+d)))
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+d)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+d)))
	U = b4 + (b7 + (ca + (aI + cd))) + 180
	V = aJ + aK
	if z&2147483644 != V {
		aI = U
		h = h + 16
		aJ = V
		goto Y
	}
	if aE == 0 {
		i = U
		goto a
	}
	aL = U
	aM = V
	goto S
U:
	aW = X
	j = aU
	aX = aV
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(j+12)))
	p = 8
	ci = *(*int32)(unsafe.Add(a, uint32(ch+p)))
	cj = *(*int32)(unsafe.Add(a, uint32(j+p)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+p)))
	aY = 4
	cl = *(*int32)(unsafe.Add(a, uint32(j+aY)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+p)))
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+p)))
	Y = ci + (ck + (cm + (aW + co))) + 68
	Z = aX + aY
	if A&2147483644 != Z {
		aW = Y
		j = j + 16
		aX = Z
		goto Z
	}
	if aS == 0 {
		B = Y
		goto c
	}
	aZ = Y
	a0 = Z
	goto V
}
func Fn3533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aD, aE, aF, aG, aH, o, aI, aJ, aK, aL, aM, aN, c, N, d int32
	var af, y, f, aO, aP, aQ, aR, aS, aT, aU, e, aV, r, aW, O, P int32
	var z, A, aX, ag, Q, aY, ah, aZ, a0, s, ai, aj, l, R, a1, ak int32
	var a2, a3, a4, B, p, a5, a6, C, al, a7, a8, am, S, D, E, a9 int32
	var ba, bb, n, bc, F, bd, be, bf, bg, an, T, bh, ao, ap, aq, U int32
	var V, G, bi, t, u, v, w, bj, bk, bl, ar, W, X, Y, bm, bn int32
	var H, bo, bp, bq, Z, I, J, K, br, aa, bs, bt, bu, bv, bw, as int32
	var bx, by, at, au, bz, bA, bB, bC, bD, bE, bF, av, bG, bH, ab, aw int32
	var ac, ad, bI, ax, bJ, bK, bL, bM, bN, bO, bP, bQ, ay, bR, bS, bT int32
	var bU, bV, bW, L, bX, bY, bZ, ae, az, aA, aB, b0, aC, b1, b2, g int32
	var h, i, j, k, b3, b4, b5, b6, b7, b8, q, b9, ca, cb int32
	x = 0
	aD = m.G1
	if aD == 2 {
		goto e
	}
	c = l0
	N = l1
	d = l2
	af = x
	y = x
	f = x
f:
	aO = m.G1
	if aO == 2 {
		goto g
	}
	e = x
h:
	aV = m.G1
	if aV != 0 {
		goto i
	}
	r = base.B2i32(d == 0)
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	z = r
	A = y
l:
	aX = m.G1
	if z != 0 {
		goto m
	}
	ag = 1
n:
	Q = 0
	aY = m.G1
	if base.B2i32(aY == Q)|base.B2i32(e == Q) != 0 {
		goto o
	}
	ah = Q
p:
	if ah != 0 {
		goto q
	}
r:
	a0 = m.G1
	if a0 == 0 {
		goto s
	}
	l = z
	R = A
t:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	B = R
	p = f
x:
	a5 = m.G1
	if a5 == 0 {
		goto y
	}
	S = c
	D = l
	E = B
z:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	n = D
B:
	bc = m.G1
	if bc == 0 {
		goto C
	}
	F = S
D:
	bd = m.G1
	if bd|F != 0 {
		goto E
	}
	T = n >> 1
F:
	bh = m.G1
	if bh == 0 {
		goto G
	}
	ap = F
	aq = E
H:
	U = ap
	V = T
	G = aq
c:
	bi = m.G1
	if bi == 0 {
		goto I
	}
	t = U
	u = V
	v = G
	w = p
b:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bl = m.G1
	if bl == 0 {
		goto L
	}
	ar = t
	W = u
	X = v
	Y = w
M:
	bm = m.G1
	if bm == 0 {
		goto N
	}
	H = ar
O:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	bq = m.G1
	if bq == 0 {
		goto R
	}
	Z = H
	I = W
	J = X
	K = Y
S:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	bV = m.G1
	if bV == 0 {
		goto V
	}
	L = Z
W:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 7) != 0 {
		goto X
	}
Y:
	bZ = m.G1
	if bZ == 0 {
		goto Z
	}
	ae = L
	az = I
	aA = J
	aB = K
aa:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
ac:
	b2 = m.G1
	if b2 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = aI
	N = aN
	d = aJ
	af = aK
	y = aL
	f = aM
	goto f
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = k
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = j
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 24
	m.StepsLeft = b
	return 0
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	e = aU
	goto h
i:
	r = af
	goto j
k:
	if r != 0 {
		t = c
		u = r
		v = y
		w = f
		goto b
	}
	if d&3 != 0 {
		t = c
		u = r
		v = y
		w = f
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = O & 2048
	if P != 0 {
		t = c
		u = O
		v = P
		w = f
		goto b
	}
	z = base.B2i32(O&16415 != 16389)
	A = P
	goto l
m:
	ag = aX
	goto n
o:
	ah = ag
	goto p
q:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		g = c
		h = z
		i = A
		j = f
		k = 0
		goto a
	}
	goto r
s:
	s = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if s == 0 {
		ar = c
		W = s
		X = A
		Y = f
		goto M
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s+8)))
	aj = base.B2i32(ai < 0)
	if ai < 0 {
		Z = c
		I = s
		J = aj
		K = f
		goto S
	}
	l = s
	R = aj
	goto t
u:
	m.StepsLeft = b - 1
	Fn3368(m, l)
	a = m.M
	b = m.StepsLeft
	ak = 1
	a2 = m.G1
	if a2 == ak {
		g = c
		h = l
		i = R
		j = f
		k = ak
		goto a
	}
	goto v
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(l+96)))
	B = 6
	p = a4
	goto x
y:
	if p != 0 {
		U = c
		V = l
		G = B
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l+56)))
	if a6 != 0 {
		U = c
		V = l
		G = B
		goto c
	}
	C = 2
	al = base.B2i32(uint32(C) <= uint32(c))
	if uint32(C) <= uint32(c) {
		ae = c
		az = C
		aA = al
		aB = p
		goto aa
	}
	a7 = base.B2i32(c != 1)
	if c != 1 {
		goto ae
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	am = a8
af:
	S = a7
	D = am
	E = al
	goto z
ae:
	am = C
	goto af
A:
	m.StepsLeft = b - 1
	ba = Fn3375(m, d, 3, D)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		g = S
		h = D
		i = E
		j = p
		k = 2
		goto a
	}
	n = ba
	goto B
C:
	if n&-3 != 0 {
		F = base.B2i32(n&1 == 0)
		goto D
	}
	m.StepsLeft = b
	return 2
E:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 3) != 0 {
		goto ag
	}
	an = n
ah:
	T = an
	goto F
ag:
	m.StepsLeft = b - 1
	bf = Fn4254(m, n)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		g = F
		h = n
		i = E
		j = p
		k = 3
		goto a
	}
	an = bf
	goto ah
G:
	ao = 0 - T&1
	ap = ao
	aq = d & ao
	goto H
I:
	m.StepsLeft = b
	return G
J:
	m.StepsLeft = b - 1
	Fn2455(m, d)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		g = t
		h = u
		i = v
		j = w
		k = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bn = *(*int32)(unsafe.Add(a, _consts[70]))
	H = bn
	goto O
P:
	m.StepsLeft = b - 1
	Fn2345(m, H, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		g = H
		h = W
		i = X
		j = Y
		k = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aa = 0
	bs = m.G1
	if bs == 2 {
		goto ai
	}
	at = aa
	au = aa
aj:
	bz = m.G1
	if bz == 2 {
		goto ak
	}
	av = aa
al:
	bG = m.G1
	if bG == 0 {
		goto am
	}
	ac = at
	ad = au
an:
	bI = m.G1
	ax = 0
	if base.B2i32(bI == ax)|base.B2i32(av == ax) != 0 {
		goto ao
	}
ap:
	bK = m.G1
	if bK == 0 {
		goto aq
	}
d:
	bU = m.G1
	if bU == 1 {
		g = Z
		h = I
		i = J
		j = K
		k = 6
		goto a
	}
	goto U
ai:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(as)))
	by = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = by
	au = bx
	goto aj
ar:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ad
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ac
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	goto d
ak:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	av = bF
	goto al
am:
	bH = m.G0
	ab = bH - 16
	m.G0 = ab
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aw
	ac = aw
	ad = ab
	goto an
ao:
	m.StepsLeft = b - 1
	Fn6440(m, ac)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto ar
	}
	goto ap
aq:
	m.G0 = ad + 16
	goto d
V:
	bW = *(*int32)(unsafe.Add(a, _consts[70]))
	L = bW
	goto W
X:
	m.StepsLeft = b - 1
	Fn2345(m, L, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = L
		h = I
		i = J
		j = K
		k = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aC = 1
	m.StepsLeft = b - 1
	Fn6954(m, ae, 0, aC)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == aC {
		g = ae
		h = az
		i = aA
		j = aB
		k = 8
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aD, aE, aF, aG, aH, o, aI, aJ, aK, aL, aM, aN, c, N, d int32
	var af, y, f, aO, aP, aQ, aR, aS, aT, aU, e, aV, r, aW, O, P int32
	var z, A, aX, ag, Q, aY, ah, aZ, a0, s, ai, aj, l, R, a1, ak int32
	var a2, a3, a4, B, p, a5, a6, C, al, a7, a8, am, S, D, E, a9 int32
	var ba, bb, n, bc, F, bd, be, bf, bg, an, T, bh, ao, ap, aq, U int32
	var V, G, bi, t, u, v, w, bj, bk, bl, ar, W, X, Y, bm, bn int32
	var H, bo, bp, bq, Z, I, J, K, br, aa, bs, bt, bu, bv, bw, as int32
	var bx, by, at, au, bz, bA, bB, bC, bD, bE, bF, av, bG, bH, ab, aw int32
	var ac, ad, bI, ax, bJ, bK, bL, bM, bN, bO, bP, bQ, ay, bR, bS, bT int32
	var bU, bV, bW, L, bX, bY, bZ, ae, az, aA, aB, b0, aC, b1, b2, g int32
	var h, i, j, k, b3, b4, b5, b6, b7, b8, q, b9, ca, cb int32
	x = 0
	aD = m.G1
	if aD == 2 {
		goto e
	}
	c = l0
	N = l1
	d = l2
	af = x
	y = x
	f = x
f:
	aO = m.G1
	if aO == 2 {
		goto g
	}
	e = x
h:
	aV = m.G1
	if aV != 0 {
		goto i
	}
	r = base.B2i32(d == 0)
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	z = r
	A = y
l:
	aX = m.G1
	if z != 0 {
		goto m
	}
	ag = 1
n:
	Q = 0
	aY = m.G1
	if base.B2i32(aY == Q)|base.B2i32(e == Q) != 0 {
		goto o
	}
	ah = Q
p:
	if ah != 0 {
		goto q
	}
r:
	a0 = m.G1
	if a0 == 0 {
		goto s
	}
	l = z
	R = A
t:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	B = R
	p = f
x:
	a5 = m.G1
	if a5 == 0 {
		goto y
	}
	S = c
	D = l
	E = B
z:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	n = D
B:
	bc = m.G1
	if bc == 0 {
		goto C
	}
	F = S
D:
	bd = m.G1
	if bd|F != 0 {
		goto E
	}
	T = n >> 1
F:
	bh = m.G1
	if bh == 0 {
		goto G
	}
	ap = F
	aq = E
H:
	U = ap
	V = T
	G = aq
c:
	bi = m.G1
	if bi == 0 {
		goto I
	}
	t = U
	u = V
	v = G
	w = p
b:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bl = m.G1
	if bl == 0 {
		goto L
	}
	ar = t
	W = u
	X = v
	Y = w
M:
	bm = m.G1
	if bm == 0 {
		goto N
	}
	H = ar
O:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	bq = m.G1
	if bq == 0 {
		goto R
	}
	Z = H
	I = W
	J = X
	K = Y
S:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	bV = m.G1
	if bV == 0 {
		goto V
	}
	L = Z
W:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 7) != 0 {
		goto X
	}
Y:
	bZ = m.G1
	if bZ == 0 {
		goto Z
	}
	ae = L
	az = I
	aA = J
	aB = K
aa:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
ac:
	b2 = m.G1
	if b2 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = aI
	N = aN
	d = aJ
	af = aK
	y = aL
	f = aM
	goto f
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = k
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = j
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 24
	m.StepsLeft = b
	return 0
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	e = aU
	goto h
i:
	r = af
	goto j
k:
	if r != 0 {
		t = c
		u = r
		v = y
		w = f
		goto b
	}
	if d&3 != 0 {
		t = c
		u = r
		v = y
		w = f
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = O & 2048
	if P != 0 {
		t = c
		u = O
		v = P
		w = f
		goto b
	}
	z = base.B2i32(O&16415 != 16389)
	A = P
	goto l
m:
	ag = aX
	goto n
o:
	ah = ag
	goto p
q:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		g = c
		h = z
		i = A
		j = f
		k = 0
		goto a
	}
	goto r
s:
	s = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if s == 0 {
		ar = c
		W = s
		X = A
		Y = f
		goto M
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s+8)))
	aj = base.B2i32(ai < 0)
	if ai < 0 {
		Z = c
		I = s
		J = aj
		K = f
		goto S
	}
	l = s
	R = aj
	goto t
u:
	m.StepsLeft = b - 1
	Fn3368(m, l)
	a = m.M
	b = m.StepsLeft
	ak = 1
	a2 = m.G1
	if a2 == ak {
		g = c
		h = l
		i = R
		j = f
		k = ak
		goto a
	}
	goto v
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(l+96)))
	B = 6
	p = a4
	goto x
y:
	if p != 0 {
		U = c
		V = l
		G = B
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l+56)))
	if a6 != 0 {
		U = c
		V = l
		G = B
		goto c
	}
	C = 2
	al = base.B2i32(uint32(C) <= uint32(c))
	if uint32(C) <= uint32(c) {
		ae = c
		az = C
		aA = al
		aB = p
		goto aa
	}
	a7 = base.B2i32(c != 1)
	if c != 1 {
		goto ae
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	am = a8
af:
	S = a7
	D = am
	E = al
	goto z
ae:
	am = C
	goto af
A:
	m.StepsLeft = b - 1
	ba = Fn3375(m, d, 1025, D)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		g = S
		h = D
		i = E
		j = p
		k = 2
		goto a
	}
	n = ba
	goto B
C:
	if n&-3 != 0 {
		F = base.B2i32(n&1 == 0)
		goto D
	}
	m.StepsLeft = b
	return 2
E:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 3) != 0 {
		goto ag
	}
	an = n
ah:
	T = an
	goto F
ag:
	m.StepsLeft = b - 1
	bf = Fn4254(m, n)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		g = F
		h = n
		i = E
		j = p
		k = 3
		goto a
	}
	an = bf
	goto ah
G:
	ao = T << 22 >> 31
	ap = ao
	aq = d & ao
	goto H
I:
	m.StepsLeft = b
	return G
J:
	m.StepsLeft = b - 1
	Fn2455(m, d)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		g = t
		h = u
		i = v
		j = w
		k = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bn = *(*int32)(unsafe.Add(a, _consts[70]))
	H = bn
	goto O
P:
	m.StepsLeft = b - 1
	Fn2345(m, H, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		g = H
		h = W
		i = X
		j = Y
		k = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aa = 0
	bs = m.G1
	if bs == 2 {
		goto ai
	}
	at = aa
	au = aa
aj:
	bz = m.G1
	if bz == 2 {
		goto ak
	}
	av = aa
al:
	bG = m.G1
	if bG == 0 {
		goto am
	}
	ac = at
	ad = au
an:
	bI = m.G1
	ax = 0
	if base.B2i32(bI == ax)|base.B2i32(av == ax) != 0 {
		goto ao
	}
ap:
	bK = m.G1
	if bK == 0 {
		goto aq
	}
d:
	bU = m.G1
	if bU == 1 {
		g = Z
		h = I
		i = J
		j = K
		k = 6
		goto a
	}
	goto U
ai:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(as)))
	by = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = by
	au = bx
	goto aj
ar:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ad
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ac
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	goto d
ak:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	av = bF
	goto al
am:
	bH = m.G0
	ab = bH - 16
	m.G0 = ab
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aw
	ac = aw
	ad = ab
	goto an
ao:
	m.StepsLeft = b - 1
	Fn6440(m, ac)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto ar
	}
	goto ap
aq:
	m.G0 = ad + 16
	goto d
V:
	bW = *(*int32)(unsafe.Add(a, _consts[70]))
	L = bW
	goto W
X:
	m.StepsLeft = b - 1
	Fn2345(m, L, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = L
		h = I
		i = J
		j = K
		k = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aC = 1
	m.StepsLeft = b - 1
	Fn6954(m, ae, 0, aC)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == aC {
		g = ae
		h = az
		i = aA
		j = aB
		k = 8
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3645(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bF, bG, bH, bI, bJ, e, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var f, aN, aO, aP, aQ, al, aR, y, z, bT, bU, bV, bW, bX, bY, bZ int32
	var p, b0, b1, aS, aT, b2, l, A, h, c, k, b3, n, b4, b5, B int32
	var C, D, q, aU, am, aV, an, ao, aW, aX, b6, aY, aZ, a0, a1, b7 int32
	var ap, aq, a2, a3, ar, b8, as, a4, a5, a6, a7, a8, a9, at, au, av int32
	var aw, ax, ay, az, E, b9, ba, ca, cb, aA, cc, bb, F, G, H, I int32
	var J, K, L, N, cd, bc, bd, O, aB, be, bf, aC, aD, bg, ce, bh int32
	var bi, i, aE, P, r, bj, Q, R, S, cf, bk, cg, T, s, ch, t int32
	var ci, cj, ck, cl, cm, u, cn, co, cp, cq, j, v, bl, bm, cr, cs int32
	var ct, cu, cv, cw, cx, aF, cy, cz, aG, bn, aH, o, aI, cA, cB, bo int32
	var bp, bq, U, V, cC, aJ, br, cD, bs, cE, cF, cG, bt, cH, bu, bv int32
	var W, X, cI, bw, cJ, cK, bx, by, bz, cL, cM, cN, cO, cP, cQ, w int32
	var cR, cS, cT, bA, bB, cU, aK, cV, cW, Y, bC, cX, cY, cZ, aL, c0 int32
	var Z, c1, c2, aM, c3, c4, c5, bD, c6, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, c7, c8, c9, da, db, dc, g, dd, de, df int32
	var dg, x, dh, aj, di, ak, bE int64
	d = 0
	bF = m.G1
	if bF == 2 {
		goto f
	}
	f = l0
	aN = d
	aO = d
	aP = d
	aQ = d
	al = d
	aR = d
	y = d
	z = d
g:
	bT = m.G1
	if bT == 2 {
		goto h
	}
	p = d
i:
	b0 = m.G1
	if b0 == 0 {
		goto j
	}
	l = aN
	A = aO
	h = aP
	c = aQ
	k = aR
k:
	b3 = m.G1
	if b3 == 0 {
		goto l
	}
	at = f
	au = l
	av = A
	aw = h
	ax = al
	ay = k
	az = y
	E = z
m:
	b9 = m.G1
	ba = 0
	if base.B2i32(b9 == ba)|base.B2i32(p == ba) != 0 {
		goto n
	}
	aA = at
o:
	cc = m.G1
	if cc == 0 {
		goto p
	}
	F = aA
	G = au
	H = av
	I = aw
	J = ax
	K = ay
	L = az
	N = E
c:
	cd = m.G1
	if cd == 0 {
		goto q
	}
	bd = F
	O = G
	aB = H
	be = I
	bf = J
	aC = K
	aD = L
	bg = N
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	bi = bf
t:
	i = bd
	aE = O
	P = aB
	r = be
	bj = bi
	Q = aC
	R = aD
	S = bg
u:
	cf = m.G1
	if cf == 0 {
		goto v
	}
	T = aE
	s = bj
w:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(p == 1) != 0 {
		goto x
	}
	aK = T
y:
	cV = m.G1
	cW = m.G1
	if cW != 0 {
		goto z
	}
	Y = base.B2i32(aK == 0)
A:
	if Y != 0 {
		goto B
	}
	bC = 1
C:
	if bC != 0 {
		goto D
	}
	Z = i
E:
	c1 = m.G1
	if c1 == 0 {
		goto F
	}
	aM = Y
G:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(p == 3) != 0 {
		goto H
	}
	bD = Z
I:
	c6 = m.G1
	if c6 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 36
	bJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = bK
	aN = bS
	aO = bL
	aP = bM
	aQ = bN
	al = bO
	aR = bP
	y = bQ
	z = bR
	goto g
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = ai
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ah
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 36
	m.StepsLeft = b
	return 0
h:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	p = bZ
	goto i
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+32)))
	b2 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	l = b2
	A = base.B2i32(aT == 0)
	h = b1
	c = aS
	k = aT
	goto k
l:
	if A != 0 {
		F = f
		G = l
		H = A
		I = h
		J = al
		K = k
		L = y
		N = z
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+40)))
	b4 = base.B2i32(n == 0)
	if n == 0 {
		F = f
		G = l
		H = n
		I = h
		J = b4
		K = k
		L = y
		N = z
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+44)))
	B = *(*int32)(unsafe.Add(a, uint32(c+36)))
	C = B + n
	D = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if uint32(b5) < uint32(C+D) {
		bd = f
		O = l
		aB = n
		be = h
		bf = C
		aC = k
		aD = B
		bg = D
		goto r
	}
	if 2 <= h {
		goto K
	}
	as = n
	a4 = h
	a5 = C
	a6 = k
	a7 = B
L:
	a8 = c + 40
	a9 = as + D
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	at = a8
	au = a9
	av = as
	aw = a4
	ax = a5
	ay = a6
	az = a7
	E = D
	goto m
K:
	q = l + 12
	aU = h - 1
	am = C
	aV = k
	an = B
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if ao != 0 {
		goto N
	}
	ap = aV
	aq = an
	a2 = 0
O:
	a3 = a2 + am
	ar = aU - 1
	if ar != 0 {
		q = q + 8
		aU = ar
		am = a3
		aV = ap
		an = aq
		goto M
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	as = b8
	a4 = ar
	a5 = a3
	a6 = ap
	a7 = aq
	goto L
N:
	aW = 0
	aX = base.B2i32(ao == aW)
	if aX == aW {
		goto P
	}
	a0 = aX
	a1 = an
Q:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	ap = a0
	aq = a1
	a2 = b7
	goto O
P:
	b6 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aY = b6 + am
	aZ = *(*int32)(unsafe.Add(a, uint32(q-4)))
	base.MemoryCopy(m, aY, aZ, ao)
	a0 = aY
	a1 = aZ
	goto Q
n:
	m.StepsLeft = b - 1
	ca = Fn3369(m, c)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aa = at
		ab = au
		ac = av
		ad = aw
		ae = ax
		af = ay
		ag = az
		ah = E
		ai = 0
		goto a
	}
	aA = ca
	goto o
p:
	if aA < 0 {
		goto R
	}
	bb = E
S:
	m.StepsLeft = b
	return bb
R:
	bb = -1
	goto S
q:
	bc = I - 1
	if bc == 0 {
		m.StepsLeft = b
		return 0
	}
	i = F
	aE = G + 8
	P = H
	r = bc
	bj = J
	Q = K
	R = L
	S = N
	goto u
s:
	bh = O + 4
	*(*int32)(unsafe.Add(a, uint32(bh))) = aB
	*(*int32)(unsafe.Add(a, uint32(O))) = aC + aD
	bi = bh
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = r
	*(*int32)(unsafe.Add(a, uint32(i+4))) = aE
	bk = c + 124
	cg = *(*int32)(unsafe.Add(a, uint32(bk)))
	T = cg
	s = bk
	goto w
x:
	t = 0
	ci = m.G1
	if ci == 2 {
		goto T
	}
	j = T
	v = t
	bl = t
	bm = t
	x = 0
U:
	cr = m.G1
	if cr == 2 {
		goto V
	}
	aF = t
W:
	cy = m.G1
	if cy == 0 {
		goto X
	}
	aH = t
	o = bl
	aI = bm
Y:
	cA = m.G1
	if cA == 0 {
		goto Z
	}
	bq = aH
	U = v
	V = o
	aj = x
aa:
	cC = m.G1
	if cC == 0 {
		goto ab
	}
ac:
	cD = m.G1
	bs = 0
	if base.B2i32(cD == bs)|base.B2i32(aF == bs) != 0 {
		goto ad
	}
ae:
	cF = m.G1
	if cF == 0 {
		goto af
	}
ag:
	cG = m.G1
	if cG == 0 {
		goto ah
	}
	W = U
	X = V
	ak = aj
b:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(aF == 1) != 0 {
		goto ai
	}
aj:
	cK = m.G1
	if cK == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bB = 1
	cU = m.G1
	if cU == bB {
		aa = i
		ab = T
		ac = P
		ad = r
		ae = s
		af = Q
		ag = R
		ah = S
		ai = bB
		goto a
	}
	aK = bA
	goto y
T:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 24
	cm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	co = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dg = *(*int64)(unsafe.Add(a, uint32(u)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(u)+20))
	j = cn
	v = cq
	bl = co
	bm = cp
	x = dg
	goto U
e:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = bz
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bx
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 24
	bA = 0
	goto d
V:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aF = cx
	goto W
X:
	cz = m.G0
	aG = cz - 16
	m.G0 = aG
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bn
	aH = bn
	o = base.B2i32(j == 0)
	aI = aG
	goto Y
Z:
	if o != 0 {
		W = v
		X = o
		ak = x
		goto b
	}
	if j&3 != 0 {
		W = v
		X = o
		ak = x
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if cB&31 != 12 {
		W = v
		X = o
		ak = x
		goto b
	}
	dh = *(*int64)(unsafe.Add(a, uint32(aH+32)))
	bo = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bp = bo & -2
	bq = bp
	U = bo
	V = bp
	aj = dh
	goto aa
ab:
	aJ = bq
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == 18007488 {
		goto ag
	}
	br = *(*int32)(unsafe.Add(a, uint32(aJ+52)))
	if br != 0 {
		aJ = br
		goto al
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2371(m, V, 18007488)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		bx = U
		by = V
		bE = aj
		bz = 0
		goto e
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bt = j + 20
	if U&1 != 0 {
		goto am
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = cH
an:
	di = *(*int64)(unsafe.Add(a, uint32(bu)))
	m.G0 = aI + 16
	if aj == di {
		goto ao
	}
	bv = 0
ap:
	bA = bv
	goto d
am:
	bu = bt
	goto an
ao:
	bv = 6
	goto ap
ai:
	m.StepsLeft = b - 1
	Fn2372(m, j, 16782005)
	a = m.M
	b = m.StepsLeft
	bw = 1
	cJ = m.G1
	if cJ == bw {
		bx = W
		by = X
		bE = ak
		bz = bw
		goto e
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Y = aK
	goto A
B:
	bC = cV
	goto C
D:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(p == 2) != 0 {
		goto aq
	}
	aL = i
ar:
	c0 = m.G1
	if c0 == 0 {
		goto as
	}
	Z = aL
	goto E
aq:
	m.StepsLeft = b - 1
	cY = Fn3646(m, i)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		aa = i
		ab = Y
		ac = P
		ad = r
		ae = s
		af = Q
		ag = R
		ah = S
		ai = 2
		goto a
	}
	aL = cY
	goto ar
as:
	m.StepsLeft = b
	return aL
F:
	c2 = *(*int32)(unsafe.Add(a, uint32(s)))
	aM = c2
	goto G
H:
	m.StepsLeft = b - 1
	c4 = Fn6386(m, aM, 2336, Z)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		aa = Z
		ab = aM
		ac = P
		ad = r
		ae = s
		af = Q
		ag = R
		ah = S
		ai = 3
		goto a
	}
	bD = c4
	goto I
J:
	m.StepsLeft = b
	return bD
}
func Fn3677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bB, bC, bD, bE, bF, e, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, Z, n, o, aq, ar, as, at, au, av, aw, ax, bR, bS, bT int32
	var bU, bV, bW, bX, aa, bY, ay, bZ, p, az, aA, d, aB, aC, aD, q int32
	var j, f, r, b0, b1, ab, C, b2, c, t, s, b3, b4, aE, aF, ac int32
	var D, v, b5, w, aG, ad, ae, af, b6, aH, b7, b8, aI, ag, b9, aJ int32
	var aK, ca, ah, aL, aM, aN, aO, cb, aP, cc, aQ, aR, cd, aS, aT, aU int32
	var aV, aW, i, ai, aX, aY, k, aZ, ce, a0, l, E, cf, a1, a2, u int32
	var a3, aj, ak, a4, al, F, am, a5, cg, G, an, H, a6, a7, ao, I int32
	var a8, ch, x, ap, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, ci, bm, bn, J, K, L, y, N, O, z, A, cj, P, Q, R int32
	var B, S, T, U, V, W, X, Y, ck, bo, cl, cm, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, cn, co, cp, cq, cr, cs, g, ct int32
	var cu, cv int32
	h = 0
	bB = m.G1
	if bB == 2 {
		goto d
	}
	Z = l0
	n = l1
	o = l2
	aq = h
	ar = h
	as = h
	at = h
	au = h
	av = h
	aw = h
	ax = h
e:
	bR = m.G1
	if bR == 2 {
		goto f
	}
	aa = h
g:
	bY = m.G1
	if bY == 0 {
		goto h
	}
	p = ar
	az = av
	aA = aw
i:
	d = Z
	aB = aq
	aC = as
	aD = at
	q = au
	j = az
	f = aA
	r = ax
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = m.G1
	if b0 == 0 {
		goto k
	}
	c = aB
	t = aC
	s = aD
l:
	b3 = m.G1
	if b3 == 0 {
		goto m
	}
	ac = t
	D = s
	v = q
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	ae = ac
	af = r
p:
	b6 = m.G1
	aH = 0
	if base.B2i32(b6 == aH)|base.B2i32(aa == aH) != 0 {
		goto q
	}
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	aI = ae
	ag = af
t:
	b9 = m.G1
	if b9 == 0 {
		goto u
	}
	aL = aI
	aM = D
	aN = v
	aO = ag
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	aT = c
	aU = aL
	aV = aM
	aW = j
x:
	i = aT
	ai = aU
	aX = aV
	aY = aN
	k = aW
	aZ = aO
y:
	ce = m.G1
	if ce == 0 {
		goto z
	}
	aj = d
	ak = ai
	a4 = aX
	al = aY
	F = f
	am = aZ
A:
	if k != 0 {
		goto B
	}
	a5 = 0
C:
	cg = m.G1
	if cg == 0 {
		be = aj
		bf = i
		bg = ak
		bh = al
		bi = k
		bj = F
		bk = am
		bl = a5
		goto D
	}
	G = aj
	an = i
	H = ak
	a6 = a4
	a7 = al
	ao = k
	I = F
	a8 = am
E:
	ch = m.G1
	if ch != 0 {
		goto F
	}
	x = 0
	if H != 0 {
		J = G
		K = an
		L = H
		y = x
		N = ao
		O = I
		z = x
		A = x
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if ap != 0 {
		goto G
	}
	a9 = 0
H:
	ba = ap
	bb = x
	bc = x
	bd = a9
I:
	be = ba
	bf = an
	bg = H
	bh = bb
	bi = ao
	bj = I
	bk = bc
	bl = bd
D:
	ci = m.G1
	if ci != 0 {
		goto J
	}
	bm = 1
	bn = p
K:
	J = be
	K = bf
	L = bg
	y = bl
	N = bi
	O = bj
	z = bm
	A = bn
a:
	cj = m.G1
	if cj == 0 {
		goto L
	}
	P = J
	Q = n
	R = o
	B = K
	S = p
	T = L
	U = y
	V = A
	W = N
	X = O
	Y = z
b:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(aa == 1) != 0 {
		goto M
	}
N:
	cm = m.G1
	if cm == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 44
	bF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	Z = bG
	n = bH
	o = bI
	aq = bJ
	ar = bQ
	as = bK
	at = bL
	au = bM
	av = bN
	aw = bO
	ax = bP
	goto e
c:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = bA
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bw
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bx
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bz
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = bt
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 44
	m.StepsLeft = b
	return 0
f:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aa = bX
	goto g
h:
	ay = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	p = bZ
	az = ay
	aA = ay
	goto i
k:
	b1 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ab = b1 & 512
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	b2 = base.B2i32(C == 2)
	if C == 2 {
		G = d
		an = C
		H = ab
		a6 = b2
		a7 = q
		ao = j
		I = f
		a8 = r
		goto E
	}
	c = C
	t = ab
	s = base.B2i32(ab == 0)
	goto l
m:
	if s != 0 {
		aL = t
		aM = s
		aN = q
		aO = r
		goto v
	}
	if c == 0 {
		P = d
		Q = n
		R = o
		B = c
		S = p
		T = t
		U = s
		V = q
		W = j
		X = f
		Y = r
		goto b
	}
	if c&3 != 0 {
		P = d
		Q = n
		R = o
		B = c
		S = p
		T = t
		U = s
		V = q
		W = j
		X = f
		Y = r
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b4&31 != 12 {
		P = d
		Q = n
		R = o
		B = c
		S = p
		T = t
		U = s
		V = q
		W = j
		X = f
		Y = r
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aF = aE & -2
	ac = aF
	D = aF
	v = aE
	goto n
o:
	w = ac
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = base.B2i32(w == 17892528)
	if w == 17892528 {
		aI = w
		ag = aG
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if ad != 0 {
		w = ad
		goto P
	}
	ae = ad
	af = aG
	goto p
q:
	m.StepsLeft = b - 1
	Fn2371(m, D, 17892528)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		bp = d
		bq = n
		br = o
		bs = c
		bt = p
		bu = ae
		bv = D
		bw = v
		bx = j
		by = f
		bz = af
		bA = 0
		goto c
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aJ = c + 20
	aK = v & 1
	if aK == 0 {
		goto Q
	}
	ah = aJ
R:
	i = ah
	ai = ah + 4
	aX = aK
	aY = v
	k = j
	aZ = ag
	goto y
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ah = ca
	goto R
w:
	aP = c + 16
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aQ = 0
	aR = base.B2i32(cc&32 == aQ)
	if aR == aQ {
		goto S
	}
	aS = aP
T:
	aT = 0
	aU = c + 12
	aV = aR
	aW = aS
	goto x
S:
	cd = *(*int32)(unsafe.Add(a, uint32(aP)))
	aS = cd
	goto T
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(a0) < uint32(l) {
		goto U
	}
	E = 0
	cf = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(cf) <= uint32(a0-l) {
		goto V
	}
	a1 = E
W:
	a2 = 0
	J = d
	K = i
	L = l
	y = a1
	N = k
	O = f
	z = a2
	A = a2
	goto a
V:
	u = 0
	if uint32(f^-1) < uint32(l) {
		J = d
		K = i
		L = l
		y = E
		N = k
		O = f
		z = u
		A = u
		goto a
	}
	a3 = l + f
	if i != 0 {
		d = i
		aB = i
		aC = l
		aD = E
		q = u
		j = k
		f = a3
		r = u
		goto j
	}
	aj = i
	ak = l
	a4 = E
	al = u
	F = a3
	am = u
	goto A
U:
	a1 = 0
	goto W
B:
	a5 = k + F
	goto C
F:
	ba = G
	bb = a7
	bc = a8
	bd = a6
	goto I
G:
	a9 = I + ap
	goto H
J:
	bm = bk
	bn = bh
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	m.StepsLeft = b
	return z
M:
	m.StepsLeft = b - 1
	Fn2372(m, B, 16819401)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cl = m.G1
	if cl == bo {
		bp = P
		bq = Q
		br = R
		bs = B
		bt = S
		bu = T
		bv = U
		bw = V
		bx = W
		by = X
		bz = Y
		bA = bo
		goto c
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3686(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, a7, a8, a9, ba, bb, r, bc, bd, be, bf, bg, c, aw, B, ax int32
	var l, bh, bi, bj, bk, bl, bm, bn, e, bo, bp, ay, o, n, bq, C int32
	var s, D, br, az, bs, aA, bt, bu, bv, aB, E, bw, aC, aD, F, Y int32
	var f, bx, G, Z, aa, by, aE, bz, bA, H, bB, aF, aG, bC, aH, d int32
	var ab, bD, I, bE, bF, bG, bH, bI, J, bJ, bK, bL, bM, ac, aI, aJ int32
	var aK, bN, bO, bP, bQ, bR, bS, bT, ad, bU, bV, ae, af, bW, aL, ag int32
	var aM, aN, aO, bX, aP, t, ah, u, K, ai, L, bY, bZ, aQ, b0, b1 int32
	var b2, aR, aS, aj, N, ak, b3, O, al, am, b4, aT, b5, b6, aU, b7 int32
	var aV, an, b8, ao, aW, b9, aX, P, ca, aY, aZ, a0, a1, cb, cc, cd int32
	var ce, cf, cg, Q, ch, ci, cj, v, ck, R, cl, S, w, cm, cn, co int32
	var T, cp, U, V, cq, cr, cs, ct, p, x, y, z, cu, cv, cw, W int32
	var ap, aq, ar, cx, cy, cz, a2, as, at, au, cA, cB, X, cC, cD, cE int32
	var a3, a4, a5, a6, cF, cG, av, cH, cI, cJ, g, h, i, j, k, cK int32
	var cL, cM, cN, cO, cP, A, cQ, cR, cS int32
	_ = cr
	q = 0
	a7 = m.G1
	if a7 == 2 {
		goto f
	}
	c = l0
	aw = q
	B = q
	ax = q
	l = q
g:
	bh = m.G1
	if bh == 2 {
		goto h
	}
	e = q
i:
	bo = m.G1
	if bo == 0 {
		goto j
	}
	o = aw
	n = ax
k:
	bq = m.G1
	if bq == 0 {
		goto l
	}
	s = o
	D = B
m:
	br = m.G1
	if s != 0 {
		goto n
	}
	az = 1
o:
	if az != 0 {
		goto p
	}
	E = D
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	F = s
	Y = E
	f = l
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	aa = Y
u:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	bA = m.G1
	if bA == 0 {
		goto x
	}
	H = aa
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	d = c
	ab = F
A:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	R = ab
C:
	cl = m.G1
	if cl == 0 {
		goto D
	}
	S = R
	w = H
E:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	T = S
G:
	cp = m.G1
	if cp == 0 {
		goto H
	}
	U = T
	V = w
I:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	ct = m.G1
	if ct == 0 {
		goto L
	}
	p = d
	x = U
	y = V
	z = f
c:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
N:
	cw = m.G1
	if cw == 0 {
		goto O
	}
	W = p
	ap = x
	aq = y
	ar = z
P:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	cz = m.G1
	if cz == 0 {
		goto S
	}
	a2 = W
	as = ap
	at = aq
	au = ar
T:
	cA = m.G1
	if cA == 0 {
		goto U
	}
	X = a2
V:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(e == 7) != 0 {
		goto W
	}
X:
	cE = m.G1
	if cE == 0 {
		goto Y
	}
	a3 = X
	a4 = as
	a5 = at
	a6 = au
Z:
	cF = m.G1
	if cF == 0 {
		goto aa
	}
	av = a3
ab:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 8) != 0 {
		goto ac
	}
ad:
	cJ = m.G1
	if cJ == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 20
	bb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	bd = *(*int32)(unsafe.Add(a, uint32(r)+8))
	be = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bc
	aw = bg
	B = bd
	ax = be
	l = bf
	goto g
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = k
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = j
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 20
	m.StepsLeft = b
	return 0
h:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	e = bn
	goto i
j:
	bp = m.G0
	ay = bp - 16
	m.G0 = ay
	o = base.B2i32(c == 0)
	n = ay
	goto k
l:
	if o != 0 {
		p = c
		x = o
		y = B
		z = l
		goto c
	}
	if c&3 != 0 {
		p = c
		x = o
		y = B
		z = l
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&2048 != 0 {
		p = c
		x = o
		y = C
		z = l
		goto c
	}
	s = base.B2i32(C&16415 != 16389)
	D = C
	goto m
n:
	az = br
	goto o
p:
	bs = m.G1
	aA = 0
	if base.B2i32(bs == aA)|base.B2i32(e == aA) != 0 {
		goto af
	}
ag:
	bu = m.G1
	if bu != 0 {
		goto ah
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = bv
ai:
	E = aB
	goto q
af:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		g = c
		h = s
		i = D
		j = l
		k = 0
		goto a
	}
	goto ag
ah:
	aB = D
	goto ai
r:
	if E&31 != 12 {
		W = c
		ap = s
		aq = E
		ar = l
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aD = aC & -2
	F = aD
	Y = aD
	f = aC
	goto s
t:
	G = Y
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 17892528 {
		H = G
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if Z != 0 {
		G = Z
		goto aj
	}
	aa = Z
	goto u
v:
	m.StepsLeft = b - 1
	Fn2371(m, F, 17892528)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bz = m.G1
	if bz == aE {
		g = c
		h = F
		i = aa
		j = f
		k = aE
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aF = c + 20
	aG = f & 1
	if aG != 0 {
		goto ak
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = bC
al:
	d = aH
	ab = aG
	goto A
ak:
	aH = aF
	goto al
B:
	I = 0
	bE = m.G1
	if bE == 2 {
		goto am
	}
	ac = d
	aI = I
	aJ = I
	aK = I
an:
	bN = m.G1
	if bN == 2 {
		goto ao
	}
	ad = I
ap:
	bU = m.G1
	if bU == 0 {
		goto aq
	}
	ae = aI
	af = aK
ar:
	bW = m.G1
	if af != 0 {
		goto as
	}
	aL = 1
at:
	if aL == 0 {
		P = ae
		goto d
	}
	ag = ac
	aM = ae
	aN = aJ
	aO = af
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = m.G1
	if bX == 0 {
		goto av
	}
	u = ag
	K = aM
	ai = aN
	L = aO
aw:
	bY = m.G1
	if bY == 0 {
		goto ax
	}
ay:
	bZ = m.G1
	aQ = 0
	if base.B2i32(bZ == aQ)|base.B2i32(ad == aQ) != 0 {
		goto az
	}
aA:
	b1 = m.G1
	if b1 == 0 {
		goto aB
	}
aC:
	b2 = m.G1
	if b2 == 0 {
		goto aD
	}
	aj = K
	N = ai
	ak = L
aE:
	b3 = m.G1
	if b3 == 0 {
		goto aF
	}
	am = aj
aG:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(ad == 1) != 0 {
		goto aH
	}
aI:
	b6 = m.G1
	if b6 == 0 {
		goto aJ
	}
	aU = am
aK:
	b7 = m.G1
	if b7 == 0 {
		goto aL
	}
	aX = aU
aM:
	P = aX
d:
	ca = m.G1
	if ca == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ck = m.G1
	if ck == 1 {
		g = d
		h = ab
		i = H
		j = f
		k = 2
		goto a
	}
	R = v
	goto C
am:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 16
	bI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	bK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ac = bJ
	aI = bK
	aJ = bM
	aK = bL
	goto an
e:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = a1
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = u
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aZ
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	v = 0
	goto b
ao:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ad = bT
	goto ap
aq:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ac+8))))
	ae = 1
	af = bV & 128
	goto ar
as:
	aL = bW
	goto at
av:
	aP = 0
	t = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if t == 2 {
		P = aP
		goto d
	}
	if t == 0 {
		goto aO
	}
	if t&3 != 0 {
		goto aP
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if ah&2048 != 0 {
		goto aQ
	}
	u = t
	K = aP
	ai = ah
	L = ah&31 - 5
	goto aw
aO:
	v = 1
	goto b
aP:
	v = 1
	goto b
aQ:
	v = 1
	goto b
ax:
	switch L {
	case 0:
		P = K
		goto d
	default:
	case 7:
		goto aC
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2372(m, u, 16819401)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		aY = K
		aZ = ai
		a0 = L
		a1 = 0
		goto e
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	aR = *(*int32)(unsafe.Add(a, uint32(u+16)))
	aS = aR & -2
	aj = aS
	N = aR
	ak = aS
	goto aE
aF:
	O = aj
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 17892528 {
		aU = O
		goto aK
	}
	al = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if al != 0 {
		O = al
		goto aR
	}
	am = al
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn2371(m, ak, 17892528)
	a = m.M
	b = m.StepsLeft
	aT = 1
	b5 = m.G1
	if b5 == aT {
		aY = am
		aZ = N
		a0 = ak
		a1 = aT
		goto e
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	aV = u + 20
	an = 1
	if N&an == 0 {
		goto aS
	}
	ao = aV
aT:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ao+8))))
	b9 = base.B2i32(aW&128 == 0)
	if aW&128 == 0 {
		ag = ao
		aM = an
		aN = N
		aO = b9
		goto au
	}
	aX = an
	goto aM
aS:
	b8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	ao = b8
	goto aT
aN:
	v = P
	goto b
D:
	if R != 0 {
		a2 = d
		as = R
		at = H
		au = f
		goto T
	}
	S = n + 8
	w = n + 12
	goto E
F:
	m.StepsLeft = b - 1
	cn = Fn3677(m, d, w, S)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		g = d
		h = S
		i = w
		j = f
		k = 3
		goto a
	}
	T = cn
	goto G
H:
	if T == 0 {
		a3 = d
		a4 = T
		a5 = w
		a6 = f
		goto Z
	}
	U = n + 8
	V = n + 12
	goto I
J:
	m.StepsLeft = b - 1
	cr = Fn3677(m, d, V, U)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		g = d
		h = U
		i = V
		j = f
		k = 4
		goto a
	}
	goto K
L:
	m.G0 = n + 16
	m.StepsLeft = b
	return d
M:
	m.StepsLeft = b - 1
	Fn2455(m, p)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		g = p
		h = x
		i = y
		j = z
		k = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn2372(m, W, 16819401)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		g = W
		h = ap
		i = aq
		j = ar
		k = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cB = *(*int32)(unsafe.Add(a, _consts[71]))
	X = cB
	goto V
W:
	m.StepsLeft = b - 1
	Fn2345(m, X, 16949865, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		g = X
		h = as
		i = at
		j = au
		k = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cG = *(*int32)(unsafe.Add(a, _consts[72]))
	av = cG
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2345(m, av, 16950161, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		g = av
		h = a4
		i = a5
		j = a6
		k = 8
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3782(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bd, be, bf, bg, bh, w, bi, bj, bk, bl, bm, d, c, aA, aB int32
	var aC, bn, bo, bp, bq, br, bs, bt, f, bu, Z, aa, bv, aD, ab, bw int32
	var ac, ad, aE, bx, g, h, p, by, bz, aF, s, bA, bB, bC, bD, bE int32
	var t, bF, bG, bH, bI, bJ, bK, q, u, aG, aH, aI, aJ, bL, bM, bN int32
	var bO, bP, bQ, bR, aK, bS, aL, bT, bU, aM, aN, aO, bV, bW, aP, bX int32
	var ae, af, ag, x, aQ, bY, bZ, aR, b0, b1, aS, b2, b3, aT, ah, b4 int32
	var b5, b6, b7, b8, b9, ca, v, cb, cc, cd, aU, ce, ai, cf, I, cg int32
	var ch, aV, ci, aj, cj, J, ck, ak, cl, cm, cn, co, cp, K, cq, cr int32
	var cs, ct, y, L, al, am, cu, cv, cw, cx, cy, cz, cA, N, cB, aW int32
	var cC, cD, r, cE, O, cF, aX, aY, an, cG, cH, aZ, cI, ao, cJ, ap int32
	var cK, cL, cM, aq, ar, as, at, cN, cO, cP, cQ, cR, cS, P, cT, cU int32
	var cV, au, cW, av, cX, z, cY, a0, cZ, c0, Q, A, B, c1, c2, c3 int32
	var R, c4, a1, c5, c6, S, T, c7, c8, c9, aw, da, C, D, a2, a3 int32
	var a4, db, a5, dc, dd, U, E, F, de, df, dg, V, dh, a6, di, dj int32
	var W, X, dk, dl, dm, ax, dn, Y, ay, a7, az, a8, a9, do, dp, dq int32
	var ba, bb, dr, bc, e, ds, i, j, k, l, n, o, dt, du, dv, dw int32
	var dx, dy, G, dz, dA, dB int32
	H = 0
	bd = m.G1
	if bd == 2 {
		goto g
	}
	d = l0
	c = l1
	aA = H
	aB = H
	aC = H
h:
	bn = m.G1
	if bn == 2 {
		goto i
	}
	f = H
j:
	bu = m.G1
	if bu == 0 {
		goto k
	}
	Z = aA
	aa = aB
l:
	bv = m.G1
	if bv == 0 {
		goto m
	}
	g = Z
	h = aa
	p = aC
n:
	by = m.G1
	if by == 0 {
		goto o
	}
p:
	bz = m.G1
	aF = 0
	if base.B2i32(bz == aF)|base.B2i32(f == aF) != 0 {
		goto q
	}
	ai = d
r:
	cf = m.G1
	if cf == 0 {
		goto s
	}
	I = ai
t:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	aj = I
v:
	cj = m.G1
	if cj == 0 {
		goto w
	}
	J = aj
x:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	av = J
z:
	cX = m.G1
	if cX == 0 {
		goto A
	}
	z = av
B:
	cY = m.G1
	if cY == 0 {
		goto C
	}
	Q = g
	A = h
	B = p
D:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	R = Q
F:
	c4 = m.G1
	if c4 == 0 {
		goto G
	}
	S = z
	T = c
H:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
	aw = S
J:
	da = m.G1
	if da == 0 {
		goto K
	}
	C = aw
	D = T
	a2 = R
	a3 = A
	a4 = B
L:
	db = m.G1
	if db == 0 {
		goto M
	}
	U = a2
	E = a3
	F = a4
N:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
	V = U
P:
	dh = m.G1
	if dh == 0 {
		goto Q
	}
	W = C
	X = D
R:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
	ax = W
T:
	dn = m.G1
	if dn == 0 {
		goto U
	}
	Y = ax
	ay = X
	a7 = V
	az = E
	a8 = F
V:
	a9 = 0
	do = m.G1
	if base.B2i32(do == a9)|base.B2i32(f == 7) != 0 {
		goto W
	}
	ba = Y
X:
	if ba != 0 {
		goto Y
	}
	bb = -1
Z:
	dr = m.G1
	if dr != 0 {
		goto aa
	}
	bc = bb
ab:
	e = bc
a:
	ds = m.G1
	if ds == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 20
	bh = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	bj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = bi
	c = bm
	aA = bj
	aB = bk
	aC = bl
	goto h
b:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = o
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = n
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 20
	m.StepsLeft = b
	return 0
i:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	f = bt
	goto j
k:
	Z = base.B2i32(d == c)
	aa = 0
	goto l
m:
	if Z != 0 {
		e = aa
		goto a
	}
	aD = 1
	if c == 0 {
		e = aD
		goto a
	}
	if c&3 != 0 {
		e = aD
		goto a
	}
	ab = -1
	if d == 0 {
		e = ab
		goto a
	}
	if d&3 != 0 {
		e = ab
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = 31
	ad = bw & ac
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	bx = base.B2i32(ad != aE&ac)
	if ad != aE&ac {
		e = ab
		goto a
	}
	g = ad - 4
	h = 1
	p = bx
	goto n
o:
	switch g {
	case 0:
		J = d
		goto x
	case 1:
	default:
		Y = d
		ay = c
		a7 = g
		az = h
		a8 = p
		goto V
	case 6:
		I = d
		goto t
	case 10:
		C = d
		D = c
		a2 = g
		a3 = h
		a4 = p
		goto L
	case 11:
		z = d
		goto B
	case 16:
		e = h
		goto a
	}
	goto p
q:
	s = 0
	bA = m.G1
	if bA == 2 {
		goto ad
	}
	q = c
	u = d
	aG = s
	aH = s
	aI = s
	aJ = s
ae:
	bL = m.G1
	if bL == 2 {
		goto af
	}
	aK = s
ag:
	bS = m.G1
	if bS != 0 {
		goto ah
	}
	aL = q + 16
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if bT&32 != 0 {
		goto ai
	}
	aM = aL
aj:
	aN = u + 16
	aO = *(*int32)(unsafe.Add(a, uint32(q+12)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if bV&32 != 0 {
		goto ak
	}
	aP = aN
al:
	bX = *(*int32)(unsafe.Add(a, uint32(u+12)))
	ae = aO
	af = aM
	ag = aP
	x = 1
	aQ = base.B2i32(aO != bX)
am:
	bY = m.G1
	if aQ&base.B2i32(bY == 0) != 0 {
		ah = x
		goto e
	}
	bZ = m.G1
	aR = 0
	if base.B2i32(bZ == aR)|base.B2i32(aK == aR) != 0 {
		goto an
	}
	aS = q
ao:
	b2 = m.G1
	if b2 == 0 {
		goto ap
	}
	aT = x
aq:
	ah = aT
e:
	b4 = m.G1
	if b4 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ce = m.G1
	if ce == 1 {
		i = d
		j = c
		k = g
		l = h
		n = p
		o = 0
		goto b
	}
	ai = aU
	goto r
ad:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 24
	bE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+20))
	q = bF
	u = bG
	aG = bK
	aH = bH
	aI = bI
	aJ = bJ
	goto ae
as:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = ae
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 24
	aU = 0
	goto f
af:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aK = bR
	goto ag
ah:
	ae = aG
	af = aH
	ag = aI
	x = aJ
	aQ = s
	goto am
ai:
	bU = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = bU
	goto aj
ak:
	bW = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = bW
	goto al
an:
	m.StepsLeft = b - 1
	b0 = Fn5993(m, q, u)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto as
	}
	aS = b0
	goto ao
ap:
	if aS == 0 {
		ah = x
		goto e
	}
	m.StepsLeft = b - 1
	b3 = Fn8008(m, af, ag, ae)
	a = m.M
	b = m.StepsLeft
	aT = base.B2i32(b3 != 0)
	goto aq
ar:
	aU = ah
	goto f
s:
	m.StepsLeft = b
	return ai
u:
	m.StepsLeft = b - 1
	ch = Fn1653(m, c, I)
	a = m.M
	b = m.StepsLeft
	aV = 1
	ci = m.G1
	if ci == aV {
		i = I
		j = c
		k = g
		l = h
		n = p
		o = aV
		goto b
	}
	aj = ch
	goto v
w:
	m.StepsLeft = b
	return aj >> 1
y:
	ak = 0
	cl = m.G1
	if cl == 2 {
		goto at
	}
	y = c
	L = J
	al = ak
	am = ak
au:
	cu = m.G1
	if cu == 2 {
		goto av
	}
	N = ak
aw:
	cB = m.G1
	aW = 0
	if base.B2i32(cB == aW)|base.B2i32(N == aW) != 0 {
		goto ax
	}
	r = al
ay:
	cE = m.G1
	if cE != 0 {
		goto az
	}
	O = base.B2i32(r == 2)
aA:
	cF = m.G1
	if cF == 0 {
		goto aB
	}
	an = y
aC:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(N == 1) != 0 {
		goto aD
	}
	ao = an
aE:
	cJ = m.G1
	if cJ == 0 {
		goto aF
	}
	ap = ao
aG:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(N == 2) != 0 {
		goto aH
	}
aI:
	cM = m.G1
	if cM == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cW = m.G1
	if cW == 1 {
		i = J
		j = c
		k = g
		l = h
		n = p
		o = 2
		goto b
	}
	av = au
	goto z
at:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	cr = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(K)+4))
	y = cq
	L = ct
	al = cr
	am = cs
	goto au
d:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = at
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aq
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = as
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 16
	au = 0
	goto c
av:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	N = cA
	goto aw
ax:
	m.StepsLeft = b - 1
	cC = Fn4253(m, y, L)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		aq = y
		ar = al
		as = am
		at = 0
		goto d
	}
	r = cC
	goto ay
az:
	O = am
	goto aA
aB:
	if O != 0 {
		ap = y
		goto aG
	}
	aX = 0
	aY = base.B2i32(r&1 == aX)
	if aY != aX {
		an = aY
		goto aC
	}
	au = r >> 1
	goto c
aD:
	m.StepsLeft = b - 1
	cH = Fn4254(m, r)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cI = m.G1
	if cI == aZ {
		aq = an
		ar = r
		as = O
		at = aZ
		goto d
	}
	ao = cH
	goto aE
aF:
	au = ao
	goto c
aH:
	m.StepsLeft = b - 1
	Fn1830(m, ap, L, 16836136)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aq = ap
		ar = r
		as = O
		at = 2
		goto d
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b
	return av
C:
	a0 = 12
	cZ = *(*int32)(unsafe.Add(a, uint32(c+a0)))
	c0 = *(*int32)(unsafe.Add(a, uint32(z+a0)))
	Q = c0
	A = 1
	B = cZ
	goto D
E:
	m.StepsLeft = b - 1
	c2 = Fn3782(m, Q, B)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		i = z
		j = c
		k = Q
		l = A
		n = B
		o = 3
		goto b
	}
	R = c2
	goto F
G:
	if R != 0 {
		e = A
		goto a
	}
	a1 = 16
	c5 = *(*int32)(unsafe.Add(a, uint32(c+a1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(z+a1)))
	S = c6
	T = c5
	goto H
I:
	m.StepsLeft = b - 1
	c8 = Fn3782(m, S, T)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		i = S
		j = T
		k = R
		l = A
		n = B
		o = 4
		goto b
	}
	aw = c8
	goto J
K:
	m.StepsLeft = b
	return base.B2i32(aw != 0)
M:
	a5 = 12
	dc = *(*int32)(unsafe.Add(a, uint32(D+a5)))
	dd = *(*int32)(unsafe.Add(a, uint32(C+a5)))
	U = dd
	E = 1
	F = dc
	goto N
O:
	m.StepsLeft = b - 1
	df = Fn3782(m, U, F)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = C
		j = D
		k = U
		l = E
		n = F
		o = 5
		goto b
	}
	V = df
	goto P
Q:
	if V != 0 {
		e = E
		goto a
	}
	a6 = 16
	di = *(*int32)(unsafe.Add(a, uint32(D+a6)))
	dj = *(*int32)(unsafe.Add(a, uint32(C+a6)))
	W = dj
	X = di
	goto R
S:
	m.StepsLeft = b - 1
	dl = Fn3782(m, W, X)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = W
		j = X
		k = V
		l = E
		n = F
		o = 6
		goto b
	}
	ax = dl
	goto T
U:
	m.StepsLeft = b
	return base.B2i32(ax != 0)
W:
	m.StepsLeft = b - 1
	dp = Fn5331(m, Y, ay)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		i = Y
		j = ay
		k = a7
		l = az
		n = a8
		o = 7
		goto b
	}
	ba = dp
	goto X
Y:
	bb = a9
	goto Z
aa:
	bc = az
	goto ab
ac:
	m.StepsLeft = b
	return e
}
func Fn3898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ah, ai, aj, ak, al, d, am, an, ao, ap, aq, ar, as, at, au int32
	var g, q, r, h, k, D, E, F, G, av, aw, ax, ay, az, aA, aB int32
	var s, aC, aD, H, i, t, aE, aF, u, v, o, f, w, aG, I, aH int32
	var aI, c, aJ, aK, J, K, L, aL, aM, N, O, P, x, y, aN, aO int32
	var Q, aP, R, aQ, l, z, aR, p, A, aS, S, T, U, B, V, W int32
	var C, aT, aU, aV, aW, X, Y, Z, aa, ab, aX, n, ac, ad, ae, af int32
	var aY, aZ, a0, a1, a2, a3, e, a4, a5, a6 int32
	var ag int64
	j = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	g = l0
	q = l1
	r = l2
	h = l3
	k = l4
	D = j
	E = j
	F = j
	G = j
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	s = j
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	v = D
	o = E
	f = F
	w = G
i:
	aG = m.G1
	I = 0
	if base.B2i32(aG == I)|base.B2i32(s == I) != 0 {
		goto j
	}
	c = v
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	x = h
	y = o
m:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(s == 1) != 0 {
		goto n
	}
	R = g
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 36
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+24))
	as = *(*int32)(unsafe.Add(a, uint32(d)+28))
	at = *(*int32)(unsafe.Add(a, uint32(d)+32))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = am
	q = au
	r = an
	h = ao
	k = ap
	D = aq
	E = ar
	F = as
	G = at
	goto e
c:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = af
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 36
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
	s = aB
	goto g
h:
	aD = m.G0
	H = 16
	i = aD - H
	m.G0 = i
	t = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = i
	if aE&H != 0 {
		goto q
	}
	u = t
r:
	v = u
	o = u + 44
	f = i
	w = t
	goto i
q:
	aF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	u = aF
	goto r
j:
	m.StepsLeft = b - 1
	aH = Fn3771(m, o, 36)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		ac = h
		ad = v
		ae = o
		af = 0
		goto c
	}
	c = aH
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	aK = *(*int32)(unsafe.Add(a, uint32(g+8)))
	J = aK + 68
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	ag = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c+24))) = ag
	*(*int64)(unsafe.Add(a, uint32(c+16))) = ag
	*(*int32)(unsafe.Add(a, uint32(c+12))) = K
	L = c + 32
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aM = aL & 192
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aM)
	if h != 0 {
		goto s
	}
	N = c
t:
	if k != 0 {
		goto u
	}
	O = c
v:
	if h != 0 {
		goto w
	}
	P = k
x:
	x = P
	y = N
	goto m
s:
	N = h
	goto t
u:
	O = k
	goto v
w:
	P = O
	goto x
n:
	m.StepsLeft = b - 1
	aO = Fn3876(m, g, f, r, y, x)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aP = m.G1
	if aP == Q {
		ac = x
		ad = c
		ae = y
		af = Q
		goto c
	}
	R = aO
	goto o
p:
	if R == 0 {
		n = w
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if l == 0 {
		goto a
	}
	z = l
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	p = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if aR&-2 == 2 {
		goto z
	}
	if p != 0 {
		z = p
		goto y
	}
a:
	aW = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aW == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(X+4))) = c
	*(*int32)(unsafe.Add(a, uint32(c+8))) = X
	Y = 1
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Z == 0 {
		n = Y
		goto b
	}
	aa = q + 12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = Z
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(aX+8))) = ab
	n = Y
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return n
z:
	if p != 0 {
		goto B
	}
C:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if T&-2 != 2 {
		goto D
	}
	W = T
	C = l
E:
	if W != 2 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if aT != 23 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C+24)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if c != aV {
		goto a
	}
	n = 1
	goto b
B:
	A = p
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if aS&-2 == 2 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if S != 0 {
		A = S
		goto F
	}
	goto C
D:
	U = l
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if V&-2 != 2 {
		U = B
		goto G
	}
	W = V
	C = B
	goto E
A:
	n = 2
	goto b
}
func Fn3932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, ak, al, am, an, ao, h, ap, aq, ar, as, at, au, av, i, c int32
	var l, Q, R, S, r, aw, ax, ay, az, aA, aB, aC, p, aD, aE, T int32
	var aF, U, aG, F, b, j, aH, V, aI, aJ, G, aK, H, aL, I, W int32
	var X, aM, s, J, aN, aO, Y, aP, Z, aa, e, ab, aQ, ac, ad, ae int32
	var q, f, K, aR, af, aS, aT, t, u, v, w, x, aU, aV, aW, aX int32
	var ag, ah, ai, g, n, L, aY, aZ, a0, N, O, P, aj, a1, a2, a3 int32
	var a4, y, z, A, B, C, D, E, a5, a6, a7, a8, a9, ba, k, bb int32
	var bc, bd int32
	_, _ = aV, a2
	o = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	i = l0
	c = l1
	l = l2
	Q = o
	R = o
	S = o
	r = o
e:
	aw = m.G1
	if aw == 2 {
		goto f
	}
	p = o
g:
	aD = m.G1
	if aD == 0 {
		goto h
	}
	F = Q
	b = R
	j = S
i:
	aH = m.G1
	V = 0
	if base.B2i32(aH == V)|base.B2i32(p == V) != 0 {
		goto j
	}
	G = F
k:
	aK = m.G1
	if aK != 0 {
		goto l
	}
	H = base.B2i32(G == 0)
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	s = H
	J = r
o:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
	Z = i
q:
	aa = Z
	e = s
	ab = J
r:
	aQ = m.G1
	if aQ == 0 {
		goto s
	}
	t = aa
	u = l
	v = e
	w = j
	x = ab
t:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(p == 2) != 0 {
		goto u
	}
v:
	aX = m.G1
	if aX == 0 {
		goto w
	}
	N = t
	O = c
	P = u
	aj = v
x:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(p == 3) != 0 {
		goto y
	}
z:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 28
	ao = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int32)(unsafe.Add(a, uint32(h)+16))
	at = *(*int32)(unsafe.Add(a, uint32(h)+20))
	au = *(*int32)(unsafe.Add(a, uint32(h)+24))
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = ap
	c = av
	l = aq
	Q = ar
	R = as
	S = at
	r = au
	goto e
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = E
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = D
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 28
	m.StepsLeft = d
	return 0
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	p = aC
	goto g
h:
	aE = m.G0
	T = aE - 16
	m.G0 = T
	aF = *(*int32)(unsafe.Add(a, uint32(l+12)))
	U = aF + 4
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	F = U
	b = T
	j = aG
	goto i
j:
	m.StepsLeft = d - 1
	aI = Fn5818(m, j, i, b)
	a = m.M
	d = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		y = i
		z = c
		A = l
		B = F
		C = j
		D = r
		E = 0
		goto a
	}
	G = aI
	goto k
l:
	H = G
	goto m
n:
	if H == 0 {
		goto B
	}
	X = r
C:
	aM = *(*int32)(unsafe.Add(a, uint32(j+12)))
	s = aM
	J = X
	goto o
B:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	W = base.B2i32(0 <= I)
	if 0 <= I {
		aa = i
		e = I
		ab = W
		goto r
	}
	X = W
	goto C
p:
	m.StepsLeft = d - 1
	aO = Fn5821(m, j, i, s)
	a = m.M
	d = m.StepsLeft
	Y = 1
	aP = m.G1
	if aP == Y {
		y = i
		z = c
		A = l
		B = s
		C = j
		D = J
		E = Y
		goto a
	}
	Z = aO
	goto q
s:
	if uint32(e) < 128 {
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(e)
	ac = int32(uint32(e) >> 8)
	if uint32(e) < 16384 {
		q = ac
		f = 1
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(ac)
	ad = int32(uint32(e) >> 16)
	if uint32(e) < 2097152 {
		q = ad
		f = 2
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ad)
	ae = int32(uint32(e) >> 24)
	if uint32(e) < 268435456 {
		q = ae
		f = 3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(ae)
	q = 0
	f = 4
b:
	K = 1
	aR = (q<<(uint(K)%32) | K) << (uint(f) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b-f+10))) = uint8(aR)
	af = l + 12
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	t = 0
	u = af
	v = f + K
	w = aT
	x = b + (f ^ -1) + 11
	goto t
D:
	q = e
	f = 0
	goto b
u:
	m.StepsLeft = d - 1
	aV = Fn5919(m, w, x, v)
	a = m.M
	d = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		y = t
		z = c
		A = u
		B = v
		C = w
		D = x
		E = 2
		goto a
	}
	goto v
w:
	if uint32(c) < 128 {
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(c)
	ag = int32(uint32(c) >> 8)
	if uint32(c) < 16384 {
		goto F
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(ag)
	ah = int32(uint32(c) >> 16)
	if uint32(c) < 2097152 {
		goto G
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(ah)
	ai = int32(uint32(c) >> 24)
	if uint32(c) < 268435456 {
		goto H
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ai)
	g = 4
	n = 0
c:
	L = 1
	aY = (n<<(uint(L)%32) | L) << (uint(g) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b-g+15))) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	N = g + L
	O = a0
	P = b + (g ^ -1) + 16
	aj = n
	goto x
E:
	g = t
	n = c
	goto c
F:
	g = 1
	n = ag
	goto c
G:
	g = 2
	n = ah
	goto c
H:
	g = 3
	n = ai
	goto c
y:
	m.StepsLeft = d - 1
	a2 = Fn5919(m, O, P, N)
	a = m.M
	d = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		y = N
		z = O
		A = P
		B = aj
		C = w
		D = x
		E = 3
		goto a
	}
	goto z
A:
	m.G0 = b + 16
	m.StepsLeft = d
	return 0
}
func Fn4181(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, by, bz, bA, bB, bC, j, bD, bE, bF, bG, k, w, aK, aL, bH int32
	var bI, bJ, bK, bL, bM, bN, f, bO, bP, aM, d, F, bQ, ak, aN, al int32
	var bR, aO, aP, bS, bT, e, bU, bV, z, G, bW, aQ, bX, bY, x, bZ int32
	var b0, b1, aR, aS, H, I, aT, J, A, b2, K, b3, b4, b5, b6, B int32
	var aU, b7, L, b8, b9, ca, cb, cc, N, cd, ce, cf, aV, aW, aX, cg int32
	var ch, ci, cj, ck, cl, cm, am, cn, co, an, aY, cp, O, P, ao, cq int32
	var aZ, cr, cs, g, ct, ap, cu, cv, cw, a0, cx, cy, a1, a2, a3, cz int32
	var cA, cB, cC, cD, cE, Q, cF, cG, cH, a4, cI, aq, cJ, a5, cK, a6 int32
	var a7, R, S, T, cL, U, cM, cN, cO, cP, cQ, V, cR, cS, cT, a8 int32
	var a9, ba, cU, cV, cW, cX, cY, cZ, c0, ar, c1, c2, as, bb, c3, W int32
	var X, at, c4, bc, c5, c6, h, c7, au, c8, c9, da, bd, db, dc, be int32
	var bf, bg, dd, de, df, dg, dh, di, Y, dj, dk, dl, bh, dm, av, dn int32
	var Z, aw, ax, do, aa, dp, dq, dr, ds, dt, ab, du, dv, dw, bi, bj int32
	var bk, dx, dy, dz, dA, dB, dC, dD, ay, dE, dF, az, bl, dG, ac, ad int32
	var aA, dH, bm, dI, dJ, i, dK, aB, dL, dM, dN, bn, dO, dP, bo, bp int32
	var bq, dQ, dR, dS, dT, dU, dV, ae, dW, dX, dY, br, dZ, bs, aC, d0 int32
	var l, n, o, p, d1, d2, d3, d4, d5, d6, q, d7, d8, d9 int32
	var aD, ea, eb, ec, C, y, r, ed, s, ee, c, bt, bu, bv, ef, bw float64
	var eg, aE, af, eh, D, ei, aF, ej, bx, ag, ah, E, ek, aG, aH, aI float64
	var ai, el, aJ, t, u, v float64
	aj = 0
	aD = float64(0)
	by = m.G1
	if by == 2 {
		goto n
	}
	k = l0
	w = l1
	aK = aj
	aL = aj
	C = aD
	y = aD
	r = aD
o:
	bH = m.G1
	if bH == 2 {
		goto p
	}
	f = aj
q:
	bO = m.G1
	if bO == 0 {
		goto r
	}
	d = aK
	F = aL
s:
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
	al = F
u:
	bR = m.G1
	aO = 0
	if base.B2i32(bR == aO)|base.B2i32(f == aO) != 0 {
		goto v
	}
w:
	bT = m.G1
	if bT == 0 {
		goto x
	}
	e = al
y:
	bU = m.G1
	if bU == 0 {
		goto z
	}
	z = k
	G = w
A:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	s = C
C:
	bY = m.G1
	if bY != 0 {
		goto D
	}
	x = d + 8
E:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	c = y
G:
	b1 = m.G1
	if b1 == 0 {
		goto H
	}
	aT = z
	J = x
	A = e
	aE = s
	af = c
I:
	b2 = m.G1
	if b2 != 0 {
		goto J
	}
	K = d + 12
K:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
	D = aE
M:
	b5 = m.G1
	b6 = m.G1
	if b6 != 0 {
		goto N
	}
	B = base.F64_ne(D, float64(0))
O:
	if B != 0 {
		goto P
	}
	aU = 1
Q:
	if aU != 0 {
		goto R
	}
	a5 = B
S:
	cK = m.G1
	if cK != 0 {
		goto T
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	ej = Fn8144(m, D)
	a = m.M
	b = m.StepsLeft
	a7 = a6
	bx = base.F64_add(base.F64_mul(base.F64_convert_i32_u(a6), float64(0.6931471805599453)), ej)
U:
	R = a7
	S = J
	T = A
	ag = af
	ah = r
	E = bx
e:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
	av = R
W:
	dn = m.G1
	if dn == 0 {
		aC = av
		goto f
	}
	Z = av
	aw = S
	ax = T
	aH = E
	aI = ag
	ai = ah
g:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
	bs = Z
Y:
	aC = bs
f:
	d0 = m.G1
	if d0 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 40
	bC = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	ea = *(*float64)(unsafe.Add(a, uint32(j)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+20))
	eb = *(*float64)(unsafe.Add(a, uint32(j)+24))
	ec = *(*float64)(unsafe.Add(a, uint32(j)+32))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = bD
	w = bG
	aK = bE
	aL = bF
	C = ea
	y = eb
	r = ec
	goto o
a:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = p
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = o
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = u
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = v
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 40
	m.StepsLeft = b
	return 0
p:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	f = bN
	goto q
r:
	bP = m.G0
	aM = bP - 16
	m.G0 = aM
	d = aM
	F = base.B2i32(k <= 0)
	goto s
t:
	if F != 0 {
		aN = F
		goto aa
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	switch k - 1 {
	case 0:
		aT = k
		J = w
		A = ak
		aE = C
		af = y
		goto I
	case 1:
		e = ak
		goto y
	default:
		aN = ak
	}
aa:
	al = aN
	goto u
v:
	aP = 1
	m.StepsLeft = b - 1
	Fn6954(m, k, aP, 2)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == aP {
		l = k
		n = w
		o = al
		t = C
		u = y
		v = r
		p = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bV = *(*int32)(unsafe.Add(a, uint32(w+4)))
	z = bV
	G = d + 12
	goto A
B:
	m.StepsLeft = b - 1
	ed = Fn4182(m, e, G)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	bX = m.G1
	if bX == aQ {
		l = z
		n = G
		o = e
		t = C
		u = y
		v = r
		p = aQ
		goto a
	}
	s = ed
	goto C
D:
	x = G
	goto E
F:
	m.StepsLeft = b - 1
	ee = Fn4182(m, z, x)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		l = z
		n = x
		o = e
		t = s
		u = y
		v = r
		p = 2
		goto a
	}
	c = ee
	goto G
H:
	if base.F64_eq(s, float64(0)) != 0 {
		goto ab
	}
	bu = math.Float64frombits(uint64(0x8000000000000000))
	aS = base.F64_eq(c, float64(0))
	if aS != 0 {
		Z = aS
		aw = x
		ax = e
		aH = s
		aI = c
		ai = bu
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	bv = Fn8147(m, s)
	a = m.M
	b = m.StepsLeft
	if H|I != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	eg = Fn8147(m, c)
	a = m.M
	b = m.StepsLeft
	R = H
	S = I
	T = e
	ag = c
	ah = bu
	E = base.F64_div(bv, eg)
	goto e
ab:
	aR = base.F64_ne(c, float64(0))
	if aR != 0 {
		goto ad
	}
	bt = math.Float64frombits(uint64(0x7ff8000000000000))
ae:
	Z = aR
	aw = x
	ax = e
	aH = s
	aI = c
	ai = bt
	goto g
ad:
	bt = math.Float64frombits(uint64(0xfff0000000000000))
	goto ae
ac:
	m.StepsLeft = b - 1
	ef = Fn8147(m, c)
	a = m.M
	b = m.StepsLeft
	bw = base.F64_convert_i32_u(H)
	R = H
	S = I
	T = e
	ag = c
	ah = bw
	E = base.F64_div(base.F64_add(bv, base.F64_convert_i32_u(I)), base.F64_add(ef, bw))
	goto e
J:
	K = aT
	goto K
L:
	m.StepsLeft = b - 1
	eh = Fn4182(m, A, K)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		l = K
		n = J
		o = A
		t = aE
		u = af
		v = r
		p = 3
		goto a
	}
	D = eh
	goto M
N:
	B = K
	goto O
P:
	aU = b5
	goto Q
R:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 4) != 0 {
		goto af
	}
	aq = B
ag:
	cJ = m.G1
	if cJ == 0 {
		aC = aq
		goto f
	}
	a5 = aq
	goto S
af:
	L = 0
	b8 = m.G1
	if b8 == 2 {
		goto ah
	}
	aF = math.Float64frombits(uint64(0xfff0000000000000))
	aV = L
	aW = L
	aX = L
ai:
	cg = m.G1
	if cg == 2 {
		goto aj
	}
	am = L
ak:
	cn = m.G1
	if cn == 0 {
		goto al
	}
	O = aV
	P = aW
	ao = aX
am:
	cq = m.G1
	aZ = 0
	if base.B2i32(cq == aZ)|base.B2i32(am == aZ) != 0 {
		goto an
	}
	g = O
ao:
	ct = m.G1
	if ct == 0 {
		goto ap
	}
	ap = P
aq:
	cu = m.G1
	if cu == 0 {
		goto ar
	}
as:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(am == 1) != 0 {
		goto at
	}
b:
	cy = m.G1
	if cy == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cI = m.G1
	if cI == 1 {
		l = B
		n = J
		o = A
		t = D
		u = af
		v = r
		p = 4
		goto a
	}
	aq = a4
	goto ag
ah:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 20
	cc = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cc)))
	ei = *(*float64)(unsafe.Add(a, uint32(N)))
	cd = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(N)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(N)+8))
	aF = ei
	aV = cf
	aW = cd
	aX = ce
	goto ai
i:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = a3
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*float64)(unsafe.Add(a, uint32(Q))) = aF
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = ao
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
	a4 = 0
	goto h
aj:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	am = cm
	goto ak
al:
	co = m.G0
	an = co - 16
	m.G0 = an
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aY
	cp = *(*int32)(unsafe.Add(a, _consts[73]))
	O = aY
	P = cp
	ao = an
	goto am
an:
	m.StepsLeft = b - 1
	cr = Fn2814(m, O, P, 4, 20)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		a1 = O
		a2 = P
		a3 = 0
		goto i
	}
	g = cr
	goto ao
ap:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = aF
	ap = base.B2i32(g == 0)
	goto aq
ar:
	if ap != 0 {
		goto b
	}
	if g&3 != 0 {
		goto b
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cv&8 != 0 {
		goto b
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn6784(m, g)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cx = m.G1
	if cx == a0 {
		a1 = g
		a2 = ap
		a3 = a0
		goto i
	}
	goto b
au:
	m.G0 = ao + 16
	a4 = g
	goto h
T:
	a7 = a5
	bx = D
	goto U
V:
	U = 0
	cM = m.G1
	if cM == 2 {
		goto av
	}
	aG = E
	a8 = U
	a9 = U
	ba = U
aw:
	cU = m.G1
	if cU == 2 {
		goto ax
	}
	ar = U
ay:
	c1 = m.G1
	if c1 == 0 {
		goto az
	}
	W = a8
	X = a9
	at = ba
aA:
	c4 = m.G1
	bc = 0
	if base.B2i32(c4 == bc)|base.B2i32(ar == bc) != 0 {
		goto aB
	}
	h = W
aC:
	c7 = m.G1
	if c7 == 0 {
		goto aD
	}
	au = X
aE:
	c8 = m.G1
	if c8 == 0 {
		goto aF
	}
aG:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(ar == 1) != 0 {
		goto aH
	}
c:
	dc = m.G1
	if dc == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dm = m.G1
	if dm == 1 {
		l = R
		n = S
		o = T
		t = E
		u = ag
		v = ah
		p = 5
		goto a
	}
	av = bh
	goto W
av:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 20
	cQ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cQ)))
	ek = *(*float64)(unsafe.Add(a, uint32(V)))
	cR = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(V)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aG = ek
	a8 = cT
	a9 = cR
	ba = cS
	goto aw
k:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bg
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*float64)(unsafe.Add(a, uint32(Y))) = aG
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = at
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 20
	bh = 0
	goto j
ax:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ar = c0
	goto ay
az:
	c2 = m.G0
	as = c2 - 16
	m.G0 = as
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bb
	c3 = *(*int32)(unsafe.Add(a, _consts[73]))
	W = bb
	X = c3
	at = as
	goto aA
aB:
	m.StepsLeft = b - 1
	c5 = Fn2814(m, W, X, 4, 20)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		be = W
		bf = X
		bg = 0
		goto k
	}
	h = c5
	goto aC
aD:
	*(*float64)(unsafe.Add(a, uint32(h+12))) = aG
	au = base.B2i32(h == 0)
	goto aE
aF:
	if au != 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if c9&8 != 0 {
		goto c
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn6784(m, h)
	a = m.M
	b = m.StepsLeft
	bd = 1
	db = m.G1
	if db == bd {
		be = h
		bf = au
		bg = bd
		goto k
	}
	goto c
aI:
	m.G0 = at + 16
	bh = h
	goto j
X:
	aa = 0
	dp = m.G1
	if dp == 2 {
		goto aJ
	}
	aJ = ai
	bi = aa
	bj = aa
	bk = aa
aK:
	dx = m.G1
	if dx == 2 {
		goto aL
	}
	ay = aa
aM:
	dE = m.G1
	if dE == 0 {
		goto aN
	}
	ac = bi
	ad = bj
	aA = bk
aO:
	dH = m.G1
	bm = 0
	if base.B2i32(dH == bm)|base.B2i32(ay == bm) != 0 {
		goto aP
	}
	i = ac
aQ:
	dK = m.G1
	if dK == 0 {
		goto aR
	}
	aB = ad
aS:
	dL = m.G1
	if dL == 0 {
		goto aT
	}
aU:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(ay == 1) != 0 {
		goto aV
	}
d:
	dP = m.G1
	if dP == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dZ = m.G1
	if dZ == 1 {
		l = Z
		n = aw
		o = ax
		t = aH
		u = aI
		v = ai
		p = 6
		goto a
	}
	bs = br
	goto Y
aJ:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 20
	dt = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dt)))
	el = *(*float64)(unsafe.Add(a, uint32(ab)))
	du = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	aJ = el
	bi = dw
	bj = du
	bk = dv
	goto aK
m:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bq
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*float64)(unsafe.Add(a, uint32(ae))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aA
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 20
	br = 0
	goto l
aL:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	ay = dD
	goto aM
aN:
	dF = m.G0
	az = dF - 16
	m.G0 = az
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bl
	dG = *(*int32)(unsafe.Add(a, _consts[73]))
	ac = bl
	ad = dG
	aA = az
	goto aO
aP:
	m.StepsLeft = b - 1
	dI = Fn2814(m, ac, ad, 4, 20)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		bo = ac
		bp = ad
		bq = 0
		goto m
	}
	i = dI
	goto aQ
aR:
	*(*float64)(unsafe.Add(a, uint32(i+12))) = aJ
	aB = base.B2i32(i == 0)
	goto aS
aT:
	if aB != 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if dM&8 != 0 {
		goto d
	}
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn6784(m, i)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dO = m.G1
	if dO == bn {
		bo = i
		bp = aB
		bq = bn
		goto m
	}
	goto d
aW:
	m.G0 = aA + 16
	br = i
	goto l
Z:
	m.G0 = d + 16
	m.StepsLeft = b
	return aC
}
func Fn4551(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, cO, cP, cQ, cR, cS, k, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var bC, d, g, H, D, h, E, l, z, c2, c3, c4, c5, c6, c7, c8 int32
	var i, c9, P, da, bD, bE, aY, db, bF, ag, dc, dd, de, df, dg, ah int32
	var dh, di, dj, dk, e, bG, bH, ai, dl, dm, dn, do, dp, dq, dr, I int32
	var ds, dt, bI, du, Q, J, dv, bJ, dw, bK, dx, dy, K, dz, bL, dA int32
	var aZ, bM, a0, aj, dB, dC, bN, dD, ak, dE, al, a1, dF, dG, dH, R int32
	var S, dI, dJ, dK, am, dL, dM, dN, dO, bO, bP, bQ, dP, dQ, a2, dR int32
	var dS, dT, T, U, V, W, dU, dV, dW, dX, dY, dZ, an, d0, d1, d2 int32
	var bR, d3, a3, d4, X, d5, bS, d6, d7, d8, d9, ea, bT, eb, ec, ao int32
	var bU, ed, a4, ee, ef, eg, eh, ei, ej, ek, el, bV, em, en, a5, eo int32
	var bW, ep, eq, a6, er, es, et, eu, ev, ew, bX, ex, ey, ez, bY, bZ int32
	var eA, n, eB, eC, eD, F, eE, ap, aq, eF, b0, a7, Y, f, c, eG int32
	var b1, eH, eI, eJ, eK, eL, a8, eM, eN, eO, ar, a9, as, eP, eQ, eR int32
	var eS, eT, eU, eV, ba, eW, b2, eX, eY, at, eZ, b3, e0, e1, b4, b5 int32
	var e2, e3, e4, e5, e6, e7, bb, e8, e9, fa, b6, fb, A, fc, L, fd int32
	var fe, ff, fg, fh, Z, fi, fj, fk, fl, fm, b7, b8, b9, bc, au, fn int32
	var fo, fp, fq, fr, fs, ft, av, fu, fv, ca, fw, fx, aa, aw, ax, fy int32
	var cb, fz, cc, fA, fB, bd, fC, ay, fD, cd, az, fE, fF, ce, fG, ab int32
	var fH, cf, cg, be, bf, fI, fJ, fK, ch, fL, ci, fM, bg, bh, bi, bj int32
	var fN, fO, fP, fQ, fR, fS, ac, fT, fU, fV, cj, fW, B, fX, aA, fY int32
	var ck, C, bk, bl, fZ, bm, f0, f1, f2, f3, f4, ad, f5, f6, f7, f8 int32
	var f9, aB, N, aC, cl, cm, ga, gb, gc, gd, ge, gf, gg, cn, gh, gi int32
	var bn, bo, gj, bp, G, co, gk, gl, bq, gm, aD, gn, gp, gq, cp, gr int32
	var aE, gs, cq, br, gt, gu, gv, gw, gx, gy, gz, ae, gA, gB, gC, cr int32
	var gD, j, gE, aF, gF, aG, af, gG, gH, gI, gJ, gK, gL, bs, gM, gN int32
	var gO, aH, bt, aI, gP, gQ, gR, gS, gT, gU, gV, bu, gW, cs, gX, gY int32
	var aJ, gZ, ct, g0, g1, cu, cv, g2, g3, g4, g5, g6, g7, bv, g8, g9 int32
	var ha, cw, hb, aK, hc, hd, he, cx, cy, bw, hf, cz, aL, hg, bx, cA int32
	var cB, aM, O, cC, cD, cE, cF, by, bz, bA, hh, cG, hi, hj, hk, hl int32
	var hm, cH, hn, ho, aN, cI, hp, hq, hr, hs, ht, hu, hv, cJ, hw, hx int32
	var aO, aP, hy, cK, hz, hA, cL, hB, hC, hD, hE, hF, hG, hH, cM, hI int32
	var hJ, hK, cN, hL, bB, hM, aQ, aR, aS, aT, aU, aV, aW, aX, hN, hO int32
	var hP, o, p, q, r, s, t, u, v, w, hQ, hR, hS, hT, hU, hV int32
	var x, hW, hX, hY int32
	y = 0
	cO = m.G1
	if cO == 2 {
		goto s
	}
	bC = l0
	d = l1
	g = y
	H = y
	D = y
	h = y
	E = y
	l = y
	z = y
t:
	c2 = m.G1
	if c2 == 2 {
		goto u
	}
	i = y
v:
	c9 = m.G1
	if c9 != 0 {
		goto w
	}
	P = base.B2i32(d == 0)
x:
	da = m.G1
	if da == 0 {
		goto y
	}
	aY = P
z:
	db = m.G1
	bF = 0
	if base.B2i32(db == bF)|base.B2i32(i == bF) != 0 {
		goto A
	}
	a3 = aY
B:
	d4 = m.G1
	if d4 != 0 {
		goto C
	}
	X = d + 16
D:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(i == 1) != 0 {
		goto E
	}
	n = E
F:
	eB = m.G1
	if eB == 0 {
		goto G
	}
	Y = a3
	f = X
	c = D
H:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
	A = z
J:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
	B = l
L:
	fX = m.G1
	if fX != 0 {
		goto M
	}
	aA = base.B2i32(uint32(c) <= uint32(f))
N:
	fY = m.G1
	if fY == 0 {
		goto O
	}
	ck = aA
P:
	C = ck
	bk = g
	bl = h
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
	j = bk
S:
	gE = m.G1
	if gE != 0 {
		goto T
	}
	aF = base.B2i32(uint32(j) <= uint32(C))
U:
	gF = m.G1
	if gF == 0 {
		goto V
	}
	aG = C
	af = aF
W:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(i == 5) != 0 {
		goto X
	}
	aK = aG
Y:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(i == 6) != 0 {
		goto Z
	}
	cx = aK
aa:
	cy = cx
	bw = af
ab:
	hf = m.G1
	if hf == 0 {
		goto ac
	}
	cD = cy
	cE = j
	cF = bw
ad:
	by = cD
	bz = cE
	bA = cF
ae:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(i == 7) != 0 {
		goto af
	}
	bB = by
ag:
	hM = m.G1
	if hM == 0 {
		goto ah
	}
	aQ = bB
	aR = bz
	aS = f
	aT = c
	aU = bA
	aV = n
	aW = B
	aX = A
c:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(i == 8) != 0 {
		goto ai
	}
aj:
	hP = m.G1
	if hP == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 36
	cS = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	cU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(k)+24))
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+28))
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+32))
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bC = cT
	d = c1
	g = cU
	H = cV
	D = cW
	h = cX
	E = cY
	l = cZ
	z = c0
	goto t
a:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = w
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = v
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 36
	m.StepsLeft = b
	return 0
u:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	i = c8
	goto v
w:
	P = bC
	goto x
y:
	if P != 0 {
		aQ = P
		aR = g
		aS = H
		aT = D
		aU = h
		aV = E
		aW = l
		aX = z
		goto c
	}
	if d&3 != 0 {
		aQ = P
		aR = g
		aS = H
		aT = D
		aU = h
		aV = E
		aW = l
		aX = z
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	bE = base.B2i32(bD&31 != 5)
	if bD&31 != 5 {
		aQ = bE
		aR = g
		aS = H
		aT = D
		aU = h
		aV = E
		aW = l
		aX = z
		goto c
	}
	aY = bE
	goto z
A:
	ag = 0
	dc = m.G1
	if dc == 2 {
		goto al
	}
	e = d
	bG = ag
	bH = ag
	ai = ag
am:
	dl = m.G1
	if dl == 2 {
		goto an
	}
	I = ag
ao:
	ds = m.G1
	if ds == 0 {
		goto ap
	}
	Q = bG
	J = bH
aq:
	dv = m.G1
	if Q != 0 {
		goto ar
	}
	bJ = 1
as:
	if bJ != 0 {
		goto at
	}
	a0 = Q
	aj = ai
au:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(I == 1) != 0 {
		goto av
	}
	ak = a0
aw:
	dE = m.G1
	if dE == 0 {
		goto ax
	}
	al = ak
	a1 = aj
e:
	dF = m.G1
	if dF == 0 {
		goto ay
	}
	R = al
	S = a1
az:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(I == 2) != 0 {
		goto aA
	}
	am = e
aB:
	dL = m.G1
	if dL == 0 {
		goto aC
	}
aD:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(I == 3) != 0 {
		goto aE
	}
aF:
	dO = m.G1
	if dO == 0 {
		goto aG
	}
	bO = am
	bP = R
	bQ = S
aH:
	dP = m.G1
	if dP == 0 {
		goto aI
	}
	a2 = bO
aJ:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(I == 4) != 0 {
		goto aK
	}
aL:
	dT = m.G1
	if dT == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d3 = m.G1
	if d3 == 1 {
		o = aY
		p = g
		q = H
		r = D
		s = h
		t = E
		u = l
		v = z
		w = 0
		goto a
	}
	a3 = bR
	goto B
al:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 16
	dg = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(ah)))
	di = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	e = dh
	bG = dk
	bH = di
	ai = dj
	goto am
b:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = W
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(an))) = T
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = V
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	bR = 0
	goto f
an:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	I = dr
	goto ao
ap:
	dt = m.G0
	bI = dt - 16
	m.G0 = bI
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = base.B2i32(uint32(du&532676608) < 12582912)
	J = bI
	goto aq
ar:
	bJ = dv
	goto as
at:
	dw = m.G1
	bK = 0
	if base.B2i32(dw == bK)|base.B2i32(I == bK) != 0 {
		goto aN
	}
	K = Q
aO:
	dz = m.G1
	if dz == 0 {
		goto aP
	}
	bM = ai
aQ:
	a0 = K
	aj = bM
	goto au
aN:
	m.StepsLeft = b - 1
	dx = Fn2637(m, e)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		T = e
		U = Q
		V = ai
		W = 0
		goto b
	}
	K = dx
	goto aO
aP:
	bL = *(*int32)(unsafe.Add(a, uint32(K+12)))
	dA = base.B2i32(bL != 1)
	if bL != 1 {
		al = K
		a1 = dA
		goto e
	}
	m.StepsLeft = b - 1
	aZ = Fn1916(m, K)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		al = K
		a1 = aZ
		goto e
	}
	bM = aZ
	goto aQ
av:
	m.StepsLeft = b - 1
	dC = Fn5969(m, e)
	a = m.M
	b = m.StepsLeft
	bN = 1
	dD = m.G1
	if dD == bN {
		T = e
		U = a0
		V = aj
		W = bN
		goto b
	}
	ak = dC
	goto aw
ax:
	if ak == 0 {
		bO = e
		bP = ak
		bQ = aj
		goto aH
	}
	m.G0 = J + 16
	bR = e
	goto f
ay:
	dG = *(*int32)(unsafe.Add(a, _consts[74]))
	dH = *(*int32)(unsafe.Add(a, uint32(al+4)))
	R = dH
	S = dG
	goto az
aA:
	m.StepsLeft = b - 1
	dJ = Fn6014(m, e)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		T = e
		U = R
		V = S
		W = 2
		goto b
	}
	am = dJ
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(J))) = R
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2345(m, S, 16960164, J)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		T = am
		U = R
		V = S
		W = 3
		goto b
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = dQ
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2345(m, a2, 16852061, 0)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		T = a2
		U = bP
		V = bQ
		W = 4
		goto b
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	X = H
	goto D
E:
	bS = 0
	d6 = m.G1
	if d6 == 2 {
		goto aR
	}
	ao = d
	bU = bS
aS:
	ed = m.G1
	if ed != 0 {
		goto aT
	}
	a4 = 0
aU:
	ee = m.G1
	ef = m.G1
	if ef == 2 {
		goto aV
	}
	bV = bS
aW:
	if base.B2i32(ee == 0)|base.B2i32(bV == 0) != 0 {
		goto aX
	}
	a5 = ao
aY:
	eo = m.G1
	if eo == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bZ = 1
	eA = m.G1
	if eA == bZ {
		o = a3
		p = g
		q = X
		r = D
		s = h
		t = E
		u = l
		v = z
		w = bZ
		goto a
	}
	n = bY
	goto F
a0:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = 0
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = ao
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = a4
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 8
	bY = 0
	goto g
aR:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 8
	ea = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(bT)))
	ec = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	ao = eb
	bU = ec
	goto aS
aT:
	a4 = bU
	goto aU
aV:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bV = el
	goto aW
aX:
	m.StepsLeft = b - 1
	em = Fn1919(m, ao)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto a0
	}
	a5 = em
	goto aY
aZ:
	if a5 < 0 {
		a6 = a4
		goto h
	}
	bW = a5 & 16777215
	ep = *(*int32)(unsafe.Add(a, _consts[28]))
	if ep <= bW {
		a6 = 0
		goto h
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bW<<4)+uint32(_consts[29])))
	a6 = eq
h:
	bY = a6
	goto g
G:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eC&32 != 0 {
		goto a1
	}
	F = X
a2:
	eE = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ap = F + eE
	if uint32(ap) <= uint32(F) {
		a7 = F
		goto i
	}
	aq = F
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if eF != 47 {
		a7 = aq
		goto i
	}
	b0 = aq + 1
	if b0 != ap {
		aq = b0
		goto a3
	}
	a7 = ap
i:
	Y = a7 - F
	f = F
	c = ap
	goto H
a1:
	eD = *(*int32)(unsafe.Add(a, uint32(X)))
	F = eD
	goto a2
I:
	b1 = 0
	eH = m.G1
	if eH == 2 {
		goto a4
	}
	ar = d
	a9 = b1
	as = Y
a5:
	eP = m.G1
	if eP == 2 {
		goto a6
	}
	ba = b1
a7:
	eW = m.G1
	b2 = 0
	if base.B2i32(eW == b2)|base.B2i32(ba == b2) != 0 {
		goto a8
	}
	at = as
a9:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(ba == 1) != 0 {
		goto ba
	}
bb:
	e1 = m.G1
	if e1 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fb = m.G1
	if fb == 1 {
		o = Y
		p = g
		q = f
		r = c
		s = h
		t = n
		u = l
		v = z
		w = 2
		goto a
	}
	A = b6
	goto J
a4:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 12
	eL = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(a8)))
	eN = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ar = eM
	a9 = eN
	as = eO
	goto a5
k:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = b5
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ar
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = b4
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 12
	b6 = 0
	goto j
a6:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	ba = eV
	goto a7
a8:
	m.StepsLeft = b - 1
	eX = Fn5976(m, ar, a9, as)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		b4 = as
		b5 = 0
		goto k
	}
	at = eX
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn5962(m, at, ar)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	e0 = m.G1
	if e0 == b3 {
		b4 = at
		b5 = b3
		goto k
	}
	goto bb
bc:
	b6 = at
	goto j
K:
	L = 0
	fd = m.G1
	if fd == 2 {
		goto bd
	}
	b7 = L
	b8 = L
	b9 = L
	bc = L
	au = L
be:
	fn = m.G1
	if fn == 2 {
		goto bf
	}
	av = L
bg:
	fu = m.G1
	if fu == 0 {
		goto bh
	}
	aa = b7
	aw = b8
	ax = b9
bi:
	fy = m.G1
	if aw != 0 {
		goto bj
	}
	cb = 1
bk:
	if cb != 0 {
		goto bl
	}
	ay = aa
bm:
	fD = m.G1
	if fD == 0 {
		goto bn
	}
	az = aw
bo:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(av == 1) != 0 {
		goto bp
	}
	ab = ay
bq:
	fH = m.G1
	if fH == 0 {
		goto br
	}
	be = az
	bf = au
bs:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(av == 2) != 0 {
		goto bt
	}
	ch = bc
bu:
	fL = m.G1
	if fL == 0 {
		goto bv
	}
bw:
	ci = ab
bx:
	fM = m.G1
	if fM == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fW = m.G1
	if fW == 1 {
		o = Y
		p = g
		q = f
		r = c
		s = h
		t = n
		u = l
		v = A
		w = 3
		goto a
	}
	B = cj
	goto L
bd:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 20
	fh = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(Z)))
	fj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	b7 = fi
	b8 = fj
	b9 = fk
	bc = fm
	au = fl
	goto be
d:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = bj
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bg
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = bc
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 20
	cj = 0
	goto l
bf:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	av = ft
	goto bg
bh:
	fv = m.G0
	ca = fv - 16
	m.G0 = ca
	fw = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	fx = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	aa = fw
	aw = base.B2i32(fx == 0)
	ax = ca
	goto bi
bj:
	cb = fy
	goto bk
bl:
	fz = m.G1
	cc = 0
	if base.B2i32(fz == cc)|base.B2i32(av == cc) != 0 {
		goto bz
	}
	bd = aa
bA:
	fC = m.G1
	if fC == 0 {
		ci = bd
		goto bx
	}
	ay = bd
	goto bm
bz:
	m.StepsLeft = b - 1
	fA = Fn2815(m, aa, 8199, 24)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		bg = aa
		bh = aw
		bi = au
		bj = 0
		goto d
	}
	bd = fA
	goto bA
bn:
	cd = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = cd
	az = cd
	goto bo
bp:
	m.StepsLeft = b - 1
	fF = Fn2814(m, az, ay, 7, 24)
	a = m.M
	b = m.StepsLeft
	ce = 1
	fG = m.G1
	if fG == ce {
		bg = ay
		bh = az
		bi = au
		bj = ce
		goto d
	}
	ab = fF
	goto bq
br:
	cf = ab + 20
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = ab + 12
	*(*int64)(unsafe.Add(a, uint32(cg))) = 0
	be = cf
	bf = cg
	goto bs
bt:
	m.StepsLeft = b - 1
	fJ = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		bg = ab
		bh = be
		bi = bf
		bj = 2
		goto d
	}
	ch = fJ
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	*(*int32)(unsafe.Add(a, uint32(be))) = ch
	goto bw
by:
	m.G0 = ax + 16
	cj = ci
	goto l
M:
	aA = Y
	goto N
O:
	if aA != 0 {
		by = aA
		bz = g
		bA = h
		goto ae
	}
	ck = f
	goto P
R:
	bm = 0
	f0 = m.G1
	if f0 == 2 {
		goto bB
	}
	aB = C
	N = c
	aC = n
	cl = bm
	cm = bm
bC:
	ga = m.G1
	if ga == 2 {
		goto bD
	}
	cn = bm
bE:
	gh = m.G1
	if gh == 0 {
		goto bF
	}
	bn = cl
	bo = cm
bG:
	gj = m.G1
	if gj == 0 {
		goto bH
	}
	bp = bo
bI:
	G = aB
	co = bn
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = m.G1
	if gk == 0 {
		goto bK
	}
	bq = co
bL:
	gm = m.G1
	aD = 0
	gn = m.G1
	if base.B2i32(bp&base.B2i32(gm == aD) == aD)&(base.B2i32(gn == aD)|base.B2i32(cn == aD)) != 0 {
		goto bM
	}
	cp = bq
bN:
	gr = m.G1
	if gr == 0 {
		goto bO
	}
	cq = G
bP:
	br = cq
m:
	gt = m.G1
	if gt == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gD = m.G1
	if gD == 1 {
		o = C
		p = bk
		q = f
		r = c
		s = bl
		t = n
		u = B
		v = A
		w = 4
		goto a
	}
	j = cr
	goto S
bB:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 20
	f4 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	f6 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	f9 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aB = f5
	N = f9
	aC = f6
	cl = f7
	cm = f8
	goto bC
bR:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = 0
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = G
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = bp
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 20
	cr = 0
	goto n
bD:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cn = gg
	goto bE
bF:
	m.StepsLeft = b - 1
	gi = Fn1915(m, aC)
	a = m.M
	b = m.StepsLeft
	bn = gi
	bo = base.B2i32(uint32(N) <= uint32(aB))
	goto bG
bH:
	if bo != 0 {
		br = aB
		goto m
	}
	bp = base.B2i32(uint32(bn) < 3)
	goto bI
bK:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if gl == 47 {
		br = G
		goto m
	}
	bq = 1
	goto bL
bM:
	m.StepsLeft = b - 1
	gp = Fn1959(m, G, N, aC)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		goto bR
	}
	cp = gp
	goto bN
bO:
	aE = G + cp
	gs = base.B2i32(uint32(aE) < uint32(N))
	if uint32(aE) < uint32(N) {
		G = aE
		co = gs
		goto bJ
	}
	cq = aE
	goto bP
bQ:
	cr = br
	goto n
T:
	aF = bl
	goto U
V:
	if aF != 0 {
		cy = C
		bw = aF
		goto ab
	}
	aG = j - C
	af = C - f
	goto W
X:
	gH = m.G1
	if gH == 2 {
		goto bS
	}
	aH = d
	bt = af
	aI = aG
bT:
	gP = m.G1
	if gP == 2 {
		goto bU
	}
	bu = 0
bV:
	gW = m.G1
	cs = 0
	if base.B2i32(gW == cs)|base.B2i32(bu == cs) != 0 {
		goto bW
	}
	aJ = aI
bX:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(bu == 1) != 0 {
		goto bY
	}
bZ:
	g1 = m.G1
	if g1 == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hb = m.G1
	if hb == 1 {
		o = aG
		p = j
		q = f
		r = c
		s = af
		t = n
		u = B
		v = A
		w = 5
		goto a
	}
	aK = cw
	goto Y
bS:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 12
	gL = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(bs)))
	gN = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	aH = gM
	bt = gN
	aI = gO
	goto bT
p:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = cv
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aH
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = cu
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 12
	cw = 0
	goto o
bU:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	bu = gV
	goto bV
bW:
	m.StepsLeft = b - 1
	gX = Fn5976(m, aH, bt, aI)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		cu = aI
		cv = 0
		goto p
	}
	aJ = gX
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn5962(m, aJ, aH)
	a = m.M
	b = m.StepsLeft
	ct = 1
	g0 = m.G1
	if g0 == ct {
		cu = aJ
		cv = ct
		goto p
	}
	goto bZ
b0:
	cw = aJ
	goto o
Z:
	m.StepsLeft = b - 1
	hd = Fn1428(m, B, aK)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		o = aK
		p = j
		q = f
		r = c
		s = af
		t = n
		u = B
		v = A
		w = 6
		goto a
	}
	cx = hd
	goto aa
ac:
	if uint32(c) <= uint32(j) {
		aM = bw
		O = j
		goto q
	}
	cz = c - j
	aL = j
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	bx = base.B2i32(hg == 47)
	if bx == 0 {
		aM = bx
		O = aL
		goto q
	}
	cA = 1
	cB = cz - cA
	if cB != 0 {
		cz = cB
		aL = aL + cA
		goto b1
	}
	aM = bx
	O = c
q:
	cC = base.B2i32(uint32(O) < uint32(c))
	if uint32(O) < uint32(c) {
		C = O
		bk = cC
		bl = aM
		goto Q
	}
	cD = O
	cE = cC
	cF = aM
	goto ad
af:
	cG = 0
	hi = m.G1
	if hi == 2 {
		goto b2
	}
	aN = B
	cI = cG
b3:
	hp = m.G1
	if hp == 2 {
		goto b4
	}
	cJ = cG
b5:
	hw = m.G1
	if hw == 0 {
		goto b6
	}
	aP = cI
b7:
	hy = m.G1
	cK = 0
	if base.B2i32(hy == cK)|base.B2i32(cJ == cK) != 0 {
		goto b8
	}
	cL = aN
b9:
	hB = m.G1
	if hB == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hL = m.G1
	if hL == 1 {
		o = by
		p = bz
		q = f
		r = c
		s = bA
		t = n
		u = B
		v = A
		w = 7
		goto a
	}
	bB = cN
	goto ag
b2:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 8
	hm = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(cH)))
	ho = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	aN = hn
	cI = ho
	goto b3
cb:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = 0
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aN
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = aP
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 8
	cN = 0
	goto r
b4:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	cJ = hv
	goto b5
b6:
	hx = m.G0
	aO = hx - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aO))) = A
	aP = aO
	goto b7
b8:
	m.StepsLeft = b - 1
	hz = Fn1416(m, 2, aP)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		goto cb
	}
	cL = hz
	goto b9
ca:
	m.G0 = aP + 16
	cN = cL
	goto r
ah:
	m.StepsLeft = b
	return bB
ai:
	m.StepsLeft = b - 1
	Fn2348(m, d, 5)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		o = aQ
		p = aR
		q = aS
		r = aT
		s = aU
		t = aV
		u = aW
		v = aX
		w = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aa, ab, ac, ad, ae, f, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, e, x, F, j, G, y, H, I, h, k, ap, aq, ar, as, at int32
	var au, av, i, aw, L, ax, ay, t, az, u, aA, z, aB, N, aC, J int32
	var aD, aE, aF, v, aG, w, aH, A, aI, aJ, O, aK, P, aL, B, C int32
	var aM, aN, aO, c, aP, Q, R, S, K, T, U, V, aQ, aR, D, W int32
	var E, aS, aT, aU, d, aV, X, aW, aX, l, n, o, p, q, r, aY int32
	var aZ, a0, a1, a2, a3, g, a4, a5, a6 int32
	var Y, a7, a8, Z, a9, ba int64
	s = 0
	aa = m.G1
	if aa == 2 {
		goto b
	}
	e = l0
	x = l1
	F = l2
	j = l3
	G = l4
	y = l5
	H = s
	I = s
	h = s
	k = s
c:
	ap = m.G1
	if ap == 2 {
		goto d
	}
	i = s
e:
	aw = m.G1
	L = 0
	if base.B2i32(aw == L)|base.B2i32(i == L) != 0 {
		goto f
	}
	t = H
g:
	az = m.G1
	if az != 0 {
		goto h
	}
	u = base.B2i32(t == 0)
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	z = t
k:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(i == 1) != 0 {
		goto l
	}
m:
	J = z
n:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(i == 2) != 0 {
		goto o
	}
	v = J
p:
	aG = m.G1
	if aG != 0 {
		goto q
	}
	w = base.B2i32(v == 0)
r:
	aH = m.G1
	if aH == 0 {
		goto s
	}
	A = v
t:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(i == 3) != 0 {
		goto u
	}
v:
	O = A
w:
	aK = m.G1
	if aK == 0 {
		goto x
	}
	B = O
	C = k
y:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(i == 4) != 0 {
		goto z
	}
	c = B
A:
	aP = m.G1
	if aP == 0 {
		goto B
	}
	D = e
	W = w
	E = h
C:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(i == 5) != 0 {
		goto D
	}
	d = D
E:
	aV = m.G1
	if aV == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 40
	ae = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+24))
	al = *(*int32)(unsafe.Add(a, uint32(f)+28))
	am = *(*int32)(unsafe.Add(a, uint32(f)+32))
	an = *(*int32)(unsafe.Add(a, uint32(f)+36))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = af
	x = ao
	F = ag
	j = ah
	G = ai
	y = aj
	H = ak
	I = al
	h = am
	k = an
	goto c
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = r
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = q
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 40
	m.StepsLeft = b
	return 0
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	i = av
	goto e
f:
	m.StepsLeft = b - 1
	ax = Fn4690(m, e, x)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		l = e
		n = H
		o = I
		p = h
		q = k
		r = 0
		goto a
	}
	t = ax
	goto g
h:
	u = I
	goto i
j:
	if u != 0 {
		J = t
		goto n
	}
	z = t + 4
	goto k
l:
	m.StepsLeft = b - 1
	Fn4572(m, e, z, 16830370)
	a = m.M
	b = m.StepsLeft
	N = 1
	aC = m.G1
	if aC == N {
		l = e
		n = z
		o = u
		p = h
		q = k
		r = N
		goto a
	}
	goto m
o:
	m.StepsLeft = b - 1
	aE = Fn4690(m, e, j)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		l = e
		n = J
		o = u
		p = h
		q = k
		r = 2
		goto a
	}
	v = aE
	goto p
q:
	w = u
	goto r
s:
	if w != 0 {
		O = v
		goto w
	}
	A = v + 4
	goto t
u:
	m.StepsLeft = b - 1
	Fn4572(m, e, A, 16830370)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		l = e
		n = A
		o = w
		p = h
		q = k
		r = 3
		goto a
	}
	goto v
x:
	P = e + 204
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	B = aL
	C = P
	goto y
z:
	m.StepsLeft = b - 1
	aN = Fn4221(m, B, 43, 36)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		l = e
		n = B
		o = w
		p = h
		q = C
		r = 4
		goto a
	}
	c = aN
	goto A
B:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = Y
	*(*int64)(unsafe.Add(a, uint32(c+12))) = Y
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 11008
	Q = 12
	a7 = *(*int64)(unsafe.Add(a, uint32(j+Q)))
	*(*int64)(unsafe.Add(a, uint32(c+Q))) = a7
	R = 4
	S = j + R
	a8 = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(c+R))) = a8
	K = e + 208
	T = *(*int32)(unsafe.Add(a, uint32(K)))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = T + U
	V = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = U
	*(*int32)(unsafe.Add(a, uint32(c+24))) = j
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = T
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ&32767 | V<<15
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aR
	W = V
	E = K
	goto C
D:
	m.StepsLeft = b - 1
	aT = Fn4221(m, D, 37, 36)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		l = D
		n = c
		o = W
		p = E
		q = C
		r = 5
		goto a
	}
	d = aT
	goto E
F:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = Z
	*(*int64)(unsafe.Add(a, uint32(d+12))) = Z
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 9472
	a9 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(d+12))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(d+4))) = ba
	*(*int32)(unsafe.Add(a, uint32(d+32))) = c
	*(*int32)(unsafe.Add(a, uint32(d+28))) = F
	*(*int32)(unsafe.Add(a, uint32(d+24))) = x
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = X
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aW&32767 | aX<<15
	m.StepsLeft = b
	return d
}
func Fn4648(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var E, ap, aq, ar, as, at, r, au, av, aw, ax, b, i, w, x, ay int32
	var az, aA, aB, aC, aD, aE, aF, F, aG, aH, c, aI, G, aJ, aK, H int32
	var I, j, aL, g, aM, s, k, e, J, K, L, N, t, O, P, Q int32
	var R, S, T, aN, U, y, V, l, aO, aP, aQ, aR, aS, aT, u, aU int32
	var aV, aW int32
	var n, W, X, aX, aY, f, h, Y, Z, aa, ab, z, A, o, v, ac int64
	var ad, p, B, ae, af, ag, C, ah, ai, aj, ak, q, D, al, am, an int64
	var ao int64
	E = 0
	ap = m.G1
	if ap == 2 {
		goto c
	}
	b = l0
	i = l1
	w = l2
	x = E
d:
	ay = m.G1
	az = m.G1
	if az == 2 {
		goto e
	}
	F = E
f:
	if base.B2i32(ay == 0)|base.B2i32(F == 0) != 0 {
		goto g
	}
	c = x
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
j:
	m.StepsLeft = d
	return
c:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 16
	at = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b = au
	i = av
	w = aw
	x = ax
	goto d
k:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = x
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
	m.StepsLeft = d
	return
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	F = aF
	goto f
g:
	m.StepsLeft = d - 1
	aG = Fn2944(m, 56)
	a = m.M
	d = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto k
	}
	c = aG
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
	G = b + 160
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aJ
	n = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = n
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aK != 45 {
		goto l
	}
	H = 0
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	I = 0
	j = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if j == I {
		l = I
		goto a
	}
	if n < 0 {
		l = 0
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+144)))
	if aL != base.I32_wrap_i64(n) {
		l = 0
		goto a
	}
	g = base.I32_wrap_i64(int64(uint64(n) >> 32))
	aM = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if aM-j < g {
		l = 0
		goto a
	}
	W = 0
	X = 1
	s = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if s <= 0 {
		goto n
	}
	if g < s {
		goto o
	}
	aX = int64(*(*int32)(unsafe.Add(a, uint32(b+60))))
	aY = int64(*(*int32)(unsafe.Add(a, uint32(b+56))))
	k = j + s
	e = s
	f = aX
	h = aY
b:
	if e < g {
		goto p
	}
	q = f
	D = h
	T = e
q:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = T
	aN = base.B2i32(q != 0)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aN
	al = 2147483647
	if uint64(al) <= uint64(q) {
		goto r
	}
	am = q
s:
	U = base.I32_wrap_i64(am)
	*(*int32)(unsafe.Add(a, uint32(b+60))) = U
	an = 2147483647
	if uint64(an) <= uint64(D) {
		goto t
	}
	ao = D
u:
	y = base.I32_wrap_i64(ao)
	*(*int32)(unsafe.Add(a, uint32(b+56))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	if q != 0 {
		goto v
	}
	V = y
w:
	l = V
a:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	goto j
l:
	H = i
	goto m
n:
	k = j
	e = 0
	f = W
	h = X
	goto b
o:
	k = j
	e = 0
	f = W
	h = X
	goto b
p:
	if (g-e)&1 != 0 {
		goto x
	}
	L = k
	z = f
	A = h
	N = e
y:
	if e != g-1 {
		goto z
	}
	aj = z
	ak = A
A:
	q = aj
	D = ak
	T = g
	goto q
x:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if J != 9 {
		goto B
	}
	aa = f
	ab = (h-1)&-8 + 8
C:
	K = 1
	L = k + K
	z = aa
	A = ab + 1
	N = e + K
	goto y
B:
	if f != 0 {
		goto D
	}
	Y = h
E:
	if J == 32 {
		goto F
	}
	Z = Y
G:
	aa = Z
	ab = h
	goto C
D:
	Y = f
	goto E
F:
	Z = f
	goto G
z:
	t = L
	O = g - N
	o = z
	v = A
H:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if P == 9 {
		goto I
	}
	if o != 0 {
		goto J
	}
	ac = v
K:
	if P == 32 {
		goto L
	}
	ad = ac
M:
	p = ad
	B = v
N:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	if Q != 9 {
		goto O
	}
	C = p
	ah = B&-8 + 8
P:
	R = 2
	ai = ah + 1
	S = O - R
	if S != 0 {
		t = t + R
		O = S
		o = C
		v = ai
		goto H
	}
	aj = C
	ak = ai
	goto A
I:
	p = o
	B = (v-1)&-8 + 8
	goto N
J:
	ac = o
	goto K
L:
	ad = o
	goto M
O:
	ae = B + 1
	if p != 0 {
		goto Q
	}
	af = ae
R:
	if Q == 32 {
		goto S
	}
	ag = af
T:
	C = ag
	ah = ae
	goto P
Q:
	af = p
	goto R
S:
	ag = p
	goto T
r:
	am = al
	goto s
t:
	ao = an
	goto u
v:
	V = U
	goto w
}
func Fn4745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, b1, b2, b3, b4, b5, f, b6, b7, b8, b9, ca, cb, cc, l, E int32
	var R, n, aO, aP, aQ, cd, ce, cf, cg, ch, ci, cj, S, ck, cl, aR int32
	var aS, aT, T, U, V, e, cm, aU, h, F, o, G, aV, cn, co, aW int32
	var cp, aX, cq, aY, cr, W, X, H, I, cs, aZ, Y, ct, cu, cv, cw int32
	var cx, p, cy, cz, cA, cB, cC, J, K, L, q, a0, cD, cE, cF, cG int32
	var cH, cI, cJ, Z, cK, cL, a1, cM, cN, i, a2, cO, cP, a3, a4, cQ int32
	var cR, aa, cS, cT, cU, ab, ac, ad, cV, ae, cW, cX, cY, a5, a6, a7 int32
	var a8, a9, cZ, c0, c1, c2, c3, c4, r, c5, c6, c7, c8, c9, af, ag int32
	var ah, s, da, N, db, ba, c, d, ai, aj, dc, dd, ak, al, bb, t int32
	var u, bc, bd, be, am, an, ao, bf, bg, bh, bi, bj, de, df, ap, aq int32
	var bk, v, w, bl, bm, bn, ar, as, at, bo, bp, bq, br, bs, dg, dh int32
	var au, av, bt, x, y, bu, bv, bw, aw, ax, ay, bx, by, bz, bA, bB int32
	var di, dj, az, aA, bC, z, A, bD, bE, bF, aB, aC, aD, bG, bH, bI int32
	var bJ, bK, dk, dl, dm, dn, aE, aF, aG, do, aH, dp, dq, dr, ds, dt int32
	var B, du, dv, dw, dx, dy, O, P, Q, C, bL, dz, dA, dB, dC, dD int32
	var dE, dF, aI, dG, dH, bM, dI, dJ, j, bN, dK, dL, bO, bP, dM, dN int32
	var aJ, dO, dP, dQ, aK, aL, aM, dR, aN, dS, dT, dU, bQ, bR, bS, bT int32
	var bU, dV, dW, dX, dY, dZ, d0, D, d1, d2, d3, bV, d4, d5, bW, bX int32
	var bY, bZ, b0, d6, d7, d8, d9, ea, eb, g, ec, ed, ee int32
	_, _ = cW, dS
	k = 0
	b1 = m.G1
	if b1 == 2 {
		goto k
	}
	l = l0
	E = l1
	R = l2
	n = l3
	aO = k
	aP = k
	aQ = k
l:
	cd = m.G1
	if cd == 2 {
		goto m
	}
	S = k
n:
	ck = m.G1
	if ck == 0 {
		goto o
	}
	T = aO
	U = aP
	V = k
	e = aQ
p:
	cm = m.G1
	if V != 0 {
		goto q
	}
	aU = 1
r:
	if aU == 0 {
		c = l
		d = R
		ai = T
		aj = U
		goto c
	}
	h = l
	F = R
	o = T
	G = U
	aV = V
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = m.G1
	if cn == 0 {
		goto t
	}
	aW = aV
u:
	cp = m.G1
	if cp == 0 {
		goto v
	}
	W = h
	X = F
	H = o
	I = G
w:
	cs = m.G1
	aZ = 0
	if base.B2i32(cs == aZ)|base.B2i32(S == aZ) != 0 {
		goto x
	}
y:
	c9 = m.G1
	if c9 == 0 {
		goto b
	}
	af = W
	ag = X
	ah = H
	s = I
z:
	da = m.G1
	if da == 0 {
		goto A
	}
	ba = ah
B:
	c = af
	d = ag
	ai = ba
	aj = s
c:
	dc = m.G1
	if dc == 0 {
		goto C
	}
	aE = c
	aF = ai
	aG = aj
D:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(S == 1) != 0 {
		goto E
	}
b:
	d5 = m.G1
	if d5 == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
k:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 28
	b5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+24))
	l = b6
	E = b7
	R = b8
	n = b9
	aO = ca
	aP = cc
	aQ = cb
	goto l
d:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = b0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bW
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bZ
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 28
	m.StepsLeft = b
	return
m:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	S = cj
	goto n
o:
	cl = m.G0
	aR = cl - 32
	m.G0 = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l+36)))
	aT = *(*int32)(unsafe.Add(a, uint32(l+40)))
	T = aS
	U = aT
	V = base.B2i32(uint32(aT) <= uint32(aS))
	e = aR
	goto p
q:
	aU = cm
	goto r
t:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aW = co - 9
	goto u
v:
	switch aW {
	case 0, 23:
		af = h
		ag = F
		ah = o
		s = G
		goto z
	default:
	case 26:
		c = h
		d = F
		ai = o
		aj = G
		goto c
	}
	aX = h + 144
	cq = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = h + 148
	cr = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	W = aY
	X = aX
	H = cq
	I = cr
	goto w
x:
	Y = 0
	ct = m.G1
	if ct == 2 {
		goto H
	}
	J = I
	K = H
	L = 16859005
	q = e
	a0 = Y
I:
	cD = m.G1
	if cD == 2 {
		goto J
	}
	Z = Y
K:
	cK = m.G1
	if cK == 0 {
		goto L
	}
	i = a0
	a2 = Y
M:
	cO = m.G1
	if cO == 0 {
		goto N
	}
O:
	cP = m.G1
	a3 = 0
	if base.B2i32(cP == a3)|base.B2i32(Z == a3) != 0 {
		goto P
	}
	aa = q
Q:
	cS = m.G1
	if cS == 0 {
		goto R
	}
	ab = J
	ac = K
	ad = L
S:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(Z == 1) != 0 {
		goto T
	}
e:
	cY = m.G1
	if cY == 0 {
		goto U
	}
f:
	c8 = m.G1
	if c8 == 1 {
		bW = W
		bX = X
		bY = H
		bZ = I
		b0 = 0
		goto d
	}
	goto y
H:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 20
	cx = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	cz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	J = cy
	K = cz
	L = cA
	q = cB
	a0 = cC
	goto I
g:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = a9
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = i
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 20
	goto f
J:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	Z = cJ
	goto K
L:
	cL = m.G0
	a1 = cL - 16
	m.G0 = a1
	m.StepsLeft = b - 1
	cM = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	i = a1
	a2 = base.B2i32(cN&-3 == 0)
	goto M
N:
	if a2 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	goto O
P:
	a4 = 0
	m.StepsLeft = b - 1
	cQ = Fn2352(m, a4, J, K, L, q)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		a5 = J
		a6 = K
		a7 = L
		a8 = q
		a9 = a4
		goto g
	}
	aa = cQ
	goto Q
R:
	cT = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aa
	cU = *(*int32)(unsafe.Add(a, _consts[57]))
	ab = cU
	ac = i + 12
	ad = cT
	goto S
T:
	ae = 1
	m.StepsLeft = b - 1
	cW = Fn7065(m, ad, ab, ae, ac)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == ae {
		a5 = ab
		a6 = ac
		a7 = ad
		a8 = aa
		a9 = ae
		goto g
	}
	goto e
U:
	m.G0 = i + 16
	goto f
A:
	N = ah + 1
	db = base.B2i32(s != N)
	if s != N {
		h = af
		F = ag
		o = N
		G = s
		aV = db
		goto s
	}
	ba = N
	goto B
C:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch dd - 69 {
	case 0, 32:
		goto V
	default:
	case 7, 39:
		goto W
	case 9, 41:
		goto X
	}
a:
	dm = *(*int32)(unsafe.Add(a, uint32(c+144)))
	dn = *(*int32)(unsafe.Add(a, uint32(c+148)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	aE = e + 16
	aF = dm
	aG = dn
	goto D
V:
	switch n - 17 {
	case 0:
		goto Y
	default:
		goto a
	case 6:
		goto Z
	}
W:
	if n != 7 {
		goto a
	}
	ap = d
	aq = 16837396
	bk = 7
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if w != 0 {
		goto ab
	}
	bl = 0
ac:
	if bl == 0 {
		goto ad
	}
	if uint32((v-65)&255) < 26 {
		goto ae
	}
	ar = v
af:
	if uint32((w-65)&255) < 26 {
		goto ag
	}
	as = w
ah:
	if ar == as&255 {
		goto ai
	}
	if base.I32_extend8_s(as) < base.I32_extend8_s(ar) {
		goto aj
	}
	bp = -1
ak:
	bq = bp
al:
	br = bq
am:
	if br != 0 {
		goto a
	}
	bs = c + 240
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	dh = dg&65507 | 4
	*(*uint16)(unsafe.Add(a, uint32(bs))) = uint16(dh)
	goto b
X:
	if n != 4 {
		goto a
	}
	ak = d
	al = 16858666
	bb = 4
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if u != 0 {
		goto ao
	}
	bc = 0
ap:
	if bc == 0 {
		goto aq
	}
	if uint32((t-65)&255) < 26 {
		goto ar
	}
	am = t
as:
	if uint32((u-65)&255) < 26 {
		goto at
	}
	an = u
au:
	if am == an&255 {
		goto av
	}
	if base.I32_extend8_s(an) < base.I32_extend8_s(am) {
		goto aw
	}
	bg = -1
ax:
	bh = bg
ay:
	bi = bh
az:
	if bi != 0 {
		goto a
	}
	bj = c + 240
	de = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	df = de & 65507
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(df)
	goto b
ao:
	bc = t
	goto ap
aq:
	if u&255 != 0 {
		goto aA
	}
	bd = 0
aB:
	if t != 0 {
		goto aC
	}
	be = bd
aD:
	bi = be
	goto az
aA:
	bd = -1
	goto aB
aC:
	be = 1
	goto aD
ar:
	am = t | 32
	goto as
at:
	an = u | 32
	goto au
av:
	ao = 1
	bf = bb - ao
	if bf == 0 {
		bh = 0
		goto ay
	}
	ak = ak + ao
	al = al + ao
	bb = bf
	goto an
aw:
	bg = 1
	goto ax
ab:
	bl = v
	goto ac
ad:
	if w&255 != 0 {
		goto aE
	}
	bm = 0
aF:
	if v != 0 {
		goto aG
	}
	bn = bm
aH:
	br = bn
	goto am
aE:
	bm = -1
	goto aF
aG:
	bn = 1
	goto aH
ae:
	ar = v | 32
	goto af
ag:
	as = w | 32
	goto ah
ai:
	at = 1
	bo = bk - at
	if bo == 0 {
		bq = 0
		goto al
	}
	ap = ap + at
	aq = aq + at
	bk = bo
	goto aa
aj:
	bp = 1
	goto ak
Z:
	az = d
	aA = 16846139
	bC = 23
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if A != 0 {
		goto aJ
	}
	bD = 0
aK:
	if bD == 0 {
		goto aL
	}
	if uint32((z-65)&255) < 26 {
		goto aM
	}
	aB = z
aN:
	if uint32((A-65)&255) < 26 {
		goto aO
	}
	aC = A
aP:
	if aB == aC&255 {
		goto aQ
	}
	if base.I32_extend8_s(aC) < base.I32_extend8_s(aB) {
		goto aR
	}
	bH = -1
aS:
	bI = bH
aT:
	bJ = bI
aU:
	if bJ != 0 {
		goto a
	}
	bK = c + 240
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(bK))))
	dl = dk&65507 | 12
	*(*uint16)(unsafe.Add(a, uint32(bK))) = uint16(dl)
	goto b
Y:
	au = d
	av = 16779279
	bt = 17
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if y != 0 {
		goto aW
	}
	bu = 0
aX:
	if bu == 0 {
		goto aY
	}
	if uint32((x-65)&255) < 26 {
		goto aZ
	}
	aw = x
a0:
	if uint32((y-65)&255) < 26 {
		goto a1
	}
	ax = y
a2:
	if aw == ax&255 {
		goto a3
	}
	if base.I32_extend8_s(ax) < base.I32_extend8_s(aw) {
		goto a4
	}
	by = -1
a5:
	bz = by
a6:
	bA = bz
a7:
	if bA != 0 {
		goto a
	}
	bB = c + 240
	di = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	dj = di&65507 | 8
	*(*uint16)(unsafe.Add(a, uint32(bB))) = uint16(dj)
	goto b
aW:
	bu = x
	goto aX
aY:
	if y&255 != 0 {
		goto a8
	}
	bv = 0
a9:
	if x != 0 {
		goto ba
	}
	bw = bv
bb:
	bA = bw
	goto a7
a8:
	bv = -1
	goto a9
ba:
	bw = 1
	goto bb
aZ:
	aw = x | 32
	goto a0
a1:
	ax = y | 32
	goto a2
a3:
	ay = 1
	bx = bt - ay
	if bx == 0 {
		bz = 0
		goto a6
	}
	au = au + ay
	av = av + ay
	bt = bx
	goto aV
a4:
	by = 1
	goto a5
aJ:
	bD = z
	goto aK
aL:
	if A&255 != 0 {
		goto bc
	}
	bE = 0
bd:
	if z != 0 {
		goto be
	}
	bF = bE
bf:
	bJ = bF
	goto aU
bc:
	bE = -1
	goto bd
be:
	bF = 1
	goto bf
aM:
	aB = z | 32
	goto aN
aO:
	aC = A | 32
	goto aP
aQ:
	aD = 1
	bG = bC - aD
	if bG == 0 {
		bI = 0
		goto aT
	}
	az = az + aD
	aA = aA + aD
	bC = bG
	goto aI
aR:
	bH = 1
	goto aS
E:
	aH = 0
	dp = m.G1
	if dp == 2 {
		goto bg
	}
	O = aG
	P = aF
	Q = 16807773
	C = aE
	bL = aH
bh:
	dz = m.G1
	if dz == 2 {
		goto bi
	}
	aI = aH
bj:
	dG = m.G1
	if dG == 0 {
		goto bk
	}
	j = bL
	bN = aH
bl:
	dK = m.G1
	if dK == 0 {
		goto bm
	}
bn:
	dL = m.G1
	bO = 0
	if base.B2i32(dL == bO)|base.B2i32(aI == bO) != 0 {
		goto bo
	}
	aJ = C
bp:
	dO = m.G1
	if dO == 0 {
		goto bq
	}
	aK = O
	aL = P
	aM = Q
br:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(aI == 1) != 0 {
		goto bs
	}
h:
	dU = m.G1
	if dU == 0 {
		goto bt
	}
i:
	bV = 1
	d4 = m.G1
	if d4 == bV {
		bW = aE
		bX = d
		bY = aF
		bZ = aG
		b0 = bV
		goto d
	}
	goto b
bg:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 20
	dt = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(B)))
	dv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(B)+16))
	O = du
	P = dv
	Q = dw
	C = dx
	bL = dy
	goto bh
j:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bU
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = j
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 20
	goto i
bi:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	aI = dF
	goto bj
bk:
	dH = m.G0
	bM = dH - 16
	m.G0 = bM
	m.StepsLeft = b - 1
	dI = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	j = bM
	bN = base.B2i32(dJ&-3 == 0)
	goto bl
bm:
	if bN != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = C
	goto bn
bo:
	bP = 0
	m.StepsLeft = b - 1
	dM = Fn2352(m, bP, O, P, Q, C)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		bQ = O
		bR = P
		bS = Q
		bT = C
		bU = bP
		goto j
	}
	aJ = dM
	goto bp
bq:
	dP = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aJ
	dQ = *(*int32)(unsafe.Add(a, _consts[57]))
	aK = dQ
	aL = j + 12
	aM = dP
	goto br
bs:
	aN = 1
	m.StepsLeft = b - 1
	dS = Fn7065(m, aM, aK, aN, aL)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == aN {
		bQ = aK
		bR = aL
		bS = aM
		bT = aJ
		bU = aN
		goto j
	}
	goto h
bt:
	m.G0 = j + 16
	goto i
F:
	m.G0 = e + 32
	goto G
}
func Fn4769(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a8, a9, ba, bb, bc, x, bd, be, bf, bg, bh, bi, c, F, az int32
	var aA, aB, aC, bj, bk, bl, bm, bn, bo, bp, i, bq, br, aD, W, X int32
	var bs, G, Y, aE, Z, aF, bt, aa, aG, aH, ab, bu, y, d, e, H int32
	var ac, bv, aI, aJ, g, bw, I, bx, aK, by, bz, aL, ad, bA, aM, ae int32
	var bB, bC, bD, bE, bF, af, bG, bH, bI, z, ag, ah, bJ, bK, bL, bM int32
	var bN, bO, bP, J, bQ, aN, bR, bS, B, bT, bU, aO, bV, K, bW, bX int32
	var aP, aQ, bY, bZ, b0, ai, aj, ak, b1, b2, b3, b4, b5, b6, al, b7 int32
	var b8, b9, aR, ca, j, cb, am, L, cc, aS, cd, ce, an, f, cf, cg int32
	var C, ch, aT, ci, ao, cj, ck, cl, cm, cn, D, co, cp, cq, cr, cs int32
	var ap, aq, N, aU, aV, ct, cu, cv, cw, cx, cy, cz, aW, cA, cB, ar int32
	var aX, cC, cD, cE, as, at, cF, aY, cG, cH, aZ, cI, cJ, cK, cL, cM int32
	var cN, cO, E, cP, cQ, cR, a0, cS, k, cT, a1, cU, cV, p, cW, cX int32
	var au, O, P, cY, cZ, c0, Q, av, R, c1, c2, c3, aw, c4, S, T int32
	var ax, U, c5, V, c6, c7, c8, a2, l, h, n, o, c9, a3, a4, a5 int32
	var a6, a7, da, db, ay, dc, dd, de, q, r, s, t, u, v, df, dg int32
	var dh, di, dj, dk, A, dl, dm, dn int32
	w = 0
	a8 = m.G1
	if a8 == 2 {
		goto h
	}
	c = l0
	F = l1
	az = w
	aA = w
	aB = w
	aC = w
i:
	bj = m.G1
	if bj == 2 {
		goto j
	}
	i = w
k:
	bq = m.G1
	if bq == 0 {
		goto l
	}
	d = az
	e = aA
	H = aB
	ac = aC
m:
	bv = m.G1
	if bv == 0 {
		goto n
	}
	aJ = w
	g = H
o:
	bw = m.G1
	if bw == 0 {
		goto p
	}
	I = F
q:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	ad = I
s:
	bA = m.G1
	aM = 0
	if base.B2i32(bA == aM)|base.B2i32(i == aM) != 0 {
		goto t
	}
	j = ad
u:
	cb = m.G1
	if cb == 0 {
		goto v
	}
	L = d
w:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
y:
	ce = m.G1
	if ce == 0 {
		l = c
		h = j
		n = L
		o = e
		goto a
	}
	an = j
	f = L
e:
	cf = m.G1
	if cf == 0 {
		goto z
	}
	C = an
A:
	ch = m.G1
	if C != 0 {
		goto B
	}
	aT = 1
C:
	if aT != 0 {
		goto D
	}
	Q = c
	av = C
	R = e
E:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(i == 4) != 0 {
		goto F
	}
	aw = av
G:
	c4 = m.G1
	if c4 == 0 {
		l = Q
		h = aw
		n = f
		o = R
		goto a
	}
	S = Q
	T = aw
	ax = f
	U = R
H:
	c5 = m.G1
	if c5 != 0 {
		goto I
	}
	V = ax & -4
J:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(i == 5) != 0 {
		goto K
	}
	a2 = T
L:
	l = S
	h = a2
	n = V
	o = U
a:
	c9 = m.G1
	if c9 == 0 {
		goto M
	}
	a3 = l
	a4 = h
	a5 = n
	a6 = o
	a7 = g
N:
	da = m.G1
	if da == 0 {
		goto O
	}
	ay = a3
P:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(i == 6) != 0 {
		goto Q
	}
R:
	de = m.G1
	if de == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	be = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(x)+20))
	c = bd
	F = be
	az = bf
	aA = bi
	aB = bg
	aC = bh
	goto i
b:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = v
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = t
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 24
	m.StepsLeft = b
	return 0
j:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	i = bp
	goto k
l:
	br = m.G0
	aD = 16
	W = br - aD
	m.G0 = W
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = X
	bs = *(*int32)(unsafe.Add(a, uint32(X+8)))
	G = 0
	Y = *(*int32)(unsafe.Add(a, uint32(bs+aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aE & 2147418113
	if Z == 858980353 {
		y = G
		goto c
	}
	if Z == 1145307137 {
		y = G
		goto c
	}
	if aE&2 == 0 {
		goto T
	}
	aH = Y
	ab = Z
U:
	if ab == 858980353 {
		y = G
		goto c
	}
	if ab == 1145307137 {
		y = G
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aH-4)))
	y = bu
c:
	d = y
	e = X
	H = base.B2i32(y == 0)
	ac = W
	goto m
T:
	aF = Y
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aF-4)))
	aa = bt & -4
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aG&2 == 0 {
		aF = aa
		goto V
	}
	aH = aa
	ab = aG & 2147418113
	goto U
n:
	if H != 0 {
		a3 = c
		a4 = F
		a5 = d
		a6 = e
		a7 = H
		goto N
	}
	aI = d & 3
	aJ = aI - 1
	g = aI
	goto o
p:
	switch aJ {
	case 0, 2:
		S = c
		T = F
		ax = d
		U = e
		goto H
	default:
	}
	I = base.B2i32(d&255 == 14)
	goto q
r:
	if I != 0 {
		an = I
		f = d
		goto e
	}
	if g == 0 {
		goto W
	}
X:
	bz = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aL = base.B2i32(bz != c)
	if aL == 0 {
		goto Y
	}
	ad = aL
	goto s
W:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	by = base.B2i32(aK&31 == 20)
	if aK&31 == 20 {
		an = by
		f = d
		goto e
	}
	goto X
Y:
	l = c
	h = d
	n = d
	o = e
	goto a
t:
	ae = 0
	bB = m.G1
	if bB == 2 {
		goto Z
	}
	z = d
	ag = ae
	ah = ae
aa:
	bJ = m.G1
	if bJ == 2 {
		goto ab
	}
	J = ae
ac:
	bQ = m.G1
	aN = 0
	if base.B2i32(bQ == aN)|base.B2i32(J == aN) != 0 {
		goto ad
	}
	B = ag
ae:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(J == 1) != 0 {
		goto af
	}
	K = z
ag:
	bW = m.G1
	bX = m.G1
	if bX != 0 {
		goto ah
	}
	aP = base.B2i32(K == 2)
ai:
	if aP != 0 {
		goto aj
	}
	aQ = 1
ak:
	if aQ != 0 {
		goto al
	}
am:
	b0 = m.G1
	if b0 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ca = m.G1
	if ca == 1 {
		q = c
		r = ad
		s = d
		t = e
		u = g
		v = 0
		goto b
	}
	j = aR
	goto u
Z:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 12
	bF = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(af)))
	bH = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(af)+4))
	z = bG
	ag = bI
	ah = bH
	goto aa
d:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = ak
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ah
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 12
	aR = 0
	goto f
ab:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	J = bP
	goto ac
ad:
	m.StepsLeft = b - 1
	bR = Fn7185(m, z)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		ai = z
		aj = ag
		ak = 0
		goto d
	}
	B = bR
	goto ae
af:
	m.StepsLeft = b - 1
	bU = Fn4753(m, z)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bV = m.G1
	if bV == aO {
		ai = z
		aj = B
		ak = aO
		goto d
	}
	K = bU
	goto ag
ah:
	aP = ah
	goto ai
aj:
	aQ = bW
	goto ak
al:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(J == 2) != 0 {
		goto ao
	}
ap:
	goto am
ao:
	m.StepsLeft = b - 1
	Fn4754(m, B, K)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		ai = K
		aj = B
		ak = 2
		goto d
	}
	goto ap
an:
	aR = B
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = c
	if c == 0 {
		l = c
		h = j
		n = d
		o = e
		goto a
	}
	am = c & 3
	if am != 0 {
		l = c
		h = j
		n = am
		o = e
		goto a
	}
	L = am
	goto w
x:
	m.StepsLeft = b - 1
	Fn2819(m, j, c)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cd = m.G1
	if cd == aS {
		q = c
		r = j
		s = L
		t = e
		u = g
		v = aS
		goto b
	}
	goto y
z:
	cg = *(*int32)(unsafe.Add(a, _consts[75]))
	C = base.B2i32(cg == c)
	goto A
B:
	aT = ch
	goto C
D:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(i == 2) != 0 {
		goto aq
	}
	k = C
ar:
	cT = m.G1
	if cT == 0 {
		goto as
	}
	O = c
	P = e
at:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 3) != 0 {
		goto au
	}
av:
	c0 = m.G1
	if c0 == 0 {
		l = O
		h = k
		n = f
		o = P
		goto a
	}
	Q = O
	av = k
	R = P
	goto E
aq:
	ao = 0
	cj = m.G1
	if cj == 2 {
		goto aw
	}
	ap = c
	aq = 8
	N = 17997472
	aU = ao
	aV = ao
ax:
	ct = m.G1
	if ct == 2 {
		goto ay
	}
	aW = ao
az:
	cA = m.G1
	if cA == 0 {
		goto aA
	}
	as = aU
	at = aV
aB:
	cF = m.G1
	aY = 0
	if base.B2i32(cF == aY)|base.B2i32(aW == aY) != 0 {
		goto aC
	}
	aZ = N
aD:
	cI = m.G1
	if cI == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cS = m.G1
	if cS == 1 {
		q = c
		r = C
		s = f
		t = e
		u = g
		v = 2
		goto b
	}
	k = a0
	goto ar
aw:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 20
	cn = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(D)))
	cp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ap = co
	aq = cp
	N = cq
	aU = cs
	aV = cr
	goto ax
aF:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ap
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = as
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 20
	a0 = 0
	goto g
ay:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aW = cz
	goto az
aA:
	cB = m.G0
	ar = cB - 16
	m.G0 = ar
	aX = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aX
	cC = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+12)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+328)))
	as = cE
	at = ar
	goto aB
aC:
	m.StepsLeft = b - 1
	cG = Fn2826(m, as, ap, aq, N)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aF
	}
	aZ = cG
	goto aD
aE:
	m.G0 = at + 16
	a0 = aZ
	goto g
as:
	a1 = k + 20
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if cU&1 == 0 {
		goto aG
	}
	p = a1
aH:
	cW = 2
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cW)
	*(*int32)(unsafe.Add(a, uint32(p+4))) = f
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	au = cX | 512
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(au)
	if g != 0 {
		l = p
		h = k
		n = f
		o = au
		goto a
	}
	O = p
	P = au
	goto at
aG:
	cV = *(*int32)(unsafe.Add(a, uint32(a1)))
	p = cV
	goto aH
au:
	m.StepsLeft = b - 1
	Fn2819(m, k, f)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		q = O
		r = k
		s = f
		t = P
		u = g
		v = 3
		goto b
	}
	goto av
F:
	m.StepsLeft = b - 1
	c2 = Fn4770(m, f)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		q = Q
		r = av
		s = f
		t = R
		u = g
		v = 4
		goto b
	}
	aw = c2
	goto G
I:
	V = ax
	goto J
K:
	m.StepsLeft = b - 1
	c7 = Fn6957(m, U, V, S, T)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		q = S
		r = T
		s = V
		t = U
		u = g
		v = 5
		goto b
	}
	a2 = c7
	goto L
M:
	m.G0 = ac + 16
	m.StepsLeft = b
	return h
O:
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = db
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2345(m, ay, 17997680, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		q = ay
		r = a4
		s = a5
		t = a6
		u = a7
		v = 6
		goto b
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4963(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bu, bv, bw, bx, by, C, bz, bA, bB, bC, bD, d, g, aD, aE int32
	var ab, bE, bF, bG, bH, bI, bJ, bK, h, bL, bM, aF, K, c, bN, j int32
	var bO, aG, D, aH, bP, bQ, aI, bR, bS, aJ, x, bT, bU, k, bV, aK int32
	var ac, L, ad, bW, bX, bY, bZ, b0, b1, b2, b3, N, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, aL, aM, cc, cd, aN, ce, cf, cg, ch, ci, cj, aO int32
	var ck, cl, cm, cn, co, aP, aQ, cp, aR, E, y, l, e, cq, z, cr int32
	var cs, ct, f, cu, cv, F, aS, cw, O, cx, cy, cz, cA, cB, P, cC int32
	var cD, cE, cF, i, A, G, aT, cG, cH, cI, cJ, cK, cL, cM, ae, cN int32
	var B, cO, cP, aU, aV, aW, Q, R, cQ, af, aX, cR, aY, cS, cT, cU int32
	var aZ, cV, a0, S, T, cW, cX, ag, cY, a1, cZ, c0, a2, a3, a4, a5 int32
	var c1, c2, c3, c4, c5, c6, U, c7, c8, c9, a6, da, n, db, o, dc int32
	var a7, a8, dd, a9, ah, ai, de, ba, df, V, p, dg, bb, bc, aj, dh int32
	var ak, di, dj, dk, dl, dm, al, dn, do, dp, H, bd, be, dq, dr, ds int32
	var dt, du, dv, dw, bf, dx, bg, dy, W, X, dz, bh, am, dA, dB, q int32
	var dC, an, bi, dD, bj, bk, dE, dF, dG, dH, dI, dJ, ao, dK, dL, dM int32
	var bl, dN, bm, Y, ap, aq, dO, Z, ar, as, at, dP, dQ, dR, au, av int32
	var aw, ax, ay, dS, dT, az, dU, bn, dV, dW, dX, dY, dZ, bo, d0, d1 int32
	var aa, aA, d2, d3, d4, d5, d6, d7, d8, aB, d9, bp, ea, eb, aC, ec int32
	var bq, ed, ee, br, bs, ef, eg, eh, ei, ej, ek, bt, el, em, en, eo int32
	var ep, r, s, t, u, v, w, eq, er, es, et, eu, ev, I, ew, ex int32
	var ey int32
	J = 0
	bu = m.G1
	if bu == 2 {
		goto k
	}
	d = l0
	g = l1
	aD = J
	aE = J
	ab = J
l:
	bE = m.G1
	if bE == 2 {
		goto m
	}
	h = J
n:
	bL = m.G1
	if bL == 0 {
		goto o
	}
	K = aD
	c = aE
p:
	bN = m.G1
	if bN == 0 {
		goto q
	}
	j = ab
r:
	bO = m.G1
	if bO != 0 {
		goto s
	}
	if d == 0 {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	D = aG
	aH = base.B2i32(aG&1 == 0)
u:
	bP = m.G1
	if aH|bP == 0 {
		goto v
	}
	bQ = m.G1
	aI = 0
	if base.B2i32(bQ == aI)|base.B2i32(h == aI) != 0 {
		goto w
	}
	aJ = D
x:
	x = aJ
y:
	bT = m.G1
	if bT == 0 {
		goto z
	}
	L = d
	ad = g
A:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	aR = j
C:
	E = L
	y = ad
	l = x
	e = aR
b:
	cq = m.G1
	if cq != 0 {
		goto D
	}
	z = 2
E:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	f = l
G:
	cu = m.G1
	cv = m.G1
	if cv != 0 {
		goto H
	}
	F = base.B2i32(f == 2)
I:
	if F != 0 {
		goto J
	}
	aS = 1
K:
	if aS != 0 {
		goto L
	}
	ah = F
	ai = e
M:
	de = m.G1
	if de == 0 {
		goto N
	}
	V = ah
	p = ai
O:
	dg = m.G1
	if dg == 0 {
		goto P
	}
	aj = z
Q:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
	bm = aj
S:
	Y = bm
	ap = V
	aq = p
d:
	dO = m.G1
	if dO == 0 {
		goto T
	}
	Z = Y
	ar = ap
	as = f
	at = aq
U:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(h == 5) != 0 {
		goto V
	}
W:
	dR = m.G1
	if dR == 0 {
		goto X
	}
	au = Z
	av = ar
	aw = as
	ax = c
	ay = at
e:
	dS = m.G1
	if dS == 0 {
		goto Y
	}
	az = au
Z:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
ab:
	ep = m.G1
	if ep == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 20
	by = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	bA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(C)+16))
	d = bz
	g = bA
	aD = bB
	aE = bD
	ab = bC
	goto l
a:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = w
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(I))) = r
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = u
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 20
	m.StepsLeft = b
	return 0
m:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	h = bK
	goto n
o:
	bM = m.G0
	aF = bM - 16
	m.G0 = aF
	K = base.B2i32(3 <= uint32(d))
	c = aF
	goto p
q:
	if K != 0 {
		Z = d
		ar = g
		as = K
		at = ab
		goto U
	}
	j = 0
	goto r
s:
	D = K
	aH = 0
	goto u
t:
	E = d
	y = g
	l = -1
	e = j
	goto b
v:
	x = D >> 1
	goto y
w:
	m.StepsLeft = b - 1
	bR = Fn4254(m, D)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		r = d
		s = g
		t = D
		u = c
		v = j
		w = 0
		goto a
	}
	aJ = bR
	goto x
z:
	bU = base.B2i32(d != 2)
	if d != 2 {
		E = bU
		y = g
		l = x
		e = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bV = base.B2i32(k == 2)
	if k == 2 {
		E = k
		y = bV
		l = x
		e = j
		goto b
	}
	aK = 0
	ac = base.B2i32(k&1 == aK)
	if ac != aK {
		L = k
		ad = ac
		goto A
	}
	E = k
	y = ac
	l = x
	e = k >> 1
	goto b
B:
	bX = m.G1
	if bX == 2 {
		goto ad
	}
	N = L
ae:
	b4 = m.G1
	b5 = m.G1
	if b5 == 2 {
		goto af
	}
	aL = 0
ag:
	if base.B2i32(b4 == 0)|base.B2i32(aL == 0) != 0 {
		goto ah
	}
	aN = N
ai:
	ce = m.G1
	if ce == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aQ = 1
	cp = m.G1
	if cp == aQ {
		r = L
		s = ad
		t = x
		u = c
		v = j
		w = aQ
		goto a
	}
	aR = aP
	goto C
ad:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	N = b3
	goto ae
ak:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aM
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aO = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + aO
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = N
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + aO
	aP = 0
	goto f
af:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aL = cb
	goto ag
ah:
	aM = 0
	m.StepsLeft = b - 1
	cc = Fn4279(m, N, aM)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto ak
	}
	aN = cc
	goto ai
aj:
	aP = aN
	goto f
D:
	z = E
	goto E
F:
	m.StepsLeft = b - 1
	cs = Fn4887(m, l, e)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		r = z
		s = y
		t = l
		u = c
		v = e
		w = 2
		goto a
	}
	f = cs
	goto G
H:
	F = y
	goto I
J:
	aS = cu
	goto K
L:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(h == 3) != 0 {
		goto al
	}
	n = F
am:
	db = m.G1
	if db == 0 {
		goto an
	}
	a9 = e
ao:
	ah = n
	ai = a9
	goto M
al:
	O = 0
	cx = m.G1
	if cx == 2 {
		goto ap
	}
	i = f
	A = 17997804
	G = O
	aT = O
aq:
	cG = m.G1
	if cG == 2 {
		goto ar
	}
	ae = O
as:
	cN = m.G1
	if cN != 0 {
		goto at
	}
	B = base.B2i32(i == 0)
au:
	cO = m.G1
	if cO == 0 {
		goto av
	}
	aW = O
	Q = G
	R = B
aw:
	cQ = m.G1
	if cQ == 0 {
		goto ax
	}
ay:
	cR = m.G1
	aY = 0
	if base.B2i32(cR == aY)|base.B2i32(ae == aY) != 0 {
		goto az
	}
aA:
	cT = m.G1
	if cT == 0 {
		goto aB
	}
aC:
	cU = m.G1
	if cU == 0 {
		goto aD
	}
	S = Q
	T = R
c:
	cW = m.G1
	if cW == 0 {
		goto aE
	}
	ag = A
aF:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(ae == 1) != 0 {
		goto aG
	}
aH:
	c0 = m.G1
	if c0 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	da = m.G1
	if da == 1 {
		r = z
		s = F
		t = f
		u = c
		v = e
		w = 3
		goto a
	}
	n = a6
	goto am
ap:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 16
	cB = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(P)))
	cD = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(P)+12))
	i = cC
	A = cD
	G = cF
	aT = cE
	goto aq
h:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = a5
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(U))) = i
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = a3
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	a6 = 0
	goto g
ar:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	ae = cM
	goto as
at:
	B = aT
	goto au
av:
	if B != 0 {
		S = G
		T = B
		goto c
	}
	if i&3 != 0 {
		S = G
		T = B
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	if cP&31 != 12 {
		S = G
		T = B
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i+16)))
	aV = aU & -2
	aW = aV
	Q = aU
	R = aV
	goto aw
ax:
	af = aW
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == af {
		goto aC
	}
	aX = *(*int32)(unsafe.Add(a, uint32(af+52)))
	if aX != 0 {
		af = aX
		goto aJ
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2371(m, R, A)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		a2 = A
		a3 = Q
		a4 = R
		a5 = 0
		goto h
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	aZ = i + 20
	if Q&1 != 0 {
		goto aK
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = cV
aL:
	a6 = a0
	goto g
aK:
	a0 = aZ
	goto aL
aE:
	cX = *(*int32)(unsafe.Add(a, uint32(A)))
	ag = cX
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2372(m, i, ag)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cZ = m.G1
	if cZ == a1 {
		a2 = ag
		a3 = S
		a4 = T
		a5 = a1
		goto h
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == -1 {
		goto aM
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a8
	dd = *(*int32)(unsafe.Add(a, uint32(a8+28)))
	*(*int32)(unsafe.Add(a, uint32(dd+144))) = f
	if o < 0 {
		au = z
		av = n
		aw = f
		ax = c
		ay = o
		goto e
	}
	if o != 0 {
		V = n
		p = o
		goto O
	}
	a9 = o
	goto ao
aM:
	dc = 18818292
	a7 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	*(*int32)(unsafe.Add(a, _consts[46])) = a7
	au = dc
	av = n
	aw = f
	ax = a7
	ay = o
	goto e
N:
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	df = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	*(*int32)(unsafe.Add(a, uint32(df+144))) = 2
	Y = z
	ap = ah
	aq = ai
	goto d
P:
	bb = base.B2i32(1073741823 < uint32(p))
	if bb != 0 {
		aj = bb
		goto Q
	}
	bc = 1
	Y = p<<(uint(bc)%32) | bc
	ap = V
	aq = p
	goto d
R:
	ak = 0
	di = m.G1
	if di == 2 {
		goto aN
	}
	H = p
	bd = ak
	be = ak
aO:
	dq = m.G1
	if dq == 2 {
		goto aP
	}
	bf = ak
aQ:
	dx = m.G1
	if dx == 0 {
		goto aR
	}
	W = bd
	X = be
aS:
	dz = m.G1
	bh = 0
	if base.B2i32(dz == bh)|base.B2i32(bf == bh) != 0 {
		goto aT
	}
	q = W
aU:
	dC = m.G1
	if dC == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dN = m.G1
	if dN == 1 {
		r = aj
		s = V
		t = f
		u = c
		v = p
		w = 4
		goto a
	}
	bm = bl
	goto S
aN:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(al)))
	do = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(al)+8))
	H = dn
	bd = do
	be = dp
	goto aO
aW:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = H
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = X
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 12
	bl = 0
	goto i
aP:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bf = dw
	goto aQ
aR:
	bg = H >> 31
	dy = *(*int32)(unsafe.Add(a, _consts[22]))
	W = dy
	X = bg ^ H - bg
	goto aS
aT:
	am = 1
	m.StepsLeft = b - 1
	dA = Fn1604(m, W, am, am)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == am {
		goto aW
	}
	q = dA
	goto aU
aV:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if an&16384 != 0 {
		goto aX
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = X
	bj = an
	bk = 1
aY:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = bk
	if H < 0 {
		goto aZ
	}
a0:
	bl = q
	goto i
aX:
	bi = an&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	bj = bi
	bk = X
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(q))) = bj & -8193
	goto a0
T:
	m.G0 = c + 16
	m.StepsLeft = b
	return Y
V:
	m.StepsLeft = b - 1
	Fn6954(m, Z, 0, 2)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		r = Z
		s = ar
		t = as
		u = c
		v = at
		w = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	dT = *(*int32)(unsafe.Add(a, _consts[46]))
	az = dT
	goto Z
aa:
	bn = 0
	dV = m.G1
	if dV == 2 {
		goto a1
	}
	aa = az
	aA = bn
a2:
	d2 = m.G1
	if d2 == 2 {
		goto a3
	}
	aB = bn
a4:
	d9 = m.G1
	bp = 0
	if base.B2i32(d9 == bp)|base.B2i32(aB == bp) != 0 {
		goto a5
	}
	aC = aa
a6:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(aB == 1) != 0 {
		goto a7
	}
a8:
	ee = m.G1
	if ee == 0 {
		goto a9
	}
ba:
	eo = m.G1
	if eo == 1 {
		r = az
		s = av
		t = aw
		u = ax
		v = ay
		w = 6
		goto a
	}
	goto ab
a1:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 8
	dZ = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	aa = d0
	aA = d1
	goto a2
j:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = bs
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = br
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aA
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 8
	goto ba
a3:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	aB = d8
	goto a4
a5:
	m.StepsLeft = b - 1
	ea = Fn2444(m, aa, aA)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		br = aa
		bs = 0
		goto j
	}
	aC = ea
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn2474(m, aC)
	a = m.M
	b = m.StepsLeft
	bq = 1
	ed = m.G1
	if ed == bq {
		br = aC
		bs = bq
		goto j
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5256(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bD, bE, bF, bG, bH, u, bI, bJ, bK, bL, bM, f, d, ax, r int32
	var ay, bN, bO, bP, bQ, bR, bS, bT, h, bU, bV, az, A, B, bW, bX int32
	var aA, aB, aC, X, Y, bY, aD, bZ, b0, aE, j, Z, b1, C, b2, b3 int32
	var aF, aG, aH, aa, ab, b4, b5, aI, b6, aJ, e, ac, b7, ad, b8, aK int32
	var b9, ae, aL, D, ca, aM, cb, cc, cd, ce, cf, aN, cg, ch, v, aO int32
	var ci, cj, ck, cl, cm, cn, co, af, cp, E, cq, aP, aQ, aR, aS, aT int32
	var ag, F, cr, aU, cs, ct, ah, cu, G, aV, cv, cw, aW, cx, aX, cy int32
	var aY, aZ, a0, cz, cA, cB, cC, cD, cE, a1, cF, cG, cH, H, cI, ai int32
	var cJ, a2, cK, cL, cM, cN, cO, a3, cP, cQ, w, a4, cR, cS, cT, cU int32
	var cV, cW, cX, aj, cY, I, cZ, a5, a6, a7, a8, a9, ak, J, c0, ba int32
	var c1, c2, al, c3, K, bb, c4, c5, bc, c6, bd, c7, be, bf, bg, c8 int32
	var c9, da, db, dc, dd, bh, de, df, dg, L, dh, bi, i, g, am, di int32
	var dj, bj, N, O, dk, an, dl, dm, dn, do, dp, s, dq, dr, ds, dt int32
	var du, dv, ao, P, Q, R, bk, bl, dw, dx, dy, dz, dA, dB, dC, ap int32
	var dD, dE, aq, bm, dF, dG, dH, S, T, ar, dI, bn, bo, dJ, dK, k int32
	var dL, dM, bp, U, V, as, dN, bq, br, bs, dO, bt, bu, bv, bw, dP int32
	var bx, dQ, dR, by, bz, bA, bB, dS, dT, dU, dV, dW, dX, t, dY, dZ int32
	var d0, bC, d1, c, d2, x, d3, d4, d5, d6, W, d7, at, au, d8, d9 int32
	var av, ea, aw, eb, ec, ed, ee, ef, l, n, o, p, q, eg, eh, ei int32
	var ej, ek, el, y, em, en, eo int32
	z = 0
	bD = m.G1
	if bD == 2 {
		goto q
	}
	f = l0
	d = l1
	ax = z
	r = z
	ay = z
r:
	bN = m.G1
	if bN == 2 {
		goto s
	}
	h = z
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
	A = ax
	B = ay
v:
	bW = m.G1
	if bW == 0 {
		goto w
	}
	Y = A
x:
	bY = m.G1
	aD = 0
	if base.B2i32(bY == aD)|base.B2i32(h == aD) != 0 {
		goto y
	}
	aE = f
z:
	j = aE
	Z = Y
g:
	b1 = m.G1
	if b1 != 0 {
		goto A
	}
	C = d & 1
B:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	ab = C
D:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	aJ = d
F:
	e = aJ
	ac = ab
h:
	b7 = m.G1
	if b7 != 0 {
		goto G
	}
	ad = base.B2i32(e&1 == 0)
H:
	b8 = m.G1
	if b8 == 0 {
		goto I
	}
	D = ad
J:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
	ai = j
L:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	bi = e
N:
	i = ai
	g = bi
	am = D
i:
	di = m.G1
	if di == 0 {
		goto O
	}
	N = am
	O = r
P:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	c = N
R:
	d2 = m.G1
	if d2 == 0 {
		goto S
	}
	x = O
T:
	d3 = m.G1
	if d3 == 0 {
		goto U
	}
V:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
e:
	d6 = m.G1
	if d6 == 0 {
		goto X
	}
	W = i
Y:
	d7 = m.G1
	if d7 == 0 {
		goto Z
	}
	au = W
aa:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(h == 6) != 0 {
		goto ab
	}
ac:
	av = au
j:
	ea = m.G1
	if ea != 0 {
		goto ad
	}
	aw = base.B2i32(c == 0)
ae:
	eb = m.G1
	if eb == 0 {
		goto af
	}
ag:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(h == 7) != 0 {
		goto ah
	}
b:
	ef = m.G1
	if ef == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 20
	bH = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = bI
	d = bM
	ax = bJ
	r = bK
	ay = bL
	goto r
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = q
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = B
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 20
	m.StepsLeft = b
	return 0
s:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	h = bT
	goto t
u:
	bV = m.G0
	az = bV - 16
	m.G0 = az
	A = f & 1
	B = az
	goto v
w:
	if A != 0 {
		j = f
		Z = A
		goto g
	}
	bX = base.B2i32(f == 0)
	if f == 0 {
		X = bX
		goto k
	}
	aA = f & 2
	if aA != 0 {
		X = aA
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = base.B2i32(aB&31 == 10)
	if aB&31 == 10 {
		j = f
		Z = aC
		goto g
	}
	X = aC
k:
	Y = X
	goto x
y:
	m.StepsLeft = b - 1
	bZ = Fn4451(m, f)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		l = f
		n = d
		o = Y
		p = r
		q = 0
		goto a
	}
	aE = bZ
	goto z
A:
	C = Z
	goto B
C:
	if C != 0 {
		e = d
		ac = C
		goto h
	}
	b3 = base.B2i32(d == 0)
	if d == 0 {
		aa = b3
		goto l
	}
	aF = d & 2
	if aF != 0 {
		aa = aF
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = base.B2i32(aG&31 == 10)
	if aG&31 == 10 {
		e = d
		ac = aH
		goto h
	}
	aa = aH
l:
	ab = aa
	goto D
E:
	m.StepsLeft = b - 1
	b5 = Fn4451(m, d)
	a = m.M
	b = m.StepsLeft
	aI = 1
	b6 = m.G1
	if b6 == aI {
		l = j
		n = d
		o = ab
		p = r
		q = aI
		goto a
	}
	aJ = b5
	goto F
G:
	ad = ac
	goto H
I:
	if ad == 0 {
		goto aj
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ae = b9 & 32
	if ae != 0 {
		i = j
		g = e
		am = ae
		goto i
	}
	aL = ae
ak:
	D = aL
	goto J
aj:
	aK = base.B2i32(e < 0)
	if e < 0 {
		aL = aK
		goto ak
	}
	i = j
	g = e
	am = aK
	goto i
K:
	aM = 0
	cb = m.G1
	if cb == 2 {
		goto al
	}
	v = j
	aO = aM
am:
	ci = m.G1
	if ci == 2 {
		goto an
	}
	af = aM
ao:
	cp = m.G1
	if cp != 0 {
		goto ap
	}
	E = base.B2i32(v&1 == 0)
aq:
	cq = m.G1
	if cq == 0 {
		goto ar
	}
	ag = v
	F = E
as:
	cr = m.G1
	aU = 0
	if base.B2i32(cr == aU)|base.B2i32(af == aU) != 0 {
		goto at
	}
	ah = ag
au:
	cu = m.G1
	if cu == 0 {
		goto av
	}
	G = ah
	aV = F
aw:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(af == 1) != 0 {
		goto ax
	}
	aX = G
ay:
	cy = m.G1
	if cy == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cI = m.G1
	if cI == 1 {
		l = j
		n = e
		o = D
		p = r
		q = 2
		goto a
	}
	ai = H
	goto L
al:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aN)))
	ch = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	v = cg
	aO = ch
	goto am
m:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = a0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = aY
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aZ
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 8
	H = 0
	goto c
an:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	af = co
	goto ao
ap:
	E = aO
	goto aq
ar:
	if E != 0 {
		G = v
		aV = E
		goto aw
	}
	aP = 0
	aQ = v >> 1
	aR = aP - aQ
	aS = base.B2i32(aQ == -1073741824)
	if aS != aP {
		ag = aS
		F = aR
		goto as
	}
	aT = 1
	H = aR<<(uint(aT)%32) | aT
	goto c
at:
	m.StepsLeft = b - 1
	cs = Fn1621(m, F)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		aY = ag
		aZ = F
		a0 = 0
		goto m
	}
	ah = cs
	goto au
av:
	H = ah
	goto c
ax:
	m.StepsLeft = b - 1
	cw = Fn1658(m, G)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cx = m.G1
	if cx == aW {
		aY = G
		aZ = aV
		a0 = aW
		goto m
	}
	aX = cw
	goto ay
az:
	H = aX
	goto c
M:
	a2 = 0
	cK = m.G1
	if cK == 2 {
		goto aA
	}
	w = e
	a4 = a2
aB:
	cR = m.G1
	if cR == 2 {
		goto aC
	}
	aj = a2
aD:
	cY = m.G1
	if cY != 0 {
		goto aE
	}
	I = base.B2i32(w&1 == 0)
aF:
	cZ = m.G1
	if cZ == 0 {
		goto aG
	}
	ak = w
	J = I
aH:
	c0 = m.G1
	ba = 0
	if base.B2i32(c0 == ba)|base.B2i32(aj == ba) != 0 {
		goto aI
	}
	al = ak
aJ:
	c3 = m.G1
	if c3 == 0 {
		goto aK
	}
	K = al
	bb = J
aL:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(aj == 1) != 0 {
		goto aM
	}
	bd = K
aN:
	c7 = m.G1
	if c7 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dh = m.G1
	if dh == 1 {
		l = ai
		n = e
		o = D
		p = r
		q = 3
		goto a
	}
	bi = L
	goto N
aA:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 8
	cO = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(a3)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	w = cP
	a4 = cQ
	goto aB
n:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = bg
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = be
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bf
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	L = 0
	goto d
aC:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aj = cX
	goto aD
aE:
	I = a4
	goto aF
aG:
	if I != 0 {
		K = w
		bb = I
		goto aL
	}
	a5 = 0
	a6 = w >> 1
	a7 = a5 - a6
	a8 = base.B2i32(a6 == -1073741824)
	if a8 != a5 {
		ak = a8
		J = a7
		goto aH
	}
	a9 = 1
	L = a7<<(uint(a9)%32) | a9
	goto d
aI:
	m.StepsLeft = b - 1
	c1 = Fn1621(m, J)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		be = ak
		bf = J
		bg = 0
		goto n
	}
	al = c1
	goto aJ
aK:
	L = al
	goto d
aM:
	m.StepsLeft = b - 1
	c5 = Fn1658(m, K)
	a = m.M
	b = m.StepsLeft
	bc = 1
	c6 = m.G1
	if c6 == bc {
		be = K
		bf = bb
		bg = bc
		goto n
	}
	bd = c5
	goto aN
aO:
	L = bd
	goto d
O:
	dj = *(*int32)(unsafe.Add(a, _consts[76]))
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bj
	N = dj
	O = bj
	goto P
Q:
	an = 0
	dl = m.G1
	if dl == 2 {
		goto aP
	}
	ao = O
	P = N
	Q = 15
	R = 20
	bk = an
	bl = an
aQ:
	dw = m.G1
	if dw == 2 {
		goto aR
	}
	ap = an
aS:
	dD = m.G1
	if dD == 0 {
		goto aT
	}
	S = ao
	T = bk
	ar = bl
aU:
	dI = m.G1
	bn = 0
	if base.B2i32(dI == bn)|base.B2i32(ap == bn) != 0 {
		goto aV
	}
	k = S
aW:
	dL = m.G1
	dM = m.G1
	if dM != 0 {
		goto aX
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if k&3 != 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if U&31 != 26 {
		goto f
	}
	if U&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U & -131078
	br = U
	bs = bp
aY:
	dO = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	bt = br
	bu = bs
	bv = base.B2i32(dO&64 == 0)
aZ:
	if bv != 0 {
		goto a0
	}
	bw = 1
a1:
	if bw != 0 {
		goto a2
	}
a3:
	dR = m.G1
	if dR == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	d1 = m.G1
	if d1 == 1 {
		l = i
		n = g
		o = N
		p = O
		q = 4
		goto a
	}
	c = bC
	goto R
aP:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 24
	dp = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(s)))
	dr = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(s)+16))
	du = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ao = dq
	P = dv
	Q = dr
	R = ds
	bk = dt
	bl = du
	goto aQ
p:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bB
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ar
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 24
	bC = 0
	goto o
aR:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	ap = dC
	goto aS
aT:
	dE = m.G0
	aq = dE - 16
	m.G0 = aq
	bm = 12
	dF = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+bm)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+328)))
	S = dH
	T = aq
	ar = aq + bm
	goto aU
aV:
	bo = 1
	m.StepsLeft = b - 1
	dJ = Fn2812(m, S, P, Q, bo, R, ar)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bo {
		by = S
		bz = Q
		bA = R
		bB = 0
		goto p
	}
	k = dJ
	goto aW
aX:
	bt = Q
	bu = R
	bv = P
	goto aZ
f:
	V = int32(uint32(bp-12) >> 2)
	as = 127
	dN = base.B2i32(uint32(V) < uint32(as))
	if uint32(V) < uint32(as) {
		goto a5
	}
	bq = as
a6:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = bq<<19 | 1610612736
	br = dN
	bs = V
	goto aY
a5:
	bq = V
	goto a6
a0:
	bw = dL
	goto a1
a2:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(ap == 1) != 0 {
		goto a7
	}
a8:
	goto a3
a7:
	m.StepsLeft = b - 1
	Fn2813(m, k)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dQ = m.G1
	if dQ == bx {
		by = k
		bz = bt
		bA = bu
		bB = bx
		goto p
	}
	goto a8
a4:
	m.G0 = T + 16
	bC = k
	goto o
S:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = i
	x = base.B2i32(i == 0)
	goto T
U:
	if x != 0 {
		goto e
	}
	if i&3 != 0 {
		goto e
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn2819(m, c, i)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		l = i
		n = g
		o = c
		p = x
		q = 5
		goto a
	}
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = g
	W = base.B2i32(g == 0)
	goto Y
Z:
	if W != 0 {
		av = W
		goto j
	}
	at = g & 3
	if at != 0 {
		av = at
		goto j
	}
	au = at
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2819(m, c, g)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		l = au
		n = g
		o = c
		p = x
		q = 6
		goto a
	}
	goto ac
ad:
	aw = av
	goto ae
af:
	if aw != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ec&8 != 0 {
		goto b
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn6784(m, c)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		l = aw
		n = g
		o = c
		p = x
		q = 7
		goto a
	}
	goto b
ai:
	m.G0 = B + 16
	m.StepsLeft = b
	return c
}
func Fn5298(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, bn, bo, bp, bq, br, h, bs, bt, bu, bv, bw, bx, by, i, b int32
	var aE, s, aF, o, aG, bz, bA, bB, bC, bD, bE, bF, t, bG, bH, aH int32
	var aI, aJ, E, u, p, bI, bJ, aK, bK, v, bL, aa, bM, bN, aL, F int32
	var bO, ab, aM, bP, bQ, ac, aN, bR, bS, ad, aO, bT, bU, aP, G, bV int32
	var ae, af, aQ, bW, aR, aS, ag, aT, aU, ah, ai, bX, aV, bY, bZ, aj int32
	var b0, aW, ak, al, b1, b2, H, b3, aX, b4, b5, d, f, am, q, I int32
	var b6, J, b7, aY, b8, b9, an, ca, j, K, k, r, cb, aZ, cc, cd int32
	var ce, cf, cg, w, ch, ci, cj, ck, cl, ao, ap, aq, x, a0, cm, cn int32
	var co, cp, cq, cr, cs, a1, ct, cu, ar, cv, y, g, cw, as, at, cx int32
	var a2, cy, cz, a3, cA, L, a4, a5, cB, a6, z, cC, cD, cE, cF, cG int32
	var cH, cI, A, cJ, cK, cL, a7, cM, e, cN, B, cO, a8, au, N, cP int32
	var a9, ba, cQ, bb, av, cR, cS, cT, aw, ax, ay, az, C, bc, bd, be int32
	var bf, bg, O, P, Q, R, D, cU, bh, cV, cW, cX, cY, cZ, bi, c0 int32
	var c1, aA, bj, c2, c3, c4, c5, c6, c7, c8, bk, c9, da, aB, db, aC int32
	var aD, dc, bl, dd, de, df, dg, dh, di, dj, dk, bm, dl, dm, dn, do int32
	var dp, S, dq, T, U, V, W, X, Y, Z, dr, ds, dt, du, dv, dw int32
	var l, dx, dy, dz int32
	n = 0
	bn = m.G1
	if bn == 2 {
		goto m
	}
	i = l0
	b = l1
	aE = n
	s = n
	aF = n
	o = n
	aG = n
n:
	bz = m.G1
	if bz == 2 {
		goto o
	}
	t = n
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	E = aE
	u = aF
	p = aG
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
	ah = i
	ai = E
t:
	bX = m.G1
	aV = 0
	if base.B2i32(bX == aV)|base.B2i32(t == aV) != 0 {
		goto u
	}
	aj = o
v:
	b0 = m.G1
	if b0 == 0 {
		S = aj
		goto c
	}
	aW = ah
	ak = ai
	al = aj
w:
	b1 = m.G1
	if b1 == 0 {
		goto x
	}
	H = aW
y:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(t == 1) != 0 {
		goto z
	}
A:
	b5 = m.G1
	if b5 == 0 {
		goto B
	}
	d = H
	f = b
	am = ak
	q = u
	I = al
g:
	b6 = m.G1
	if b6 != 0 {
		goto C
	}
	J = base.B2i32(q == 2)
D:
	b7 = m.G1
	if b7 == 0 {
		goto E
	}
	j = J
	K = s
	k = q
	r = I
F:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(t == 2) != 0 {
		goto G
	}
	e = K
H:
	cN = m.G1
	if cN == 0 {
		goto I
	}
	bc = d
	bd = j
	be = e
	bf = k
	bg = r
J:
	O = bc
	P = bd
	Q = be
	R = bf
	D = bg
d:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(t == 3) != 0 {
		goto K
	}
L:
	dp = m.G1
	if dp == 0 {
		goto M
	}
	S = D
c:
	dq = m.G1
	if dq == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 28
	br = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+24))
	by = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = bs
	b = by
	aE = bt
	s = bu
	aF = bv
	o = bw
	aG = bx
	goto n
a:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = Z
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = p
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 28
	m.StepsLeft = c
	return 0
o:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	t = bF
	goto p
q:
	bH = m.G0
	aH = 16
	aI = bH - aH
	m.G0 = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(i+aH)))
	E = base.B2i32(aJ == 0)
	u = aJ
	p = aI
	goto r
s:
	if E != 0 {
		aW = i
		ak = E
		al = o
		goto w
	}
	if b&255 != 14 {
		goto O
	}
P:
	v = 0
	bL = m.G0
	aa = bL - 16
	if b == v {
		goto e
	}
	if b&3 != 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)))
	if bM&31 != 20 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b+16)))
	af = bN
h:
	aQ = i + 16
	bW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	d = i
	f = af
	am = aQ
	q = bW
	I = o
	goto g
f:
	aT = 0
	aU = base.B2i32(b&1 == aT)
	if aU == aT {
		goto Q
	}
	ah = aU
	ai = ag
	goto t
R:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	aS = base.B2i32(aR&31 == 5)
	if aR&31 == 5 {
		d = i
		f = b
		am = aS
		q = u
		I = o
		goto g
	}
	ag = aS
	goto f
O:
	bJ = base.B2i32(b == 0)
	if b == 0 {
		ag = bJ
		goto f
	}
	aK = b & 3
	if aK != 0 {
		ag = aK
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	if bK&31 != 20 {
		goto R
	}
	goto P
e:
	if 44799 < uint32(b) {
		goto S
	}
	aL = 8
T:
	F = int32(uint32(b) >> (uint(aL) % 32))
	if F == 0 {
		ae = v
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(bO) <= uint32(F) {
		ae = v
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ab
	aM = ab + 20
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ab+16))))
	if bP&1 == 0 {
		goto U
	}
	ac = aM
V:
	aN = int32(uint32(F) >> 9)
	bR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(bR) <= uint32(aN) {
		G = v
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(bS+aN<<2)))
	if ad == 0 {
		G = v
		goto j
	}
	aO = ad + 20
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if bT&1 != 0 {
		goto W
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = bU
X:
	G = aP + F&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aa + 12
	if G == 0 {
		goto Y
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G+4)))
	ae = bV
i:
	af = ae
	goto h
S:
	aL = 12
	goto T
U:
	bQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	ac = bQ
	goto V
W:
	aP = aO
	goto X
Y:
	af = 0
	goto h
Q:
	S = b >> 1
	goto c
u:
	m.StepsLeft = c - 1
	bY = Fn4254(m, b)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		T = ah
		U = b
		V = ai
		W = s
		X = u
		Y = o
		Z = 0
		goto a
	}
	aj = bY
	goto v
x:
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	H = b2
	goto y
z:
	m.StepsLeft = c - 1
	Fn2345(m, H, 16887532, 0)
	a = m.M
	c = m.StepsLeft
	aX = 1
	b4 = m.G1
	if b4 == aX {
		T = H
		U = b
		V = ak
		W = s
		X = u
		Y = al
		Z = aX
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	J = am
	goto D
E:
	if J != 0 {
		O = d
		P = J
		Q = s
		R = q
		D = I
		goto d
	}
	aY = f + 16
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if b8&32 != 0 {
		goto Z
	}
	an = aY
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(f+12)))
	j = an + ca
	K = an
	k = q + 20
	r = p + 12
	goto F
Z:
	b9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	an = b9
	goto aa
G:
	aZ = 0
	cc = m.G1
	if cc == 2 {
		goto ab
	}
	ao = k
	ap = K
	aq = j
	x = r
	a0 = aZ
ac:
	cm = m.G1
	if cm == 2 {
		goto ad
	}
	a1 = aZ
ae:
	ct = m.G1
	if ct == 0 {
		goto af
	}
	y = ao
	g = a0
ag:
	cw = m.G1
	if cw == 0 {
		goto ah
	}
	as = ap
	at = aq
ai:
	cx = m.G1
	a2 = 0
	if base.B2i32(cx == a2)|base.B2i32(a1 == a2) != 0 {
		goto aj
	}
	a3 = y
ak:
	cA = m.G1
	if cA == 0 {
		goto al
	}
	a6 = a3
am:
	z = a6
b:
	cC = m.G1
	if cC == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cM = m.G1
	if cM == 1 {
		T = d
		U = f
		V = j
		W = K
		X = k
		Y = r
		Z = 2
		goto a
	}
	e = a7
	goto H
ab:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 20
	cg = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ao = ch
	ap = ci
	aq = cj
	x = ck
	a0 = cl
	goto ac
ao:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(A))) = y
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = g
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 20
	a7 = 0
	goto k
ad:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	a1 = cs
	goto ae
af:
	cu = m.G0
	ar = cu - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(ao+68)))
	y = cv
	g = ar
	goto ag
ah:
	if y != 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = aq
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = ap
		as = g + 8
		at = g + 4
		goto ai
	}
	z = -217
	goto b
aj:
	m.StepsLeft = c - 1
	cy = Fn5818(m, y, as, at)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto ao
	}
	a3 = cy
	goto ak
al:
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if L == 0 {
		goto ap
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(L+8)))
	switch a4 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	cB = *(*int32)(unsafe.Add(a, uint32(L+20)))
	*(*int32)(unsafe.Add(a, uint32(x))) = cB
	a6 = a4
	goto am
ap:
	z = -217
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 16
	z = 1
	goto b
aq:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	z = a5
	goto b
an:
	m.G0 = g + 16
	a7 = z
	goto k
I:
	if e < 0 {
		O = d
		P = j
		Q = e
		R = k
		D = r
		goto d
	}
	switch e {
	case 0:
		O = d
		P = j
		Q = e
		R = k
		D = r
		goto d
	case 1:
		goto as
	default:
	}
	B = d + 36
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	au = e
	N = a8 + e<<2 - 4
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cO&8192 != 0 {
		goto au
	}
	a9 = B
av:
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a9+ba<<2)))
	if cQ != -1 {
		aw = B
		ax = B
		ay = au
		az = N
		C = ba
		goto l
	}
	bb = N - 4
	av = au - 1
	if 0 < av {
		au = av
		N = bb
		goto at
	}
	cR = *(*int32)(unsafe.Add(a, uint32(a8+(e-1)<<2)))
	aw = B
	ax = B
	ay = av
	az = bb
	C = cR
l:
	if 0 < C {
		S = C
		goto c
	}
	bc = aw
	bd = ax
	be = ay
	bf = az
	bg = C
	goto J
as:
	cS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aw = d
	ax = j
	ay = e
	az = k
	C = cT
	goto l
au:
	cP = *(*int32)(unsafe.Add(a, uint32(d+44)))
	a9 = cP
	goto av
K:
	bh = 0
	cV = m.G1
	if cV == 2 {
		goto aw
	}
	aA = f
	bj = bh
ax:
	c2 = m.G1
	if c2 == 2 {
		goto ay
	}
	bk = bh
az:
	c9 = m.G1
	if c9 == 0 {
		goto aA
	}
	aC = aA
	aD = bj
aB:
	dc = m.G1
	bl = 0
	if base.B2i32(dc == bl)|base.B2i32(bk == bl) != 0 {
		goto aC
	}
aD:
	de = m.G1
	if de == 0 {
		goto aE
	}
aF:
	do = m.G1
	if do == 1 {
		T = O
		U = f
		V = P
		W = Q
		X = R
		Y = D
		Z = 3
		goto a
	}
	goto L
aw:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 8
	cZ = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	aA = c0
	bj = c1
	goto ax
aG:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aC
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = aD
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 8
	goto aF
ay:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bk = c8
	goto az
aA:
	da = m.G0
	aB = da - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	db = *(*int32)(unsafe.Add(a, _consts[77]))
	aC = db
	aD = aB
	goto aB
aC:
	m.StepsLeft = c - 1
	Fn2345(m, aC, 16960823, aD)
	a = m.M
	c = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		goto aG
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.G0 = p + 16
	m.StepsLeft = c
	return S
}
func Fn5323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, by, bz, bA, bB, bC, e, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, x, c, v, A, ac, ad, ae, G, af, ag, H, bO, bP, bQ int32
	var bR, bS, bT, bU, h, bV, aD, aE, bW, bX, bY, bZ, b0, aF, b1, b2 int32
	var I, aG, b3, ah, b4, b5, b6, b7, b8, b9, ca, cb, aH, cc, cd, ai int32
	var ce, aI, cf, cg, aj, ch, ci, cj, ck, cl, cm, aJ, cn, co, cp, aK int32
	var cq, d, cr, J, ak, cs, K, ct, aL, L, B, al, cu, aM, cv, N int32
	var cw, cx, cy, cz, cA, O, cB, cC, cD, cE, i, aN, aO, am, cF, cG int32
	var cH, cI, cJ, cK, cL, an, cM, cN, aP, aQ, P, ao, cO, aR, ap, cP int32
	var aS, cQ, cR, aq, cS, aT, cT, cU, cV, cW, aU, Q, ar, as, cX, cY int32
	var aV, cZ, at, c0, c1, aW, aX, aY, aZ, c2, c3, c4, c5, c6, c7, R int32
	var c8, c9, da, a0, a1, db, a2, C, dc, dd, S, T, g, de, a3, df int32
	var dg, dh, a4, j, k, l, di, dj, dk, U, dl, a5, dm, a6, dn, do int32
	var dp, dq, dr, a7, ds, dt, V, a8, du, au, dv, dw, dx, dy, dz, dA int32
	var dB, dC, a9, dD, dE, av, dF, ba, dG, dH, aw, dI, dJ, dK, dL, dM int32
	var dN, bb, dO, dP, dQ, bc, dR, y, dS, dT, bd, be, dU, bf, dV, dW int32
	var dX, dY, dZ, bg, d0, d1, D, bh, d2, d3, d4, d5, d6, d7, d8, bi int32
	var d9, ea, ax, eb, bj, ec, ed, bk, ee, ef, eg, eh, ei, ej, ek, bl int32
	var el, em, en, bm, eo, W, ep, eq, er, es, et, eu, bn, ev, ew, E int32
	var F, ex, ey, ez, eA, eB, eC, eD, ay, eE, bo, eF, bp, bq, eG, eH int32
	var az, eI, X, eJ, eK, aA, eL, eM, br, eN, bs, eO, bt, bu, bv, eP int32
	var eQ, eR, eS, eT, eU, bw, eV, eW, eX, aB, eY, bx, Y, eZ, Z, e0 int32
	var e1, e2, z, e3, aa, aC, e4, e5, ab, e6, n, o, p, q, r, s int32
	var t, u, e7, e8, e9, fa, fb, fc, f, fd, fe, ff int32
	w = 0
	by = m.G1
	if by == 2 {
		goto m
	}
	x = l0
	c = l1
	v = l2
	A = l3
	ac = l4
	ad = l5
	ae = w
	G = w
	af = w
	ag = w
	H = w
n:
	bO = m.G1
	if bO == 2 {
		goto o
	}
	h = w
p:
	bV = m.G1
	aD = 0
	if base.B2i32(bV == aD)|base.B2i32(h == aD) != 0 {
		goto q
	}
	d = ag
r:
	cr = m.G1
	if cr == 0 {
		goto s
	}
	J = ae
	ak = af
t:
	cs = m.G1
	if cs == 0 {
		goto u
	}
	L = J
	B = G
	al = ak
v:
	cu = m.G1
	if B != 0 {
		goto w
	}
	aM = 1
x:
	if aM != 0 {
		goto y
	}
	C = B
z:
	dc = m.G1
	if dc == 0 {
		goto A
	}
	S = L
	T = C
	g = al
b:
	de = m.G1
	if de == 0 {
		goto B
	}
	j = S
	k = T
	l = H
C:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	U = v
E:
	dl = m.G1
	if U != 0 {
		goto F
	}
	a5 = 1
G:
	if a5 == 0 {
		ab = k
		goto c
	}
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	y = U
I:
	dS = m.G1
	dT = m.G1
	if dT != 0 {
		goto J
	}
	bd = base.B2i32(y == d)
K:
	if bd != 0 {
		goto L
	}
	be = 1
M:
	if be != 0 {
		goto N
	}
	Y = c
O:
	eZ = m.G1
	if eZ != 0 {
		goto P
	}
	Z = x + 12
Q:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(h == 6) != 0 {
		goto R
	}
	z = Y
S:
	e3 = m.G1
	if e3 == 0 {
		goto T
	}
	aC = k
U:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(h == 7) != 0 {
		goto V
	}
W:
	ab = aC
c:
	e6 = m.G1
	if e6 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 44
	bC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = bD
	c = bN
	v = bE
	A = bF
	ac = bG
	ad = bH
	ae = bI
	G = bJ
	af = bK
	ag = bL
	H = bM
	goto n
a:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = u
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = t
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 44
	m.StepsLeft = b
	return 0
o:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	h = bU
	goto p
q:
	aE = 0
	bW = m.G1
	if bW == 2 {
		goto Y
	}
	I = c
	aG = aE
Z:
	b3 = m.G1
	if b3 != 0 {
		goto aa
	}
	ah = 0
ab:
	b4 = m.G1
	b5 = m.G1
	if b5 == 2 {
		goto ac
	}
	aH = aE
ad:
	if base.B2i32(b4 == 0)|base.B2i32(aH == 0) != 0 {
		goto ae
	}
	ai = I
af:
	ce = m.G1
	if ce == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cq = m.G1
	if cq == 1 {
		n = c
		o = v
		p = ae
		q = G
		r = af
		s = ag
		t = H
		u = 0
		goto a
	}
	d = aK
	goto r
ah:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ah
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 8
	aK = 0
	goto e
Y:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	I = b1
	aG = b2
	goto Z
aa:
	ah = aG
	goto ab
ac:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aH = cb
	goto ad
ae:
	m.StepsLeft = b - 1
	cc = Fn1919(m, I)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto ah
	}
	ai = cc
	goto af
ag:
	if ai < 0 {
		aj = ah
		goto f
	}
	aI = ai & 16777215
	cf = *(*int32)(unsafe.Add(a, _consts[28]))
	if cf <= aI {
		aj = 0
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aI<<4)+uint32(_consts[29])))
	aj = cg
f:
	aK = aj
	goto e
s:
	J = base.B2i32(v&32 == 0)
	ak = d
	goto t
u:
	if J != 0 {
		S = J
		T = G
		g = ak
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[27]))
	ct = base.B2i32(d == K)
	if d == K {
		S = K
		T = ct
		g = d
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	L = K
	B = aL & 3145728
	al = aL
	goto v
w:
	aM = cu
	goto x
y:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 1) != 0 {
		goto ai
	}
	a2 = B
aj:
	C = a2
	goto z
ai:
	N = 0
	cw = m.G1
	if cw == 2 {
		goto ak
	}
	i = c
	aN = N
	aO = N
	am = N
al:
	cF = m.G1
	if cF == 2 {
		goto am
	}
	an = N
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	P = aN
	ao = aO
ap:
	cO = m.G1
	if P != 0 {
		goto aq
	}
	aR = 1
ar:
	ap = 0
	cP = m.G1
	if base.B2i32(cP == ap)|base.B2i32(an == ap) != 0 {
		goto as
	}
	aS = ap
at:
	if aS != 0 {
		goto au
	}
	aq = ao
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	Q = P
	ar = aq
	as = am
ax:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(an == 1) != 0 {
		goto ay
	}
	at = Q
az:
	c0 = m.G1
	if c0 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = 1
	db = m.G1
	if db == a1 {
		n = c
		o = v
		p = L
		q = B
		r = al
		s = d
		t = H
		u = a1
		goto a
	}
	a2 = a0
	goto aj
ak:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(O)))
	cC = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	i = cB
	aN = cE
	aO = cC
	am = cD
	goto al
h:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aZ
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aY
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	a0 = 0
	goto g
am:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	an = cL
	goto an
ao:
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = 127
	aQ = int32(uint32(cN)>>22) & aP
	P = base.B2i32(aQ != aP)
	ao = aQ
	goto ap
aq:
	aR = cO
	goto ar
as:
	aS = aR
	goto at
au:
	m.StepsLeft = b - 1
	cQ = Fn1919(m, i)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		aW = P
		aX = ao
		aY = am
		aZ = 0
		goto h
	}
	aq = cQ
	goto av
aw:
	aT = i + 16
	m.StepsLeft = b - 1
	cT = Fn1926(m, aq)
	a = m.M
	b = m.StepsLeft
	cU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if cV&32 != 0 {
		goto aB
	}
	aU = aT
aC:
	Q = aU
	ar = cT
	as = cU
	goto ax
aB:
	cW = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cW
	goto aC
ay:
	m.StepsLeft = b - 1
	cY = Fn5894(m, Q, as, ar)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cZ = m.G1
	if cZ == aV {
		aW = Q
		aX = ar
		aY = as
		aZ = aV
		goto h
	}
	at = cY
	goto az
aA:
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c1&-3145729 | at
	a0 = at
	goto g
A:
	dd = base.B2i32(C == 1048576)
	if C == 1048576 {
		S = dd
		T = C
		g = L
		goto b
	}
	base.MemoryCopy(m, A, int32(16786655), int32(70))
	m.StepsLeft = b
	return -1
B:
	a3 = c + 16
	df = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dg&32 != 0 {
		goto aD
	}
	a4 = a3
aE:
	j = a4
	k = -1
	l = df
	goto C
aD:
	dh = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = dh
	goto aE
D:
	m.StepsLeft = b - 1
	dj = Fn5326(m, x, j, l, g, v, A, ac, ad)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		n = c
		o = v
		p = j
		q = k
		r = g
		s = d
		t = l
		u = 2
		goto a
	}
	U = dj
	goto E
F:
	a5 = dl
	goto G
H:
	a6 = 0
	dn = m.G1
	if dn == 2 {
		goto aF
	}
	V = x
	a8 = a6
aG:
	du = m.G1
	if du != 0 {
		goto aH
	}
	au = 0
aI:
	dv = m.G1
	dw = m.G1
	if dw == 2 {
		goto aJ
	}
	a9 = a6
aK:
	if base.B2i32(dv == 0)|base.B2i32(a9 == 0) != 0 {
		goto aL
	}
	av = V
aM:
	dF = m.G1
	if dF == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dR = m.G1
	if dR == 1 {
		n = c
		o = U
		p = j
		q = k
		r = g
		s = d
		t = l
		u = 3
		goto a
	}
	y = bc
	goto I
aO:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = V
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = au
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	bc = 0
	goto i
aF:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(a7)))
	dt = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	V = ds
	a8 = dt
	goto aG
aH:
	au = a8
	goto aI
aJ:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	a9 = dC
	goto aK
aL:
	m.StepsLeft = b - 1
	dD = Fn1919(m, V)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto aO
	}
	av = dD
	goto aM
aN:
	if av < 0 {
		aw = au
		goto j
	}
	ba = av & 16777215
	dG = *(*int32)(unsafe.Add(a, _consts[28]))
	if dG <= ba {
		aw = 0
		goto j
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[29])))
	aw = dH
j:
	bc = aw
	goto i
J:
	bd = A
	goto K
L:
	be = dS
	goto M
N:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(h == 4) != 0 {
		goto aP
	}
	W = c
aQ:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(h == 5) != 0 {
		goto aR
	}
	bx = W
aS:
	Y = bx
	goto O
aP:
	bf = 0
	dV = m.G1
	if dV == 2 {
		goto aT
	}
	D = c
	bh = bf
aU:
	d2 = m.G1
	if d2 == 2 {
		goto aV
	}
	bi = bf
aW:
	d9 = m.G1
	if d9 == 0 {
		goto aX
	}
	ax = bh
aY:
	eb = m.G1
	bj = 0
	if base.B2i32(eb == bj)|base.B2i32(bi == bj) != 0 {
		goto aZ
	}
	bk = D
a0:
	ee = m.G1
	if ee == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eo = m.G1
	if eo == 1 {
		n = c
		o = y
		p = j
		q = k
		r = g
		s = d
		t = l
		u = 4
		goto a
	}
	W = bm
	goto aQ
aT:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 8
	dZ = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bg)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	D = d0
	bh = d1
	goto aU
a2:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = D
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = ax
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 8
	bm = 0
	goto k
aV:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bi = d8
	goto aW
aX:
	m.StepsLeft = b - 1
	ea = Fn4410(m, D)
	a = m.M
	b = m.StepsLeft
	ax = ea
	goto aY
aZ:
	m.StepsLeft = b - 1
	ec = Fn5911(m, ax, D)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto a2
	}
	bk = ec
	goto a0
a1:
	bm = bk
	goto k
aR:
	eq = m.G1
	if eq == 2 {
		goto a3
	}
	E = W
	F = y
a4:
	ex = m.G1
	if ex == 2 {
		goto a5
	}
	ay = 0
a6:
	eE = m.G1
	if F != 0 {
		goto a7
	}
	bo = 1
a8:
	if bo != 0 {
		goto a9
	}
	X = E
ba:
	eJ = m.G1
	if eJ == 0 {
		goto bb
	}
	aA = F
bc:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(ay == 1) != 0 {
		goto bd
	}
	bs = X
be:
	eO = m.G1
	if eO == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eY = m.G1
	if eY == 1 {
		n = W
		o = y
		p = j
		q = k
		r = g
		s = d
		t = l
		u = 5
		goto a
	}
	bx = aB
	goto aS
a3:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 8
	eu = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(bn)))
	ew = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	E = ev
	F = ew
	goto a4
l:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bv
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bt
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = bu
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 8
	aB = 0
	goto d
a5:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	ay = eD
	goto a6
a7:
	bo = eE
	goto a8
a9:
	eF = m.G1
	bp = 0
	if base.B2i32(eF == bp)|base.B2i32(ay == bp) != 0 {
		goto bg
	}
	az = E
bh:
	eI = m.G1
	if eI == 0 {
		goto bi
	}
	X = az
	goto ba
bg:
	bq = 0
	m.StepsLeft = b - 1
	eG = Fn1948(m, E, bq)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		bt = E
		bu = F
		bv = bq
		goto l
	}
	az = eG
	goto bh
bi:
	aB = az
	goto d
bb:
	eK = *(*int32)(unsafe.Add(a, uint32(F+68)))
	aA = eK & 16777215
	goto bc
bd:
	m.StepsLeft = b - 1
	eM = Fn1948(m, X, aA)
	a = m.M
	b = m.StepsLeft
	br = 1
	eN = m.G1
	if eN == br {
		bt = X
		bu = aA
		bv = br
		goto l
	}
	bs = eM
	goto be
bf:
	aB = bs
	goto d
P:
	Z = y
	goto Q
R:
	m.StepsLeft = b - 1
	e1 = Fn5880(m, Y)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		n = Y
		o = Z
		p = j
		q = k
		r = g
		s = d
		t = l
		u = 6
		goto a
	}
	z = e1
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(Z))) = z
	aa = 0
	if z == aa {
		ab = aa
		goto c
	}
	if z&3 != 0 {
		ab = aa
		goto c
	}
	aC = aa
	goto U
V:
	m.StepsLeft = b - 1
	Fn2819(m, x, z)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		n = z
		o = Z
		p = j
		q = aC
		r = g
		s = d
		t = l
		u = 7
		goto a
	}
	goto W
X:
	m.StepsLeft = b
	return ab
}
func Fn5339(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var x, ar, as, at, au, av, n, aw, ax, ay, az, aA, c, e, T, o int32
	var U, aB, aC, aD, aE, aF, aG, aH, f, aI, aJ, V, y, p, aK, W int32
	var z, A, q, aL, X, aM, Y, aN, aO, aP, Z, I, aQ, aa, ab, B int32
	var r, aR, aS, ac, aT, C, aU, aV, ad, J, s, l, aW, aX, aY, aZ int32
	var ae, af, K, a0, a1, a2, a3, a4, a5, ag, a6, a7, L, D, a8, a9 int32
	var ba, bb, bc, bd, be, N, bf, ah, bg, bh, O, bi, bj, ai, bk, aj int32
	var ak, bl, bm, bn, bo, bp, bq, al, br, bs, bt, bu, bv, am, bw, bx int32
	var by, E, F, bz, bA, bB, bC, t, u, v, bD, bE, bF, P, Q, R int32
	var bG, bH, G, bI, bJ, bK, an, ao, H, ap, bL, bM, aq, b, S, bN int32
	var bO, bP, g, h, i, j, k, bQ, bR, bS, bT, bU, bV, w, bW, bX int32
	var bY int32
	var bZ int64
	_ = bj
	x = 0
	ar = m.G1
	if ar == 2 {
		goto h
	}
	c = l0
	e = l1
	T = x
	o = x
	U = x
i:
	aB = m.G1
	if aB == 2 {
		goto j
	}
	f = x
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	y = T
	p = U
m:
	aK = m.G1
	if aK == 0 {
		goto n
	}
	A = y
	q = o
o:
	aL = m.G1
	if q != 0 {
		goto p
	}
	X = 1
q:
	if X != 0 {
		goto r
	}
	I = A
s:
	aQ = m.G1
	if aQ == 0 {
		goto t
	}
	B = I
	r = q
u:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	C = B
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	s = C
	l = r
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
A:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
c:
	aZ = m.G1
	if aZ == 0 {
		goto C
	}
	K = s
D:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
F:
	bv = m.G1
	if bv == 0 {
		goto G
	}
	E = e
	F = K
H:
	bz = m.G1
	if bz == 0 {
		goto I
	}
J:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
d:
	bC = m.G1
	if bC == 0 {
		goto L
	}
	t = E
	u = F
	v = l
e:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	bF = m.G1
	if bF == 0 {
		goto O
	}
	P = t
	Q = u
	R = v
P:
	bG = m.G1
	if bG == 0 {
		goto Q
	}
	G = c
R:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
T:
	bK = m.G1
	if bK == 0 {
		goto U
	}
	an = G
	ao = P
	H = Q
	ap = R
V:
	bL = m.G1
	if bL == 0 {
		goto W
	}
	S = an
X:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 7) != 0 {
		goto Y
	}
Z:
	bP = m.G1
	if bP == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+12))
	az = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aw
	e = aA
	T = ax
	o = ay
	U = az
	goto i
b:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = k
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = p
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 20
	m.StepsLeft = d
	return 0
j:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	f = aH
	goto k
l:
	aJ = m.G0
	V = aJ - 16
	m.G0 = V
	y = base.B2i32(c == 0)
	p = V
	goto m
n:
	if y != 0 {
		t = e
		u = y
		v = o
		goto e
	}
	W = c & 3
	if W != 0 {
		t = e
		u = W
		v = o
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&2048 != 0 {
		t = e
		u = z
		v = o
		goto e
	}
	A = z
	q = base.B2i32(z&16415 != 16389)
	goto o
p:
	X = aL
	goto q
r:
	aM = m.G1
	Y = 0
	if base.B2i32(aM == Y)|base.B2i32(f == Y) != 0 {
		goto ab
	}
ac:
	aO = m.G1
	if aO != 0 {
		goto ad
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aP
ae:
	I = Z
	goto s
ab:
	m.StepsLeft = d - 1
	Fn5918(m, c)
	a = m.M
	d = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		g = c
		h = e
		i = A
		j = q
		k = 0
		goto b
	}
	goto ac
ad:
	Z = A
	goto ae
t:
	aa = I & 131072
	if aa != 0 {
		P = e
		Q = aa
		R = q
		goto P
	}
	ab = 20
	B = c + ab
	r = e + ab
	goto u
v:
	m.StepsLeft = d - 1
	aS = Fn5415(m, B, r)
	a = m.M
	d = m.StepsLeft
	ac = 1
	aT = m.G1
	if aT == ac {
		g = c
		h = e
		i = B
		j = r
		k = ac
		goto b
	}
	C = aS
	goto w
x:
	if C != 0 {
		an = c
		ao = e
		H = C
		ap = r
		goto V
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aV | 131072
	ad = 12
	J = *(*int32)(unsafe.Add(a, uint32(e+ad)))
	*(*int32)(unsafe.Add(a, uint32(c+ad))) = J
	s = J
	l = base.B2i32(J == 0)
	goto y
z:
	if l != 0 {
		goto c
	}
	if s&3 != 0 {
		goto c
	}
	goto A
B:
	m.StepsLeft = d - 1
	Fn2819(m, c, s)
	a = m.M
	d = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		g = c
		h = e
		i = s
		j = l
		k = 2
		goto b
	}
	goto c
C:
	ae = 404
	af = c + ae
	bZ = *(*int64)(unsafe.Add(a, uint32(e+ae)))
	*(*int64)(unsafe.Add(a, uint32(af))) = bZ
	K = af
	goto D
E:
	a1 = m.G1
	if a1 == 2 {
		goto af
	}
	L = c
	D = e
ag:
	a8 = m.G1
	if a8 == 2 {
		goto ah
	}
	N = 0
ai:
	bf = m.G1
	ah = 0
	if base.B2i32(bf == ah)|base.B2i32(N == ah) != 0 {
		goto aj
	}
	O = D
ak:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(N == 1) != 0 {
		goto al
	}
f:
	bu = m.G1
	if bu == 1 {
		g = c
		h = e
		i = K
		j = l
		k = 3
		goto b
	}
	goto F
af:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 8
	a5 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	L = a6
	D = a7
	goto ag
g:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ak
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(al))) = L
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 8
	goto f
ah:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	N = be
	goto ai
aj:
	m.StepsLeft = d - 1
	bg = Fn1919(m, D)
	a = m.M
	d = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		aj = D
		ak = 0
		goto g
	}
	O = bg
	goto ak
al:
	m.StepsLeft = d - 1
	bj = Fn1948(m, L, O)
	a = m.M
	d = m.StepsLeft
	ai = 1
	bk = m.G1
	if bk == ai {
		aj = O
		ak = ai
		goto g
	}
	goto f
G:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c))) = am | bw&327680
	bx = *(*int32)(unsafe.Add(a, uint32(c+4)))
	by = *(*int32)(unsafe.Add(a, _consts[78]))
	E = base.B2i32(bx != by)
	F = am
	goto H
I:
	if E != 0 {
		goto d
	}
	if F&2048 != 0 {
		goto d
	}
	goto J
K:
	m.StepsLeft = d - 1
	Fn6784(m, c)
	a = m.M
	d = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		g = c
		h = E
		i = F
		j = l
		k = 4
		goto b
	}
	goto d
L:
	m.G0 = p + 16
	m.StepsLeft = d
	return c
M:
	m.StepsLeft = d - 1
	Fn2455(m, c)
	a = m.M
	d = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		g = c
		h = t
		i = u
		j = v
		k = 5
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	G = bH
	goto R
S:
	m.StepsLeft = d - 1
	Fn2345(m, G, 16821611, 0)
	a = m.M
	d = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		g = G
		h = P
		i = Q
		j = R
		k = 6
		goto b
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bM = *(*int32)(unsafe.Add(a, _consts[79]))
	if 0 <= H {
		goto am
	}
	switch H + 403 {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	default:
	case 177:
		goto ar
	case 178:
		goto as
	case 179:
		goto at
	case 180:
		goto au
	case 182:
		goto av
	case 183:
		goto aw
	case 184:
		goto ax
	case 185:
		goto ay
	case 186:
		goto az
	case 187:
		goto aA
	case 188:
		goto aB
	case 189:
		goto aC
	case 191:
		goto aD
	case 192:
		goto aE
	case 193:
		goto aF
	case 194:
		goto aG
	case 195:
		goto aH
	case 197:
		goto aI
	case 198:
		goto aJ
	case 200:
		goto aK
	case 201:
		goto aL
	case 202:
		goto aM
	case 203:
		goto aN
	case 279:
		goto aO
	case 280:
		goto aP
	case 281:
		goto aQ
	case 282:
		goto aR
	case 284:
		goto aS
	case 285:
		goto aT
	case 286:
		goto aU
	case 287:
		goto aV
	case 289:
		goto aW
	case 290:
		goto aX
	case 291:
		goto aY
	case 293:
		goto aZ
	case 294:
		goto a0
	case 295:
		goto a1
	case 297:
		goto a2
	case 298:
		goto a3
	case 299:
		goto a4
	case 300:
		goto a5
	case 301:
		goto a6
	case 303:
		goto a7
	case 373:
		goto a8
	case 382:
		goto a9
	case 387:
		goto ba
	case 388:
		goto bb
	case 389:
		goto bc
	case 390:
		goto bd
	case 391:
		goto be
	case 392:
		goto bf
	case 397:
		goto bg
	case 398:
		goto bh
	case 401:
		goto bi
	case 402:
		aq = 16843305
		goto bj
	}
	aq = 16866909
bj:
	b = aq
a:
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	S = bM
	goto X
am:
	b = 0
	goto a
an:
	b = 16800941
	goto a
ao:
	b = 16829201
	goto a
ap:
	b = 16851445
	goto a
aq:
	b = 16851313
	goto a
aF:
	b = 16881127
	goto a
ar:
	b = 16834412
	goto a
as:
	b = 16840627
	goto a
at:
	b = 16796136
	goto a
au:
	b = 16777279
	goto a
av:
	b = 16830576
	goto a
aw:
	b = 16835690
	goto a
ax:
	b = 16913920
	goto a
ay:
	b = 16870727
	goto a
az:
	b = 16870758
	goto a
aA:
	b = 16913864
	goto a
aB:
	b = 16913896
	goto a
aC:
	b = 16777591
	goto a
aD:
	b = 16851420
	goto a
aE:
	b = 16797918
	goto a
aG:
	b = 16936903
	goto a
aH:
	b = 16860044
	goto a
aI:
	b = 16845417
	goto a
aJ:
	b = 16881210
	goto a
aK:
	b = 16799223
	goto a
aL:
	b = 16864941
	goto a
aM:
	b = 16864909
	goto a
aN:
	b = 16820102
	goto a
aO:
	b = 16826139
	goto a
aP:
	b = 16777244
	goto a
aQ:
	b = 16873270
	goto a
aR:
	b = 16857773
	goto a
aS:
	b = 16826753
	goto a
aT:
	b = 16821829
	goto a
aU:
	b = 16802378
	goto a
aV:
	b = 16802350
	goto a
aW:
	b = 16875401
	goto a
aX:
	b = 16880902
	goto a
aY:
	b = 16799046
	goto a
aZ:
	b = 16865616
	goto a
a0:
	b = 16782265
	goto a
a1:
	b = 16782293
	goto a
a2:
	b = 16834856
	goto a
a3:
	b = 16887383
	goto a
a4:
	b = 16858221
	goto a
a5:
	b = 16799086
	goto a
a6:
	b = 16799029
	goto a
a7:
	b = 16871543
	goto a
a8:
	b = 16788765
	goto a
a9:
	b = 16793205
	goto a
ba:
	b = 16816057
	goto a
bb:
	b = 16816034
	goto a
bc:
	b = 16935778
	goto a
bd:
	b = 16935804
	goto a
be:
	b = 16935739
	goto a
bf:
	b = 16935711
	goto a
bg:
	b = 16935757
	goto a
bh:
	b = 16778922
	goto a
bi:
	b = 16828500
	goto a
Y:
	m.StepsLeft = d - 1
	Fn2345(m, S, 16810140, p)
	a = m.M
	d = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = S
		h = ao
		i = H
		j = ap
		k = 7
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5377(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bo, bp, bq, br, bs, q, bt, bu, bv, bw, bx, by, d, B, at int32
	var au, r, s, bz, bA, bB, bC, bD, bE, bF, e, bG, av, aw, Z, w int32
	var bH, ax, bI, bJ, c, bK, bL, C, bM, bN, ay, bO, D, E, az, bP int32
	var F, aA, aB, aC, aa, ab, ac, bQ, ad, aD, bR, bS, bT, bU, bV, aE int32
	var bW, bX, G, aF, bY, bZ, b0, b1, b2, b3, b4, aG, b5, b6, H, I int32
	var b7, aH, b8, b9, aI, ca, cb, cc, cd, ce, cf, cg, aJ, ch, ci, cj int32
	var aK, aL, ck, ae, cl, aM, af, ag, ah, cm, cn, J, co, cp, cq, ai int32
	var K, L, N, cr, cs, O, ct, cu, cv, f, g, x, t, cw, cx, aN int32
	var aO, cy, aj, cz, cA, cB, cC, cD, ak, cE, cF, cG, y, aP, aQ, cH int32
	var cI, cJ, cK, cL, cM, cN, aR, cO, aS, cP, P, Q, cQ, aT, al, cR int32
	var cS, h, cT, am, aU, cU, aV, aW, cV, cW, cX, cY, cZ, c0, an, c1 int32
	var c2, c3, aX, c4, aY, c5, c6, aZ, R, S, c7, c8, c9, a0, a1, z int32
	var a2, da, a3, db, ao, dc, dd, de, df, dg, ap, dh, di, dj, A, a4 int32
	var a5, dk, dl, dm, dn, do, dp, dq, a6, dr, a7, ds, T, U, dt, a8 int32
	var aq, du, dv, i, dw, ar, a9, dx, ba, bb, dy, dz, dA, dB, dC, dD int32
	var as, dE, dF, dG, bc, dH, bd, V, dI, be, dJ, dK, dL, dM, dN, bf int32
	var dO, dP, W, bg, dQ, dR, dS, dT, dU, dV, dW, bh, dX, dY, X, Y int32
	var dZ, bi, d0, d1, bj, d2, d3, d4, d5, d6, d7, d8, bk, d9, ea, eb int32
	var bl, ec, bm, bn, ed, j, k, l, n, o, p, ee, ef, eg, eh, ei int32
	var ej, u, ek, el, em int32
	v = 0
	bo = m.G1
	if bo == 2 {
		goto h
	}
	d = l0
	B = l1
	at = v
	au = v
	r = v
	s = v
i:
	bz = m.G1
	if bz == 2 {
		goto j
	}
	e = v
k:
	bG = m.G1
	if bG == 0 {
		goto l
	}
	Z = at
	w = au
m:
	bH = m.G1
	ax = 0
	if base.B2i32(bH == ax)|base.B2i32(e == ax) != 0 {
		goto n
	}
	c = B
o:
	bK = m.G1
	if bK == 0 {
		goto p
	}
	C = Z
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	aa = C
	ab = r
	ac = s
s:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	ae = d
u:
	cl = m.G1
	if cl == 0 {
		bn = ae
		goto v
	}
	aM = ae
	af = aa
	ag = ab
	ah = ac
w:
	cm = m.G1
	if cm == 0 {
		goto x
	}
	J = aM
y:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	cq = m.G1
	if cq == 0 {
		goto B
	}
	ai = J
	K = af
	L = ag
	N = ah
b:
	cr = m.G1
	if cr == 0 {
		goto C
	}
	O = ai
D:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
F:
	cv = m.G1
	if cv == 0 {
		goto G
	}
	f = O
	g = K
	x = L
	t = N
c:
	cw = m.G1
	cx = m.G1
	if cx != 0 {
		goto H
	}
	aN = base.B2i32(1073741823 < uint32(g))
I:
	if cw|aN == 0 {
		goto J
	}
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	aY = g
L:
	c5 = m.G1
	if c5 == 0 {
		goto M
	}
	aZ = x
N:
	R = aY
	S = aZ
O:
	c7 = m.G1
	if c7 != 0 {
		goto P
	}
	if S&8192 != 0 {
		goto Q
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	a0 = c9<<2 + f + 36
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+c<<2)))
	z = a1
	a2 = base.B2i32(a1+1073741824 < 0)
S:
	da = m.G1
	if a2|da == 0 {
		goto T
	}
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
	bd = z
V:
	V = bd
W:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
	bm = V
Y:
	bn = bm
v:
	ed = m.G1
	if ed == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
	d = bt
	B = by
	at = bu
	au = bv
	r = bw
	s = bx
	goto i
a:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = p
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = o
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 24
	m.StepsLeft = b
	return 0
j:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	e = bF
	goto k
l:
	av = m.G0
	aw = av - 16
	m.G0 = aw
	Z = av
	w = aw
	goto m
n:
	m.StepsLeft = b - 1
	bI = Fn5298(m, d, B)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		j = d
		k = B
		l = Z
		n = r
		o = s
		p = 0
		goto a
	}
	c = bI
	goto o
p:
	bL = *(*int32)(unsafe.Add(a, uint32(d+16)))
	C = base.B2i32(bL == 0)
	goto q
r:
	if C != 0 {
		aM = d
		af = C
		ag = r
		ah = s
		goto w
	}
	bN = base.B2i32(c < 0)
	if c < 0 {
		ai = d
		K = bN
		L = r
		N = s
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bO = base.B2i32(ay <= c)
	if ay <= c {
		ai = d
		K = bO
		L = r
		N = s
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&8192 == 0 {
		goto aa
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d+44)))
	F = *(*int32)(unsafe.Add(a, uint32(bP+c<<2)))
	aA = base.B2i32(0 <= F)
	if 0 <= F {
		f = d
		g = F
		x = D
		t = aA
		goto c
	}
	aB = F
	aC = aA
ab:
	aa = aB
	ab = D
	ac = aC
	goto s
aa:
	E = *(*int32)(unsafe.Add(a, uint32(c<<2+d+36)))
	az = base.B2i32(E < 0)
	if E < 0 {
		aB = E
		aC = az
		goto ab
	}
	f = d
	g = E
	x = D
	t = az
	goto c
t:
	ad = 2
	aD = 0
	bR = m.G1
	if bR == ad {
		goto ac
	}
	G = ad
	aF = aD
ad:
	bY = m.G1
	if bY == 2 {
		goto ae
	}
	aG = aD
af:
	b5 = m.G1
	if b5 == 0 {
		goto ag
	}
	I = aF
ah:
	b7 = m.G1
	aH = 0
	if base.B2i32(b7 == aH)|base.B2i32(aG == aH) != 0 {
		goto ai
	}
	aI = G
aj:
	ca = m.G1
	if ca == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aL = 1
	ck = m.G1
	if ck == aL {
		j = d
		k = c
		l = aa
		n = ab
		o = ac
		p = aL
		goto a
	}
	ae = aK
	goto u
ac:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aE)))
	bX = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	G = bW
	aF = bX
	goto ad
al:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = G
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = I
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	aK = 0
	goto d
ae:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aG = b4
	goto af
ag:
	b6 = m.G0
	H = b6 - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(H))) = ad
	I = H
	goto ah
ai:
	m.StepsLeft = b - 1
	b8 = Fn1416(m, 2, I)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto al
	}
	aI = b8
	goto aj
ak:
	m.G0 = I + 16
	aK = aI
	goto d
x:
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	J = cn
	goto y
z:
	m.StepsLeft = b - 1
	Fn2345(m, J, 16887532, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		j = J
		k = c
		l = af
		n = ag
		o = ah
		p = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	cs = *(*int32)(unsafe.Add(a, _consts[77]))
	O = cs
	goto D
E:
	m.StepsLeft = b - 1
	Fn2345(m, O, 16803948, w)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		j = O
		k = c
		l = K
		n = L
		o = N
		p = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aN = t
	goto I
J:
	aO = 1
	R = g<<(uint(aO)%32) | aO
	S = x
	goto O
K:
	aj = 0
	cz = m.G1
	if cz == 2 {
		goto am
	}
	y = g
	aP = aj
	aQ = aj
an:
	cH = m.G1
	if cH == 2 {
		goto ao
	}
	aR = aj
ap:
	cO = m.G1
	if cO == 0 {
		goto aq
	}
	P = aP
	Q = aQ
ar:
	cQ = m.G1
	aT = 0
	if base.B2i32(cQ == aT)|base.B2i32(aR == aT) != 0 {
		goto as
	}
	h = P
at:
	cT = m.G1
	if cT == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c4 = m.G1
	if c4 == 1 {
		j = f
		k = c
		l = g
		n = x
		o = t
		p = 4
		goto a
	}
	aY = aX
	goto L
am:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(ak)))
	cF = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	y = cE
	aP = cF
	aQ = cG
	goto an
av:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(an))) = y
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = Q
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 12
	aX = 0
	goto e
ao:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aR = cN
	goto ap
aq:
	aS = y >> 31
	cP = *(*int32)(unsafe.Add(a, _consts[22]))
	P = cP
	Q = aS ^ y - aS
	goto ar
as:
	al = 1
	m.StepsLeft = b - 1
	cR = Fn1604(m, P, al, al)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == al {
		goto av
	}
	h = cR
	goto at
au:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if am&16384 != 0 {
		goto aw
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = Q
	aV = am
	aW = 1
ax:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = aW
	if y < 0 {
		goto ay
	}
az:
	aX = h
	goto e
aw:
	aU = am&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	aV = aU
	aW = Q
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(h))) = aV & -8193
	goto az
M:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = c6
	goto N
P:
	z = f
	a2 = c
	goto S
Q:
	c8 = *(*int32)(unsafe.Add(a, uint32(f+48)))
	a0 = c8
	goto R
T:
	a3 = 1
	V = z<<(uint(a3)%32) | a3
	goto W
U:
	ao = 0
	dc = m.G1
	if dc == 2 {
		goto aA
	}
	A = z
	a4 = ao
	a5 = ao
aB:
	dk = m.G1
	if dk == 2 {
		goto aC
	}
	a6 = ao
aD:
	dr = m.G1
	if dr == 0 {
		goto aE
	}
	T = a4
	U = a5
aF:
	dt = m.G1
	a8 = 0
	if base.B2i32(dt == a8)|base.B2i32(a6 == a8) != 0 {
		goto aG
	}
	i = T
aH:
	dw = m.G1
	if dw == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dH = m.G1
	if dH == 1 {
		j = z
		k = c
		l = R
		n = S
		o = t
		p = 5
		goto a
	}
	bd = bc
	goto V
aA:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(ap)))
	di = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	A = dh
	a4 = di
	a5 = dj
	goto aB
aJ:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(as))) = A
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = U
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 12
	bc = 0
	goto f
aC:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	a6 = dq
	goto aD
aE:
	a7 = A >> 31
	ds = *(*int32)(unsafe.Add(a, _consts[22]))
	T = ds
	U = a7 ^ A - a7
	goto aF
aG:
	aq = 1
	m.StepsLeft = b - 1
	du = Fn1604(m, T, aq, aq)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == aq {
		goto aJ
	}
	i = du
	goto aH
aI:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if ar&16384 != 0 {
		goto aK
	}
	dx = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = U
	ba = ar
	bb = 1
aL:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bb
	if A < 0 {
		goto aM
	}
aN:
	bc = i
	goto f
aK:
	a9 = ar&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	ba = a9
	bb = U
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(i))) = ba & -8193
	goto aN
X:
	be = 0
	dJ = m.G1
	if dJ == 2 {
		goto aO
	}
	W = V
	bg = be
aP:
	dQ = m.G1
	if dQ == 2 {
		goto aQ
	}
	bh = be
aR:
	dX = m.G1
	if dX == 0 {
		goto aS
	}
	Y = bg
aT:
	dZ = m.G1
	bi = 0
	if base.B2i32(dZ == bi)|base.B2i32(bh == bi) != 0 {
		goto aU
	}
	bj = W
aV:
	d2 = m.G1
	if d2 == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ec = m.G1
	if ec == 1 {
		j = V
		k = c
		l = R
		n = S
		o = t
		p = 6
		goto a
	}
	bm = bl
	goto Y
aO:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 8
	dN = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(bf)))
	dP = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	W = dO
	bg = dP
	goto aP
aX:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = W
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = Y
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 8
	bl = 0
	goto g
aQ:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bh = dW
	goto aR
aS:
	dY = m.G0
	X = dY - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(X))) = R
	Y = X
	goto aT
aU:
	m.StepsLeft = b - 1
	d0 = Fn1416(m, 2, Y)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto aX
	}
	bj = d0
	goto aV
aW:
	m.G0 = Y + 16
	bl = bj
	goto g
Z:
	m.G0 = w + 16
	m.StepsLeft = b
	return bn
}
func Fn5599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, a8, a9, ba, bb, bc, f, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var c, R, d, S, w, au, av, T, x, bm, bn, bo, bp, bq, br, bs int32
	var k, bt, aw, U, V, B, bu, ax, y, bv, bw, bx, by, bz, C, bA int32
	var bB, bC, bD, bE, W, X, D, ay, az, bF, bG, bH, bI, bJ, bK, bL int32
	var Y, bM, bN, Z, aA, bO, aa, aB, J, bP, bQ, K, bR, aC, aD, bS int32
	var bT, ab, bU, bV, bW, bX, ac, bY, bZ, aE, b0, aF, b1, aG, aH, aI int32
	var b2, b3, b4, b5, b6, b7, E, b8, b9, ca, aJ, cb, g, cc, z, cd int32
	var ce, aK, aL, ad, h, i, cf, L, ae, af, cg, aM, ch, ci, ag, cj int32
	var aN, ck, aO, e, cl, aP, cm, cn, co, cp, cq, aQ, cr, cs, N, aR int32
	var ct, ah, cu, cv, cw, cx, cy, cz, cA, cB, aS, cC, cD, ai, cE, aT int32
	var cF, cG, aj, cH, cI, cJ, cK, cL, cM, aU, cN, cO, cP, aV, cQ, l int32
	var cR, cS, cT, cU, aW, cV, cW, cX, cY, cZ, aX, c0, c1, n, aY, c2 int32
	var c3, c4, c5, c6, c7, c8, aZ, c9, da, ak, db, dc, al, dd, a0, a1 int32
	var de, df, a2, a3, dg, dh, di, dj, dk, dl, dm, a4, dn, do, dp, a5 int32
	var dq, am, dr, a6, a7, ds, O, P, Q, dt, du, dv, an, dw, A, F int32
	var G, H, I, dx, dy, dz, ao, ap, aq, ar, as, dA, dB, at, dC, dD int32
	var dE, o, p, q, r, s, t, u, dF, dG, dH, dI, dJ, dK, j, dL int32
	var dM, dN int32
	v = 0
	a8 = m.G1
	if a8 == 2 {
		goto i
	}
	c = l0
	R = l1
	d = l2
	S = l3
	w = v
	au = v
	av = v
	T = v
	x = v
j:
	bm = m.G1
	if bm == 2 {
		goto k
	}
	k = v
l:
	bt = m.G1
	if bt == 0 {
		goto m
	}
	V = au
	B = av
n:
	bu = m.G1
	ax = 0
	if base.B2i32(bu == ax)|base.B2i32(k == ax) != 0 {
		goto o
	}
	g = T
p:
	cc = m.G1
	if cc != 0 {
		goto q
	}
	z = base.B2i32(c == 0)
r:
	cd = m.G1
	if cd == 0 {
		goto s
	}
	ad = w
	h = z
	i = x
t:
	cf = m.G1
	if cf == 0 {
		goto u
	}
	af = ad
v:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
x:
	ci = m.G1
	if ci == 0 {
		goto y
	}
	ag = af
z:
	cj = m.G1
	if cj == 0 {
		goto A
	}
	e = c
B:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	l = ag
D:
	cR = m.G1
	if cR == 0 {
		goto E
	}
F:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
	am = d
H:
	dr = m.G1
	if dr == 0 {
		goto I
	}
	O = e
	P = am
	Q = l
J:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
	an = O
L:
	dw = m.G1
	if dw == 0 {
		goto M
	}
	A = an
	F = P
	G = Q
	H = h
	I = i
b:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(k == 5) != 0 {
		goto N
	}
O:
	dz = m.G1
	if dz == 0 {
		goto P
	}
	ao = A
	ap = F
	aq = G
	ar = H
	as = I
c:
	dA = m.G1
	if dA == 0 {
		goto Q
	}
	at = ao
R:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(k == 6) != 0 {
		goto S
	}
T:
	dE = m.G1
	if dE == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 36
	bc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bd
	R = bl
	d = be
	S = bf
	w = bg
	au = bh
	av = bi
	T = bj
	x = bk
	goto j
a:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = u
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = t
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 36
	m.StepsLeft = b
	return 0
k:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	k = bs
	goto l
m:
	aw = m.G0
	U = aw - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = c
	V = aw
	B = U
	goto n
o:
	y = 0
	bv = m.G1
	if bv == 2 {
		goto V
	}
	W = y
	X = y
	D = 18003964
	ay = y
	az = y
W:
	bF = m.G1
	if bF == 2 {
		goto X
	}
	Y = y
Y:
	bM = m.G1
	if bM == 0 {
		goto Z
	}
	aa = ay
	aB = y
	J = az
aa:
	bP = m.G1
	if bP == 0 {
		goto ab
	}
	K = W
ac:
	bR = m.G1
	aC = 0
	if base.B2i32(bR == aC)|base.B2i32(Y == aC) != 0 {
		goto ad
	}
ae:
	bT = m.G1
	if bT == 0 {
		goto af
	}
	ab = K
ag:
	bU = m.G1
	if bU == 0 {
		goto ah
	}
	ac = J
ai:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(Y == 1) != 0 {
		goto aj
	}
	aF = D
ak:
	b1 = m.G1
	if b1 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		o = c
		p = d
		q = w
		r = V
		s = T
		t = x
		u = 0
		goto a
	}
	g = aJ
	goto p
V:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 20
	bz = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	bB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(C)+16))
	W = bA
	X = bB
	D = bC
	ay = bE
	az = bD
	goto W
e:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aI
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aG
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aa
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 20
	aJ = 0
	goto d
X:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	Y = bL
	goto Y
Z:
	bN = m.G0
	Z = bN - 16
	m.G0 = Z
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aA
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(D+60))))
	aa = Z
	aB = base.B2i32(bO&2 == 0)
	J = aA
	goto aa
ab:
	if aB != 0 {
		ab = W
		goto ag
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	K = bQ
	goto ac
ad:
	aD = 0
	m.StepsLeft = b - 1
	Fn2345(m, K, 16887556, aD)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		aG = K
		aH = J
		aI = aD
		goto e
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bV = *(*int32)(unsafe.Add(a, uint32(J+28)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+328)))
	ac = bX
	goto ai
aj:
	m.StepsLeft = b - 1
	bZ = Fn2823(m, ac, ab, 0, X, D, 24)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b0 = m.G1
	if b0 == aE {
		aG = ab
		aH = ac
		aI = aE
		goto e
	}
	aF = bZ
	goto ak
al:
	m.G0 = aa + 16
	aJ = aF
	goto d
q:
	z = V
	goto r
s:
	if z != 0 {
		A = c
		F = d
		G = w
		H = z
		I = x
		goto b
	}
	if c&3 != 0 {
		A = c
		F = d
		G = w
		H = z
		I = x
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if ce&31 != 12 {
		A = c
		F = d
		G = w
		H = z
		I = x
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aL = aK & -2
	ad = aL
	h = aL
	i = aK
	goto t
u:
	L = ad
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 18003900 {
		ag = L
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if ae != 0 {
		L = ae
		goto am
	}
	af = ae
	goto v
w:
	m.StepsLeft = b - 1
	Fn2371(m, h, 18003900)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ch = m.G1
	if ch == aM {
		o = c
		p = d
		q = af
		r = h
		s = g
		t = i
		u = aM
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aN = c + 20
	if i&1 != 0 {
		goto an
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = ck
ao:
	e = aO
	goto B
an:
	aO = aN
	goto ao
C:
	aP = 0
	cm = m.G1
	if cm == 2 {
		goto ap
	}
	N = d
	aR = aP
aq:
	ct = m.G1
	if ct != 0 {
		goto ar
	}
	ah = 0
as:
	cu = m.G1
	cv = m.G1
	if cv == 2 {
		goto at
	}
	aS = aP
au:
	if base.B2i32(cu == 0)|base.B2i32(aS == 0) != 0 {
		goto av
	}
	ai = N
aw:
	cE = m.G1
	if cE == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cQ = m.G1
	if cQ == 1 {
		o = e
		p = d
		q = ag
		r = h
		s = g
		t = i
		u = 2
		goto a
	}
	l = aV
	goto D
ay:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = N
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ah
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 8
	aV = 0
	goto f
ap:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 8
	cq = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cs = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	N = cr
	aR = cs
	goto aq
ar:
	ah = aR
	goto as
at:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aS = cB
	goto au
av:
	m.StepsLeft = b - 1
	cC = Fn1919(m, N)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ay
	}
	ai = cC
	goto aw
ax:
	if ai < 0 {
		aj = ah
		goto g
	}
	aT = ai & 16777215
	cF = *(*int32)(unsafe.Add(a, _consts[28]))
	if cF <= aT {
		aj = 0
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aT<<4)+uint32(_consts[29])))
	aj = cG
g:
	aV = aj
	goto f
E:
	cS = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if cS != 1 {
		ao = e
		ap = d
		aq = l
		ar = h
		as = i
		goto c
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l+71))))
	if cT&1 != 0 {
		ao = e
		ap = d
		aq = l
		ar = h
		as = i
		goto c
	}
	goto F
G:
	aW = 0
	cV = m.G1
	if cV == 2 {
		goto az
	}
	n = d
	aY = aW
aA:
	c2 = m.G1
	if c2 == 2 {
		goto aB
	}
	aZ = aW
aC:
	c9 = m.G1
	if c9 == 0 {
		goto aD
	}
	ak = aY
aE:
	db = m.G1
	if db == 0 {
		goto aF
	}
	al = ak
aG:
	dd = m.G1
	a0 = 0
	if base.B2i32(dd == a0)|base.B2i32(aZ == a0) != 0 {
		goto aH
	}
	a2 = n
aI:
	a3 = a2
aJ:
	dg = m.G1
	if dg == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dq = m.G1
	if dq == 1 {
		o = e
		p = d
		q = l
		r = h
		s = g
		t = i
		u = 3
		goto a
	}
	am = a5
	goto H
az:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 8
	cZ = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	n = c0
	aY = c1
	goto aA
aL:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = n
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = al
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	a5 = 0
	goto h
aB:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	aZ = c8
	goto aC
aD:
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = base.B2i32(da&18432 == 2048)
	goto aE
aF:
	if ak != 0 {
		a3 = n
		goto aJ
	}
	m.StepsLeft = b - 1
	dc = Fn4410(m, n)
	a = m.M
	b = m.StepsLeft
	al = dc
	goto aG
aH:
	a1 = 1
	m.StepsLeft = b - 1
	de = Fn5886(m, al, n, a1)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == a1 {
		goto aL
	}
	a2 = de
	goto aI
aK:
	a5 = a3
	goto h
I:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = a6
	a7 = e + 8
	*(*int32)(unsafe.Add(a, uint32(a7))) = am
	*(*int32)(unsafe.Add(a, uint32(e+4))) = a6
	ds = *(*int32)(unsafe.Add(a, uint32(e)))
	O = ds
	P = g + 20
	Q = a7
	goto J
K:
	m.StepsLeft = b - 1
	du = Fn5596(m, O, 3338, R, Q, S)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		o = O
		p = P
		q = Q
		r = h
		s = g
		t = i
		u = 4
		goto a
	}
	an = du
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(P))) = an
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = B + 12
	m.G0 = B + 16
	m.StepsLeft = b
	return g
N:
	m.StepsLeft = b - 1
	Fn2372(m, A, 16818208)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		o = A
		p = F
		q = G
		r = H
		s = g
		t = I
		u = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	dB = *(*int32)(unsafe.Add(a, _consts[1]))
	at = dB
	goto R
S:
	m.StepsLeft = b - 1
	Fn2345(m, at, 16847107, 0)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		o = at
		p = ap
		q = aq
		r = ar
		s = g
		t = as
		u = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bl, bm, bn, bo, bp, k, bq, br, bs, bt, bu, bv, bw, g, h int32
	var N, ac, ad, ae, l, bx, by, bz, bA, bB, bC, bD, j, bE, aB, af int32
	var bF, bG, bH, bI, bJ, F, bK, bL, bM, bN, bO, ag, ah, O, aC, aD int32
	var bP, bQ, bR, bS, bT, bU, bV, aE, bW, bX, ai, aF, bY, bZ, b0, aj int32
	var ak, b1, aG, b2, b3, aH, b4, b5, b6, b7, b8, b9, ca, G, cb, cc int32
	var cd, aI, ce, e, cf, al, cg, aJ, ch, aK, P, A, i, ci, cj, aL int32
	var ck, aM, cl, B, cm, cn, aN, aO, am, H, I, co, Q, an, ao, cp int32
	var cq, cr, aP, cs, ct, aQ, R, n, cu, C, D, o, aR, aS, cv, cw int32
	var cx, c, S, cy, aT, J, T, cz, aU, ap, cA, aV, aq, aW, cB, cC int32
	var aX, cD, ar, as, cE, aY, cF, cG, cH, cI, cJ, cK, cL, d, cM, cN int32
	var cO, cP, cQ, cR, cS, at, cT, aZ, U, cU, cV, a0, a1, au, K, a2 int32
	var cW, a3, av, a4, cX, a5, cY, cZ, c0, a6, c1, c2, aw, c3, p, c4 int32
	var c5, a7, c6, a8, c7, a9, ba, c8, c9, da, db, dc, bb, dd, de, df int32
	var dg, dh, ax, di, bc, f, q, dj, dk, dl, V, dm, dn, ay, az, do int32
	var dp, L, dq, bd, aA, be, bf, bg, bh, bi, bj, bk, dr, W, X, Y int32
	var Z, aa, ab, ds, dt, du, r, s, t, u, v, w, x, y, dv, dw int32
	var dx, dy, dz, dA, z, dB, dC, dD int32
	E = 0
	bl = m.G1
	if bl == 2 {
		goto n
	}
	g = l0
	h = l1
	N = l2
	ac = E
	ad = E
	ae = E
	l = E
o:
	bx = m.G1
	if bx == 2 {
		goto p
	}
	j = E
q:
	bE = m.G1
	aB = 0
	if base.B2i32(bE == aB)|base.B2i32(j == aB) != 0 {
		goto r
	}
	e = ad
s:
	cf = m.G1
	if cf == 0 {
		goto t
	}
	P = N
	A = ac
	i = ae
u:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	aM = P
w:
	cl = m.G1
	if cl != 0 {
		goto x
	}
	B = base.B2i32(e == 0)
y:
	cm = m.G1
	if cm == 0 {
		goto z
	}
	am = B
	H = A
	I = l
A:
	co = m.G1
	if co == 0 {
		goto B
	}
	ao = am
C:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
E:
	cr = m.G1
	if cr == 0 {
		goto F
	}
	aP = ao
G:
	cs = m.G1
	if cs == 0 {
		goto H
	}
	R = aP
	n = i
I:
	cu = m.G1
	if cu == 0 {
		goto J
	}
	C = I
K:
	D = g
	o = h
	aR = R
	aS = H
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = m.G1
	if cv == 0 {
		goto M
	}
	c = aR
	S = aS
N:
	cy = m.G1
	if cy == 0 {
		goto O
	}
	as = S
P:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(j == 3) != 0 {
		goto Q
	}
	bc = c
R:
	f = bc
	q = as
b:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(j == 4) != 0 {
		goto S
	}
	V = q
T:
	dm = m.G1
	if dm == 0 {
		goto U
	}
	az = V
V:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
X:
	L = az
f:
	dq = m.G1
	if dq == 0 {
		goto Y
	}
	be = D
	bf = o
Z:
	bg = be
	bh = bf
	bi = f
	bj = L
	bk = C
aa:
	dr = m.G1
	if dr == 0 {
		goto ab
	}
	W = bg
	X = bh
	Y = bi
	Z = bj
	aa = n
	ab = bk
g:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(j == 6) != 0 {
		goto ac
	}
ad:
	du = m.G1
	if du == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 28
	bp = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	br = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = bq
	h = bw
	N = br
	ac = bs
	ad = bt
	ae = bu
	l = bv
	goto o
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = y
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(z))) = r
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = x
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 28
	m.StepsLeft = b
	return 0
p:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	j = bD
	goto q
r:
	af = 0
	bF = m.G1
	if bF == 2 {
		goto af
	}
	ag = N
	ah = 24
	O = 18004156
	aC = af
	aD = af
ag:
	bP = m.G1
	if bP == 2 {
		goto ah
	}
	aE = af
ai:
	bW = m.G1
	if bW == 0 {
		goto aj
	}
	aj = aC
	ak = aD
ak:
	b1 = m.G1
	aG = 0
	if base.B2i32(b1 == aG)|base.B2i32(aE == aG) != 0 {
		goto al
	}
	aH = O
am:
	b4 = m.G1
	if b4 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ce = m.G1
	if ce == 1 {
		r = g
		s = h
		t = N
		u = ac
		v = ad
		w = ae
		x = l
		y = 0
		goto a
	}
	e = aI
	goto s
af:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	bL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ag = bK
	ah = bL
	O = bM
	aC = bO
	aD = bN
	goto ag
ao:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ag
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aj
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	aI = 0
	goto k
ah:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aE = bV
	goto ai
aj:
	bX = m.G0
	ai = bX - 16
	m.G0 = ai
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aF
	bY = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+328)))
	aj = b0
	ak = ai
	goto ak
al:
	m.StepsLeft = b - 1
	b2 = Fn2826(m, aj, ag, ah, O)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto ao
	}
	aH = b2
	goto am
an:
	m.G0 = ak + 16
	aI = aH
	goto k
t:
	al = e + 20
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	aJ = cg & 1
	if aJ != 0 {
		goto ap
	}
	ch = *(*int32)(unsafe.Add(a, uint32(al)))
	aK = ch
aq:
	P = aK
	A = aJ
	i = al
	goto u
ap:
	aK = al
	goto aq
v:
	m.StepsLeft = b - 1
	cj = Fn5846(m, P, 18004228, g)
	a = m.M
	b = m.StepsLeft
	aL = 1
	ck = m.G1
	if ck == aL {
		r = g
		s = h
		t = P
		u = A
		v = e
		w = i
		x = l
		y = aL
		goto a
	}
	aM = cj
	goto w
x:
	B = aM
	goto y
z:
	if B != 0 {
		W = g
		X = h
		Y = B
		Z = A
		aa = i
		ab = l
		goto g
	}
	if e&3 != 0 {
		W = g
		X = h
		Y = B
		Z = A
		aa = i
		ab = l
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if cn&31 != 12 {
		W = g
		X = h
		Y = B
		Z = A
		aa = i
		ab = l
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aO = aN & -2
	am = aO
	H = aO
	I = aN
	goto A
B:
	Q = am
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 18004156 {
		aP = Q
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if an != 0 {
		Q = an
		goto ar
	}
	ao = an
	goto C
D:
	m.StepsLeft = b - 1
	Fn2371(m, H, 18004156)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		r = g
		s = h
		t = ao
		u = H
		v = e
		w = i
		x = I
		y = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if I&1 == 0 {
		goto as
	}
	aQ = i
at:
	R = base.B2i32(g <= 0)
	n = aQ
	goto I
as:
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	aQ = ct
	goto at
J:
	if R != 0 {
		bg = g
		bh = h
		bi = R
		bj = H
		bk = I
		goto aa
	}
	C = n + 8
	goto K
M:
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	c = cx
	S = base.B2i32(cw == 18004220)
	goto N
O:
	if S != 0 {
		f = c
		q = S
		goto b
	}
	if c == 0 {
		goto l
	}
	if c&3 != 0 {
		goto l
	}
	J = c + 4
c:
	T = *(*int32)(unsafe.Add(a, uint32(J)))
	if T == 0 {
		goto au
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if cz&8220 != 0 {
		goto av
	}
	aV = T
aw:
	aq = aV
ax:
	aW = *(*int32)(unsafe.Add(a, _consts[3]))
	cB = base.B2i32(aq != aW)
	if aq != aW {
		f = c
		q = cB
		goto b
	}
	cC = base.B2i32(c == 0)
	if c == 0 {
		f = c
		q = cC
		goto b
	}
	aX = c & 3
	if aX != 0 {
		f = c
		q = aX
		goto b
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ar = cD & 8
	if ar != 0 {
		f = c
		q = ar
		goto b
	}
	as = ar
	goto P
l:
	switch c {
	case 0:
		J = 18652948
		goto c
	default:
	case 2:
		goto ay
	case 6:
		goto az
	}
	if c&1 != 0 {
		goto aA
	}
	aT = 18654428
aB:
	J = aT
	goto c
az:
	J = 18652944
	goto c
ay:
	J = 18652940
	goto c
aA:
	aT = 18652876
	goto aB
au:
	aq = 0
	goto ax
av:
	aU = T
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(aU+20)))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if cA&8220 != 0 {
		aU = ap
		goto aC
	}
	aV = ap
	goto aw
Q:
	aY = 0
	cF = m.G1
	if cF == 2 {
		goto aD
	}
	d = c
aE:
	cM = m.G1
	if cM == 2 {
		goto aF
	}
	at = aY
aG:
	cT = m.G1
	if cT == 0 {
		goto aH
	}
	U = aY
aI:
	cU = m.G1
	if cU == 0 {
		goto aJ
	}
aK:
	c0 = m.G1
	a6 = 0
	if base.B2i32(c0 == a6)|base.B2i32(at == a6) != 0 {
		goto aL
	}
	aw = d
aM:
	c3 = m.G1
	if c3 == 0 {
		goto aN
	}
	p = aw
d:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(at == 1) != 0 {
		goto aO
	}
	a8 = p
aP:
	c7 = m.G1
	if c7 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	di = m.G1
	if di == 1 {
		r = D
		s = o
		t = c
		u = as
		v = e
		w = n
		x = C
		y = 3
		goto a
	}
	bc = ax
	goto R
aD:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	d = cL
	goto aE
m:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = ba
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + bb
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = a9
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + bb
	ax = 0
	goto h
aF:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	at = cS
	goto aG
aH:
	aZ = 0
	U = base.B2i32(d == aZ) | base.B2i32(d&3 != aZ)
	goto aI
aJ:
	if U == 0 {
		goto aR
	}
	a0 = base.I32_rotl(d, int32(31))
	if int32(1)<<(uint(a0)%32)&43 != 0 {
		goto aS
	}
	a1 = 0
aT:
	if a1 != 0 {
		goto e
	}
	au = d&1 | 20
aU:
	if uint32(au) < 4 {
		goto i
	}
	if au == 26 {
		goto aV
	}
	if U != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av&31 != 26 {
		goto e
	}
	if av&127002 == 53274 {
		goto e
	}
	if av&131072 != 0 {
		goto aW
	}
	a4 = 1610612736
aX:
	a5 = a4
aY:
	if a5&67633151 != 0 {
		p = d
		goto d
	}
i:
	cY = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cZ = *(*int32)(unsafe.Add(a, _consts[3]))
	if cY != cZ {
		p = d
		goto d
	}
	goto aK
aZ:
	if K&131072 != 0 {
		p = d
		goto d
	}
	goto i
e:
	cX = *(*int32)(unsafe.Add(a, uint32(d+8)))
	a5 = cX
	goto aY
aR:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	au = cV & 31
	goto aU
aS:
	a1 = base.B2i32(uint32(a0) <= 5)
	goto aT
aV:
	if U != 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K&127007 == 53274 {
		goto aZ
	}
	if K&31 != 26 {
		goto j
	}
	if K&127002 == 53274 {
		goto j
	}
	if K&131072 != 0 {
		goto a0
	}
	a2 = 1610612736
a1:
	a3 = a2
a2:
	if a3&67633151 == 0 {
		goto i
	}
	p = d
	goto d
j:
	cW = *(*int32)(unsafe.Add(a, uint32(d+8)))
	a3 = cW
	goto a2
a0:
	a2 = 1879048193
	goto a1
aW:
	a4 = 1879048193
	goto aX
aL:
	m.StepsLeft = b - 1
	c1 = Fn5880(m, d)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		a9 = d
		ba = 0
		goto m
	}
	aw = c1
	goto aM
aN:
	ax = aw
	goto h
aO:
	m.StepsLeft = b - 1
	c5 = Fn5926(m, p)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	c6 = m.G1
	if c6 == a7 {
		a9 = p
		ba = a7
		goto m
	}
	a8 = c5
	goto aP
aQ:
	ax = a8
	goto h
S:
	m.StepsLeft = b - 1
	dk = Fn5854(m, n, f)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		r = D
		s = o
		t = f
		u = q
		v = e
		w = n
		x = C
		y = 4
		goto a
	}
	V = dk
	goto T
U:
	if V != 0 {
		L = V
		goto f
	}
	dn = base.B2i32(f == 0)
	if f == 0 {
		L = dn
		goto f
	}
	ay = f & 3
	if ay != 0 {
		L = ay
		goto f
	}
	az = ay
	goto V
W:
	m.StepsLeft = b - 1
	Fn2819(m, e, f)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		r = D
		s = o
		t = f
		u = az
		v = e
		w = n
		x = C
		y = 5
		goto a
	}
	goto X
Y:
	bd = o + 4
	aA = D - 1
	if aA != 0 {
		D = aA
		o = bd
		aR = f
		aS = L
		goto L
	}
	be = aA
	bf = bd
	goto Z
ab:
	m.StepsLeft = b
	return e
ac:
	m.StepsLeft = b - 1
	Fn2372(m, e, 16793575)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		r = W
		s = X
		t = Y
		u = Z
		v = e
		w = aa
		x = ab
		y = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5801(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, az, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, aJ, aK, aL, c int32
	var y, Y, Z, aa, ab, ac, H, aM, aN, aO, aP, aQ, aR, aS, j, aT int32
	var z, I, aU, ad, aV, ae, k, l, A, f, i, aW, af, p, d, aX int32
	var aY, aZ, J, n, a0, B, K, a1, C, L, a2, ag, ah, a3, a4, q int32
	var r, a5, a6, ai, a7, a8, aj, a9, ak, ba, D, N, al, o, bb, am int32
	var E, O, bc, bd, an, F, P, Q, R, S, be, bf, ao, ap, aq, ar int32
	var as, bg, at, T, U, V, W, bh, bi, G, bj, bk, bl, au, av, aw int32
	var ax, ay, bm, bn, X, bo, bp, bq, s, t, u, v, w, x, br, bs int32
	var bt, bu, bv, bw, g, bx, by, bz int32
	_ = a6
	h = 0
	az = m.G1
	if az == 2 {
		goto c
	}
	c = l0
	y = l1
	Y = h
	Z = h
	aa = h
	ab = h
	ac = h
	H = h
d:
	aM = m.G1
	if aM == 2 {
		goto e
	}
	j = h
f:
	aT = m.G1
	if aT == 0 {
		goto g
	}
	k = Y
	l = Z
	A = aa
	f = ab
	i = ac
h:
	aW = m.G1
	if aW == 0 {
		goto i
	}
	p = A
	d = H
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	J = k
	n = p
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	C = c
	L = J
n:
	a2 = m.G1
	ag = 0
	if base.B2i32(a2 == ag)|base.B2i32(j == ag) != 0 {
		goto o
	}
p:
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	q = C
	r = L
r:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
	F = q
	P = r
	Q = n
	R = f
	S = d
v:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	ao = F
	ap = P
	aq = Q
	ar = R
	as = S
y:
	bg = m.G1
	if bg == 0 {
		goto z
	}
	at = ao
	T = ap
	U = aq
	V = ar
	W = as
A:
	bh = m.G1
	if bh == 0 {
		goto B
	}
	G = at
C:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
E:
	bl = m.G1
	if bl == 0 {
		goto F
	}
	au = G
	av = T
	aw = U
	ax = V
	ay = W
G:
	bm = m.G1
	if bm == 0 {
		goto H
	}
	X = au
I:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
K:
	bq = m.G1
	if bq == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 32
	aD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c = aE
	y = aF
	Y = aG
	Z = aL
	aa = aH
	ab = aI
	ac = aJ
	H = aK
	goto d
a:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = x
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 32
	m.StepsLeft = b
	return 0
e:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	j = aS
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(c+12)))
	I = z + 16
	aU = *(*int32)(unsafe.Add(a, uint32(z+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if ad&8192 != 0 {
		goto M
	}
	ae = I
N:
	k = ae
	l = I
	A = aU
	f = ad
	i = z
	goto h
M:
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	ae = aV
	goto N
i:
	if A != 0 {
		at = c
		T = k
		U = A
		V = f
		W = H
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(y+8)))
	p = base.B2i32(af == 0)
	d = af
	goto j
k:
	if p != 0 {
		ao = c
		ap = k
		aq = p
		ar = f
		as = d
		goto y
	}
	if 2147483646 < uint32(d) {
		au = c
		av = k
		aw = p
		ax = f
		ay = d
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	J = aZ
	n = aY - k
	goto l
m:
	B = J
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d <= B-n {
		q = c
		r = B
		goto r
	}
	K = B << 1
	if 0 <= K {
		B = K
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	C = a1
	L = K
	goto n
o:
	ah = 0
	m.StepsLeft = b - 1
	Fn2345(m, C, 16818845, ah)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		s = C
		t = L
		u = n
		v = f
		w = d
		x = ah
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	a6 = Fn5882(m, i, r)
	a = m.M
	b = m.StepsLeft
	ai = 1
	a7 = m.G1
	if a7 == ai {
		s = q
		t = r
		u = n
		v = f
		w = d
		x = ai
		goto a
	}
	goto t
u:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f&3145728 | aj&-3145729
	if aj&8192 != 0 {
		goto P
	}
	ak = l
Q:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = r
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	D = ba
	N = n + ak
	al = d
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if o == 0 {
		goto b
	}
	if o == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	base.MemoryCopy(m, N, bb, o)
b:
	am = D + 8
	E = o + N
	O = al - o
	if 0 < O {
		D = am
		N = E
		al = O
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if bc&8192 != 0 {
		goto S
	}
	an = l
T:
	F = E - an
	P = o
	Q = am
	R = E
	S = O
	goto v
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = a9
	goto Q
S:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	an = bd
	goto T
w:
	m.StepsLeft = b - 1
	Fn5915(m, i, F)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		s = F
		t = P
		u = Q
		v = R
		w = S
		x = 2
		goto a
	}
	goto x
z:
	m.StepsLeft = b
	return 0
B:
	bi = *(*int32)(unsafe.Add(a, _consts[20]))
	G = bi
	goto C
D:
	m.StepsLeft = b - 1
	Fn2345(m, G, 16879652, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		s = G
		t = T
		u = U
		v = V
		w = W
		x = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bn = *(*int32)(unsafe.Add(a, _consts[20]))
	X = bn
	goto I
J:
	m.StepsLeft = b - 1
	Fn2345(m, X, 16845065, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		s = X
		t = av
		u = aw
		v = ax
		w = ay
		x = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6070(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ad, ae, af, ag, ah, ai, aj, e, ak, al, am, an, ao, ap, aq int32
	var ar, w, as, at, x, f, au, av, h, y, z, A, B, p, C, c int32
	var D, E, F, G, H, I, J, q, K, r, j, L, N, O, k, s int32
	var P, t, i, Q, u, R, S, aw, ax, T, U, V, v, g, W, ay int32
	var n, az, X, aA, aB, Y, aC, aD, Z, aE, aF, aa, ab, aG, aH, aI int32
	var aJ, aK, ac, aL, aM, aN, aO, aP int32
	var aQ, d, aR, aS, aT, aU, aV, aW, aX, aY, o, aZ, a0, a1, a2 int64
	l = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	e = l0
d:
	ak = m.G1
	al = m.G1
	if al == 2 {
		goto e
	}
	w = l
f:
	if base.B2i32(ak == 0)|base.B2i32(w == 0) != 0 {
		goto g
	}
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	e = aj
	goto d
j:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + ac
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = e
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + ac
	m.StepsLeft = b
	return 0
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	w = ar
	goto f
g:
	m.StepsLeft = b - 1
	Fn5918(m, e)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		goto j
	}
	goto h
i:
	x = e + 16
	f = *(*int32)(unsafe.Add(a, uint32(e+12)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if au&32 != 0 {
		goto k
	}
	h = x
l:
	y = f & -8
	if f < 32 {
		k = l
		goto a
	}
	z = int32(uint32(f&2147483616-1) >> 5)
	if z == 0 {
		goto m
	}
	A = 1
	B = z + A
	p = l
	C = B & 268435454
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = p + h
	aQ = *(*int64)(unsafe.Add(a, uint32(c)))
	d = -1
	*(*int64)(unsafe.Add(a, uint32(c))) = aQ ^ d
	D = c + 24
	aR = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(D))) = aR ^ d
	E = c + 16
	aS = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(E))) = aS ^ d
	F = c + 8
	aT = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(F))) = aT ^ d
	G = c + 32
	aU = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(G))) = aU ^ d
	H = c + 40
	aV = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(H))) = aV ^ d
	I = c + 48
	aW = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(I))) = aW ^ d
	J = c + 56
	aX = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(J))) = aX ^ d
	q = p - -64
	K = C - 2
	if K != 0 {
		p = q
		C = K
		goto n
	}
	if B&A == 0 {
		k = q
		goto a
	}
	r = q
o:
	j = r + h
	aY = *(*int64)(unsafe.Add(a, uint32(j)))
	o = -1
	*(*int64)(unsafe.Add(a, uint32(j))) = aY ^ o
	L = j + 24
	aZ = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(L))) = aZ ^ o
	N = j + 16
	a0 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(N))) = a0 ^ o
	O = j + 8
	a1 = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(O))) = a1 ^ o
	k = r + 32
a:
	if k < y {
		goto p
	}
	i = k
q:
	if f <= i {
		goto b
	}
	Q = (f - i) & 3
	if Q != 0 {
		goto r
	}
	v = i
s:
	if 4294967292 < uint32(i-f) {
		goto b
	}
	g = v + h
	W = f - v
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	n = -1
	az = ay ^ n
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(az)
	X = g + 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aB = aA ^ n
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aB)
	Y = g + 2
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aD = aC ^ n
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aD)
	Z = g + 3
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aF = aE ^ n
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aF)
	aa = 4
	ab = W - aa
	if ab != 0 {
		g = g + aa
		W = ab
		goto t
	}
b:
	m.StepsLeft = b
	return e
k:
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	h = av
	goto l
m:
	r = l
	goto o
p:
	s = k
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = s + h
	a2 = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(P))) = a2 ^ -1
	t = s + 8
	if t < y {
		s = t
		goto u
	}
	i = t
	goto q
r:
	u = i
	R = Q
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = u + h
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	ax = aw ^ -1
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(ax)
	T = 1
	U = u + T
	V = R - T
	if V != 0 {
		u = U
		R = V
		goto v
	}
	v = U
	goto s
}
func Fn6184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ay, az, aA, aB, aC, k, aD, aE, aF, aG, aH, aI, e, g, c int32
	var w, Z, x, aJ, aK, aL, aM, aN, aO, aP, h, aQ, u, aR, aa, ab int32
	var f, d, y, aS, aT, ac, aU, z, G, aV, ad, ae, aW, aX, A, i int32
	var aY, aZ, j, a0, a1, a2, B, a3, af, a4, a5, C, a6, a7, a8, ag int32
	var a9, ah, ai, aj, ak, al, H, am, an, ao, ba, ap, I, J, K, L int32
	var N, bb, bc, D, bd, be, bf, aq, O, P, Q, R, S, bg, bh, E int32
	var bi, bj, bk, ar, T, U, V, W, X, bl, bm, F, bn, bo, bp, as int32
	var at, au, av, aw, ax, bq, br, Y, bs, bt, bu, l, n, o, p, q int32
	var r, s, bv, bw, bx, by, bz, bA, t, bB, bC, bD int32
	v = 0
	ay = m.G1
	if ay == 2 {
		goto b
	}
	e = l0
	g = l1
	c = l2
	w = v
	Z = v
	x = v
c:
	aJ = m.G1
	if aJ == 2 {
		goto d
	}
	h = v
e:
	aQ = m.G1
	if aQ != 0 {
		goto f
	}
	u = base.B2i32(e == 0)
g:
	aR = m.G1
	if aR == 0 {
		goto h
	}
	f = w
	d = u
	y = x
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	z = e
	G = g
k:
	aV = m.G1
	ad = 0
	if base.B2i32(aV == ad)|base.B2i32(h == ad) != 0 {
		goto l
	}
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	A = z
	i = G
o:
	aY = m.G1
	if aY == 0 {
		goto p
	}
	j = y
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	B = A
s:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	C = B
w:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
	ai = C
	aj = c
y:
	ak = ai
	al = i
	H = aj
	am = f
	an = d
	ao = j
z:
	ba = m.G1
	if ba == 0 {
		goto A
	}
	ap = ak
	I = al
	J = H
	K = am
	L = an
	N = ao
B:
	bb = m.G1
	if bb == 0 {
		goto C
	}
	D = ap
D:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
F:
	bf = m.G1
	if bf == 0 {
		goto G
	}
	aq = D
	O = I
	P = J
	Q = K
	R = L
	S = N
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	E = aq
J:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
L:
	bk = m.G1
	if bk == 0 {
		goto M
	}
	ar = E
	T = O
	U = P
	V = Q
	W = R
	X = S
N:
	bl = m.G1
	if bl == 0 {
		goto O
	}
	F = ar
P:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
R:
	bp = m.G1
	if bp == 0 {
		goto S
	}
	as = F
	at = T
	au = U
	av = V
	aw = W
	ax = X
T:
	bq = m.G1
	if bq == 0 {
		goto U
	}
	Y = as
V:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(h == 5) != 0 {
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
b:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 24
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+20))
	e = aD
	g = aE
	c = aF
	w = aI
	Z = aG
	x = aH
	goto c
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = s
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 24
	m.StepsLeft = b
	return 0
d:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	h = aP
	goto e
f:
	u = Z
	goto g
h:
	if u != 0 {
		ak = e
		al = g
		H = c
		am = w
		an = u
		ao = x
		goto z
	}
	if 3 <= e {
		ar = e
		T = g
		U = c
		V = w
		W = u
		X = x
		goto N
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, _consts[80]))
	f = ab
	d = aa
	y = base.B2i32(aa != ab)
	goto i
j:
	if y != 0 {
		A = e
		i = g
		goto o
	}
	if e != 2 {
		goto Z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ac = *(*int32)(unsafe.Add(a, _consts[81]))
	if aT == ac {
		goto aa
	}
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	z = aU
	G = ac
	goto k
Z:
	m.StepsLeft = b
	return c | 1048576
aa:
	m.StepsLeft = b
	return c | 3145728
l:
	ae = 0
	m.StepsLeft = b - 1
	Fn2345(m, z, 16826844, ae)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		l = z
		n = G
		o = c
		p = f
		q = d
		r = y
		s = ae
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aZ = *(*int32)(unsafe.Add(a, _consts[81]))
	j = base.B2i32(aZ != d)
	goto q
r:
	if j != 0 {
		C = A
		goto w
	}
	if A != 2 {
		goto ab
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a1 == f {
		goto ac
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	B = a2
	goto s
ab:
	m.StepsLeft = b
	return c | 2097152
ac:
	m.StepsLeft = b
	return c | 3145728
t:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16826844, 0)
	a = m.M
	b = m.StepsLeft
	af = 1
	a4 = m.G1
	if a4 == af {
		l = B
		n = i
		o = c
		p = f
		q = d
		r = j
		s = af
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a7 = base.B2i32(C == 2)
	if C == 2 {
		as = a7
		at = i
		au = c
		av = f
		aw = d
		ax = j
		goto T
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[82]))
	if a8 == d {
		goto ad
	}
	ag = *(*int32)(unsafe.Add(a, _consts[83]))
	a9 = base.B2i32(d != ag)
	if d != ag {
		aq = a9
		O = i
		P = c
		Q = f
		R = d
		S = j
		goto H
	}
	ah = base.B2i32(c&24576 != 16384)
	if c&24576 != 16384 {
		ap = ah
		I = i
		J = c
		K = f
		L = d
		N = j
		goto B
	}
	ai = ah
	aj = c ^ 540672
	goto y
ad:
	m.StepsLeft = b
	return c | 4194304
A:
	m.StepsLeft = b
	return H
C:
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	D = bc
	goto D
E:
	m.StepsLeft = b - 1
	Fn2345(m, D, 16844488, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		l = D
		n = I
		o = J
		p = K
		q = L
		r = N
		s = 2
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	E = bh
	goto J
K:
	m.StepsLeft = b - 1
	Fn2345(m, E, 16826866, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		l = E
		n = O
		o = P
		p = Q
		q = R
		r = S
		s = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	F = bm
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2345(m, F, 16800924, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		l = F
		n = T
		o = U
		p = V
		q = W
		r = X
		s = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = br
	goto V
W:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16800924, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		l = Y
		n = at
		o = au
		p = av
		q = aw
		r = ax
		s = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6190(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aM, aN, aO, aP, aQ, p, aR, aS, aT, aU, aV, aW, h, q, af int32
	var ag, ah, Q, aX, aY, aZ, a0, a1, a2, a3, g, a4, a5, ai, a6, aj int32
	var ak, R, w, c, a7, al, S, a8, am, a9, ba, C, bb, an, ao, bc int32
	var bd, D, be, E, d, bf, ap, bg, bh, aq, bi, T, bj, e, bk, bl int32
	var f, F, bm, ar, x, G, bn, as, U, bo, at, au, H, bp, av, bq int32
	var br, aw, I, y, bs, bt, ax, J, bu, bv, z, bw, ay, bx, by, bz int32
	var o, bA, bB, K, az, V, bC, bD, bE, bF, bG, bH, bI, bJ, A, bK int32
	var bL, bM, bN, bO, bP, bQ, aA, bR, bS, aB, bT, bU, bV, bW, bX, bY int32
	var bZ, aC, b0, b1, b2, b3, b4, b5, r, B, b6, b7, L, b8, b9, ca int32
	var aD, cb, N, O, cc, cd, ce, P, cf, W, cg, X, ch, ci, cj, ck int32
	var cl, s, cm, cn, co, cp, cq, cr, Y, Z, aa, ab, aE, aF, cs, ct int32
	var cu, cv, cw, cx, cy, aG, cz, cA, ac, aH, ad, ae, cB, aI, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, t, cL, cM, cN, cO, cP, aJ, aK, aL int32
	var cQ, i, j, k, l, n, cR, cS, cT, cU, cV, cW, u, cX, cY, cZ int32
	_, _ = bB, cC
	v = 0
	aM = m.G1
	if aM == 2 {
		goto j
	}
	h = l0
	q = l1
	af = v
	ag = v
	ah = v
	Q = v
k:
	aX = m.G1
	if aX == 2 {
		goto l
	}
	g = v
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	R = af
	w = ag
	c = ah
o:
	a7 = m.G1
	if w != 0 {
		goto p
	}
	al = 1
q:
	S = 0
	a8 = m.G1
	if base.B2i32(a8 == S)|base.B2i32(g == S) != 0 {
		goto r
	}
	am = S
s:
	if am != 0 {
		goto t
	}
	C = R
u:
	bb = m.G1
	if bb == 0 {
		goto v
	}
	E = C
	d = Q
w:
	bf = m.G1
	if E != 0 {
		goto x
	}
	ap = 1
y:
	if ap != 0 {
		goto z
	}
	e = h
A:
	bk = m.G1
	if bk == 0 {
		goto B
	}
	f = E
	F = w
C:
	bm = m.G1
	if bm == 0 {
		goto D
	}
	H = F
E:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	aw = f
G:
	I = aw
	y = H
H:
	bs = m.G1
	if bs == 0 {
		goto I
	}
	J = I
J:
	bu = m.G1
	if bu == 0 {
		goto K
	}
	z = J
L:
	bw = m.G1
	if z != 0 {
		goto M
	}
	ay = 1
N:
	if ay == 0 {
		r = z
		B = y
		goto c
	}
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	o = y
P:
	bA = m.G1
	if bA == 0 {
		goto Q
	}
	V = z
R:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
T:
	r = V
	B = o
c:
	b6 = m.G1
	if b6 == 0 {
		goto U
	}
	L = r
V:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
	aD = L
X:
	cb = m.G1
	if cb == 0 {
		goto d
	}
	N = aD
	O = B
e:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 6) != 0 {
		goto Y
	}
	P = N
Z:
	cf = m.G1
	if cf == 0 {
		goto aa
	}
	W = O
ab:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 7) != 0 {
		goto ac
	}
d:
	cP = m.G1
	if cP == 0 {
		goto ad
	}
	aK = e
ae:
	aL = aK
af:
	cQ = m.G1
	if cQ == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 24
	aQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = aR
	q = aW
	af = aS
	ag = aT
	ah = aU
	Q = aV
	goto k
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = n
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 24
	m.StepsLeft = b
	return 0
l:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	g = a3
	goto m
n:
	a5 = m.G0
	ai = a5 - 32
	m.G0 = ai
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = 127
	ak = int32(uint32(a6)>>22) & aj
	R = ak
	w = base.B2i32(ak != aj)
	c = ai
	goto o
p:
	al = a7
	goto q
r:
	am = al
	goto s
t:
	m.StepsLeft = b - 1
	a9 = Fn1919(m, h)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		i = h
		j = R
		k = w
		l = Q
		n = 0
		goto a
	}
	C = a9
	goto u
v:
	an = 0
	if C < an {
		D = an
		goto f
	}
	ao = C & 16777215
	bc = *(*int32)(unsafe.Add(a, _consts[28]))
	if bc <= ao {
		D = 0
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ao<<4)+uint32(_consts[29])))
	D = bd
f:
	be = *(*int32)(unsafe.Add(a, uint32(D+72)))
	E = be & 1
	d = D
	goto w
x:
	ap = bf
	goto y
z:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 1) != 0 {
		goto ah
	}
	T = h
ai:
	bj = m.G1
	if bj == 0 {
		aL = T
		goto af
	}
	e = T
	goto A
ah:
	m.StepsLeft = b - 1
	bh = Fn6188(m, h, q)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bi = m.G1
	if bi == aq {
		i = h
		j = E
		k = w
		l = d
		n = aq
		goto a
	}
	T = bh
	goto ai
B:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	f = e
	F = base.B2i32(bl&18432 == 2048)
	goto C
D:
	if F != 0 {
		I = f
		y = F
		goto H
	}
	if f == 0 {
		goto g
	}
	if f&3 != 0 {
		goto g
	}
	x = f + 4
b:
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if G == 0 {
		goto aj
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if bn&8220 != 0 {
		goto ak
	}
	at = G
al:
	au = at
am:
	H = au
	goto E
g:
	switch f {
	case 0:
		x = 18652948
		goto b
	default:
	case 2:
		goto an
	case 6:
		goto ao
	}
	if f&1 != 0 {
		goto ap
	}
	ar = 18654428
aq:
	x = ar
	goto b
ao:
	x = 18652944
	goto b
an:
	x = 18652940
	goto b
ap:
	ar = 18652876
	goto aq
aj:
	au = 0
	goto am
ak:
	as = G
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(as+20)))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if bo&8220 != 0 {
		as = U
		goto ar
	}
	at = U
	goto al
F:
	av = 1
	m.StepsLeft = b - 1
	bq = Fn5886(m, H, f, av)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == av {
		i = e
		j = f
		k = H
		l = d
		n = 2
		goto a
	}
	aw = bq
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	if d == 0 {
		goto as
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d+68)))
	ax = bt & 16777215
at:
	J = base.B2i32(ax != 1)
	goto J
as:
	ax = 0
	goto at
K:
	if J != 0 {
		N = J
		O = y
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, _consts[84]))
	z = bv
	goto L
M:
	ay = bw
	goto N
O:
	m.StepsLeft = b - 1
	by = Fn6218(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		i = e
		j = z
		k = y
		l = d
		n = 3
		goto a
	}
	o = by
	goto P
Q:
	bB = 18654448
	K = *(*int32)(unsafe.Add(a, _consts[84]))
	if K != 0 {
		goto au
	}
	az = o
av:
	*(*int32)(unsafe.Add(a, _consts[84])) = az
	if K == 0 {
		goto aw
	}
	V = K
	goto R
au:
	az = K
	goto av
aw:
	r = o
	B = o
	goto c
S:
	bD = m.G1
	if bD == 2 {
		goto ax
	}
	A = o
ay:
	bK = m.G1
	if bK == 2 {
		goto az
	}
	aA = 0
aA:
	bR = m.G1
	if bR|A != 0 {
		goto aB
	}
h:
	b5 = m.G1
	if b5 == 1 {
		i = e
		j = V
		k = o
		l = d
		n = 4
		goto a
	}
	goto T
ax:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	A = bJ
	goto ay
aC:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + aC
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = A
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + aC
	goto h
az:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aA = bQ
	goto aA
aB:
	bS = m.G1
	aB = 0
	if base.B2i32(bS == aB)|base.B2i32(aA == aB) != 0 {
		goto aD
	}
aE:
	bU = m.G1
	if bU == 0 {
		goto aF
	}
aG:
	goto h
aD:
	m.StepsLeft = b - 1
	Fn5413(m, A)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto aC
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn8210(m, A)
	a = m.M
	b = m.StepsLeft
	goto aG
U:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	b7 = base.B2i32(r == 0)
	if r == 0 {
		N = b7
		O = B
		goto e
	}
	L = c + 16
	goto V
W:
	m.StepsLeft = b - 1
	b9 = Fn6219(m, L)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		i = e
		j = L
		k = B
		l = d
		n = 5
		goto a
	}
	aD = b9
	goto X
Y:
	m.StepsLeft = b - 1
	cd = Fn6218(m, d)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		i = e
		j = N
		k = O
		l = d
		n = 6
		goto a
	}
	P = cd
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	W = c + 16
	goto ab
ac:
	X = 0
	ch = m.G1
	if ch == 2 {
		goto aH
	}
	Y = 3643
	Z = W
	aa = 3644
	ab = P
	aE = X
	aF = X
aI:
	cs = m.G1
	if cs == 2 {
		goto aJ
	}
	aG = X
aK:
	cz = m.G1
	if cz == 0 {
		goto aL
	}
	ad = aE
	ae = aF
aM:
	cB = m.G1
	aI = 0
	if base.B2i32(cB == aI)|base.B2i32(aG == aI) != 0 {
		goto aN
	}
aO:
	cE = m.G1
	if cE == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cO = m.G1
	if cO == 1 {
		i = e
		j = P
		k = W
		l = d
		n = 7
		goto a
	}
	goto d
aH:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 24
	cl = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	cn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	co = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(s)+20))
	Y = cm
	Z = cn
	aa = co
	ab = cp
	aE = cr
	aF = cq
	goto aI
aQ:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(t))) = Y
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ad
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 24
	goto i
aJ:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aG = cy
	goto aK
aL:
	cA = m.G0
	ac = cA - 16
	m.G0 = ac
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aH
	ad = aH
	ae = ac
	goto aM
aN:
	m.StepsLeft = b - 1
	cC = Fn2501(m, ad, Y, Z, aa, ab)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto aQ
	}
	goto aO
aP:
	m.G0 = ae + 16
	goto i
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 28
	if q != 0 {
		goto aR
	}
	aJ = e
aS:
	aK = aJ
	goto ae
aR:
	aJ = q
	goto aS
ag:
	m.G0 = c + 32
	m.StepsLeft = b
	return aL
}
func Fn6403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ai, aj, ak, al, am, p, an, ao, ap, aq, ar, R, e, f, i int32
	var D, as, at, au, av, aw, ax, ay, h, az, u, aA, aB, S, aC, aD int32
	var T, g, aE, v, aF, U, V, aG, W, X, w, E, x, aH, y, F int32
	var G, aI, Y, aJ, aK, Z, aL, aa, aM, c, aN, H, z, ab, ac, aO int32
	var I, J, K, d, A, aP, aQ, aR, L, aS, N, q, r, s, aT, aU int32
	var aV, ad, O, P, aW, aX, B, aY, aZ, a0, ae, af, ag, a1, a2, Q int32
	var a3, a4, a5, j, k, l, n, o, a6, a7, a8, a9, ba, bb, t, bc int32
	var bd, be int32
	var ah, bf int64
	C = 0
	ai = m.G1
	if ai == 2 {
		goto c
	}
	R = l0
	e = l1
	f = l2
	i = C
	D = C
d:
	as = m.G1
	if as == 2 {
		goto e
	}
	h = C
f:
	az = m.G1
	if az != 0 {
		goto g
	}
	u = base.B2i32(f&1 == 0)
h:
	aA = m.G1
	if u|aA != 0 {
		goto i
	}
	g = f >> 1
j:
	aE = m.G1
	if aE != 0 {
		goto k
	}
	v = base.B2i32(e == 0)
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	w = v
	E = f
	x = i
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	G = E
p:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
r:
	aK = m.G1
	if aK == 0 {
		goto s
	}
	Z = G
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
	K = w
	d = Z
	A = x
v:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	L = K
x:
	aS = m.G1
	if aS == 0 {
		goto y
	}
	q = L
	r = d
	s = A
b:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
A:
	aV = m.G1
	if aV == 0 {
		goto B
	}
	ad = q
	O = r
	P = s
C:
	aW = m.G1
	if aW == 0 {
		goto D
	}
	B = ad
E:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
G:
	a0 = m.G1
	if a0 == 0 {
		goto H
	}
	ae = B
	af = O
	ag = P
I:
	a1 = m.G1
	if a1 == 0 {
		goto J
	}
	Q = ae
K:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
M:
	a5 = m.G1
	if a5 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = an
	e = ar
	f = ao
	i = ap
	D = aq
	goto d
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = o
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = n
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 20
	m.StepsLeft = b
	return 0
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	h = ay
	goto f
g:
	u = R
	goto h
i:
	aB = m.G1
	S = 0
	if base.B2i32(aB == S)|base.B2i32(h == S) != 0 {
		goto O
	}
	T = D
P:
	g = T
	goto j
O:
	m.StepsLeft = b - 1
	aC = Fn4254(m, f)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		j = u
		k = f
		l = i
		n = D
		o = 0
		goto a
	}
	T = aC
	goto P
k:
	v = u
	goto l
m:
	if v != 0 {
		q = v
		r = f
		s = i
		goto b
	}
	U = e & 3
	if U != 0 {
		q = U
		r = f
		s = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = base.B2i32(V&31 != 12)
	if V&31 != 12 {
		q = aG
		r = f
		s = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+16)))
	X = W & -2
	w = X
	E = X
	x = W
	goto n
o:
	y = E
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 18008256 {
		Z = y
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if F != 0 {
		y = F
		goto Q
	}
	G = F
	goto p
q:
	m.StepsLeft = b - 1
	Fn2371(m, w, 18008256)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aJ = m.G1
	if aJ == Y {
		j = w
		k = G
		l = x
		n = g
		o = Y
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aa = e + 20
	if x&1 == 0 {
		goto R
	}
	c = aa
S:
	aN = *(*int32)(unsafe.Add(a, _consts[62]))
	ah = *(*int64)(unsafe.Add(a, uint32(aN+192)))
	H = c + 8
	bf = *(*int64)(unsafe.Add(a, uint32(H)))
	if ah != bf {
		goto T
	}
	ac = H
U:
	aO = base.B2i32(g <= 0)
	if g <= 0 {
		ad = aO
		O = c
		P = ac
		goto C
	}
	I = c + 28
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 0 {
		ae = J
		af = c
		ag = I
		goto I
	}
	K = J
	d = c
	A = I
	goto v
R:
	aM = *(*int32)(unsafe.Add(a, uint32(aa)))
	c = aM
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c
	*(*int64)(unsafe.Add(a, uint32(H))) = ah
	z = c + 44
	*(*int32)(unsafe.Add(a, uint32(c+48))) = z
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = ab
	*(*int32)(unsafe.Add(a, uint32(c+40))) = ab
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	*(*int32)(unsafe.Add(a, uint32(z))) = z
	ac = z
	goto U
w:
	m.StepsLeft = b - 1
	aQ = Fn2889(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		j = K
		k = d
		l = A
		n = g
		o = 2
		goto a
	}
	L = aQ
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 8
	*(*int32)(unsafe.Add(a, uint32(A))) = L
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	N = d + 44
	*(*int32)(unsafe.Add(a, uint32(d+48))) = N
	*(*int32)(unsafe.Add(a, uint32(d+52))) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	*(*int32)(unsafe.Add(a, uint32(N))) = N
	m.StepsLeft = b
	return e
z:
	m.StepsLeft = b - 1
	Fn2372(m, e, 16851752)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		j = q
		k = r
		l = s
		n = g
		o = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	B = aX
	goto E
F:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16849865, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		j = B
		k = O
		l = P
		n = g
		o = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a2 = *(*int32)(unsafe.Add(a, _consts[20]))
	Q = a2
	goto K
L:
	m.StepsLeft = b - 1
	Fn2345(m, Q, 16870976, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		j = Q
		k = af
		l = ag
		n = g
		o = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, az, aA, aB, aC, aD, d, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, e, j, s, t, k, N, O, P, Q, R, aO, aP, aQ, aR, aS int32
	var aT, aU, u, aV, aW, S, T, aX, U, V, v, w, x, c, W, X int32
	var aY, y, aZ, a0, a1, z, Y, Z, a2, aa, a3, a4, ab, ac, a5, a6 int32
	var A, a7, ad, B, h, a8, ae, af, a9, ba, C, bb, bc, bd, be, bf int32
	var D, E, bg, l, bh, bi, bj, bk, bl, n, bm, bn, bo, bp, o, ag int32
	var ah, F, bq, br, bs, bt, bu, bv, bw, G, bx, by, ai, bz, p, i int32
	var bA, aj, H, bB, bC, I, bD, J, bE, bF, K, bG, L, bH, bI, bJ int32
	var ak, al, am, bK, bL, bM, bN, bO, bP, q, bQ, bR, bS, an, bT, bU int32
	var ao, ap, bV, aq, r, bW, ar, bX, as, bY, at, bZ, au, b0, b1, av int32
	var b2, aw, ax, ay, b3, b4, b5, b6, b7, b8, f, b9, ca, cb int32
	_ = bH
	g = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	e = l0
	j = l1
	s = l2
	t = l3
	k = l4
	N = g
	O = g
	P = g
	Q = g
	R = g
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	u = g
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	U = k
	V = N
	v = P
	w = Q
	x = R
k:
	c = U
	W = V
	X = O
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = m.G1
	if aY != 0 {
		goto m
	}
	y = base.B2i32(w == 0)
n:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
	B = y
	h = X
p:
	a8 = m.G1
	ae = 0
	if base.B2i32(a8 == ae)|base.B2i32(u == ae) != 0 {
		goto q
	}
	C = B
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	E = c
t:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(u == 1) != 0 {
		goto u
	}
a:
	bU = m.G1
	if bU == 0 {
		goto v
	}
w:
	bY = m.G1
	if bY == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 40
	aD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = aE
	j = aN
	s = aF
	t = aG
	k = aH
	N = aI
	O = aJ
	P = aK
	Q = aL
	R = aM
	goto g
b:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ay
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = x
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 40
	m.StepsLeft = b
	return 0
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	u = aU
	goto i
j:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e+160))))
	S = aW & 3
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	T = e + 24
	aX = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aX
	V = S
	v = k & 8
	w = k & 1
	x = T
	goto k
m:
	y = W
	goto n
o:
	if y == 0 {
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Y = *(*int32)(unsafe.Add(a, uint32(z+180)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z&8192 != 0 {
		goto z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	aa = a2
A:
	if aa == 0 {
		goto B
	}
	ac = z + 160
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	a6 = a5 & 127
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(a6)
	A = c + 16
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = a7 | 2
	ad = A
C:
	B = ad
	h = z
	goto p
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if a0&(a1^-1) == 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
z:
	aa = int32(uint32(Z)>>15) & 127
	goto A
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ab = a3 & (a4 ^ -1)
	if ab != 0 {
		ad = ab
		goto C
	}
	goto a
q:
	af = 1
	m.StepsLeft = b - 1
	a9 = Fn6366(m, h, af)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == af {
		aw = c
		ax = B
		ay = 0
		goto b
	}
	C = a9
	goto r
s:
	if C == 0 {
		goto D
	}
E:
	be = *(*int32)(unsafe.Add(a, uint32(h+248)))
	if be != 0 {
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h+244)))
	D = bf
G:
	if D == 2 {
		goto a
	}
	E = D
	goto t
D:
	bc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bd = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if bc&(bd^-1)&10 == 0 {
		goto a
	}
	goto E
F:
	D = 2
	goto G
u:
	l = 0
	bh = m.G1
	if bh == 2 {
		goto H
	}
	o = E
	ag = l
	ah = l
	F = l
I:
	bq = m.G1
	if bq == 2 {
		goto J
	}
	G = l
K:
	bx = m.G1
	if bx == 0 {
		goto L
	}
	p = ag
	i = ah
M:
	bA = m.G1
	aj = 0
	if base.B2i32(bA == aj)|base.B2i32(G == aj) != 0 {
		goto N
	}
	I = p
O:
	bD = m.G1
	if bD != 0 {
		goto P
	}
	J = base.B2i32(I != 10)
Q:
	bE = m.G1
	if bE == 0 {
		goto R
	}
	K = I
S:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(G == 1) != 0 {
		goto T
	}
c:
	bJ = m.G1
	if bJ == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = 1
	bT = m.G1
	if bT == an {
		aw = E
		ax = C
		ay = an
		goto b
	}
	goto a
H:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	bn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = bm
	ag = bp
	ah = bn
	F = bo
	goto I
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = am
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = al
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	goto d
J:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	G = bw
	goto K
L:
	by = m.G0
	ai = by - 16
	m.G0 = ai
	bz = *(*int32)(unsafe.Add(a, _consts[85]))
	p = bz
	i = ai
	goto M
N:
	H = 0
	m.StepsLeft = b - 1
	bB = Fn7115(m, o, p, H, H)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		ak = p
		al = F
		am = H
		goto e
	}
	I = bB
	goto O
P:
	J = F
	goto Q
R:
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	bF = *(*int32)(unsafe.Add(a, _consts[86]))
	K = bF
	goto S
T:
	L = 1
	m.StepsLeft = b - 1
	bH = Fn6978(m, o, K, L, i)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == L {
		ak = K
		al = J
		am = L
		goto e
	}
	goto c
U:
	m.G0 = i + 16
	goto d
v:
	if v == 0 {
		goto V
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+180)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap&8192 != 0 {
		goto W
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	aq = bV
X:
	if aq != 0 {
		m.StepsLeft = b
		return 0
	}
V:
	r = *(*int32)(unsafe.Add(a, uint32(x)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(r+84))))
	if bW == 0 {
		goto Y
	}
Z:
	goto w
W:
	aq = int32(uint32(ap)>>15) & 127
	goto X
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(r+16)))
	bX = *(*int32)(unsafe.Add(a, uint32(r+20)))
	as = ar & (bX ^ -1)
	if as != 0 {
		c = r
		W = as
		X = ar
		goto l
	}
	goto Z
x:
	*(*int32)(unsafe.Add(a, uint32(e+196))) = t
	*(*int32)(unsafe.Add(a, uint32(e+192))) = s
	*(*int32)(unsafe.Add(a, uint32(e+168))) = j
	at = e + 160
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	au = 1
	b0 = bZ&252 | au
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(b0)
	b1 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	av = b1 + 172
	b2 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = b2 + au
	m.StepsLeft = b
	return 1
}
func Fn6458(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, au, av, aw, ax, ay, s, az, aA, aB, aC, aD, aE, t, g, N int32
	var y, I, z, aF, aG, aH, aI, aJ, aK, aL, f, aM, O, P, c, aN int32
	var aO, e, aP, Q, aQ, R, aR, aS, J, aT, w, aU, S, aV, T, U int32
	var V, aW, aX, aY, aZ, W, a0, a1, X, a2, Y, Z, a3, a4, h, i int32
	var a5, a6, aa, a7, u, a8, a9, ba, A, bb, ab, ac, B, C, bc, bd int32
	var be, bf, bg, bh, ad, bi, bj, d, ae, bk, bl, K, bm, bn, bo, bp int32
	var bq, br, bs, bt, af, bu, ag, bv, L, bw, ah, bx, by, bz, bA, bB int32
	var bC, bD, ai, bE, bF, bG, aj, bH, ak, bI, bJ, bK, al, D, E, F int32
	var G, H, bL, bM, x, bN, am, bO, bP, bQ, an, bR, bS, ao, ap, aq int32
	var ar, as, at, bT, bU, bV, j, k, l, n, o, p, q, bW, bX, bY int32
	var bZ, b0, b1, v, b2, b3, b4 int32
	_ = bO
	r = 0
	au = m.G1
	if au == 2 {
		goto d
	}
	t = l0
	g = l1
	N = r
	y = r
	I = r
	z = r
e:
	aF = m.G1
	if aF == 2 {
		goto f
	}
	f = r
g:
	aM = m.G1
	if aM == 0 {
		goto h
	}
	P = r
	c = N
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	e = I
k:
	aP = m.G1
	if e != 0 {
		goto l
	}
	Q = 1
m:
	if Q != 0 {
		goto n
	}
	w = t
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	h = y
	i = z
q:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	u = g
s:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
	A = w
u:
	bb = m.G1
	if bb == 0 {
		goto v
	}
	B = A
	C = c
w:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(f == 3) != 0 {
		goto x
	}
	ak = B
y:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	al = ak
	D = u
	E = C
	F = h
	G = e
	H = i
A:
	bL = m.G1
	if bL == 0 {
		goto B
	}
	x = al
C:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
E:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 5) != 0 {
		goto F
	}
G:
	bS = m.G1
	if bS == 0 {
		goto H
	}
	ao = x
	ap = D
	aq = E
	ar = F
	as = G
	at = H
I:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 6) != 0 {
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
d:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = az
	g = aE
	N = aA
	y = aB
	I = aC
	z = aD
	goto e
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = q
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 24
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
	f = aL
	goto g
h:
	O = *(*int32)(unsafe.Add(a, _consts[87]))
	P = base.B2i32(O == 0)
	c = O
	goto i
j:
	if P != 0 {
		al = t
		D = g
		E = c
		F = y
		G = I
		H = z
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+168)))
	e = aO
	goto k
l:
	Q = aP
	goto m
n:
	aQ = m.G1
	R = 0
	if base.B2i32(aQ == R)|base.B2i32(f == R) != 0 {
		goto M
	}
	J = t
N:
	aT = m.G1
	if aT == 0 {
		goto O
	}
	w = J
	goto o
M:
	m.StepsLeft = b - 1
	aR = m.T0[t].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		j = t
		k = g
		l = c
		n = y
		o = e
		p = z
		q = 0
		goto a
	}
	J = aR
	goto N
O:
	m.StepsLeft = b
	return J
p:
	S = c + 192
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = *(*int32)(unsafe.Add(a, uint32(c+24)))
	U = *(*int32)(unsafe.Add(a, uint32(c+12)))
	V = U + 228
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	if T != aW {
		goto P
	}
Q:
	aX = *(*int32)(unsafe.Add(a, uint32(c+196)))
	*(*int32)(unsafe.Add(a, uint32(V))) = T
	aY = *(*int32)(unsafe.Add(a, uint32(U+244)))
	if aY != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c+168))) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	X = a1 + 172
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = a2 - 1
	Y = c + 160
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if Z&3 == 1 {
		goto T
	}
U:
	h = aX
	i = aV
	goto q
P:
	*(*int32)(unsafe.Add(a, uint32(c+164))) = 0
	goto Q
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(c+24)))
	W = aZ + 16
	a0 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = a0 | 4
	goto S
T:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a4 = Z&252 | a3&3
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(a4)
	goto U
r:
	m.StepsLeft = b - 1
	a6 = m.T0[w].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	aa = 1
	a7 = m.G1
	if a7 == aa {
		j = w
		k = g
		l = c
		n = h
		o = e
		p = i
		q = aa
		goto a
	}
	u = a6
	goto s
t:
	m.StepsLeft = b - 1
	a9 = Fn6446(m, c, e, i, h, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		j = w
		k = u
		l = c
		n = h
		o = e
		p = i
		q = 2
		goto a
	}
	A = a9
	goto u
v:
	if A == 0 {
		ao = A
		ap = u
		aq = c
		ar = h
		as = e
		at = i
		goto I
	}
	ab = c + 24
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[89]))) = 0
	B = ac + 112
	C = ab
	goto w
x:
	bd = m.G1
	if bd == 2 {
		goto V
	}
	d = B
	ae = 0
W:
	bk = m.G0
	bl = m.G1
	if bl != 0 {
		goto X
	}
	K = bk
Y:
	bm = m.G1
	bn = m.G1
	if bn == 2 {
		goto Z
	}
	af = 0
aa:
	if base.B2i32(bm == 0)|base.B2i32(af == 0) != 0 {
		goto ab
	}
	ah = d
ac:
	bx = m.G1
	if bx == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bH = m.G1
	if bH == 1 {
		j = B
		k = u
		l = C
		n = h
		o = e
		p = i
		q = 3
		goto a
	}
	ak = aj
	goto y
ae:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = d
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = K
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	aj = 0
	goto c
V:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(ad)))
	bj = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	d = bi
	ae = bj
	goto W
X:
	K = ae
	goto Y
Z:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	af = bt
	goto aa
ab:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	switch bu {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	case 3:
		goto ah
	}
	m.StepsLeft = b - 1
	Fn8100(m, 16946646, 16886370, 108, 16837513)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bw = m.G1
	if bw == 1 {
		goto ae
	}
	ah = L
	goto ac
af:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91]))) = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[93]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[94])) = d
	m.StepsLeft = b - 1
	Fn8223(m, d)
	a = m.M
	b = m.StepsLeft
	L = -1
	goto b
ah:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90]))) = 2
	*(*int32)(unsafe.Add(a, _consts[92])) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	L = bv
	goto b
ag:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90]))) = 2
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = ag
	L = ag
	goto b
ad:
	m.G0 = K
	aj = ah
	goto c
z:
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	bK = m.G0
	*(*int32)(unsafe.Add(a, uint32(bJ+104))) = bK - 4
	m.StepsLeft = b
	return u
B:
	bM = *(*int32)(unsafe.Add(a, _consts[88]))
	x = bM
	goto C
D:
	am = 1
	m.StepsLeft = b - 1
	bO = Fn8174(m, 16968937, 61, am, x)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == am {
		j = x
		k = D
		l = E
		n = F
		o = G
		p = H
		q = 4
		goto a
	}
	goto E
F:
	an = 1
	m.StepsLeft = b - 1
	Fn8101(m, an)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == an {
		j = x
		k = D
		l = E
		n = F
		o = G
		p = H
		q = 5
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	Fn2369(m, 16886531, 2360, 16834787, 16878723)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		j = ao
		k = ap
		l = aq
		n = ar
		o = as
		p = at
		q = 6
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ba, bb, bc, bd, be, ac, bf, bg, bh, J, ad, ae, bi, bj, bk int32
	var bl, bm, bn, bo, bp, av, bq, br, bs, bt, bu, e, bv, bw, bx, by int32
	var bz, bA, bB, K, aw, af, ax, s, t, ag, bC, bD, bE, bF, bG, bH int32
	var bI, h, bJ, bK, ay, c, u, bL, az, L, bM, bN, bO, bP, bQ, N int32
	var bR, bS, bT, bU, d, i, v, aA, bV, bW, bX, bY, bZ, b0, b1, ah int32
	var b2, j, b3, b4, aB, aC, aD, O, P, b5, ai, aE, b6, aF, b7, b8 int32
	var b9, aG, ca, aH, Q, R, cb, cc, aj, cd, aI, ce, cf, aJ, aK, aL int32
	var aM, cg, ch, ci, cj, ck, cl, S, cm, cn, co, aN, cp, T, cq, aO int32
	var ak, k, cr, aP, cs, f, w, l, ct, aQ, cu, aR, cv, n, cw, cx int32
	var o, cy, aS, cz, p, cA, cB, cC, cD, cE, x, cF, cG, cH, cI, cJ int32
	var aT, aU, aV, al, U, cK, cL, cM, cN, cO, cP, cQ, V, cR, cS, aW int32
	var cT, cU, y, W, X, cV, aX, cW, aY, cX, cY, am, cZ, Y, c0, aZ int32
	var Z, c1, c2, a0, c3, z, c4, a1, a2, an, ao, c5, c6, c7, a3, c8 int32
	var a4, c9, ap, aq, ar, as, da, db, dc, dd, de, df, A, dg, dh, di int32
	var a5, dj, at, dk, B, dl, aa, dm, a6, dn, do, ab, dp, dq, dr, ds int32
	var dt, a7, du, q, dv, C, D, E, F, G, H, I, dw, dx, dy, dz int32
	var dA, dB, g, dC, dD, dE, a8, dF, a9, dG, dH, dI, dJ, dK, dL, dM int32
	var au, dN, dO, dP int32
	r = 0
	ba = m.G1
	if ba == 2 {
		goto i
	}
	J = l0
	ad = l1
	ae = l2
j:
	bi = m.G1
	bj = m.G1
	if bj == 2 {
		goto k
	}
	av = 0
l:
	if base.B2i32(bi == 0)|base.B2i32(av == 0) != 0 {
		goto m
	}
	a9 = J
n:
	dG = m.G1
	if dG == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 12
	be = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(ac)))
	bg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	J = bf
	ad = bg
	ae = bh
	goto j
p:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(au))) = J
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ae
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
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
	av = bp
	goto l
m:
	bq = m.G1
	if bq == 2 {
		goto q
	}
	K = ae
	aw = r
	af = r
	ax = r
	s = ad
	t = J
	ag = r
r:
	bC = m.G1
	if bC == 2 {
		goto s
	}
	h = r
t:
	bJ = m.G1
	if bJ == 0 {
		goto u
	}
	c = aw
	u = ax
v:
	bL = m.G1
	az = 0
	if base.B2i32(bL == az)|base.B2i32(h == az) != 0 {
		goto w
	}
	T = af
x:
	cq = m.G1
	if cq == 0 {
		goto y
	}
	ak = K
	k = ag
z:
	cr = m.G1
	if cr == 0 {
		goto A
	}
	f = ak
	w = T
	l = u
B:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
	n = s
D:
	cw = m.G1
	if cw == 0 {
		goto E
	}
	o = t
F:
	cy = m.G1
	if o != 0 {
		goto G
	}
	aS = 1
H:
	if aS != 0 {
		goto I
	}
	B = l
J:
	dl = m.G1
	if dl != 0 {
		goto K
	}
	aa = c + 4
L:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	ab = f
N:
	dp = m.G1
	if dp == 0 {
		goto O
	}
P:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	a7 = B
R:
	du = m.G1
	if du == 0 {
		goto S
	}
T:
	q = a7
a:
	dv = m.G1
	if dv == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dF = m.G1
	if dF == 1 {
		goto p
	}
	a9 = a8
	goto n
q:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 28
	bu = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	by = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = bB
	aw = bw
	af = bx
	ax = by
	s = bA
	t = bv
	ag = bz
	goto r
b:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = I
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 28
	a8 = 0
	goto e
s:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	h = bI
	goto t
u:
	bK = m.G0
	ay = bK - 16
	m.G0 = ay
	c = ay
	u = 2
	goto v
w:
	L = 0
	bM = m.G1
	if bM == 2 {
		goto V
	}
	d = K
	i = 18012304
	v = L
	aA = L
W:
	bV = m.G1
	if bV == 2 {
		goto X
	}
	ah = L
Y:
	b2 = m.G1
	if b2 != 0 {
		goto Z
	}
	j = base.B2i32(d == 0)
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	aD = L
	O = v
	P = j
ac:
	b5 = m.G1
	if b5 == 0 {
		goto ad
	}
ae:
	b6 = m.G1
	aF = 0
	if base.B2i32(b6 == aF)|base.B2i32(ah == aF) != 0 {
		goto af
	}
ag:
	b8 = m.G1
	if b8 == 0 {
		goto ah
	}
ai:
	b9 = m.G1
	if b9 == 0 {
		goto aj
	}
	Q = O
	R = P
c:
	cb = m.G1
	if cb == 0 {
		goto ak
	}
	aj = i
al:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(ah == 1) != 0 {
		goto am
	}
an:
	cf = m.G1
	if cf == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cp = m.G1
	if cp == 1 {
		C = K
		D = af
		E = u
		F = s
		G = t
		H = ag
		I = 0
		goto b
	}
	T = aN
	goto x
V:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 16
	bQ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(N)))
	bS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(N)+12))
	d = bR
	i = bS
	v = bU
	aA = bT
	goto W
g:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aM
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aK
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 16
	aN = 0
	goto f
X:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	ah = b1
	goto Y
Z:
	j = aA
	goto aa
ab:
	if j != 0 {
		Q = v
		R = j
		goto c
	}
	if d&3 != 0 {
		Q = v
		R = j
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b4&31 != 12 {
		Q = v
		R = j
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aC = aB & -2
	aD = aC
	O = aB
	P = aC
	goto ac
ad:
	ai = aD
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == ai {
		goto ai
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ai+52)))
	if aE != 0 {
		ai = aE
		goto ap
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2371(m, P, i)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		aJ = i
		aK = O
		aL = P
		aM = 0
		goto g
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	aG = d + 20
	if O&1 != 0 {
		goto aq
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = ca
ar:
	aN = aH
	goto f
aq:
	aH = aG
	goto ar
ak:
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = cc
	goto al
am:
	m.StepsLeft = b - 1
	Fn2372(m, d, aj)
	a = m.M
	b = m.StepsLeft
	aI = 1
	ce = m.G1
	if ce == aI {
		aJ = aj
		aK = Q
		aL = R
		aM = aI
		goto g
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(T+160))))
	ak = aO
	k = aO & 16
	goto z
A:
	if k != 0 {
		q = u
		goto a
	}
	aP = 3
	if ak&aP == aP {
		q = u
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(T+24)))
	f = cs
	w = c + 12
	l = 2
	goto B
C:
	aQ = 0
	m.StepsLeft = b - 1
	cu = Fn7410(m, f, t, s, aQ, aQ, w)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cv = m.G1
	if cv == aR {
		C = f
		D = w
		E = l
		F = s
		G = t
		H = k
		I = aR
		goto b
	}
	n = cu
	goto D
E:
	if n < 0 {
		q = l
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = cx
	goto F
G:
	aS = cy
	goto H
I:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 2) != 0 {
		goto as
	}
	at = l
at:
	dk = m.G1
	if dk == 0 {
		q = at
		goto a
	}
	B = at
	goto J
as:
	p = 0
	cA = m.G1
	if cA == 2 {
		goto au
	}
	aT = p
	aU = p
	aV = p
	al = p
	U = p
av:
	cK = m.G1
	if cK == 2 {
		goto aw
	}
	V = p
ax:
	cR = m.G1
	if cR == 0 {
		goto ay
	}
	y = aT
	W = aU
	X = aV
az:
	cV = m.G1
	if W != 0 {
		goto aA
	}
	aX = 1
aB:
	if aX != 0 {
		goto aC
	}
	Y = y
aD:
	c0 = m.G1
	if c0 == 0 {
		goto aE
	}
	Z = W
aF:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(V == 1) != 0 {
		goto aG
	}
	z = Y
aH:
	c4 = m.G1
	if c4 == 0 {
		goto aI
	}
	an = Z
	ao = U
aJ:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(V == 2) != 0 {
		goto aK
	}
	a3 = al
aL:
	c8 = m.G1
	if c8 == 0 {
		goto aM
	}
aN:
	a4 = z
aO:
	c9 = m.G1
	if c9 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dj = m.G1
	if dj == 1 {
		C = f
		D = w
		E = l
		F = n
		G = o
		H = k
		I = 2
		goto b
	}
	at = a5
	goto at
au:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 20
	cE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(x)))
	cG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aT = cF
	aU = cG
	aV = cH
	al = cJ
	U = cI
	goto av
d:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = as
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ap
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = al
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 20
	a5 = 0
	goto h
aw:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	V = cQ
	goto ax
ay:
	cS = m.G0
	aW = cS - 16
	m.G0 = aW
	cT = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	cU = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	y = cT
	W = base.B2i32(cU == 0)
	X = aW
	goto az
aA:
	aX = cV
	goto aB
aC:
	cW = m.G1
	aY = 0
	if base.B2i32(cW == aY)|base.B2i32(V == aY) != 0 {
		goto aQ
	}
	am = y
aR:
	cZ = m.G1
	if cZ == 0 {
		a4 = am
		goto aO
	}
	Y = am
	goto aD
aQ:
	m.StepsLeft = b - 1
	cX = Fn2815(m, y, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		ap = y
		aq = W
		ar = U
		as = 0
		goto d
	}
	am = cX
	goto aR
aE:
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aZ
	Z = aZ
	goto aF
aG:
	m.StepsLeft = b - 1
	c2 = Fn2814(m, Z, Y, 7, 24)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	c3 = m.G1
	if c3 == a0 {
		ap = Y
		aq = Z
		ar = U
		as = a0
		goto d
	}
	z = c2
	goto aH
aI:
	a1 = z + 20
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = z + 12
	*(*int64)(unsafe.Add(a, uint32(a2))) = 0
	an = a1
	ao = a2
	goto aJ
aK:
	m.StepsLeft = b - 1
	c6 = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		ap = z
		aq = an
		ar = ao
		as = 2
		goto d
	}
	a3 = c6
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = a3
	goto aN
aP:
	m.G0 = X + 16
	a5 = a4
	goto h
K:
	aa = w
	goto L
M:
	a6 = 0
	m.StepsLeft = b - 1
	dn = Fn7403(m, f, n, o, aa, a6, a6)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		C = f
		D = aa
		E = B
		F = n
		G = o
		H = k
		I = 3
		goto b
	}
	ab = dn
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dq != 0 {
		q = B
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	ds = Fn7405(m, ab)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		C = ab
		D = aa
		E = B
		F = n
		G = o
		H = k
		I = 4
		goto b
	}
	a7 = ds
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	goto T
U:
	m.G0 = c + 16
	a8 = q
	goto e
o:
	m.StepsLeft = b
	return a9
}
func Fn6525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ba, bb, bc, bd, be, ac, bf, bg, bh, J, ad, ae, bi, bj, bk int32
	var bl, bm, bn, bo, bp, av, bq, br, bs, bt, bu, e, bv, bw, bx, by int32
	var bz, bA, bB, K, aw, af, ax, s, t, ag, bC, bD, bE, bF, bG, bH int32
	var bI, h, bJ, bK, ay, c, u, bL, az, L, bM, bN, bO, bP, bQ, N int32
	var bR, bS, bT, bU, d, i, v, aA, bV, bW, bX, bY, bZ, b0, b1, ah int32
	var b2, j, b3, b4, aB, aC, aD, O, P, b5, ai, aE, b6, aF, b7, b8 int32
	var b9, aG, ca, aH, Q, R, cb, cc, aj, cd, aI, ce, cf, aJ, aK, aL int32
	var aM, cg, ch, ci, cj, ck, cl, S, cm, cn, co, aN, cp, T, cq, aO int32
	var ak, k, cr, aP, cs, f, w, l, ct, aQ, cu, aR, cv, n, cw, cx int32
	var o, cy, aS, cz, p, cA, cB, cC, cD, cE, x, cF, cG, cH, cI, cJ int32
	var aT, aU, aV, al, U, cK, cL, cM, cN, cO, cP, cQ, V, cR, cS, aW int32
	var cT, cU, y, W, X, cV, aX, cW, aY, cX, cY, am, cZ, Y, c0, aZ int32
	var Z, c1, c2, a0, c3, z, c4, a1, a2, an, ao, c5, c6, c7, a3, c8 int32
	var a4, c9, ap, aq, ar, as, da, db, dc, dd, de, df, A, dg, dh, di int32
	var a5, dj, at, dk, B, dl, aa, dm, a6, dn, do, ab, dp, dq, dr, ds int32
	var dt, a7, du, q, dv, C, D, E, F, G, H, I, dw, dx, dy, dz int32
	var dA, dB, g, dC, dD, dE, a8, dF, a9, dG, dH, dI, dJ, dK, dL, dM int32
	var au, dN, dO, dP int32
	r = 0
	ba = m.G1
	if ba == 2 {
		goto i
	}
	J = l0
	ad = l1
	ae = l2
j:
	bi = m.G1
	bj = m.G1
	if bj == 2 {
		goto k
	}
	av = 0
l:
	if base.B2i32(bi == 0)|base.B2i32(av == 0) != 0 {
		goto m
	}
	a9 = J
n:
	dG = m.G1
	if dG == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 12
	be = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(ac)))
	bg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	J = bf
	ad = bg
	ae = bh
	goto j
p:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(au))) = J
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ae
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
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
	av = bp
	goto l
m:
	bq = m.G1
	if bq == 2 {
		goto q
	}
	K = ae
	aw = r
	af = r
	ax = r
	s = ad
	t = J
	ag = r
r:
	bC = m.G1
	if bC == 2 {
		goto s
	}
	h = r
t:
	bJ = m.G1
	if bJ == 0 {
		goto u
	}
	c = aw
	u = ax
v:
	bL = m.G1
	az = 0
	if base.B2i32(bL == az)|base.B2i32(h == az) != 0 {
		goto w
	}
	T = af
x:
	cq = m.G1
	if cq == 0 {
		goto y
	}
	ak = K
	k = ag
z:
	cr = m.G1
	if cr == 0 {
		goto A
	}
	f = ak
	w = T
	l = u
B:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
	n = s
D:
	cw = m.G1
	if cw == 0 {
		goto E
	}
	o = t
F:
	cy = m.G1
	if o != 0 {
		goto G
	}
	aS = 1
H:
	if aS != 0 {
		goto I
	}
	B = l
J:
	dl = m.G1
	if dl != 0 {
		goto K
	}
	aa = c + 4
L:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	ab = f
N:
	dp = m.G1
	if dp == 0 {
		goto O
	}
P:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	a7 = B
R:
	du = m.G1
	if du == 0 {
		goto S
	}
T:
	q = a7
a:
	dv = m.G1
	if dv == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dF = m.G1
	if dF == 1 {
		goto p
	}
	a9 = a8
	goto n
q:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 28
	bu = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	by = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = bB
	aw = bw
	af = bx
	ax = by
	s = bA
	t = bv
	ag = bz
	goto r
b:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = I
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 28
	a8 = 0
	goto e
s:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	h = bI
	goto t
u:
	bK = m.G0
	ay = bK - 16
	m.G0 = ay
	c = ay
	u = 2
	goto v
w:
	L = 0
	bM = m.G1
	if bM == 2 {
		goto V
	}
	d = K
	i = 18012304
	v = L
	aA = L
W:
	bV = m.G1
	if bV == 2 {
		goto X
	}
	ah = L
Y:
	b2 = m.G1
	if b2 != 0 {
		goto Z
	}
	j = base.B2i32(d == 0)
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	aD = L
	O = v
	P = j
ac:
	b5 = m.G1
	if b5 == 0 {
		goto ad
	}
ae:
	b6 = m.G1
	aF = 0
	if base.B2i32(b6 == aF)|base.B2i32(ah == aF) != 0 {
		goto af
	}
ag:
	b8 = m.G1
	if b8 == 0 {
		goto ah
	}
ai:
	b9 = m.G1
	if b9 == 0 {
		goto aj
	}
	Q = O
	R = P
c:
	cb = m.G1
	if cb == 0 {
		goto ak
	}
	aj = i
al:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(ah == 1) != 0 {
		goto am
	}
an:
	cf = m.G1
	if cf == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cp = m.G1
	if cp == 1 {
		C = K
		D = af
		E = u
		F = s
		G = t
		H = ag
		I = 0
		goto b
	}
	T = aN
	goto x
V:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 16
	bQ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(N)))
	bS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(N)+12))
	d = bR
	i = bS
	v = bU
	aA = bT
	goto W
g:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aM
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aK
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 16
	aN = 0
	goto f
X:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	ah = b1
	goto Y
Z:
	j = aA
	goto aa
ab:
	if j != 0 {
		Q = v
		R = j
		goto c
	}
	if d&3 != 0 {
		Q = v
		R = j
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b4&31 != 12 {
		Q = v
		R = j
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aC = aB & -2
	aD = aC
	O = aB
	P = aC
	goto ac
ad:
	ai = aD
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == ai {
		goto ai
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ai+52)))
	if aE != 0 {
		ai = aE
		goto ap
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2371(m, P, i)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		aJ = i
		aK = O
		aL = P
		aM = 0
		goto g
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	aG = d + 20
	if O&1 != 0 {
		goto aq
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = ca
ar:
	aN = aH
	goto f
aq:
	aH = aG
	goto ar
ak:
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = cc
	goto al
am:
	m.StepsLeft = b - 1
	Fn2372(m, d, aj)
	a = m.M
	b = m.StepsLeft
	aI = 1
	ce = m.G1
	if ce == aI {
		aJ = aj
		aK = Q
		aL = R
		aM = aI
		goto g
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(T+160))))
	ak = aO
	k = aO & 16
	goto z
A:
	if k != 0 {
		q = u
		goto a
	}
	aP = 3
	if ak&aP == aP {
		q = u
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(T+24)))
	f = cs
	w = c + 12
	l = 2
	goto B
C:
	aQ = 0
	m.StepsLeft = b - 1
	cu = Fn7410(m, f, t, s, aQ, aQ, w)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cv = m.G1
	if cv == aR {
		C = f
		D = w
		E = l
		F = s
		G = t
		H = k
		I = aR
		goto b
	}
	n = cu
	goto D
E:
	if n < 0 {
		q = l
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = cx
	goto F
G:
	aS = cy
	goto H
I:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 2) != 0 {
		goto as
	}
	at = l
at:
	dk = m.G1
	if dk == 0 {
		q = at
		goto a
	}
	B = at
	goto J
as:
	p = 0
	cA = m.G1
	if cA == 2 {
		goto au
	}
	aT = p
	aU = p
	aV = p
	al = p
	U = p
av:
	cK = m.G1
	if cK == 2 {
		goto aw
	}
	V = p
ax:
	cR = m.G1
	if cR == 0 {
		goto ay
	}
	y = aT
	W = aU
	X = aV
az:
	cV = m.G1
	if W != 0 {
		goto aA
	}
	aX = 1
aB:
	if aX != 0 {
		goto aC
	}
	Y = y
aD:
	c0 = m.G1
	if c0 == 0 {
		goto aE
	}
	Z = W
aF:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(V == 1) != 0 {
		goto aG
	}
	z = Y
aH:
	c4 = m.G1
	if c4 == 0 {
		goto aI
	}
	an = Z
	ao = U
aJ:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(V == 2) != 0 {
		goto aK
	}
	a3 = al
aL:
	c8 = m.G1
	if c8 == 0 {
		goto aM
	}
aN:
	a4 = z
aO:
	c9 = m.G1
	if c9 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dj = m.G1
	if dj == 1 {
		C = f
		D = w
		E = l
		F = n
		G = o
		H = k
		I = 2
		goto b
	}
	at = a5
	goto at
au:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 20
	cE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(x)))
	cG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aT = cF
	aU = cG
	aV = cH
	al = cJ
	U = cI
	goto av
d:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = as
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ap
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = al
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 20
	a5 = 0
	goto h
aw:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	V = cQ
	goto ax
ay:
	cS = m.G0
	aW = cS - 16
	m.G0 = aW
	cT = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	cU = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	y = cT
	W = base.B2i32(cU == 0)
	X = aW
	goto az
aA:
	aX = cV
	goto aB
aC:
	cW = m.G1
	aY = 0
	if base.B2i32(cW == aY)|base.B2i32(V == aY) != 0 {
		goto aQ
	}
	am = y
aR:
	cZ = m.G1
	if cZ == 0 {
		a4 = am
		goto aO
	}
	Y = am
	goto aD
aQ:
	m.StepsLeft = b - 1
	cX = Fn2815(m, y, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		ap = y
		aq = W
		ar = U
		as = 0
		goto d
	}
	am = cX
	goto aR
aE:
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aZ
	Z = aZ
	goto aF
aG:
	m.StepsLeft = b - 1
	c2 = Fn2814(m, Z, Y, 7, 24)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	c3 = m.G1
	if c3 == a0 {
		ap = Y
		aq = Z
		ar = U
		as = a0
		goto d
	}
	z = c2
	goto aH
aI:
	a1 = z + 20
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = z + 12
	*(*int64)(unsafe.Add(a, uint32(a2))) = 0
	an = a1
	ao = a2
	goto aJ
aK:
	m.StepsLeft = b - 1
	c6 = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		ap = z
		aq = an
		ar = ao
		as = 2
		goto d
	}
	a3 = c6
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = a3
	goto aN
aP:
	m.G0 = X + 16
	a5 = a4
	goto h
K:
	aa = w
	goto L
M:
	a6 = 0
	m.StepsLeft = b - 1
	dn = Fn7403(m, f, n, o, aa, a6, a6)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		C = f
		D = aa
		E = B
		F = n
		G = o
		H = k
		I = 3
		goto b
	}
	ab = dn
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dq != 0 {
		q = B
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	ds = Fn7408(m, ab)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		C = ab
		D = aa
		E = B
		F = n
		G = o
		H = k
		I = 4
		goto b
	}
	a7 = ds
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	goto T
U:
	m.G0 = c + 16
	a8 = q
	goto e
o:
	m.StepsLeft = b
	return a9
}
func Fn6649(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, cv, cw, cx, ba, bb, bc, cy, bd, be, d, t, aw, bf, ax, ay int64
	var bg, bh, e, az, bi, U, bj, aA, cz, cA, l, bk, bl, i, aB, V int64
	var n, W, bm, bn, bo, bp, bq, X, Y, G, aC, Z, aa, H, o, u int64
	var v, ab, I, cB, cC, p, br, bs, j, ac, aD, aE, cD, cE, q, bt int64
	var bu, k, aF, ad, aG, ae, af, ag, w, x, y int64
	var cF, cG, cH, cI, cJ, z, cK, cL, cM, J, aH, r, cN, cO, cP, cQ int32
	var cR, cS, cT, s, cU, ah, cV, ai, cW, aj, cX, K, cY, cZ, bv, bw int32
	var c0, c1, c2, c3, c4, c5, c6, bx, c7, c8, c9, da, db, dc, dd, by int32
	var de, df, aI, dg, bz, bA, dh, di, dj, dk, dl, dm, dn, bB, do, dp int32
	var dq, dr, ds, dt, du, dv, bC, aJ, dw, bD, dx, dy, dz, dA, dB, aK int32
	var dC, bE, dD, dE, dF, dG, dH, dI, dJ, bF, dK, bG, dL, ak, dM, bH int32
	var bI, dN, dO, f, dP, bJ, bK, bL, dQ, bM, dR, dS, dT, dU, dV, dW int32
	var dX, aL, dY, dZ, d0, aM, bN, d1, bO, d2, bP, d3, d4, bQ, bR, bS int32
	var aN, bT, al, d5, bU, d6, d7, bV, bW, d8, aO, d9, bX, bY, am, aP int32
	var ea, bZ, eb, ec, ed, ee, ef, aQ, eg, b0, eh, ei, ej, ek, el, em int32
	var en, b1, eo, b2, ep, an, eq, b3, b4, er, es, g, et, b5, b6, b7 int32
	var eu, b8, ev, ew, ex, ey, ez, eA, eB, aR, eC, eD, eE, aS, eF, aT int32
	var eG, aU, aV, eH, b9, eI, eJ, eK, eL, eM, aW, eN, ca, eO, eP, eQ int32
	var eR, eS, eT, eU, cb, eV, cc, eW, ao, eX, cd, ce, eY, eZ, h, e0 int32
	var cf, cg, ch, e1, ci, e2, e3, e4, e5, e6, e7, e8, aX, e9, fa, fb int32
	var aY, fc, cj, aZ, a0, fd, ck, L, N, fe, ap, ff, fg, fh, fi, fj int32
	var aq, fk, fl, fm, fn, c, A, cl, ar, fo, fp, fq, fr, fs, ft, fu int32
	var as, fv, fw, cm, a1, O, fx, P, a2, a3, Q, at, cn, co, cp, B int32
	var fy, fz, fA, cq, fB, fC, a4, fD, R, fE, fF, a5, fG, fH, cr, au int32
	var S, fI, cs, ct, fJ, fK, fL, a6, a7, a8, fM, fN, fO, fP, fQ, fR int32
	var av, fS, fT, fU, cu, fV, a9, fW, fX, C, D, E, fY, fZ, f0, f1 int32
	var f2, f3, F, f4, f5, f6 int32
	T = 0
	cF = m.G1
	if cF == 2 {
		goto p
	}
	J = l0
	aH = l1
	r = l2
	ba = T
	bb = T
	bc = T
q:
	cN = m.G1
	if cN == 2 {
		goto r
	}
	s = 0
s:
	cU = m.G1
	if cU == 0 {
		goto t
	}
	ah = aH
	d = ba
	t = bb
	aw = bc
u:
	cV = m.G1
	if cV == 0 {
		goto v
	}
	ai = ah
	ax = aw
w:
	cW = m.G1
	if cW == 0 {
		goto x
	}
	aj = ai
	e = t
	az = ax
	bi = T
y:
	cX = m.G1
	if cX == 0 {
		goto z
	}
	K = aj
	U = az
A:
	cY = m.G1
	if cY == 0 {
		goto B
	}
C:
	cZ = m.G1
	bv = 0
	if base.B2i32(cZ == bv)|base.B2i32(s == bv) != 0 {
		goto D
	}
E:
	du = m.G1
	if du == 0 {
		goto F
	}
G:
	dv = m.G1
	if dv == 0 {
		goto H
	}
	aJ = K
	aA = U
I:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(s == 1) != 0 {
		goto J
	}
	bO = aJ
K:
	d2 = m.G1
	if d2 == 0 {
		goto L
	}
	bP = bO
	aB = aA
M:
	d3 = m.G1
	if d3 == 0 {
		goto N
	}
	bT = bP
	bo = d
	bp = e
	bq = aB
O:
	al = bT
	X = bo
	Y = bp
	G = bq
b:
	d5 = m.G1
	if d5 == 0 {
		goto P
	}
	bU = al
	aC = X
	Z = Y
	aa = G
Q:
	d6 = m.G1
	if d6 == 0 {
		goto R
	}
	bW = bU
	o = aC
	u = Z
	v = aa
S:
	d8 = m.G1
	if d8 == 0 {
		goto T
	}
	am = bW
	aP = r
	I = u
U:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(s == 2) != 0 {
		goto V
	}
	aT = aP
W:
	eG = m.G1
	if eG == 0 {
		L = am
		N = aT
		ae = o
		af = I
		ag = v
		goto i
	}
	aU = am
	aV = aT
	ac = o
	aD = I
	aE = v
X:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(s == 3) != 0 {
		goto Y
	}
	cj = aU
Z:
	aZ = aV
	aF = ac
	ad = aD
	aG = aE
	a0 = cj
j:
	fd = m.G1
	if fd != 0 {
		goto aa
	}
	ck = base.I32_wrap_i64(ad)
ab:
	L = a0
	N = ck
	ae = aF
	af = ad
	ag = aG
i:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(s == 4) != 0 {
		goto ac
	}
	a9 = L
ad:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(s == 5) != 0 {
		goto ae
	}
k:
	m.StepsLeft = b
	return
p:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 36
	cJ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(z)))
	cL = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cv = *(*int64)(unsafe.Add(a, uint32(z)+12))
	cw = *(*int64)(unsafe.Add(a, uint32(z)+20))
	cx = *(*int64)(unsafe.Add(a, uint32(z)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	J = cK
	aH = cM
	r = cL
	ba = cv
	bb = cw
	bc = cx
	goto q
a:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = E
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(F))) = J
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(F)+20)) = x
	*(*int64)(unsafe.Add(a, uint32(F)+28)) = y
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 36
	m.StepsLeft = b
	return
r:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	s = cT
	goto s
t:
	cy = *(*int64)(unsafe.Add(a, uint32(r)))
	bd = *(*int64)(unsafe.Add(a, uint32(aH)))
	be = bd & 1
	ah = base.B2i32(be == 0)
	d = bd
	t = cy
	aw = be
	goto u
v:
	if ah != 0 {
		bW = ah
		o = d
		u = t
		v = aw
		goto S
	}
	bf = t & 1
	ai = base.B2i32(bf == 0)
	ax = bf
	goto w
x:
	if ai != 0 {
		bU = ai
		aC = d
		Z = t
		aa = ax
		goto Q
	}
	ay = 1
	bg = t >> (uint(ay) % 64)
	bh = bg + ay
	aj = base.B2i32(2 < uint64(bh))
	e = bg
	az = ay
	bi = bh
	goto y
z:
	if aj != 0 {
		bP = aj
		aB = az
		goto M
	}
	K = base.I32_wrap_i64(bi)
	U = e
	goto A
B:
	switch K - 1 {
	case 0:
	case 1:
		al = K
		X = d
		Y = e
		G = U
		goto b
	default:
		goto G
	}
	goto C
D:
	bw = 0
	c0 = m.G1
	if c0 == 2 {
		goto af
	}
	bx = bw
ag:
	c7 = m.G1
	if c7 == 2 {
		goto ah
	}
	by = bw
ai:
	de = m.G1
	if de == 0 {
		goto aj
	}
	aI = bx
ak:
	dg = m.G1
	bz = 0
	if base.B2i32(dg == bz)|base.B2i32(by == bz) != 0 {
		goto al
	}
am:
	di = m.G1
	if di == 0 {
		goto an
	}
ao:
	dt = m.G1
	if dt == 1 {
		C = K
		D = r
		w = d
		x = e
		y = U
		E = 0
		goto a
	}
	goto E
af:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bx = c6
	goto ag
ap:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bA
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + bB
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = aI
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + bB
	goto ao
ah:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	by = dd
	goto ai
aj:
	df = *(*int32)(unsafe.Add(a, _consts[95]))
	aI = df
	goto ak
al:
	bA = 0
	m.StepsLeft = b - 1
	Fn2345(m, aI, 16921984, bA)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto ap
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bj = 1
	bC = base.B2i32(-9223372036854775807 < d)
	if -9223372036854775807 < d {
		al = bC
		X = d
		Y = e
		G = bj
		goto b
	}
	aJ = bC
	aA = bj
	goto I
J:
	bD = 0
	dx = m.G1
	if dx == 2 {
		goto aq
	}
	l = 4611686018427387904
	bE = bD
	bk = 0
ar:
	dD = m.G1
	if dD == 2 {
		goto as
	}
	bF = bD
at:
	dK = m.G1
	if dK == 0 {
		goto au
	}
	ak = bE
	i = bk
av:
	dM = m.G1
	bH = 0
	if base.B2i32(dM == bH)|base.B2i32(bF == bH) != 0 {
		goto aw
	}
	f = ak
ax:
	dP = m.G1
	if dP == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bN = 1
	d1 = m.G1
	if d1 == bN {
		C = aJ
		D = r
		w = d
		x = e
		y = aA
		E = bN
		goto a
	}
	bO = aM
	goto K
aq:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 20
	dB = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dB)))
	cz = *(*int64)(unsafe.Add(a, uint32(aK)))
	cA = *(*int64)(unsafe.Add(a, uint32(aK)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	l = cz
	bE = dC
	bk = cA
	goto ar
az:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = l
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(aL)+12)) = i
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 20
	aM = 0
	goto c
as:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bF = dJ
	goto at
au:
	if !(uint64(l+1073741824) <= 2147483647) {
		bl = l >> 63
		dL = *(*int32)(unsafe.Add(a, _consts[22]))
		ak = dL
		i = bl ^ l - bl
		goto av
	}
	bG = 1
	aM = base.I32_wrap_i64(l)<<(uint(bG)%32) | bG
	goto c
aw:
	bI = 1
	m.StepsLeft = b - 1
	dN = Fn1604(m, ak, 2, bI)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == bI {
		goto az
	}
	f = dN
	goto ax
ay:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if bJ&16384 != 0 {
		goto aA
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(dQ))) = i
	if 4294967296 <= uint64(i) {
		goto aB
	}
	bM = base.B2i32(base.I32_wrap_i64(i) != 0)
aC:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bM
aD:
	if l < 0 {
		goto aE
	}
aF:
	aM = f
	goto c
aA:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = i
	if base.I32_wrap_i64(i) != 0 {
		goto aG
	}
	bK = 0
aH:
	if 4294967296 <= uint64(i) {
		goto aI
	}
	bL = bK
aJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ&-16744449 | bL
	goto aD
aG:
	bK = 32768
	goto aH
aI:
	bL = 65536
	goto aJ
aB:
	bM = 2
	goto aC
aE:
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dR & -8193
	goto aF
L:
	*(*int64)(unsafe.Add(a, uint32(J))) = 1
	m.StepsLeft = b
	return
N:
	V = d >> 1
	d4 = base.B2i32(V == 0)
	if V == 0 {
		al = d4
		X = V
		Y = e
		G = aB
		goto b
	}
	n = base.I64_rem_s(V, e)
	if 0 < e {
		goto aK
	}
	bR = base.B2i32(n <= 0)
	if n <= 0 {
		aN = bR
		W = n
		goto l
	}
	bS = bR
aL:
	aN = bS
	W = n + e
l:
	bm = 1
	bn = W << (uint(bm) % 64)
	bT = aN
	bo = W
	bp = bn
	bq = bn | bm
	goto O
aK:
	bQ = base.B2i32(n < 0)
	if n < 0 {
		bS = bQ
		goto aL
	}
	aN = bQ
	W = n
	goto l
P:
	*(*int64)(unsafe.Add(a, uint32(J))) = G
	m.StepsLeft = b
	return
R:
	H = aC >> 1
	d7 = base.B2i32(2147483647 < uint64(H+1073741824))
	if 2147483647 < uint64(H+1073741824) {
		aU = d7
		aV = r
		ac = H
		aD = Z
		aE = aa
		goto X
	}
	bV = 1
	aZ = r
	aF = H
	ad = Z
	aG = aa
	a0 = base.I32_wrap_i64(H)<<(uint(bV)%32) | bV
	goto j
T:
	aO = base.I32_wrap_i64(o)
	d9 = base.B2i32(u&1 == 0)
	if u&1 == 0 {
		aZ = d9
		aF = o
		ad = u
		aG = v
		a0 = aO
		goto j
	}
	ab = u >> 1
	bX = base.B2i32(2147483647 < uint64(ab+1073741824))
	if bX != 0 {
		am = aO
		aP = bX
		I = ab
		goto U
	}
	bY = 1
	L = aO
	N = base.I32_wrap_i64(ab)<<(uint(bY)%32) | bY
	ae = o
	af = ab
	ag = v
	goto i
V:
	bZ = 0
	eb = m.G1
	if eb == 2 {
		goto aM
	}
	p = I
	b0 = bZ
	br = 0
aN:
	eh = m.G1
	if eh == 2 {
		goto aO
	}
	b1 = bZ
aP:
	eo = m.G1
	if eo == 0 {
		goto aQ
	}
	an = b0
	j = br
aR:
	eq = m.G1
	b3 = 0
	if base.B2i32(eq == b3)|base.B2i32(b1 == b3) != 0 {
		goto aS
	}
	g = an
aT:
	et = m.G1
	if et == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eF = m.G1
	if eF == 1 {
		C = am
		D = aP
		w = o
		x = I
		y = v
		E = 2
		goto a
	}
	aT = aS
	goto W
aM:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 20
	ef = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ef)))
	cB = *(*int64)(unsafe.Add(a, uint32(aQ)))
	cC = *(*int64)(unsafe.Add(a, uint32(aQ)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	p = cB
	b0 = eg
	br = cC
	goto aN
aV:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int64)(unsafe.Add(a, uint32(aR))) = p
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(aR)+12)) = j
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 20
	aS = 0
	goto d
aO:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	b1 = en
	goto aP
aQ:
	if !(uint64(p+1073741824) <= 2147483647) {
		bs = p >> 63
		ep = *(*int32)(unsafe.Add(a, _consts[22]))
		an = ep
		j = bs ^ p - bs
		goto aR
	}
	b2 = 1
	aS = base.I32_wrap_i64(p)<<(uint(b2)%32) | b2
	goto d
aS:
	b4 = 1
	m.StepsLeft = b - 1
	er = Fn1604(m, an, 2, b4)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == b4 {
		goto aV
	}
	g = er
	goto aT
aU:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b5&16384 != 0 {
		goto aW
	}
	eu = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int64)(unsafe.Add(a, uint32(eu))) = j
	if 4294967296 <= uint64(j) {
		goto aX
	}
	b8 = base.B2i32(base.I32_wrap_i64(j) != 0)
aY:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = b8
aZ:
	if p < 0 {
		goto a0
	}
a1:
	aS = g
	goto d
aW:
	*(*int64)(unsafe.Add(a, uint32(g+12))) = j
	if base.I32_wrap_i64(j) != 0 {
		goto a2
	}
	b6 = 0
a3:
	if 4294967296 <= uint64(j) {
		goto a4
	}
	b7 = b6
a5:
	*(*int32)(unsafe.Add(a, uint32(g))) = b5&-16744449 | b7
	goto aZ
a2:
	b6 = 32768
	goto a3
a4:
	b7 = 65536
	goto a5
aX:
	b8 = 2
	goto aY
a0:
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ev & -8193
	goto a1
Y:
	b9 = 0
	eI = m.G1
	if eI == 2 {
		goto a6
	}
	q = ac
	ca = b9
	bt = 0
a7:
	eO = m.G1
	if eO == 2 {
		goto a8
	}
	cb = b9
a9:
	eV = m.G1
	if eV == 0 {
		goto ba
	}
	ao = ca
	k = bt
bb:
	eX = m.G1
	cd = 0
	if base.B2i32(eX == cd)|base.B2i32(cb == cd) != 0 {
		goto bc
	}
	h = ao
bd:
	e0 = m.G1
	if e0 == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fc = m.G1
	if fc == 1 {
		C = aU
		D = aV
		w = ac
		x = aD
		y = aE
		E = 3
		goto a
	}
	cj = aY
	goto Z
a6:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 20
	eM = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(eM)))
	cD = *(*int64)(unsafe.Add(a, uint32(aW)))
	cE = *(*int64)(unsafe.Add(a, uint32(aW)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	q = cD
	ca = eN
	bt = cE
	goto a7
bf:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int64)(unsafe.Add(a, uint32(aX))) = q
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(aX)+12)) = k
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 20
	aY = 0
	goto e
a8:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	cb = eU
	goto a9
ba:
	if !(uint64(q+1073741824) <= 2147483647) {
		bu = q >> 63
		eW = *(*int32)(unsafe.Add(a, _consts[22]))
		ao = eW
		k = bu ^ q - bu
		goto bb
	}
	cc = 1
	aY = base.I32_wrap_i64(q)<<(uint(cc)%32) | cc
	goto e
bc:
	ce = 1
	m.StepsLeft = b - 1
	eY = Fn1604(m, ao, 2, ce)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == ce {
		goto bf
	}
	h = eY
	goto bd
be:
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	if cf&16384 != 0 {
		goto bg
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int64)(unsafe.Add(a, uint32(e1))) = k
	if 4294967296 <= uint64(k) {
		goto bh
	}
	ci = base.B2i32(base.I32_wrap_i64(k) != 0)
bi:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = ci
bj:
	if q < 0 {
		goto bk
	}
bl:
	aY = h
	goto e
bg:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = k
	if base.I32_wrap_i64(k) != 0 {
		goto bm
	}
	cg = 0
bn:
	if 4294967296 <= uint64(k) {
		goto bo
	}
	ch = cg
bp:
	*(*int32)(unsafe.Add(a, uint32(h))) = cf&-16744449 | ch
	goto bj
bm:
	cg = 32768
	goto bn
bo:
	ch = 65536
	goto bp
bh:
	ci = 2
	goto bi
bk:
	e2 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e2 & -8193
	goto bl
aa:
	ck = aZ
	goto ab
ac:
	ap = 0
	ff = m.G1
	if ff == 2 {
		goto bq
	}
	c = L
	A = N
	cl = ap
	ar = ap
br:
	fo = m.G1
	if fo == 2 {
		goto bs
	}
	as = ap
bt:
	fv = m.G1
	if fv == 0 {
		goto bu
	}
	a1 = ap
	O = cl
bv:
	fx = m.G1
	if fx == 0 {
		goto bw
	}
	cp = a1
	B = ar
bx:
	fy = m.G1
	if fy == 0 {
		goto by
	}
bz:
	fA = m.G1
	cq = 0
	if base.B2i32(fA == cq)|base.B2i32(as == cq) != 0 {
		goto bA
	}
	a4 = B
bB:
	fD = m.G1
	if fD == 0 {
		au = c
		S = a4
		goto f
	}
	R = a4
g:
	fE = m.G1
	if fE == 0 {
		goto bC
	}
bD:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(as == 1) != 0 {
		goto bE
	}
	cr = R
bF:
	au = c
	S = cr
f:
	fI = m.G1
	if fI == 0 {
		goto bG
	}
	cs = au
	ct = S
bH:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(as == 2) != 0 {
		goto bI
	}
bJ:
	fL = m.G1
	if fL == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fV = m.G1
	if fV == 1 {
		C = L
		D = N
		w = ae
		x = af
		y = ag
		E = 4
		goto a
	}
	a9 = cu
	goto ad
bq:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 16
	fj = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(aq)))
	fl = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	c = fk
	A = fl
	cl = fn
	ar = fm
	goto br
h:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = a8
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a6
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = O
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 16
	cu = 0
	goto m
bs:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	as = fu
	goto bt
bu:
	fw = m.G0
	cm = fw - 16
	m.G0 = cm
	a1 = base.B2i32(A&1 == 0)
	O = cm
	goto bv
bw:
	if a1 != 0 {
		co = ar
		goto n
	}
	P = A >> 1
	if P == 0 {
		cs = c
		ct = ar
		goto bH
	}
	a2 = 1
	if c&a2 == 0 {
		co = a2
		goto n
	}
	a3 = c >> 1
	if base.B2i32(a3 == -1073741824)&base.B2i32(P == -1) != 0 {
		au = a3
		S = a2
		goto f
	}
	Q = base.I32_rem_s(a3, P)
	if 0 < P {
		goto bL
	}
	if Q <= 0 {
		at = Q
		goto o
	}
bM:
	at = Q + P
o:
	cn = 1
	au = at
	S = at<<(uint(cn)%32) | cn
	goto f
n:
	cp = base.B2i32(c == 0)
	B = co
	goto bx
bL:
	if Q < 0 {
		goto bM
	}
	at = Q
	goto o
by:
	if cp != 0 {
		R = B
		goto g
	}
	if c&3 != 0 {
		R = B
		goto g
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)))
	if fz&31 != 10 {
		R = B
		goto g
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	fB = Fn1672(m, c, A)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		a6 = c
		a7 = B
		a8 = 0
		goto h
	}
	a4 = fB
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(O))) = A
	goto bD
bE:
	a5 = 1
	m.StepsLeft = b - 1
	fG = Fn6978(m, c, 37, a5, O)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == a5 {
		a6 = c
		a7 = R
		a8 = a5
		goto h
	}
	cr = fG
	goto bF
bG:
	m.G0 = O + 16
	cu = S
	goto m
bI:
	m.StepsLeft = b - 1
	Fn4229(m)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		a6 = cs
		a7 = ct
		a8 = 2
		goto h
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn6574(m, J, a9)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		C = a9
		D = N
		w = ae
		x = af
		y = ag
		E = 5
		goto a
	}
	goto k
	goto k
}
func Fn6723(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bw, bx, by, bz, bA, l, bB, bC, bD, bE, e, Q, R, an, bF int32
	var bG, bH, bI, bJ, bK, bL, g, bM, bN, ao, h, bO, ap, aq, bP, bQ int32
	var bR, bS, bT, ar, bU, bV, n, as, bW, S, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, at, b5, b6, T, b7, au, av, aw, b8, b9, ax, ca, cb, cc int32
	var cd, ce, cf, ay, cg, ch, ci, az, cj, o, ck, cl, p, f, cm, q int32
	var cn, i, co, cp, cq, cr, cs, r, ct, cu, cv, cw, s, aA, aB, aC int32
	var cx, cy, cz, cA, cB, cC, cD, aD, cE, cF, U, aE, aF, aG, aH, aI int32
	var cG, t, cH, aJ, u, aK, v, cI, aL, cJ, aM, aN, aO, aP, aQ, cK int32
	var V, W, cL, aR, cM, cN, cO, cP, cQ, cR, cS, cT, w, cU, cV, cW int32
	var aS, cX, X, cY, cZ, c0, c1, c2, c3, x, c4, c5, c6, c7, j, aT int32
	var Y, aU, c8, c9, da, db, dc, dd, de, Z, df, dg, aV, dh, y, d int32
	var di, z, dj, aW, k, dk, dl, dm, dn, do, A, dp, dq, dr, ds, B int32
	var aX, aY, aZ, dt, du, dv, dw, dx, dy, dz, a0, dA, dB, aa, a1, a2 int32
	var a3, a4, a5, dC, C, dD, a6, D, a7, E, dE, a8, dF, a9, ba, bb int32
	var bc, bd, dG, ab, ac, dH, be, dI, dJ, dK, dL, dM, dN, dO, dP, F int32
	var dQ, dR, dS, dT, bf, dU, bg, G, ad, dV, bh, H, ae, dW, dX, bi int32
	var dY, bj, dZ, d0, bk, bl, af, d1, d2, I, d3, d4, ag, d5, bm, d6 int32
	var bn, bo, bp, d7, d8, d9, ea, eb, ec, J, ed, ee, ef, bq, eg, ah int32
	var eh, br, ei, ej, ek, ai, el, bs, bt, em, en, aj, bu, ak, eo, ep int32
	var K, eq, er, al, es, bv, et, am, eu, L, N, O, ev, ew, ex, ey int32
	var ez, eA, P, eB, eC, eD int32
	c = 0
	bw = m.G1
	if bw == 2 {
		goto p
	}
	e = l0
	Q = c
	R = c
	an = c
q:
	bF = m.G1
	if bF == 2 {
		goto r
	}
	g = c
s:
	bM = m.G1
	if bM == 0 {
		goto t
	}
	h = an
u:
	bO = m.G1
	ap = 0
	if base.B2i32(bO == ap)|base.B2i32(g == ap) != 0 {
		goto v
	}
	o = R
w:
	ck = m.G1
	if ck == 0 {
		goto x
	}
	p = Q
	f = o
y:
	cm = m.G1
	if cm == 0 {
		goto z
	}
	q = p
A:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
C:
	X = q
D:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	ah = X
F:
	eh = m.G1
	if ah != 0 {
		goto G
	}
	br = 1
H:
	if br != 0 {
		goto I
	}
	ak = f
J:
	eo = m.G1
	if eo == 0 {
		goto K
	}
L:
	am = ak
b:
	eu = m.G1
	if eu == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 16
	bA = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = bB
	Q = bE
	R = bC
	an = bD
	goto q
a:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = O
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(P))) = e
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = h
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 16
	m.StepsLeft = b
	return 0
r:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	g = bL
	goto s
t:
	bN = m.G0
	ao = bN - 16
	m.G0 = ao
	h = ao
	goto u
v:
	aq = 0
	bP = m.G1
	if bP == 2 {
		goto N
	}
	n = e
	as = aq
O:
	bW = m.G1
	if bW != 0 {
		goto P
	}
	S = 0
Q:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto R
	}
	at = aq
S:
	if base.B2i32(bX == 0)|base.B2i32(at == 0) != 0 {
		goto T
	}
	T = n
U:
	b7 = m.G1
	if b7 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cj = m.G1
	if cj == 1 {
		L = Q
		N = R
		O = 0
		goto a
	}
	o = az
	goto w
W:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = n
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = S
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 8
	az = 0
	goto c
N:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(ar)))
	bV = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	n = bU
	as = bV
	goto O
P:
	S = as
	goto Q
R:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	at = b4
	goto S
T:
	m.StepsLeft = b - 1
	b5 = Fn1920(m, n)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto W
	}
	T = b5
	goto U
V:
	au = 0
	if au < T {
		goto X
	}
	av = au
Y:
	aw = av & 16777215
	b8 = *(*int32)(unsafe.Add(a, _consts[28]))
	if aw < b8 {
		goto Z
	}
	ax = S
aa:
	az = ax
	goto c
X:
	av = T
	goto Y
Z:
	b9 = *(*int32)(unsafe.Add(a, uint32(aw<<4)+uint32(_consts[29])))
	ax = b9
	goto aa
x:
	if o != 0 {
		am = o
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, _consts[32]))
	p = cl
	f = 0
	goto y
z:
	if p != 0 {
		X = p
		goto D
	}
	q = h + 12
	goto A
B:
	i = 0
	co = m.G1
	if co == 2 {
		goto ab
	}
	s = q
	aA = i
	aB = i
	aC = i
ac:
	cx = m.G1
	if cx == 2 {
		goto ad
	}
	aD = i
ae:
	cE = m.G1
	if cE == 0 {
		goto af
	}
	aJ = i
	u = aA
	aK = aB
	v = aC
ag:
	cI = m.G1
	if cI == 0 {
		goto ah
	}
	W = aK
ai:
	cL = m.G1
	aR = 0
	if base.B2i32(cL == aR)|base.B2i32(aD == aR) != 0 {
		goto aj
	}
d:
	cN = m.G1
	if cN == 0 {
		goto ak
	}
e:
	aS = 1
	cX = m.G1
	if cX == aS {
		L = q
		N = f
		O = aS
		goto a
	}
	goto C
ab:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	cu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = ct
	aA = cw
	aB = cu
	aC = cv
	goto ac
al:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	goto e
ad:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aD = cD
	goto ae
af:
	cF = m.G0
	U = cF - 16
	m.G0 = U
	aE = *(*int32)(unsafe.Add(a, _consts[62]))
	aF = *(*int32)(unsafe.Add(a, _consts[32]))
	if aF != 0 {
		t = aF
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aG
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	if aI == aH {
		t = aH
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	t = cG
f:
	cH = *(*int32)(unsafe.Add(a, uint32(aE+44)))
	aJ = base.B2i32(t != cH)
	u = U
	aK = t
	v = aE
	goto ag
ah:
	if aJ == 0 {
		goto am
	}
	aN = *(*int32)(unsafe.Add(a, _consts[32]))
	if aN != 0 {
		V = aN
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aO
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(aO+28)))
	if aQ == aP {
		V = aP
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	V = cK
g:
	W = V
	goto ai
am:
	aL = v + 48
	cJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	goto d
aj:
	m.StepsLeft = b - 1
	Fn7437(m, W, v, s)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto al
	}
	goto d
ak:
	m.G0 = u + 16
	goto e
E:
	cZ = m.G1
	if cZ == 2 {
		goto an
	}
	j = e
	aT = c
	Y = c
	aU = c
ao:
	c8 = m.G1
	if c8 == 2 {
		goto ap
	}
	Z = c
aq:
	df = m.G1
	if df == 0 {
		goto ar
	}
	y = aT
	d = aU
as:
	di = m.G1
	if di == 0 {
		goto at
	}
	z = y
au:
	dj = m.G1
	aW = 0
	if base.B2i32(dj == aW)|base.B2i32(Z == aW) != 0 {
		goto av
	}
aw:
	bf = z
ax:
	dU = m.G1
	if dU == 0 {
		goto ay
	}
	G = bf
	ad = Y
az:
	dV = m.G1
	if dV == 0 {
		goto aA
	}
	H = G
	ae = ad
aB:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(Z == 1) != 0 {
		goto aC
	}
	bj = j
aD:
	dZ = m.G1
	if dZ == 0 {
		goto aE
	}
	bl = H
aF:
	af = bl
h:
	d1 = m.G1
	if d1 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eg = m.G1
	if eg == 1 {
		L = X
		N = f
		O = 2
		goto a
	}
	ah = bq
	goto F
an:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 16
	c3 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(x)))
	c5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = c4
	aT = c5
	Y = c7
	aU = c6
	goto ao
j:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = bp
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(J))) = j
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bo
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 16
	bq = 0
	goto i
ap:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	Z = de
	goto aq
ar:
	dg = m.G0
	aV = dg - 16
	m.G0 = aV
	dh = *(*int32)(unsafe.Add(a, _consts[32]))
	y = dh
	d = aV
	goto as
at:
	if y != 0 {
		bf = y
		goto ax
	}
	z = d + 8
	goto au
av:
	k = 0
	dk = m.G1
	if dk == 2 {
		goto aH
	}
	B = z
	aX = k
	aY = k
	aZ = k
aI:
	dt = m.G1
	if dt == 2 {
		goto aJ
	}
	a0 = k
aK:
	dA = m.G1
	if dA == 0 {
		goto aL
	}
	a6 = k
	D = aX
	a7 = aY
	E = aZ
aM:
	dE = m.G1
	if dE == 0 {
		goto aN
	}
	ac = a7
aO:
	dH = m.G1
	be = 0
	if base.B2i32(dH == be)|base.B2i32(a0 == be) != 0 {
		goto aP
	}
k:
	dJ = m.G1
	if dJ == 0 {
		goto aQ
	}
l:
	dT = m.G1
	if dT == 1 {
		bn = z
		bo = Y
		bp = 0
		goto j
	}
	goto aw
aH:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(A)))
	dq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = dp
	aX = ds
	aY = dq
	aZ = dr
	goto aI
aR:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 16
	goto l
aJ:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	a0 = dz
	goto aK
aL:
	dB = m.G0
	aa = dB - 16
	m.G0 = aa
	a1 = *(*int32)(unsafe.Add(a, _consts[62]))
	a2 = *(*int32)(unsafe.Add(a, _consts[32]))
	if a2 != 0 {
		C = a2
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = a3
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(a3+28)))
	if a5 == a4 {
		C = a4
		goto m
	}
	dC = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	C = dC
m:
	dD = *(*int32)(unsafe.Add(a, uint32(a1+44)))
	a6 = base.B2i32(C != dD)
	D = aa
	a7 = C
	E = a1
	goto aM
aN:
	if a6 == 0 {
		goto aS
	}
	ba = *(*int32)(unsafe.Add(a, _consts[32]))
	if ba != 0 {
		ab = ba
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bb
	bc = 0
	bd = *(*int32)(unsafe.Add(a, uint32(bb+28)))
	if bd == bc {
		ab = bc
		goto n
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	ab = dG
n:
	ac = ab
	goto aO
aS:
	a8 = E + 48
	dF = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = dF + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	goto k
aP:
	m.StepsLeft = b - 1
	Fn7437(m, ac, E, B)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aR
	}
	goto k
aQ:
	m.G0 = D + 16
	goto l
ay:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bg
	G = -1
	ad = base.B2i32(j == bg)
	goto az
aA:
	if ad != 0 {
		af = G
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, _consts[96]))
	if bh == 0 {
		af = G
		goto h
	}
	H = d + 12
	ae = bh
	goto aB
aC:
	m.StepsLeft = b - 1
	dX = Fn5818(m, ae, j, H)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dY = m.G1
	if dY == bi {
		bn = H
		bo = ae
		bp = bi
		goto j
	}
	bj = dX
	goto aD
aE:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bj != 0 {
		goto aT
	}
	bk = -1
aU:
	bl = bk
	goto aF
aT:
	bk = d0
	goto aU
aG:
	d2 = *(*int32)(unsafe.Add(a, _consts[32]))
	if d2 == 0 {
		goto aV
	}
aW:
	m.G0 = d + 16
	bq = af
	goto i
aV:
	I = *(*int32)(unsafe.Add(a, _consts[62]))
	d3 = *(*int32)(unsafe.Add(a, uint32(I+184)))
	d4 = *(*int32)(unsafe.Add(a, uint32(I+44)))
	if d3 == d4 {
	}
	ag = I + 48
	d5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	bm = d5 - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bm
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bm
	d6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if d6 == 0 {
		goto aX
	}
aY:
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(I+44))) = 0
	goto aY
G:
	br = eh
	goto H
I:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(g == 3) != 0 {
		goto aZ
	}
	ai = e
a0:
	el = m.G1
	if el != 0 {
		goto a1
	}
	bs = 0
	if ai < bs {
		aj = bs
		goto o
	}
	bt = ai & 16777215
	em = *(*int32)(unsafe.Add(a, _consts[28]))
	if em <= bt {
		aj = 0
		goto o
	}
	en = *(*int32)(unsafe.Add(a, uint32(bt<<4)+uint32(_consts[29])))
	aj = en
o:
	bu = aj
a2:
	ak = bu
	goto J
aZ:
	m.StepsLeft = b - 1
	ej = Fn1935(m, e)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		L = ah
		N = f
		O = 3
		goto a
	}
	ai = ej
	goto a0
a1:
	bu = f
	goto a2
K:
	ep = *(*int32)(unsafe.Add(a, _consts[32]))
	if ep != 0 {
		am = ak
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[62]))
	eq = *(*int32)(unsafe.Add(a, uint32(K+184)))
	er = *(*int32)(unsafe.Add(a, uint32(K+44)))
	if eq == er {
	}
	al = K + 48
	es = *(*int32)(unsafe.Add(a, uint32(al)))
	bv = es - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = bv
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bv
	et = *(*int32)(unsafe.Add(a, uint32(al)))
	if et == 0 {
		goto a3
	}
a4:
	goto L
a3:
	*(*int32)(unsafe.Add(a, uint32(K+44))) = 0
	goto a4
M:
	m.G0 = h + 16
	m.StepsLeft = b
	return am
}
func Fn6744(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aV, aW, aX, aY, aZ, q, a0, a1, a2, a3, e, h, an, j, a4 int32
	var a5, a6, a7, a8, a9, ba, r, bb, i, bc, bd, ao, ap, k, l, aq int32
	var be, G, ar, bf, as, bg, bh, bi, at, bj, d, s, bk, bl, H, au int32
	var f, g, av, I, J, K, t, aw, L, N, O, u, ax, v, w, ay int32
	var P, Q, R, x, az, S, T, U, y, aA, z, A, bm, bn, aB, V int32
	var W, X, B, aC, Y, Z, aa, C, aD, D, E, aE, ab, bo, aF, aG int32
	var aH, ac, ad, aI, bp, bq, aJ, ae, aK, aL, aM, af, br, aN, bs, bt int32
	var ag, ah, aO, bu, bv, bw, bx, aP, aQ, c, n, o, by, aR, bz, bA int32
	var aS, aT, aU, bB, bC, ai, bD, bE, bF, aj, ak, al, am, bG, bH, bI int32
	var bJ, bK, bL, F, bM, bN, bO int32
	p = 0
	aV = m.G1
	if aV == 2 {
		goto g
	}
	e = l0
	h = l1
	an = p
	j = p
h:
	a4 = m.G1
	if a4 == 2 {
		goto i
	}
	r = p
j:
	bb = m.G1
	if bb != 0 {
		goto k
	}
	i = base.B2i32(e == 0)
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	k = i
	l = j
	aq = p
n:
	be = m.G1
	if be == 0 {
		goto o
	}
p:
	bf = m.G1
	as = 0
	if base.B2i32(bf == as)|base.B2i32(r == as) != 0 {
		goto q
	}
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	n = k
	o = l
b:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
w:
	bA = m.G1
	if bA == 0 {
		goto x
	}
	aS = e
	aT = n
	aU = o
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	ai = aS
A:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(r == 2) != 0 {
		goto B
	}
C:
	bF = m.G1
	if bF == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 16
	aZ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e = a0
	h = a1
	an = a3
	j = a2
	goto h
c:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = am
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aj
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ak
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	m.StepsLeft = b
	return 0
i:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	r = ba
	goto j
k:
	i = an
	goto l
m:
	if i != 0 {
		n = i
		o = j
		goto b
	}
	if e&3 != 0 {
		n = i
		o = j
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if bd&31 != 12 {
		n = i
		o = j
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ap = ao & -2
	k = ap
	l = ao
	aq = ap
	goto n
o:
	G = aq
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 18010928 {
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if ar != 0 {
		G = ar
		goto E
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn2371(m, k, 18010928)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		aj = e
		ak = k
		al = l
		am = 0
		goto c
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	at = e + 20
	if l&1 == 0 {
		goto F
	}
	d = at
G:
	if d == 0 {
		aS = d
		aT = k
		aU = l
		goto y
	}
	s = 2
	if h == 0 {
		c = s
		goto a
	}
	if h&3 != 0 {
		c = s
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if bk&31 != 12 {
		c = s
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h+16)))
	H = bl & -2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 18010928 {
		goto I
	}
	au = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if au != 0 {
		H = au
		goto H
	}
	c = s
a:
	m.StepsLeft = b
	return c
F:
	bj = *(*int32)(unsafe.Add(a, uint32(at)))
	d = bj
	goto G
I:
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if g == f {
		c = f
		goto a
	}
	av = 8
	I = *(*int32)(unsafe.Add(a, uint32(g+av)))
	J = *(*int32)(unsafe.Add(a, uint32(d+av)))
	if I != J {
		goto J
	}
K:
	ay = 12
	P = *(*int32)(unsafe.Add(a, uint32(g+ay)))
	Q = *(*int32)(unsafe.Add(a, uint32(d+ay)))
	if P != Q {
		goto L
	}
M:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if bm != bn {
		c = f
		goto a
	}
	aB = 28
	V = *(*int32)(unsafe.Add(a, uint32(g+aB)))
	W = *(*int32)(unsafe.Add(a, uint32(d+aB)))
	if V != W {
		goto N
	}
O:
	aE = 20
	ab = *(*int32)(unsafe.Add(a, uint32(d+aE)))
	bo = *(*int32)(unsafe.Add(a, uint32(g+aE)))
	if ab != bo {
		c = f
		goto a
	}
	aF = 16
	aG = *(*int32)(unsafe.Add(a, uint32(d+aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(g+aF)))
	if aG != aH {
		goto P
	}
Q:
	aM = 60
	af = *(*int32)(unsafe.Add(a, uint32(d+aM)))
	br = *(*int32)(unsafe.Add(a, uint32(g+aM)))
	if af != br {
		c = f
		goto a
	}
	if af <= 0 {
		goto R
	}
	aN = 48
	bs = *(*int32)(unsafe.Add(a, uint32(g+aN)))
	bt = *(*int32)(unsafe.Add(a, uint32(d+aN)))
	ag = bt
	ah = bs
	aO = af
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ag)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if bv != bx {
		c = f
		goto a
	}
	aP = 24
	aQ = aO - 1
	if aQ != 0 {
		ag = ag + aP
		ah = ah + aP
		aO = aQ
		goto S
	}
	m.StepsLeft = b
	return 6
J:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if t == 0 {
		v = K
		w = t
		goto d
	}
	if K != t {
		v = K
		w = t
		goto d
	}
	aw = 1
	L = J + aw
	N = I + aw
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if u == 0 {
		v = O
		w = u
		goto d
	}
	ax = 1
	if O == u {
		L = L + ax
		N = N + ax
		goto T
	}
	v = O
	w = u
d:
	if w-v != 0 {
		c = f
		goto a
	}
	goto K
L:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if x == 0 {
		z = R
		A = x
		goto e
	}
	if R != x {
		z = R
		A = x
		goto e
	}
	az = 1
	S = Q + az
	T = P + az
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if y == 0 {
		z = U
		A = y
		goto e
	}
	aA = 1
	if U == y {
		S = S + aA
		T = T + aA
		goto U
	}
	z = U
	A = y
e:
	if A-z != 0 {
		c = f
		goto a
	}
	goto M
N:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if B == 0 {
		D = X
		E = B
		goto f
	}
	if X != B {
		D = X
		E = B
		goto f
	}
	aC = 1
	Y = W + aC
	Z = V + aC
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if C == 0 {
		D = aa
		E = C
		goto f
	}
	aD = 1
	if aa == C {
		Y = Y + aD
		Z = Z + aD
		goto V
	}
	D = aa
	E = C
f:
	if E-D != 0 {
		c = f
		goto a
	}
	goto O
P:
	if ab != 0 {
		goto W
	}
X:
	aL = 0
Y:
	if aL != 0 {
		c = f
		goto a
	}
	goto Q
W:
	ac = aG
	ad = aH
	aI = ab
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aJ = bp - bq
	if aJ != 0 {
		aL = aJ
		goto Y
	}
	ae = 1
	aK = aI - ae
	if aK != 0 {
		ac = ac + ae
		ad = ad + ae
		aI = aK
		goto Z
	}
	goto X
R:
	m.StepsLeft = b
	return 6
v:
	m.StepsLeft = b - 1
	Fn2372(m, e, 16783022)
	a = m.M
	b = m.StepsLeft
	aR = 1
	bz = m.G1
	if bz == aR {
		aj = e
		ak = n
		al = o
		am = aR
		goto c
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = bC
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, ai, 16816364, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		aj = ai
		ak = aT
		al = aU
		am = 2
		goto c
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6822(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bG, bH, bI, bJ, bK, k, bL, bM, bN, bO, bP, bQ, c, l, ax int32
	var ay, az, x, bR, bS, bT, bU, bV, bW, bX, h, bY, bZ, aA, b0, b1 int32
	var y, d, f, b2, b3, V, W, aB, aC, b4, b5, b6, aD, G, b7, aE int32
	var z, b8, b9, ca, cb, cc, H, cd, ce, cf, cg, I, aF, aG, aH, ch int32
	var ci, cj, ck, cl, cm, cn, aI, co, cp, X, aJ, aK, aL, aM, aN, cq int32
	var J, cr, aO, K, aP, L, cs, aQ, ct, aR, aS, aT, aU, aV, cu, Y int32
	var Z, cv, aW, cw, cx, cy, cz, cA, cB, cC, cD, N, cE, cF, cG, cH int32
	var aa, cI, i, cJ, cK, aX, cL, g, cM, ab, ac, O, aY, aZ, a0, a1 int32
	var a2, ad, a3, a4, ae, a5, a6, af, a7, a8, cN, ag, A, cO, a9, cP int32
	var ba, cQ, cR, n, cS, cT, cU, cV, cW, cX, cY, ah, cZ, c0, c1, ai int32
	var B, aj, c2, c3, c4, c5, c6, c7, c8, bb, c9, bc, ak, da, bd, db int32
	var dc, dd, de, df, dg, dh, di, al, dj, dk, dl, be, dm, am, dn, bf int32
	var bg, do, C, e, bh, dp, dq, bi, bj, dr, an, ao, bk, bl, ap, P int32
	var bm, bn, bo, bp, bq, br, Q, j, D, R, ds, bs, o, dt, du, bt int32
	var bu, aq, E, S, F, dv, bv, dw, bw, bx, T, dx, dy, ar, dz, by int32
	var dA, bz, bA, as, at, au, av, dB, dC, U, dD, dE, dF, bB, bC, bD int32
	var bE, bF, dG, dH, aw, dI, dJ, dK, p, q, r, s, t, u, dL, dM int32
	var dN, dO, dP, dQ, v, dR, dS, dT int32
	w = 0
	bG = m.G1
	if bG == 2 {
		goto k
	}
	c = l0
	l = l1
	ax = w
	ay = w
	az = w
	x = w
l:
	bR = m.G1
	if bR == 2 {
		goto m
	}
	h = w
n:
	bY = m.G1
	if bY == 0 {
		goto o
	}
	y = ax
	d = ay
	f = az
p:
	b2 = m.G1
	if b2 == 0 {
		goto q
	}
	G = y
r:
	b7 = m.G1
	aE = 0
	if base.B2i32(b7 == aE)|base.B2i32(h == aE) != 0 {
		goto s
	}
t:
	aa = G
c:
	cI = m.G1
	if cI != 0 {
		goto u
	}
	i = f + 7
v:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	g = x
x:
	cM = m.G1
	if cM == 0 {
		goto y
	}
	A = l
z:
	cO = m.G1
	if A != 0 {
		goto A
	}
	a9 = 1
B:
	if a9 != 0 {
		goto C
	}
	bf = c
	bg = A
D:
	do = m.G1
	if do == 0 {
		goto E
	}
	bo = bf
	bp = bg
	bq = i
	br = d
F:
	Q = bo
	j = bp
	D = bq
	R = br
b:
	ds = m.G1
	if ds == 0 {
		goto G
	}
	bt = Q
	bu = R
H:
	aq = bt
	E = j
	S = D
	F = bu
d:
	dv = m.G1
	if dv == 0 {
		goto I
	}
	bA = aq
	as = E
	at = S
	au = F
	av = g
J:
	dB = m.G1
	if dB == 0 {
		goto K
	}
	U = bA
L:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
N:
	dF = m.G1
	if dF == 0 {
		goto O
	}
	bB = U
	bC = as
	bD = at
	bE = au
	bF = av
P:
	dG = m.G1
	if dG == 0 {
		goto Q
	}
	aw = bB
R:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
T:
	dK = m.G1
	if dK == 0 {
		goto U
	}
	m.StepsLeft = b
	return
k:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 24
	bK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = bL
	l = bQ
	ax = bM
	ay = bN
	az = bO
	x = bP
	goto l
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = u
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = p
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = t
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 24
	m.StepsLeft = b
	return
m:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	h = bX
	goto n
o:
	bZ = m.G0
	aA = bZ - 16
	m.G0 = aA
	b0 = *(*int32)(unsafe.Add(a, _consts[32]))
	b1 = *(*int32)(unsafe.Add(a, _consts[97]))
	y = b0
	d = b1
	f = aA
	goto p
q:
	if y != 0 {
		aa = y
		goto c
	}
	b3 = m.G0
	V = 16
	W = b3 - V
	m.G0 = W
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aC+V)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+32)))
	m.G0 = W + V
	if base.B2i32(b6 == b4) == 0 {
		bA = c
		as = l
		at = y
		au = d
		av = x
		goto J
	}
	aD = *(*int32)(unsafe.Add(a, _consts[32]))
	if aD != 0 {
		aa = aD
		goto c
	}
	G = f + 8
	goto r
s:
	z = 0
	b8 = m.G1
	if b8 == 2 {
		goto V
	}
	I = G
	aF = z
	aG = z
	aH = z
W:
	ch = m.G1
	if ch == 2 {
		goto X
	}
	aI = z
Y:
	co = m.G1
	if co == 0 {
		goto Z
	}
	aO = z
	K = aF
	aP = aG
	L = aH
aa:
	cs = m.G1
	if cs == 0 {
		goto ab
	}
	Z = aP
ac:
	cv = m.G1
	aW = 0
	if base.B2i32(cv == aW)|base.B2i32(aI == aW) != 0 {
		goto ad
	}
e:
	cx = m.G1
	if cx == 0 {
		goto ae
	}
f:
	cH = m.G1
	if cH == 1 {
		p = c
		q = l
		r = G
		s = d
		t = x
		u = 0
		goto a
	}
	goto t
V:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(H)))
	ce = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = cd
	aF = cg
	aG = ce
	aH = cf
	goto W
af:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(N))) = I
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = K
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 16
	goto f
X:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aI = cn
	goto Y
Z:
	cp = m.G0
	X = cp - 16
	m.G0 = X
	aJ = *(*int32)(unsafe.Add(a, _consts[62]))
	aK = *(*int32)(unsafe.Add(a, _consts[32]))
	if aK != 0 {
		J = aK
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aL
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	if aN == aM {
		J = aM
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	J = cq
g:
	cr = *(*int32)(unsafe.Add(a, uint32(aJ+44)))
	aO = base.B2i32(J != cr)
	K = X
	aP = J
	L = aJ
	goto aa
ab:
	if aO == 0 {
		goto ag
	}
	aS = *(*int32)(unsafe.Add(a, _consts[32]))
	if aS != 0 {
		Y = aS
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aT
	aU = 0
	aV = *(*int32)(unsafe.Add(a, uint32(aT+28)))
	if aV == aU {
		Y = aU
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	Y = cu
h:
	Z = Y
	goto ac
ag:
	aQ = L + 48
	ct = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = ct + 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	*(*int32)(unsafe.Add(a, uint32(I))) = aR
	goto e
ad:
	m.StepsLeft = b - 1
	Fn7437(m, Z, L, I)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto af
	}
	goto e
ae:
	m.G0 = K + 16
	goto f
u:
	i = aa
	goto v
w:
	m.StepsLeft = b - 1
	cK = Fn6803(m, l, i)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cL = m.G1
	if cL == aX {
		p = c
		q = l
		r = i
		s = d
		t = x
		u = aX
		goto a
	}
	g = cK
	goto x
y:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac <= ab {
		ag = ab
		goto i
	}
	if 174 < uint32(c) {
		goto ah
	}
	O = c
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aZ = 2
	a0 = aY + ac<<(uint(aZ)%32)
	a1 = 1
	a2 = ac - a1
	ad = O & a2
	a3 = *(*int32)(unsafe.Add(a, uint32(a0+ad<<(uint(aZ)%32))))
	if O != int32(uint32(a3)>>(uint(a1)%32)) {
		goto aj
	}
	a8 = ad
ak:
	cN = *(*int32)(unsafe.Add(a, uint32(aY+a8<<2)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = cN
	ag = 1
i:
	A = ag
	goto z
ah:
	O = int32(uint32(c) >> 4)
	goto ai
aj:
	a4 = ad
	ae = 1
	a5 = a3
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a5&1 == 0 {
		ag = ab
		goto i
	}
	a6 = 1
	af = (a4 + ae) & a2
	a7 = *(*int32)(unsafe.Add(a, uint32(a0+af<<2)))
	if O != int32(uint32(a7)>>(uint(a6)%32)) {
		a4 = af
		ae = ae + a6
		a5 = a7
		goto al
	}
	a8 = af
	goto ak
A:
	a9 = cO
	goto B
C:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 2) != 0 {
		goto am
	}
	n = A
an:
	cS = m.G1
	if cS == 0 {
		goto ao
	}
ap:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(h == 3) != 0 {
		goto aq
	}
	am = c
ar:
	dn = m.G1
	if dn == 0 {
		Q = am
		j = n
		D = i
		R = d
		goto b
	}
	bf = am
	bg = n
	goto D
am:
	ba = 1
	m.StepsLeft = b - 1
	cQ = Fn2827(m, ba, 12)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == ba {
		p = c
		q = A
		r = i
		s = d
		t = g
		u = 2
		goto a
	}
	n = cQ
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	goto ap
aq:
	cU = m.G1
	if cU == 2 {
		goto as
	}
	ai = d
	B = c
	aj = n
at:
	c2 = m.G1
	if c2 == 2 {
		goto au
	}
	bb = 0
av:
	c9 = m.G1
	if c9 == 0 {
		goto aw
	}
	ak = B
ax:
	da = m.G1
	bd = 0
	if base.B2i32(da == bd)|base.B2i32(bb == bd) != 0 {
		goto ay
	}
az:
	dc = m.G1
	if dc == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dm = m.G1
	if dm == 1 {
		p = c
		q = n
		r = i
		s = d
		t = g
		u = 3
		goto a
	}
	am = be
	goto ar
as:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 12
	cY = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = cZ
	B = c0
	aj = c1
	goto at
aB:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aj
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	be = 0
	goto j
au:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bb = c8
	goto av
aw:
	if 174 < uint32(B) {
		goto aC
	}
	bc = B
aD:
	ak = bc
	goto ax
aC:
	bc = int32(uint32(B) >> 4)
	goto aD
ay:
	m.StepsLeft = b - 1
	Fn6329(m, ai, ak, aj)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aB
	}
	goto az
aA:
	be = 1
	goto j
E:
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	dp = base.B2i32(e == bh)
	if e == bh {
		Q = dp
		j = C
		D = e
		R = d
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bi = 0
	bj = base.B2i32(dq == bi)
	if bj == bi {
		goto aE
	}
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	an = dr - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		Q = an
		j = C
		D = e
		R = d
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bk = 0
	bl = base.B2i32(ao == bk)
	if bl == bk {
		goto aF
	}
	bm = ao
	bn = bl
aG:
	m.StepsLeft = b - 1
	Fn2967(m, e)
	a = m.M
	b = m.StepsLeft
	bo = bm
	bp = C
	bq = e
	br = bn
	goto F
aE:
	aq = bj
	E = C
	S = e
	F = 1
	goto d
aF:
	ap = ao
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	m.StepsLeft = b - 1
	Fn2967(m, ap)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		ap = P
		goto aH
	}
	bm = P
	bn = P
	goto aG
G:
	bs = 0
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	dt = *(*int32)(unsafe.Add(a, uint32(j)))
	if o == dt {
		aq = o
		E = j
		S = D
		F = bs
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = du + 1
	bt = o
	bu = bs
	goto H
I:
	bv = 8
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(g+bv))))
	*(*uint8)(unsafe.Add(a, uint32(E+bv))) = uint8(dw)
	bw = *(*int32)(unsafe.Add(a, _consts[32]))
	if bw == 0 {
		goto aI
	}
	bz = bw
aJ:
	if F != 0 {
		bB = bz
		bC = E
		bD = S
		bE = F
		bF = g
		goto P
	}
	m.G0 = f + 16
	m.StepsLeft = b
	return
aI:
	bx = f + 8
	T = *(*int32)(unsafe.Add(a, _consts[62]))
	dx = *(*int32)(unsafe.Add(a, uint32(T+184)))
	dy = *(*int32)(unsafe.Add(a, uint32(T+44)))
	if dx == dy {
	}
	ar = T + 48
	dz = *(*int32)(unsafe.Add(a, uint32(ar)))
	by = dz - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = by
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	dA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dA == 0 {
		goto aK
	}
aL:
	bz = bx
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(T+44))) = 0
	goto aL
K:
	dC = *(*int32)(unsafe.Add(a, _consts[98]))
	U = dC
	goto L
M:
	m.StepsLeft = b - 1
	Fn2345(m, U, 16799841, 0)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		p = U
		q = as
		r = at
		s = au
		t = av
		u = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	dH = *(*int32)(unsafe.Add(a, _consts[20]))
	aw = dH
	goto R
S:
	m.StepsLeft = b - 1
	Fn2345(m, aw, 16819745, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		p = aw
		q = bC
		r = bD
		s = bE
		t = bF
		u = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6834(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bA, bB, bC, bD, bE, d, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, g, r, av, aw, ax, ay, az, aA, aB, aC, bP, bQ, bR, bS, bT int32
	var bU, bV, l, bW, bX, h, S, bY, T, aD, U, aE, bZ, H, b0, V int32
	var b1, b2, aF, aG, aH, aI, b3, s, aJ, b4, aK, aL, aM, aN, aO, aP int32
	var b5, aQ, b6, W, i, X, t, n, I, J, k, o, b7, aR, b8, b9 int32
	var j, ca, cb, cc, cd, ce, cf, cg, aS, ch, ci, c, aT, cj, ck, Y int32
	var cl, cm, cn, co, cp, cq, cr, cs, aU, ct, aV, cu, Z, cv, aW, cw int32
	var cx, cy, cz, cA, cB, cC, aX, cD, cE, cF, aY, aZ, cG, p, cH, u int32
	var cI, cJ, v, cK, w, cL, cM, cN, cO, cP, K, cQ, cR, cS, cT, L int32
	var a0, a1, a2, cU, cV, cW, cX, cY, cZ, c0, a3, c1, c2, a4, a5, a6 int32
	var a7, c3, a8, a9, ba, c4, c5, c6, aa, bb, ab, ac, ad, bc, bd, ae int32
	var c7, be, c8, c9, da, db, dc, dd, de, df, N, dg, dh, di, bf, dj int32
	var af, dk, O, ag, dl, bg, dm, P, ah, dn, do, dp, bh, dq, dr, ds int32
	var bi, bj, bk, bl, ai, q, aj, ak, dt, bm, du, al, dv, bn, am, an int32
	var bo, dw, x, dx, dy, Q, dz, dA, ao, dB, ap, bp, aq, bq, dC, R int32
	var dD, ar, dE, dF, br, bs, bt, dG, dH, as, bu, dI, bv, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, at, dR, dS, dT, dU, dV, dW, dX, bw, dY, bx int32
	var dZ, au, d0, by, d1, d2, d3, d4, d5, d6, d7, bz, d8, d9, ea, eb int32
	var ec, ed, ee, ef, y, z, A, B, C, D, E, F, G, eg, eh, ei int32
	var ej, ek, el, e, em, en, eo int32
	f = 0
	bA = m.G1
	if bA == 2 {
		goto i
	}
	g = l0
	r = l1
	av = f
	aw = f
	ax = f
	ay = f
	az = f
	aA = f
	aB = f
	aC = f
j:
	bP = m.G1
	if bP == 2 {
		goto k
	}
	l = f
l:
	bW = m.G1
	if bW == 0 {
		goto m
	}
	i = av
	X = aw
	t = ax
	n = ay
	I = az
	J = aA
	k = aB
	o = aC
n:
	b7 = m.G1
	aR = 0
	if base.B2i32(b7 == aR)|base.B2i32(l == aR) != 0 {
		goto o
	}
	j = X
p:
	ca = m.G1
	if ca == 0 {
		goto q
	}
r:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	p = I
t:
	cH = m.G1
	if cH != 0 {
		goto u
	}
	u = base.B2i32(p == 0)
v:
	cI = m.G1
	if cI == 0 {
		goto w
	}
	v = r
x:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	af = n
z:
	dk = m.G1
	if dk == 0 {
		bl = g
		ai = v
		q = j
		aj = af
		ak = o
		goto A
	}
	O = v
	ag = af
B:
	dl = m.G1
	if dl == 0 {
		goto C
	}
	P = j
	ah = o
D:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(l == 3) != 0 {
		goto E
	}
	bh = g
F:
	dq = m.G1
	if dq == 0 {
		goto G
	}
	bi = O
	bj = P
	bk = ah
H:
	bl = bh
	ai = bi
	q = bj
	aj = ag
	ak = bk
A:
	dt = m.G1
	if dt == 0 {
		goto I
	}
	as = bl
	bu = k
J:
	dI = m.G1
	if as != 0 {
		goto K
	}
	bv = 1
L:
	if bv != 0 {
		goto M
	}
N:
	ef = m.G1
	if ef == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
i:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 40
	bE = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = bF
	r = bO
	av = bG
	aw = bH
	ax = bI
	ay = bK
	az = bJ
	aA = bL
	aB = bM
	aC = bN
	goto j
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = G
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = F
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 40
	m.StepsLeft = b
	return
k:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	l = bV
	goto l
m:
	bX = m.G0
	h = bX - 32
	m.G0 = h
	S = 0
	bY = m.G0
	T = bY - 16
	m.G0 = T
	aD = *(*int32)(unsafe.Add(a, _consts[32]))
	if aD == S {
		goto Q
	}
	H = aD
R:
	if H != 0 {
		goto S
	}
T:
	V = H
e:
	m.StepsLeft = b - 1
	b1 = Fn2800(m, V)
	a = m.M
	b = m.StepsLeft
	aF = b1
U:
	aG = 16
	aH = aF + aG
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	b3 = aI | 8
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(b3)
	m.G0 = T + aG
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	aJ = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[32]))
	if b4 != aJ {
	}
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 10
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aK
	aL = 12
	aM = *(*int32)(unsafe.Add(a, uint32(s+aL)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(s+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+44)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aN+aL)))
	aQ = base.B2i32(aP != b5)
	if aQ == aK {
		goto V
	}
	W = aJ
W:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = W
	i = h
	X = W
	t = s
	n = 0
	I = aQ
	J = aP
	k = aI << 28 >> 31 & 6
	o = aM
	goto n
X:
	b2 = *(*int32)(unsafe.Add(a, uint32(H+328)))
	aF = b2
	goto U
Q:
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	if U == 0 {
		V = S
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(U+28)))
	if aE == 0 {
		V = S
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	H = bZ
	goto R
S:
	b0 = *(*int32)(unsafe.Add(a, _consts[33]))
	if b0 == 0 {
		goto X
	}
	goto T
V:
	b6 = *(*int32)(unsafe.Add(a, uint32(aO+48)))
	W = b6
	goto W
o:
	m.StepsLeft = b - 1
	b8 = Fn2944(m, 24600)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		y = g
		z = r
		A = X
		B = n
		C = I
		D = J
		E = k
		F = o
		G = 0
		goto a
	}
	j = b8
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90]))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	goto r
s:
	cc = m.G1
	if cc == 2 {
		goto Y
	}
	c = j
	aT = 0
Z:
	cj = m.G0
	ck = m.G1
	if ck != 0 {
		goto aa
	}
	Y = cj
ab:
	cl = m.G1
	cm = m.G1
	if cm == 2 {
		goto ac
	}
	aU = 0
ad:
	if base.B2i32(cl == 0)|base.B2i32(aU == 0) != 0 {
		goto ae
	}
	aW = c
af:
	cw = m.G1
	if cw == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aZ = 1
	cG = m.G1
	if cG == aZ {
		y = g
		z = r
		A = j
		B = n
		C = I
		D = J
		E = k
		F = o
		G = aZ
		goto a
	}
	p = aY
	goto t
ah:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = c
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = Y
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 8
	aY = 0
	goto f
Y:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 8
	cg = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(aS)))
	ci = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	c = ch
	aT = ci
	goto Z
aa:
	Y = aT
	goto ab
ac:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aU = cs
	goto ad
ae:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	switch ct {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	case 3:
		goto ak
	}
	m.StepsLeft = b - 1
	Fn8100(m, 16946646, 16886370, 108, 16837513)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cv = m.G1
	if cv == 1 {
		goto ah
	}
	aW = Z
	goto af
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = c
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 24584
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[94])) = c
	m.StepsLeft = b - 1
	Fn8223(m, c)
	a = m.M
	b = m.StepsLeft
	Z = -1
	goto c
ak:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))) = 2
	*(*int32)(unsafe.Add(a, _consts[92])) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	Z = cu
	goto c
aj:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))) = 2
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = aV
	Z = aV
	goto c
ag:
	m.G0 = Y
	aY = aW
	goto f
u:
	u = J
	goto v
w:
	if u != 0 {
		O = r
		ag = n
		goto B
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	v = cJ
	goto x
y:
	w = 0
	cL = m.G1
	if cL == 2 {
		goto al
	}
	L = v
	a0 = w
	a1 = w
	a2 = w
am:
	cU = m.G1
	if cU == 2 {
		goto an
	}
	a3 = w
ao:
	c1 = m.G1
	c2 = m.G1
	if c2 != 0 {
		goto ap
	}
	a4 = 12
	a5 = *(*int32)(unsafe.Add(a, uint32(L+a4)))
	a6 = 16
	a7 = a5 + a6
	c3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(L+28)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+a6)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ba+44)))
	c5 = *(*int32)(unsafe.Add(a, uint32(a9+a4)))
	if c4 == c5 {
		goto aq
	}
	aa = a8
ar:
	bb = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	ab = c3
	ac = bb
	ad = aa
	bc = base.B2i32(aa == bb)
as:
	if bc != 0 {
		goto at
	}
	bd = 1
au:
	ae = 0
	c7 = m.G1
	if base.B2i32(c7 == ae)|base.B2i32(a3 == ae) != 0 {
		goto av
	}
	be = ae
aw:
	if be != 0 {
		goto ax
	}
ay:
	c9 = m.G1
	if c9 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dj = m.G1
	if dj == 1 {
		y = g
		z = v
		A = j
		B = n
		C = p
		D = u
		E = k
		F = o
		G = 2
		goto a
	}
	af = bf
	goto z
al:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(K)))
	cR = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = cQ
	a0 = cT
	a1 = cR
	a2 = cS
	goto am
aA:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ab
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 16
	bf = 0
	goto g
an:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a3 = c0
	goto ao
ap:
	ab = a0
	ac = a1
	ad = a2
	bc = w
	goto as
aq:
	c6 = *(*int32)(unsafe.Add(a, uint32(ba+48)))
	aa = c6
	goto ar
at:
	bd = c1
	goto au
av:
	be = bd
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn7443(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aA
	}
	goto ay
az:
	bf = ab
	goto g
C:
	bg = i + 4
	*(*int32)(unsafe.Add(a, uint32(t+12))) = bg
	dm = *(*int32)(unsafe.Add(a, _consts[99]))
	P = dm
	ah = bg
	goto D
E:
	m.StepsLeft = b - 1
	do = Fn5821(m, P, g, O)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		y = g
		z = O
		A = P
		B = ag
		C = p
		D = u
		E = k
		F = ah
		G = 3
		goto a
	}
	bh = do
	goto F
G:
	dr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bi = t
	bj = dr
	bk = ds
	goto H
I:
	bm = k & -3
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = ak
	du = m.G0
	al = du - 16
	m.G0 = al
	if q == 0 {
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, _consts[62]))
	if dv != 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn8210(m, q)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = al + 16
	dA = *(*int32)(unsafe.Add(a, _consts[32]))
	if dA != 0 {
	}
	if bm == 0 {
		goto aC
	}
aD:
	as = base.B2i32(p == 0)
	bu = bm
	goto J
aB:
	bn = *(*int32)(unsafe.Add(a, _consts[32]))
	if bn == 0 {
		goto aE
	}
	x = bn
aF:
	if x == 0 {
		Q = x
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, _consts[33]))
	if dx != 0 {
		Q = x
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(x+328)))
	m.StepsLeft = b - 1
	Fn2890(m, dy, q)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	dz = Fn2800(m, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, dz, q)
	a = m.M
	b = m.StepsLeft
	goto d
aE:
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	an = 0
	if am == an {
		Q = an
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if bo == 0 {
		Q = an
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	x = dw
	goto aF
aC:
	ao = 0
	dB = m.G0
	ap = dB - 16
	m.G0 = ap
	bp = *(*int32)(unsafe.Add(a, _consts[32]))
	if bp == ao {
		goto aG
	}
	R = bp
aH:
	if R != 0 {
		goto aI
	}
aJ:
	ar = R
h:
	m.StepsLeft = b - 1
	dE = Fn2800(m, ar)
	a = m.M
	b = m.StepsLeft
	br = dE
aK:
	bs = 16
	bt = br + bs
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	dH = dG & 65527
	*(*uint16)(unsafe.Add(a, uint32(bt))) = uint16(dH)
	m.G0 = ap + bs
	goto aD
aL:
	dF = *(*int32)(unsafe.Add(a, uint32(R+328)))
	br = dF
	goto aK
aG:
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aq
	if aq == 0 {
		ar = ao
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aq+28)))
	if bq == 0 {
		ar = ao
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	R = dC
	goto aH
aI:
	dD = *(*int32)(unsafe.Add(a, _consts[33]))
	if dD == 0 {
		goto aL
	}
	goto aJ
K:
	bv = dI
	goto L
M:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(l == 4) != 0 {
		goto aM
	}
aN:
	ee = m.G1
	if ee == 0 {
		goto aO
	}
	goto N
aM:
	dK = m.G1
	if dK == 2 {
		goto aP
	}
	at = t
aQ:
	dR = m.G1
	if dR == 2 {
		goto aR
	}
	bw = 0
aS:
	dY = m.G1
	if dY == 0 {
		goto aT
	}
	au = at
aU:
	d0 = m.G1
	by = 0
	if base.B2i32(d0 == by)|base.B2i32(bw == by) != 0 {
		goto aV
	}
aW:
	d2 = m.G1
	if d2 == 0 {
		goto aX
	}
aY:
	ed = m.G1
	if ed == 1 {
		y = as
		z = ai
		A = q
		B = aj
		C = p
		D = u
		E = bu
		F = ak
		G = 4
		goto a
	}
	goto aN
aP:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	at = dQ
	goto aQ
aZ:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bz = 4
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + bz
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = au
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + bz
	goto aY
aR:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bw = dX
	goto aS
aT:
	bx = *(*int32)(unsafe.Add(a, uint32(at+12)))
	*(*int32)(unsafe.Add(a, uint32(bx+16))) = aj
	dZ = *(*int32)(unsafe.Add(a, uint32(bx+8)))
	au = dZ
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn8012(m, au)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto aZ
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.G0 = i + 32
	goto P
}
func Fn7056(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ah, ai, aj, ak, al, i, am, an, ao, ap, aq, o, p, D, E int32
	var F, ar, as, at, au, av, aw, ax, v, ay, az, G, H, g, aA, I int32
	var aB, J, aC, aD, w, j, h, aE, K, aF, L, aG, aH, x, q, f int32
	var d, e, y, k, aI, aJ, N, O, aK, r, aL, P, aM, aN, Q, aO int32
	var aP, R, aQ, aR, S, aS, aT, s, t, aU, T, aV, aW, z, aX, U int32
	var A, aY, V, aZ, a0, W, u, a1, X, a2, a3, Y, a4, a5, B, C int32
	var a6, a7, Z, a8, a9, aa, ab, ba, ac, bb, bc, ad, c, bd, ae, af int32
	var ag, be, bf, bg, bh, bi, bj, l, bk, bl, bm int32
	n = 0
	ah = m.G1
	if ah == 2 {
		goto g
	}
	o = l0
	p = l1
	D = n
	E = n
	F = n
h:
	ar = m.G1
	if ar == 2 {
		goto i
	}
	v = n
j:
	ay = m.G1
	if ay == 0 {
		goto k
	}
	f = o
	d = p
	e = D
	y = E
	k = F
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
	r = y
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
	s = f
	t = d
p:
	aU = m.G1
	T = 0
	if base.B2i32(aU == T)|base.B2i32(v == T) != 0 {
		goto q
	}
	z = s
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	U = z
	A = t
t:
	aY = m.G1
	if aY == 0 {
		goto u
	}
	W = U
	u = A
v:
	a1 = m.G1
	if a1 == 0 {
		goto w
	}
	B = W
	C = u
x:
	a6 = m.G1
	if a6 == 0 {
		goto y
	}
z:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(v == 1) != 0 {
		goto A
	}
B:
	a9 = m.G1
	if a9 == 0 {
		goto C
	}
	aa = B
	ab = C
D:
	ba = m.G1
	if ba == 0 {
		goto E
	}
	ad = aa
F:
	c = ad
a:
	bd = m.G1
	if bd == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 20
	al = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = am
	p = aq
	D = an
	E = ao
	F = ap
	goto h
c:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ag
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = k
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	m.StepsLeft = b
	return 0
i:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	v = ax
	goto j
k:
	az = m.G0
	G = az - 16
	m.G0 = G
	H = 0
	if o == H {
		j = H
		goto b
	}
	g = o
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch aA&15 - 6 {
	case 0:
		goto I
	default:
		j = g
	case 5:
		goto J
	}
b:
	if p != 0 {
		goto K
	}
L:
	q = 0
d:
	f = 1
	d = q
	e = j
	y = base.B2i32(q == j)
	k = G
	goto l
M:
	j = 0
	goto b
e:
	if w != 0 {
		g = w
		goto H
	}
	goto M
I:
	J = 8
	aC = *(*int32)(unsafe.Add(a, uint32(g+J)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+J)))
	w = aD
	goto e
J:
	I = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if I == 0 {
		j = g
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(I+8)))
	w = aB
	goto e
K:
	h = p
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch aE&15 - 6 {
	case 0:
		goto O
	default:
		q = h
		goto d
	case 5:
		goto P
	}
Q:
	goto L
f:
	if x != 0 {
		h = x
		goto N
	}
	goto Q
O:
	L = 8
	aG = *(*int32)(unsafe.Add(a, uint32(h+L)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+L)))
	x = aH
	goto f
P:
	K = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if K == 0 {
		q = h
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(K+8)))
	x = aF
	goto f
m:
	if y != 0 {
		c = f
		goto a
	}
	if e == 0 {
		goto R
	}
	if d == 0 {
		goto S
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	N = 15
	O = aJ & N
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if O != aK&N {
		goto T
	}
	r = O
	goto n
R:
	c = 0
	goto a
S:
	c = 0
	goto a
T:
	c = 0
	goto a
o:
	switch r {
	case 0:
		aa = f
		ab = d
		goto D
	case 1:
		goto U
	case 2, 3:
		goto V
	case 4:
	case 5, 7, 8:
		c = f
		goto a
	default:
		B = f
		C = d
		goto x
	case 9:
		W = f
		u = d
		goto v
	case 10:
		U = f
		A = d
		goto t
	}
	S = 8
	aS = *(*int32)(unsafe.Add(a, uint32(d+S)))
	aT = *(*int32)(unsafe.Add(a, uint32(e+S)))
	s = aT
	t = aS
	goto p
V:
	R = 8
	aQ = *(*int32)(unsafe.Add(a, uint32(e+R)))
	aR = *(*int32)(unsafe.Add(a, uint32(d+R)))
	c = base.B2i32(aQ == aR)
	goto a
U:
	P = 8
	aM = *(*int32)(unsafe.Add(a, uint32(e+P)))
	aN = *(*int32)(unsafe.Add(a, uint32(d+P)))
	if aM != aN {
		c = 0
		goto a
	}
	Q = 16
	aO = *(*int32)(unsafe.Add(a, uint32(e+Q)))
	aP = *(*int32)(unsafe.Add(a, uint32(d+Q)))
	c = base.B2i32(aO == aP)
	goto a
q:
	m.StepsLeft = b - 1
	aV = Fn4785(m, s, t)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		ae = s
		af = t
		ag = 0
		goto c
	}
	z = aV
	goto r
s:
	c = base.B2i32(z&-3 != 0)
	goto a
u:
	V = 32
	aZ = *(*int32)(unsafe.Add(a, uint32(e+V)))
	a0 = *(*int32)(unsafe.Add(a, uint32(A+V)))
	c = base.B2i32(aZ == a0)
	goto a
w:
	X = 8
	a2 = *(*int32)(unsafe.Add(a, uint32(e+X)))
	a3 = *(*int32)(unsafe.Add(a, uint32(u+X)))
	if a2 != a3 {
		c = 0
		goto a
	}
	Y = 12
	a4 = *(*int32)(unsafe.Add(a, uint32(e+Y)))
	a5 = *(*int32)(unsafe.Add(a, uint32(u+Y)))
	c = base.B2i32(a4 == a5)
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	goto z
A:
	m.StepsLeft = b - 1
	Fn2365(m, 16884590, k)
	a = m.M
	b = m.StepsLeft
	Z = 1
	a8 = m.G1
	if a8 == Z {
		ae = B
		af = C
		ag = Z
		goto c
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ac = 8
	bb = *(*int32)(unsafe.Add(a, uint32(e+ac)))
	bc = *(*int32)(unsafe.Add(a, uint32(ab+ac)))
	ad = base.B2i32(bb == bc)
	goto F
G:
	m.G0 = k + 16
	m.StepsLeft = b
	return c
}
func Fn7746(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, E, F, G, H, I, f, J, K, L, N, O, g, c, d, s int32
	var t, P, Q, R, S, T, U, V, u, W, X, e, Y, v, j, h int32
	var w, n, x, Z, y, z, o, A, p, q, k, r, aa, B, ab, ac int32
	var ad, ae, af, ag, ah, ai, i, aj, ak, al int32
	var am, C, D, an int64
	l = 0
	E = m.G1
	if E == 2 {
		goto a
	}
	g = l0
	c = l1
	d = l2
	s = l
	t = l
b:
	P = m.G1
	if P == 2 {
		goto c
	}
	u = l
d:
	W = m.G1
	if W == 0 {
		goto e
	}
	p = g
	q = c
	k = s
	r = t
f:
	aa = m.G1
	B = 0
	if base.B2i32(aa == B)|base.B2i32(u == B) != 0 {
		goto g
	}
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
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
	c = O
	d = K
	s = L
	t = N
	goto b
k:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 20
	m.StepsLeft = b
	return
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	u = V
	goto d
e:
	X = m.G0
	e = X - 16
	m.G0 = e
	Y = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if d != 0 {
		goto l
	}
	o = 0
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	if o != 0 {
		goto n
	}
	A = d
o:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	an = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = an
	p = g + 276
	q = g + 4
	k = e
	r = c - Y
	goto f
l:
	v = 0
	j = c
	h = d
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) < 8 {
		goto q
	}
	w = 8
	am = *(*int64)(unsafe.Add(a, uint32(j)))
	C = am ^ base.I64_extend_i32_u(v)*72340172838076673
	D = -9187201950435737472
	if (72340172838076672-C|C)&D == D {
		j = j + w
		h = h - w
		goto p
	}
r:
	n = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = n + j
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if Z == v {
		z = x
		goto t
	}
	y = n + 1
	if h != y {
		n = y
		goto s
	}
u:
	z = 0
t:
	o = z
	goto m
q:
	if h == 0 {
		goto u
	}
	goto r
n:
	A = o - c
	goto o
g:
	m.StepsLeft = b - 1
	Fn7582(m, q, p, r, d, 137, k)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto k
	}
	goto h
i:
	m.G0 = k + 16
	goto j
}
func Fn7885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var d, U, V, W, X, Y, i, Z, aa, ab, ac, ad, j, n, k, C int32
	var D, ae, af, ag, ah, ai, aj, ak, E, al, am, b, F, an, G, s int32
	var ao, H, ap, t, aq, ar, as, o, u, p, v, at, I, au, av, aw int32
	var ax, ay, e, az, aA, aB, aC, aD, aE, aF, q, J, w, x, y, z int32
	var A, aG, aH, aI, aJ, aK, aL, aM, K, aN, L, f, N, aO, aP, B int32
	var O, P, r, aQ, Q, aR, aS, R, c, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, g, a1, a2, a3, S, a4, T, a5, a6, a7, a8, a9, ba, bb, l int32
	var bc, bd, be int32
	var bf, bg, bh, bi int64
	d = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	j = l0
	n = l1
	k = l2
	C = d
	D = d
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	E = d
f:
	al = m.G1
	if al == 0 {
		goto g
	}
	o = j
	u = n
	p = C
	v = D
h:
	at = m.G1
	I = 0
	if base.B2i32(at == I)|base.B2i32(E == I) != 0 {
		goto i
	}
	T = o
j:
	a5 = m.G1
	if a5 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = Z
	n = ad
	k = aa
	C = ab
	D = ac
	goto d
l:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = v
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 20
	m.StepsLeft = h
	return 0
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	E = ak
	goto f
g:
	am = m.G0
	b = am - 32
	m.G0 = b
	F = j + 28
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	G = an + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	s = 8
	ao = *(*int32)(unsafe.Add(a, uint32(n+s)))
	H = *(*int32)(unsafe.Add(a, uint32(n+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao - H
	ap = *(*int32)(unsafe.Add(a, uint32(j+172)))
	t = H - ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	aq = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ar = *(*int32)(unsafe.Add(a, uint32(k+s)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq + ar - t
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	o = as
	u = b + s
	p = b
	v = G
	goto h
i:
	au = m.G1
	if au == 2 {
		goto m
	}
	q = o
	J = d
	w = v
	x = u
	y = k
	z = p
	A = d
n:
	aG = m.G1
	if aG == 2 {
		goto o
	}
	K = d
p:
	aN = m.G1
	if aN == 0 {
		goto q
	}
	f = J
	N = d
r:
	aO = m.G1
	if aO == 0 {
		goto s
	}
t:
	aQ = m.G1
	Q = 0
	if base.B2i32(aQ == Q)|base.B2i32(K == Q) != 0 {
		goto u
	}
	R = f
v:
	c = R
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a4 = m.G1
	if a4 == 1 {
		goto l
	}
	T = S
	goto j
m:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 28
	ay = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = az
	J = aE
	w = aF
	x = aB
	y = aC
	z = aD
	A = aA
	goto n
y:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = f
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 28
	S = 0
	goto a
o:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	K = aM
	goto p
q:
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	f = L
	N = base.B2i32(L == 0)
	goto r
s:
	if N != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	B = *(*int32)(unsafe.Add(a, uint32(f+8)))
	O = aP - B
	P = f + B
	r = (-12 - P) & 3
	if uint32(O) < uint32(r) {
		goto b
	}
	if !(uint32(O-r) < 28) {
		*(*int32)(unsafe.Add(a, uint32(f+8))) = r + B + 28
		c = r + (P + 12)
		goto w
	}
b:
	goto t
u:
	m.StepsLeft = h - 1
	aR = Fn7533(m, q, 28, 4)
	a = m.M
	h = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto y
	}
	R = aR
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(A)
	aU = 119
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aU)
	bh = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bi
	S = c
	goto a
k:
	m.G0 = p + 32
	m.StepsLeft = h
	return T
}
