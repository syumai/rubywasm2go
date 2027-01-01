package p119

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p109"
	"math"
	"unsafe"
)

func Fn109(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aE, aF, aG, aH, aI, u, aJ, aK, aL, aM, aN, aO, d, c, ap int32
	var L, g, h, aP, aQ, aR, aS, aT, aU, aV, f, aW, x, aX, aa, ab int32
	var N, y, aY, aq, ac, aZ, ar, a0, a1, z, a2, a3, as, at, ad, r int32
	var s, a4, A, au, ae, af, ag, a5, av, a6, a7, aw, B, a8, ax, a9 int32
	var C, ba, ay, az, e, ah, i, j, bb, O, ai, aj, bc, bd, be, aA int32
	var bf, aB, bg, P, aC, D, t, bh, bi, bj, bk, E, Q, bl, bm, R int32
	var S, T, U, V, bn, F, G, H, I, J, bo, bp, bq, ak, al, am int32
	var an, ao, br, bs, bt, K, W, X, Y, Z, bu, bv, bw, k, l, n int32
	var o, p, q, bx, by, bz, bA, bB, bC, v, bD, bE, bF int32
	var bG, bH, aD int64
	w = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	d = l0
	c = l1
	ap = w
	L = w
	g = w
	h = w
g:
	aP = m.G1
	if aP == 2 {
		goto h
	}
	f = w
i:
	aW = m.G1
	if aW != 0 {
		goto j
	}
	x = base.B2i32(d == 0)
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	N = x
	y = L
m:
	aY = m.G1
	if N != 0 {
		goto n
	}
	aq = 1
o:
	ac = 0
	aZ = m.G1
	if base.B2i32(aZ == ac)|base.B2i32(f == ac) != 0 {
		goto p
	}
	ar = ac
q:
	if ar != 0 {
		goto r
	}
s:
	a1 = m.G1
	if a1 != 0 {
		goto t
	}
	z = base.B2i32(d == c)
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	ad = z
	r = y
	s = h
w:
	a4 = m.G1
	if a4 == 0 {
		goto x
	}
	af = ad
	ag = g
y:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
A:
	a7 = m.G1
	if a7 == 0 {
		goto B
	}
	aw = af
	B = ag
C:
	a8 = m.G1
	if a8 == 0 {
		goto D
	}
	e = aw
	ah = r
	i = B
	j = s
E:
	bb = m.G1
	if bb == 0 {
		goto F
	}
	aj = ah
G:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
I:
	be = m.G1
	if be == 0 {
		goto J
	}
	aA = aj
K:
	bf = m.G1
	if bf == 0 {
		goto L
	}
	D = c
	t = aA
M:
	bh = m.G1
	if bh == 0 {
		goto N
	}
O:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
b:
	bk = m.G1
	if bk == 0 {
		goto Q
	}
	Q = D
R:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
T:
	R = Q
	S = e
	T = t
	U = i
	V = j
c:
	bn = m.G1
	if bn == 0 {
		goto U
	}
	F = R
	G = S
	H = T
	I = U
	J = V
d:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
W:
	bq = m.G1
	if bq == 0 {
		goto X
	}
	ak = F
	al = G
	am = H
	an = I
	ao = J
Y:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
aa:
	bt = m.G1
	if bt == 0 {
		goto ab
	}
	K = ak
	W = al
	X = am
	Y = an
	Z = ao
e:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 7) != 0 {
		goto ac
	}
ad:
	bw = m.G1
	if bw == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	aK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(u)+20))
	d = aJ
	c = aK
	ap = aL
	L = aM
	g = aO
	h = aN
	goto g
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = q
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 24
	m.StepsLeft = b
	return 0
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	f = aV
	goto i
j:
	x = ap
	goto k
l:
	if x != 0 {
		F = c
		G = x
		H = L
		I = g
		J = h
		goto d
	}
	if d&3 != 0 {
		F = c
		G = x
		H = L
		I = g
		J = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = aa & 2048
	if ab != 0 {
		F = c
		G = aa
		H = ab
		I = g
		J = h
		goto d
	}
	N = base.B2i32(aa&16415 != 16389)
	y = ab
	goto m
n:
	aq = aY
	goto o
p:
	ar = aq
	goto q
r:
	m.StepsLeft = b - 1
	Fn9598(m, d)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		k = c
		l = N
		n = y
		o = g
		p = h
		q = 0
		goto a
	}
	goto s
t:
	z = N
	goto u
v:
	if z != 0 {
		R = c
		S = z
		T = y
		U = g
		V = h
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a3&31 != 12 {
		ak = c
		al = z
		am = y
		an = g
		ao = h
		goto Y
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = as & -2
	ad = at
	r = as
	s = at
	goto w
x:
	A = ad
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = base.B2i32(A == 25578460)
	if A == 25578460 {
		aw = A
		B = au
		goto C
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if ae != 0 {
		A = ae
		goto af
	}
	af = ae
	ag = au
	goto y
z:
	m.StepsLeft = b - 1
	Fn5139(m, s, 25578460)
	a = m.M
	b = m.StepsLeft
	av = 1
	a6 = m.G1
	if a6 == av {
		k = c
		l = af
		n = r
		o = ag
		p = s
		q = av
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ax = d + 20
	if r&1 == 0 {
		goto ag
	}
	C = ax
ah:
	if c == 0 {
		K = c
		W = C
		X = r
		Y = B
		Z = s
		goto e
	}
	if c&3 != 0 {
		K = c
		W = C
		X = r
		Y = B
		Z = s
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba&31 != 12 {
		K = c
		W = C
		X = r
		Y = B
		Z = s
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = ay & -2
	e = C
	ah = az
	i = az
	j = ay
	goto E
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	C = a9
	goto ah
F:
	O = ah
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 25578460 {
		aA = O
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(O)+52))
	if ai != 0 {
		O = ai
		goto ai
	}
	aj = ai
	goto G
H:
	m.StepsLeft = b - 1
	Fn5139(m, i, 25578460)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		k = c
		l = e
		n = aj
		o = i
		p = j
		q = 2
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aB = c + 20
	if j&1 == 0 {
		goto aj
	}
	P = aB
ak:
	bG = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bH
	aD = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aD
	aC = base.I32_wrap_i64(aD)
	D = aC
	t = base.B2i32(aC == 0)
	goto M
aj:
	bg = *(*int32)(unsafe.Add(a, uint32(aB)))
	P = bg
	goto ak
N:
	if t != 0 {
		goto b
	}
	if D&3 != 0 {
		goto b
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn5669(m, d, D)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		k = D
		l = e
		n = t
		o = i
		p = j
		q = 3
		goto a
	}
	goto b
Q:
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E == 0 {
		R = E
		S = e
		T = t
		U = i
		V = j
		goto c
	}
	if E&3 != 0 {
		R = E
		S = e
		T = t
		U = i
		V = j
		goto c
	}
	Q = E
	goto R
S:
	m.StepsLeft = b - 1
	Fn5669(m, d, Q)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		k = Q
		l = e
		n = t
		o = i
		p = j
		q = 4
		goto a
	}
	goto T
U:
	m.StepsLeft = b
	return d
V:
	m.StepsLeft = b - 1
	Fn5243(m, d)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		k = F
		l = G
		n = H
		o = I
		p = J
		q = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	Fn5140(m, d, 25252740)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		k = ak
		l = al
		n = am
		o = an
		p = ao
		q = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn5140(m, K, 25252740)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		k = K
		l = W
		n = X
		o = Y
		p = Z
		q = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn191(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aI, aJ, aK, aL, aM, x, aN, aO, aP, aQ, aR, c, d, am, D int32
	var p, aS, aT, aU, aV, aW, aX, aY, e, aZ, r, a0, E, y, F, a1 int32
	var an, a2, ao, a3, a4, a5, ap, G, a6, aq, ar, H, R, z, a7, I int32
	var S, T, a8, as, a9, ba, at, bb, au, bc, av, bd, be, U, aw, ax int32
	var q, f, bf, bg, A, bh, ay, bi, bj, bk, V, bl, s, bm, W, bn int32
	var bo, bp, bq, br, J, bs, bt, bu, bv, K, X, Y, Z, bw, bx, by int32
	var bz, bA, bB, bC, bD, az, aA, bE, bF, aB, bG, bH, bI, bJ, bK, bL int32
	var bM, L, bN, bO, bP, aC, bQ, g, bR, bS, bT, aa, aD, ab, aE, aF int32
	var h, ac, aG, bU, N, O, P, bV, aH, bW, bX, bY, Q, bZ, b0, b1 int32
	var b2, t, u, v, w, b3, b4, b5, ad, ae, af, ag, b6, b7, b8, ah int32
	var ai, aj, ak, b9, ca, al, cb, cc, cd, i, j, k, l, n, o, ce int32
	var cf, cg, ch, ci, cj, B, ck, cl, cm int32
	C = 0
	aI = m.G1
	if aI == 2 {
		goto h
	}
	c = l0
	d = l1
	am = C
	D = C
	p = C
i:
	aS = m.G1
	if aS == 2 {
		goto j
	}
	e = C
k:
	aZ = m.G1
	if aZ != 0 {
		goto l
	}
	r = base.B2i32(c == 0)
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	y = r
	F = D
o:
	a1 = m.G1
	if y != 0 {
		goto p
	}
	an = 1
q:
	if an != 0 {
		goto r
	}
	G = F
s:
	a6 = m.G1
	if a6 == 0 {
		goto t
	}
	H = y
	R = G
	z = p
u:
	a7 = m.G1
	if a7 == 0 {
		goto v
	}
	T = R
w:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	ba = m.G1
	if ba == 0 {
		goto z
	}
	at = T
A:
	bb = m.G1
	if bb == 0 {
		goto B
	}
	q = H
	f = at
C:
	bf = m.G1
	if bf == 0 {
		goto D
	}
	A = z
E:
	bh = m.G1
	if A != 0 {
		goto F
	}
	ay = 1
G:
	if ay != 0 {
		goto H
	}
	s = A
I:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	g = d
K:
	bR = m.G1
	if bR == 0 {
		goto L
	}
	aF = q
M:
	h = g
	ac = aF
	aG = s
N:
	bU = m.G1
	if bU == 0 {
		goto O
	}
	O = ac
	P = aG
P:
	bV = m.G1
	if O != 0 {
		goto Q
	}
	aH = 1
R:
	if aH != 0 {
		goto S
	}
T:
	bY = m.G1
	if bY == 0 {
		goto U
	}
	Q = O
V:
	bZ = m.G1
	if bZ == 0 {
		goto W
	}
X:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
c:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
	t = h
	u = Q
	v = f
	w = P
b:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	ad = t
	ae = u
	af = v
	ag = w
ad:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
af:
	b8 = m.G1
	if b8 == 0 {
		goto ag
	}
	ah = ad
	ai = ae
	aj = af
	ak = ag
f:
	b9 = m.G1
	if b9 == 0 {
		goto ah
	}
	al = c
ai:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(e == 8) != 0 {
		goto aj
	}
ak:
	cd = m.G1
	if cd == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	aO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = aN
	d = aR
	am = aO
	D = aP
	p = aQ
	goto i
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = o
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
	m.StepsLeft = b
	return 0
j:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	e = aY
	goto k
l:
	r = am
	goto m
n:
	if r != 0 {
		t = d
		u = r
		v = D
		w = p
		goto b
	}
	if c&3 != 0 {
		t = d
		u = r
		v = D
		w = p
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E&2048 != 0 {
		t = d
		u = r
		v = E
		w = p
		goto b
	}
	y = base.B2i32(E&16415 != 16389)
	F = E
	goto o
p:
	an = a1
	goto q
r:
	a2 = m.G1
	ao = 0
	if base.B2i32(a2 == ao)|base.B2i32(e == ao) != 0 {
		goto am
	}
an:
	a4 = m.G1
	if a4 != 0 {
		goto ao
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = a5
ap:
	G = ap
	goto s
am:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		i = c
		j = d
		k = y
		l = F
		n = p
		o = 0
		goto a
	}
	goto an
ao:
	ap = F
	goto ap
t:
	if G&31 != 12 {
		ad = d
		ae = y
		af = G
		ag = p
		goto ad
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = aq & -2
	H = ar
	R = ar
	z = aq
	goto u
v:
	I = R
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 25589648 {
		at = I
		goto A
	}
	S = *(*int32)(unsafe.Add(a, uint32(I)+52))
	if S != 0 {
		I = S
		goto aq
	}
	T = S
	goto w
x:
	m.StepsLeft = b - 1
	Fn5139(m, H, 25589648)
	a = m.M
	b = m.StepsLeft
	as = 1
	a9 = m.G1
	if a9 == as {
		i = c
		j = d
		k = H
		l = T
		n = z
		o = as
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	au = c + 20
	if z&1 == 0 {
		goto ar
	}
	av = au
as:
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd&31 != 12 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(d+16)))
	U = be & -2
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 27867536 {
		ax = 6
		goto au
	}
	aw = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if aw != 0 {
		U = aw
		goto at
	}
d:
	ax = 0
au:
	q = ax
	f = av
	goto C
ar:
	bc = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bc
	goto as
D:
	if q != 0 {
		h = d
		ac = q
		aG = z
		goto N
	}
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	A = bg
	goto E
F:
	ay = bh
	goto G
H:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 2) != 0 {
		goto av
	}
	V = A
aw:
	bl = m.G1
	if bl == 0 {
		goto ax
	}
ay:
	s = V
	goto I
av:
	m.StepsLeft = b - 1
	bj = Fn10027(m, 25297940, 7)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		i = c
		j = d
		k = q
		l = f
		n = A
		o = 2
		goto a
	}
	V = bj
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	goto ay
J:
	W = 0
	bn = m.G1
	if bn == 2 {
		goto az
	}
	K = d
	X = s
	Y = W
	Z = W
aA:
	bw = m.G1
	bx = m.G1
	if bx == 2 {
		goto aB
	}
	az = W
aC:
	if base.B2i32(bw == 0)|base.B2i32(az == 0) != 0 {
		goto aD
	}
	aB = K
aE:
	bG = m.G1
	if bG == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bQ = m.G1
	if bQ == 1 {
		i = c
		j = d
		k = q
		l = f
		n = s
		o = 3
		goto a
	}
	g = aC
	goto K
az:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 16
	br = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	bt = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = bs
	X = bt
	Y = bu
	Z = bv
	goto aA
aG:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = aA
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = Z
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 16
	aC = 0
	goto g
aB:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	az = bD
	goto aC
aD:
	aA = 0
	m.StepsLeft = b - 1
	bE = Fn10930(m, K, X, Y, Z, 10, aA)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto aG
	}
	aB = bE
	goto aE
aF:
	aC = aB
	goto g
L:
	if g == 10 {
		ah = g
		ai = q
		aj = f
		ak = s
		goto f
	}
	if g == 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if bS&31 != 12 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aa = bT & -2
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 27867536 {
		ab = 6
		goto aI
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if aD != 0 {
		aa = aD
		goto aH
	}
e:
	ab = 0
aI:
	aE = base.B2i32(ab == 0)
	if ab == 0 {
		ah = g
		ai = aE
		aj = f
		ak = s
		goto f
	}
	aF = aE
	goto M
O:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N&2048 != 0 {
		t = h
		u = ac
		v = f
		w = N
		goto b
	}
	O = base.B2i32(N&16415 != 16389)
	P = N
	goto P
Q:
	aH = bV
	goto R
S:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 4) != 0 {
		goto aJ
	}
aK:
	goto T
aJ:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		i = c
		j = h
		k = O
		l = f
		n = P
		o = 4
		goto a
	}
	goto aK
U:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	Q = base.B2i32(h == 0)
	goto V
W:
	if Q != 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5669(m, c, h)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		i = c
		j = h
		k = Q
		l = f
		n = P
		o = 5
		goto a
	}
	goto c
Z:
	m.StepsLeft = b
	return 2
aa:
	m.StepsLeft = b - 1
	Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		i = c
		j = t
		k = u
		l = v
		n = w
		o = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25259153)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		i = c
		j = ad
		k = ae
		l = af
		n = ag
		o = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	al = ca
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5099(m, al, 25298284, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		i = al
		j = ah
		k = ai
		l = aj
		n = ak
		o = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn458(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ba, bb, bc, bd, be, t, bf, bg, bh, bi, bj, bk, c, ax, A int32
	var B, ay, C, bl, bm, bn, bo, bp, bq, br, h, bs, bt, az, u, f int32
	var bu, bv, aA, aB, ah, v, P, bw, D, aC, ai, aj, ak, bx, aD, by int32
	var bz, aE, Q, bA, aF, bB, al, bC, g, R, bD, aG, bE, S, bF, bG int32
	var bH, bI, bJ, T, bK, bL, bM, d, aH, aI, bN, bO, bP, bQ, bR, bS int32
	var bT, aJ, bU, bV, aK, aL, U, aM, i, bW, bX, bY, am, aN, aO, E int32
	var aP, aQ, an, aR, aS, bZ, aT, aU, ao, b0, aV, b1, b2, aW, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, V, cf, cg, ch, aX, ci int32
	var cj, ck, F, cl, cm, cn, W, co, G, cp, cq, cr, cs, w, H, ct int32
	var cu, cv, I, cw, J, cx, j, cy, aY, aZ, K, L, X, ap, aq, cz int32
	var ar, cA, cB, cC, cD, cE, x, cF, cG, cH, cI, cJ, cK, r, Y, as int32
	var Z, a0, a1, cL, cM, cN, cO, cP, cQ, cR, a2, cS, cT, a3, aa, e int32
	var cU, a4, cV, a5, at, au, a6, cW, a7, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, y, c9, da, db, dc, dd, a8, ab, ac, N, de int32
	var df, dg, av, dh, O, ad, ae, af, ag, di, dj, dk, k, l, n, o int32
	var p, q, dl, dm, dn, do, dp, dq, z, dr, ds, dt int32
	var du, aw, dv, a9 float64
	_, _ = cy, cX
	s = 0
	ba = m.G1
	if ba == 2 {
		goto i
	}
	c = l0
	ax = s
	A = s
	B = s
	ay = s
	C = s
j:
	bl = m.G1
	if bl == 2 {
		goto k
	}
	h = s
l:
	bs = m.G1
	if bs == 0 {
		goto m
	}
	u = ax
	f = ay
n:
	bu = m.G1
	if bu == 0 {
		goto o
	}
	ah = u
	v = A
	P = B
p:
	bw = m.G1
	if bw == 0 {
		goto q
	}
	aj = ah
	ak = C
r:
	bx = m.G1
	aD = 0
	if base.B2i32(bx == aD)|base.B2i32(h == aD) != 0 {
		goto s
	}
t:
	bz = m.G1
	if bz == 0 {
		goto u
	}
	aE = aj
	Q = ak
v:
	bA = m.G1
	if bA == 0 {
		goto w
	}
	g = aE
	R = P
x:
	bD = m.G1
	if R != 0 {
		goto y
	}
	aG = 1
z:
	if aG != 0 {
		goto A
	}
B:
	cj = m.G1
	if cj == 0 {
		goto C
	}
	F = R
D:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	W = v
F:
	co = m.G1
	if co != 0 {
		goto G
	}
	G = f + 16
H:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
J:
	cr = m.G1
	if cr == 0 {
		goto K
	}
	w = W
	H = F
L:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	I = g
N:
	cw = m.G1
	if cw != 0 {
		goto O
	}
	J = base.B2i32(w&1 == 0)
P:
	cx = m.G1
	if cx == 0 {
		goto Q
	}
	X = I
	ap = w
	aq = H
R:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
T:
	dd = m.G1
	if dd != 0 {
		goto U
	}
	a8 = f + 16
V:
	ab = X
	ac = ap
	N = a8
e:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 6) != 0 {
		goto W
	}
	av = c
X:
	dh = m.G1
	if dh == 0 {
		goto Y
	}
	O = av
	ad = ab
	ae = ac
	af = N
	ag = J
b:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 7) != 0 {
		goto Z
	}
aa:
	dk = m.G1
	if dk == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 24
	be = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bf
	ax = bk
	A = bg
	B = bh
	ay = bi
	C = bj
	goto j
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = q
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = p
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 24
	m.StepsLeft = b
	return 0
k:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	h = br
	goto l
m:
	bt = m.G0
	az = bt - 48
	m.G0 = az
	u = base.B2i32(c == 0)
	f = az
	goto n
o:
	if u != 0 {
		O = c
		ad = u
		ae = A
		af = B
		ag = C
		goto b
	}
	if c&3 != 0 {
		O = c
		ad = u
		ae = A
		af = B
		ag = C
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv&31 != 12 {
		O = c
		ad = u
		ae = A
		af = B
		ag = C
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = aA & -2
	ah = aB
	v = aA
	P = aB
	goto p
q:
	D = ah
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = base.B2i32(D == 25603588)
	if D == 25603588 {
		aE = D
		Q = aC
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if ai != 0 {
		D = ai
		goto ac
	}
	aj = ai
	ak = aC
	goto r
s:
	m.StepsLeft = b - 1
	Fn5139(m, P, 25603588)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		k = c
		l = aj
		n = v
		o = P
		p = ak
		q = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aF = c + 20
	if v&1 == 0 {
		goto ad
	}
	al = aF
ae:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	g = al
	R = base.B2i32(bC&128 == 0)
	goto x
ad:
	bB = *(*int32)(unsafe.Add(a, uint32(aF)))
	al = bB
	goto ae
y:
	aG = bD
	goto z
A:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(h == 1) != 0 {
		goto af
	}
ag:
	goto B
af:
	S = 0
	bF = m.G1
	if bF == 2 {
		goto ah
	}
	d = g
	aH = S
	aI = S
	aw = float64(0)
ai:
	bN = m.G1
	if bN == 2 {
		goto aj
	}
	aJ = S
ak:
	bU = m.G1
	if bU == 0 {
		goto al
	}
	U = aH
	aM = S
	i = aI
am:
	bW = m.G1
	if bW == 0 {
		goto an
	}
	ao = U
ao:
	b0 = m.G1
	aV = 0
	if base.B2i32(b0 == aV)|base.B2i32(aJ == aV) != 0 {
		goto ap
	}
	a9 = aw
aq:
	b2 = m.G1
	if b2 == 0 {
		goto ar
	}
f:
	b8 = m.G1
	if b8 == 0 {
		goto as
	}
g:
	aX = 1
	ci = m.G1
	if ci == aX {
		k = c
		l = g
		n = v
		o = R
		p = Q
		q = aX
		goto a
	}
	goto ag
ah:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	bL = *(*int32)(unsafe.Add(a, uint32(T)+8))
	du = *(*float64)(unsafe.Add(a, uint32(T)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d = bK
	aH = bM
	aI = bL
	aw = du
	goto ai
at:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(V))) = d
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(V)+12)) = aw
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 20
	goto g
aj:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aJ = bT
	goto ak
al:
	bV = m.G0
	aK = bV - 16
	m.G0 = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aL
	aM = aL & 4
	i = aK
	goto am
an:
	if aM != 0 {
		goto f
	}
	if U&2 != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U | 2
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aN = 63
	aO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	E = am&aN - aO + int32(uint32(am)>>12)&31*3600 + int32(uint32(am)>>6)&aN*60
	aP = 86400
	if 86399 < uint32(E) {
		goto av
	}
	aQ = E
aw:
	if E < 0 {
		goto ax
	}
	an = aQ
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = an
	aR = an
	aS = aO
az:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = aR + aS
	if aT < 0 {
		goto aA
	}
	aU = base.B2i32(86399 < uint32(aT))
aB:
	ao = bZ + aU
	goto ao
au:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aR = bY
	aS = bX
	goto az
av:
	aQ = E - aP
	goto aw
ax:
	an = E + aP
	goto ay
aA:
	aU = -1
	goto aB
ap:
	m.StepsLeft = b - 1
	dv = Fn520(m, d)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto at
	}
	a9 = dv
	goto aq
ar:
	aW = 4
	m.StepsLeft = b - 1
	Fn518(m, ao, a9, i+12, i+8, i+aW)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 | aW
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b5&131071 | b6<<22 | b7<<17
	goto f
as:
	m.G0 = i + 16
	goto g
C:
	ck = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = ck
	goto D
E:
	m.StepsLeft = b - 1
	cm = Fn513(m, g)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		k = c
		l = g
		n = v
		o = F
		p = Q
		q = 2
		goto a
	}
	W = cm
	goto F
G:
	G = Q
	goto H
I:
	m.StepsLeft = b - 1
	Fn514(m, F, W, G)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		k = c
		l = g
		n = W
		o = F
		p = G
		q = 3
		goto a
	}
	goto J
K:
	cs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = cs
	H = 25295495
	goto L
M:
	m.StepsLeft = b - 1
	cu = Fn515(m, g)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		k = c
		l = g
		n = w
		o = H
		p = G
		q = 4
		goto a
	}
	I = cu
	goto N
O:
	J = G
	goto P
Q:
	if J != 0 {
		ab = I
		ac = w
		N = H
		goto e
	}
	j = w >> 1
	if j < 2405160 {
		ab = I
		ac = j
		N = H
		goto e
	}
	if uint32(j) < 2419614 {
		goto aC
	}
	if uint32(j) < 2424875 {
		goto aD
	}
	if uint32(j) < 2447535 {
		goto aE
	}
	cy = base.B2i32(uint32(j) < 2458605)
	if uint32(j) < 2458605 {
		goto aF
	}
	aY = 82
aG:
	if uint32(j) < 2458605 {
		goto aH
	}
	aZ = -2018
aI:
	K = aY
	L = aZ
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L + I>>1
	X = f + 16
	ap = K
	aq = L
	goto R
aC:
	K = 77
	L = -1867
	goto c
aD:
	K = 84
	L = -1911
	goto c
aE:
	K = 83
	L = -1925
	goto c
aF:
	aY = 72
	goto aG
aH:
	aZ = -1988
	goto aI
S:
	ar = 0
	cA = m.G1
	if cA == 2 {
		goto aJ
	}
	r = X
	Y = 18
	as = 25295509
	Z = f
	a0 = ar
	a1 = ar
aK:
	cL = m.G1
	if cL == 2 {
		goto aL
	}
	a2 = ar
aM:
	cS = m.G1
	if cS == 0 {
		goto aN
	}
	aa = a0
	e = a1
aO:
	cU = m.G1
	if cU == 0 {
		goto aP
	}
	au = Y
	a6 = aa
aQ:
	cW = m.G1
	a7 = 0
	if base.B2i32(cW == a7)|base.B2i32(a2 == a7) != 0 {
		goto aR
	}
aS:
	cZ = m.G1
	if cZ == 0 {
		goto aT
	}
d:
	c2 = m.G1
	if c2 == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dc = m.G1
	if dc == 1 {
		k = c
		l = X
		n = ap
		o = aq
		p = J
		q = 5
		goto a
	}
	goto T
aJ:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 24
	cE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(x)))
	cG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(x)+20))
	r = cF
	Y = cG
	as = cH
	Z = cI
	a0 = cK
	a1 = cJ
	goto aK
aV:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(y))) = r
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = a6
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 24
	goto h
aL:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	a2 = cR
	goto aM
aN:
	cT = m.G0
	a3 = cT - 32
	m.G0 = a3
	aa = base.B2i32(r == 0)
	e = a3
	goto aO
aP:
	if aa == 0 {
		goto aW
	}
	a4 = aa
aX:
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	cV = 520
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(cV)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 4479
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a5
	if r != 0 {
		goto aY
	}
	at = a5
aZ:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = at
	au = e + 4
	a6 = a4
	goto aQ
aW:
	if Y <= 0 {
		goto d
	}
	a4 = -1
	goto aX
aY:
	at = Y - 1
	goto aZ
aR:
	m.StepsLeft = b - 1
	cX = Fn9441(m, au, as, Z)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto aV
	}
	goto aS
aT:
	if r == 0 {
		goto d
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(c1)
	goto d
aU:
	m.G0 = e + 32
	goto h
U:
	a8 = aq
	goto V
W:
	m.StepsLeft = b - 1
	df = Fn530(m, N, c)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		k = c
		l = ab
		n = ac
		o = N
		p = J
		q = 6
		goto a
	}
	av = df
	goto X
Y:
	m.G0 = f + 48
	m.StepsLeft = b
	return av
Z:
	m.StepsLeft = b - 1
	Fn5140(m, O, 25261850)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		k = O
		l = ad
		n = ae
		o = af
		p = ag
		q = 7
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cd, ce, cf, cg, ch, q, ci, cj, ck, cl, cm, cn, co, e, f int32
	var Z, a3, u, G, aa, cp, cq, cr, cs, ct, cu, cv, g, cw, ab, cx int32
	var ac, cy, cz, a4, ad, a5, cA, cB, ae, a6, H, af, cC, a7, ag, cD int32
	var cE, cF, cG, cH, a8, cI, cJ, v, a9, cK, cL, cM, cN, cO, cP, cQ int32
	var ah, cR, ba, I, bb, cS, J, cT, bc, cU, cV, ai, cW, A, bd, cX int32
	var cY, aj, cZ, c0, be, c1, bf, c2, bg, bh, bi, c3, c4, c5, c6, c7 int32
	var c8, bj, c9, da, db, ak, dc, al, dd, bk, bl, bm, am, an, ao, bn int32
	var de, ap, aq, ar, df, dg, bo, bp, r, as, at, w, dh, di, au, av int32
	var dj, bq, br, K, aw, ax, ay, az, dk, bs, bt, dl, dm, dn, do, dp int32
	var aA, dq, dr, ds, L, aB, aC, dt, du, dv, dw, dx, dy, dz, aD, dA int32
	var bu, dB, dC, aE, dD, bv, dE, dF, bw, bx, dG, dH, dI, dJ, dK, dL int32
	var aF, dM, dN, dO, by, dP, dQ, aG, B, C, N, c, dR, O, dS, bz int32
	var dT, dU, dV, dW, dX, aH, dY, dZ, d0, P, aI, bA, d1, d2, d3, d4 int32
	var d5, d6, d7, bB, d8, d9, aJ, ea, bC, bD, eb, ec, bE, ed, ee, ef int32
	var eg, eh, ei, ej, aK, ek, el, em, bF, en, aL, eo, bG, bH, ep, bI int32
	var d, h, eq, er, bJ, aM, bK, es, et, Q, eu, ev, bL, R, s, ew int32
	var aN, ex, ey, ez, eA, eB, bM, eC, eD, x, bN, eE, eF, eG, eH, eI int32
	var eJ, eK, aO, eL, bO, S, bP, eM, T, eN, bQ, eO, eP, aP, eQ, D int32
	var bR, eR, eS, aQ, eT, eU, bS, eV, bT, eW, bU, bV, bW, eX, eY, eZ int32
	var e0, e1, e2, bX, e3, e4, e5, aR, e6, aS, e7, bY, bZ, aT, e8, U int32
	var b0, b1, b2, E, y, b3, e9, fa, b4, V, b5, b6, fb, fc, fd, b7 int32
	var F, fe, ff, fg, W, fh, fi, fj, aU, fk, X, aV, aW, fl, b8, fm int32
	var fn, fo, fp, fq, aX, fr, fs, ft, Y, aY, aZ, fu, fv, fw, fx, fy int32
	var fz, fA, a0, fB, b9, fC, fD, a1, fE, ca, fF, fG, cb, cc, fH, fI int32
	var fJ, fK, fL, fM, a2, fN, fO, fP, fQ, fR, i, j, k, l, n, o int32
	var p, fS, fT, fU, fV, fW, fX, t, fY, fZ, f0 int32
	z = 0
	cd = m.G1
	if cd == 2 {
		goto l
	}
	e = l0
	f = l1
	Z = l2
	a3 = z
	u = z
	G = z
	aa = z
m:
	cp = m.G1
	if cp == 2 {
		goto n
	}
	g = z
o:
	cw = m.G1
	if cw != 0 {
		goto p
	}
	ab = base.B2i32(e <= 0)
q:
	cx = m.G1
	if cx == 0 {
		goto r
	}
	H = ab
	af = aa
s:
	cC = m.G1
	a7 = 0
	if base.B2i32(cC == a7)|base.B2i32(g == a7) != 0 {
		goto t
	}
	al = af
u:
	dd = m.G1
	if dd == 0 {
		goto v
	}
	bl = H
	bm = u
w:
	am = bl
	an = bm
	ao = al
x:
	bn = 0
	de = m.G1
	if de == bn {
		r = am
		as = an
		at = ao
		w = bn
		goto y
	}
	ap = am
	aq = an
	ar = ao
d:
	df = m.G1
	if df != 0 {
		goto z
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	bo = dg
	bp = 1
A:
	r = ap
	as = bo
	at = ar
	w = bp
y:
	dh = m.G1
	if dh == 0 {
		goto B
	}
	bq = w
	br = G
C:
	K = bq
	aw = r
	ax = as
	ay = br
	az = at
D:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
F:
	dQ = m.G1
	if dQ == 0 {
		goto G
	}
	aG = K
	B = aw
	C = ax
	N = ay
	c = az
H:
	dR = m.G1
	if dR == 0 {
		goto I
	}
	O = N
J:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	aL = C
L:
	eo = m.G1
	if eo == 0 {
		d = aL
		h = O
		goto e
	}
	bG = aL
	bH = O
M:
	ep = m.G1
	if ep != 0 {
		goto N
	}
	bI = 4598323
O:
	d = bG
	h = bI
e:
	eq = m.G1
	if eq == 0 {
		goto P
	}
	Q = aG
Q:
	eu = m.G1
	if eu == 0 {
		goto R
	}
	R = Q
	s = B
S:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(g == 3) != 0 {
		goto T
	}
	aS = R
U:
	e7 = m.G1
	if e7 == 0 {
		goto V
	}
	bZ = aS
	aT = s
W:
	e8 = m.G1
	if e8 == 0 {
		goto X
	}
	b1 = bZ
	b2 = f
Y:
	E = b1
	y = b2
	b3 = aT
Z:
	e9 = m.G1
	fa = m.G1
	if fa != 0 {
		goto aa
	}
	b4 = 2
	V = b4
	b5 = base.B2i32(d == b4)
ab:
	if b5 != 0 {
		goto ac
	}
	b6 = 1
ad:
	if b6 != 0 {
		goto ae
	}
	F = V
af:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(g == 5) != 0 {
		goto ag
	}
	W = E
ah:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
	aU = W
aj:
	fk = m.G1
	if fk == 0 {
		goto ak
	}
	X = aU
	aV = y
	aW = F
f:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
am:
	fR = m.G1
	if fR == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 28
	ch = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(q)))
	cj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(q)+24))
	co = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = ci
	f = co
	Z = cj
	a3 = ck
	u = cl
	G = cm
	aa = cn
	goto m
a:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = p
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 28
	m.StepsLeft = b
	return 0
n:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	g = cv
	goto o
p:
	ab = a3
	goto q
r:
	if ab == 0 {
		goto ao
	}
	ae = 0
	if e < ae {
		K = e
		aw = ae
		ax = u
		ay = G
		az = aa
		goto D
	}
	a6 = 2
	am = ae
	an = a6
	ao = a6
	goto x
ap:
	H = cy
	af = ac
	goto s
ao:
	ac = 2
	cy = *(*int32)(unsafe.Add(a, uint32(e<<(uint(ac)%32)+f-4)))
	cz = m.G0
	a4 = 16
	ad = cz - a4
	m.G0 = ad
	m.StepsLeft = b - 1
	a5 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = a5
	cA = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	m.StepsLeft = b - 1
	cB = Fn10861(m, cA)
	a = m.M
	b = m.StepsLeft
	m.G0 = ad + a4
	if cB != 0 {
		goto ap
	}
	ap = e
	aq = u
	ar = ac
	goto d
t:
	ag = 0
	cD = m.G1
	if cD == 2 {
		goto aq
	}
	v = H
	a9 = ag
ar:
	cK = m.G1
	if cK == 2 {
		goto as
	}
	ah = ag
at:
	cR = m.G1
	if cR == 0 {
		goto au
	}
	I = a9
	bb = ag
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	J = I
ax:
	cT = m.G1
	bc = 0
	if base.B2i32(cT == bc)|base.B2i32(ah == bc) != 0 {
		goto ay
	}
	ai = v
az:
	cW = m.G1
	if cW == 0 {
		goto aA
	}
	A = ai
	bd = J
aB:
	cX = m.G1
	if cX == 0 {
		goto aC
	}
	aj = bd
aD:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(ah == 1) != 0 {
		goto aE
	}
	bf = A
aF:
	c2 = m.G1
	if c2 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dc = m.G1
	if dc == 1 {
		i = e
		j = f
		k = H
		l = u
		n = G
		o = af
		p = 0
		goto a
	}
	al = ak
	goto u
aq:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(a8)))
	cJ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	v = cI
	a9 = cJ
	goto ar
g:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = bi
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bg
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bh
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	ak = 0
	goto b
as:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ah = cQ
	goto at
au:
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	I = ba
	bb = ba & 32768
	goto av
aw:
	if bb != 0 {
		A = v
		bd = I
		goto aB
	}
	J = int32(uint32(I)>>16) & 15
	goto ax
ay:
	m.StepsLeft = b - 1
	cU = Fn6033(m, v, J)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		bg = v
		bh = J
		bi = 0
		goto g
	}
	ai = cU
	goto az
aA:
	ak = ai
	goto b
aC:
	cY = *(*int32)(unsafe.Add(a, uint32(A+28)))
	aj = cY
	goto aD
aE:
	m.StepsLeft = b - 1
	c0 = Fn6033(m, A, aj)
	a = m.M
	b = m.StepsLeft
	be = 1
	c1 = m.G1
	if c1 == be {
		bg = A
		bh = aj
		bi = be
		goto g
	}
	bf = c0
	goto aF
aG:
	ak = bf
	goto b
v:
	bk = e - 1
	if bk != 0 {
		ap = bk
		aq = u
		ar = al
		goto d
	}
	bl = 0
	bm = 2
	goto w
z:
	bo = aq
	bp = e
	goto A
B:
	if uint32(r) <= uint32(w) {
		goto aH
	}
	di = *(*int32)(unsafe.Add(a, uint32(f+w<<2)))
	au = di
	av = w + 1
aI:
	dj = base.B2i32(av == r)
	if av == r {
		aG = dj
		B = r
		C = as
		N = au
		c = at
		goto H
	}
	bq = r
	br = au
	goto C
aH:
	au = 2
	av = w
	goto aI
E:
	bs = 0
	bt = 2
	dl = m.G1
	if dl == bt {
		goto aJ
	}
	L = K
	aB = bs
	aC = bt
aK:
	dt = m.G1
	if dt == 2 {
		goto aL
	}
	aD = bs
aM:
	dA = m.G1
	bu = 0
	if base.B2i32(dA == bu)|base.B2i32(aD == bu) != 0 {
		goto aN
	}
	aE = L
aO:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(aD == 1) != 0 {
		goto aP
	}
aQ:
	dF = m.G1
	if dF == 0 {
		goto aR
	}
aS:
	by = 1
	dP = m.G1
	if dP == by {
		i = K
		j = f
		k = aw
		l = ax
		n = ay
		o = az
		p = by
		goto a
	}
	goto F
aJ:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	dr = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	L = dq
	aB = dr
	aC = ds
	goto aK
h:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bx
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bw
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aC
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	goto aS
aL:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aD = dz
	goto aM
aN:
	m.StepsLeft = b - 1
	dB = Fn10881(m, L, aB, aC)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		bw = L
		bx = 0
		goto h
	}
	aE = dB
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5273(m, aE)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dE = m.G1
	if dE == bv {
		bw = aE
		bx = bv
		goto h
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	switch B {
	case 0:
	case 1:
		bG = C
		bH = N
		goto M
	default:
		d = C
		h = N
		goto e
	}
	O = 4598323
	goto J
K:
	bz = 0
	dT = m.G1
	if dT == 2 {
		goto aT
	}
	P = 25342075
	aI = 26
	bA = bz
aU:
	d1 = m.G1
	if d1 == 2 {
		goto aV
	}
	bB = bz
aW:
	d8 = m.G1
	if d8 == 0 {
		goto aX
	}
	aJ = bA
aY:
	ea = m.G1
	bC = 0
	if base.B2i32(ea == bC)|base.B2i32(bB == bC) != 0 {
		goto aZ
	}
	bE = P
a0:
	ed = m.G1
	if ed == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	en = m.G1
	if en == 1 {
		i = aG
		j = f
		k = B
		l = C
		n = O
		o = c
		p = 2
		goto a
	}
	aL = bF
	goto L
aT:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 12
	dX = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(aH)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	P = dY
	aI = dZ
	bA = d0
	goto aU
a2:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bD
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = P
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aJ
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	bF = 0
	goto i
aV:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bB = d7
	goto aW
aX:
	d9 = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = d9
	goto aY
aZ:
	bD = 0
	m.StepsLeft = b - 1
	eb = Fn9585(m, aJ, P, aI, bD)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto a2
	}
	bE = eb
	goto a0
a1:
	bF = bE
	goto i
N:
	bI = bH
	goto O
P:
	er = m.G0
	bJ = 16
	aM = er - bJ
	m.G0 = aM
	m.StepsLeft = b - 1
	bK = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bK
	es = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	m.StepsLeft = b - 1
	et = Fn10861(m, es)
	a = m.M
	b = m.StepsLeft
	m.G0 = aM + bJ
	Q = base.B2i32(et == 0)
	goto Q
R:
	if Q != 0 {
		bZ = Q
		aT = B
		goto W
	}
	ev = base.B2i32(c == 2)
	if c == 2 {
		goto a3
	}
	bL = c
a4:
	R = bL
	s = ev
	goto S
a3:
	bL = d
	goto a4
T:
	aN = 0
	ex = m.G1
	if ex == 2 {
		goto a5
	}
	x = R
	bN = aN
a6:
	eE = m.G1
	if eE == 2 {
		goto a7
	}
	aO = aN
a8:
	eL = m.G1
	if eL == 0 {
		goto a9
	}
	S = bN
	bP = aN
ba:
	eM = m.G1
	if eM == 0 {
		goto bb
	}
	T = S
bc:
	eN = m.G1
	bQ = 0
	if base.B2i32(eN == bQ)|base.B2i32(aO == bQ) != 0 {
		goto bd
	}
	aP = x
be:
	eQ = m.G1
	if eQ == 0 {
		goto bf
	}
	D = aP
	bR = T
bg:
	eR = m.G1
	if eR == 0 {
		goto bh
	}
	aQ = bR
bi:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(aO == 1) != 0 {
		goto bj
	}
	bT = D
bk:
	eW = m.G1
	if eW == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e6 = m.G1
	if e6 == 1 {
		i = R
		j = f
		k = s
		l = d
		n = h
		o = c
		p = 3
		goto a
	}
	aS = aR
	goto U
a5:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 8
	eB = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(bM)))
	eD = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	x = eC
	bN = eD
	goto a6
j:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bW
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bU
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bV
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 8
	aR = 0
	goto c
a7:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aO = eK
	goto a8
a9:
	bO = *(*int32)(unsafe.Add(a, uint32(x)))
	S = bO
	bP = bO & 32768
	goto ba
bb:
	if bP != 0 {
		D = x
		bR = S
		goto bg
	}
	T = int32(uint32(S)>>16) & 15
	goto bc
bd:
	m.StepsLeft = b - 1
	eO = Fn6033(m, x, T)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		bU = x
		bV = T
		bW = 0
		goto j
	}
	aP = eO
	goto be
bf:
	aR = aP
	goto c
bh:
	eS = *(*int32)(unsafe.Add(a, uint32(D+28)))
	aQ = eS
	goto bi
bj:
	m.StepsLeft = b - 1
	eU = Fn6033(m, D, aQ)
	a = m.M
	b = m.StepsLeft
	bS = 1
	eV = m.G1
	if eV == bS {
		bU = D
		bV = aQ
		bW = bS
		goto j
	}
	bT = eU
	goto bk
bl:
	aR = bT
	goto c
V:
	bY = base.B2i32(s == 0)
	if s == 0 {
		E = aS
		y = bY
		b3 = s
		goto Z
	}
	X = 0
	aV = bY
	aW = s
	goto f
X:
	U = 2
	b0 = base.B2i32(c != U)
	if c != U {
		X = U
		aV = b0
		aW = aT
		goto f
	}
	b1 = U
	b2 = b0
	goto Y
aa:
	V = b3
	b5 = y
	goto ab
ac:
	b6 = e9
	goto ad
ae:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(g == 4) != 0 {
		goto bm
	}
	b7 = V
bn:
	F = b7
	goto af
bm:
	m.StepsLeft = b - 1
	fc = Fn509(m, d, E)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		i = E
		j = y
		k = V
		l = d
		n = h
		o = c
		p = 4
		goto a
	}
	b7 = fc
	goto bn
ag:
	m.StepsLeft = b - 1
	ff = Fn603(m, F)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		i = E
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 5
		goto a
	}
	W = ff
	goto ah
ai:
	m.StepsLeft = b - 1
	fi = Fn538(m, Z, W, h)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		i = W
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 6
		goto a
	}
	aU = fi
	goto aj
ak:
	m.StepsLeft = b
	return aU
al:
	b8 = 1
	fm = m.G1
	if fm == 2 {
		goto bo
	}
	Y = X
	aY = b8
	aZ = b8
bp:
	fu = m.G1
	if fu == 2 {
		goto bq
	}
	a0 = 0
br:
	fB = m.G1
	b9 = 0
	if base.B2i32(fB == b9)|base.B2i32(a0 == b9) != 0 {
		goto bs
	}
	a1 = Y
bt:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(a0 == 1) != 0 {
		goto bu
	}
bv:
	fG = m.G1
	if fG == 0 {
		goto bw
	}
bx:
	fQ = m.G1
	if fQ == 1 {
		i = X
		j = aV
		k = aW
		l = d
		n = h
		o = c
		p = 7
		goto a
	}
	goto am
bo:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 12
	fq = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(aX)))
	fs = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	Y = fr
	aY = fs
	aZ = ft
	goto bp
k:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = cc
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cb
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = aZ
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 12
	goto bx
bq:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	a0 = fA
	goto br
bs:
	m.StepsLeft = b - 1
	fC = Fn10881(m, Y, aY, aZ)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		cb = Y
		cc = 0
		goto k
	}
	a1 = fC
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn5273(m, a1)
	a = m.M
	b = m.StepsLeft
	ca = 1
	fF = m.G1
	if fF == ca {
		cb = a1
		cc = ca
		goto k
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cd, ce, cf, cg, ch, q, ci, cj, ck, cl, cm, cn, co, e, f int32
	var Z, a3, u, G, aa, cp, cq, cr, cs, ct, cu, cv, g, cw, ab, cx int32
	var ac, cy, cz, a4, ad, a5, cA, cB, ae, a6, H, af, cC, a7, ag, cD int32
	var cE, cF, cG, cH, a8, cI, cJ, v, a9, cK, cL, cM, cN, cO, cP, cQ int32
	var ah, cR, ba, I, bb, cS, J, cT, bc, cU, cV, ai, cW, A, bd, cX int32
	var cY, aj, cZ, c0, be, c1, bf, c2, bg, bh, bi, c3, c4, c5, c6, c7 int32
	var c8, bj, c9, da, db, ak, dc, al, dd, bk, bl, bm, am, an, ao, bn int32
	var de, ap, aq, ar, df, dg, bo, bp, r, as, at, w, dh, di, au, av int32
	var dj, bq, br, K, aw, ax, ay, az, dk, bs, bt, dl, dm, dn, do, dp int32
	var aA, dq, dr, ds, L, aB, aC, dt, du, dv, dw, dx, dy, dz, aD, dA int32
	var bu, dB, dC, aE, dD, bv, dE, dF, bw, bx, dG, dH, dI, dJ, dK, dL int32
	var aF, dM, dN, dO, by, dP, dQ, aG, B, C, N, c, dR, O, dS, bz int32
	var dT, dU, dV, dW, dX, aH, dY, dZ, d0, P, aI, bA, d1, d2, d3, d4 int32
	var d5, d6, d7, bB, d8, d9, aJ, ea, bC, bD, eb, ec, bE, ed, ee, ef int32
	var eg, eh, ei, ej, aK, ek, el, em, bF, en, aL, eo, bG, bH, ep, bI int32
	var d, h, eq, er, bJ, aM, bK, es, et, Q, eu, ev, bL, R, s, ew int32
	var aN, ex, ey, ez, eA, eB, bM, eC, eD, x, bN, eE, eF, eG, eH, eI int32
	var eJ, eK, aO, eL, bO, S, bP, eM, T, eN, bQ, eO, eP, aP, eQ, D int32
	var bR, eR, eS, aQ, eT, eU, bS, eV, bT, eW, bU, bV, bW, eX, eY, eZ int32
	var e0, e1, e2, bX, e3, e4, e5, aR, e6, aS, e7, bY, bZ, aT, e8, U int32
	var b0, b1, b2, E, y, b3, e9, fa, b4, V, b5, b6, fb, fc, fd, b7 int32
	var F, fe, ff, fg, W, fh, fi, fj, aU, fk, X, aV, aW, fl, b8, fm int32
	var fn, fo, fp, fq, aX, fr, fs, ft, Y, aY, aZ, fu, fv, fw, fx, fy int32
	var fz, fA, a0, fB, b9, fC, fD, a1, fE, ca, fF, fG, cb, cc, fH, fI int32
	var fJ, fK, fL, fM, a2, fN, fO, fP, fQ, fR, i, j, k, l, n, o int32
	var p, fS, fT, fU, fV, fW, fX, t, fY, fZ, f0 int32
	z = 0
	cd = m.G1
	if cd == 2 {
		goto l
	}
	e = l0
	f = l1
	Z = l2
	a3 = z
	u = z
	G = z
	aa = z
m:
	cp = m.G1
	if cp == 2 {
		goto n
	}
	g = z
o:
	cw = m.G1
	if cw != 0 {
		goto p
	}
	ab = base.B2i32(e <= 0)
q:
	cx = m.G1
	if cx == 0 {
		goto r
	}
	H = ab
	af = aa
s:
	cC = m.G1
	a7 = 0
	if base.B2i32(cC == a7)|base.B2i32(g == a7) != 0 {
		goto t
	}
	al = af
u:
	dd = m.G1
	if dd == 0 {
		goto v
	}
	bl = H
	bm = u
w:
	am = bl
	an = bm
	ao = al
x:
	bn = 0
	de = m.G1
	if de == bn {
		r = am
		as = an
		at = ao
		w = bn
		goto y
	}
	ap = am
	aq = an
	ar = ao
d:
	df = m.G1
	if df != 0 {
		goto z
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	bo = dg
	bp = 1
A:
	r = ap
	as = bo
	at = ar
	w = bp
y:
	dh = m.G1
	if dh == 0 {
		goto B
	}
	bq = w
	br = G
C:
	K = bq
	aw = r
	ax = as
	ay = br
	az = at
D:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
F:
	dQ = m.G1
	if dQ == 0 {
		goto G
	}
	aG = K
	B = aw
	C = ax
	N = ay
	c = az
H:
	dR = m.G1
	if dR == 0 {
		goto I
	}
	O = N
J:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	aL = C
L:
	eo = m.G1
	if eo == 0 {
		d = aL
		h = O
		goto e
	}
	bG = aL
	bH = O
M:
	ep = m.G1
	if ep != 0 {
		goto N
	}
	bI = 4598323
O:
	d = bG
	h = bI
e:
	eq = m.G1
	if eq == 0 {
		goto P
	}
	Q = aG
Q:
	eu = m.G1
	if eu == 0 {
		goto R
	}
	R = Q
	s = B
S:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(g == 3) != 0 {
		goto T
	}
	aS = R
U:
	e7 = m.G1
	if e7 == 0 {
		goto V
	}
	bZ = aS
	aT = s
W:
	e8 = m.G1
	if e8 == 0 {
		goto X
	}
	b1 = bZ
	b2 = f
Y:
	E = b1
	y = b2
	b3 = aT
Z:
	e9 = m.G1
	fa = m.G1
	if fa != 0 {
		goto aa
	}
	b4 = 2
	V = b4
	b5 = base.B2i32(d == b4)
ab:
	if b5 != 0 {
		goto ac
	}
	b6 = 1
ad:
	if b6 != 0 {
		goto ae
	}
	F = V
af:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(g == 5) != 0 {
		goto ag
	}
	W = E
ah:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
	aU = W
aj:
	fk = m.G1
	if fk == 0 {
		goto ak
	}
	X = aU
	aV = y
	aW = F
f:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
am:
	fR = m.G1
	if fR == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 28
	ch = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(q)))
	cj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(q)+24))
	co = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = ci
	f = co
	Z = cj
	a3 = ck
	u = cl
	G = cm
	aa = cn
	goto m
a:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = p
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 28
	m.StepsLeft = b
	return 0
n:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	g = cv
	goto o
p:
	ab = a3
	goto q
r:
	if ab == 0 {
		goto ao
	}
	ae = 0
	if e < ae {
		K = e
		aw = ae
		ax = u
		ay = G
		az = aa
		goto D
	}
	a6 = 2
	am = ae
	an = a6
	ao = a6
	goto x
ap:
	H = cy
	af = ac
	goto s
ao:
	ac = 2
	cy = *(*int32)(unsafe.Add(a, uint32(e<<(uint(ac)%32)+f-4)))
	cz = m.G0
	a4 = 16
	ad = cz - a4
	m.G0 = ad
	m.StepsLeft = b - 1
	a5 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = a5
	cA = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	m.StepsLeft = b - 1
	cB = Fn10861(m, cA)
	a = m.M
	b = m.StepsLeft
	m.G0 = ad + a4
	if cB != 0 {
		goto ap
	}
	ap = e
	aq = u
	ar = ac
	goto d
t:
	ag = 0
	cD = m.G1
	if cD == 2 {
		goto aq
	}
	v = H
	a9 = ag
ar:
	cK = m.G1
	if cK == 2 {
		goto as
	}
	ah = ag
at:
	cR = m.G1
	if cR == 0 {
		goto au
	}
	I = a9
	bb = ag
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	J = I
ax:
	cT = m.G1
	bc = 0
	if base.B2i32(cT == bc)|base.B2i32(ah == bc) != 0 {
		goto ay
	}
	ai = v
az:
	cW = m.G1
	if cW == 0 {
		goto aA
	}
	A = ai
	bd = J
aB:
	cX = m.G1
	if cX == 0 {
		goto aC
	}
	aj = bd
aD:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(ah == 1) != 0 {
		goto aE
	}
	bf = A
aF:
	c2 = m.G1
	if c2 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dc = m.G1
	if dc == 1 {
		i = e
		j = f
		k = H
		l = u
		n = G
		o = af
		p = 0
		goto a
	}
	al = ak
	goto u
aq:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(a8)))
	cJ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	v = cI
	a9 = cJ
	goto ar
g:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = bi
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bg
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bh
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	ak = 0
	goto b
as:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ah = cQ
	goto at
au:
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	I = ba
	bb = ba & 32768
	goto av
aw:
	if bb != 0 {
		A = v
		bd = I
		goto aB
	}
	J = int32(uint32(I)>>16) & 15
	goto ax
ay:
	m.StepsLeft = b - 1
	cU = Fn6033(m, v, J)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		bg = v
		bh = J
		bi = 0
		goto g
	}
	ai = cU
	goto az
aA:
	ak = ai
	goto b
aC:
	cY = *(*int32)(unsafe.Add(a, uint32(A+28)))
	aj = cY
	goto aD
aE:
	m.StepsLeft = b - 1
	c0 = Fn6033(m, A, aj)
	a = m.M
	b = m.StepsLeft
	be = 1
	c1 = m.G1
	if c1 == be {
		bg = A
		bh = aj
		bi = be
		goto g
	}
	bf = c0
	goto aF
aG:
	ak = bf
	goto b
v:
	bk = e - 1
	if bk != 0 {
		ap = bk
		aq = u
		ar = al
		goto d
	}
	bl = 0
	bm = 2
	goto w
z:
	bo = aq
	bp = e
	goto A
B:
	if uint32(r) <= uint32(w) {
		goto aH
	}
	di = *(*int32)(unsafe.Add(a, uint32(f+w<<2)))
	au = di
	av = w + 1
aI:
	dj = base.B2i32(av == r)
	if av == r {
		aG = dj
		B = r
		C = as
		N = au
		c = at
		goto H
	}
	bq = r
	br = au
	goto C
aH:
	au = 2
	av = w
	goto aI
E:
	bs = 0
	bt = 2
	dl = m.G1
	if dl == bt {
		goto aJ
	}
	L = K
	aB = bs
	aC = bt
aK:
	dt = m.G1
	if dt == 2 {
		goto aL
	}
	aD = bs
aM:
	dA = m.G1
	bu = 0
	if base.B2i32(dA == bu)|base.B2i32(aD == bu) != 0 {
		goto aN
	}
	aE = L
aO:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(aD == 1) != 0 {
		goto aP
	}
aQ:
	dF = m.G1
	if dF == 0 {
		goto aR
	}
aS:
	by = 1
	dP = m.G1
	if dP == by {
		i = K
		j = f
		k = aw
		l = ax
		n = ay
		o = az
		p = by
		goto a
	}
	goto F
aJ:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	dr = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	L = dq
	aB = dr
	aC = ds
	goto aK
h:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bx
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bw
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aC
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	goto aS
aL:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aD = dz
	goto aM
aN:
	m.StepsLeft = b - 1
	dB = Fn10881(m, L, aB, aC)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		bw = L
		bx = 0
		goto h
	}
	aE = dB
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5273(m, aE)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dE = m.G1
	if dE == bv {
		bw = aE
		bx = bv
		goto h
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	switch B {
	case 0:
	case 1:
		bG = C
		bH = N
		goto M
	default:
		d = C
		h = N
		goto e
	}
	O = 4598323
	goto J
K:
	bz = 0
	dT = m.G1
	if dT == 2 {
		goto aT
	}
	P = 25342075
	aI = 26
	bA = bz
aU:
	d1 = m.G1
	if d1 == 2 {
		goto aV
	}
	bB = bz
aW:
	d8 = m.G1
	if d8 == 0 {
		goto aX
	}
	aJ = bA
aY:
	ea = m.G1
	bC = 0
	if base.B2i32(ea == bC)|base.B2i32(bB == bC) != 0 {
		goto aZ
	}
	bE = P
a0:
	ed = m.G1
	if ed == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	en = m.G1
	if en == 1 {
		i = aG
		j = f
		k = B
		l = C
		n = O
		o = c
		p = 2
		goto a
	}
	aL = bF
	goto L
aT:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 12
	dX = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(aH)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	P = dY
	aI = dZ
	bA = d0
	goto aU
a2:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bD
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = P
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aJ
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	bF = 0
	goto i
aV:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bB = d7
	goto aW
aX:
	d9 = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = d9
	goto aY
aZ:
	bD = 0
	m.StepsLeft = b - 1
	eb = Fn9585(m, aJ, P, aI, bD)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto a2
	}
	bE = eb
	goto a0
a1:
	bF = bE
	goto i
N:
	bI = bH
	goto O
P:
	er = m.G0
	bJ = 16
	aM = er - bJ
	m.G0 = aM
	m.StepsLeft = b - 1
	bK = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bK
	es = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	m.StepsLeft = b - 1
	et = Fn10861(m, es)
	a = m.M
	b = m.StepsLeft
	m.G0 = aM + bJ
	Q = base.B2i32(et == 0)
	goto Q
R:
	if Q != 0 {
		bZ = Q
		aT = B
		goto W
	}
	ev = base.B2i32(c == 2)
	if c == 2 {
		goto a3
	}
	bL = c
a4:
	R = bL
	s = ev
	goto S
a3:
	bL = d
	goto a4
T:
	aN = 0
	ex = m.G1
	if ex == 2 {
		goto a5
	}
	x = R
	bN = aN
a6:
	eE = m.G1
	if eE == 2 {
		goto a7
	}
	aO = aN
a8:
	eL = m.G1
	if eL == 0 {
		goto a9
	}
	S = bN
	bP = aN
ba:
	eM = m.G1
	if eM == 0 {
		goto bb
	}
	T = S
bc:
	eN = m.G1
	bQ = 0
	if base.B2i32(eN == bQ)|base.B2i32(aO == bQ) != 0 {
		goto bd
	}
	aP = x
be:
	eQ = m.G1
	if eQ == 0 {
		goto bf
	}
	D = aP
	bR = T
bg:
	eR = m.G1
	if eR == 0 {
		goto bh
	}
	aQ = bR
bi:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(aO == 1) != 0 {
		goto bj
	}
	bT = D
bk:
	eW = m.G1
	if eW == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e6 = m.G1
	if e6 == 1 {
		i = R
		j = f
		k = s
		l = d
		n = h
		o = c
		p = 3
		goto a
	}
	aS = aR
	goto U
a5:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 8
	eB = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(bM)))
	eD = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	x = eC
	bN = eD
	goto a6
j:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bW
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bU
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bV
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 8
	aR = 0
	goto c
a7:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aO = eK
	goto a8
a9:
	bO = *(*int32)(unsafe.Add(a, uint32(x)))
	S = bO
	bP = bO & 32768
	goto ba
bb:
	if bP != 0 {
		D = x
		bR = S
		goto bg
	}
	T = int32(uint32(S)>>16) & 15
	goto bc
bd:
	m.StepsLeft = b - 1
	eO = Fn6033(m, x, T)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		bU = x
		bV = T
		bW = 0
		goto j
	}
	aP = eO
	goto be
bf:
	aR = aP
	goto c
bh:
	eS = *(*int32)(unsafe.Add(a, uint32(D+28)))
	aQ = eS
	goto bi
bj:
	m.StepsLeft = b - 1
	eU = Fn6033(m, D, aQ)
	a = m.M
	b = m.StepsLeft
	bS = 1
	eV = m.G1
	if eV == bS {
		bU = D
		bV = aQ
		bW = bS
		goto j
	}
	bT = eU
	goto bk
bl:
	aR = bT
	goto c
V:
	bY = base.B2i32(s == 0)
	if s == 0 {
		E = aS
		y = bY
		b3 = s
		goto Z
	}
	X = 0
	aV = bY
	aW = s
	goto f
X:
	U = 2
	b0 = base.B2i32(c != U)
	if c != U {
		X = U
		aV = b0
		aW = aT
		goto f
	}
	b1 = U
	b2 = b0
	goto Y
aa:
	V = b3
	b5 = y
	goto ab
ac:
	b6 = e9
	goto ad
ae:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(g == 4) != 0 {
		goto bm
	}
	b7 = V
bn:
	F = b7
	goto af
bm:
	m.StepsLeft = b - 1
	fc = Fn509(m, d, E)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		i = E
		j = y
		k = V
		l = d
		n = h
		o = c
		p = 4
		goto a
	}
	b7 = fc
	goto bn
ag:
	m.StepsLeft = b - 1
	ff = Fn606(m, F)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		i = E
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 5
		goto a
	}
	W = ff
	goto ah
ai:
	m.StepsLeft = b - 1
	fi = Fn538(m, Z, W, h)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		i = W
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 6
		goto a
	}
	aU = fi
	goto aj
ak:
	m.StepsLeft = b
	return aU
al:
	b8 = 1
	fm = m.G1
	if fm == 2 {
		goto bo
	}
	Y = X
	aY = b8
	aZ = b8
bp:
	fu = m.G1
	if fu == 2 {
		goto bq
	}
	a0 = 0
br:
	fB = m.G1
	b9 = 0
	if base.B2i32(fB == b9)|base.B2i32(a0 == b9) != 0 {
		goto bs
	}
	a1 = Y
bt:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(a0 == 1) != 0 {
		goto bu
	}
bv:
	fG = m.G1
	if fG == 0 {
		goto bw
	}
bx:
	fQ = m.G1
	if fQ == 1 {
		i = X
		j = aV
		k = aW
		l = d
		n = h
		o = c
		p = 7
		goto a
	}
	goto am
bo:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 12
	fq = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(aX)))
	fs = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	Y = fr
	aY = fs
	aZ = ft
	goto bp
k:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = cc
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cb
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = aZ
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 12
	goto bx
bq:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	a0 = fA
	goto br
bs:
	m.StepsLeft = b - 1
	fC = Fn10881(m, Y, aY, aZ)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		cb = Y
		cc = 0
		goto k
	}
	a1 = fC
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn5273(m, a1)
	a = m.M
	b = m.StepsLeft
	ca = 1
	fF = m.G1
	if fF == ca {
		cb = a1
		cc = ca
		goto k
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cd, ce, cf, cg, ch, q, ci, cj, ck, cl, cm, cn, co, e, f int32
	var Z, a3, u, G, aa, cp, cq, cr, cs, ct, cu, cv, g, cw, ab, cx int32
	var ac, cy, cz, a4, ad, a5, cA, cB, ae, a6, H, af, cC, a7, ag, cD int32
	var cE, cF, cG, cH, a8, cI, cJ, v, a9, cK, cL, cM, cN, cO, cP, cQ int32
	var ah, cR, ba, I, bb, cS, J, cT, bc, cU, cV, ai, cW, A, bd, cX int32
	var cY, aj, cZ, c0, be, c1, bf, c2, bg, bh, bi, c3, c4, c5, c6, c7 int32
	var c8, bj, c9, da, db, ak, dc, al, dd, bk, bl, bm, am, an, ao, bn int32
	var de, ap, aq, ar, df, dg, bo, bp, r, as, at, w, dh, di, au, av int32
	var dj, bq, br, K, aw, ax, ay, az, dk, bs, bt, dl, dm, dn, do, dp int32
	var aA, dq, dr, ds, L, aB, aC, dt, du, dv, dw, dx, dy, dz, aD, dA int32
	var bu, dB, dC, aE, dD, bv, dE, dF, bw, bx, dG, dH, dI, dJ, dK, dL int32
	var aF, dM, dN, dO, by, dP, dQ, aG, B, C, N, c, dR, O, dS, bz int32
	var dT, dU, dV, dW, dX, aH, dY, dZ, d0, P, aI, bA, d1, d2, d3, d4 int32
	var d5, d6, d7, bB, d8, d9, aJ, ea, bC, bD, eb, ec, bE, ed, ee, ef int32
	var eg, eh, ei, ej, aK, ek, el, em, bF, en, aL, eo, bG, bH, ep, bI int32
	var d, h, eq, er, bJ, aM, bK, es, et, Q, eu, ev, bL, R, s, ew int32
	var aN, ex, ey, ez, eA, eB, bM, eC, eD, x, bN, eE, eF, eG, eH, eI int32
	var eJ, eK, aO, eL, bO, S, bP, eM, T, eN, bQ, eO, eP, aP, eQ, D int32
	var bR, eR, eS, aQ, eT, eU, bS, eV, bT, eW, bU, bV, bW, eX, eY, eZ int32
	var e0, e1, e2, bX, e3, e4, e5, aR, e6, aS, e7, bY, bZ, aT, e8, U int32
	var b0, b1, b2, E, y, b3, e9, fa, b4, V, b5, b6, fb, fc, fd, b7 int32
	var F, fe, ff, fg, W, fh, fi, fj, aU, fk, X, aV, aW, fl, b8, fm int32
	var fn, fo, fp, fq, aX, fr, fs, ft, Y, aY, aZ, fu, fv, fw, fx, fy int32
	var fz, fA, a0, fB, b9, fC, fD, a1, fE, ca, fF, fG, cb, cc, fH, fI int32
	var fJ, fK, fL, fM, a2, fN, fO, fP, fQ, fR, i, j, k, l, n, o int32
	var p, fS, fT, fU, fV, fW, fX, t, fY, fZ, f0 int32
	z = 0
	cd = m.G1
	if cd == 2 {
		goto l
	}
	e = l0
	f = l1
	Z = l2
	a3 = z
	u = z
	G = z
	aa = z
m:
	cp = m.G1
	if cp == 2 {
		goto n
	}
	g = z
o:
	cw = m.G1
	if cw != 0 {
		goto p
	}
	ab = base.B2i32(e <= 0)
q:
	cx = m.G1
	if cx == 0 {
		goto r
	}
	H = ab
	af = aa
s:
	cC = m.G1
	a7 = 0
	if base.B2i32(cC == a7)|base.B2i32(g == a7) != 0 {
		goto t
	}
	al = af
u:
	dd = m.G1
	if dd == 0 {
		goto v
	}
	bl = H
	bm = u
w:
	am = bl
	an = bm
	ao = al
x:
	bn = 0
	de = m.G1
	if de == bn {
		r = am
		as = an
		at = ao
		w = bn
		goto y
	}
	ap = am
	aq = an
	ar = ao
d:
	df = m.G1
	if df != 0 {
		goto z
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	bo = dg
	bp = 1
A:
	r = ap
	as = bo
	at = ar
	w = bp
y:
	dh = m.G1
	if dh == 0 {
		goto B
	}
	bq = w
	br = G
C:
	K = bq
	aw = r
	ax = as
	ay = br
	az = at
D:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
F:
	dQ = m.G1
	if dQ == 0 {
		goto G
	}
	aG = K
	B = aw
	C = ax
	N = ay
	c = az
H:
	dR = m.G1
	if dR == 0 {
		goto I
	}
	O = N
J:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	aL = C
L:
	eo = m.G1
	if eo == 0 {
		d = aL
		h = O
		goto e
	}
	bG = aL
	bH = O
M:
	ep = m.G1
	if ep != 0 {
		goto N
	}
	bI = 4598323
O:
	d = bG
	h = bI
e:
	eq = m.G1
	if eq == 0 {
		goto P
	}
	Q = aG
Q:
	eu = m.G1
	if eu == 0 {
		goto R
	}
	R = Q
	s = B
S:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(g == 3) != 0 {
		goto T
	}
	aS = R
U:
	e7 = m.G1
	if e7 == 0 {
		goto V
	}
	bZ = aS
	aT = s
W:
	e8 = m.G1
	if e8 == 0 {
		goto X
	}
	b1 = bZ
	b2 = f
Y:
	E = b1
	y = b2
	b3 = aT
Z:
	e9 = m.G1
	fa = m.G1
	if fa != 0 {
		goto aa
	}
	b4 = 2
	V = b4
	b5 = base.B2i32(d == b4)
ab:
	if b5 != 0 {
		goto ac
	}
	b6 = 1
ad:
	if b6 != 0 {
		goto ae
	}
	F = V
af:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(g == 5) != 0 {
		goto ag
	}
	W = E
ah:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
	aU = W
aj:
	fk = m.G1
	if fk == 0 {
		goto ak
	}
	X = aU
	aV = y
	aW = F
f:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
am:
	fR = m.G1
	if fR == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 28
	ch = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(q)))
	cj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(q)+24))
	co = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = ci
	f = co
	Z = cj
	a3 = ck
	u = cl
	G = cm
	aa = cn
	goto m
a:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = p
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 28
	m.StepsLeft = b
	return 0
n:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	g = cv
	goto o
p:
	ab = a3
	goto q
r:
	if ab == 0 {
		goto ao
	}
	ae = 0
	if e < ae {
		K = e
		aw = ae
		ax = u
		ay = G
		az = aa
		goto D
	}
	a6 = 2
	am = ae
	an = a6
	ao = a6
	goto x
ap:
	H = cy
	af = ac
	goto s
ao:
	ac = 2
	cy = *(*int32)(unsafe.Add(a, uint32(e<<(uint(ac)%32)+f-4)))
	cz = m.G0
	a4 = 16
	ad = cz - a4
	m.G0 = ad
	m.StepsLeft = b - 1
	a5 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = a5
	cA = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	m.StepsLeft = b - 1
	cB = Fn10861(m, cA)
	a = m.M
	b = m.StepsLeft
	m.G0 = ad + a4
	if cB != 0 {
		goto ap
	}
	ap = e
	aq = u
	ar = ac
	goto d
t:
	ag = 0
	cD = m.G1
	if cD == 2 {
		goto aq
	}
	v = H
	a9 = ag
ar:
	cK = m.G1
	if cK == 2 {
		goto as
	}
	ah = ag
at:
	cR = m.G1
	if cR == 0 {
		goto au
	}
	I = a9
	bb = ag
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	J = I
ax:
	cT = m.G1
	bc = 0
	if base.B2i32(cT == bc)|base.B2i32(ah == bc) != 0 {
		goto ay
	}
	ai = v
az:
	cW = m.G1
	if cW == 0 {
		goto aA
	}
	A = ai
	bd = J
aB:
	cX = m.G1
	if cX == 0 {
		goto aC
	}
	aj = bd
aD:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(ah == 1) != 0 {
		goto aE
	}
	bf = A
aF:
	c2 = m.G1
	if c2 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dc = m.G1
	if dc == 1 {
		i = e
		j = f
		k = H
		l = u
		n = G
		o = af
		p = 0
		goto a
	}
	al = ak
	goto u
aq:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(a8)))
	cJ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	v = cI
	a9 = cJ
	goto ar
g:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = bi
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bg
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bh
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	ak = 0
	goto b
as:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ah = cQ
	goto at
au:
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	I = ba
	bb = ba & 32768
	goto av
aw:
	if bb != 0 {
		A = v
		bd = I
		goto aB
	}
	J = int32(uint32(I)>>16) & 15
	goto ax
ay:
	m.StepsLeft = b - 1
	cU = Fn6033(m, v, J)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		bg = v
		bh = J
		bi = 0
		goto g
	}
	ai = cU
	goto az
aA:
	ak = ai
	goto b
aC:
	cY = *(*int32)(unsafe.Add(a, uint32(A+28)))
	aj = cY
	goto aD
aE:
	m.StepsLeft = b - 1
	c0 = Fn6033(m, A, aj)
	a = m.M
	b = m.StepsLeft
	be = 1
	c1 = m.G1
	if c1 == be {
		bg = A
		bh = aj
		bi = be
		goto g
	}
	bf = c0
	goto aF
aG:
	ak = bf
	goto b
v:
	bk = e - 1
	if bk != 0 {
		ap = bk
		aq = u
		ar = al
		goto d
	}
	bl = 0
	bm = 2
	goto w
z:
	bo = aq
	bp = e
	goto A
B:
	if uint32(r) <= uint32(w) {
		goto aH
	}
	di = *(*int32)(unsafe.Add(a, uint32(f+w<<2)))
	au = di
	av = w + 1
aI:
	dj = base.B2i32(av == r)
	if av == r {
		aG = dj
		B = r
		C = as
		N = au
		c = at
		goto H
	}
	bq = r
	br = au
	goto C
aH:
	au = 2
	av = w
	goto aI
E:
	bs = 0
	bt = 2
	dl = m.G1
	if dl == bt {
		goto aJ
	}
	L = K
	aB = bs
	aC = bt
aK:
	dt = m.G1
	if dt == 2 {
		goto aL
	}
	aD = bs
aM:
	dA = m.G1
	bu = 0
	if base.B2i32(dA == bu)|base.B2i32(aD == bu) != 0 {
		goto aN
	}
	aE = L
aO:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(aD == 1) != 0 {
		goto aP
	}
aQ:
	dF = m.G1
	if dF == 0 {
		goto aR
	}
aS:
	by = 1
	dP = m.G1
	if dP == by {
		i = K
		j = f
		k = aw
		l = ax
		n = ay
		o = az
		p = by
		goto a
	}
	goto F
aJ:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	dr = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	L = dq
	aB = dr
	aC = ds
	goto aK
h:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bx
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bw
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aC
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	goto aS
aL:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aD = dz
	goto aM
aN:
	m.StepsLeft = b - 1
	dB = Fn10881(m, L, aB, aC)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		bw = L
		bx = 0
		goto h
	}
	aE = dB
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5273(m, aE)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dE = m.G1
	if dE == bv {
		bw = aE
		bx = bv
		goto h
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	switch B {
	case 0:
	case 1:
		bG = C
		bH = N
		goto M
	default:
		d = C
		h = N
		goto e
	}
	O = 4598323
	goto J
K:
	bz = 0
	dT = m.G1
	if dT == 2 {
		goto aT
	}
	P = 25342075
	aI = 26
	bA = bz
aU:
	d1 = m.G1
	if d1 == 2 {
		goto aV
	}
	bB = bz
aW:
	d8 = m.G1
	if d8 == 0 {
		goto aX
	}
	aJ = bA
aY:
	ea = m.G1
	bC = 0
	if base.B2i32(ea == bC)|base.B2i32(bB == bC) != 0 {
		goto aZ
	}
	bE = P
a0:
	ed = m.G1
	if ed == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	en = m.G1
	if en == 1 {
		i = aG
		j = f
		k = B
		l = C
		n = O
		o = c
		p = 2
		goto a
	}
	aL = bF
	goto L
aT:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 12
	dX = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(aH)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	P = dY
	aI = dZ
	bA = d0
	goto aU
a2:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bD
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = P
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aJ
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	bF = 0
	goto i
aV:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bB = d7
	goto aW
aX:
	d9 = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = d9
	goto aY
aZ:
	bD = 0
	m.StepsLeft = b - 1
	eb = Fn9585(m, aJ, P, aI, bD)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto a2
	}
	bE = eb
	goto a0
a1:
	bF = bE
	goto i
N:
	bI = bH
	goto O
P:
	er = m.G0
	bJ = 16
	aM = er - bJ
	m.G0 = aM
	m.StepsLeft = b - 1
	bK = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bK
	es = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	m.StepsLeft = b - 1
	et = Fn10861(m, es)
	a = m.M
	b = m.StepsLeft
	m.G0 = aM + bJ
	Q = base.B2i32(et == 0)
	goto Q
R:
	if Q != 0 {
		bZ = Q
		aT = B
		goto W
	}
	ev = base.B2i32(c == 2)
	if c == 2 {
		goto a3
	}
	bL = c
a4:
	R = bL
	s = ev
	goto S
a3:
	bL = d
	goto a4
T:
	aN = 0
	ex = m.G1
	if ex == 2 {
		goto a5
	}
	x = R
	bN = aN
a6:
	eE = m.G1
	if eE == 2 {
		goto a7
	}
	aO = aN
a8:
	eL = m.G1
	if eL == 0 {
		goto a9
	}
	S = bN
	bP = aN
ba:
	eM = m.G1
	if eM == 0 {
		goto bb
	}
	T = S
bc:
	eN = m.G1
	bQ = 0
	if base.B2i32(eN == bQ)|base.B2i32(aO == bQ) != 0 {
		goto bd
	}
	aP = x
be:
	eQ = m.G1
	if eQ == 0 {
		goto bf
	}
	D = aP
	bR = T
bg:
	eR = m.G1
	if eR == 0 {
		goto bh
	}
	aQ = bR
bi:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(aO == 1) != 0 {
		goto bj
	}
	bT = D
bk:
	eW = m.G1
	if eW == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e6 = m.G1
	if e6 == 1 {
		i = R
		j = f
		k = s
		l = d
		n = h
		o = c
		p = 3
		goto a
	}
	aS = aR
	goto U
a5:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 8
	eB = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(bM)))
	eD = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	x = eC
	bN = eD
	goto a6
j:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bW
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bU
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bV
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 8
	aR = 0
	goto c
a7:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aO = eK
	goto a8
a9:
	bO = *(*int32)(unsafe.Add(a, uint32(x)))
	S = bO
	bP = bO & 32768
	goto ba
bb:
	if bP != 0 {
		D = x
		bR = S
		goto bg
	}
	T = int32(uint32(S)>>16) & 15
	goto bc
bd:
	m.StepsLeft = b - 1
	eO = Fn6033(m, x, T)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		bU = x
		bV = T
		bW = 0
		goto j
	}
	aP = eO
	goto be
bf:
	aR = aP
	goto c
bh:
	eS = *(*int32)(unsafe.Add(a, uint32(D+28)))
	aQ = eS
	goto bi
bj:
	m.StepsLeft = b - 1
	eU = Fn6033(m, D, aQ)
	a = m.M
	b = m.StepsLeft
	bS = 1
	eV = m.G1
	if eV == bS {
		bU = D
		bV = aQ
		bW = bS
		goto j
	}
	bT = eU
	goto bk
bl:
	aR = bT
	goto c
V:
	bY = base.B2i32(s == 0)
	if s == 0 {
		E = aS
		y = bY
		b3 = s
		goto Z
	}
	X = 0
	aV = bY
	aW = s
	goto f
X:
	U = 2
	b0 = base.B2i32(c != U)
	if c != U {
		X = U
		aV = b0
		aW = aT
		goto f
	}
	b1 = U
	b2 = b0
	goto Y
aa:
	V = b3
	b5 = y
	goto ab
ac:
	b6 = e9
	goto ad
ae:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(g == 4) != 0 {
		goto bm
	}
	b7 = V
bn:
	F = b7
	goto af
bm:
	m.StepsLeft = b - 1
	fc = Fn509(m, d, E)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		i = E
		j = y
		k = V
		l = d
		n = h
		o = c
		p = 4
		goto a
	}
	b7 = fc
	goto bn
ag:
	m.StepsLeft = b - 1
	ff = Fn607(m, F)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		i = E
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 5
		goto a
	}
	W = ff
	goto ah
ai:
	m.StepsLeft = b - 1
	fi = Fn538(m, Z, W, h)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		i = W
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 6
		goto a
	}
	aU = fi
	goto aj
ak:
	m.StepsLeft = b
	return aU
al:
	b8 = 1
	fm = m.G1
	if fm == 2 {
		goto bo
	}
	Y = X
	aY = b8
	aZ = b8
bp:
	fu = m.G1
	if fu == 2 {
		goto bq
	}
	a0 = 0
br:
	fB = m.G1
	b9 = 0
	if base.B2i32(fB == b9)|base.B2i32(a0 == b9) != 0 {
		goto bs
	}
	a1 = Y
bt:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(a0 == 1) != 0 {
		goto bu
	}
bv:
	fG = m.G1
	if fG == 0 {
		goto bw
	}
bx:
	fQ = m.G1
	if fQ == 1 {
		i = X
		j = aV
		k = aW
		l = d
		n = h
		o = c
		p = 7
		goto a
	}
	goto am
bo:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 12
	fq = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(aX)))
	fs = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	Y = fr
	aY = fs
	aZ = ft
	goto bp
k:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = cc
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cb
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = aZ
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 12
	goto bx
bq:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	a0 = fA
	goto br
bs:
	m.StepsLeft = b - 1
	fC = Fn10881(m, Y, aY, aZ)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		cb = Y
		cc = 0
		goto k
	}
	a1 = fC
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn5273(m, a1)
	a = m.M
	b = m.StepsLeft
	ca = 1
	fF = m.G1
	if fF == ca {
		cb = a1
		cc = ca
		goto k
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cd, ce, cf, cg, ch, q, ci, cj, ck, cl, cm, cn, co, e, f int32
	var Z, a3, u, G, aa, cp, cq, cr, cs, ct, cu, cv, g, cw, ab, cx int32
	var ac, cy, cz, a4, ad, a5, cA, cB, ae, a6, H, af, cC, a7, ag, cD int32
	var cE, cF, cG, cH, a8, cI, cJ, v, a9, cK, cL, cM, cN, cO, cP, cQ int32
	var ah, cR, ba, I, bb, cS, J, cT, bc, cU, cV, ai, cW, A, bd, cX int32
	var cY, aj, cZ, c0, be, c1, bf, c2, bg, bh, bi, c3, c4, c5, c6, c7 int32
	var c8, bj, c9, da, db, ak, dc, al, dd, bk, bl, bm, am, an, ao, bn int32
	var de, ap, aq, ar, df, dg, bo, bp, r, as, at, w, dh, di, au, av int32
	var dj, bq, br, K, aw, ax, ay, az, dk, bs, bt, dl, dm, dn, do, dp int32
	var aA, dq, dr, ds, L, aB, aC, dt, du, dv, dw, dx, dy, dz, aD, dA int32
	var bu, dB, dC, aE, dD, bv, dE, dF, bw, bx, dG, dH, dI, dJ, dK, dL int32
	var aF, dM, dN, dO, by, dP, dQ, aG, B, C, N, c, dR, O, dS, bz int32
	var dT, dU, dV, dW, dX, aH, dY, dZ, d0, P, aI, bA, d1, d2, d3, d4 int32
	var d5, d6, d7, bB, d8, d9, aJ, ea, bC, bD, eb, ec, bE, ed, ee, ef int32
	var eg, eh, ei, ej, aK, ek, el, em, bF, en, aL, eo, bG, bH, ep, bI int32
	var d, h, eq, er, bJ, aM, bK, es, et, Q, eu, ev, bL, R, s, ew int32
	var aN, ex, ey, ez, eA, eB, bM, eC, eD, x, bN, eE, eF, eG, eH, eI int32
	var eJ, eK, aO, eL, bO, S, bP, eM, T, eN, bQ, eO, eP, aP, eQ, D int32
	var bR, eR, eS, aQ, eT, eU, bS, eV, bT, eW, bU, bV, bW, eX, eY, eZ int32
	var e0, e1, e2, bX, e3, e4, e5, aR, e6, aS, e7, bY, bZ, aT, e8, U int32
	var b0, b1, b2, E, y, b3, e9, fa, b4, V, b5, b6, fb, fc, fd, b7 int32
	var F, fe, ff, fg, W, fh, fi, fj, aU, fk, X, aV, aW, fl, b8, fm int32
	var fn, fo, fp, fq, aX, fr, fs, ft, Y, aY, aZ, fu, fv, fw, fx, fy int32
	var fz, fA, a0, fB, b9, fC, fD, a1, fE, ca, fF, fG, cb, cc, fH, fI int32
	var fJ, fK, fL, fM, a2, fN, fO, fP, fQ, fR, i, j, k, l, n, o int32
	var p, fS, fT, fU, fV, fW, fX, t, fY, fZ, f0 int32
	z = 0
	cd = m.G1
	if cd == 2 {
		goto l
	}
	e = l0
	f = l1
	Z = l2
	a3 = z
	u = z
	G = z
	aa = z
m:
	cp = m.G1
	if cp == 2 {
		goto n
	}
	g = z
o:
	cw = m.G1
	if cw != 0 {
		goto p
	}
	ab = base.B2i32(e <= 0)
q:
	cx = m.G1
	if cx == 0 {
		goto r
	}
	H = ab
	af = aa
s:
	cC = m.G1
	a7 = 0
	if base.B2i32(cC == a7)|base.B2i32(g == a7) != 0 {
		goto t
	}
	al = af
u:
	dd = m.G1
	if dd == 0 {
		goto v
	}
	bl = H
	bm = u
w:
	am = bl
	an = bm
	ao = al
x:
	bn = 0
	de = m.G1
	if de == bn {
		r = am
		as = an
		at = ao
		w = bn
		goto y
	}
	ap = am
	aq = an
	ar = ao
d:
	df = m.G1
	if df != 0 {
		goto z
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	bo = dg
	bp = 1
A:
	r = ap
	as = bo
	at = ar
	w = bp
y:
	dh = m.G1
	if dh == 0 {
		goto B
	}
	bq = w
	br = G
C:
	K = bq
	aw = r
	ax = as
	ay = br
	az = at
D:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
F:
	dQ = m.G1
	if dQ == 0 {
		goto G
	}
	aG = K
	B = aw
	C = ax
	N = ay
	c = az
H:
	dR = m.G1
	if dR == 0 {
		goto I
	}
	O = N
J:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	aL = C
L:
	eo = m.G1
	if eo == 0 {
		d = aL
		h = O
		goto e
	}
	bG = aL
	bH = O
M:
	ep = m.G1
	if ep != 0 {
		goto N
	}
	bI = 4598323
O:
	d = bG
	h = bI
e:
	eq = m.G1
	if eq == 0 {
		goto P
	}
	Q = aG
Q:
	eu = m.G1
	if eu == 0 {
		goto R
	}
	R = Q
	s = B
S:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(g == 3) != 0 {
		goto T
	}
	aS = R
U:
	e7 = m.G1
	if e7 == 0 {
		goto V
	}
	bZ = aS
	aT = s
W:
	e8 = m.G1
	if e8 == 0 {
		goto X
	}
	b1 = bZ
	b2 = f
Y:
	E = b1
	y = b2
	b3 = aT
Z:
	e9 = m.G1
	fa = m.G1
	if fa != 0 {
		goto aa
	}
	b4 = 2
	V = b4
	b5 = base.B2i32(d == b4)
ab:
	if b5 != 0 {
		goto ac
	}
	b6 = 1
ad:
	if b6 != 0 {
		goto ae
	}
	F = V
af:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(g == 5) != 0 {
		goto ag
	}
	W = E
ah:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
	aU = W
aj:
	fk = m.G1
	if fk == 0 {
		goto ak
	}
	X = aU
	aV = y
	aW = F
f:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
am:
	fR = m.G1
	if fR == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 28
	ch = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(q)))
	cj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(q)+24))
	co = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = ci
	f = co
	Z = cj
	a3 = ck
	u = cl
	G = cm
	aa = cn
	goto m
a:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = p
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 28
	m.StepsLeft = b
	return 0
n:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	g = cv
	goto o
p:
	ab = a3
	goto q
r:
	if ab == 0 {
		goto ao
	}
	ae = 0
	if e < ae {
		K = e
		aw = ae
		ax = u
		ay = G
		az = aa
		goto D
	}
	a6 = 2
	am = ae
	an = a6
	ao = a6
	goto x
ap:
	H = cy
	af = ac
	goto s
ao:
	ac = 2
	cy = *(*int32)(unsafe.Add(a, uint32(e<<(uint(ac)%32)+f-4)))
	cz = m.G0
	a4 = 16
	ad = cz - a4
	m.G0 = ad
	m.StepsLeft = b - 1
	a5 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = a5
	cA = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	m.StepsLeft = b - 1
	cB = Fn10861(m, cA)
	a = m.M
	b = m.StepsLeft
	m.G0 = ad + a4
	if cB != 0 {
		goto ap
	}
	ap = e
	aq = u
	ar = ac
	goto d
t:
	ag = 0
	cD = m.G1
	if cD == 2 {
		goto aq
	}
	v = H
	a9 = ag
ar:
	cK = m.G1
	if cK == 2 {
		goto as
	}
	ah = ag
at:
	cR = m.G1
	if cR == 0 {
		goto au
	}
	I = a9
	bb = ag
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	J = I
ax:
	cT = m.G1
	bc = 0
	if base.B2i32(cT == bc)|base.B2i32(ah == bc) != 0 {
		goto ay
	}
	ai = v
az:
	cW = m.G1
	if cW == 0 {
		goto aA
	}
	A = ai
	bd = J
aB:
	cX = m.G1
	if cX == 0 {
		goto aC
	}
	aj = bd
aD:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(ah == 1) != 0 {
		goto aE
	}
	bf = A
aF:
	c2 = m.G1
	if c2 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dc = m.G1
	if dc == 1 {
		i = e
		j = f
		k = H
		l = u
		n = G
		o = af
		p = 0
		goto a
	}
	al = ak
	goto u
aq:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(a8)))
	cJ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	v = cI
	a9 = cJ
	goto ar
g:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = bi
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bg
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bh
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	ak = 0
	goto b
as:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ah = cQ
	goto at
au:
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	I = ba
	bb = ba & 32768
	goto av
aw:
	if bb != 0 {
		A = v
		bd = I
		goto aB
	}
	J = int32(uint32(I)>>16) & 15
	goto ax
ay:
	m.StepsLeft = b - 1
	cU = Fn6033(m, v, J)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		bg = v
		bh = J
		bi = 0
		goto g
	}
	ai = cU
	goto az
aA:
	ak = ai
	goto b
aC:
	cY = *(*int32)(unsafe.Add(a, uint32(A+28)))
	aj = cY
	goto aD
aE:
	m.StepsLeft = b - 1
	c0 = Fn6033(m, A, aj)
	a = m.M
	b = m.StepsLeft
	be = 1
	c1 = m.G1
	if c1 == be {
		bg = A
		bh = aj
		bi = be
		goto g
	}
	bf = c0
	goto aF
aG:
	ak = bf
	goto b
v:
	bk = e - 1
	if bk != 0 {
		ap = bk
		aq = u
		ar = al
		goto d
	}
	bl = 0
	bm = 2
	goto w
z:
	bo = aq
	bp = e
	goto A
B:
	if uint32(r) <= uint32(w) {
		goto aH
	}
	di = *(*int32)(unsafe.Add(a, uint32(f+w<<2)))
	au = di
	av = w + 1
aI:
	dj = base.B2i32(av == r)
	if av == r {
		aG = dj
		B = r
		C = as
		N = au
		c = at
		goto H
	}
	bq = r
	br = au
	goto C
aH:
	au = 2
	av = w
	goto aI
E:
	bs = 0
	bt = 2
	dl = m.G1
	if dl == bt {
		goto aJ
	}
	L = K
	aB = bs
	aC = bt
aK:
	dt = m.G1
	if dt == 2 {
		goto aL
	}
	aD = bs
aM:
	dA = m.G1
	bu = 0
	if base.B2i32(dA == bu)|base.B2i32(aD == bu) != 0 {
		goto aN
	}
	aE = L
aO:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(aD == 1) != 0 {
		goto aP
	}
aQ:
	dF = m.G1
	if dF == 0 {
		goto aR
	}
aS:
	by = 1
	dP = m.G1
	if dP == by {
		i = K
		j = f
		k = aw
		l = ax
		n = ay
		o = az
		p = by
		goto a
	}
	goto F
aJ:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	dr = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	L = dq
	aB = dr
	aC = ds
	goto aK
h:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bx
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bw
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aC
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	goto aS
aL:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aD = dz
	goto aM
aN:
	m.StepsLeft = b - 1
	dB = Fn10881(m, L, aB, aC)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		bw = L
		bx = 0
		goto h
	}
	aE = dB
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5273(m, aE)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dE = m.G1
	if dE == bv {
		bw = aE
		bx = bv
		goto h
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	switch B {
	case 0:
	case 1:
		bG = C
		bH = N
		goto M
	default:
		d = C
		h = N
		goto e
	}
	O = 4598323
	goto J
K:
	bz = 0
	dT = m.G1
	if dT == 2 {
		goto aT
	}
	P = 25342425
	aI = 31
	bA = bz
aU:
	d1 = m.G1
	if d1 == 2 {
		goto aV
	}
	bB = bz
aW:
	d8 = m.G1
	if d8 == 0 {
		goto aX
	}
	aJ = bA
aY:
	ea = m.G1
	bC = 0
	if base.B2i32(ea == bC)|base.B2i32(bB == bC) != 0 {
		goto aZ
	}
	bE = P
a0:
	ed = m.G1
	if ed == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	en = m.G1
	if en == 1 {
		i = aG
		j = f
		k = B
		l = C
		n = O
		o = c
		p = 2
		goto a
	}
	aL = bF
	goto L
aT:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 12
	dX = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(aH)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	P = dY
	aI = dZ
	bA = d0
	goto aU
a2:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bD
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = P
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aJ
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	bF = 0
	goto i
aV:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bB = d7
	goto aW
aX:
	d9 = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = d9
	goto aY
aZ:
	bD = 0
	m.StepsLeft = b - 1
	eb = Fn9585(m, aJ, P, aI, bD)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto a2
	}
	bE = eb
	goto a0
a1:
	bF = bE
	goto i
N:
	bI = bH
	goto O
P:
	er = m.G0
	bJ = 16
	aM = er - bJ
	m.G0 = aM
	m.StepsLeft = b - 1
	bK = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bK
	es = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	m.StepsLeft = b - 1
	et = Fn10861(m, es)
	a = m.M
	b = m.StepsLeft
	m.G0 = aM + bJ
	Q = base.B2i32(et == 0)
	goto Q
R:
	if Q != 0 {
		bZ = Q
		aT = B
		goto W
	}
	ev = base.B2i32(c == 2)
	if c == 2 {
		goto a3
	}
	bL = c
a4:
	R = bL
	s = ev
	goto S
a3:
	bL = d
	goto a4
T:
	aN = 0
	ex = m.G1
	if ex == 2 {
		goto a5
	}
	x = R
	bN = aN
a6:
	eE = m.G1
	if eE == 2 {
		goto a7
	}
	aO = aN
a8:
	eL = m.G1
	if eL == 0 {
		goto a9
	}
	S = bN
	bP = aN
ba:
	eM = m.G1
	if eM == 0 {
		goto bb
	}
	T = S
bc:
	eN = m.G1
	bQ = 0
	if base.B2i32(eN == bQ)|base.B2i32(aO == bQ) != 0 {
		goto bd
	}
	aP = x
be:
	eQ = m.G1
	if eQ == 0 {
		goto bf
	}
	D = aP
	bR = T
bg:
	eR = m.G1
	if eR == 0 {
		goto bh
	}
	aQ = bR
bi:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(aO == 1) != 0 {
		goto bj
	}
	bT = D
bk:
	eW = m.G1
	if eW == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e6 = m.G1
	if e6 == 1 {
		i = R
		j = f
		k = s
		l = d
		n = h
		o = c
		p = 3
		goto a
	}
	aS = aR
	goto U
a5:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 8
	eB = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(bM)))
	eD = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	x = eC
	bN = eD
	goto a6
j:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bW
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bU
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bV
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 8
	aR = 0
	goto c
a7:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aO = eK
	goto a8
a9:
	bO = *(*int32)(unsafe.Add(a, uint32(x)))
	S = bO
	bP = bO & 32768
	goto ba
bb:
	if bP != 0 {
		D = x
		bR = S
		goto bg
	}
	T = int32(uint32(S)>>16) & 15
	goto bc
bd:
	m.StepsLeft = b - 1
	eO = Fn6033(m, x, T)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		bU = x
		bV = T
		bW = 0
		goto j
	}
	aP = eO
	goto be
bf:
	aR = aP
	goto c
bh:
	eS = *(*int32)(unsafe.Add(a, uint32(D+28)))
	aQ = eS
	goto bi
bj:
	m.StepsLeft = b - 1
	eU = Fn6033(m, D, aQ)
	a = m.M
	b = m.StepsLeft
	bS = 1
	eV = m.G1
	if eV == bS {
		bU = D
		bV = aQ
		bW = bS
		goto j
	}
	bT = eU
	goto bk
bl:
	aR = bT
	goto c
V:
	bY = base.B2i32(s == 0)
	if s == 0 {
		E = aS
		y = bY
		b3 = s
		goto Z
	}
	X = 0
	aV = bY
	aW = s
	goto f
X:
	U = 2
	b0 = base.B2i32(c != U)
	if c != U {
		X = U
		aV = b0
		aW = aT
		goto f
	}
	b1 = U
	b2 = b0
	goto Y
aa:
	V = b3
	b5 = y
	goto ab
ac:
	b6 = e9
	goto ad
ae:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(g == 4) != 0 {
		goto bm
	}
	b7 = V
bn:
	F = b7
	goto af
bm:
	m.StepsLeft = b - 1
	fc = Fn509(m, d, E)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		i = E
		j = y
		k = V
		l = d
		n = h
		o = c
		p = 4
		goto a
	}
	b7 = fc
	goto bn
ag:
	m.StepsLeft = b - 1
	ff = Fn608(m, F)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		i = E
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 5
		goto a
	}
	W = ff
	goto ah
ai:
	m.StepsLeft = b - 1
	fi = Fn538(m, Z, W, h)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		i = W
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 6
		goto a
	}
	aU = fi
	goto aj
ak:
	m.StepsLeft = b
	return aU
al:
	b8 = 1
	fm = m.G1
	if fm == 2 {
		goto bo
	}
	Y = X
	aY = b8
	aZ = b8
bp:
	fu = m.G1
	if fu == 2 {
		goto bq
	}
	a0 = 0
br:
	fB = m.G1
	b9 = 0
	if base.B2i32(fB == b9)|base.B2i32(a0 == b9) != 0 {
		goto bs
	}
	a1 = Y
bt:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(a0 == 1) != 0 {
		goto bu
	}
bv:
	fG = m.G1
	if fG == 0 {
		goto bw
	}
bx:
	fQ = m.G1
	if fQ == 1 {
		i = X
		j = aV
		k = aW
		l = d
		n = h
		o = c
		p = 7
		goto a
	}
	goto am
bo:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 12
	fq = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(aX)))
	fs = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	Y = fr
	aY = fs
	aZ = ft
	goto bp
k:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = cc
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cb
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = aZ
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 12
	goto bx
bq:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	a0 = fA
	goto br
bs:
	m.StepsLeft = b - 1
	fC = Fn10881(m, Y, aY, aZ)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		cb = Y
		cc = 0
		goto k
	}
	a1 = fC
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn5273(m, a1)
	a = m.M
	b = m.StepsLeft
	ca = 1
	fF = m.G1
	if fF == ca {
		cb = a1
		cc = ca
		goto k
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cd, ce, cf, cg, ch, q, ci, cj, ck, cl, cm, cn, co, e, f int32
	var Z, a3, u, G, aa, cp, cq, cr, cs, ct, cu, cv, g, cw, ab, cx int32
	var ac, cy, cz, a4, ad, a5, cA, cB, ae, a6, H, af, cC, a7, ag, cD int32
	var cE, cF, cG, cH, a8, cI, cJ, v, a9, cK, cL, cM, cN, cO, cP, cQ int32
	var ah, cR, ba, I, bb, cS, J, cT, bc, cU, cV, ai, cW, A, bd, cX int32
	var cY, aj, cZ, c0, be, c1, bf, c2, bg, bh, bi, c3, c4, c5, c6, c7 int32
	var c8, bj, c9, da, db, ak, dc, al, dd, bk, bl, bm, am, an, ao, bn int32
	var de, ap, aq, ar, df, dg, bo, bp, r, as, at, w, dh, di, au, av int32
	var dj, bq, br, K, aw, ax, ay, az, dk, bs, bt, dl, dm, dn, do, dp int32
	var aA, dq, dr, ds, L, aB, aC, dt, du, dv, dw, dx, dy, dz, aD, dA int32
	var bu, dB, dC, aE, dD, bv, dE, dF, bw, bx, dG, dH, dI, dJ, dK, dL int32
	var aF, dM, dN, dO, by, dP, dQ, aG, B, C, N, c, dR, O, dS, bz int32
	var dT, dU, dV, dW, dX, aH, dY, dZ, d0, P, aI, bA, d1, d2, d3, d4 int32
	var d5, d6, d7, bB, d8, d9, aJ, ea, bC, bD, eb, ec, bE, ed, ee, ef int32
	var eg, eh, ei, ej, aK, ek, el, em, bF, en, aL, eo, bG, bH, ep, bI int32
	var d, h, eq, er, bJ, aM, bK, es, et, Q, eu, ev, bL, R, s, ew int32
	var aN, ex, ey, ez, eA, eB, bM, eC, eD, x, bN, eE, eF, eG, eH, eI int32
	var eJ, eK, aO, eL, bO, S, bP, eM, T, eN, bQ, eO, eP, aP, eQ, D int32
	var bR, eR, eS, aQ, eT, eU, bS, eV, bT, eW, bU, bV, bW, eX, eY, eZ int32
	var e0, e1, e2, bX, e3, e4, e5, aR, e6, aS, e7, bY, bZ, aT, e8, U int32
	var b0, b1, b2, E, y, b3, e9, fa, b4, V, b5, b6, fb, fc, fd, b7 int32
	var F, fe, ff, fg, W, fh, fi, fj, aU, fk, X, aV, aW, fl, b8, fm int32
	var fn, fo, fp, fq, aX, fr, fs, ft, Y, aY, aZ, fu, fv, fw, fx, fy int32
	var fz, fA, a0, fB, b9, fC, fD, a1, fE, ca, fF, fG, cb, cc, fH, fI int32
	var fJ, fK, fL, fM, a2, fN, fO, fP, fQ, fR, i, j, k, l, n, o int32
	var p, fS, fT, fU, fV, fW, fX, t, fY, fZ, f0 int32
	z = 0
	cd = m.G1
	if cd == 2 {
		goto l
	}
	e = l0
	f = l1
	Z = l2
	a3 = z
	u = z
	G = z
	aa = z
m:
	cp = m.G1
	if cp == 2 {
		goto n
	}
	g = z
o:
	cw = m.G1
	if cw != 0 {
		goto p
	}
	ab = base.B2i32(e <= 0)
q:
	cx = m.G1
	if cx == 0 {
		goto r
	}
	H = ab
	af = aa
s:
	cC = m.G1
	a7 = 0
	if base.B2i32(cC == a7)|base.B2i32(g == a7) != 0 {
		goto t
	}
	al = af
u:
	dd = m.G1
	if dd == 0 {
		goto v
	}
	bl = H
	bm = u
w:
	am = bl
	an = bm
	ao = al
x:
	bn = 0
	de = m.G1
	if de == bn {
		r = am
		as = an
		at = ao
		w = bn
		goto y
	}
	ap = am
	aq = an
	ar = ao
d:
	df = m.G1
	if df != 0 {
		goto z
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	bo = dg
	bp = 1
A:
	r = ap
	as = bo
	at = ar
	w = bp
y:
	dh = m.G1
	if dh == 0 {
		goto B
	}
	bq = w
	br = G
C:
	K = bq
	aw = r
	ax = as
	ay = br
	az = at
D:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
F:
	dQ = m.G1
	if dQ == 0 {
		goto G
	}
	aG = K
	B = aw
	C = ax
	N = ay
	c = az
H:
	dR = m.G1
	if dR == 0 {
		goto I
	}
	O = N
J:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	aL = C
L:
	eo = m.G1
	if eo == 0 {
		d = aL
		h = O
		goto e
	}
	bG = aL
	bH = O
M:
	ep = m.G1
	if ep != 0 {
		goto N
	}
	bI = 4598323
O:
	d = bG
	h = bI
e:
	eq = m.G1
	if eq == 0 {
		goto P
	}
	Q = aG
Q:
	eu = m.G1
	if eu == 0 {
		goto R
	}
	R = Q
	s = B
S:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(g == 3) != 0 {
		goto T
	}
	aS = R
U:
	e7 = m.G1
	if e7 == 0 {
		goto V
	}
	bZ = aS
	aT = s
W:
	e8 = m.G1
	if e8 == 0 {
		goto X
	}
	b1 = bZ
	b2 = f
Y:
	E = b1
	y = b2
	b3 = aT
Z:
	e9 = m.G1
	fa = m.G1
	if fa != 0 {
		goto aa
	}
	b4 = 2
	V = b4
	b5 = base.B2i32(d == b4)
ab:
	if b5 != 0 {
		goto ac
	}
	b6 = 1
ad:
	if b6 != 0 {
		goto ae
	}
	F = V
af:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(g == 5) != 0 {
		goto ag
	}
	W = E
ah:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
	aU = W
aj:
	fk = m.G1
	if fk == 0 {
		goto ak
	}
	X = aU
	aV = y
	aW = F
f:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
am:
	fR = m.G1
	if fR == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 28
	ch = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(q)))
	cj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(q)+24))
	co = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = ci
	f = co
	Z = cj
	a3 = ck
	u = cl
	G = cm
	aa = cn
	goto m
a:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = p
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 28
	m.StepsLeft = b
	return 0
n:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	g = cv
	goto o
p:
	ab = a3
	goto q
r:
	if ab == 0 {
		goto ao
	}
	ae = 0
	if e < ae {
		K = e
		aw = ae
		ax = u
		ay = G
		az = aa
		goto D
	}
	a6 = 2
	am = ae
	an = a6
	ao = a6
	goto x
ap:
	H = cy
	af = ac
	goto s
ao:
	ac = 2
	cy = *(*int32)(unsafe.Add(a, uint32(e<<(uint(ac)%32)+f-4)))
	cz = m.G0
	a4 = 16
	ad = cz - a4
	m.G0 = ad
	m.StepsLeft = b - 1
	a5 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = a5
	cA = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	m.StepsLeft = b - 1
	cB = Fn10861(m, cA)
	a = m.M
	b = m.StepsLeft
	m.G0 = ad + a4
	if cB != 0 {
		goto ap
	}
	ap = e
	aq = u
	ar = ac
	goto d
t:
	ag = 0
	cD = m.G1
	if cD == 2 {
		goto aq
	}
	v = H
	a9 = ag
ar:
	cK = m.G1
	if cK == 2 {
		goto as
	}
	ah = ag
at:
	cR = m.G1
	if cR == 0 {
		goto au
	}
	I = a9
	bb = ag
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	J = I
ax:
	cT = m.G1
	bc = 0
	if base.B2i32(cT == bc)|base.B2i32(ah == bc) != 0 {
		goto ay
	}
	ai = v
az:
	cW = m.G1
	if cW == 0 {
		goto aA
	}
	A = ai
	bd = J
aB:
	cX = m.G1
	if cX == 0 {
		goto aC
	}
	aj = bd
aD:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(ah == 1) != 0 {
		goto aE
	}
	bf = A
aF:
	c2 = m.G1
	if c2 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dc = m.G1
	if dc == 1 {
		i = e
		j = f
		k = H
		l = u
		n = G
		o = af
		p = 0
		goto a
	}
	al = ak
	goto u
aq:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(a8)))
	cJ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	v = cI
	a9 = cJ
	goto ar
g:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = bi
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bg
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bh
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	ak = 0
	goto b
as:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ah = cQ
	goto at
au:
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	I = ba
	bb = ba & 32768
	goto av
aw:
	if bb != 0 {
		A = v
		bd = I
		goto aB
	}
	J = int32(uint32(I)>>16) & 15
	goto ax
ay:
	m.StepsLeft = b - 1
	cU = Fn6033(m, v, J)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		bg = v
		bh = J
		bi = 0
		goto g
	}
	ai = cU
	goto az
aA:
	ak = ai
	goto b
aC:
	cY = *(*int32)(unsafe.Add(a, uint32(A+28)))
	aj = cY
	goto aD
aE:
	m.StepsLeft = b - 1
	c0 = Fn6033(m, A, aj)
	a = m.M
	b = m.StepsLeft
	be = 1
	c1 = m.G1
	if c1 == be {
		bg = A
		bh = aj
		bi = be
		goto g
	}
	bf = c0
	goto aF
aG:
	ak = bf
	goto b
v:
	bk = e - 1
	if bk != 0 {
		ap = bk
		aq = u
		ar = al
		goto d
	}
	bl = 0
	bm = 2
	goto w
z:
	bo = aq
	bp = e
	goto A
B:
	if uint32(r) <= uint32(w) {
		goto aH
	}
	di = *(*int32)(unsafe.Add(a, uint32(f+w<<2)))
	au = di
	av = w + 1
aI:
	dj = base.B2i32(av == r)
	if av == r {
		aG = dj
		B = r
		C = as
		N = au
		c = at
		goto H
	}
	bq = r
	br = au
	goto C
aH:
	au = 2
	av = w
	goto aI
E:
	bs = 0
	bt = 2
	dl = m.G1
	if dl == bt {
		goto aJ
	}
	L = K
	aB = bs
	aC = bt
aK:
	dt = m.G1
	if dt == 2 {
		goto aL
	}
	aD = bs
aM:
	dA = m.G1
	bu = 0
	if base.B2i32(dA == bu)|base.B2i32(aD == bu) != 0 {
		goto aN
	}
	aE = L
aO:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(aD == 1) != 0 {
		goto aP
	}
aQ:
	dF = m.G1
	if dF == 0 {
		goto aR
	}
aS:
	by = 1
	dP = m.G1
	if dP == by {
		i = K
		j = f
		k = aw
		l = ax
		n = ay
		o = az
		p = by
		goto a
	}
	goto F
aJ:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	dr = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	L = dq
	aB = dr
	aC = ds
	goto aK
h:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bx
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bw
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aC
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	goto aS
aL:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aD = dz
	goto aM
aN:
	m.StepsLeft = b - 1
	dB = Fn10881(m, L, aB, aC)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		bw = L
		bx = 0
		goto h
	}
	aE = dB
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5273(m, aE)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dE = m.G1
	if dE == bv {
		bw = aE
		bx = bv
		goto h
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	switch B {
	case 0:
	case 1:
		bG = C
		bH = N
		goto M
	default:
		d = C
		h = N
		goto e
	}
	O = 4598323
	goto J
K:
	bz = 0
	dT = m.G1
	if dT == 2 {
		goto aT
	}
	P = 25307614
	aI = 30
	bA = bz
aU:
	d1 = m.G1
	if d1 == 2 {
		goto aV
	}
	bB = bz
aW:
	d8 = m.G1
	if d8 == 0 {
		goto aX
	}
	aJ = bA
aY:
	ea = m.G1
	bC = 0
	if base.B2i32(ea == bC)|base.B2i32(bB == bC) != 0 {
		goto aZ
	}
	bE = P
a0:
	ed = m.G1
	if ed == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	en = m.G1
	if en == 1 {
		i = aG
		j = f
		k = B
		l = C
		n = O
		o = c
		p = 2
		goto a
	}
	aL = bF
	goto L
aT:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 12
	dX = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(aH)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	P = dY
	aI = dZ
	bA = d0
	goto aU
a2:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bD
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = P
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aJ
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	bF = 0
	goto i
aV:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bB = d7
	goto aW
aX:
	d9 = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = d9
	goto aY
aZ:
	bD = 0
	m.StepsLeft = b - 1
	eb = Fn9585(m, aJ, P, aI, bD)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto a2
	}
	bE = eb
	goto a0
a1:
	bF = bE
	goto i
N:
	bI = bH
	goto O
P:
	er = m.G0
	bJ = 16
	aM = er - bJ
	m.G0 = aM
	m.StepsLeft = b - 1
	bK = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bK
	es = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	m.StepsLeft = b - 1
	et = Fn10861(m, es)
	a = m.M
	b = m.StepsLeft
	m.G0 = aM + bJ
	Q = base.B2i32(et == 0)
	goto Q
R:
	if Q != 0 {
		bZ = Q
		aT = B
		goto W
	}
	ev = base.B2i32(c == 2)
	if c == 2 {
		goto a3
	}
	bL = c
a4:
	R = bL
	s = ev
	goto S
a3:
	bL = d
	goto a4
T:
	aN = 0
	ex = m.G1
	if ex == 2 {
		goto a5
	}
	x = R
	bN = aN
a6:
	eE = m.G1
	if eE == 2 {
		goto a7
	}
	aO = aN
a8:
	eL = m.G1
	if eL == 0 {
		goto a9
	}
	S = bN
	bP = aN
ba:
	eM = m.G1
	if eM == 0 {
		goto bb
	}
	T = S
bc:
	eN = m.G1
	bQ = 0
	if base.B2i32(eN == bQ)|base.B2i32(aO == bQ) != 0 {
		goto bd
	}
	aP = x
be:
	eQ = m.G1
	if eQ == 0 {
		goto bf
	}
	D = aP
	bR = T
bg:
	eR = m.G1
	if eR == 0 {
		goto bh
	}
	aQ = bR
bi:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(aO == 1) != 0 {
		goto bj
	}
	bT = D
bk:
	eW = m.G1
	if eW == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e6 = m.G1
	if e6 == 1 {
		i = R
		j = f
		k = s
		l = d
		n = h
		o = c
		p = 3
		goto a
	}
	aS = aR
	goto U
a5:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 8
	eB = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(bM)))
	eD = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	x = eC
	bN = eD
	goto a6
j:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bW
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bU
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bV
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 8
	aR = 0
	goto c
a7:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aO = eK
	goto a8
a9:
	bO = *(*int32)(unsafe.Add(a, uint32(x)))
	S = bO
	bP = bO & 32768
	goto ba
bb:
	if bP != 0 {
		D = x
		bR = S
		goto bg
	}
	T = int32(uint32(S)>>16) & 15
	goto bc
bd:
	m.StepsLeft = b - 1
	eO = Fn6033(m, x, T)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		bU = x
		bV = T
		bW = 0
		goto j
	}
	aP = eO
	goto be
bf:
	aR = aP
	goto c
bh:
	eS = *(*int32)(unsafe.Add(a, uint32(D+28)))
	aQ = eS
	goto bi
bj:
	m.StepsLeft = b - 1
	eU = Fn6033(m, D, aQ)
	a = m.M
	b = m.StepsLeft
	bS = 1
	eV = m.G1
	if eV == bS {
		bU = D
		bV = aQ
		bW = bS
		goto j
	}
	bT = eU
	goto bk
bl:
	aR = bT
	goto c
V:
	bY = base.B2i32(s == 0)
	if s == 0 {
		E = aS
		y = bY
		b3 = s
		goto Z
	}
	X = 0
	aV = bY
	aW = s
	goto f
X:
	U = 2
	b0 = base.B2i32(c != U)
	if c != U {
		X = U
		aV = b0
		aW = aT
		goto f
	}
	b1 = U
	b2 = b0
	goto Y
aa:
	V = b3
	b5 = y
	goto ab
ac:
	b6 = e9
	goto ad
ae:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(g == 4) != 0 {
		goto bm
	}
	b7 = V
bn:
	F = b7
	goto af
bm:
	m.StepsLeft = b - 1
	fc = Fn509(m, d, E)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		i = E
		j = y
		k = V
		l = d
		n = h
		o = c
		p = 4
		goto a
	}
	b7 = fc
	goto bn
ag:
	m.StepsLeft = b - 1
	ff = Fn611(m, F)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		i = E
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 5
		goto a
	}
	W = ff
	goto ah
ai:
	m.StepsLeft = b - 1
	fi = Fn538(m, Z, W, h)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		i = W
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 6
		goto a
	}
	aU = fi
	goto aj
ak:
	m.StepsLeft = b
	return aU
al:
	b8 = 1
	fm = m.G1
	if fm == 2 {
		goto bo
	}
	Y = X
	aY = b8
	aZ = b8
bp:
	fu = m.G1
	if fu == 2 {
		goto bq
	}
	a0 = 0
br:
	fB = m.G1
	b9 = 0
	if base.B2i32(fB == b9)|base.B2i32(a0 == b9) != 0 {
		goto bs
	}
	a1 = Y
bt:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(a0 == 1) != 0 {
		goto bu
	}
bv:
	fG = m.G1
	if fG == 0 {
		goto bw
	}
bx:
	fQ = m.G1
	if fQ == 1 {
		i = X
		j = aV
		k = aW
		l = d
		n = h
		o = c
		p = 7
		goto a
	}
	goto am
bo:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 12
	fq = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(aX)))
	fs = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	Y = fr
	aY = fs
	aZ = ft
	goto bp
k:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = cc
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cb
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = aZ
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 12
	goto bx
bq:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	a0 = fA
	goto br
bs:
	m.StepsLeft = b - 1
	fC = Fn10881(m, Y, aY, aZ)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		cb = Y
		cc = 0
		goto k
	}
	a1 = fC
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn5273(m, a1)
	a = m.M
	b = m.StepsLeft
	ca = 1
	fF = m.G1
	if fF == ca {
		cb = a1
		cc = ca
		goto k
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cd, ce, cf, cg, ch, q, ci, cj, ck, cl, cm, cn, co, e, f int32
	var Z, a3, u, G, aa, cp, cq, cr, cs, ct, cu, cv, g, cw, ab, cx int32
	var ac, cy, cz, a4, ad, a5, cA, cB, ae, a6, H, af, cC, a7, ag, cD int32
	var cE, cF, cG, cH, a8, cI, cJ, v, a9, cK, cL, cM, cN, cO, cP, cQ int32
	var ah, cR, ba, I, bb, cS, J, cT, bc, cU, cV, ai, cW, A, bd, cX int32
	var cY, aj, cZ, c0, be, c1, bf, c2, bg, bh, bi, c3, c4, c5, c6, c7 int32
	var c8, bj, c9, da, db, ak, dc, al, dd, bk, bl, bm, am, an, ao, bn int32
	var de, ap, aq, ar, df, dg, bo, bp, r, as, at, w, dh, di, au, av int32
	var dj, bq, br, K, aw, ax, ay, az, dk, bs, bt, dl, dm, dn, do, dp int32
	var aA, dq, dr, ds, L, aB, aC, dt, du, dv, dw, dx, dy, dz, aD, dA int32
	var bu, dB, dC, aE, dD, bv, dE, dF, bw, bx, dG, dH, dI, dJ, dK, dL int32
	var aF, dM, dN, dO, by, dP, dQ, aG, B, C, N, c, dR, O, dS, bz int32
	var dT, dU, dV, dW, dX, aH, dY, dZ, d0, P, aI, bA, d1, d2, d3, d4 int32
	var d5, d6, d7, bB, d8, d9, aJ, ea, bC, bD, eb, ec, bE, ed, ee, ef int32
	var eg, eh, ei, ej, aK, ek, el, em, bF, en, aL, eo, bG, bH, ep, bI int32
	var d, h, eq, er, bJ, aM, bK, es, et, Q, eu, ev, bL, R, s, ew int32
	var aN, ex, ey, ez, eA, eB, bM, eC, eD, x, bN, eE, eF, eG, eH, eI int32
	var eJ, eK, aO, eL, bO, S, bP, eM, T, eN, bQ, eO, eP, aP, eQ, D int32
	var bR, eR, eS, aQ, eT, eU, bS, eV, bT, eW, bU, bV, bW, eX, eY, eZ int32
	var e0, e1, e2, bX, e3, e4, e5, aR, e6, aS, e7, bY, bZ, aT, e8, U int32
	var b0, b1, b2, E, y, b3, e9, fa, b4, V, b5, b6, fb, fc, fd, b7 int32
	var F, fe, ff, fg, W, fh, fi, fj, aU, fk, X, aV, aW, fl, b8, fm int32
	var fn, fo, fp, fq, aX, fr, fs, ft, Y, aY, aZ, fu, fv, fw, fx, fy int32
	var fz, fA, a0, fB, b9, fC, fD, a1, fE, ca, fF, fG, cb, cc, fH, fI int32
	var fJ, fK, fL, fM, a2, fN, fO, fP, fQ, fR, i, j, k, l, n, o int32
	var p, fS, fT, fU, fV, fW, fX, t, fY, fZ, f0 int32
	z = 0
	cd = m.G1
	if cd == 2 {
		goto l
	}
	e = l0
	f = l1
	Z = l2
	a3 = z
	u = z
	G = z
	aa = z
m:
	cp = m.G1
	if cp == 2 {
		goto n
	}
	g = z
o:
	cw = m.G1
	if cw != 0 {
		goto p
	}
	ab = base.B2i32(e <= 0)
q:
	cx = m.G1
	if cx == 0 {
		goto r
	}
	H = ab
	af = aa
s:
	cC = m.G1
	a7 = 0
	if base.B2i32(cC == a7)|base.B2i32(g == a7) != 0 {
		goto t
	}
	al = af
u:
	dd = m.G1
	if dd == 0 {
		goto v
	}
	bl = H
	bm = u
w:
	am = bl
	an = bm
	ao = al
x:
	bn = 0
	de = m.G1
	if de == bn {
		r = am
		as = an
		at = ao
		w = bn
		goto y
	}
	ap = am
	aq = an
	ar = ao
d:
	df = m.G1
	if df != 0 {
		goto z
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	bo = dg
	bp = 1
A:
	r = ap
	as = bo
	at = ar
	w = bp
y:
	dh = m.G1
	if dh == 0 {
		goto B
	}
	bq = w
	br = G
C:
	K = bq
	aw = r
	ax = as
	ay = br
	az = at
D:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
F:
	dQ = m.G1
	if dQ == 0 {
		goto G
	}
	aG = K
	B = aw
	C = ax
	N = ay
	c = az
H:
	dR = m.G1
	if dR == 0 {
		goto I
	}
	O = N
J:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	aL = C
L:
	eo = m.G1
	if eo == 0 {
		d = aL
		h = O
		goto e
	}
	bG = aL
	bH = O
M:
	ep = m.G1
	if ep != 0 {
		goto N
	}
	bI = 4598323
O:
	d = bG
	h = bI
e:
	eq = m.G1
	if eq == 0 {
		goto P
	}
	Q = aG
Q:
	eu = m.G1
	if eu == 0 {
		goto R
	}
	R = Q
	s = B
S:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(g == 3) != 0 {
		goto T
	}
	aS = R
U:
	e7 = m.G1
	if e7 == 0 {
		goto V
	}
	bZ = aS
	aT = s
W:
	e8 = m.G1
	if e8 == 0 {
		goto X
	}
	b1 = bZ
	b2 = f
Y:
	E = b1
	y = b2
	b3 = aT
Z:
	e9 = m.G1
	fa = m.G1
	if fa != 0 {
		goto aa
	}
	b4 = 2
	V = b4
	b5 = base.B2i32(d == b4)
ab:
	if b5 != 0 {
		goto ac
	}
	b6 = 1
ad:
	if b6 != 0 {
		goto ae
	}
	F = V
af:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(g == 5) != 0 {
		goto ag
	}
	W = E
ah:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
	aU = W
aj:
	fk = m.G1
	if fk == 0 {
		goto ak
	}
	X = aU
	aV = y
	aW = F
f:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
am:
	fR = m.G1
	if fR == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 28
	ch = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(q)))
	cj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(q)+24))
	co = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = ci
	f = co
	Z = cj
	a3 = ck
	u = cl
	G = cm
	aa = cn
	goto m
a:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = p
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 28
	m.StepsLeft = b
	return 0
n:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	g = cv
	goto o
p:
	ab = a3
	goto q
r:
	if ab == 0 {
		goto ao
	}
	ae = 0
	if e < ae {
		K = e
		aw = ae
		ax = u
		ay = G
		az = aa
		goto D
	}
	a6 = 2
	am = ae
	an = a6
	ao = a6
	goto x
ap:
	H = cy
	af = ac
	goto s
ao:
	ac = 2
	cy = *(*int32)(unsafe.Add(a, uint32(e<<(uint(ac)%32)+f-4)))
	cz = m.G0
	a4 = 16
	ad = cz - a4
	m.G0 = ad
	m.StepsLeft = b - 1
	a5 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = a5
	cA = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	m.StepsLeft = b - 1
	cB = Fn10861(m, cA)
	a = m.M
	b = m.StepsLeft
	m.G0 = ad + a4
	if cB != 0 {
		goto ap
	}
	ap = e
	aq = u
	ar = ac
	goto d
t:
	ag = 0
	cD = m.G1
	if cD == 2 {
		goto aq
	}
	v = H
	a9 = ag
ar:
	cK = m.G1
	if cK == 2 {
		goto as
	}
	ah = ag
at:
	cR = m.G1
	if cR == 0 {
		goto au
	}
	I = a9
	bb = ag
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	J = I
ax:
	cT = m.G1
	bc = 0
	if base.B2i32(cT == bc)|base.B2i32(ah == bc) != 0 {
		goto ay
	}
	ai = v
az:
	cW = m.G1
	if cW == 0 {
		goto aA
	}
	A = ai
	bd = J
aB:
	cX = m.G1
	if cX == 0 {
		goto aC
	}
	aj = bd
aD:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(ah == 1) != 0 {
		goto aE
	}
	bf = A
aF:
	c2 = m.G1
	if c2 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dc = m.G1
	if dc == 1 {
		i = e
		j = f
		k = H
		l = u
		n = G
		o = af
		p = 0
		goto a
	}
	al = ak
	goto u
aq:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(a8)))
	cJ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	v = cI
	a9 = cJ
	goto ar
g:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = bi
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bg
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bh
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	ak = 0
	goto b
as:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ah = cQ
	goto at
au:
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	I = ba
	bb = ba & 32768
	goto av
aw:
	if bb != 0 {
		A = v
		bd = I
		goto aB
	}
	J = int32(uint32(I)>>16) & 15
	goto ax
ay:
	m.StepsLeft = b - 1
	cU = Fn6033(m, v, J)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		bg = v
		bh = J
		bi = 0
		goto g
	}
	ai = cU
	goto az
aA:
	ak = ai
	goto b
aC:
	cY = *(*int32)(unsafe.Add(a, uint32(A+28)))
	aj = cY
	goto aD
aE:
	m.StepsLeft = b - 1
	c0 = Fn6033(m, A, aj)
	a = m.M
	b = m.StepsLeft
	be = 1
	c1 = m.G1
	if c1 == be {
		bg = A
		bh = aj
		bi = be
		goto g
	}
	bf = c0
	goto aF
aG:
	ak = bf
	goto b
v:
	bk = e - 1
	if bk != 0 {
		ap = bk
		aq = u
		ar = al
		goto d
	}
	bl = 0
	bm = 2
	goto w
z:
	bo = aq
	bp = e
	goto A
B:
	if uint32(r) <= uint32(w) {
		goto aH
	}
	di = *(*int32)(unsafe.Add(a, uint32(f+w<<2)))
	au = di
	av = w + 1
aI:
	dj = base.B2i32(av == r)
	if av == r {
		aG = dj
		B = r
		C = as
		N = au
		c = at
		goto H
	}
	bq = r
	br = au
	goto C
aH:
	au = 2
	av = w
	goto aI
E:
	bs = 0
	bt = 2
	dl = m.G1
	if dl == bt {
		goto aJ
	}
	L = K
	aB = bs
	aC = bt
aK:
	dt = m.G1
	if dt == 2 {
		goto aL
	}
	aD = bs
aM:
	dA = m.G1
	bu = 0
	if base.B2i32(dA == bu)|base.B2i32(aD == bu) != 0 {
		goto aN
	}
	aE = L
aO:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(aD == 1) != 0 {
		goto aP
	}
aQ:
	dF = m.G1
	if dF == 0 {
		goto aR
	}
aS:
	by = 1
	dP = m.G1
	if dP == by {
		i = K
		j = f
		k = aw
		l = ax
		n = ay
		o = az
		p = by
		goto a
	}
	goto F
aJ:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	dr = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	L = dq
	aB = dr
	aC = ds
	goto aK
h:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bx
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bw
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aC
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	goto aS
aL:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aD = dz
	goto aM
aN:
	m.StepsLeft = b - 1
	dB = Fn10881(m, L, aB, aC)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		bw = L
		bx = 0
		goto h
	}
	aE = dB
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5273(m, aE)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dE = m.G1
	if dE == bv {
		bw = aE
		bx = bv
		goto h
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	switch B {
	case 0:
	case 1:
		bG = C
		bH = N
		goto M
	default:
		d = C
		h = N
		goto e
	}
	O = 4598323
	goto J
K:
	bz = 0
	dT = m.G1
	if dT == 2 {
		goto aT
	}
	P = 25342075
	aI = 26
	bA = bz
aU:
	d1 = m.G1
	if d1 == 2 {
		goto aV
	}
	bB = bz
aW:
	d8 = m.G1
	if d8 == 0 {
		goto aX
	}
	aJ = bA
aY:
	ea = m.G1
	bC = 0
	if base.B2i32(ea == bC)|base.B2i32(bB == bC) != 0 {
		goto aZ
	}
	bE = P
a0:
	ed = m.G1
	if ed == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	en = m.G1
	if en == 1 {
		i = aG
		j = f
		k = B
		l = C
		n = O
		o = c
		p = 2
		goto a
	}
	aL = bF
	goto L
aT:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 12
	dX = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(aH)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	P = dY
	aI = dZ
	bA = d0
	goto aU
a2:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bD
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = P
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aJ
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	bF = 0
	goto i
aV:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bB = d7
	goto aW
aX:
	d9 = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = d9
	goto aY
aZ:
	bD = 0
	m.StepsLeft = b - 1
	eb = Fn9585(m, aJ, P, aI, bD)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto a2
	}
	bE = eb
	goto a0
a1:
	bF = bE
	goto i
N:
	bI = bH
	goto O
P:
	er = m.G0
	bJ = 16
	aM = er - bJ
	m.G0 = aM
	m.StepsLeft = b - 1
	bK = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bK
	es = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	m.StepsLeft = b - 1
	et = Fn10861(m, es)
	a = m.M
	b = m.StepsLeft
	m.G0 = aM + bJ
	Q = base.B2i32(et == 0)
	goto Q
R:
	if Q != 0 {
		bZ = Q
		aT = B
		goto W
	}
	ev = base.B2i32(c == 2)
	if c == 2 {
		goto a3
	}
	bL = c
a4:
	R = bL
	s = ev
	goto S
a3:
	bL = d
	goto a4
T:
	aN = 0
	ex = m.G1
	if ex == 2 {
		goto a5
	}
	x = R
	bN = aN
a6:
	eE = m.G1
	if eE == 2 {
		goto a7
	}
	aO = aN
a8:
	eL = m.G1
	if eL == 0 {
		goto a9
	}
	S = bN
	bP = aN
ba:
	eM = m.G1
	if eM == 0 {
		goto bb
	}
	T = S
bc:
	eN = m.G1
	bQ = 0
	if base.B2i32(eN == bQ)|base.B2i32(aO == bQ) != 0 {
		goto bd
	}
	aP = x
be:
	eQ = m.G1
	if eQ == 0 {
		goto bf
	}
	D = aP
	bR = T
bg:
	eR = m.G1
	if eR == 0 {
		goto bh
	}
	aQ = bR
bi:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(aO == 1) != 0 {
		goto bj
	}
	bT = D
bk:
	eW = m.G1
	if eW == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e6 = m.G1
	if e6 == 1 {
		i = R
		j = f
		k = s
		l = d
		n = h
		o = c
		p = 3
		goto a
	}
	aS = aR
	goto U
a5:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 8
	eB = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(bM)))
	eD = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	x = eC
	bN = eD
	goto a6
j:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bW
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bU
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bV
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 8
	aR = 0
	goto c
a7:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aO = eK
	goto a8
a9:
	bO = *(*int32)(unsafe.Add(a, uint32(x)))
	S = bO
	bP = bO & 32768
	goto ba
bb:
	if bP != 0 {
		D = x
		bR = S
		goto bg
	}
	T = int32(uint32(S)>>16) & 15
	goto bc
bd:
	m.StepsLeft = b - 1
	eO = Fn6033(m, x, T)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		bU = x
		bV = T
		bW = 0
		goto j
	}
	aP = eO
	goto be
bf:
	aR = aP
	goto c
bh:
	eS = *(*int32)(unsafe.Add(a, uint32(D+28)))
	aQ = eS
	goto bi
bj:
	m.StepsLeft = b - 1
	eU = Fn6033(m, D, aQ)
	a = m.M
	b = m.StepsLeft
	bS = 1
	eV = m.G1
	if eV == bS {
		bU = D
		bV = aQ
		bW = bS
		goto j
	}
	bT = eU
	goto bk
bl:
	aR = bT
	goto c
V:
	bY = base.B2i32(s == 0)
	if s == 0 {
		E = aS
		y = bY
		b3 = s
		goto Z
	}
	X = 0
	aV = bY
	aW = s
	goto f
X:
	U = 2
	b0 = base.B2i32(c != U)
	if c != U {
		X = U
		aV = b0
		aW = aT
		goto f
	}
	b1 = U
	b2 = b0
	goto Y
aa:
	V = b3
	b5 = y
	goto ab
ac:
	b6 = e9
	goto ad
ae:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(g == 4) != 0 {
		goto bm
	}
	b7 = V
bn:
	F = b7
	goto af
bm:
	m.StepsLeft = b - 1
	fc = Fn509(m, d, E)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		i = E
		j = y
		k = V
		l = d
		n = h
		o = c
		p = 4
		goto a
	}
	b7 = fc
	goto bn
ag:
	m.StepsLeft = b - 1
	ff = Fn612(m, F)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		i = E
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 5
		goto a
	}
	W = ff
	goto ah
ai:
	m.StepsLeft = b - 1
	fi = Fn538(m, Z, W, h)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		i = W
		j = y
		k = F
		l = d
		n = h
		o = c
		p = 6
		goto a
	}
	aU = fi
	goto aj
ak:
	m.StepsLeft = b
	return aU
al:
	b8 = 1
	fm = m.G1
	if fm == 2 {
		goto bo
	}
	Y = X
	aY = b8
	aZ = b8
bp:
	fu = m.G1
	if fu == 2 {
		goto bq
	}
	a0 = 0
br:
	fB = m.G1
	b9 = 0
	if base.B2i32(fB == b9)|base.B2i32(a0 == b9) != 0 {
		goto bs
	}
	a1 = Y
bt:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(a0 == 1) != 0 {
		goto bu
	}
bv:
	fG = m.G1
	if fG == 0 {
		goto bw
	}
bx:
	fQ = m.G1
	if fQ == 1 {
		i = X
		j = aV
		k = aW
		l = d
		n = h
		o = c
		p = 7
		goto a
	}
	goto am
bo:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 12
	fq = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(aX)))
	fs = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	Y = fr
	aY = fs
	aZ = ft
	goto bp
k:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = cc
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cb
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = aZ
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 12
	goto bx
bq:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	a0 = fA
	goto br
bs:
	m.StepsLeft = b - 1
	fC = Fn10881(m, Y, aY, aZ)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		cb = Y
		cc = 0
		goto k
	}
	a1 = fC
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn5273(m, a1)
	a = m.M
	b = m.StepsLeft
	ca = 1
	fF = m.G1
	if fF == ca {
		cb = a1
		cc = ca
		goto k
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn642(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bX, bY, bZ, b0, b1, r, b2, b3, b4, b5, b6, b7, d, aV, aW int32
	var x, y, z, b8, b9, ca, cb, cc, cd, ce, f, cf, cg, aX, c, E int32
	var ch, T, aY, aZ, aq, s, U, ci, F, a0, ar, as, at, cj, a1, ck int32
	var cl, a2, A, cm, a3, cn, V, W, a4, X, g, Y, co, au, cp, cq int32
	var cr, cs, ct, G, cu, cv, cw, cx, H, e, a5, a6, cy, cz, cA, cB int32
	var cC, cD, cE, Z, cF, cG, a7, cH, aa, B, cI, a8, a9, cJ, cK, ab int32
	var cL, cM, I, cN, cO, ba, cP, ac, cQ, bb, bc, bd, cR, cS, be, bf int32
	var cT, av, cU, cV, aw, ax, ay, cW, cX, cY, cZ, c0, c1, J, c2, c3 int32
	var c4, bg, c5, c6, C, c7, ad, ae, c8, c9, da, db, dc, K, t, u int32
	var dd, az, de, df, dg, dh, di, af, dj, dk, dl, dm, ag, aA, bh, bi int32
	var dn, do, dp, dq, dr, ds, dt, bj, du, dv, dw, aB, aC, dx, bk, dy int32
	var dz, bl, dA, dB, dC, dD, dE, dF, dG, ah, dH, dI, dJ, bm, dK, D int32
	var dL, aD, dM, dN, dO, dP, dQ, ai, dR, dS, dT, dU, aj, aE, bn, bo int32
	var dV, dW, dX, dY, dZ, d0, d1, bp, d2, d3, d4, aF, aG, d5, bq, d6 int32
	var d7, br, d8, d9, ea, eb, ec, ed, ee, ak, ef, eg, eh, bs, ei, L int32
	var ej, ek, el, em, en, bt, eo, ep, eq, er, es, bu, et, eu, al, bv int32
	var ev, ew, ex, ey, ez, eA, eB, bw, eC, eD, am, an, eE, bx, eF, eG int32
	var by, eH, eI, eJ, eK, eL, eM, eN, bz, eO, eP, eQ, bA, eR, bB, bC int32
	var bD, bE, aH, eS, N, O, P, Q, R, eT, bF, eU, eV, eW, eX, eY int32
	var bG, eZ, e0, aI, bH, e1, e2, e3, e4, e5, e6, e7, bI, e8, e9, aJ int32
	var fa, aK, aL, fb, bJ, fc, fd, fe, ff, fg, fh, fi, fj, bK, fk, fl int32
	var fm, fn, fo, ao, aM, aN, aO, aP, fp, fq, fr, bL, bM, bN, bO, bP int32
	var fs, bQ, ft, fu, fv, fw, fx, fy, fz, bR, fA, fB, fC, fD, fE, fF int32
	var fG, bS, fH, fI, aQ, fJ, bT, bU, fK, fL, fM, fN, fO, fP, fQ, bV int32
	var fR, fS, fT, fU, fV, fW, fX, h, i, j, k, l, n, fY, fZ, f0 int32
	var f1, f2, f3, v, f4, f5, f6 int32
	var f7, p, f8, aR, f9, ga, ap, gb, aS, aT, q, gc, gd, S, aU, bW int64
	var o int64
	_ = el
	w = 0
	bX = m.G1
	if bX == 2 {
		goto h
	}
	d = l0
	aV = w
	aW = w
	x = w
	y = w
	z = w
	p = 0
i:
	b8 = m.G1
	if b8 == 2 {
		goto j
	}
	f = w
k:
	cf = m.G1
	if cf == 0 {
		goto l
	}
	c = aV
	E = aW
m:
	ch = m.G1
	if ch == 0 {
		goto n
	}
	aq = E
	s = x
	U = y
o:
	ci = m.G1
	if ci == 0 {
		goto p
	}
	as = aq
	at = z
q:
	cj = m.G1
	a1 = 0
	if base.B2i32(cj == a1)|base.B2i32(f == a1) != 0 {
		goto r
	}
s:
	cl = m.G1
	if cl == 0 {
		goto t
	}
	a2 = as
	A = at
u:
	cm = m.G1
	if cm == 0 {
		goto v
	}
	X = d
	g = a2
	Y = U
w:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	c6 = m.G1
	if c6 == 0 {
		goto z
	}
	C = X
	q = p
A:
	c7 = m.G1
	if c7 == 0 {
		goto B
	}
	ad = s
	ae = Y
C:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
E:
	da = m.G1
	if da == 0 {
		goto F
	}
	K = ad
	t = ae
	u = A
G:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	D = C
I:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
	L = K
K:
	ej = m.G1
	if ej == 0 {
		goto L
	}
M:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
O:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(f == 6) != 0 {
		goto P
	}
	bB = D
Q:
	bC = L
	bD = t
	bE = u
	aH = bB
R:
	eS = m.G1
	if eS == 0 {
		goto S
	}
	N = aH
	O = g
	P = bC
	Q = bD
	R = bE
	S = q
c:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(f == 7) != 0 {
		goto T
	}
U:
	fo = m.G1
	if fo == 0 {
		goto V
	}
	ao = N
	aM = O
	aN = P
	aO = Q
	aP = R
	aU = S
W:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(f == 8) != 0 {
		goto X
	}
Y:
	fr = m.G1
	if fr == 0 {
		goto Z
	}
	bL = ao
	bM = aM
	bN = aN
	bO = aO
	bP = aP
	bW = aU
aa:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(f == 9) != 0 {
		goto ab
	}
ac:
	fX = m.G1
	if fX == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 32
	b1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	f7 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = b2
	aV = b7
	aW = b3
	x = b6
	y = b4
	z = b5
	p = f7
	goto i
a:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = n
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = l
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = o
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 32
	m.StepsLeft = b
	return 0
j:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	f = ce
	goto k
l:
	cg = m.G0
	aX = cg - 32
	m.G0 = aX
	c = aX
	E = base.B2i32(d == 0)
	goto m
n:
	if E != 0 {
		N = d
		O = E
		P = x
		Q = y
		R = z
		S = p
		goto c
	}
	if d&3 != 0 {
		N = d
		O = E
		P = x
		Q = y
		R = z
		S = p
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T&2048 != 0 {
		N = d
		O = T
		P = x
		Q = y
		R = z
		S = p
		goto c
	}
	if T&31 != 12 {
		ao = d
		aM = T
		aN = x
		aO = y
		aP = z
		aU = p
		goto W
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = aY & -2
	aq = aZ
	s = aY
	U = aZ
	goto o
p:
	F = aq
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = base.B2i32(F == 25615284)
	if F == 25615284 {
		a2 = F
		A = a0
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if ar != 0 {
		F = ar
		goto ae
	}
	as = ar
	at = a0
	goto q
r:
	m.StepsLeft = b - 1
	Fn5139(m, U, 25615284)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		h = d
		i = as
		j = s
		k = U
		l = at
		o = p
		n = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a3 = d + 20
	if s&1 == 0 {
		goto af
	}
	V = a3
ag:
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a4 = base.B2i32(W == 0)
	if W == 0 {
		bL = V
		bM = W
		bN = s
		bO = a4
		bP = A
		bW = p
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = -1
	X = c + 16
	g = W
	Y = a4
	goto w
af:
	cn = *(*int32)(unsafe.Add(a, uint32(a3)))
	V = cn
	goto ag
x:
	au = 0
	cp = m.G1
	if cp == 2 {
		goto ah
	}
	H = X
	e = g
	a5 = au
	a6 = au
	aR = 0
ai:
	cy = m.G1
	if cy == 2 {
		goto aj
	}
	Z = au
ak:
	cF = m.G1
	if cF == 0 {
		goto al
	}
	aa = a5
	B = a6
am:
	cI = m.G1
	a8 = 0
	if base.B2i32(cI == a8)|base.B2i32(Z == a8) != 0 {
		goto an
	}
	ap = aR
ao:
	cK = m.G1
	if cK != 0 {
		goto ap
	}
	ab = base.B2i32(ap < 0)
aq:
	cL = m.G1
	if cL == 0 {
		goto ar
	}
	I = ab
as:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(Z == 1) != 0 {
		goto at
	}
	ac = B
au:
	cQ = m.G1
	bb = 0
	if base.B2i32(cQ == bb)&base.B2i32(bb <= ac) != 0 {
		be = I
		bf = ac
		goto av
	}
	bc = I
	bd = ac
aw:
	cR = m.G1
	if cR == 0 {
		goto ax
	}
	be = bc
	bf = bd
av:
	cT = m.G1
	if cT == 0 {
		goto ay
	}
az:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(Z == 2) != 0 {
		goto aA
	}
b:
	bg = 1
	c5 = m.G1
	if c5 == bg {
		h = X
		i = g
		j = s
		k = Y
		l = A
		o = p
		n = bg
		goto a
	}
	goto y
ah:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 24
	ct = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(G)))
	cv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(G)+12))
	f8 = *(*int64)(unsafe.Add(a, uint32(G)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = cu
	e = cx
	a5 = cv
	a6 = cw
	aR = f8
	goto ai
d:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = ay
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(J))) = H
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ax
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = aS
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 24
	goto b
aj:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	Z = cE
	goto ak
al:
	if e != 0 {
		a7 = e + 44
		base.MemoryFill(m, a7, int32(0), int32(1024))
		cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
		aa = cH
		B = a7
		goto am
	}
	m.StepsLeft = b - 1
	cG = Fn5365(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cG))) = 28
	f9 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(H))) = f9
	goto b
an:
	a9 = 0
	m.StepsLeft = b - 1
	ga = Fn12513(m, aa, 0, a9)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		aw = aa
		ax = B
		aS = aR
		ay = a9
		goto d
	}
	ap = ga
	goto ao
ap:
	ab = aa
	goto aq
ar:
	if ab != 0 {
		bc = ab
		bd = B
		goto aw
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = cM
	goto as
at:
	m.StepsLeft = b - 1
	cO = Fn12516(m, I, B, 1024)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cP = m.G1
	if cP == ba {
		aw = I
		ax = B
		aS = ap
		ay = ba
		goto d
	}
	ac = cO
	goto au
ax:
	gb = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(H))) = gb
	cS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cS | 2
	goto b
ay:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = av
	goto az
aA:
	m.StepsLeft = b - 1
	Fn271(m, H, e)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		aw = be
		ax = bf
		aS = ap
		ay = 2
		goto d
	}
	goto b
z:
	aT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aT
	C = base.I32_wrap_i64(aT)
	q = aT
	goto A
B:
	if C == 0 {
		bC = s
		bD = Y
		bE = A
		aH = 2
		goto R
	}
	gc = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gc
	ad = c + 8
	ae = c + 16
	goto C
D:
	m.StepsLeft = b - 1
	Fn266(m, ae, g, ad)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		h = C
		i = g
		j = ad
		k = ae
		l = A
		o = q
		n = 2
		goto a
	}
	goto E
F:
	db = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = dc
	t = db
	u = base.I32_wrap_i64(int64(uint64(q) >> 32))
	goto G
H:
	az = 0
	de = m.G1
	if de == 2 {
		goto aB
	}
	ag = C
	aA = u
	bh = az
	bi = az
aC:
	dn = m.G1
	if dn == 2 {
		goto aD
	}
	bj = az
aE:
	du = m.G1
	if du == 0 {
		goto aF
	}
	aB = bh
	aC = bi
aG:
	dx = m.G1
	bk = 0
	if base.B2i32(dx == bk)|base.B2i32(bj == bk) != 0 {
		goto aH
	}
	bl = ag
aI:
	dA = m.G1
	if dA == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dK = m.G1
	if dK == 1 {
		h = C
		i = g
		j = K
		k = t
		l = u
		o = q
		n = 3
		goto a
	}
	D = bm
	goto I
aB:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 16
	di = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	dk = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = dj
	aA = dk
	bh = dm
	bi = dl
	goto aC
aK:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aB
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 16
	bm = 0
	goto e
aD:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bj = dt
	goto aE
aF:
	dv = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	dw = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	aB = dv
	aC = dw
	goto aG
aH:
	m.StepsLeft = b - 1
	dy = Fn9554(m, aB, ag, aA, aC)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto aK
	}
	bl = dy
	goto aI
aJ:
	bm = bl
	goto e
J:
	aD = 0
	dM = m.G1
	if dM == 2 {
		goto aL
	}
	aj = t
	aE = K
	bn = aD
	bo = aD
aM:
	dV = m.G1
	if dV == 2 {
		goto aN
	}
	bp = aD
aO:
	d2 = m.G1
	if d2 == 0 {
		goto aP
	}
	aF = bn
	aG = bo
aQ:
	d5 = m.G1
	bq = 0
	if base.B2i32(d5 == bq)|base.B2i32(bp == bq) != 0 {
		goto aR
	}
	br = aj
aS:
	d8 = m.G1
	if d8 == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ei = m.G1
	if ei == 1 {
		h = D
		i = g
		j = K
		k = t
		l = u
		o = q
		n = 4
		goto a
	}
	L = bs
	goto K
aL:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 16
	dQ = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(ai)))
	dS = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = dR
	aE = dS
	bn = dU
	bo = dT
	goto aM
aU:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aF
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 16
	bs = 0
	goto f
aN:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bp = d1
	goto aO
aP:
	d3 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	d4 = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	aF = d3
	aG = d4
	goto aQ
aR:
	m.StepsLeft = b - 1
	d6 = Fn9554(m, aF, aj, aE, aG)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto aU
	}
	br = d6
	goto aS
aT:
	bs = br
	goto f
L:
	gd = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = gd
	goto M
N:
	m.StepsLeft = b - 1
	el = Fn268(m, g, c)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		h = D
		i = g
		j = L
		k = t
		l = u
		o = q
		n = 5
		goto a
	}
	goto O
P:
	bt = 0
	eo = m.G1
	if eo == 2 {
		goto aV
	}
	al = L
	bv = bt
aW:
	ev = m.G1
	if ev == 2 {
		goto aX
	}
	bw = bt
aY:
	eC = m.G1
	if eC == 0 {
		goto aZ
	}
	an = bv
a0:
	eE = m.G1
	bx = 0
	if base.B2i32(eE == bx)|base.B2i32(bw == bx) != 0 {
		goto a1
	}
	by = al
a2:
	eH = m.G1
	if eH == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eR = m.G1
	if eR == 1 {
		h = D
		i = g
		j = L
		k = t
		l = u
		o = q
		n = 6
		goto a
	}
	bB = bA
	goto Q
aV:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 8
	es = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(bu)))
	eu = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	al = et
	bv = eu
	goto aW
a4:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = al
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = an
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 8
	bA = 0
	goto g
aX:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bw = eB
	goto aY
aZ:
	eD = m.G0
	am = eD - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(am))) = D
	an = am
	goto a0
a1:
	m.StepsLeft = b - 1
	eF = Fn4028(m, 2, an)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto a4
	}
	by = eF
	goto a2
a3:
	m.G0 = an + 16
	bA = by
	goto g
S:
	m.G0 = c + 32
	m.StepsLeft = b
	return aH
T:
	bF = 0
	eU = m.G1
	if eU == 2 {
		goto a5
	}
	aI = 25316377
	bH = bF
a6:
	e1 = m.G1
	if e1 == 2 {
		goto a7
	}
	bI = bF
a8:
	e8 = m.G1
	if e8 == 0 {
		goto a9
	}
	aK = aI
	aL = bH
ba:
	fb = m.G1
	bJ = 0
	if base.B2i32(fb == bJ)|base.B2i32(bI == bJ) != 0 {
		goto bb
	}
bc:
	fd = m.G1
	if fd == 0 {
		goto bd
	}
be:
	fn = m.G1
	if fn == 1 {
		h = N
		i = O
		j = P
		k = Q
		l = R
		o = S
		n = 7
		goto a
	}
	goto U
a5:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 8
	eY = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(bG)))
	e0 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	aI = eZ
	bH = e0
	goto a6
bf:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aK
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = aL
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 8
	goto be
a7:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	bI = e7
	goto a8
a9:
	e9 = m.G0
	aJ = e9 - 16
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI
	fa = *(*int32)(unsafe.Add(a, _consts[4]))
	aK = fa
	aL = aJ
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn5099(m, aK, 25203213, aL)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		goto bf
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	Fn5140(m, ao, 25238352)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		h = ao
		i = aM
		j = aN
		k = aO
		l = aP
		o = aU
		n = 8
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bQ = 0
	ft = m.G1
	if ft == 2 {
		goto bg
	}
	bR = bQ
bh:
	fA = m.G1
	if fA == 2 {
		goto bi
	}
	bS = bQ
bj:
	fH = m.G1
	if fH == 0 {
		goto bk
	}
	aQ = bR
bl:
	fJ = m.G1
	bT = 0
	if base.B2i32(fJ == bT)|base.B2i32(bS == bT) != 0 {
		goto bm
	}
bn:
	fL = m.G1
	if fL == 0 {
		goto bo
	}
bp:
	fW = m.G1
	if fW == 1 {
		h = bL
		i = bM
		j = bN
		k = bO
		l = bP
		o = bW
		n = 9
		goto a
	}
	goto ac
bg:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	bR = fz
	goto bh
bq:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = bU
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	bV = 4
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + bV
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = aQ
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + bV
	goto bp
bi:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	bS = fG
	goto bj
bk:
	fI = *(*int32)(unsafe.Add(a, _consts[5]))
	aQ = fI
	goto bl
bm:
	bU = 0
	m.StepsLeft = b - 1
	Fn5099(m, aQ, 25270328, bU)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		goto bq
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bE, bF, bG, bH, bI, r, bJ, bK, bL, bM, bN, bO, e, ae, d int32
	var aF, H, aG, bP, bQ, bR, bS, bT, bU, bV, f, bW, aH, I, J, c int32
	var K, bX, aI, af, bY, bZ, b0, b1, b2, aJ, b3, b4, L, aK, b5, b6 int32
	var b7, b8, b9, ca, cb, aL, cc, aM, q, aN, cd, ce, cf, aO, cg, ch int32
	var ag, ci, aP, cj, ck, cl, cm, cn, co, cp, aQ, cq, cr, cs, aR, ct int32
	var aS, cu, cv, N, cw, ah, cx, cy, cz, cA, cB, ai, cC, cD, cE, s int32
	var O, aj, cF, cG, cH, cI, cJ, cK, cL, P, cM, aT, cN, cO, Q, cP int32
	var cQ, cR, aU, aV, R, aW, aX, cS, cT, aY, cU, aZ, ak, cV, cW, al int32
	var cX, a0, cY, cZ, a1, c0, am, an, ao, c1, c2, c3, c4, c5, c6, ap int32
	var c7, c8, c9, a2, a3, da, t, db, a4, a5, dc, dd, aq, u, y, z int32
	var de, df, a6, a7, ar, g, h, dg, S, as, at, dh, di, dj, au, dk int32
	var a8, dl, a9, av, T, i, dm, dn, do, dp, U, dq, dr, ba, ds, bb int32
	var aw, bc, dt, bd, du, dv, V, W, dw, be, dx, dy, dz, dA, dB, bf int32
	var dC, dD, A, bg, dE, dF, dG, dH, dI, dJ, dK, bh, dL, dM, ax, dN int32
	var bi, dO, dP, bj, dQ, dR, dS, dT, dU, dV, dW, bk, dX, dY, dZ, bl int32
	var d0, v, d1, d2, d3, d4, ay, d5, X, az, d6, d7, Y, d8, aA, d9 int32
	var ea, eb, ec, ed, Z, ee, ef, eg, eh, aa, aB, bm, bn, ei, ej, ek int32
	var el, em, en, eo, bo, ep, eq, er, aC, aD, es, bp, et, eu, bq, ev int32
	var ew, ex, ey, ez, eA, eB, ab, eC, eD, eE, br, eF, bs, ac, ad, B int32
	var eG, w, C, D, E, F, eH, eI, eJ, bt, bu, bv, bw, bx, eK, by int32
	var eL, eM, eN, eO, eP, eQ, eR, bz, eS, eT, eU, eV, eW, eX, eY, bA int32
	var eZ, e0, aE, e1, bB, bC, e2, e3, e4, e5, e6, e7, e8, bD, e9, fa int32
	var fb, fc, fd, fe, ff, j, k, l, n, o, p, fg, fh, fi, fj, fk int32
	var fl, x, fm, fn, fo int32
	var fp int64
	G = 0
	bE = m.G1
	if bE == 2 {
		goto j
	}
	e = l0
	ae = l1
	d = l2
	aF = G
	H = G
	aG = G
k:
	bP = m.G1
	if bP == 2 {
		goto l
	}
	f = G
m:
	bW = m.G1
	if bW == 0 {
		goto n
	}
	J = ae
	c = aF
	K = aG
o:
	bX = m.G1
	aI = 0
	if base.B2i32(bX == aI)|base.B2i32(f == aI) != 0 {
		goto p
	}
	aS = J
q:
	cu = m.G1
	if cu == 0 {
		goto r
	}
	N = aS
s:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	t = N
u:
	db = m.G1
	if db == 0 {
		goto v
	}
	u = t
	y = H
	z = K
w:
	de = m.G1
	if de == 0 {
		goto x
	}
	ar = u
	g = y
	h = z
y:
	dg = m.G1
	if dg == 0 {
		goto z
	}
	at = ar
A:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	dj = m.G1
	if dj == 0 {
		goto D
	}
	au = at
E:
	dk = m.G1
	if dk == 0 {
		goto F
	}
	T = e
	i = au
G:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
I:
	do = m.G1
	if do == 0 {
		goto J
	}
	U = T
K:
	dq = m.G1
	if dq == 0 {
		goto L
	}
	V = U
	W = d
M:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
	v = V
O:
	d1 = m.G1
	if d1 == 0 {
		goto P
	}
Q:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
	ay = W
S:
	d5 = m.G1
	if d5 == 0 {
		ac = v
		ad = i
		B = ay
		goto b
	}
	X = v
	az = ay
T:
	d6 = m.G1
	if d6 == 0 {
		goto U
	}
	Y = i
V:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
	bs = az
X:
	ac = X
	ad = Y
	B = bs
b:
	eG = m.G1
	if eG == 0 {
		goto Y
	}
	w = ac
	C = ad
	D = B
	E = g
	F = h
c:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(f == 7) != 0 {
		goto Z
	}
aa:
	eJ = m.G1
	if eJ == 0 {
		goto ab
	}
	bt = w
	bu = C
	bv = D
	bw = E
	bx = F
ac:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 8) != 0 {
		goto ad
	}
ae:
	ff = m.G1
	if ff == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 24
	bI = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = bJ
	ae = bO
	d = bK
	aF = bL
	H = bM
	aG = bN
	goto k
a:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = p
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = o
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 24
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
	f = bV
	goto m
n:
	aH = m.G0
	I = aH - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = ae
	J = I + 28
	c = I
	K = aH
	goto o
p:
	af = 0
	bY = m.G1
	if bY == 2 {
		goto ag
	}
	L = J
	aK = af
ah:
	b5 = m.G1
	if b5 == 2 {
		goto ai
	}
	aL = af
aj:
	cc = m.G1
	if cc == 0 {
		goto ak
	}
	q = aK
	aN = af
al:
	cd = m.G1
	if cd == 0 {
		goto am
	}
an:
	cf = m.G1
	aO = 0
	if base.B2i32(cf == aO)|base.B2i32(aL == aO) != 0 {
		goto ao
	}
	ag = q
ap:
	ci = m.G1
	if ci == 0 {
		goto aq
	}
ar:
	aP = ag
as:
	cj = m.G1
	if cj == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ct = m.G1
	if ct == 1 {
		j = e
		k = J
		l = d
		n = H
		o = K
		p = 0
		goto a
	}
	aS = aR
	goto q
ag:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 8
	b2 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	L = b3
	aK = b4
	goto ah
au:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = L
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = q
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 8
	aR = 0
	goto e
ai:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aL = cb
	goto aj
ak:
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	q = aM
	aN = base.B2i32(aM == 0)
	goto al
am:
	if aN != 0 {
		goto f
	}
	if q&3 != 0 {
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if ce&31 == 5 {
		aP = q
		goto as
	}
f:
	goto an
ao:
	m.StepsLeft = b - 1
	cg = Fn7699(m, q, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto au
	}
	ag = cg
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(L))) = ag
	goto ar
at:
	aR = aP
	goto e
r:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = cv
	goto s
t:
	ah = 0
	cx = m.G1
	if cx == 2 {
		goto av
	}
	s = N
	O = ah
	aj = ah
aw:
	cF = m.G1
	if cF == 2 {
		goto ax
	}
	P = ah
ay:
	cM = m.G1
	aT = 0
	if base.B2i32(cM == aT)|base.B2i32(P == aT) != 0 {
		goto az
	}
	Q = aj
aA:
	cP = m.G1
	cQ = m.G1
	if cQ != 0 {
		goto aB
	}
	cR = *(*int32)(unsafe.Add(a, uint32(s)))
	aU = 127
	aV = int32(uint32(cR)>>22) & aU
	R = aV
	aW = base.B2i32(aV != aU)
aC:
	if aW != 0 {
		goto aD
	}
	aX = 1
aE:
	if aX != 0 {
		goto aF
	}
	ak = R
aG:
	cV = m.G1
	if cV == 0 {
		goto aH
	}
	al = ak
aI:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(P == 2) != 0 {
		goto aJ
	}
	a1 = s
aK:
	c0 = m.G1
	if c0 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a3 = 1
	da = m.G1
	if da == a3 {
		j = e
		k = N
		l = d
		n = H
		o = K
		p = a3
		goto a
	}
	t = a2
	goto u
av:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 12
	cB = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	cD = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	s = cC
	O = cE
	aj = cD
	goto aw
d:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = ao
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = s
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = an
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 12
	a2 = 0
	goto g
ax:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	P = cL
	goto ay
az:
	m.StepsLeft = b - 1
	cN = Fn4682(m)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		am = O
		an = aj
		ao = 0
		goto d
	}
	Q = cN
	goto aA
aB:
	R = O
	aW = O
	goto aC
aD:
	aX = cP
	goto aE
aF:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(P == 1) != 0 {
		goto aM
	}
	aZ = R
aN:
	ak = aZ
	goto aG
aM:
	m.StepsLeft = b - 1
	cT = Fn4623(m, s)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cU = m.G1
	if cU == aY {
		am = R
		an = Q
		ao = aY
		goto d
	}
	aZ = cT
	goto aN
aH:
	m.StepsLeft = b - 1
	cW = Fn4630(m, ak)
	a = m.M
	b = m.StepsLeft
	al = cW
	goto aI
aJ:
	a0 = 2
	m.StepsLeft = b - 1
	cY = Fn9590(m, s, al, Q, 0, a0)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		am = al
		an = Q
		ao = a0
		goto d
	}
	a1 = cY
	goto aK
aL:
	a2 = a1
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	a4 = t + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if dc&32 != 0 {
		goto aO
	}
	aq = a4
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aq
	u = base.B2i32(e == 0)
	y = aq
	z = a5
	goto w
aO:
	dd = *(*int32)(unsafe.Add(a, uint32(a4)))
	aq = dd
	goto aP
x:
	if u != 0 {
		w = e
		C = u
		D = d
		E = y
		F = z
		goto c
	}
	if e&3 != 0 {
		w = e
		C = u
		D = d
		E = y
		F = z
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	if df&31 != 12 {
		w = e
		C = u
		D = d
		E = y
		F = z
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a7 = a6 & -2
	ar = a7
	g = a6
	h = a7
	goto y
z:
	S = ar
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 25615284 {
		au = S
		goto E
	}
	as = *(*int32)(unsafe.Add(a, uint32(S)+52))
	if as != 0 {
		S = as
		goto aQ
	}
	at = as
	goto A
B:
	m.StepsLeft = b - 1
	Fn5139(m, h, 25615284)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		j = e
		k = at
		l = d
		n = g
		o = h
		p = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	a8 = e + 20
	if g&1 != 0 {
		goto aR
	}
	dl = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = dl
aS:
	av = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if av == 0 {
		bt = av
		bu = au
		bv = d
		bw = g
		bx = h
		goto ac
	}
	fp = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c))) = fp
	T = av
	i = c + 12
	goto G
aR:
	a9 = a8
	goto aS
H:
	m.StepsLeft = b - 1
	Fn266(m, i, T, c)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		j = T
		k = i
		l = d
		n = g
		o = h
		p = 3
		goto a
	}
	goto I
J:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = dp
	goto K
L:
	if U != 0 {
		X = U
		az = d
		goto T
	}
	dr = base.B2i32(d != 2)
	if d != 2 {
		ac = dr
		ad = i
		B = d
		goto b
	}
	ba = 2
	ds = m.G0
	bb = 16
	aw = ds - bb
	m.G0 = aw
	m.StepsLeft = b - 1
	bc = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bc
	dt = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	m.StepsLeft = b - 1
	bd = Fn10862(m, dt)
	a = m.M
	b = m.StepsLeft
	m.G0 = aw + bb
	du = base.B2i32(base.B2i32(bd != 0) == 0)
	if base.B2i32(bd != 0) == 0 {
		ac = du
		ad = i
		B = ba
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	V = dv
	W = ba
	goto M
N:
	be = 0
	dx = m.G1
	if dx == 2 {
		goto aT
	}
	A = V
	bg = be
aU:
	dE = m.G1
	if dE == 2 {
		goto aV
	}
	bh = be
aW:
	dL = m.G1
	if dL == 0 {
		goto aX
	}
	ax = bg
aY:
	dN = m.G1
	bi = 0
	if base.B2i32(dN == bi)|base.B2i32(bh == bi) != 0 {
		goto aZ
	}
	bj = A
a0:
	dQ = m.G1
	if dQ == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d0 = m.G1
	if d0 == 1 {
		j = V
		k = i
		l = W
		n = g
		o = h
		p = 4
		goto a
	}
	v = bl
	goto O
aT:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 8
	dB = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(bf)))
	dD = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	A = dC
	bg = dD
	goto aU
a2:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = A
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = ax
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 8
	bl = 0
	goto h
aV:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bh = dK
	goto aW
aX:
	m.StepsLeft = b - 1
	dM = Fn7656(m, A)
	a = m.M
	b = m.StepsLeft
	ax = dM
	goto aY
aZ:
	m.StepsLeft = b - 1
	dO = Fn9591(m, ax, A)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto a2
	}
	bj = dO
	goto a0
a1:
	bl = bj
	goto h
P:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	goto Q
R:
	m.StepsLeft = b - 1
	d3 = Fn11114(m, v)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		j = v
		k = i
		l = W
		n = g
		o = h
		p = 5
		goto a
	}
	ay = d3
	goto S
U:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = d7
	goto V
W:
	aA = 0
	d9 = m.G1
	if d9 == 2 {
		goto a3
	}
	aa = X
	aB = Y
	bm = aA
	bn = aA
a4:
	ei = m.G1
	if ei == 2 {
		goto a5
	}
	bo = aA
a6:
	ep = m.G1
	if ep == 0 {
		goto a7
	}
	aC = bm
	aD = bn
a8:
	es = m.G1
	bp = 0
	if base.B2i32(es == bp)|base.B2i32(bo == bp) != 0 {
		goto a9
	}
	bq = aa
ba:
	ev = m.G1
	if ev == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eF = m.G1
	if eF == 1 {
		j = X
		k = Y
		l = az
		n = g
		o = h
		p = 6
		goto a
	}
	bs = br
	goto X
a3:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 16
	ed = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(Z)))
	ef = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = ee
	aB = ef
	bm = eh
	bn = eg
	goto a4
bc:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aC
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	br = 0
	goto i
a5:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bo = eo
	goto a6
a7:
	eq = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	er = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	aC = eq
	aD = er
	goto a8
a9:
	m.StepsLeft = b - 1
	et = Fn9554(m, aC, aa, aB, aD)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto bc
	}
	bq = et
	goto ba
bb:
	br = bq
	goto i
Y:
	m.G0 = c + 32
	m.StepsLeft = b
	return B
Z:
	m.StepsLeft = b - 1
	Fn5140(m, w, 25238352)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		j = w
		k = C
		l = D
		n = E
		o = F
		p = 7
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	by = 0
	eL = m.G1
	if eL == 2 {
		goto bd
	}
	bz = by
be:
	eS = m.G1
	if eS == 2 {
		goto bf
	}
	bA = by
bg:
	eZ = m.G1
	if eZ == 0 {
		goto bh
	}
	aE = bz
bi:
	e1 = m.G1
	bB = 0
	if base.B2i32(e1 == bB)|base.B2i32(bA == bB) != 0 {
		goto bj
	}
bk:
	e3 = m.G1
	if e3 == 0 {
		goto bl
	}
bm:
	fe = m.G1
	if fe == 1 {
		j = bt
		k = bu
		l = bv
		n = bw
		o = bx
		p = 8
		goto a
	}
	goto ae
bd:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bz = eR
	goto be
bn:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = bC
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	bD = 4
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + bD
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = aE
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + bD
	goto bm
bf:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	bA = eY
	goto bg
bh:
	e0 = *(*int32)(unsafe.Add(a, _consts[5]))
	aE = e0
	goto bi
bj:
	bC = 0
	m.StepsLeft = b - 1
	Fn5099(m, aE, 25270328, bC)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		goto bn
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn751(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, cU, cV, cW, cX, cY, V, cZ, c0, c1, c2, d, bR, W, bS, c3 int32
	var c4, c5, c6, c7, c8, c9, c, da, db, bT, dc, dd, D, j, de, df int32
	var bU, aX, bV, dg, dh, di, X, Y, dj, bW, bX, dk, dl, dm, dn, do int32
	var aY, dp, dq, dr, Z, aa, bY, ds, dt, du, dv, dw, dx, dy, bZ, dz int32
	var dA, b0, E, dB, b1, dC, dD, aZ, dE, dF, dG, dH, b2, dI, dJ, b3 int32
	var a0, dK, dL, dM, dN, dO, dP, a1, dQ, dR, dS, b4, dT, p, dU, b5 int32
	var ab, dV, a2, dW, dX, dY, dZ, d0, a3, d1, d2, d3, ac, b6, b7, d4 int32
	var d5, d6, d7, d8, d9, ea, ad, eb, ec, a4, k, ae, ed, b8, ee, ef int32
	var t, eg, eh, af, ei, ej, ag, ah, ek, b9, el, em, F, u, en, eo int32
	var ai, ep, eq, er, a5, a6, es, a7, a8, a9, ba, et, eu, ev, ew, ex int32
	var ey, bb, ez, eA, eB, ca, cb, eC, aj, eD, eE, eF, ak, bc, eG, eH int32
	var eI, v, cc, cd, eJ, eK, ce, bd, cf, eL, eM, eN, al, am, eO, cg int32
	var eP, eQ, eR, eS, eT, be, eU, eV, eW, an, ao, ch, eX, eY, eZ, e0 int32
	var e1, e2, e3, ci, e4, e5, cj, G, e6, ck, e7, e8, bf, e9, fa, fb int32
	var fc, cl, fd, fe, cm, bg, ff, fg, fh, fi, fj, fk, bh, fl, fm, fn int32
	var cn, fo, q, fp, co, ap, fq, bi, fr, fs, ft, fu, fv, bj, fw, fx int32
	var fy, aq, cp, cq, fz, fA, fB, fC, fD, fE, fF, ar, fG, fH, bk, l int32
	var as, fI, cr, fJ, fK, w, fL, fM, at, fN, fO, au, av, fP, cs, fQ int32
	var fR, H, x, fS, fT, aw, fU, fV, fW, bl, bm, fX, bn, bo, bp, bq int32
	var fY, fZ, f0, f1, f2, f3, br, f4, f5, f6, ct, f7, bs, f8, f9, ax int32
	var ay, ga, gb, gc, r, bt, cu, gd, ge, cv, bu, cw, gf, gg, gh, az int32
	var aA, gi, cx, gj, gk, gl, gm, gn, bv, gp, gq, gr, aB, aC, cy, gs int32
	var gt, gu, gv, gw, gx, gy, cz, gz, gA, cA, I, gB, cB, gC, gD, bw int32
	var gE, gF, gG, gH, cC, gI, gJ, cD, bx, gK, gL, gM, gN, gO, gP, by int32
	var gQ, gR, gS, cE, gT, s, gU, cF, aD, gV, bz, gW, gX, gY, gZ, g0 int32
	var bA, g1, g2, g3, aE, cG, cH, g4, g5, g6, g7, g8, g9, ha, aF, hb int32
	var hc, bB, n, aG, hd, cI, he, hf, y, hg, hh, aH, hi, hj, aI, aJ int32
	var hk, cJ, hl, hm, J, z, hn, ho, aK, hp, hq, hr, bC, bD, hs, bE int32
	var bF, bG, bH, ht, hu, hv, hw, hx, hy, bI, hz, hA, hB, cK, hC, bJ int32
	var hD, hE, aL, aM, hF, hG, hH, K, aN, aO, hI, hJ, cL, bK, cM, hK int32
	var hL, hM, bL, bM, hN, bN, hO, hP, hQ, hR, hS, L, hT, hU, hV, hW int32
	var hX, e, N, O, cN, A, hY, hZ, h0, h1, h2, h3, h4, P, h5, Q int32
	var h6, h7, bO, bP, h8, cO, h9, ia, B, ib, cP, ic, o, R, id, ie int32
	var ig, cQ, ih, ii, cR, ij, bQ, ik, il, aP, im, in, io, cS, cT, ip int32
	var S, aQ, aR, iq, ir, is, aS, aT, aU, aV, it, iu, iv, iw, ix, iy int32
	var T, iz, iA, iB, iC, C, iD, iE, f, g, h, i, iF, iG, iH, iI int32
	var iJ, iK, aW, iL, iM, iN int32
	_ = ie
	U = 0
	cU = m.G1
	if cU == 2 {
		goto v
	}
	d = l0
	bR = U
	W = U
	bS = U
w:
	c3 = m.G1
	if c3 == 2 {
		goto x
	}
	c = U
y:
	da = m.G1
	if da == 0 {
		goto z
	}
	D = bR
	j = bS
A:
	de = m.G1
	if de == 0 {
		goto B
	}
	X = D
	Y = W
C:
	dj = m.G1
	bW = 0
	if base.B2i32(dj == bW)|base.B2i32(c == bW) != 0 {
		goto D
	}
	p = X
E:
	dU = m.G1
	if dU == 0 {
		goto F
	}
	ab = Y
G:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(c == 1) != 0 {
		goto H
	}
	aj = p
I:
	eD = m.G1
	if eD == 0 {
		goto J
	}
	ak = d
	bc = aj
K:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(c == 2) != 0 {
		goto L
	}
M:
	eI = m.G1
	if eI == 0 {
		goto N
	}
	v = ak
	cc = bc
	cd = ab
O:
	eJ = m.G1
	if eJ == 0 {
		goto P
	}
	al = cc
	am = cd
Q:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(c == 3) != 0 {
		goto R
	}
	q = al
S:
	fp = m.G1
	if fp == 0 {
		goto T
	}
	ap = am
U:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(c == 4) != 0 {
		goto V
	}
	bs = q
W:
	f8 = m.G1
	if f8 == 0 {
		goto X
	}
	ax = v
	ay = bs
Y:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(c == 5) != 0 {
		goto Z
	}
aa:
	gc = m.G1
	if gc == 0 {
		goto ab
	}
	r = ax
	bt = ay
	cu = ap
ac:
	gd = m.G1
	if gd == 0 {
		goto ad
	}
	az = bt
	aA = cu
ae:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(c == 6) != 0 {
		goto af
	}
	s = az
ag:
	gU = m.G1
	if gU == 0 {
		goto ah
	}
	aD = aA
ai:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(c == 7) != 0 {
		goto aj
	}
	bJ = s
ak:
	hD = m.G1
	if hD == 0 {
		goto al
	}
	aL = r
	aM = bJ
am:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(c == 8) != 0 {
		goto an
	}
ao:
	hH = m.G1
	if hH == 0 {
		goto ap
	}
	K = aL
	aN = aM
	aO = aD
e:
	hI = m.G1
	if hI == 0 {
		goto aq
	}
	bL = aN
	bM = aO
ar:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(c == 9) != 0 {
		goto as
	}
at:
	C = K
b:
	iD = m.G1
	if iD == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 16
	cY = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(V)))
	c0 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	d = cZ
	bR = c2
	W = c0
	bS = c1
	goto w
a:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = i
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = f
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = j
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 16
	m.StepsLeft = b
	return 0
x:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	c = c9
	goto y
z:
	db = m.G0
	bT = db - 48
	m.G0 = bT
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(dc)+24)))
	D = dd
	j = bT
	goto A
B:
	switch D {
	case 0:
	case 1, 2:
		C = d
		goto b
	case 3:
		v = d
		cc = D
		cd = W
		goto O
	default:
		r = d
		bt = D
		cu = W
		goto ac
	}
	df = m.G0
	bU = 16
	aX = df - bU
	m.G0 = aX
	m.StepsLeft = b - 1
	bV = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bV
	dg = *(*int32)(unsafe.Add(a, uint32(bV+28)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+8)))
	m.G0 = aX + bU
	di = *(*int32)(unsafe.Add(a, _consts[6]))
	X = dh
	Y = di
	goto C
D:
	bX = 0
	dk = m.G1
	if dk == 2 {
		goto av
	}
	Z = X
	aa = Y
	bY = bX
aw:
	ds = m.G1
	if ds == 2 {
		goto ax
	}
	bZ = bX
ay:
	dz = m.G1
	if dz == 0 {
		goto az
	}
	E = bY
aA:
	dB = m.G1
	b1 = 0
	if base.B2i32(dB == b1)|base.B2i32(bZ == b1) != 0 {
		goto aB
	}
	aZ = Z
aC:
	dE = m.G1
	if dE == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dT = m.G1
	if dT == 1 {
		f = d
		g = X
		h = Y
		i = 0
		goto a
	}
	p = b4
	goto E
av:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 12
	do = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(aY)))
	dq = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	Z = dp
	aa = dq
	bY = dr
	goto aw
aE:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = E
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 12
	b4 = 0
	goto j
ax:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bZ = dy
	goto ay
az:
	dA = m.G0
	b0 = dA - 16
	m.G0 = b0
	E = b0
	goto aA
aB:
	m.StepsLeft = b - 1
	dC = Fn5144(m, Z, 27882368)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto aE
	}
	aZ = dC
	goto aC
aD:
	if aa == 3249 {
		goto aF
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aZ+24)))
	b2 = *(*int32)(unsafe.Add(a, uint32(dH+48)))
	if b2 == 0 {
		a0 = 2
		goto k
	}
	m.StepsLeft = b - 1
	dI = Fn10069(m, b2, aa, E+12)
	a = m.M
	b = m.StepsLeft
	dJ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if dI != 0 {
		goto aG
	}
	b3 = 2
aH:
	a0 = b3
k:
	m.G0 = E + 16
	b4 = a0
	goto j
aF:
	dF = *(*int32)(unsafe.Add(a, uint32(aZ+24)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+52)))
	a0 = dG
	goto k
aG:
	b3 = dJ
	goto aH
F:
	b5 = base.B2i32(p == 2)
	if p == 2 {
		K = d
		aN = p
		aO = b5
		goto e
	}
	ab = b5
	goto G
H:
	a2 = 0
	dW = m.G1
	if dW == 2 {
		goto aI
	}
	ac = p
	b6 = a2
	b7 = a2
aJ:
	d4 = m.G1
	if d4 == 2 {
		goto aK
	}
	ad = a2
aL:
	eb = m.G1
	if eb == 0 {
		goto aM
	}
	k = b6
	ae = b7
aN:
	ed = m.G1
	b8 = 0
	if base.B2i32(ed == b8)|base.B2i32(ad == b8) != 0 {
		goto aO
	}
	t = ac
aP:
	eg = m.G1
	if eg == 0 {
		goto aQ
	}
	af = ae
aR:
	ei = m.G1
	if ei == 0 {
		goto aS
	}
	ag = t
	ah = k
aT:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(ad == 1) != 0 {
		goto aU
	}
aV:
	em = m.G1
	if em == 0 {
		goto aW
	}
	F = ag
	u = ah
aX:
	en = m.G1
	if en == 0 {
		goto aY
	}
	ai = F
aZ:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(ad == 2) != 0 {
		goto a0
	}
a1:
	er = m.G1
	if er == 0 {
		goto a2
	}
	a5 = ai
	a6 = u
l:
	es = m.G1
	if es == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cb = 1
	eC = m.G1
	if eC == cb {
		f = d
		g = p
		h = ab
		i = cb
		goto a
	}
	aj = ca
	goto I
aI:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 12
	d0 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	d2 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ac = d1
	b6 = d3
	b7 = d2
	goto aJ
f:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ba
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a7
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = a9
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 12
	ca = 0
	goto m
aK:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ad = ea
	goto aL
aM:
	ec = m.G0
	a4 = ec - 32
	m.G0 = a4
	k = a4
	ae = a4 + 28
	goto aN
aO:
	m.StepsLeft = b - 1
	ee = Fn7510(m, ac, ae)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		a7 = ac
		a8 = k
		a9 = ae
		ba = 0
		goto f
	}
	t = ee
	goto aP
aQ:
	eh = *(*int32)(unsafe.Add(a, uint32(k)+28))
	af = base.B2i32(eh == 0)
	goto aR
aS:
	if af != 0 {
		F = t
		u = k
		goto aX
	}
	if 4294934527 < uint32(t) {
		a5 = t
		a6 = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	ej = *(*int32)(unsafe.Add(a, _consts[7]))
	ag = ej
	ah = k + 16
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5099(m, ag, 25368259, ah)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	el = m.G1
	if el == b9 {
		a7 = ag
		a8 = ah
		a9 = af
		ba = b9
		goto f
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	if uint32(F) < 65536 {
		a5 = F
		a6 = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F
	eo = *(*int32)(unsafe.Add(a, _consts[7]))
	ai = eo
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn5099(m, ai, 25368312, u)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		a7 = ai
		a8 = u
		a9 = af
		ba = 2
		goto f
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.G0 = a6 + 32
	ca = a5 & 65535
	goto m
J:
	eE = base.B2i32(aj&2 == 0)
	if aj&2 == 0 {
		C = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 25354859
	eF = *(*int32)(unsafe.Add(a, _consts[8]))
	ak = eF
	bc = eE
	goto K
L:
	m.StepsLeft = b - 1
	Fn5099(m, ak, 25209015, j)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = ak
		g = bc
		h = ab
		i = 2
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	eK = m.G0
	ce = 16
	bd = eK - ce
	m.G0 = bd
	m.StepsLeft = b - 1
	cf = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = cf
	eL = *(*int32)(unsafe.Add(a, uint32(cf+28)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL+8)))
	m.G0 = bd + ce
	eN = *(*int32)(unsafe.Add(a, _consts[6]))
	al = eM
	am = eN
	goto Q
R:
	cg = 0
	eP = m.G1
	if eP == 2 {
		goto a4
	}
	an = al
	ao = am
	ch = cg
a5:
	eX = m.G1
	if eX == 2 {
		goto a6
	}
	ci = cg
a7:
	e4 = m.G1
	if e4 == 0 {
		goto a8
	}
	G = ch
a9:
	e6 = m.G1
	ck = 0
	if base.B2i32(e6 == ck)|base.B2i32(ci == ck) != 0 {
		goto ba
	}
	bf = an
bb:
	e9 = m.G1
	if e9 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fo = m.G1
	if fo == 1 {
		f = v
		g = al
		h = am
		i = 3
		goto a
	}
	q = cn
	goto S
a4:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 12
	eT = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(be)))
	eV = *(*int32)(unsafe.Add(a, uint32(be)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(be)+8))
	an = eU
	ao = eV
	ch = eW
	goto a5
bd:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = 0
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = an
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = G
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 12
	cn = 0
	goto n
a6:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	ci = e3
	goto a7
a8:
	e5 = m.G0
	cj = e5 - 16
	m.G0 = cj
	G = cj
	goto a9
ba:
	m.StepsLeft = b - 1
	e7 = Fn5144(m, an, 27882368)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		goto bd
	}
	bf = e7
	goto bb
bc:
	if ao == 3249 {
		goto be
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bf+24)))
	cl = *(*int32)(unsafe.Add(a, uint32(fc+48)))
	if cl == 0 {
		bg = 2
		goto o
	}
	m.StepsLeft = b - 1
	fd = Fn10069(m, cl, ao, G+12)
	a = m.M
	b = m.StepsLeft
	fe = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if fd != 0 {
		goto bf
	}
	cm = 2
bg:
	bg = cm
o:
	m.G0 = G + 16
	cn = bg
	goto n
be:
	fa = *(*int32)(unsafe.Add(a, uint32(bf+24)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa+52)))
	bg = fb
	goto o
bf:
	cm = fe
	goto bg
T:
	co = base.B2i32(q == 2)
	if q == 2 {
		K = v
		aN = q
		aO = co
		goto e
	}
	ap = co
	goto U
V:
	bi = 0
	fr = m.G1
	if fr == 2 {
		goto bh
	}
	aq = q
	cp = bi
	cq = bi
bi:
	fz = m.G1
	if fz == 2 {
		goto bj
	}
	ar = bi
bk:
	fG = m.G1
	if fG == 0 {
		goto bl
	}
	l = cp
	as = cq
bm:
	fI = m.G1
	cr = 0
	if base.B2i32(fI == cr)|base.B2i32(ar == cr) != 0 {
		goto bn
	}
	w = aq
bo:
	fL = m.G1
	if fL == 0 {
		goto bp
	}
	at = as
bq:
	fN = m.G1
	if fN == 0 {
		goto br
	}
	au = w
	av = l
bs:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(ar == 1) != 0 {
		goto bt
	}
bu:
	fR = m.G1
	if fR == 0 {
		goto bv
	}
	H = au
	x = av
bw:
	fS = m.G1
	if fS == 0 {
		goto bx
	}
	aw = H
by:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(ar == 2) != 0 {
		goto bz
	}
bA:
	fW = m.G1
	if fW == 0 {
		goto bB
	}
	bl = aw
	bm = x
p:
	fX = m.G1
	if fX == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f7 = m.G1
	if f7 == 1 {
		f = v
		g = q
		h = ap
		i = 4
		goto a
	}
	bs = ct
	goto W
bh:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 12
	fv = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(bj)))
	fx = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	aq = fw
	cp = fy
	cq = fx
	goto bi
g:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = bq
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bn
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = bp
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 12
	ct = 0
	goto q
bj:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	ar = fF
	goto bk
bl:
	fH = m.G0
	bk = fH - 32
	m.G0 = bk
	l = bk
	as = bk + 28
	goto bm
bn:
	m.StepsLeft = b - 1
	fJ = Fn7510(m, aq, as)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		bn = aq
		bo = l
		bp = as
		bq = 0
		goto g
	}
	w = fJ
	goto bo
bp:
	fM = *(*int32)(unsafe.Add(a, uint32(l)+28))
	at = base.B2i32(fM == 0)
	goto bq
br:
	if at != 0 {
		H = w
		x = l
		goto bw
	}
	if 4294934527 < uint32(w) {
		bl = w
		bm = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	fO = *(*int32)(unsafe.Add(a, _consts[7]))
	au = fO
	av = l + 16
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5099(m, au, 25368259, av)
	a = m.M
	b = m.StepsLeft
	cs = 1
	fQ = m.G1
	if fQ == cs {
		bn = au
		bo = av
		bp = at
		bq = cs
		goto g
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	if uint32(H) < 65536 {
		bl = H
		bm = x
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H
	fT = *(*int32)(unsafe.Add(a, _consts[7]))
	aw = fT
	goto by
bz:
	m.StepsLeft = b - 1
	Fn5099(m, aw, 25368312, x)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		bn = aw
		bo = x
		bp = at
		bq = 2
		goto g
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	m.G0 = bm + 32
	ct = bl & 65535
	goto q
X:
	if bs&1 == 0 {
		C = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 25368084
	f9 = *(*int32)(unsafe.Add(a, _consts[8]))
	ax = f9
	ay = j + 16
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5099(m, ax, 25209015, ay)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		f = ax
		g = ay
		h = ap
		i = 5
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if bt != 65533 {
		C = r
		goto b
	}
	ge = m.G0
	cv = 16
	bu = ge - cv
	m.G0 = bu
	m.StepsLeft = b - 1
	cw = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = cw
	gf = *(*int32)(unsafe.Add(a, uint32(cw+28)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf+8)))
	m.G0 = bu + cv
	gh = *(*int32)(unsafe.Add(a, _consts[6]))
	az = gg
	aA = gh
	goto ae
af:
	cx = 0
	gj = m.G1
	if gj == 2 {
		goto bD
	}
	aB = az
	aC = aA
	cy = cx
bE:
	gs = m.G1
	if gs == 2 {
		goto bF
	}
	cz = cx
bG:
	gz = m.G1
	if gz == 0 {
		goto bH
	}
	I = cy
bI:
	gB = m.G1
	cB = 0
	if base.B2i32(gB == cB)|base.B2i32(cz == cB) != 0 {
		goto bJ
	}
	bw = aB
bK:
	gE = m.G1
	if gE == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gT = m.G1
	if gT == 1 {
		f = r
		g = az
		h = aA
		i = 6
		goto a
	}
	s = cE
	goto ag
bD:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 12
	gn = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(bv)))
	gq = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	aB = gp
	aC = gq
	cy = gr
	goto bE
bM:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = 0
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(by))) = aB
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = I
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 12
	cE = 0
	goto r
bF:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	cz = gy
	goto bG
bH:
	gA = m.G0
	cA = gA - 16
	m.G0 = cA
	I = cA
	goto bI
bJ:
	m.StepsLeft = b - 1
	gC = Fn5144(m, aB, 27882368)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		goto bM
	}
	bw = gC
	goto bK
bL:
	if aC == 3249 {
		goto bN
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bw+24)))
	cC = *(*int32)(unsafe.Add(a, uint32(gH+48)))
	if cC == 0 {
		bx = 2
		goto s
	}
	m.StepsLeft = b - 1
	gI = Fn10069(m, cC, aC, I+12)
	a = m.M
	b = m.StepsLeft
	gJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if gI != 0 {
		goto bO
	}
	cD = 2
bP:
	bx = cD
s:
	m.G0 = I + 16
	cE = bx
	goto r
bN:
	gF = *(*int32)(unsafe.Add(a, uint32(bw+24)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF+52)))
	bx = gG
	goto s
bO:
	cD = gJ
	goto bP
ah:
	cF = base.B2i32(s == 2)
	if s == 2 {
		K = r
		aN = s
		aO = cF
		goto e
	}
	aD = cF
	goto ai
aj:
	bz = 0
	gW = m.G1
	if gW == 2 {
		goto bQ
	}
	aE = s
	cG = bz
	cH = bz
bR:
	g4 = m.G1
	if g4 == 2 {
		goto bS
	}
	aF = bz
bT:
	hb = m.G1
	if hb == 0 {
		goto bU
	}
	n = cG
	aG = cH
bV:
	hd = m.G1
	cI = 0
	if base.B2i32(hd == cI)|base.B2i32(aF == cI) != 0 {
		goto bW
	}
	y = aE
bX:
	hg = m.G1
	if hg == 0 {
		goto bY
	}
	aH = aG
bZ:
	hi = m.G1
	if hi == 0 {
		goto b0
	}
	aI = y
	aJ = n
b1:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(aF == 1) != 0 {
		goto b2
	}
b3:
	hm = m.G1
	if hm == 0 {
		goto b4
	}
	J = aI
	z = aJ
b5:
	hn = m.G1
	if hn == 0 {
		goto b6
	}
	aK = J
b7:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(aF == 2) != 0 {
		goto b8
	}
b9:
	hr = m.G1
	if hr == 0 {
		goto ca
	}
	bC = aK
	bD = z
t:
	hs = m.G1
	if hs == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hC = m.G1
	if hC == 1 {
		f = r
		g = s
		h = aD
		i = 7
		goto a
	}
	bJ = cK
	goto ak
bQ:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 12
	g0 = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(bA)))
	g2 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	aE = g1
	cG = g3
	cH = g2
	goto bR
h:
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = bH
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 4
	hy = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bE
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bG
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 12
	cK = 0
	goto u
bS:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	aF = ha
	goto bT
bU:
	hc = m.G0
	bB = hc - 32
	m.G0 = bB
	n = bB
	aG = bB + 28
	goto bV
bW:
	m.StepsLeft = b - 1
	he = Fn7510(m, aE, aG)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		bE = aE
		bF = n
		bG = aG
		bH = 0
		goto h
	}
	y = he
	goto bX
bY:
	hh = *(*int32)(unsafe.Add(a, uint32(n)+28))
	aH = base.B2i32(hh == 0)
	goto bZ
b0:
	if aH != 0 {
		J = y
		z = n
		goto b5
	}
	if 4294934527 < uint32(y) {
		bC = y
		bD = n
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = y
	hj = *(*int32)(unsafe.Add(a, _consts[7]))
	aI = hj
	aJ = n + 16
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn5099(m, aI, 25368259, aJ)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	hl = m.G1
	if hl == cJ {
		bE = aI
		bF = aJ
		bG = aH
		bH = cJ
		goto h
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	if uint32(J) < 65536 {
		bC = J
		bD = z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J
	ho = *(*int32)(unsafe.Add(a, _consts[7]))
	aK = ho
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn5099(m, aK, 25368312, z)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		bE = aK
		bF = z
		bG = aH
		bH = 2
		goto h
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	m.G0 = bD + 32
	cK = bC & 65535
	goto u
al:
	if bJ&1 == 0 {
		C = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 25368015
	hE = *(*int32)(unsafe.Add(a, _consts[8]))
	aL = hE
	aM = j + 32
	goto am
an:
	m.StepsLeft = b - 1
	Fn5099(m, aL, 25209015, aM)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		f = aL
		g = aM
		h = aD
		i = 8
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	hJ = m.G0
	cL = 16
	bK = hJ - cL
	m.G0 = bK
	m.StepsLeft = b - 1
	cM = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = cM
	hK = *(*int32)(unsafe.Add(a, uint32(cM+28)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK+8)))
	m.G0 = bK + cL
	hM = *(*int32)(unsafe.Add(a, _consts[6]))
	bL = hL
	bM = hM
	goto ar
as:
	bN = 0
	hO = m.G1
	if hO == 2 {
		goto cc
	}
	e = bL
	N = bM
	O = 1
	cN = bN
	A = bN
cd:
	hY = m.G1
	if hY == 2 {
		goto ce
	}
	P = bN
cf:
	h5 = m.G1
	if h5 != 0 {
		goto cg
	}
	Q = base.B2i32(e == 0)
ch:
	h6 = m.G1
	if h6 == 0 {
		goto ci
	}
	bP = Q
cj:
	h8 = m.G1
	cO = 0
	if base.B2i32(h8 == cO)|base.B2i32(P == cO) != 0 {
		goto ck
	}
	B = bP
cl:
	ib = m.G1
	if ib == 0 {
		goto cm
	}
	o = e
	R = A
cn:
	id = m.G1
	if id|R == 0 {
		goto co
	}
	ig = m.G1
	if o != 0 {
		goto cp
	}
	cQ = 1
cq:
	if cQ != 0 {
		goto cr
	}
	aP = o
cs:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(P == 2) != 0 {
		goto ct
	}
	cS = aP
cu:
	cT = cS
cv:
	ip = m.G1
	if ip == 0 {
		goto c
	}
	S = cT
	aQ = B
	aR = R
i:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(P == 3) != 0 {
		goto cw
	}
cx:
	is = m.G1
	if is == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	iC = m.G1
	if iC == 1 {
		f = K
		g = bL
		h = bM
		i = 9
		goto a
	}
	goto at
cc:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 20
	hS = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(L)))
	hU = *(*int32)(unsafe.Add(a, uint32(L)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(L)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(L)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	e = hT
	N = hX
	O = hU
	cN = hV
	A = hW
	goto cd
d:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = aV
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aS
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = aU
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 20
	goto c
ce:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	P = h4
	goto cf
cg:
	Q = cN
	goto ch
ci:
	if Q != 0 {
		S = e
		aQ = Q
		aR = A
		goto i
	}
	if e&3 != 0 {
		S = e
		aQ = Q
		aR = A
		goto i
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bO = h7 & 8
	if bO != 0 {
		S = e
		aQ = bO
		aR = A
		goto i
	}
	bP = bO
	goto cj
ck:
	m.StepsLeft = b - 1
	h9 = Fn5144(m, e, 27882368)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		aS = e
		aT = bP
		aU = A
		aV = 0
		goto d
	}
	B = h9
	goto cl
cm:
	cP = *(*int32)(unsafe.Add(a, uint32(B+24)))
	if N != 3249 {
		ic = *(*int32)(unsafe.Add(a, uint32(cP+48)))
		o = ic
		R = base.B2i32(O != 2)
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cP+52))) = O
	goto c
co:
	if o == 0 {
		cT = o
		goto cv
	}
	m.StepsLeft = b - 1
	ie = Fn10072(m, o, N)
	a = m.M
	b = m.StepsLeft
	goto c
cp:
	cQ = ig
	goto cq
cr:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(P == 1) != 0 {
		goto cz
	}
	bQ = o
cA:
	ik = m.G1
	if ik == 0 {
		goto cB
	}
cC:
	aP = bQ
	goto cs
cz:
	m.StepsLeft = b - 1
	ii = Fn10064(m, 0)
	a = m.M
	b = m.StepsLeft
	cR = 1
	ij = m.G1
	if ij == cR {
		aS = o
		aT = B
		aU = R
		aV = cR
		goto d
	}
	bQ = ii
	goto cA
cB:
	il = *(*int32)(unsafe.Add(a, uint32(B+24)))
	*(*int32)(unsafe.Add(a, uint32(il+48))) = bQ
	goto cC
ct:
	m.StepsLeft = b - 1
	in = Fn10070(m, aP, N, O)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		aS = aP
		aT = B
		aU = R
		aV = 2
		goto d
	}
	cS = in
	goto cu
cw:
	m.StepsLeft = b - 1
	Fn5242(m, S, 25196699, 0)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		aS = S
		aT = aQ
		aU = aR
		aV = 3
		goto d
	}
	goto cx
cy:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	iE = *(*int32)(unsafe.Add(a, uint32(C)))
	m.G0 = j + 48
	m.StepsLeft = b
	return iE
}
func Fn775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, be, bf, bg, bh, bi, c, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, f, j, g, p, k, q, E, F, ay, az, bt, bu, bv, bw, bx int32
	var by, bz, r, bA, bB, aA, ah, aB, bC, bD, bE, G, H, bF, aC, aD int32
	var bG, bH, bI, bJ, bK, ai, bL, bM, bN, I, J, aE, bO, bP, bQ, bR int32
	var bS, bT, bU, aF, bV, bW, aG, s, bX, aH, bY, bZ, aj, b0, b1, b2 int32
	var b3, aI, b4, b5, aJ, ak, b6, b7, b8, b9, ca, cb, al, cc, cd, ce int32
	var aK, cf, K, cg, L, ch, ci, aL, am, aM, cj, ck, cl, N, t, cm int32
	var an, cn, co, cp, cq, cr, u, cs, ct, cu, cv, cw, e, v, h, aN int32
	var l, cx, cy, cz, cA, cB, cC, cD, w, cE, x, cF, cG, ao, ap, cH int32
	var aO, cI, cJ, n, cK, aP, cL, i, y, cM, cN, cO, aQ, cP, cQ, aR int32
	var cR, aq, cS, cT, O, cU, cV, cW, aS, aT, cX, z, P, Q, cY, cZ int32
	var c0, R, S, T, U, c1, c2, c3, c4, c5, c6, A, c7, c8, c9, V int32
	var aU, da, ar, db, o, W, dc, dd, aV, de, df, dg, dh, di, dj, dk int32
	var dl, X, dm, dn, do, dp, dq, dr, ds, dt, aW, aX, du, dv, aY, dw int32
	var dx, dy, dz, dA, dB, aZ, dC, dD, dE, dF, dG, a0, dH, a1, as, dI int32
	var a2, a3, dJ, at, dK, dL, dM, a4, dN, dO, dP, a5, dQ, Y, Z, aa int32
	var dR, dS, dT, dU, dV, dW, d, dX, dY, dZ int32
	var a6, d0, d1, B, C, d2, a7, ab, d3, d4, D, a8, au, av, aw, a9 int64
	var ac, ba, d5, ad, bb, bc, d6, d7, d8, ax, bd, ae, af int64
	_ = cN
	ag = 0
	a6 = 0
	be = m.G1
	if be == 2 {
		goto j
	}
	f = l0
	j = l1
	g = l2
	p = l3
	k = l4
	q = l5
	E = l6
	F = l7
	ay = ag
	az = ag
	B = a6
	C = a6
k:
	bt = m.G1
	if bt == 2 {
		goto l
	}
	r = ag
m:
	bA = m.G1
	if bA == 0 {
		goto n
	}
	G = ay
	H = az
o:
	bF = m.G1
	aC = 0
	if base.B2i32(bF == aC)|base.B2i32(r == aC) != 0 {
		goto p
	}
	K = G
q:
	cg = m.G1
	if cg != 0 {
		goto r
	}
	L = base.B2i32(K != 2)
s:
	ch = m.G1
	if ch == 0 {
		goto t
	}
	N = K
	t = L
u:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
	ar = N
w:
	db = m.G1
	if db == 0 {
		a2 = ar
		a3 = t
		ab = 0
		goto x
	}
	o = ar
	W = t
y:
	dc = m.G1
	dd = m.G1
	if dd != 0 {
		goto z
	}
	aV = base.B2i32(o&1 == 0)
A:
	if dc|aV != 0 {
		goto B
	}
	as = o >> 1
C:
	dI = m.G1
	if dI != 0 {
		goto D
	}
	d2 = base.I64_div_u_s(base.I64_extend_i32_u(as)+8, int64(9))
	a7 = d2
E:
	a2 = as
	a3 = W
	ab = a7
x:
	dJ = m.G1
	if dJ == 0 {
		goto F
	}
	a4 = a2
	ax = B
G:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(r == 3) != 0 {
		goto H
	}
	a5 = f
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 56
	bi = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	br = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d0 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	d1 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = bj
	j = bs
	g = bk
	p = bl
	k = bm
	q = bn
	E = bo
	F = bp
	ay = bq
	az = br
	B = d0
	C = d1
	goto k
a:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = aa
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ae
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = af
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 56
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
	r = bz
	goto m
n:
	bB = m.G0
	aA = 16
	ah = bB - aA
	m.G0 = ah
	m.StepsLeft = b - 1
	aB = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aB
	bC = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	m.G0 = ah + aA
	bE = *(*int32)(unsafe.Add(a, _consts[9]))
	G = bD
	H = bE
	goto o
p:
	aD = 0
	bG = m.G1
	if bG == 2 {
		goto K
	}
	I = G
	J = H
	aE = aD
L:
	bO = m.G1
	if bO == 2 {
		goto M
	}
	aF = aD
N:
	bV = m.G1
	if bV == 0 {
		goto O
	}
	s = aE
P:
	bX = m.G1
	aH = 0
	if base.B2i32(bX == aH)|base.B2i32(aF == aH) != 0 {
		goto Q
	}
	aj = I
R:
	b0 = m.G1
	if b0 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cf = m.G1
	if cf == 1 {
		Y = G
		Z = H
		ae = B
		af = C
		aa = 0
		goto a
	}
	K = aK
	goto q
K:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(ai)))
	bM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	I = bL
	J = bM
	aE = bN
	goto L
T:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(al))) = I
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = s
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	aK = 0
	goto f
M:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aF = bU
	goto N
O:
	bW = m.G0
	aG = bW - 16
	m.G0 = aG
	s = aG
	goto P
Q:
	m.StepsLeft = b - 1
	bY = Fn5144(m, I, 27882368)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto T
	}
	aj = bY
	goto R
S:
	if J == 3249 {
		goto U
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aj+24)))
	aI = *(*int32)(unsafe.Add(a, uint32(b3+48)))
	if aI == 0 {
		ak = 2
		goto g
	}
	m.StepsLeft = b - 1
	b4 = Fn10069(m, aI, J, s+12)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if b4 != 0 {
		goto V
	}
	aJ = 2
W:
	ak = aJ
g:
	m.G0 = s + 16
	aK = ak
	goto f
U:
	b1 = *(*int32)(unsafe.Add(a, uint32(aj+24)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+52)))
	ak = b2
	goto g
V:
	aJ = b5
	goto W
r:
	L = H
	goto s
t:
	if L != 0 {
		o = K
		W = L
		goto y
	}
	ci = m.G0
	aL = 16
	am = ci - aL
	m.G0 = am
	m.StepsLeft = b - 1
	aM = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aM
	cj = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+8)))
	m.G0 = am + aL
	cl = *(*int32)(unsafe.Add(a, _consts[9]))
	N = ck
	t = cl
	goto u
v:
	an = 0
	cn = m.G1
	if cn == 2 {
		goto X
	}
	e = N
	v = t
	h = 1
	aN = an
	l = an
Y:
	cx = m.G1
	if cx == 2 {
		goto Z
	}
	w = an
aa:
	cE = m.G1
	if cE != 0 {
		goto ab
	}
	x = base.B2i32(e == 0)
ac:
	cF = m.G1
	if cF == 0 {
		goto ad
	}
	ap = x
ae:
	cH = m.G1
	aO = 0
	if base.B2i32(cH == aO)|base.B2i32(w == aO) != 0 {
		goto af
	}
	n = ap
ag:
	cK = m.G1
	if cK == 0 {
		goto ah
	}
	i = e
	y = l
ai:
	cM = m.G1
	if cM|y == 0 {
		goto aj
	}
	cO = m.G1
	if i != 0 {
		goto ak
	}
	aQ = 1
al:
	if aQ != 0 {
		goto am
	}
	O = i
an:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(w == 2) != 0 {
		goto ao
	}
	aS = O
ap:
	aT = aS
aq:
	cX = m.G1
	if cX == 0 {
		goto ar
	}
	z = aT
	P = n
	Q = y
e:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(w == 3) != 0 {
		goto as
	}
at:
	c0 = m.G1
	if c0 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aU = 1
	da = m.G1
	if da == aU {
		Y = N
		Z = t
		ae = B
		af = C
		aa = aU
		goto a
	}
	ar = V
	goto w
X:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 20
	cr = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = cs
	v = cw
	h = ct
	aN = cu
	l = cv
	goto Y
c:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = U
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(A))) = R
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = T
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 20
	V = 0
	goto b
Z:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	w = cD
	goto aa
ab:
	x = aN
	goto ac
ad:
	if x != 0 {
		z = e
		P = x
		Q = l
		goto e
	}
	if e&3 != 0 {
		z = e
		P = x
		Q = l
		goto e
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ao = cG & 8
	if ao != 0 {
		z = e
		P = ao
		Q = l
		goto e
	}
	ap = ao
	goto ae
af:
	m.StepsLeft = b - 1
	cI = Fn5144(m, e, 27882368)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		R = e
		S = ap
		T = l
		U = 0
		goto c
	}
	n = cI
	goto ag
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if v != 3249 {
		cL = *(*int32)(unsafe.Add(a, uint32(aP+48)))
		i = cL
		y = base.B2i32(h != 2)
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aP+52))) = h
	V = h
	goto b
aj:
	if i == 0 {
		aT = i
		goto aq
	}
	m.StepsLeft = b - 1
	cN = Fn10072(m, i, v)
	a = m.M
	b = m.StepsLeft
	V = h
	goto b
ak:
	aQ = cO
	goto al
am:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(w == 1) != 0 {
		goto av
	}
	aq = i
aw:
	cS = m.G1
	if cS == 0 {
		goto ax
	}
ay:
	O = aq
	goto an
av:
	m.StepsLeft = b - 1
	cQ = Fn10064(m, 0)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cR = m.G1
	if cR == aR {
		R = i
		S = n
		T = y
		U = aR
		goto c
	}
	aq = cQ
	goto aw
ax:
	cT = *(*int32)(unsafe.Add(a, uint32(n+24)))
	*(*int32)(unsafe.Add(a, uint32(cT+48))) = aq
	goto ay
ao:
	m.StepsLeft = b - 1
	cV = Fn10070(m, O, v, h)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		R = O
		S = n
		T = y
		U = 2
		goto c
	}
	aS = cV
	goto ap
ar:
	V = h
	goto b
as:
	m.StepsLeft = b - 1
	Fn5242(m, z, 25196699, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		R = z
		S = P
		T = Q
		U = 3
		goto c
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aV = W
	goto A
B:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(r == 2) != 0 {
		goto az
	}
	a1 = o
aA:
	as = a1
	goto C
az:
	df = m.G1
	if df == 2 {
		goto aB
	}
	X = o
aC:
	dm = m.G1
	dn = m.G1
	if dn == 2 {
		goto aD
	}
	aW = 0
aE:
	if base.B2i32(dm == 0)|base.B2i32(aW == 0) != 0 {
		goto aF
	}
	aY = X
aG:
	dw = m.G1
	if dw == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dH = m.G1
	if dH == 1 {
		Y = o
		Z = W
		ae = B
		af = C
		aa = 2
		goto a
	}
	a1 = a0
	goto aA
aB:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	X = dl
	goto aC
aI:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = aX
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + aZ
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = X
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + aZ
	a0 = 0
	goto h
aD:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aW = dt
	goto aE
aF:
	aX = 0
	m.StepsLeft = b - 1
	du = Fn7510(m, X, aX)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aI
	}
	aY = du
	goto aG
aH:
	a0 = aY
	goto h
D:
	a7 = C
	goto E
F:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(F))) = at
	*(*int32)(unsafe.Add(a, uint32(E))) = at
	d3 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	d4 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	D = d3 - d4
	a8 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	au = D + a8
	av = *(*int64)(unsafe.Add(a, uint32(f)+8))
	dK = base.B2i32(uint64(au) < uint64(av))
	if uint64(au) < uint64(av) {
		goto aJ
	}
	aw = au
aK:
	a9 = *(*int64)(unsafe.Add(a, uint32(g)))
	ac = a9 - 1
	if uint64(ac) < uint64(aw) {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = a8
	d6 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = d6
	*(*int64)(unsafe.Add(a, uint32(q))) = aw + 1
d:
	d7 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = d8
	a4 = dK
	ax = D
	goto G
aJ:
	aw = av
	goto aK
aL:
	*(*int64)(unsafe.Add(a, uint32(q))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(f)+8))
	d5 = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(d5) <= uint64(ba) {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = ba
i:
	ad = *(*int64)(unsafe.Add(a, uint32(g)))
	bb = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if uint64(ad) <= uint64(D+bb) {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = bb
	goto d
aM:
	*(*int64)(unsafe.Add(a, uint32(p))) = ac
	if uint64(ab) < uint64(ac) {
		goto i
	}
	dL = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ac)<<2+f)+28))
	*(*int32)(unsafe.Add(a, uint32(E))) = dL
	goto i
aN:
	if !(uint64(D+1) <= uint64(ad)) {
		*(*int64)(unsafe.Add(a, uint32(k))) = -1
		goto d
	}
	bc = ad + (D ^ -1)
	*(*int64)(unsafe.Add(a, uint32(k))) = bc
	if uint64(ab) < uint64(ad-1) {
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bc)<<2+j)+28))
	*(*int32)(unsafe.Add(a, uint32(F))) = dM
	goto d
H:
	m.StepsLeft = b - 1
	dO = Fn666(m, g, 1)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		Y = a4
		Z = a3
		ae = ax
		af = ab
		aa = 3
		goto a
	}
	a5 = dO
	goto I
J:
	if a5 != 0 {
		goto aO
	}
	bd = -1
aP:
	m.StepsLeft = b
	return bd
aO:
	bd = ax
	goto aP
}
func Fn1121(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bD, bE, bF, bG, bH, u, bI, bJ, bK, bL, bM, bN, c, d, aP int32
	var aQ, B, C, bO, bP, bQ, bR, bS, bT, bU, h, bV, bW, aj, R, i int32
	var bX, aR, aS, bY, aT, aU, ak, S, T, bZ, U, al, am, b0, aV, b1 int32
	var b2, aW, b3, aX, b4, aY, e, r, j, b5, b6, b7, v, b8, aZ, b9 int32
	var ca, cb, cc, cd, an, ce, cf, cg, w, ao, ap, ch, ci, cj, ck, cl int32
	var cm, cn, aq, co, cp, cq, a0, a1, ar, a2, a3, as, cr, a4, cs, ct int32
	var at, cu, cv, au, cw, cx, a5, cy, a6, cz, a7, a8, cA, cB, cC, cD int32
	var cE, cF, av, cG, cH, cI, a9, ba, cJ, D, cK, cL, V, cM, W, cN int32
	var cO, cP, cQ, cR, aw, cS, cT, cU, E, bb, bc, cV, cW, cX, cY, cZ int32
	var c0, c1, F, c2, c3, bd, be, s, bf, G, c4, c5, c6, bg, c7, c8 int32
	var ax, c9, X, da, H, db, dc, bh, dd, Y, de, bi, df, Z, dg, dh int32
	var di, ay, dj, az, dk, dl, dm, aa, ab, ac, dn, do, dp, dq, dr, ds int32
	var aA, dt, du, dv, bj, dw, bk, aB, t, g, dx, f, dy, ad, dz, dA int32
	var dB, dC, dD, dE, dF, aC, dG, dH, bl, dI, dJ, bm, aD, dK, bn, dL int32
	var dM, dN, bo, dO, dP, bp, dQ, dR, dS, dT, dU, bq, dV, ae, dW, af int32
	var dX, dY, dZ, ag, d0, I, J, K, L, d1, d2, d3, x, N, O, P int32
	var d4, br, d5, d6, d7, d8, d9, aE, ea, eb, ec, Q, aF, bs, ed, ee int32
	var ef, eg, eh, ei, ej, aG, ek, el, ah, bt, em, bu, bv, en, eo, ep int32
	var eq, aH, er, bw, es, et, bx, by, eu, ev, ew, ex, ey, ez, aI, eA int32
	var eB, eC, eD, eE, aJ, aK, aL, aM, eF, eG, ai, eH, eI, eJ, bz, bA int32
	var aN, bB, bC, eK, eL, eM, aO, eN, eO, eP, k, l, n, o, p, q int32
	var eQ, eR, eS, eT, eU, eV, y, eW, eX, eY int32
	var z int64
	A = 0
	bD = m.G1
	if bD == 2 {
		goto n
	}
	c = l0
	d = l1
	aP = A
	aQ = A
	B = A
	C = A
o:
	bO = m.G1
	if bO == 2 {
		goto p
	}
	h = A
q:
	bV = m.G1
	if bV == 0 {
		goto r
	}
	R = aP
	i = aQ
s:
	bX = m.G1
	if bX == 0 {
		goto t
	}
	ak = R
	S = B
	T = C
u:
	bZ = m.G1
	if bZ == 0 {
		goto v
	}
	am = ak
w:
	b0 = m.G1
	aV = 0
	if base.B2i32(b0 == aV)|base.B2i32(h == aV) != 0 {
		goto x
	}
y:
	b2 = m.G1
	if b2 == 0 {
		goto z
	}
	aW = am
A:
	b3 = m.G1
	if b3 == 0 {
		goto B
	}
	e = aW
	r = S
	j = T
C:
	b5 = m.G1
	if b5 == 0 {
		goto D
	}
	v = r
E:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 1) != 0 {
		goto F
	}
	D = d
G:
	cK = m.G1
	if cK == 0 {
		goto H
	}
	V = D
I:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 2) != 0 {
		goto J
	}
	bk = j
K:
	aB = V
	t = v
	g = bk
e:
	dx = m.G1
	if dx != 0 {
		goto L
	}
	f = i + 4
M:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(h == 3) != 0 {
		goto N
	}
	ae = f
O:
	dW = m.G1
	if dW == 0 {
		goto P
	}
	af = ae
Q:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
	ag = af
S:
	d0 = m.G1
	if d0 == 0 {
		goto T
	}
	I = ag
	J = e
	K = t
	L = g
c:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(h == 5) != 0 {
		goto U
	}
V:
	d3 = m.G1
	if d3 == 0 {
		goto W
	}
	x = I
	N = J
	O = K
	P = L
d:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(h == 6) != 0 {
		goto X
	}
Y:
	eE = m.G1
	if eE == 0 {
		goto Z
	}
	aJ = x
	aK = N
	aL = O
	aM = P
aa:
	eF = m.G1
	if eF == 0 {
		goto ab
	}
	ai = c
ac:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(h == 7) != 0 {
		goto ad
	}
ae:
	eJ = m.G1
	if eJ == 0 {
		goto af
	}
	bz = ai
	bA = aJ
	aN = aK
	bB = aL
	bC = aM
ag:
	eK = m.G1
	if eK == 0 {
		goto ah
	}
	aO = bz
ai:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(h == 8) != 0 {
		goto aj
	}
ak:
	eP = m.G1
	if eP == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 24
	bH = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bI
	d = bN
	aP = bJ
	aQ = bK
	B = bL
	C = bM
	goto o
a:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = q
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = p
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 24
	m.StepsLeft = b
	return 0
p:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	h = bU
	goto q
r:
	bW = m.G0
	aj = bW + -64
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+60)) = d
	R = base.B2i32(c == 0)
	i = aj
	goto s
t:
	if R != 0 {
		I = d
		J = R
		K = B
		L = C
		goto c
	}
	aR = c & 3
	if aR != 0 {
		I = d
		J = aR
		K = B
		L = C
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	bY = base.B2i32(aS&31 != 12)
	if aS&31 != 12 {
		I = d
		J = bY
		K = B
		L = C
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = aT & -2
	ak = aU
	S = aU
	T = aT
	goto u
v:
	U = ak
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 25647480 {
		aW = U
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(U)+52))
	if al != 0 {
		U = al
		goto am
	}
	am = al
	goto w
x:
	m.StepsLeft = b - 1
	Fn5139(m, S, 25647480)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		k = c
		l = d
		n = am
		o = S
		p = T
		q = 0
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aX = c + 20
	if T&1 == 0 {
		goto an
	}
	aY = aX
ao:
	e = aY
	r = base.B2i32(d == 2)
	j = 0
	goto C
an:
	b4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = b4
	goto ao
D:
	if r != 0 {
		aB = d
		t = r
		g = j
		goto e
	}
	if d == 0 {
		x = d
		N = e
		O = r
		P = j
		goto d
	}
	if d&3 != 0 {
		x = d
		N = e
		O = r
		P = j
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b6&31 != 5 {
		x = d
		N = e
		O = r
		P = j
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[10]))
	v = b7
	goto E
F:
	aZ = 0
	b9 = m.G1
	if b9 == 2 {
		goto ap
	}
	w = d
	ao = v
	ap = aZ
aq:
	ch = m.G1
	if ch == 2 {
		goto ar
	}
	aq = aZ
as:
	co = m.G1
	cp = m.G1
	if cp != 0 {
		goto at
	}
	cq = *(*int32)(unsafe.Add(a, uint32(w)))
	a0 = 127
	a1 = int32(uint32(cq)>>22) & a0
	ar = a1
	a2 = base.B2i32(a1 != a0)
au:
	if a2 != 0 {
		goto av
	}
	a3 = 1
aw:
	as = 0
	cr = m.G1
	if base.B2i32(cr == as)|base.B2i32(aq == as) != 0 {
		goto ax
	}
	a4 = as
ay:
	if a4 != 0 {
		goto az
	}
	at = ar
aA:
	cu = m.G1
	if cu == 0 {
		goto aB
	}
	au = at
aC:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(aq == 1) != 0 {
		goto aD
	}
	a6 = w
aE:
	cz = m.G1
	if cz == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ba = 1
	cJ = m.G1
	if cJ == ba {
		k = c
		l = d
		n = e
		o = v
		p = j
		q = ba
		goto a
	}
	D = a9
	goto G
ap:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 12
	cd = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(an)))
	cf = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(an)+4))
	w = ce
	ao = cg
	ap = cf
	goto aq
g:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = a8
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(av))) = w
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = a7
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	a9 = 0
	goto f
ar:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aq = cn
	goto as
at:
	ar = ap
	a2 = ap
	goto au
av:
	a3 = co
	goto aw
ax:
	a4 = a3
	goto ay
az:
	m.StepsLeft = b - 1
	cs = Fn4623(m, w)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		a7 = ar
		a8 = 0
		goto g
	}
	at = cs
	goto aA
aB:
	m.StepsLeft = b - 1
	cv = Fn4630(m, at)
	a = m.M
	b = m.StepsLeft
	au = cv
	goto aC
aD:
	m.StepsLeft = b - 1
	cx = Fn9590(m, w, au, ao, 0, 2)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cy = m.G1
	if cy == a5 {
		a7 = au
		a8 = a5
		goto g
	}
	a6 = cx
	goto aE
aF:
	a9 = a6
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = D
	cL = base.B2i32(D == 2)
	if D == 2 {
		aB = cL
		t = v
		g = j
		goto e
	}
	V = i + 60
	goto I
J:
	W = 0
	cN = m.G1
	if cN == 2 {
		goto aG
	}
	E = V
	bb = W
	bc = W
aH:
	cV = m.G1
	if cV == 2 {
		goto aI
	}
	F = W
aJ:
	c2 = m.G1
	if c2 == 0 {
		goto aK
	}
	s = bb
	bf = W
	G = bc
aL:
	c4 = m.G1
	if c4 == 0 {
		goto aM
	}
aN:
	c6 = m.G1
	bg = 0
	if base.B2i32(c6 == bg)|base.B2i32(F == bg) != 0 {
		goto aO
	}
	ax = s
aP:
	c9 = m.G1
	if c9 == 0 {
		goto aQ
	}
aR:
	X = ax
aS:
	da = m.G1
	if da != 0 {
		goto aT
	}
	H = G + 12
aU:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(F == 1) != 0 {
		goto aV
	}
	Y = X
aW:
	de = m.G1
	if de == 0 {
		goto aX
	}
	Z = Y
aY:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(F == 2) != 0 {
		goto aZ
	}
a0:
	di = m.G1
	if di == 0 {
		goto a1
	}
	ay = Z
a2:
	dj = m.G1
	if dj == 0 {
		goto a3
	}
	az = ay
a4:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(F == 3) != 0 {
		goto a5
	}
a6:
	dm = m.G1
	if dm == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dw = m.G1
	if dw == 1 {
		k = c
		l = V
		n = e
		o = v
		p = j
		q = 2
		goto a
	}
	bk = bj
	goto K
aG:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 12
	cR = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(aw)))
	cT = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	E = cS
	bb = cT
	bc = cU
	goto aH
b:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = ac
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aa
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = G
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	bj = 0
	goto h
aI:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	F = c1
	goto aJ
aK:
	c3 = m.G0
	bd = c3 - 16
	m.G0 = bd
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	s = be
	bf = base.B2i32(be == 0)
	G = bd
	goto aL
aM:
	if bf != 0 {
		goto i
	}
	if s&3 != 0 {
		goto i
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if c5&31 == 5 {
		X = s
		goto aS
	}
i:
	goto aN
aO:
	m.StepsLeft = b - 1
	c7 = Fn7699(m, s, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		aa = E
		ab = s
		ac = 0
		goto b
	}
	ax = c7
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(E))) = ax
	goto aR
aT:
	H = E
	goto aU
aV:
	m.StepsLeft = b - 1
	dc = Fn9659(m, X, H)
	a = m.M
	b = m.StepsLeft
	bh = 1
	dd = m.G1
	if dd == bh {
		aa = H
		ab = X
		ac = bh
		goto b
	}
	Y = dc
	goto aW
aX:
	if Y != 0 {
		ay = Y
		goto a2
	}
	bi = *(*int32)(unsafe.Add(a, _consts[11]))
	df = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if df != 0 {
		az = bi
		goto a4
	}
	Z = bi
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5099(m, Z, 25258388, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		aa = H
		ab = Z
		ac = 2
		goto b
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.G0 = G + 16
	bj = ay
	goto h
a5:
	m.StepsLeft = b - 1
	Fn5099(m, az, 25221314, 0)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		aa = H
		ab = az
		ac = 3
		goto b
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	f = aB
	goto M
N:
	ad = 0
	dz = m.G1
	if dz == 2 {
		goto a8
	}
	aC = ad
a9:
	dG = m.G1
	dH = m.G1
	if dH != 0 {
		goto ba
	}
	bl = base.B2i32(f == 0)
bb:
	if dG|bl == 0 {
		goto bc
	}
	dK = m.G1
	bn = 0
	if base.B2i32(dK == bn)|base.B2i32(aC == bn) != 0 {
		goto bd
	}
be:
	dM = m.G1
	if dM == 0 {
		goto bf
	}
bg:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(aC == 1) != 0 {
		goto bh
	}
bi:
	dP = m.G1
	if dP == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dV = m.G1
	if dV == 1 {
		k = c
		l = f
		n = e
		o = t
		p = g
		q = 3
		goto a
	}
	ae = bq
	goto O
k:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bp
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	bq = 0
	goto j
a8:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	aC = dF
	goto a9
ba:
	bl = ad
	goto bb
bc:
	if g == 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	dI = Fn12754(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dJ = Fn299(m, g, dI)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		aD = ad
		goto l
	}
	m.StepsLeft = b - 1
	bm = Fn12751(m, g)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		aD = ad
		goto l
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bm
	aD = 1
l:
	bq = aD
	goto j
bd:
	m.StepsLeft = b - 1
	Fn12616(m, 25178690, 25299534, 802, 25255286)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bp = 0
		goto k
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	m.StepsLeft = b - 1
	Fn12616(m, 25214924, 25299534, 803, 25255286)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dO = m.G1
	if dO == bo {
		bp = bo
		goto k
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if ae == 0 {
		aJ = ae
		aK = e
		aL = t
		aM = g
		goto aa
	}
	af = i + 4
	goto Q
R:
	m.StepsLeft = b - 1
	dY = Fn829(m, e, af)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		k = c
		l = af
		n = e
		o = t
		p = g
		q = 4
		goto a
	}
	ag = dY
	goto S
T:
	if ag == 0 {
		bz = c
		bA = ag
		aN = e
		bB = t
		bC = g
		goto ag
	}
	m.G0 = i - -64
	m.StepsLeft = b
	return c
U:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25215435)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		k = c
		l = I
		n = J
		o = K
		p = L
		q = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	br = 0
	d5 = m.G1
	if d5 == 2 {
		goto bk
	}
	Q = x
	aF = 5
	bs = br
bl:
	ed = m.G1
	if ed == 2 {
		goto bm
	}
	aG = br
bn:
	ek = m.G1
	el = m.G1
	if el != 0 {
		goto bo
	}
	ah = base.B2i32(Q != 10)
bp:
	if ah != 0 {
		goto bq
	}
	bt = 1
br:
	if bt != 0 {
		goto bs
	}
bt:
	ep = m.G1
	if ep == 0 {
		goto bu
	}
	aH = ah
bv:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(aG == 1) != 0 {
		goto bw
	}
bx:
	et = m.G1
	if et == 0 {
		goto by
	}
bz:
	eD = m.G1
	if eD == 1 {
		k = c
		l = x
		n = N
		o = O
		p = P
		q = 6
		goto a
	}
	goto Y
bk:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 12
	d9 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(aE)))
	eb = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	Q = ea
	aF = eb
	bs = ec
	goto bl
m:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = by
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = Q
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bx
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 12
	goto bz
bm:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	aG = ej
	goto bn
bo:
	ah = bs
	goto bp
bq:
	bt = ek
	goto br
bs:
	em = m.G1
	bu = 0
	if base.B2i32(em == bu)|base.B2i32(aG == bu) != 0 {
		goto bA
	}
bB:
	eo = m.G1
	if eo == 0 {
		goto bC
	}
	goto bt
bA:
	bv = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, bv)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		bx = ah
		by = bv
		goto m
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	m.StepsLeft = b - 1
	eq = Fn5143(m, Q)
	a = m.M
	b = m.StepsLeft
	aH = eq
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn5142(m, Q, aH, aF)
	a = m.M
	b = m.StepsLeft
	bw = 1
	es = m.G1
	if es == bw {
		bx = aH
		by = bw
		goto m
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	eG = *(*int32)(unsafe.Add(a, _consts[12]))
	ai = eG
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5099(m, ai, 25178472, 0)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		k = ai
		l = aJ
		n = aK
		o = aL
		p = aM
		q = 7
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	eL = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = eL
	eM = *(*int32)(unsafe.Add(a, _consts[12]))
	aO = eM
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5099(m, aO, 25209015, i)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		k = aO
		l = bA
		n = aN
		o = bB
		p = bC
		q = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aZ, a0, a1, a2, a3, d, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, e, L, N, O, j, ah, ai, aj, ak, al, be, bf, bg, bh, bi int32
	var bj, bk, k, bl, P, am, an, bm, Q, ao, bn, R, ap, q, f, r int32
	var s, l, bo, bp, n, bq, aq, ar, br, bs, bt, bu, bv, S, bw, bx int32
	var by, T, t, as, bz, u, bA, bB, bC, bD, bE, bF, bG, bH, at, bI int32
	var bJ, v, bK, bL, au, bM, av, bN, bO, bP, bQ, bR, bS, U, bT, bU int32
	var bV, aw, bW, i, bX, ax, ay, bY, bZ, b0, az, V, b1, b2, w, W int32
	var aA, aB, aC, b3, X, aD, b4, aE, Y, aF, o, b5, b6, x, y, b7 int32
	var Z, b8, b9, ca, cb, cc, z, cd, ce, cf, cg, A, B, aG, aH, ch int32
	var ci, cj, ck, cl, cm, cn, aI, co, cp, aJ, cq, aa, C, cr, aK, cs int32
	var ct, ab, cu, aL, cv, cw, cx, cy, cz, cA, cB, D, cC, cD, cE, aM int32
	var aN, cF, aO, ac, E, p, cG, cH, F, cI, cJ, cK, c, cL, aP, cM int32
	var cN, aQ, ad, aR, cO, aS, cP, cQ, cR, cS, cT, aT, cU, cV, ae, aU int32
	var cW, cX, cY, cZ, c0, c1, c2, aV, c3, c4, G, c5, af, ag, c6, aW int32
	var c7, c8, c9, da, db, dc, dd, de, aX, df, dg, dh, di, dj, H, I int32
	var J, K, dk, dl, dm, dn, do, dp, g, dq, dr, ds int32
	var aY, dt, du int64
	h = 0
	aZ = m.G1
	if aZ == 2 {
		goto g
	}
	e = l0
	L = l1
	N = l2
	O = l3
	j = l4
	ah = h
	ai = h
	aj = h
	ak = h
	al = h
h:
	be = m.G1
	if be == 2 {
		goto i
	}
	k = h
j:
	bl = m.G1
	if bl == 0 {
		goto k
	}
	q = ah
	f = ai
	r = aj
	s = ak
	l = al
l:
	bo = m.G1
	if bo == 0 {
		goto m
	}
	n = q
n:
	bq = m.G1
	aq = 0
	if base.B2i32(bq == aq)|base.B2i32(k == aq) != 0 {
		goto o
	}
	i = r
p:
	bX = m.G1
	if bX == 0 {
		goto q
	}
	x = n
	y = f
r:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	aO = i
t:
	ac = x
	E = y
	p = aO
b:
	cG = m.G1
	if cG == 0 {
		goto u
	}
	F = ac
v:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
	c = F
x:
	cL = m.G1
	if cL == 0 {
		goto y
	}
	aQ = c
	ad = E
	aR = p
z:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	dj = m.G1
	if dj == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 40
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
	bc = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = a4
	L = bd
	N = a5
	O = a6
	j = a7
	ah = a8
	ai = a9
	aj = bb
	ak = ba
	al = bc
	goto h
a:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = K
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = l
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 40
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
	k = bk
	goto j
k:
	P = 0
	am = *(*int32)(unsafe.Add(a, uint32(e)+128))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 2 <= uint32(an) {
		goto D
	}
	Q = P
E:
	ao = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if 2 <= uint32(ao) {
		goto F
	}
	R = P
G:
	ap = Q + R
	q = base.B2i32(ap <= 0)
	f = Q
	r = P
	s = R
	l = ap
	goto l
D:
	bm = *(*int32)(unsafe.Add(a, uint32(an)+4))
	Q = bm
	goto E
F:
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	R = bn
	goto G
m:
	if q != 0 {
		ac = q
		E = f
		p = r
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+204))
	n = bp
	goto n
o:
	ar = 0
	br = m.G1
	if br == 2 {
		goto H
	}
	T = n
	t = l
	as = ar
I:
	bz = m.G1
	if bz != 0 {
		goto J
	}
	u = t<<2 + 8
K:
	bA = m.G1
	bB = m.G1
	if bB == 2 {
		goto L
	}
	at = ar
M:
	if base.B2i32(bA == 0)|base.B2i32(at == 0) != 0 {
		goto N
	}
	v = u
O:
	bK = m.G1
	if bK == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		H = n
		I = f
		J = r
		K = 0
		goto a
	}
	i = aw
	goto p
Q:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = u
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 12
	aw = 0
	goto c
H:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(S)))
	bx = *(*int32)(unsafe.Add(a, uint32(S)+4))
	by = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = bw
	t = bx
	as = by
	goto I
J:
	u = as
	goto K
L:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	at = bH
	goto M
N:
	m.StepsLeft = b - 1
	bI = Fn5838(m, u)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto Q
	}
	v = bI
	goto O
P:
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	au = bL + 8
	bM = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	av = v + 4
	*(*int32)(unsafe.Add(a, uint32(av))) = t
	*(*int32)(unsafe.Add(a, uint32(au))) = v
	aw = av
	goto c
q:
	if 1073741824 <= uint32(f) {
		aQ = n
		ad = f
		aR = i
		goto z
	}
	ax = i + 4
	if f == 0 {
		goto d
	}
	ay = f << 2
	if ay == 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+128))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	base.MemoryCopy(m, ax, b0, ay)
d:
	if 0 < s {
		goto R
	}
	o = f
S:
	b5 = base.B2i32(l <= o)
	if l <= o {
		ac = b5
		E = o
		p = i
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+204))
	x = b6
	y = o
	goto r
R:
	az = *(*int32)(unsafe.Add(a, uint32(e)+128))
	V = *(*int32)(unsafe.Add(a, uint32(az)))
	b1 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	w = f
	W = h
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 2
	aB = *(*int32)(unsafe.Add(a, uint32(b2+W<<(uint(aA)%32))))
	if uint32(V) < uint32(aA) {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aC <= 0 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(V)))
	X = b3
	aD = aC
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if aB == b4 {
		Y = w
		goto V
	}
	aE = aD - 1
	if aE != 0 {
		X = X + 4
		aD = aE
		goto U
	}
e:
	*(*int32)(unsafe.Add(a, uint32(ax+w<<2))) = aB
	Y = w + 1
V:
	aF = W + 1
	if aF != s {
		w = Y
		W = aF
		goto T
	}
	o = Y
	goto S
s:
	Z = 0
	b8 = m.G1
	if b8 == 2 {
		goto W
	}
	A = x
	B = y
	aG = Z
	aH = Z
X:
	ch = m.G1
	if ch == 2 {
		goto Y
	}
	aI = Z
Z:
	co = m.G1
	if co == 0 {
		goto aa
	}
	aa = aG
	C = aH
ab:
	cr = m.G1
	aK = 0
	if base.B2i32(cr == aK)|base.B2i32(aI == aK) != 0 {
		goto ac
	}
	ab = C
ad:
	cu = m.G1
	if cu == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = 1
	cF = m.G1
	if cF == aN {
		H = x
		I = y
		J = i
		K = aN
		goto a
	}
	aO = aM
	goto t
W:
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
	B = ce
	aG = cg
	aH = cf
	goto X
af:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(D))) = A
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aa
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	aM = 0
	goto f
Y:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aI = cn
	goto Z
aa:
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	aJ = 8
	cq = *(*int32)(unsafe.Add(a, uint32(cp+aJ)))
	aa = B<<2 + aJ
	C = cq
	goto ab
ac:
	m.StepsLeft = b - 1
	cs = Fn5860(m, C, aa)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto af
	}
	ab = cs
	goto ad
ae:
	aL = ab + 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = B
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(cv+8))) = ab
	aM = aL
	goto f
u:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+204))
	F = cH
	goto v
w:
	m.StepsLeft = b - 1
	cJ = Fn7443(m, F, 0, 40, 4)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		H = F
		I = E
		J = p
		K = 2
		goto a
	}
	c = cJ
	goto x
y:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aY
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aY
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	dt = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	aP = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = aP + 1
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	cN = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cM&32767 | cN<<15
	m.StepsLeft = b
	return c
A:
	aS = 0
	cP = m.G1
	if cP == 2 {
		goto ag
	}
	ae = 4
	aU = aS
ah:
	cW = m.G1
	if cW == 2 {
		goto ai
	}
	aV = aS
aj:
	c3 = m.G1
	if c3 == 0 {
		goto ak
	}
	af = ae
	ag = aU
al:
	c6 = m.G1
	aW = 0
	if base.B2i32(c6 == aW)|base.B2i32(aV == aW) != 0 {
		goto am
	}
an:
	c8 = m.G1
	if c8 == 0 {
		goto ao
	}
ap:
	di = m.G1
	if di == 1 {
		H = aQ
		I = ad
		J = aR
		K = 3
		goto a
	}
	goto B
ag:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 8
	cT = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(aT)))
	cV = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	ae = cU
	aU = cV
	goto ah
aq:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = af
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ag
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 8
	goto ap
ai:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aV = c2
	goto aj
ak:
	c4 = m.G0
	G = c4 - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G))) = ae
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ad
	c5 = *(*int32)(unsafe.Add(a, _consts[11]))
	af = c5
	ag = G
	goto al
am:
	m.StepsLeft = b - 1
	Fn5099(m, af, 25350671, ag)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aq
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
func Fn1910(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bL, bM, bN, bO, bP, t, bQ, bR, bS, bT, bU, bV, N, aJ, ah int32
	var aK, ai, e, bW, bX, bY, bZ, b0, b1, b2, h, b3, aL, aM, aj, u int32
	var b4, aN, O, b5, b6, b7, b8, b9, ak, ca, cb, cc, f, C, aO, cd int32
	var ce, cf, cg, ch, ci, cj, D, ck, v, cl, cm, aP, aQ, aR, w, x int32
	var cn, al, aS, co, aT, cp, cq, cr, aU, cs, E, aV, F, G, ct, aW int32
	var cu, cv, aX, am, an, cw, cx, P, cy, cz, cA, aY, aZ, a0, cB, cC int32
	var ao, cD, cE, cF, Q, R, S, T, cG, cH, cI, cJ, cK, cL, ap, cM int32
	var cN, cO, a1, cP, c, cQ, a2, a3, cR, a4, cS, cT, U, H, g, cU int32
	var aq, cV, cW, cX, cY, cZ, ar, c0, c1, c2, p, a5, a6, c3, c4, c5 int32
	var c6, c7, c8, c9, a7, da, a8, a9, db, V, W, dc, ba, as, dd, de int32
	var q, df, at, bb, dg, bc, bd, dh, di, dj, dk, dl, dm, au, dn, do int32
	var dp, av, be, dq, X, dr, ds, bf, dt, du, bg, dv, dw, dx, Y, I int32
	var dy, dz, dA, Z, dB, bh, r, aa, dC, aw, ab, dD, dE, dF, bi, dG int32
	var dH, ax, ay, dI, bj, bk, az, dJ, bl, J, K, dK, bm, dL, y, dM int32
	var dN, dO, dP, dQ, z, dR, dS, dT, dU, dV, dW, d, bn, aA, bo, bp int32
	var bq, dX, dY, dZ, d0, d1, d2, d3, br, d4, d5, d6, bs, bt, bu, d7 int32
	var aB, bv, aC, d8, bw, bx, ac, L, aD, by, d9, ea, eb, aE, ec, bz int32
	var ed, ee, ef, bA, bB, eg, aF, bC, eh, ei, ej, bD, ek, el, em, en int32
	var eo, ep, eq, er, A, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int32
	var ad, ae, af, ag, eD, eE, eF, aG, eG, bE, bF, bG, bH, eH, aH, bI int32
	var bJ, bK, eI, eJ, aI, eK, eL, eM, i, j, k, l, n, o, eN, eO int32
	var eP, eQ, eR, eS, B, eT, eU, eV int32
	s = 0
	bL = m.G1
	if bL == 2 {
		goto i
	}
	N = l0
	aJ = s
	ah = s
	aK = s
	ai = s
	e = s
j:
	bW = m.G1
	if bW == 2 {
		goto k
	}
	h = s
l:
	b3 = m.G1
	if b3 == 0 {
		goto m
	}
	aj = aJ
	u = aK
n:
	b4 = m.G1
	aN = 0
	if base.B2i32(b4 == aN)|base.B2i32(h == aN) != 0 {
		goto o
	}
	c = N
p:
	cQ = m.G1
	if cQ == 0 {
		goto q
	}
	U = aj
	H = ah
	g = ai
r:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	X = U
t:
	dr = m.G1
	if dr == 0 {
		goto u
	}
v:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	bg = X
x:
	dv = m.G1
	if dv == 0 {
		goto y
	}
	Y = bg
	I = H
z:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
	Z = Y
B:
	dB = m.G1
	if dB == 0 {
		goto C
	}
	r = Z
	aa = I
D:
	dC = m.G1
	if dC == 0 {
		goto E
	}
	ab = aa
F:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
	bi = r
H:
	dG = m.G1
	if dG == 0 {
		goto I
	}
	ax = bi
	ay = ab
e:
	dI = m.G1
	if dI != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	bj = 17
K:
	bk = ay
	az = bj
L:
	dJ = m.G1
	if dJ == 0 {
		goto M
	}
	J = az
	K = bk
N:
	dK = m.G1
	if K != 0 {
		goto O
	}
	bm = 1
P:
	if bm != 0 {
		goto Q
	}
	bE = J
	bF = K
	bG = g
	bH = e
R:
	eH = m.G1
	if eH == 0 {
		goto S
	}
	aH = bE
	bI = bF
	bJ = bG
	bK = bH
T:
	eI = m.G1
	if eI == 0 {
		goto U
	}
	aI = c
V:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(h == 7) != 0 {
		goto W
	}
X:
	eM = m.G1
	if eM == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 24
	bP = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	bR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	N = bQ
	aJ = bV
	ah = bR
	aK = bS
	ai = bT
	e = bU
	goto j
a:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = o
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = n
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 24
	m.StepsLeft = b
	return 0
k:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	h = b2
	goto l
m:
	aL = m.G0
	aM = aL - 16
	m.G0 = aM
	aj = aL
	u = aM
	goto n
o:
	O = 0
	b5 = m.G1
	if b5 == 2 {
		goto Z
	}
	f = N
	C = O
	aO = O
aa:
	cd = m.G1
	if cd == 2 {
		goto ab
	}
	D = O
ac:
	ck = m.G1
	if ck != 0 {
		goto ad
	}
	v = base.B2i32(f == 0)
ae:
	cl = m.G1
	if cl == 0 {
		goto af
	}
	aR = O
	w = C
	x = v
ag:
	cn = m.G1
	if cn == 0 {
		goto ah
	}
ai:
	co = m.G1
	aT = 0
	if base.B2i32(co == aT)|base.B2i32(D == aT) != 0 {
		goto aj
	}
ak:
	cq = m.G1
	if cq == 0 {
		goto al
	}
am:
	cr = m.G1
	if cr == 0 {
		goto an
	}
	F = w
	G = x
c:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(D == 1) != 0 {
		goto ao
	}
ap:
	cv = m.G1
	if cv == 0 {
		goto aq
	}
	aX = f
	am = F
	an = G
ar:
	cw = m.G1
	if cw == 0 {
		goto as
	}
	P = aX
at:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(D == 2) != 0 {
		goto au
	}
av:
	cA = m.G1
	if cA == 0 {
		goto aw
	}
	aY = P
	aZ = am
	a0 = an
ax:
	cB = m.G1
	if cB == 0 {
		goto ay
	}
	ao = aY
az:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(D == 3) != 0 {
		goto aA
	}
aB:
	cF = m.G1
	if cF == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cP = m.G1
	if cP == 1 {
		i = N
		j = aj
		k = ah
		l = ai
		n = e
		o = 0
		goto a
	}
	c = a1
	goto p
Z:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 12
	b9 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(ak)))
	cb = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	f = ca
	C = cc
	aO = cb
	goto aa
b:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = T
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = Q
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = R
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	a1 = 0
	goto f
ab:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	D = cj
	goto ac
ad:
	v = aO
	goto ae
af:
	if v != 0 {
		F = C
		G = v
		goto c
	}
	if f&3 != 0 {
		F = C
		G = v
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if cm&31 != 12 {
		F = C
		G = v
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aQ = aP & -2
	aR = aQ
	w = aP
	x = aQ
	goto ag
ah:
	al = aR
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 27717632 {
		goto am
	}
	aS = *(*int32)(unsafe.Add(a, uint32(al)+52))
	if aS != 0 {
		al = aS
		goto aD
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5139(m, x, 27717632)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		Q = f
		R = w
		S = x
		T = 0
		goto b
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	aU = f + 20
	if w&1 == 0 {
		goto aE
	}
	E = aU
aF:
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if aV&1 == 0 {
		aX = E
		am = w
		an = x
		goto ar
	}
	if aV&64 != 0 {
		aY = E
		aZ = w
		a0 = x
		goto ax
	}
	a1 = E
	goto f
aE:
	cs = *(*int32)(unsafe.Add(a, uint32(aU)))
	E = cs
	goto aF
ao:
	m.StepsLeft = b - 1
	Fn5140(m, f, 25269691)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cu = m.G1
	if cu == aW {
		Q = f
		R = F
		S = G
		T = aW
		goto b
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cx = *(*int32)(unsafe.Add(a, _consts[13]))
	P = cx
	goto at
au:
	m.StepsLeft = b - 1
	Fn5099(m, P, 25238637, 0)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		Q = P
		R = am
		S = an
		T = 2
		goto b
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	cC = *(*int32)(unsafe.Add(a, _consts[14]))
	ao = cC
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5099(m, ao, 25191881, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		Q = ao
		R = aZ
		S = a0
		T = 3
		goto b
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a3 != 2 {
		goto aG
	}
	a4 = a2
aH:
	cS = *(*int32)(unsafe.Add(a, _consts[15]))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+80))
	U = 0 - a4
	H = cS
	g = cT
	goto r
aG:
	cR = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = cR + a2
	goto aH
s:
	aq = 0
	cV = m.G1
	if cV == 2 {
		goto aI
	}
	p = U
	a5 = aq
	a6 = aq
aJ:
	c3 = m.G1
	if c3 == 2 {
		goto aK
	}
	a7 = aq
aL:
	da = m.G1
	if da == 0 {
		goto aM
	}
	V = a5
	W = a6
aN:
	dc = m.G1
	ba = 0
	if base.B2i32(dc == ba)|base.B2i32(a7 == ba) != 0 {
		goto aO
	}
	q = V
aP:
	df = m.G1
	if df == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	be = 1
	dq = m.G1
	if dq == be {
		i = c
		j = U
		k = H
		l = g
		n = e
		o = be
		goto a
	}
	X = av
	goto t
aI:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 12
	cZ = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	p = c0
	a5 = c1
	a6 = c2
	goto aJ
aR:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(au))) = p
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = W
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 12
	av = 0
	goto d
aK:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	a7 = c9
	goto aL
aM:
	if !(0 <= p+1073741824) {
		a9 = p >> 31
		db = *(*int32)(unsafe.Add(a, _consts[16]))
		V = db
		W = a9 ^ p - a9
		goto aN
	}
	a8 = 1
	av = p<<(uint(a8)%32) | a8
	goto d
aO:
	as = 1
	m.StepsLeft = b - 1
	dd = Fn4236(m, V, as, as)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == as {
		goto aR
	}
	q = dd
	goto aP
aQ:
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if at&16384 != 0 {
		goto aS
	}
	dg = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = W
	bc = at
	bd = 1
aT:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = bd
	if p < 0 {
		goto aU
	}
aV:
	av = q
	goto d
aS:
	bb = at&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	bc = bb
	bd = W
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(q))) = bc & -8193
	goto aV
u:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	goto v
w:
	bf = 2
	m.StepsLeft = b - 1
	dt = Fn10915(m, g, H, bf, u)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		i = c
		j = X
		k = H
		l = g
		n = e
		o = bf
		goto a
	}
	bg = dt
	goto x
y:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	Y = c + 20
	I = dx
	goto z
A:
	m.StepsLeft = b - 1
	dz = m.T0[I].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		i = c
		j = Y
		k = I
		l = g
		n = e
		o = 3
		goto a
	}
	Z = dz
	goto B
C:
	if Z != 0 {
		aH = Z
		bI = I
		bJ = g
		bK = e
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 8589934593
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = bh
	aa = base.B2i32(bh == 2)
	goto D
E:
	if aa != 0 {
		ax = r
		ay = aa
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aw != 0 {
		ax = r
		ay = aw
		goto e
	}
	ab = aw
	goto F
G:
	m.StepsLeft = b - 1
	dE = Fn9557(m, r, 0)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		i = c
		j = r
		k = ab
		l = g
		n = e
		o = 4
		goto a
	}
	bi = dE
	goto H
I:
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = ab
	az = dH | 16
	goto L
J:
	bj = ax
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(c)+140))
	J = bl
	K = base.B2i32(bl == 0)
	goto N
O:
	bm = dK
	goto P
Q:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(h == 5) != 0 {
		goto aW
	}
aX:
	ew = m.G1
	if ew == 0 {
		goto aY
	}
	ad = J
	ae = K
	af = g
	ag = e
aZ:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(h == 6) != 0 {
		goto a0
	}
	aG = ad
a1:
	eG = m.G1
	if eG == 0 {
		goto a2
	}
a3:
	bE = aG
	bF = ae
	bG = af
	bH = ag
	goto R
aW:
	y = 0
	dM = m.G1
	if dM == 2 {
		goto a4
	}
	d = J
	bn = y
	aA = y
	bo = y
	bp = y
	bq = y
a5:
	dX = m.G1
	if dX == 2 {
		goto a6
	}
	br = y
a7:
	d4 = m.G1
	if d4 == 0 {
		goto a8
	}
	aB = bn
	bv = aA
	aC = bq
a9:
	d8 = m.G1
	if d8 == 0 {
		goto ba
	}
	bw = aB
	bx = bv
	ac = bp
bb:
	L = bw
	aD = bx
	by = bo
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = m.G1
	if d9 == 0 {
		goto bd
	}
	aE = by
be:
	ec = m.G1
	bz = 0
	if base.B2i32(ec == bz)|base.B2i32(br == bz) != 0 {
		goto bf
	}
bg:
	ee = m.G1
	if ee == 0 {
		goto bh
	}
g:
	ei = m.G1
	if ei == 0 {
		goto bi
	}
h:
	ev = m.G1
	if ev == 1 {
		i = c
		j = J
		k = K
		l = g
		n = e
		o = 5
		goto a
	}
	goto aX
a4:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 24
	dQ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(z)))
	dS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = dR
	bn = dW
	aA = dS
	bo = dT
	bp = dU
	bq = dV
	goto a5
bj:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = 0
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aC
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 24
	goto h
a6:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	br = d3
	goto a7
a8:
	d5 = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if d5 != 0 {
		goto bk
	}
	bt = aA
bl:
	bu = d + 60
	d7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	aB = base.B2i32(d7 <= 0)
	bv = bt
	aC = bu
	goto a9
bk:
	d6 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bs = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn5863(m, d6, bs)
	a = m.M
	b = m.StepsLeft
	bt = bs
	goto bl
ba:
	if aB != 0 {
		goto g
	}
	bw = 16
	bx = 0
	ac = d + 48
	goto bb
bd:
	ea = *(*int32)(unsafe.Add(a, uint32(ac)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea+L-16)))
	aE = eb
	goto be
bf:
	m.StepsLeft = b - 1
	Fn10539(m, aE)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto bj
	}
	goto bg
bh:
	ef = *(*int32)(unsafe.Add(a, uint32(ac)))
	bA = ef + L
	bB = *(*int32)(unsafe.Add(a, uint32(bA-12)))
	eg = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.StepsLeft = b - 1
	Fn5863(m, bB, eg-bB)
	a = m.M
	b = m.StepsLeft
	aF = aD + 1
	bC = *(*int32)(unsafe.Add(a, uint32(aC)))
	eh = base.B2i32(aF < bC)
	if aF < bC {
		L = L + 24
		aD = aF
		by = eh
		goto bc
	}
	goto g
bi:
	ej = *(*int32)(unsafe.Add(a, uint32(d+44)))
	bD = *(*int32)(unsafe.Add(a, uint32(d+32)))
	m.StepsLeft = b - 1
	Fn5863(m, bD, ej-bD)
	a = m.M
	b = m.StepsLeft
	ek = *(*int32)(unsafe.Add(a, uint32(d+48)))
	el = *(*int32)(unsafe.Add(a, uint32(d+56)))
	m.StepsLeft = b - 1
	Fn5863(m, ek, el*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, d, 108)
	a = m.M
	b = m.StepsLeft
	goto h
aY:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+132))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+116))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+144))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+136))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	ad = eC
	ae = ey
	af = ez
	ag = eA
	goto aZ
a0:
	m.StepsLeft = b - 1
	eE = Fn10561(m, ad, ae, af, ag)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		i = c
		j = ad
		k = ae
		l = af
		n = ag
		o = 6
		goto a
	}
	aG = eE
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aG
	goto a3
S:
	m.G0 = u + 16
	m.StepsLeft = b
	return 1
U:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aI = eJ
	goto V
W:
	m.StepsLeft = b - 1
	Fn1930(m, aH, aI)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		i = aI
		j = aH
		k = bI
		l = bJ
		n = bK
		o = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1948(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bq, br, bs, bt, bu, f, bv, bw, bx, by, bz, bA, A, S, at int32
	var au, T, U, bB, bC, bD, bE, bF, bG, bH, g, bI, bJ, av, bK, B int32
	var c, bL, aw, h, ax, ay, p, bM, bN, bO, bP, az, C, D, bQ, aA int32
	var aB, bR, bS, bT, bU, bV, i, bW, bX, bY, bZ, b0, b1, V, W, X int32
	var Y, q, aC, b2, b3, b4, b5, b6, b7, b8, aD, b9, ca, Z, aa, cb int32
	var aE, cc, cd, aF, ce, cf, cg, ch, ci, cj, ck, j, cl, cm, cn, aG int32
	var co, e, cp, r, cq, cr, aH, cs, E, ct, aI, cu, cv, d, cw, aJ int32
	var F, G, cx, aK, cy, cz, aL, aM, aN, ab, cA, aO, ac, aP, cB, cC int32
	var cD, aQ, ad, aR, aS, H, s, I, cE, ae, cF, cG, cH, cI, cJ, k int32
	var cK, cL, cM, cN, cO, cP, af, ag, ah, J, aT, aU, cQ, cR, cS, cT int32
	var cU, cV, cW, aV, cX, cY, ai, aW, aj, ak, cZ, aX, c0, c1, aY, c2 int32
	var c3, c4, c5, c6, c7, c8, l, c9, da, db, aZ, dc, a0, dd, a1, a2 int32
	var de, a3, a4, a5, K, df, a6, a7, L, a8, dg, al, a9, ba, bb, bc int32
	var N, O, P, Q, dh, bd, am, an, ao, di, dj, R, dk, dl, dm, be int32
	var ap, bf, bg, dn, aq, do, dp, dq, dr, ds, bh, dt, du, t, bi, dv int32
	var dw, dx, dy, dz, dA, dB, ar, dC, dD, bj, u, bk, dE, dF, bl, dG int32
	var dH, dI, dJ, as, dK, bm, dL, dM, bn, bo, dN, dO, dP, dQ, dR, dS int32
	var bp, dT, dU, dV, dW, dX, v, w, x, y, z, dY, dZ, d0, d1, d2 int32
	var d3, n, d4, d5, d6 int32
	o = 0
	bq = m.G1
	if bq == 2 {
		goto f
	}
	A = l0
	S = l1
	at = o
	au = o
	T = o
	U = o
g:
	bB = m.G1
	if bB == 2 {
		goto h
	}
	g = o
i:
	bI = m.G1
	if bI == 0 {
		goto j
	}
	B = at
	c = au
k:
	bL = m.G1
	if B != 0 {
		goto l
	}
	aw = 1
m:
	if aw == 0 {
		N = A
		O = B
		P = T
		Q = U
		goto b
	}
	h = A
	ax = B
	ay = T
	p = U
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = m.G1
	if bM == 0 {
		goto o
	}
	C = ax
	D = ay
p:
	bQ = m.G1
	aA = 0
	if base.B2i32(bQ == aA)|base.B2i32(g == aA) != 0 {
		goto q
	}
	e = C
r:
	cp = m.G1
	if cp == 0 {
		goto s
	}
	r = D
t:
	cq = m.G1
	if cq == 0 {
		goto u
	}
	E = h
v:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	cv = m.G1
	if cv == 0 {
		goto y
	}
	d = E
z:
	cw = m.G1
	if cw == 0 {
		goto A
	}
	F = r
	G = p
B:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	H = e
	s = F
	I = G
D:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	a0 = H
F:
	dd = m.G1
	if dd == 0 {
		goto G
	}
	a3 = a0
H:
	a4 = a3
	a5 = s
	K = I
I:
	df = m.G1
	if df == 0 {
		goto J
	}
	bb = a4
	bc = a5
K:
	N = d
	O = bb
	P = bc
	Q = K
b:
	dh = m.G1
	if dh == 0 {
		goto L
	}
	bd = N
	am = O
	an = P
	ao = Q
M:
	di = m.G1
	if di == 0 {
		goto N
	}
	R = bd
O:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 3) != 0 {
		goto P
	}
Q:
	dm = m.G1
	if dm == 0 {
		goto R
	}
	be = R
	ap = am
	bf = an
	bg = ao
S:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
U:
	dX = m.G1
	if dX == 0 {
		goto V
	}
	m.StepsLeft = b
	return
f:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 24
	bu = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	by = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = bv
	S = bA
	at = bw
	au = bx
	T = by
	U = bz
	goto g
a:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = z
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = y
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 24
	m.StepsLeft = b
	return
h:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	g = bH
	goto i
j:
	bJ = m.G0
	av = bJ - 48
	m.G0 = av
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	B = bK & 4
	c = av
	goto k
l:
	aw = bL
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4097
	bN = *(*int32)(unsafe.Add(a, uint32(h)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	bO = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	bP = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bP
	az = c + 16
	C = az
	D = az
	goto p
q:
	aB = 0
	bR = m.G1
	if bR == 2 {
		goto W
	}
	V = 1240
	W = C
	X = 1241
	Y = D
	q = c
	aC = aB
X:
	b2 = m.G1
	if b2 == 2 {
		goto Y
	}
	aD = aB
Z:
	b9 = m.G1
	if b9 == 0 {
		goto aa
	}
	aa = aC
ab:
	cb = m.G1
	aE = 0
	if base.B2i32(cb == aE)|base.B2i32(aD == aE) != 0 {
		goto ac
	}
	aF = q
ad:
	ce = m.G1
	if ce == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	co = m.G1
	if co == 1 {
		v = h
		w = C
		x = D
		y = p
		z = 0
		goto a
	}
	e = aG
	goto r
W:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 24
	bV = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	V = bW
	W = bX
	X = bY
	Y = bZ
	q = b0
	aC = b1
	goto X
af:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aa
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 24
	aG = 0
	goto c
Y:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aD = b8
	goto Z
aa:
	ca = m.G0
	Z = ca - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = q
	aa = Z
	goto ab
ac:
	m.StepsLeft = b - 1
	cc = Fn5313(m, V, W, X, Y, q)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto af
	}
	aF = cc
	goto ad
ae:
	m.G0 = aa + 16
	aG = aF
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	r = base.B2i32(e != 2)
	goto t
u:
	if r != 0 {
		d = h
		goto z
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aH = cr & 4
	if aH != 0 {
		N = aH
		O = e
		P = r
		Q = p
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, _consts[13]))
	E = cs
	goto v
w:
	m.StepsLeft = b - 1
	Fn5099(m, E, 25270253, 0)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cu = m.G1
	if cu == aI {
		v = E
		w = e
		x = r
		y = p
		z = aI
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = base.B2i32(aJ <= 0)
	G = aJ
	goto B
C:
	if F != 0 {
		a4 = e
		a5 = F
		K = G
		goto I
	}
	aK = e + 16
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cy&32 != 0 {
		goto ag
	}
	aL = aK
ah:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = aN & 16
	if ab == aM {
		goto ai
	}
	aQ = aM
	ad = aN
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aQ
	aR = ad & 64
	if aR != 0 {
		bd = d
		am = aR
		an = ad
		ao = ab
		goto M
	}
	aS = c + 16
	H = aS
	s = aS
	I = ab
	goto D
ag:
	cz = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = cz
	goto ah
ai:
	cA = m.G0
	aO = 16
	ac = cA - aO
	m.G0 = ac
	m.StepsLeft = b - 1
	aP = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aP
	cB = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	m.StepsLeft = b - 1
	cC = Fn10862(m, cB)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + aO
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = base.B2i32(base.B2i32(cC != 0) != 0)
	ad = cD
	goto aj
E:
	ae = 0
	cF = m.G1
	if cF == 2 {
		goto ak
	}
	af = 1218
	ag = H
	ah = 1219
	J = s
	aT = ae
	aU = ae
al:
	cQ = m.G1
	if cQ == 2 {
		goto am
	}
	aV = ae
an:
	cX = m.G1
	if cX == 0 {
		goto ao
	}
	aj = aT
	ak = aU
ap:
	cZ = m.G1
	aX = 0
	if base.B2i32(cZ == aX)|base.B2i32(aV == aX) != 0 {
		goto aq
	}
	aY = J
ar:
	c2 = m.G1
	if c2 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dc = m.G1
	if dc == 1 {
		v = d
		w = H
		x = s
		y = I
		z = 2
		goto a
	}
	a0 = aZ
	goto F
ak:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 24
	cJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	cL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(k)+20))
	af = cK
	ag = cL
	ah = cM
	J = cN
	aT = cP
	aU = cO
	goto al
at:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aj
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 24
	aZ = 0
	goto d
am:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aV = cW
	goto an
ao:
	cY = m.G0
	ai = cY - 16
	m.G0 = ai
	m.StepsLeft = b - 1
	aW = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aW
	aj = aW
	ak = ai
	goto ap
aq:
	m.StepsLeft = b - 1
	c0 = Fn5316(m, aj, af, ag, ah, J)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto at
	}
	aY = c0
	goto ar
as:
	m.G0 = ak + 16
	aZ = aY
	goto d
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if a1 != 0 {
		be = d
		ap = a1
		bf = s
		bg = I
		goto S
	}
	a2 = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a2
	de = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = de
	goto H
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = base.B2i32(a6 == 2)
	if a7 == 0 {
		goto au
	}
	al = a7
av:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ba = base.B2i32(a9&4 == 0)
	if a9&4 == 0 {
		h = d
		ax = ba
		ay = al
		p = K
		goto n
	}
	bb = ba
	bc = al
	goto K
au:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	dg = base.B2i32(L < a8)
	if L < a8 {
		N = d
		O = dg
		P = L
		Q = K
		goto b
	}
	al = L
	goto av
L:
	m.G0 = c + 48
	m.StepsLeft = b
	return
N:
	dj = *(*int32)(unsafe.Add(a, _consts[14]))
	R = dj
	goto O
P:
	m.StepsLeft = b - 1
	Fn5099(m, R, 25191881, 0)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		v = R
		w = am
		x = an
		y = ao
		z = 3
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aq = 0
	do = m.G1
	if do == 2 {
		goto aw
	}
	t = ap
	bi = aq
ax:
	dv = m.G1
	if dv == 2 {
		goto ay
	}
	ar = aq
az:
	dC = m.G1
	if dC == 0 {
		goto aA
	}
	u = bi
	bk = aq
aB:
	dE = m.G1
	if dE == 0 {
		goto aC
	}
aD:
	dF = m.G1
	bl = 0
	if base.B2i32(dF == bl)|base.B2i32(ar == bl) != 0 {
		goto aE
	}
aF:
	dH = m.G1
	if dH == 0 {
		goto aG
	}
aH:
	dI = m.G1
	if dI == 0 {
		goto aI
	}
	as = u
aJ:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(ar == 1) != 0 {
		goto aK
	}
aL:
	dM = m.G1
	if dM == 0 {
		goto aM
	}
aN:
	dW = m.G1
	if dW == 1 {
		v = be
		w = ap
		x = bf
		y = bg
		z = 4
		goto a
	}
	goto U
aw:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(bh)))
	du = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	t = dt
	bi = du
	goto ax
e:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = bo
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = t
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bn
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 8
	goto aN
ay:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	ar = dB
	goto az
aA:
	dD = m.G0
	bj = dD - 16
	m.G0 = bj
	u = bj
	bk = base.B2i32(4294967287 < uint32(t-9))
	goto aB
aC:
	if bk != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5129(m, 25296024, u)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		bn = u
		bo = 0
		goto e
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	dJ = Fn5283(m)
	a = m.M
	b = m.StepsLeft
	as = dJ
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5308(m, as, t)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dL = m.G1
	if dL == bm {
		bn = as
		bo = bm
		goto e
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1962(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aX, aY, aZ, a0, a1, h, a2, a3, a4, a5, a6, a7, c, f, d int32
	var al, am, V, a8, a9, ba, bb, bc, bd, be, q, bf, r, an, ao, ap int32
	var bg, bh, aq, bi, g, i, ar, bj, as, bk, bl, W, bm, C, bn, D int32
	var E, bo, at, bp, bq, F, au, br, bs, av, bt, aw, ax, ay, s, j int32
	var G, bu, bv, az, aA, bw, t, bx, by, bz, bA, bB, u, bC, bD, bE int32
	var bF, bG, H, aB, aC, aD, aE, bH, bI, bJ, bK, bL, bM, bN, I, bO int32
	var bP, aF, aG, aH, X, bQ, bR, v, w, x, J, bS, aI, K, bT, aJ int32
	var bU, bV, y, bW, aK, k, aL, bX, aM, L, bY, bZ, aN, b0, l, b1 int32
	var Y, b2, N, b3, b4, Z, b5, b6, aO, b7, aa, ab, ac, ad, b8, b9 int32
	var ca, cb, cc, cd, z, ce, cf, cg, aP, aQ, ch, e, ci, aR, cj, ck int32
	var ae, cl, A, cm, cn, co, cp, cq, O, aS, cr, cs, af, ct, aT, aU int32
	var n, ag, cu, aV, cv, cw, B, ah, cx, ai, aj, aW, cy, cz, cA, P int32
	var ak, cB, Q, R, S, T, U, cC, cD, cE, cF, cG, cH, o, cI, cJ int32
	var cK int32
	p = 0
	aX = m.G1
	if aX == 2 {
		goto h
	}
	c = l0
	f = l1
	d = l2
	al = p
	am = p
	V = p
i:
	a8 = m.G1
	if a8 == 2 {
		goto j
	}
	q = p
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	g = al
	i = am
	ar = p
m:
	bj = m.G1
	if bj == 0 {
		goto n
	}
	D = g
	E = V
o:
	bo = m.G1
	at = 0
	if base.B2i32(bo == at)|base.B2i32(q == at) != 0 {
		goto p
	}
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	ax = D
	ay = i
s:
	s = ax
	j = ay
	G = E
t:
	bu = m.G1
	bv = m.G1
	if bv != 0 {
		goto u
	}
	az = base.B2i32(s != 2)
v:
	if az != 0 {
		goto w
	}
	aA = 1
x:
	if aA != 0 {
		goto y
	}
	A = s
z:
	cm = m.G1
	if cm == 0 {
		goto A
	}
B:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(q == 2) != 0 {
		goto C
	}
D:
	cq = m.G1
	if cq == 0 {
		goto E
	}
	aT = A
	aU = j
F:
	n = aT
	ag = aU
d:
	cu = m.G1
	if cu == 0 {
		goto G
	}
	ai = f
	aj = n
	aW = ag
H:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(q == 3) != 0 {
		goto I
	}
J:
	cA = m.G1
	if cA == 0 {
		goto K
	}
b:
	m.StepsLeft = b
	return
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 24
	a1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = a2
	f = a7
	d = a3
	al = a4
	am = a5
	V = a6
	goto i
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = U
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = T
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	m.StepsLeft = b
	return
j:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	q = be
	goto k
l:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r <= 0 {
		goto e
	}
	if r < d {
		goto e
	}
	an = r - d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = ao + 16
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if bg&32 != 0 {
		goto L
	}
	aq = ap
M:
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, aq+an, f, d)
	m.StepsLeft = b
	return
e:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = bi
	i = r
	ar = base.B2i32(r == 0)
	goto m
L:
	bh = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = bh
	goto M
n:
	if ar != 0 {
		s = g
		j = i
		G = V
		goto t
	}
	as = g + 16
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bk&32 != 0 {
		goto N
	}
	W = as
O:
	if g != 2 {
		goto P
	}
	C = 0
Q:
	if C != 0 {
		goto R
	}
S:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = bn
	E = C
	goto o
N:
	bl = *(*int32)(unsafe.Add(a, uint32(as)))
	W = bl
	goto O
P:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = bm - i
	goto Q
R:
	base.MemoryCopy(m, W, i+W, C)
	goto S
p:
	m.StepsLeft = b - 1
	Fn9595(m, D, E)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		Q = f
		R = D
		S = i
		T = E
		U = 0
		goto a
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = F + 16
	br = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if br&32 != 0 {
		goto T
	}
	av = au
U:
	bt = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aw = av + bt
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw
	ax = F
	ay = aw
	goto s
T:
	bs = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bs
	goto U
u:
	az = j
	goto v
w:
	aA = bu
	goto x
y:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(q == 1) != 0 {
		goto V
	}
	e = s
W:
	ci = m.G1
	if ci == 0 {
		goto X
	}
	A = e
	goto z
V:
	t = 0
	bx = m.G1
	if bx == 2 {
		goto Y
	}
	H = d
	aB = t
	aC = t
	aD = t
	aE = t
Z:
	bH = m.G1
	if bH == 2 {
		goto aa
	}
	I = t
ab:
	bO = m.G1
	if bO == 0 {
		goto ac
	}
	v = aB
	w = aC
	x = aD
	J = aE
ad:
	bS = m.G1
	if bS == 0 {
		goto ae
	}
	K = H
af:
	bT = m.G1
	aJ = 0
	if base.B2i32(bT == aJ)|base.B2i32(I == aJ) != 0 {
		goto ag
	}
	y = v
ah:
	bW = m.G1
	if bW == 0 {
		goto ai
	}
	k = K
	aL = y
aj:
	bX = m.G1
	if bX == 0 {
		goto ak
	}
	L = aL
al:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(I == 1) != 0 {
		goto am
	}
	l = L
an:
	b1 = m.G1
	if b1 == 0 {
		goto ao
	}
	Y = w
ap:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(I == 2) != 0 {
		goto aq
	}
	Z = k
ar:
	b5 = m.G1
	if b5 == 0 {
		goto as
	}
at:
	aO = l
au:
	b7 = m.G1
	if b7 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aQ = 1
	ch = m.G1
	if ch == aQ {
		Q = f
		R = s
		S = j
		T = G
		U = aQ
		goto a
	}
	e = aP
	goto W
Y:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 20
	bB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	H = bC
	aB = bG
	aC = bD
	aD = bE
	aE = bF
	goto Z
c:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ad
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aa
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = J
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	aP = 0
	goto f
aa:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	I = bN
	goto ab
ac:
	bP = m.G0
	aF = bP - 16
	m.G0 = aF
	aG = H + 17
	aH = 24
	if uint32(aH) < uint32(aG) {
		goto aw
	}
	X = aH
ax:
	m.StepsLeft = b - 1
	bQ = Fn5818(m, X)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, _consts[2]))
	v = base.B2i32(bQ == 0)
	w = X
	x = aF
	J = bR
	goto ad
aw:
	X = aG
	goto ax
ae:
	if v != 0 {
		k = H
		aL = v
		goto aj
	}
	m.StepsLeft = b - 1
	aI = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aI
	K = aI
	goto af
ag:
	m.StepsLeft = b - 1
	bU = Fn5664(m, K, J, 5, w)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		aa = K
		ab = v
		ac = w
		ad = 0
		goto c
	}
	y = bU
	goto ah
ai:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(y+16))) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(y+12))) = aK
	aO = y
	goto au
ak:
	m.StepsLeft = b - 1
	aM = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aM
	L = aM
	goto al
am:
	m.StepsLeft = b - 1
	bZ = Fn5664(m, L, J, 8197, 24)
	a = m.M
	b = m.StepsLeft
	aN = 1
	b0 = m.G1
	if b0 == aN {
		aa = k
		ab = L
		ac = w
		ad = aN
		goto c
	}
	l = bZ
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(l+20))) = k
	*(*int64)(unsafe.Add(a, uint32(l+12))) = 0
	Y = l + 16
	goto ap
aq:
	N = 1
	m.StepsLeft = b - 1
	b3 = Fn5866(m, N, k, N, N)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == N {
		aa = k
		ab = l
		ac = Y
		ad = 2
		goto c
	}
	Z = b3
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(b6)
	goto at
av:
	m.G0 = x + 16
	aP = aO
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	aR = e + 16
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cj&32 != 0 {
		goto ay
	}
	ae = aR
az:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ae
	if e == 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 0
g:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = cl
	ag = ae
	goto d
ay:
	ck = *(*int32)(unsafe.Add(a, uint32(aR)))
	ae = ck
	goto az
A:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cn == d {
		n = A
		ag = j
		goto d
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn9653(m, A, d)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		Q = f
		R = A
		S = j
		T = G
		U = 2
		goto a
	}
	goto D
E:
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = O + 16
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if cr&32 != 0 {
		goto aA
	}
	af = aS
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	ct = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = af + ct
	aT = O
	aU = af
	goto F
aA:
	cs = *(*int32)(unsafe.Add(a, uint32(aS)))
	af = cs
	goto aB
G:
	aV = n + 16
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if cv&32 != 0 {
		goto aC
	}
	B = aV
aD:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ah != 0 {
		goto aE
	}
aF:
	if d != 0 {
		goto aG
	}
aH:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = cx
	aj = d + ah
	aW = B
	goto H
aC:
	cw = *(*int32)(unsafe.Add(a, uint32(aV)))
	B = cw
	goto aD
aE:
	base.MemoryCopy(m, d+B, B, ah)
	goto aF
aG:
	base.MemoryCopy(m, B, f, d)
	goto aH
I:
	m.StepsLeft = b - 1
	Fn9595(m, ai, aj)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		Q = ai
		R = aj
		S = aW
		T = G
		U = 3
		goto a
	}
	goto J
K:
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if P == 0 {
		goto b
	}
	if uint32(d) < uint32(P) {
		goto aI
	}
	ak = P
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = P - ak
	cB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ak + cB
	goto b
aI:
	ak = d
	goto aJ
}
func Fn2109(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bc, bd, be, bf, bg, B, bh, bi, bj, bk, bl, c, s, aG, aj int32
	var t, bm, bn, bo, bp, bq, br, bs, f, bt, aH, C, U, bu, aI, ak int32
	var bv, aJ, aK, V, bw, aL, al, bx, by, bz, bA, bB, D, bC, bD, bE int32
	var bF, bG, am, an, W, aM, aN, bH, bI, bJ, bK, bL, bM, bN, aO, bO int32
	var bP, ao, aP, bQ, bR, bS, ap, aq, bT, aQ, bU, bV, aR, bW, bX, bY int32
	var bZ, b0, b1, b2, E, b3, b4, b5, aS, b6, d, b7, u, b8, b9, aT int32
	var aU, ar, i, j, ca, X, as, at, cb, aV, cc, cd, v, ce, aW, au int32
	var F, cf, aX, aY, e, av, w, G, cg, Y, aw, ax, ch, ci, cj, aZ int32
	var ck, a0, ay, r, cl, cm, cn, H, co, Z, az, cp, a1, cq, cr, cs int32
	var ct, cu, aa, cv, cw, cx, cy, ab, x, g, aA, cz, cA, cB, cC, cD int32
	var cE, cF, I, cG, a2, J, a3, cH, cI, a4, cJ, cK, h, cL, cM, a5 int32
	var cN, K, cO, a6, ac, cP, cQ, cR, y, cS, aB, cT, cU, cV, ad, ae int32
	var af, ag, cW, cX, cY, cZ, c0, c1, ah, c2, c3, c4, c5, c6, z, L int32
	var N, O, c7, c8, c9, a7, aC, aD, aE, da, db, ai, dc, dd, de, P int32
	var Q, R, S, df, dg, dh, a8, a9, ba, bb, di, dj, aF, dk, dl, dm int32
	var k, l, n, o, p, q, dn, do, dp, dq, dr, ds, T, dt, du, dv int32
	var dw int64
	A = 0
	bc = m.G1
	if bc == 2 {
		goto j
	}
	c = l0
	s = A
	aG = A
	aj = A
	t = A
k:
	bm = m.G1
	if bm == 2 {
		goto l
	}
	f = A
m:
	bt = m.G1
	if bt == 0 {
		goto n
	}
	V = aG
o:
	bw = m.G1
	aL = 0
	if base.B2i32(bw == aL)|base.B2i32(f == aL) != 0 {
		goto p
	}
	d = aj
q:
	b7 = m.G1
	if b7 != 0 {
		goto r
	}
	u = base.B2i32(c == 0)
s:
	b8 = m.G1
	if b8 == 0 {
		goto t
	}
	ar = s
	i = u
	j = t
u:
	ca = m.G1
	if ca == 0 {
		goto v
	}
	at = ar
w:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	cd = m.G1
	if cd == 0 {
		goto z
	}
	v = at
A:
	ce = m.G1
	if ce == 0 {
		goto B
	}
	e = c
	av = v
	w = i
	G = j
C:
	cg = m.G1
	if cg == 0 {
		goto D
	}
	ax = av
E:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
G:
	cj = m.G1
	if cj == 0 {
		goto H
	}
	aZ = ax
I:
	ck = m.G1
	if ck == 0 {
		goto J
	}
	Z = aZ
	az = G
K:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
M:
	c6 = m.G1
	if c6 == 0 {
		goto N
	}
	z = e
	L = Z
	N = w
	O = az
e:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
P:
	c9 = m.G1
	if c9 == 0 {
		goto Q
	}
	a7 = z
	aC = L
	aD = N
	aE = O
R:
	da = m.G1
	if da == 0 {
		goto S
	}
	ai = a7
T:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
V:
	de = m.G1
	if de == 0 {
		goto W
	}
	P = ai
	Q = aC
	R = aD
	S = aE
f:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
Y:
	dh = m.G1
	if dh == 0 {
		goto Z
	}
	a8 = P
	a9 = Q
	ba = R
	bb = S
aa:
	di = m.G1
	if di == 0 {
		goto ab
	}
	aF = a8
ac:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 7) != 0 {
		goto ad
	}
ae:
	dm = m.G1
	if dm == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 20
	bg = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	bi = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(B)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = bh
	s = bl
	aG = bi
	aj = bk
	t = bj
	goto k
a:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = q
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(T))) = k
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = p
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 20
	m.StepsLeft = b
	return 0
l:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	f = bs
	goto m
n:
	if c == 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	C = c + 4
c:
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if U == 0 {
		goto ag
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if bu&8220 != 0 {
		goto ah
	}
	aJ = U
ai:
	aK = aJ
aj:
	V = aK
	goto o
h:
	switch c {
	case 0:
		C = 28518452
		goto c
	default:
	case 2:
		goto ak
	case 6:
		goto al
	}
	if c&1 != 0 {
		goto am
	}
	aH = 28520028
an:
	C = aH
	goto c
al:
	C = 28518448
	goto c
ak:
	C = 28518444
	goto c
am:
	aH = 28518380
	goto an
ag:
	aK = 0
	goto aj
ah:
	aI = U
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aI+20)))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if bv&8220 != 0 {
		aI = ak
		goto ao
	}
	aJ = ak
	goto ai
p:
	al = 0
	bx = m.G1
	if bx == 2 {
		goto ap
	}
	am = V
	an = 20
	W = 27717956
	aM = al
	aN = al
aq:
	bH = m.G1
	if bH == 2 {
		goto ar
	}
	aO = al
as:
	bO = m.G1
	if bO == 0 {
		goto at
	}
	ap = aM
	aq = aN
au:
	bT = m.G1
	aQ = 0
	if base.B2i32(bT == aQ)|base.B2i32(aO == aQ) != 0 {
		goto av
	}
	aR = W
aw:
	bW = m.G1
	if bW == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b6 = m.G1
	if b6 == 1 {
		k = c
		l = s
		n = V
		o = aj
		p = t
		q = 0
		goto a
	}
	d = aS
	goto q
ap:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 20
	bB = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	bD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(D)+16))
	am = bC
	an = bD
	W = bE
	aM = bG
	aN = bF
	goto aq
ay:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(E))) = am
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ap
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
	aS = 0
	goto i
ar:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aO = bN
	goto as
at:
	bP = m.G0
	ao = bP - 16
	m.G0 = ao
	m.StepsLeft = b - 1
	aP = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aP
	bQ = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+328)))
	ap = bS
	aq = ao
	goto au
av:
	m.StepsLeft = b - 1
	bU = Fn5676(m, ap, am, an, W)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto ay
	}
	aR = bU
	goto aw
ax:
	m.G0 = aq + 16
	aS = aR
	goto i
r:
	u = V
	goto s
t:
	if u != 0 {
		z = c
		L = s
		N = u
		O = t
		goto e
	}
	if c&3 != 0 {
		z = c
		L = s
		N = u
		O = t
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b9&31 != 12 {
		z = c
		L = s
		N = u
		O = t
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = aT & -2
	ar = aU
	i = aU
	j = aT
	goto u
v:
	X = ar
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 27717956 {
		v = X
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(X)+52))
	if as != 0 {
		X = as
		goto az
	}
	at = as
	goto w
x:
	m.StepsLeft = b - 1
	Fn5139(m, i, 27717956)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cc = m.G1
	if cc == aV {
		k = c
		l = at
		n = i
		o = d
		p = j
		q = aV
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aW = c + 20
	if j&1 == 0 {
		goto aA
	}
	F = aW
aB:
	if d == 0 {
		P = F
		Q = v
		R = i
		S = j
		goto f
	}
	if d&3 != 0 {
		P = F
		Q = v
		R = i
		S = j
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if cf&31 != 12 {
		P = F
		Q = v
		R = i
		S = j
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aY = aX & -2
	e = F
	av = aY
	w = aY
	G = aX
	goto C
aA:
	au = *(*int32)(unsafe.Add(a, uint32(aW)))
	if au == 0 {
		a7 = au
		aC = v
		aD = i
		aE = j
		goto R
	}
	F = au
	goto aB
D:
	Y = av
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 27717956 {
		aZ = Y
		goto I
	}
	aw = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	if aw != 0 {
		Y = aw
		goto aC
	}
	ax = aw
	goto E
F:
	m.StepsLeft = b - 1
	Fn5139(m, w, 27717956)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		k = e
		l = ax
		n = w
		o = d
		p = G
		q = 2
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a0 = d + 20
	if G&1 == 0 {
		goto aD
	}
	r = a0
aE:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	*(*uint16)(unsafe.Add(a, uint32(r)+12)) = uint16(cl)
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	*(*uint8)(unsafe.Add(a, uint32(r)+14)) = uint8(cm)
	cn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = cn
	dw = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(r))) = dw
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H != 0 {
		goto aF
	}
aG:
	Z = r
	az = H
	goto K
aD:
	ay = *(*int32)(unsafe.Add(a, uint32(a0)))
	if ay == 0 {
		a8 = e
		a9 = ay
		ba = w
		bb = G
		goto aa
	}
	r = ay
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = H
	co = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = co + 1
	goto aG
L:
	a1 = 0
	cq = m.G1
	if cq == 2 {
		goto aH
	}
	ab = d
	x = e
	g = Z
	aA = a1
aI:
	cz = m.G1
	if cz == 2 {
		goto aJ
	}
	I = a1
aK:
	cG = m.G1
	if cG != 0 {
		goto aL
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	J = a2
	a3 = base.B2i32(a2 != 2)
aM:
	cH = m.G1
	if a3|cH == 0 {
		goto aN
	}
	cI = m.G1
	a4 = 0
	if base.B2i32(cI == a4)|base.B2i32(I == a4) != 0 {
		goto aO
	}
	h = J
aP:
	cL = m.G1
	if cL == 0 {
		goto aQ
	}
aR:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(I == 1) != 0 {
		goto aS
	}
aT:
	K = h
g:
	cO = m.G1
	if cO == 0 {
		goto aU
	}
	ac = x
aV:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(I == 2) != 0 {
		goto aW
	}
	y = ac
aX:
	cS = m.G1
	if cS == 0 {
		goto aY
	}
	aB = g
aZ:
	cT = m.G1
	if cT == 0 {
		goto a0
	}
a1:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(I == 3) != 0 {
		goto a2
	}
b:
	c5 = m.G1
	if c5 == 1 {
		k = e
		l = Z
		n = w
		o = d
		p = az
		q = 3
		goto a
	}
	goto M
aH:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(aa)))
	cw = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = cv
	x = cy
	g = cw
	aA = cx
	goto aI
d:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = ag
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ab
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = af
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 16
	goto b
aJ:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	I = cF
	goto aK
aL:
	J = aA
	a3 = aA
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	K = J
	goto g
aO:
	m.StepsLeft = b - 1
	cJ = Fn6032(m, J)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		ad = x
		ae = g
		af = J
		ag = 0
		goto d
	}
	h = cJ
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h == 0 {
		K = h
		goto g
	}
	if h&3 != 0 {
		K = h
		goto g
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5669(m, ab, h)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cN = m.G1
	if cN == a5 {
		ad = x
		ae = g
		af = h
		ag = a5
		goto d
	}
	goto aT
aU:
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if a6 != 2 {
		ac = a6
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 2
	goto b
aW:
	m.StepsLeft = b - 1
	cQ = Fn6032(m, ac)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		ad = ac
		ae = g
		af = K
		ag = 2
		goto d
	}
	y = cQ
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	aB = base.B2i32(y == 0)
	goto aZ
a0:
	if aB != 0 {
		goto b
	}
	if y&3 != 0 {
		goto b
	}
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn5669(m, ab, y)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		ad = y
		ae = aB
		af = K
		ag = 3
		goto d
	}
	goto b
N:
	m.StepsLeft = b
	return d
O:
	m.StepsLeft = b - 1
	Fn5140(m, z, 25167320)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		k = z
		l = L
		n = N
		o = d
		p = O
		q = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	db = *(*int32)(unsafe.Add(a, _consts[11]))
	ai = db
	goto T
U:
	m.StepsLeft = b - 1
	Fn5099(m, ai, 25186659, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		k = ai
		l = aC
		n = aD
		o = d
		p = aE
		q = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	Fn5140(m, d, 25167320)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		k = P
		l = Q
		n = R
		o = d
		p = S
		q = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	dj = *(*int32)(unsafe.Add(a, _consts[11]))
	aF = dj
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5099(m, aF, 25186659, 0)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		k = aF
		l = a9
		n = ba
		o = d
		p = bb
		q = 7
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aF, aG, aH, aI, aJ, j, aK, aL, aM, aN, aO, aP, aQ, aR, c int32
	var f, N, d, ah, g, ai, h, aS, aT, aU, aV, aW, aX, aY, i, aZ int32
	var a0, aj, u, s, a1, a2, t, a3, a4, ak, a5, a6, al, e, a7, a8 int32
	var a9, O, am, an, ba, ao, ap, x, P, v, bb, D, Q, R, bc, aq int32
	var bd, be, ar, bf, as, S, T, E, U, bg, bh, bi, y, z, A, B int32
	var bj, bk, F, bl, bm, bn, at, G, V, W, X, bo, bp, H, bq, br int32
	var bs, au, av, Y, Z, aa, bt, bu, aw, C, I, bv, ax, ab, bw, ay int32
	var az, J, K, bx, by, bz, L, ac, ad, ae, af, bA, bB, bC, aA, aB int32
	var aC, aD, aE, bD, bE, ag, bF, bG, bH, k, l, n, o, p, q, bI int32
	var bJ, bK, bL, bM, bN, r, bO, bP, bQ int32
	w = 0
	aF = m.G1
	if aF == 2 {
		goto f
	}
	c = l0
	f = l1
	N = l2
	d = l3
	ah = w
	g = w
	ai = w
	h = w
g:
	aS = m.G1
	if aS == 2 {
		goto h
	}
	i = w
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	u = ah
	s = ai
k:
	a1 = m.G1
	if a1 == 0 {
		goto l
	}
	t = u
m:
	a3 = m.G1
	if a3|t != 0 {
		goto n
	}
	e = f >> 1
o:
	a7 = m.G1
	if a7 == 0 {
		goto p
	}
	x = t
	P = g
	v = h
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	R = P
s:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	ar = R
w:
	bf = m.G1
	if bf == 0 {
		goto x
	}
	E = x
	U = ar
y:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
A:
	bi = m.G1
	if bi == 0 {
		goto B
	}
	y = e
	z = E
	A = U
	B = v
c:
	bj = m.G1
	if bj == 0 {
		goto C
	}
	F = c
D:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
F:
	bn = m.G1
	if bn == 0 {
		goto G
	}
	at = F
	G = y
	V = z
	W = A
	X = B
H:
	bo = m.G1
	if bo == 0 {
		goto I
	}
	H = at
J:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
L:
	bs = m.G1
	if bs == 0 {
		goto M
	}
	au = H
	av = G
	Y = V
	Z = W
	aa = X
N:
	bt = m.G1
	if bt == 0 {
		goto O
	}
	J = au
	K = av
P:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 5) != 0 {
		goto Q
	}
R:
	bz = m.G1
	if bz == 0 {
		goto S
	}
	L = J
	ac = K
	ad = Y
	ae = Z
	af = aa
T:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(i == 6) != 0 {
		goto U
	}
V:
	bC = m.G1
	if bC == 0 {
		goto W
	}
	aA = L
	aB = ac
	aC = ad
	aD = ae
	aE = af
X:
	bD = m.G1
	if bD == 0 {
		goto Y
	}
	ag = aA
Z:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 7) != 0 {
		goto aa
	}
ab:
	bH = m.G1
	if bH == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 32
	aJ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = aK
	f = aR
	N = aL
	d = aM
	ah = aN
	g = aO
	ai = aP
	h = aQ
	goto g
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = q
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = p
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 32
	m.StepsLeft = b
	return 0
h:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	i = aY
	goto i
j:
	a0 = m.G0
	aj = a0 - 32
	m.G0 = aj
	u = base.B2i32(c == 0)
	s = aj
	goto k
l:
	if u != 0 {
		y = f
		z = u
		A = g
		B = h
		goto c
	}
	if c&3 != 0 {
		y = f
		z = u
		A = g
		B = h
		goto c
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if a2&8 != 0 {
		y = f
		z = u
		A = g
		B = h
		goto c
	}
	t = base.B2i32(f&1 == 0)
	goto m
n:
	a4 = m.G1
	ak = 0
	if base.B2i32(a4 == ak)|base.B2i32(i == ak) != 0 {
		goto ad
	}
	al = f
ae:
	e = al
	goto o
ad:
	m.StepsLeft = b - 1
	a5 = Fn7484(m, f)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		k = c
		l = f
		n = t
		o = g
		p = h
		q = 0
		goto a
	}
	al = a5
	goto ae
p:
	if uint32(e-128) <= 4294967039 {
		at = c
		G = e
		V = t
		W = g
		X = h
		goto H
	}
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a8&31 != 12 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	O = a9 & -2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 27867536 {
		an = 6
		goto ag
	}
	am = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if am != 0 {
		O = am
		goto af
	}
d:
	an = 0
ag:
	if an == 0 {
		au = c
		av = e
		Y = t
		Z = g
		aa = h
		goto N
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba&31 != 12 {
		L = c
		ac = e
		ad = t
		ae = g
		af = h
		goto T
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = ao & -2
	x = ap
	P = ap
	v = ao
	goto q
r:
	D = P
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 27718020 {
		ar = D
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if Q != 0 {
		D = Q
		goto ah
	}
	R = Q
	goto s
t:
	m.StepsLeft = b - 1
	Fn5139(m, x, 27718020)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bd = m.G1
	if bd == aq {
		k = c
		l = e
		n = x
		o = R
		p = v
		q = aq
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	as = c + 20
	if v&1 == 0 {
		goto ai
	}
	T = as
aj:
	E = T + 372
	U = T
	goto y
ai:
	S = *(*int32)(unsafe.Add(a, uint32(as)))
	if S == 0 {
		aA = c
		aB = e
		aC = x
		aD = S
		aE = v
		goto X
	}
	T = S
	goto aj
z:
	m.StepsLeft = b - 1
	Fn2165(m, c, E, N, e, 0, d)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		k = c
		l = e
		n = E
		o = U
		p = v
		q = 2
		goto a
	}
	goto A
B:
	m.G0 = s + 32
	m.StepsLeft = b
	return 2
C:
	bk = *(*int32)(unsafe.Add(a, _consts[4]))
	F = bk
	goto D
E:
	m.StepsLeft = b - 1
	Fn5099(m, F, 25218111, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		k = F
		l = y
		n = z
		o = A
		p = B
		q = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	bp = *(*int32)(unsafe.Add(a, _consts[7]))
	H = bp
	goto J
K:
	m.StepsLeft = b - 1
	Fn5099(m, H, 25369322, s)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		k = H
		l = G
		n = V
		o = W
		p = X
		q = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	C = d + 4
b:
	I = *(*int32)(unsafe.Add(a, uint32(C)))
	if I == 0 {
		goto ak
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if bv&8220 != 0 {
		goto al
	}
	ay = I
am:
	az = ay
an:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = az
	J = bu
	K = s + 16
	goto P
e:
	switch d {
	case 0:
		C = 28518452
		goto b
	default:
	case 2:
		goto ao
	case 6:
		goto ap
	}
	if d&1 != 0 {
		goto aq
	}
	aw = 28520028
ar:
	C = aw
	goto b
ap:
	C = 28518448
	goto b
ao:
	C = 28518444
	goto b
aq:
	aw = 28518380
	goto ar
ak:
	az = 0
	goto an
al:
	ax = I
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(ax+20)))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if bw&8220 != 0 {
		ax = ab
		goto as
	}
	ay = ab
	goto am
Q:
	m.StepsLeft = b - 1
	Fn5099(m, J, 25361322, K)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		k = J
		l = K
		n = Y
		o = Z
		p = aa
		q = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn5140(m, L, 25218094)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		k = L
		l = ac
		n = ad
		o = ae
		p = af
		q = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bE = *(*int32)(unsafe.Add(a, _consts[11]))
	ag = bE
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5099(m, ag, 25186842, 0)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		k = ag
		l = aB
		n = aC
		o = aD
		p = aE
		q = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ax, ay, az, aA, aB, i, aC, aD, aE, aF, aG, aH, aI, e, d int32
	var f, I, Y, J, K, aJ, aK, aL, aM, aN, aO, aP, g, aQ, aR, z int32
	var Z, aS, aa, ab, ac, aT, aU, aV, aW, D, aX, E, aY, ad, F, aZ int32
	var L, w, ae, af, ag, ah, N, ai, aj, ak, O, al, am, a0, A, P int32
	var an, Q, ao, R, u, x, a1, a2, ap, a3, c, a4, a5, a6, a7, a8 int32
	var S, y, a9, ba, bb, v, bc, bd, be, j, bf, aq, B, bg, bh, bi int32
	var ar, bj, bk, bl, G, bm, bn, H, bo, bp, bq, T, br, bs, as, bt int32
	var bu, at, au, av, aw, U, bv, bw, V, bx, by, bz, W, bA, bB, k int32
	var l, n, o, p, q, r, bC, bD, bE, bF, bG, bH, s, bI, bJ, bK int32
	var bL, X, h, t int64
	_, _ = bs, bt
	C = 0
	ax = m.G1
	if ax == 2 {
		goto e
	}
	e = l0
	d = l1
	f = l2
	I = l3
	Y = C
	J = C
	K = C
	X = 0
f:
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	g = C
h:
	aQ = m.G1
	aR = m.G1
	if aR != 0 {
		goto i
	}
	z = base.B2i32(e != f)
j:
	if z != 0 {
		goto k
	}
	Z = 1
l:
	if Z != 0 {
		goto m
	}
n:
	aV = m.G1
	if aV == 0 {
		goto o
	}
	R = z
	u = J
	x = K
	h = X
p:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	c = R
r:
	a4 = m.G1
	if a4 == 0 {
		goto s
	}
t:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
v:
	a7 = m.G1
	if a7 == 0 {
		goto w
	}
x:
	a8 = m.G1
	if a8 == 0 {
		goto y
	}
	y = x
z:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
	v = u
B:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 4) != 0 {
		goto C
	}
	j = d
D:
	bf = m.G1
	if bf == 0 {
		goto E
	}
	B = f
F:
	bg = m.G1
	if bg == 0 {
		goto G
	}
H:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 5) != 0 {
		goto I
	}
d:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	G = e
K:
	bm = m.G1
	if bm == 0 {
		goto L
	}
	H = G
M:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(g == 6) != 0 {
		goto N
	}
	T = H
O:
	br = m.G1
	if br == 0 {
		goto P
	}
	au = T
	av = j
Q:
	aw = au
	U = av
R:
	bv = m.G1
	if bv == 0 {
		goto S
	}
	V = aw
T:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(g == 7) != 0 {
		goto U
	}
V:
	bz = m.G1
	if bz == 0 {
		goto W
	}
	W = U
X:
	bA = m.G1
	if bA == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 36
	aB = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bL = *(*int64)(unsafe.Add(a, uint32(i)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = aC
	d = aI
	f = aD
	I = aE
	Y = aF
	J = aG
	K = aH
	X = bL
	goto f
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = r
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(s)+28)) = t
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 36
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
	z = Y
	goto j
k:
	Z = aQ
	goto l
m:
	aS = m.G1
	aa = 0
	if base.B2i32(aS == aa)|base.B2i32(g == aa) != 0 {
		goto Z
	}
aa:
	aU = m.G1
	if aU == 0 {
		goto ab
	}
	goto n
Z:
	ab = 1
	ac = 0
	m.StepsLeft = b - 1
	Fn2377(m, e, ab, 25186227, ac)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == ab {
		k = e
		l = d
		n = f
		o = z
		p = J
		q = K
		t = X
		r = ac
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b
	return 0
o:
	if d != 0 {
		goto ac
	}
	an = z
	Q = 0
ad:
	ao = Q + 53
	R = an
	u = Q
	x = ao
	h = base.I64_extend_i32_u(ao)
	goto p
ac:
	if d&3 == 0 {
		w = d
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aW == 0 {
		goto ae
	}
	D = d + 1
	if D&3 == 0 {
		w = D
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aX == 0 {
		A = D
		goto c
	}
	E = d + 2
	if E&3 == 0 {
		w = E
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aY == 0 {
		A = E
		goto c
	}
	ad = 3
	F = d + ad
	if F&ad == 0 {
		w = F
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aZ == 0 {
		A = F
		goto c
	}
	L = d + 4
	if L&3 != 0 {
		A = L
		goto c
	}
	w = L
b:
	ae = w - 5
	af = w - 4
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 4
	ah = ae + ag
	N = af + ag
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	aj = -2139062144
	if (16843008-ai|ai)&aj == aj {
		ae = ah
		af = N
		goto af
	}
	ak = ah
	O = N
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 1
	am = ak + al
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if a0 != 0 {
		ak = am
		O = O + al
		goto ag
	}
	A = am
c:
	P = A - d
ah:
	an = P
	Q = P & 1073741823
	goto ad
ae:
	P = 0
	goto ah
q:
	m.StepsLeft = b - 1
	a2 = Fn2302(m, h)
	a = m.M
	b = m.StepsLeft
	ap = 1
	a3 = m.G1
	if a3 == ap {
		k = e
		l = d
		n = f
		o = R
		p = u
		q = x
		t = h
		r = ap
		goto a
	}
	c = a2
	goto r
s:
	if c != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 7
	goto t
u:
	m.StepsLeft = b - 1
	Fn2370(m, e, 7)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		k = e
		l = d
		n = f
		o = c
		p = u
		q = x
		t = h
		r = 2
		goto a
	}
	goto v
w:
	m.StepsLeft = b
	return 0
y:
	if x != 0 {
		goto ai
	}
aj:
	S = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	if u != 0 {
		goto ak
	}
al:
	y = S
	goto z
ai:
	base.MemoryFill(m, c, int32(0), x)
	goto aj
ak:
	base.MemoryCopy(m, S, d, u)
	goto al
A:
	m.StepsLeft = b - 1
	ba = Fn2378(m, e, e, d)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		k = e
		l = d
		n = f
		o = c
		p = u
		q = y
		t = h
		r = 3
		goto a
	}
	v = ba
	goto B
C:
	m.StepsLeft = b - 1
	bd = Fn2378(m, e, f, I)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		k = e
		l = d
		n = f
		o = c
		p = v
		q = y
		t = h
		r = 4
		goto a
	}
	j = bd
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	B = base.B2i32(j == aq)
	goto F
G:
	if B != 0 {
		goto d
	}
	if v == 0 {
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if bh == 0 {
		W = j
		goto X
	}
	goto H
I:
	ar = 1
	m.StepsLeft = b - 1
	Fn2377(m, e, ar, 25262620, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == ar {
		k = e
		l = j
		n = B
		o = c
		p = v
		q = y
		t = h
		r = 5
		goto a
	}
	goto d
J:
	bl = *(*int32)(unsafe.Add(a, _consts[19]))
	G = base.B2i32(bl == 0)
	goto K
L:
	if G != 0 {
		aw = G
		U = j
		goto R
	}
	bn = *(*int32)(unsafe.Add(a, _consts[20]))
	H = bn
	goto M
N:
	m.StepsLeft = b - 1
	bp = m.T0[H].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		k = H
		l = j
		n = B
		o = c
		p = v
		q = y
		t = h
		r = 6
		goto a
	}
	T = bp
	goto O
P:
	bs = 28492568
	as = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = as - T
	bt = 28492604
	bu = *(*int32)(unsafe.Add(a, _consts[22]))
	at = bu - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = at
	au = at
	av = as
	goto Q
S:
	bw = *(*int32)(unsafe.Add(a, _consts[23]))
	V = bw
	goto T
U:
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		k = V
		l = U
		n = B
		o = c
		p = v
		q = y
		t = h
		r = 7
		goto a
	}
	goto V
W:
	m.StepsLeft = b
	return 0
Y:
	bB = *(*int32)(unsafe.Add(a, uint32(W)+16))
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bB + 1
	m.StepsLeft = b
	return c
}
func Fn2386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, ae, af, ag, ah, ai, f, aj, ak, al, am, an, ao, p, d, g int32
	var C, L, N, ap, aq, ar, as, at, au, av, j, aw, k, ax, O, ay int32
	var P, D, q, b, Q, az, E, aA, R, r, l, h, aB, S, T, F int32
	var G, aC, e, s, aD, aE, aF, aG, aH, aI, U, aJ, aK, V, aL, W int32
	var aM, t, aN, X, aO, aP, H, aQ, aR, aS, aT, u, aU, aV, v, aW int32
	var aX, Y, aY, I, aZ, a0, a1, a2, a3, Z, aa, ab, a4, a5, w, a6 int32
	var a7, ac, ad, a8, x, y, a9, ba, J, bb, bc, bd, K, be, bf, bg int32
	var bh, n, bi, z, A, B, bj, bk, bl, bm, bn, bo, i, bp, bq, br int32
	_, _, _, _, _, _ = aF, aH, aJ, aR, a0, a2
	o = 0
	ae = m.G1
	if ae == 2 {
		goto d
	}
	p = l0
	d = l1
	g = l2
	C = l3
	L = o
	N = o
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	j = o
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	D = p
	q = L
	b = N
	Q = o
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	r = D
	l = g
	h = q
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	e = d
	s = h
m:
	aD = m.G1
	if aD == 0 {
		goto n
	}
	t = s
o:
	aN = m.G1
	X = 0
	if base.B2i32(aN == X)|base.B2i32(j == X) != 0 {
		goto p
	}
	H = t
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	u = H
s:
	aU = m.G1
	if aU == 0 {
		goto t
	}
	v = u
u:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	I = v
w:
	aZ = m.G1
	if aZ == 0 {
		goto x
	}
	aa = I
y:
	ab = aa
z:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
	w = ab
B:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
D:
	ac = e
	ad = w
E:
	a8 = m.G1
	if a8 == 0 {
		goto F
	}
G:
	x = ac
	y = ad
c:
	a9 = m.G1
	if a9 == 0 {
		goto H
	}
	J = x
I:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(j == 3) != 0 {
		goto J
	}
	K = r
K:
	be = m.G1
	if be == 0 {
		goto L
	}
M:
	n = K
a:
	bi = m.G1
	if bi == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 24
	ai = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	an = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+20))
	p = aj
	d = ak
	g = al
	C = am
	L = an
	N = ao
	goto e
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = B
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = b
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
	m.StepsLeft = c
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
	k = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*uint8)(unsafe.Add(a, uint32(k)+22)) = uint8(g)
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ax
	O = *(*int32)(unsafe.Add(a, uint32(k)+36))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+40))
	P = O - ay
	D = base.B2i32(P != g)
	q = P
	b = k
	Q = O
	goto i
j:
	if D == 0 {
		goto O
	}
P:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if aA&2 != 0 {
		n = 8
		goto a
	}
	if q < g {
		goto Q
	}
	R = q
R:
	r = b + 36
	l = R
	h = base.B2i32(65024 < uint32(d-512))
	goto k
O:
	E = 0
	if d == E {
		n = E
		goto a
	}
	if d == Q {
		n = E
		goto a
	}
	goto P
Q:
	R = g
	goto R
l:
	if h != 0 {
		x = d
		y = h
		goto c
	}
	if (d+131071)&d != 0 {
		x = d
		y = h
		goto c
	}
	if 32 < l {
		goto S
	}
	S = d
T:
	if d == 512 {
		goto U
	}
	T = d
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		x = F
		y = h
		goto c
	}
	G = F - 4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	aC = *(*int32)(unsafe.Add(a, _consts[24]))
	e = G
	s = base.B2i32(uint32(G) < uint32(aC))
	goto m
S:
	S = 1024
	goto T
U:
	T = S
	goto V
n:
	if s != 0 {
		goto W
	}
	aE = *(*int32)(unsafe.Add(a, _consts[25]))
	if !(uint32(aE) <= uint32(e)) {
		aF = 28492936
		aG = *(*int32)(unsafe.Add(a, _consts[26]))
		*(*int32)(unsafe.Add(a, uint32(e))) = aG
		*(*int32)(unsafe.Add(a, _consts[26])) = e
		aH = 28492572
		aI = *(*int32)(unsafe.Add(a, _consts[27]))
		U = 1
		*(*int32)(unsafe.Add(a, _consts[27])) = aI - U
		aJ = 28492940
		aK = *(*int32)(unsafe.Add(a, _consts[28]))
		V = aK + U
		*(*int32)(unsafe.Add(a, _consts[28])) = V
		aL = *(*int32)(unsafe.Add(a, _consts[29]))
		W = base.B2i32(V < aL)
		*(*int32)(unsafe.Add(a, _consts[30])) = W
		ac = W
		ad = s
		goto E
	}
W:
	aM = *(*int32)(unsafe.Add(a, _consts[20]))
	t = aM
	goto o
p:
	m.StepsLeft = c - 1
	aO = m.T0[t].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		z = e
		A = t
		B = 0
		goto b
	}
	H = aO
	goto q
r:
	aR = 28492576
	aS = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = aS - H
	aT = *(*int32)(unsafe.Add(a, _consts[19]))
	u = base.B2i32(aT == 0)
	goto s
t:
	if u != 0 {
		ab = u
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, _consts[20]))
	v = aV
	goto u
v:
	m.StepsLeft = c - 1
	aX = m.T0[v].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	Y = 1
	aY = m.G1
	if aY == Y {
		z = e
		A = v
		B = Y
		goto b
	}
	I = aX
	goto w
x:
	a0 = 28492568
	a1 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = a1 - I
	a2 = 28492604
	a3 = *(*int32)(unsafe.Add(a, _consts[22]))
	Z = a3 - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = Z
	aa = Z
	goto y
A:
	a5 = *(*int32)(unsafe.Add(a, _consts[23]))
	w = a5
	goto B
C:
	m.StepsLeft = c - 1
	m.T0[w].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		z = e
		A = w
		B = 2
		goto b
	}
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto G
H:
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	J = ba
	goto I
J:
	m.StepsLeft = c - 1
	bc = Fn2622(m, J, r, l)
	a = m.M
	c = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		z = J
		A = y
		B = 3
		goto b
	}
	K = bc
	goto K
L:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bf - l&65535
	if C == 0 {
		n = K
		goto a
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	bh = bg | 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bh)
	goto M
N:
	m.StepsLeft = c
	return n
}
func Fn2688(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, aE, aF, aG, aH, aI, i, aJ, aK, aL, aM, aN, aO, b, Z, aa int32
	var ab, ac, ad, aP, aQ, aR, aS, aT, aU, aV, j, aW, aX, ae, aY, O int32
	var P, f, aZ, af, a0, a1, u, o, k, Q, a2, ag, ah, a3, a4, v int32
	var a5, a6, w, a7, ai, x, R, a8, aj, a9, ak, S, y, ba, bb, z int32
	var A, B, bc, bd, al, be, C, bf, am, g, an, D, bg, bh, E, ao int32
	var ap, aq, T, bi, ar, as, bj, F, G, H, bk, bl, bm, U, bn, I int32
	var at, au, av, bo, aw, bp, bq, e, V, W, X, br, Y, bs, bt, bu int32
	var ax, bv, bw, ay, az, l, J, K, bx, by, L, bz, bA, bB, bC, aA int32
	var bD, bE, bF, N, bG, aB, bH, aC, d, bI, p, q, r, s, t, bJ int32
	var bK, bL, bM, bN, bO, n, bP, bQ, bR int32
	var aD, bS, bT int64
	_ = bA
	h = 0
	aE = m.G1
	if aE == 2 {
		goto e
	}
	b = l0
	Z = h
	aa = h
	ab = h
	ac = h
	ad = h
f:
	aP = m.G1
	if aP == 2 {
		goto g
	}
	j = h
h:
	aW = m.G1
	if aW == 0 {
		goto i
	}
	O = Z
	P = aa
	f = ac
j:
	aZ = m.G1
	if aZ == 0 {
		goto k
	}
	u = O
	o = P
	k = ab
	Q = ad
l:
	a2 = m.G1
	ag = 0
	if base.B2i32(a2 == ag)|base.B2i32(j == ag) != 0 {
		goto m
	}
	v = u
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	w = v
p:
	a7 = m.G1
	if a7 == 0 {
		goto q
	}
	x = w
	R = o
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	z = x
	A = R
	B = k
t:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
	C = z
v:
	bf = m.G1
	if bf == 0 {
		goto w
	}
	am = C
x:
	g = am
	an = A
	D = B
y:
	bg = m.G1
	if bg == 0 {
		goto z
	}
	ao = an
A:
	ap = g
	aq = ao
	T = D
B:
	bi = m.G1
	if bi == 0 {
		goto C
	}
	F = b
	G = ap
	H = aq
D:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
	U = G
F:
	bn = m.G1
	if bn == 0 {
		d = U
		goto a
	}
	I = F
	at = U
	au = H
	av = T
G:
	bo = m.G1
	if bo == 0 {
		goto H
	}
	e = I
	V = at
	W = au
	X = av
c:
	br = m.G1
	if br == 0 {
		goto I
	}
	l = V
	J = W
	K = X
J:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	L = J
L:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(j == 3) != 0 {
		goto M
	}
N:
	bC = m.G1
	if bC == 0 {
		goto O
	}
P:
	aA = L
Q:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(j == 4) != 0 {
		goto R
	}
	N = l
S:
	bG = m.G1
	if bG == 0 {
		goto T
	}
	aC = N
U:
	d = aC
a:
	bI = m.G1
	if bI == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = aJ
	Z = aO
	aa = aK
	ab = aL
	ac = aM
	ad = aN
	goto f
b:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = t
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = Q
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 24
	m.StepsLeft = c
	return 0
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	j = aV
	goto h
i:
	aX = m.G0
	ae = aX - 16
	m.G0 = ae
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	O = 0
	P = aY
	f = ae
	goto j
k:
	if P != 0 {
		d = O
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = *(*int32)(unsafe.Add(a, uint32(af)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	u = af
	o = a1
	k = f + 4
	Q = a0
	goto l
m:
	ah = 0
	m.StepsLeft = c - 1
	a3 = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, o, ah, k)
	a = m.M
	c = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		p = b
		q = u
		r = o
		s = k
		t = ah
		goto b
	}
	v = a3
	goto n
o:
	if v != 0 {
		d = v
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = base.B2i32(a6 == 0)
	goto p
q:
	if w != 0 {
		I = b
		at = w
		au = o
		av = k
		goto G
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+232))
	x = ai
	R = base.B2i32(ai == 0)
	goto r
s:
	if R != 0 {
		goto d
	}
	aj = int32(*(*int16)(unsafe.Add(a, uint32(x)+40)))
	a9 = base.B2i32(aj < 0)
	if aj < 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(x)+72))
	if ak != 0 {
		g = ak
		an = a9
		D = k
		goto y
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	y = *(*int32)(unsafe.Add(a, uint32(S)))
	ba = base.B2i32(y == 0)
	if y == 0 {
		ap = S
		aq = y
		T = ba
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(y)+24))
	z = S
	A = bb
	B = f + 8
	goto t
u:
	m.StepsLeft = c - 1
	bd = m.T0[A].(func(*base.Module, int32, int32) int32)(m, z, B)
	a = m.M
	c = m.StepsLeft
	al = 1
	be = m.G1
	if be == al {
		p = b
		q = z
		r = A
		s = B
		t = al
		goto b
	}
	C = bd
	goto v
w:
	if C != 0 {
		d = C
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+168))
	bS = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bT = base.I64_div_s(aD+bS-1, aD)
	am = base.I32_wrap_i64(bT)
	goto x
z:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+160))
	E = base.B2i32(uint32(g) <= uint32(bh))
	if E == 0 {
		goto W
	}
	if g != 0 {
		e = b
		V = g
		W = E
		X = D
		goto c
	}
	ao = E
	goto A
W:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	e = b
	V = g
	W = E
	X = D
	goto c
C:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	if as != 0 {
		bj = *(*int32)(unsafe.Add(a, uint32(b)+236))
		F = bj
		G = ar
		H = as
		goto D
	}
	d = 0
	goto a
E:
	m.StepsLeft = c - 1
	bl = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, G, F, 0)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		p = F
		q = G
		r = H
		s = T
		t = 2
		goto b
	}
	U = bl
	goto F
H:
	aw = 0
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	if bp != 5 {
		d = aw
		goto a
	}
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+5)) = uint8(bq)
	d = aw
	goto a
I:
	Y = 14
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if bs != 0 {
		d = Y
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bt == 0 {
		goto X
	}
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+68))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	l = ay
	J = az
	K = base.B2i32(az == 0)
	goto J
X:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+64))
	ax = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bv < 2 {
		d = Y
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ax)+52))
	if bw == 0 {
		d = Y
		goto a
	}
	goto Y
K:
	if K != 0 {
		aA = J
		goto Q
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)+4))
	L = by
	goto L
M:
	m.StepsLeft = c - 1
	bA = m.T0[L].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		p = e
		q = l
		r = L
		s = K
		t = 3
		goto b
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	goto P
R:
	m.StepsLeft = c - 1
	bE = Fn2692(m, e)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		p = e
		q = l
		r = aA
		s = K
		t = 4
		goto b
	}
	N = bE
	goto S
T:
	if N != 0 {
		d = N
		goto a
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aB)
	bH = 5
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(bH)
	aC = aB
	goto U
V:
	m.G0 = f + 16
	m.StepsLeft = c
	return d
}
func Fn3055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, af, ag, ah, ai, aj, g, ak, al, am, an, ao, ap, h, p, i int32
	var S, T, U, aq, ar, as, at, au, av, aw, j, ax, ay, V, F, q int32
	var az, G, x, H, aA, y, z, aB, W, aC, aD, I, aE, aF, A, aG int32
	var aH, X, aI, d, aJ, aK, aL, Y, aM, Z, e, f, aa, J, aN, aO int32
	var B, aP, aQ, aR, b, aS, C, aT, ab, aU, K, aV, ac, ad, D, aW int32
	var L, N, O, aX, aY, aZ, E, ae, a0, P, a1, Q, R, a2, a3, k int32
	var a4, r, s, t, u, v, a5, a6, a7, a8, a9, ba, l, bb, bc, bd int32
	var n, o int64
	w = 0
	af = m.G1
	if af == 2 {
		goto d
	}
	h = l0
	p = l1
	i = l2
	S = w
	T = w
	U = w
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	j = w
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	F = S
	q = U
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	y = F
	z = T
k:
	aB = m.G1
	W = 0
	if base.B2i32(aB == W)|base.B2i32(j == W) != 0 {
		goto l
	}
	I = i
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
	A = h
o:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	d = y
q:
	aJ = m.G1
	if aJ == 0 {
		goto r
	}
	e = A
	f = I
	aa = d
	J = z
s:
	aN = m.G1
	if aN == 0 {
		goto t
	}
	B = aa
u:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
	b = B
w:
	aS = m.G1
	if aS != 0 {
		goto x
	}
	C = base.B2i32(b == 0)
y:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	N = f
	O = C
A:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	aZ = m.G1
	if aZ == 0 {
		k = b
		goto a
	}
	E = N
	ae = O
D:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	Q = e
	R = b
F:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
H:
	k = R
a:
	a4 = m.G1
	if a4 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 24
	aj = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	an = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = ak
	p = ap
	i = al
	S = am
	T = an
	U = ao
	goto e
b:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = v
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = q
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 24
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
	j = aw
	goto g
h:
	ay = m.G0
	V = ay - 16
	m.G0 = V
	F = i
	q = V
	goto i
j:
	G = F
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if 2 <= uint32(x-173) {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(G)+12))
	G = aA
	goto J
L:
	y = H
	z = x
	goto k
K:
	H = x - 118
	switch H {
	case 0, 36, 37, 38:
	default:
		e = h
		f = i
		aa = H
		J = x
		goto s
	}
	goto L
l:
	m.StepsLeft = c - 1
	aC = Fn3150(m, h, 1512, i)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		r = h
		s = i
		t = y
		u = z
		v = 0
		goto b
	}
	I = aC
	goto m
n:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	A = aF
	goto o
p:
	m.StepsLeft = c - 1
	aH = Fn2318(m, A, 52)
	a = m.M
	c = m.StepsLeft
	X = 1
	aI = m.G1
	if aI == X {
		r = A
		s = I
		t = y
		u = z
		v = X
		goto b
	}
	d = aH
	goto q
r:
	if d == 0 {
		goto M
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = n
	aK = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(aK)
	aL = 156
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aL)
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	aM = base.B2i32(p == 52)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aM
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(Y)
	if p == 52 {
		goto N
	}
	Z = 545261568
O:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	k = d
	goto a
M:
	k = 0
	goto a
N:
	Z = 276826112
	goto O
t:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	B = aO
	goto u
v:
	m.StepsLeft = c - 1
	aQ = Fn2318(m, B, 52)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		r = e
		s = f
		t = B
		u = J
		v = 2
		goto b
	}
	b = aQ
	goto w
x:
	C = J
	goto y
z:
	if C != 0 {
		E = f
		ae = C
		goto D
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	aU = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(aU)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	K = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	if f == ab {
		D = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV & 4194824
	ac = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ac <= 0 {
		D = K
		goto c
	}
	ad = ac + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	D = ad
c:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(aW)+140))
	if D <= L {
		k = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = L
	N = L
	O = D
	goto A
B:
	m.StepsLeft = c - 1
	Fn2362(m, e, 25361032, q)
	a = m.M
	c = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		r = e
		s = N
		t = b
		u = O
		v = 3
		goto b
	}
	goto C
E:
	P = 0
	if E == P {
		k = P
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = a1
	R = P
	goto F
G:
	m.StepsLeft = c - 1
	Fn2291(m, Q, E)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		r = Q
		s = E
		t = R
		u = ae
		v = 4
		goto b
	}
	goto H
I:
	m.G0 = q + 16
	m.StepsLeft = c
	return k
}
func Fn3163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ai, aj, ak, al, am, j, an, ao, ap, aq, ar, as, f, e, g int32
	var k, U, V, at, au, av, aw, ax, ay, az, h, aA, W, u, J, aB int32
	var X, K, Y, c, d, Z, aC, aD, aE, aF, aG, aH, aI, aJ, aa, aK int32
	var aL, aM, aN, z, aO, aP, A, aQ, aR, ab, aS, L, aT, aU, aV, aW int32
	var aX, ac, ad, ae, aY, aZ, B, a0, a1, C, a2, v, D, a3, E, a4 int32
	var a5, F, G, a6, a7, a8, N, a9, i, af, O, ba, bb, H, bc, bd int32
	var be, w, bf, bg, I, bh, bi, P, Q, R, bj, ag, bk, bl, S, x int32
	var bm, bn, bo, ah, T, bp, l, n, o, p, q, r, s, bq, br, bs int32
	var bt, bu, bv, t, bw, bx, by int32
	_, _ = aU, aW
	y = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	f = l0
	e = l1
	g = l2
	k = l3
	U = y
	V = y
g:
	at = m.G1
	if at == 2 {
		goto h
	}
	h = y
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	u = U
	J = V
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	c = u
	d = J
	Z = y
m:
	aC = m.G1
	if aC == 0 {
		goto n
	}
o:
	aJ = m.G1
	aa = 0
	if base.B2i32(aJ == aa)|base.B2i32(h == aa) != 0 {
		goto p
	}
q:
	aL = m.G1
	if aL == 0 {
		C = c
		goto b
	}
c:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	z = c
s:
	aO = m.G1
	if aO == 0 {
		goto t
	}
	A = z
u:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	L = A
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
	ad = L
y:
	ae = ad
z:
	aY = m.G1
	if aY == 0 {
		goto A
	}
	B = ae
B:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
D:
	C = B
b:
	a2 = m.G1
	if a2 == 0 {
		goto E
	}
F:
	v = C
	D = d
d:
	a3 = m.G1
	if a3 != 0 {
		goto G
	}
	E = base.B2i32(k == 0)
H:
	a4 = m.G1
	if a4 == 0 {
		goto I
	}
	F = E
	G = D
J:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
	N = g
L:
	a9 = m.G1
	if a9|N == 0 {
		T = F
		goto e
	}
	i = N
	af = F
	O = G
M:
	ba = m.G1
	if ba == 0 {
		goto N
	}
	H = af
O:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
	w = H
Q:
	bf = m.G1
	if bf == 0 {
		goto R
	}
S:
	bg = m.G1
	if bg == 0 {
		goto T
	}
	P = f
	Q = e
	R = w
U:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(h == 5) != 0 {
		goto V
	}
W:
	bl = m.G1
	if bl == 0 {
		goto X
	}
	S = Q
	x = R
Y:
	bm = m.G1
	if bm == 0 {
		goto Z
	}
	ah = x
aa:
	T = ah
e:
	bp = m.G1
	if bp == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 24
	am = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+16))
	as = *(*int32)(unsafe.Add(a, uint32(j)+20))
	f = an
	e = ao
	g = ap
	k = aq
	U = ar
	V = as
	goto g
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
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = r
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 24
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
	h = az
	goto i
j:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	u = base.B2i32(W&1 == 0)
	J = W
	goto k
l:
	if u == 0 {
		goto ac
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if K == 0 {
		v = u
		D = K
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	c = Y
	d = K
	Z = base.B2i32(Y == 0)
	goto m
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	X = J & 254
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(X)
	v = u
	D = X
	goto d
n:
	if Z != 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(aD) <= uint32(d) {
		goto ad
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(aE) <= uint32(d) {
		goto ae
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(aG)) {
		aH = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = aH
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		C = c
		goto b
	}
ad:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if aI == 0 {
		goto c
	}
	goto o
ae:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	C = c
	goto b
p:
	m.StepsLeft = b - 1
	Fn2290(m, c, d)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		l = f
		n = e
		o = g
		p = k
		q = c
		r = d
		s = 0
		goto a
	}
	goto q
r:
	aN = *(*int32)(unsafe.Add(a, _consts[19]))
	z = base.B2i32(aN == 0)
	goto s
t:
	if z != 0 {
		ae = z
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, _consts[20]))
	A = aP
	goto u
v:
	m.StepsLeft = b - 1
	aR = m.T0[A].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aS = m.G1
	if aS == ab {
		l = f
		n = e
		o = g
		p = k
		q = A
		r = d
		s = ab
		goto a
	}
	L = aR
	goto w
x:
	aU = 28492568
	aV = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = aV - L
	aW = 28492604
	aX = *(*int32)(unsafe.Add(a, _consts[22]))
	ac = aX - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = ac
	ad = ac
	goto y
A:
	aZ = *(*int32)(unsafe.Add(a, _consts[23]))
	B = aZ
	goto B
C:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		l = f
		n = e
		o = g
		p = k
		q = B
		r = d
		s = 2
		goto a
	}
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	goto F
G:
	E = k
	goto H
I:
	if E != 0 {
		i = g
		af = E
		O = D
		goto M
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	F = 0
	G = a5
	goto J
K:
	m.StepsLeft = b - 1
	a7 = Fn3146(m, G, g, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		l = f
		n = e
		o = g
		p = F
		q = v
		r = G
		s = 3
		goto a
	}
	N = a7
	goto L
N:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	H = bb
	goto O
P:
	m.StepsLeft = b - 1
	bd = Fn2318(m, H, 16)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		l = f
		n = e
		o = i
		p = H
		q = v
		r = O
		s = 4
		goto a
	}
	w = bd
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = w
	goto S
T:
	if w != 0 {
		S = e
		x = w
		goto Y
	}
	I = 0
	bh = base.B2i32(i == I)
	if i == I {
		T = I
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	P = bi
	Q = bh
	R = I
	goto U
V:
	ag = 1
	m.StepsLeft = b - 1
	Fn2883(m, P, i, ag)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == ag {
		l = P
		n = Q
		o = i
		p = R
		q = v
		r = O
		s = 5
		goto a
	}
	goto W
X:
	m.StepsLeft = b
	return 0
Z:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(S)+13)))
	bo = bn | 4
	*(*uint16)(unsafe.Add(a, uint32(S)+13)) = uint16(bo)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	ah = 1
	goto aa
ab:
	m.StepsLeft = b
	return T
}
func Fn3347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, ax, ay, az, aA, aB, l, aC, aD, aE, aF, aG, aH, aI, n, C int32
	var g, o, Q, R, S, aJ, aK, aL, aM, aN, aO, aP, s, aQ, Z, aR int32
	var aS, T, aT, aU, U, aa, d, e, ab, ac, aV, aW, c, f, aX, ad int32
	var aY, V, ae, aZ, D, E, t, a0, W, a1, a2, F, a3, af, a4, u int32
	var v, G, a5, ag, a6, a7, H, a8, ah, ai, aj, ak, a9, al, w, am int32
	var I, ba, bb, J, bc, bd, be, K, bf, bg, L, N, X, bh, an, ao int32
	var ap, aq, ar, p, h, q, bi, as, at, au, bj, av, i, j, k, bk int32
	var bl, O, bm, bn, bo, Y, bp, aw, bq, br, x, y, z, A, B, bs int32
	var bt, bu, bv, bw, bx, r, by, bz, bA int32
	P = 0
	ax = m.G1
	if ax == 2 {
		goto d
	}
	n = l0
	C = l1
	g = l2
	o = l3
	Q = l4
	R = P
	S = P
e:
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	s = P
g:
	aQ = m.G1
	Z = 0
	if base.B2i32(aQ == Z)|base.B2i32(s == Z) != 0 {
		goto h
	}
	T = R
i:
	aT = m.G1
	aU = m.G1
	if aU != 0 {
		goto j
	}
	U = base.B2i32(T == 0)
k:
	if U != 0 {
		goto l
	}
	aa = 1
m:
	if aa != 0 {
		goto n
	}
o:
	bq = m.G1
	if bq == 0 {
		goto p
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
	l = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = aC
	C = aI
	g = aD
	o = aE
	Q = aF
	R = aG
	S = aH
	goto e
c:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = B
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(r))) = n
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = A
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 28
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
	s = aP
	goto g
h:
	m.StepsLeft = b - 1
	aR = Fn3334(m, n, C, g, o)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		x = C
		y = Q
		z = R
		A = S
		B = 0
		goto c
	}
	T = aR
	goto i
j:
	U = T
	goto k
l:
	aa = aT
	goto m
n:
	d = C
	e = Q
	ab = U
	ac = S
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = m.G1
	if aV == 0 {
		goto r
	}
	c = ab
	f = ac
s:
	aX = m.G1
	if aX == 0 {
		goto t
	}
	D = e
	E = c
	t = f
u:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(s == 1) != 0 {
		goto v
	}
	F = D
w:
	a3 = m.G1
	if a3 == 0 {
		goto x
	}
	u = F
	v = E
	G = t
y:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(s == 2) != 0 {
		goto z
	}
	H = G
A:
	a8 = m.G1
	if a8 == 0 {
		goto B
	}
	ai = u
	aj = v
	ak = H
C:
	a9 = m.G1
	if a9 != 0 {
		goto D
	}
	al = 1
E:
	w = al
	am = aj
	I = ak
F:
	ba = m.G1
	if ba == 0 {
		goto G
	}
	J = am
H:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(s == 3) != 0 {
		goto I
	}
	K = J
J:
	bf = m.G1
	if bf == 0 {
		goto K
	}
	L = w
	N = K
	X = I
L:
	bh = m.G1
	if bh == 0 {
		goto M
	}
	aq = L
	ar = X
N:
	p = aq
	h = N
	q = ar
a:
	bi = m.G1
	if bi == 0 {
		goto O
	}
	as = p
	at = h
	au = q
P:
	bj = m.G1
	if bj != 0 {
		goto Q
	}
	av = 1
R:
	i = av
	j = at
	k = au
b:
	bk = m.G1
	if bk == 0 {
		goto S
	}
	O = d
T:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(s == 4) != 0 {
		goto U
	}
	Y = j
V:
	bp = m.G1
	if Y != 0 {
		goto W
	}
	aw = 1
X:
	if aw == 0 {
		d = O
		e = i
		ab = Y
		ac = k
		goto q
	}
	goto o
r:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	c = 0
	f = aW - 19
	goto s
t:
	switch f {
	case 0, 96:
		as = e
		at = c
		au = f
		goto P
	default:
		p = e
		h = c
		q = f
		goto a
	case 30:
	case 31:
		goto Y
	case 34, 35, 36, 37, 38, 39, 85, 86, 87, 88, 89, 93:
		ai = e
		aj = c
		ak = f
		goto C
	case 84, 90, 91, 92:
		w = e
		am = c
		I = f
		goto F
	case 95, 154, 155, 162:
		i = e
		j = c
		k = f
		goto b
	case 156:
		L = e
		N = c
		X = f
		goto L
	}
	if e != 0 {
		p = e
		h = c
		q = f
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	D = aZ
	E = 1
	t = ae
	goto u
Y:
	if e == 0 {
		goto Z
	}
	ad = 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	V = aY & 16
	if V != 0 {
		p = ad
		h = c
		q = V
		goto a
	}
	i = ad
	j = c
	k = V
	goto b
Z:
	i = 1
	j = c
	k = f
	goto b
v:
	W = 1
	m.StepsLeft = b - 1
	a1 = Fn3347(m, n, D, g, o, W)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == W {
		x = d
		y = D
		z = E
		A = t
		B = W
		goto c
	}
	F = a1
	goto w
x:
	if F != 0 {
		p = F
		h = E
		q = t
		goto a
	}
	af = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	u = af
	v = af
	G = a4
	goto y
z:
	ag = 1
	m.StepsLeft = b - 1
	a6 = Fn3347(m, n, G, g, o, ag)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == ag {
		x = d
		y = u
		z = v
		A = G
		B = 2
		goto c
	}
	H = a6
	goto A
B:
	ah = base.B2i32(H == 0)
	if H == 0 {
		i = u
		j = v
		k = ah
		goto b
	}
	p = u
	h = v
	q = ah
	goto a
D:
	al = ai
	goto E
G:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = bb
	goto H
I:
	m.StepsLeft = b - 1
	bd = Fn3347(m, n, J, g, o, w)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		x = d
		y = w
		z = J
		A = I
		B = 3
		goto c
	}
	K = bd
	goto J
K:
	bg = base.B2i32(K == 0)
	if K == 0 {
		i = w
		j = bg
		k = I
		goto b
	}
	m.StepsLeft = b
	return 1
M:
	if L != 0 {
		p = L
		h = N
		q = X
		goto a
	}
	an = 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ap = base.B2i32(ao == 45)
	if ao == 45 {
		i = an
		j = N
		k = ap
		goto b
	}
	aq = an
	ar = ap
	goto N
O:
	m.StepsLeft = b
	return h
Q:
	av = as
	goto R
S:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = bl
	goto T
U:
	m.StepsLeft = b - 1
	bn = Fn3334(m, n, O, g, o)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		x = O
		y = i
		z = j
		A = k
		B = 4
		goto c
	}
	Y = bn
	goto V
W:
	aw = bp
	goto X
p:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	m.StepsLeft = b
	return base.B2i32(br != 122)
}
func Fn3712(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, T, U, V, W, X, y, Y, Z, c, z, aa, ab, ac, ad, ae int32
	var af, ag, d, ah, ai, g, aj, A, ak, al, B, am, an, h, ao, ap int32
	var C, aq, D, ar, as, i, at, au, av, E, aw, ax, j, ay, az, aA int32
	var F, aB, aC, k, aD, aE, aF, G, aG, aH, l, aI, aJ, aK, H, aL int32
	var aM, n, aN, aO, aP, I, aQ, aR, o, aS, aT, aU, J, aV, aW, p int32
	var aX, aY, aZ, K, a0, a1, q, a2, a3, a4, L, a5, a6, r, a7, a8 int32
	var a9, N, ba, bb, s, bc, bd, be, O, bf, bg, t, bh, bi, u, bj int32
	var bk, bl, v, bm, bn, bo, bp, bq, P, Q, R, br, bs, w, bt, bu int32
	var e, f, bv, bw, bx, by, bz, bA, S, bB, bC, bD int32
	_, _ = bn, bp
	x = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	c = l0
	z = x
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	d = x
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	g = z
h:
	aj = m.G1
	A = 0
	if base.B2i32(aj == A)|base.B2i32(d == A) != 0 {
		goto i
	}
	B = g
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	h = B
l:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(d == 1) != 0 {
		goto m
	}
	D = h
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	i = D
p:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(d == 2) != 0 {
		goto q
	}
	E = i
r:
	aw = m.G1
	if aw == 0 {
		goto s
	}
	j = E
t:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(d == 3) != 0 {
		goto u
	}
	F = j
v:
	aB = m.G1
	if aB == 0 {
		goto w
	}
	k = F
x:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(d == 4) != 0 {
		goto y
	}
	G = k
z:
	aG = m.G1
	if aG == 0 {
		goto A
	}
	l = G
B:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(d == 5) != 0 {
		goto C
	}
	H = l
D:
	aL = m.G1
	if aL == 0 {
		goto E
	}
	n = H
F:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(d == 6) != 0 {
		goto G
	}
	I = n
H:
	aQ = m.G1
	if aQ == 0 {
		goto I
	}
	o = I
J:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(d == 7) != 0 {
		goto K
	}
	J = o
L:
	aV = m.G1
	if aV == 0 {
		goto M
	}
	p = J
N:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(d == 8) != 0 {
		goto O
	}
	K = p
P:
	a0 = m.G1
	if a0 == 0 {
		goto Q
	}
	q = K
R:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(d == 9) != 0 {
		goto S
	}
	L = q
T:
	a5 = m.G1
	if a5 == 0 {
		goto U
	}
	r = L
V:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(d == 10) != 0 {
		goto W
	}
	N = r
X:
	ba = m.G1
	if ba == 0 {
		goto Y
	}
	s = N
Z:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 11) != 0 {
		goto aa
	}
	O = s
ab:
	bf = m.G1
	if bf == 0 {
		goto ac
	}
	t = O
ad:
	bh = m.G1
	if bh == 0 {
		goto ae
	}
	u = t
af:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(d == 12) != 0 {
		goto ag
	}
	v = u
ah:
	bm = m.G1
	if bm == 0 {
		goto ai
	}
	Q = v
aj:
	R = Q
ak:
	br = m.G1
	if br == 0 {
		goto al
	}
	w = R
am:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(d == 13) != 0 {
		goto an
	}
b:
	m.StepsLeft = b
	return
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = Y
	z = Z
	goto d
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = f
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(S))) = c
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = e
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	m.StepsLeft = b
	return
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	d = ag
	goto f
g:
	if c == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = ai
	goto h
i:
	m.StepsLeft = b - 1
	ak = Fn2356(m, g)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		e = g
		f = 0
		goto a
	}
	B = ak
	goto j
k:
	an = *(*int32)(unsafe.Add(a, uint32(c)+36))
	h = an
	goto l
m:
	m.StepsLeft = b - 1
	ap = Fn2356(m, h)
	a = m.M
	b = m.StepsLeft
	C = 1
	aq = m.G1
	if aq == C {
		e = h
		f = C
		goto a
	}
	D = ap
	goto n
o:
	as = *(*int32)(unsafe.Add(a, uint32(c)+40))
	i = as
	goto p
q:
	m.StepsLeft = b - 1
	au = Fn2356(m, i)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		e = i
		f = 2
		goto a
	}
	E = au
	goto r
s:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+44))
	j = ax
	goto t
u:
	m.StepsLeft = b - 1
	az = Fn2356(m, j)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		e = j
		f = 3
		goto a
	}
	F = az
	goto v
w:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	k = aC
	goto x
y:
	m.StepsLeft = b - 1
	aE = Fn2356(m, k)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		e = k
		f = 4
		goto a
	}
	G = aE
	goto z
A:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	l = aH
	goto B
C:
	m.StepsLeft = b - 1
	aJ = Fn2356(m, l)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		e = l
		f = 5
		goto a
	}
	H = aJ
	goto D
E:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	n = aM
	goto F
G:
	m.StepsLeft = b - 1
	aO = Fn2356(m, n)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		e = n
		f = 6
		goto a
	}
	I = aO
	goto H
I:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	o = aR
	goto J
K:
	m.StepsLeft = b - 1
	aT = Fn2356(m, o)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		e = o
		f = 7
		goto a
	}
	J = aT
	goto L
M:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	p = aW
	goto N
O:
	m.StepsLeft = b - 1
	aY = Fn2356(m, p)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		e = p
		f = 8
		goto a
	}
	K = aY
	goto P
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	q = a1
	goto R
S:
	m.StepsLeft = b - 1
	a3 = Fn2356(m, q)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		e = q
		f = 9
		goto a
	}
	L = a3
	goto T
U:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	r = a6
	goto V
W:
	m.StepsLeft = b - 1
	a8 = Fn2356(m, r)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		e = r
		f = 10
		goto a
	}
	N = a8
	goto X
Y:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+76))
	s = bb
	goto Z
aa:
	m.StepsLeft = b - 1
	bd = Fn2356(m, s)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		e = s
		f = 11
		goto a
	}
	O = bd
	goto ab
ac:
	bg = *(*int32)(unsafe.Add(a, _consts[19]))
	t = base.B2i32(bg == 0)
	goto ad
ae:
	if t != 0 {
		R = t
		goto ak
	}
	bi = *(*int32)(unsafe.Add(a, _consts[20]))
	u = bi
	goto af
ag:
	m.StepsLeft = b - 1
	bk = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		e = u
		f = 12
		goto a
	}
	v = bk
	goto ah
ai:
	bn = 28492568
	bo = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = bo - v
	bp = 28492604
	bq = *(*int32)(unsafe.Add(a, _consts[22]))
	P = bq - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = P
	Q = P
	goto aj
al:
	bs = *(*int32)(unsafe.Add(a, _consts[23]))
	w = bs
	goto am
an:
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		e = w
		f = 13
		goto a
	}
	goto b
	goto b
}
func Fn3714(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ag, ah, ai, aj, ak, n, al, am, an, ao, ap, aq, e, P, Q int32
	var R, S, T, ar, as, at, au, av, aw, ax, d, ay, q, o, r, az int32
	var J, s, t, c, j, u, K, aA, U, V, aB, aC, v, aD, aE, w int32
	var aF, aG, x, y, aH, aI, W, aJ, z, aK, X, Y, k, aL, aM, L int32
	var aN, Z, aO, aP, A, aQ, aR, aS, B, aT, aa, ab, aU, aV, C, aW int32
	var aX, aY, aZ, D, a0, a1, a2, a3, E, a4, a5, a6, a7, ac, F, G int32
	var a8, a9, H, ba, bb, bc, N, bd, be, bf, bg, bh, ad, ae, af, bi int32
	var bj, O, bk, bl, I, bm, f, g, h, i, bn, bo, bp, bq, br, bs int32
	var p, bt, bu, bv int32
	var bw, bx int64
	_, _ = be, bg
	l = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	e = l0
	P = l
	Q = l
	R = l
	S = l
	T = l
d:
	ar = m.G1
	if ar == 2 {
		goto e
	}
	d = l
f:
	ay = m.G1
	if ay == 0 {
		goto g
	}
	t = P
	c = Q
	j = R
	u = S
	K = T
h:
	aA = m.G1
	U = 0
	if base.B2i32(aA == U)|base.B2i32(d == U) != 0 {
		goto i
	}
	v = t
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	w = v
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	x = w
	y = u
n:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
	z = x
p:
	aK = m.G1
	if z != 0 {
		goto q
	}
	X = 1
r:
	if X == 0 {
		I = z
		goto b
	}
	Y = z
	k = y
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	L = Y
u:
	aN = m.G1
	if aN == 0 {
		goto v
	}
	A = L
w:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
	B = A
y:
	aT = m.G1
	if B != 0 {
		goto z
	}
	aa = 1
A:
	if aa == 0 {
		I = B
		goto b
	}
	ab = B
B:
	aU = m.G1
	if aU == 0 {
		goto C
	}
	C = ab
D:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
F:
	aY = m.G1
	if aY == 0 {
		goto G
	}
	D = C
H:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
J:
	a2 = m.G1
	if a2 == 0 {
		goto K
	}
	E = D
L:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
N:
	a6 = m.G1
	if a6 == 0 {
		goto O
	}
	F = E
	G = c
P:
	a8 = m.G1
	if a8 == 0 {
		goto Q
	}
	H = G
R:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(d == 6) != 0 {
		goto S
	}
	N = H
T:
	bd = m.G1
	if bd == 0 {
		goto U
	}
	ae = N
V:
	af = ae
W:
	bi = m.G1
	if bi == 0 {
		goto X
	}
	O = af
Y:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(d == 7) != 0 {
		goto Z
	}
aa:
	I = F
b:
	bm = m.G1
	if bm == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 24
	ak = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = al
	P = aq
	Q = am
	R = an
	S = ao
	T = ap
	goto d
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = i
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = K
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 24
	m.StepsLeft = b
	return 0
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	d = ax
	goto f
g:
	q = m.G0
	o = q + -64
	m.G0 = o
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(q+-12))) = s
	*(*int32)(unsafe.Add(a, uint32(q+-16))) = J
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = J
	t = q + -32
	c = r
	j = o
	u = s
	K = az
	goto h
i:
	V = 0
	m.StepsLeft = b - 1
	aB = Fn3715(m, K, V, 25334125, t)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		f = t
		g = c
		h = u
		i = V
		goto a
	}
	v = aB
	goto j
k:
	if v != 0 {
		I = v
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	w = base.B2i32(aE == 0)
	goto l
m:
	if w != 0 {
		Y = w
		k = u
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bw
	x = aG
	y = j + 16
	goto n
o:
	m.StepsLeft = b - 1
	aI = Fn3715(m, x, 0, 25334229, y)
	a = m.M
	b = m.StepsLeft
	W = 1
	aJ = m.G1
	if aJ == W {
		f = x
		g = c
		h = y
		i = W
		goto a
	}
	z = aI
	goto p
q:
	X = aK
	goto r
t:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	L = base.B2i32(aM == 0)
	goto u
v:
	if L == 0 {
		goto ac
	}
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = bx
	A = aP
	goto w
ac:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aO = base.B2i32(Z == 0)
	if Z == 0 {
		ab = aO
		goto B
	}
	goto ad
x:
	m.StepsLeft = b - 1
	aR = Fn3715(m, A, 0, 25334016, j)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		f = A
		g = c
		h = k
		i = 2
		goto a
	}
	B = aR
	goto y
z:
	aa = aT
	goto A
C:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = aV
	goto D
E:
	m.StepsLeft = b - 1
	Fn3711(m, C)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		f = C
		g = c
		h = k
		i = 3
		goto a
	}
	goto F
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	D = aZ
	goto H
I:
	m.StepsLeft = b - 1
	Fn3712(m, D)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		f = D
		g = c
		h = k
		i = 4
		goto a
	}
	goto J
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = a3
	goto L
M:
	m.StepsLeft = b - 1
	Fn3713(m, E)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		f = E
		g = c
		h = k
		i = 5
		goto a
	}
	goto N
O:
	a7 = *(*int32)(unsafe.Add(a, _consts[19]))
	ac = 0
	F = ac
	G = base.B2i32(a7 == ac)
	goto P
Q:
	if G != 0 {
		af = G
		goto W
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[20]))
	H = a9
	goto R
S:
	m.StepsLeft = b - 1
	bb = m.T0[H].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		f = F
		g = H
		h = k
		i = 6
		goto a
	}
	N = bb
	goto T
U:
	be = 28492568
	bf = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = bf - N
	bg = 28492604
	bh = *(*int32)(unsafe.Add(a, _consts[22]))
	ad = bh - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = ad
	ae = ad
	goto V
X:
	bj = *(*int32)(unsafe.Add(a, _consts[23]))
	O = bj
	goto Y
Z:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		f = F
		g = O
		h = k
		i = 7
		goto a
	}
	goto aa
ab:
	m.G0 = j - -64
	m.StepsLeft = b
	return I
}
func Fn4012(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, G, H, I, J, K, B, L, N, c, C, O, P, Q, R, S int32
	var T, U, d, V, W, h, X, D, Y, Z, aa, i, ab, E, ac, ad int32
	var ae, j, af, ag, ah, ai, k, aj, ak, al, am, l, an, ao, ap, aq int32
	var n, ar, as, at, au, o, av, aw, ax, ay, p, az, aA, aB, aC, q int32
	var aD, aE, aF, aG, r, aH, aI, aJ, aK, s, aL, aM, aN, aO, t, aP int32
	var aQ, aR, aS, u, aT, aU, aV, aW, v, aX, aY, aZ, a0, w, a1, a2 int32
	var a3, a4, x, a5, a6, a7, a8, y, a9, ba, bb, bc, z, bd, be, e int32
	var f, g, bf, bg, bh, bi, bj, bk, F, bl, bm, bn int32
	A = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l0
	C = A
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	d = A
f:
	V = m.G1
	if V == 0 {
		goto g
	}
	h = C
h:
	X = m.G1
	D = 0
	if base.B2i32(X == D)|base.B2i32(d == D) != 0 {
		goto i
	}
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
	i = h
l:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(d == 1) != 0 {
		goto m
	}
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
	j = i
p:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(d == 2) != 0 {
		goto q
	}
r:
	ah = m.G1
	if ah == 0 {
		goto s
	}
	k = j
t:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(d == 3) != 0 {
		goto u
	}
v:
	al = m.G1
	if al == 0 {
		goto w
	}
	l = k
x:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(d == 4) != 0 {
		goto y
	}
z:
	ap = m.G1
	if ap == 0 {
		goto A
	}
	n = l
B:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(d == 5) != 0 {
		goto C
	}
D:
	at = m.G1
	if at == 0 {
		goto E
	}
	o = n
F:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(d == 6) != 0 {
		goto G
	}
H:
	ax = m.G1
	if ax == 0 {
		goto I
	}
	p = o
J:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(d == 7) != 0 {
		goto K
	}
L:
	aB = m.G1
	if aB == 0 {
		goto M
	}
	q = p
N:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(d == 8) != 0 {
		goto O
	}
P:
	aF = m.G1
	if aF == 0 {
		goto Q
	}
	r = q
R:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(d == 9) != 0 {
		goto S
	}
T:
	aJ = m.G1
	if aJ == 0 {
		goto U
	}
	s = r
V:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(d == 10) != 0 {
		goto W
	}
X:
	aN = m.G1
	if aN == 0 {
		goto Y
	}
	t = s
Z:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(d == 11) != 0 {
		goto aa
	}
ab:
	aR = m.G1
	if aR == 0 {
		goto ac
	}
	u = t
ad:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(d == 12) != 0 {
		goto ae
	}
af:
	aV = m.G1
	if aV == 0 {
		goto ag
	}
	v = u
ah:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(d == 13) != 0 {
		goto ai
	}
aj:
	aZ = m.G1
	if aZ == 0 {
		goto ak
	}
	w = v
al:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(d == 14) != 0 {
		goto am
	}
an:
	a3 = m.G1
	if a3 == 0 {
		goto ao
	}
	x = w
ap:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 15) != 0 {
		goto aq
	}
ar:
	a7 = m.G1
	if a7 == 0 {
		goto as
	}
	y = x
at:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(d == 16) != 0 {
		goto au
	}
av:
	bb = m.G1
	if bb == 0 {
		goto aw
	}
	z = c
ax:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(d == 17) != 0 {
		goto ay
	}
b:
	m.StepsLeft = b
	return
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 8
	K = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = L
	C = N
	goto d
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = g
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(F))) = e
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = f
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 8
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	h = W
	goto h
i:
	m.StepsLeft = b - 1
	Fn5732(m, h)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		e = c
		f = h
		g = 0
		goto a
	}
	goto j
k:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = aa
	goto l
m:
	m.StepsLeft = b - 1
	Fn5732(m, i)
	a = m.M
	b = m.StepsLeft
	E = 1
	ac = m.G1
	if ac == E {
		e = c
		f = i
		g = E
		goto a
	}
	goto n
o:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = ae
	goto p
q:
	m.StepsLeft = b - 1
	Fn5732(m, j)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		e = c
		f = j
		g = 2
		goto a
	}
	goto r
s:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = ai
	goto t
u:
	m.StepsLeft = b - 1
	Fn5732(m, k)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		e = c
		f = k
		g = 3
		goto a
	}
	goto v
w:
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	l = am
	goto x
y:
	m.StepsLeft = b - 1
	Fn5732(m, l)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		e = c
		f = l
		g = 4
		goto a
	}
	goto z
A:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = aq
	goto B
C:
	m.StepsLeft = b - 1
	Fn5732(m, n)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		e = c
		f = n
		g = 5
		goto a
	}
	goto D
E:
	au = *(*int32)(unsafe.Add(a, uint32(c)+32))
	o = au
	goto F
G:
	m.StepsLeft = b - 1
	Fn5732(m, o)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		e = c
		f = o
		g = 6
		goto a
	}
	goto H
I:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+36))
	p = ay
	goto J
K:
	m.StepsLeft = b - 1
	Fn5732(m, p)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		e = c
		f = p
		g = 7
		goto a
	}
	goto L
M:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	q = aC
	goto N
O:
	m.StepsLeft = b - 1
	Fn5732(m, q)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		e = c
		f = q
		g = 8
		goto a
	}
	goto P
Q:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	r = aG
	goto R
S:
	m.StepsLeft = b - 1
	Fn5732(m, r)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		e = c
		f = r
		g = 9
		goto a
	}
	goto T
U:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	s = aK
	goto V
W:
	m.StepsLeft = b - 1
	Fn5732(m, s)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		e = c
		f = s
		g = 10
		goto a
	}
	goto X
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	t = aO
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5732(m, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		e = c
		f = t
		g = 11
		goto a
	}
	goto ab
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	u = aS
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5732(m, u)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		e = c
		f = u
		g = 12
		goto a
	}
	goto af
ag:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	v = aW
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5732(m, v)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		e = c
		f = v
		g = 13
		goto a
	}
	goto aj
ak:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	w = a0
	goto al
am:
	m.StepsLeft = b - 1
	Fn5732(m, w)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		e = c
		f = w
		g = 14
		goto a
	}
	goto an
ao:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	x = a4
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5732(m, x)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		e = c
		f = x
		g = 15
		goto a
	}
	goto ar
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	y = a8
	goto at
au:
	m.StepsLeft = b - 1
	Fn5732(m, y)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		e = c
		f = y
		g = 16
		goto a
	}
	goto av
aw:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+108))
	z = bc
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5732(m, z)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		e = z
		f = y
		g = 17
		goto a
	}
	goto b
	goto b
}
func Fn4169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aY, aZ, a0, a1, a2, n, a3, a4, a5, a6, a7, a8, z, A, c int32
	var aq, g, e, a9, ba, bb, bc, bd, be, bf, k, bg, K, bh, L, B int32
	var bi, C, bj, o, D, bk, bl, ar, bm, bn, as, N, bo, bp, at, au int32
	var av, bq, aw, O, P, aa, br, bs, ax, bt, ab, bu, Q, R, f, bv int32
	var ay, S, E, bw, az, bx, by, bz, aA, d, bA, aB, p, bB, F, aC int32
	var bC, T, G, U, V, bD, bE, bF, ac, bG, h, l, i, j, bH, ad int32
	var bI, bJ, bK, aD, q, W, ae, af, bL, ag, bM, bN, aE, aF, aG, H int32
	var ah, aH, I, X, bO, bP, aI, Y, bQ, bR, bS, aJ, ai, aK, aL, aM int32
	var aN, bT, aj, aO, aP, aQ, aR, aS, bU, aT, bV, bW, bX, bY, bZ, ak int32
	var b0, b1, b2, Z, al, am, b3, b4, b5, b6, b7, b8, b9, an, ca, aU int32
	var cb, cc, ao, cd, aV, ce, cf, aW, aX, cg, ch, ci, cj, ck, cl, ap int32
	var cm, cn, co, cp, cq, r, s, t, u, v, w, x, cr, cs, ct, cu int32
	var cv, cw, y, cx, cy, cz int32
	J = 0
	aY = m.G1
	if aY == 2 {
		goto e
	}
	z = l0
	A = l1
	c = l2
	aq = J
	g = J
	e = J
f:
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	k = J
h:
	bg = m.G1
	if bg != 0 {
		goto i
	}
	K = base.B2i32(2 <= uint32(z))
j:
	bh = m.G1
	if bh == 0 {
		goto k
	}
	L = z
	B = K
l:
	bi = m.G1
	if bi == 0 {
		goto m
	}
	o = L
	D = A
n:
	bk = m.G1
	if bk|D == 0 {
		N = o >> 1
		goto o
	}
	bl = m.G1
	ar = 0
	if base.B2i32(bl == ar)|base.B2i32(k == ar) != 0 {
		goto p
	}
	as = B
q:
	N = as
o:
	bo = m.G1
	if bo == 0 {
		goto r
	}
	O = o
	P = D
	aa = N
s:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	ab = O
u:
	bu = m.G1
	if bu == 0 {
		goto v
	}
	Q = ab
	R = P
	f = aa
c:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	S = Q
	E = R
x:
	bw = m.G1
	if bw == 0 {
		goto y
	}
	T = S
	G = E
	U = g
	V = e
z:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	ac = T
B:
	bG = m.G1
	if bG == 0 {
		q = ac
		W = G
		ae = U
		af = V
		goto C
	}
	h = ac
	l = G
	i = U
	j = V
a:
	bH = m.G1
	if bH != 0 {
		goto D
	}
	ad = 0
E:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	aD = h
G:
	q = aD
	W = ad
	ae = i
	af = j
C:
	bL = m.G1
	if bL == 0 {
		goto H
	}
	aE = c
	aF = ae
	aG = af
I:
	H = q
	ah = W
	aH = aE
	I = aF
	X = aG
J:
	bO = m.G1
	if bO == 0 {
		goto K
	}
	Y = aH
L:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(k == 4) != 0 {
		goto M
	}
	aJ = H
N:
	ai = aJ
	aK = ah
	aL = Y
	aM = I
	aN = X
O:
	bT = m.G1
	if bT == 0 {
		goto P
	}
	aj = ai
	aO = aK
	aP = aL
	aQ = f
	aR = aM
	aS = aN
Q:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(k == 5) != 0 {
		goto R
	}
S:
	cq = m.G1
	if cq == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 24
	a2 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	z = a3
	A = a8
	c = a4
	aq = a5
	g = a6
	e = a7
	goto f
b:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = x
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(y))) = r
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = w
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 24
	m.StepsLeft = b
	return 0
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	k = bf
	goto h
i:
	K = aq
	goto j
k:
	if K != 0 {
		aj = z
		aO = A
		aP = c
		aQ = K
		aR = g
		aS = e
		goto Q
	}
	L = base.B2i32(z == 0)
	B = -1
	goto l
m:
	if L != 0 {
		Q = L
		R = A
		f = B
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(A)))
	bj = base.B2i32(C == 2)
	if C == 2 {
		Q = C
		R = bj
		f = B
		goto c
	}
	o = C
	D = base.B2i32(C&1 == 0)
	goto n
p:
	m.StepsLeft = b - 1
	bm = Fn7484(m, o)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		r = o
		s = D
		t = c
		u = B
		v = g
		w = e
		x = 0
		goto b
	}
	as = bm
	goto q
r:
	if N != 0 {
		Q = o
		R = D
		f = N
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, _consts[32]))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	au = 0
	av = base.B2i32(at&8192 == au)
	if av == au {
		goto U
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aw = bq
V:
	O = bp
	P = aw
	aa = av
	goto s
U:
	aw = int32(uint32(at)>>15) & 127
	goto V
t:
	m.StepsLeft = b - 1
	bs = Fn4058(m, c, O, 0, P)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bt = m.G1
	if bt == ax {
		r = O
		s = P
		t = c
		u = aa
		v = g
		w = e
		x = ax
		goto b
	}
	ab = bs
	goto u
v:
	m.StepsLeft = b
	return ab
w:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	S = ay
	E = ay & 8192
	goto x
y:
	if E == 0 {
		goto W
	}
	bz = base.B2i32(S&4161536 != 32768)
	if S&4161536 != 32768 {
		h = bz
		l = E
		i = g
		j = e
		goto a
	}
	aA = c + 12
X:
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	bA = base.B2i32(d == 0)
	if d == 0 {
		h = bA
		l = d
		i = g
		j = e
		goto a
	}
	aB = d & 3
	if aB != 0 {
		h = aB
		l = d
		i = g
		j = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	bB = base.B2i32(p&31 != 7)
	if p&31 != 7 {
		h = bB
		l = d
		i = p
		j = e
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aC = *(*int32)(unsafe.Add(a, _consts[32]))
	bC = base.B2i32(F != aC)
	if F != aC {
		h = bC
		l = d
		i = p
		j = F
		goto a
	}
	if f == 1 {
		goto Y
	}
	T = f - 1
	G = d
	U = p
	V = F
	goto z
W:
	az = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bx = base.B2i32(az != 1)
	if az != 1 {
		h = bx
		l = E
		i = g
		j = e
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aA = by
	goto X
Y:
	H = d
	ah = d
	aH = c
	I = p
	X = F
	goto J
A:
	m.StepsLeft = b - 1
	bE = Fn4208(m, G, T)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		r = T
		s = G
		t = c
		u = f
		v = U
		w = V
		x = 2
		goto b
	}
	ac = bE
	goto B
D:
	ad = l
	goto E
F:
	m.StepsLeft = b - 1
	bJ = Fn4208(m, c, f)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		r = h
		s = ad
		t = c
		u = f
		v = i
		w = j
		x = 3
		goto b
	}
	aD = bJ
	goto G
H:
	ag = base.B2i32(q == c)
	if base.B2i32(ag == 0)&base.B2i32(q != W) != 0 {
		ai = q
		aK = W
		aL = ag
		aM = ae
		aN = af
		goto O
	}
	bM = *(*int32)(unsafe.Add(a, _consts[32]))
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = ag
	aF = bN
	aG = bM
	goto I
K:
	if I&8192 != 0 {
		goto Z
	}
	bP = *(*int32)(unsafe.Add(a, uint32(H+12)))
	aI = bP
aa:
	Y = aI
	goto L
Z:
	aI = int32(uint32(I)>>15) & 127
	goto aa
M:
	m.StepsLeft = b - 1
	bR = Fn4058(m, H, X, 0, Y)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		r = H
		s = ah
		t = Y
		u = f
		v = I
		w = X
		x = 4
		goto b
	}
	aJ = bR
	goto N
P:
	m.StepsLeft = b
	return ai
R:
	aT = 0
	bV = m.G1
	if bV == 2 {
		goto ab
	}
	Z = aj
	al = aT
	am = 1
ac:
	b3 = m.G1
	if b3 == 2 {
		goto ad
	}
	an = aT
ae:
	ca = m.G1
	aU = 0
	if base.B2i32(ca == aU)|base.B2i32(an == aU) != 0 {
		goto af
	}
	ao = Z
ag:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(an == 1) != 0 {
		goto ah
	}
ai:
	cf = m.G1
	if cf == 0 {
		goto aj
	}
ak:
	cp = m.G1
	if cp == 1 {
		r = aj
		s = aO
		t = aP
		u = aQ
		v = aR
		w = aS
		x = 5
		goto b
	}
	goto S
ab:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 12
	bZ = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	Z = b0
	al = b1
	am = b2
	goto ac
d:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aX
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aW
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = am
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 12
	goto ak
ad:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	an = b9
	goto ae
af:
	m.StepsLeft = b - 1
	cb = Fn10881(m, Z, al, am)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		aW = Z
		aX = 0
		goto d
	}
	ao = cb
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5273(m, ao)
	a = m.M
	b = m.StepsLeft
	aV = 1
	ce = m.G1
	if ce == aV {
		aW = ao
		aX = aV
		goto d
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4294(m *base.Module, l0 float64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, K, n, j, k, aN int32
	var aO, aP, aQ, aR, aS, aT, o, aU, p, aV, w, aW, L, aX, q, aY int32
	var N, O, aZ, a0, P, a1, Q, R, S, T, U, c, V, a2, a3, r int32
	var s, a4, a5, W, a6, f, a7, a8, a9, x, X, y, Y, Z, aa, ab int32
	var ac, ad, z, g, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ba int32
	var ap, bb, A, B, bc, bd, be, C, D, E, F, G, bf, bg, bh, bi int32
	var bj, bk, h, bl, bm, bn int32
	var bo, bp, d, aq, ar, t, u, H, as, I, at, l, au, av, aw, ax float64
	var ay, v, az, aA, aB, aC, aD, J float64
	i = 0
	aE = m.G1
	if aE == 2 {
		goto c
	}
	d = l0
	K = i
	aq = float64(0)
	n = i
	j = i
	k = i
d:
	aN = m.G1
	if aN == 2 {
		goto e
	}
	o = i
f:
	aU = m.G1
	if aU == 0 {
		goto g
	}
	p = K
	t = aq
h:
	aV = m.G1
	if aV == 0 {
		goto i
	}
	w = p
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	q = w
l:
	aY = m.G1
	N = 0
	if base.B2i32(aY == N)|base.B2i32(o == N) != 0 {
		goto m
	}
n:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	P = q
	H = t
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	T = P
	at = H
	U = j
r:
	c = T
	l = at
	V = U
s:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
	r = n
	s = V
u:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
	f = k
w:
	a7 = m.G1
	if a7 == 0 {
		goto x
	}
	al = c
	aD = l
	am = r
	an = s
	ao = f
y:
	ba = m.G1
	if ba == 0 {
		goto z
	}
	A = al
	B = an
A:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
C:
	be = m.G1
	if be == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 32
	aI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aI)))
	bo = *(*float64)(unsafe.Add(a, uint32(e)))
	bp = *(*float64)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = bo
	K = aM
	aq = bp
	n = aJ
	j = aL
	k = aK
	goto d
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = G
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*float64)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = F
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 32
	m.StepsLeft = b
	return 0
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	o = aT
	goto f
g:
	ar = base.F64_abs(d)
	p = base.F64_eq(ar, math.Float64frombits(uint64(0x7ff0000000000000)))
	t = ar
	goto h
i:
	if p != 0 {
		al = p
		aD = t
		am = n
		an = j
		ao = k
		goto y
	}
	w = base.F64_ne(d, d)
	goto j
k:
	if w != 0 {
		aX = *(*int32)(unsafe.Add(a, _consts[8]))
		q = aX
		goto l
	}
	if base.F64_lt(d, float64(0)) != 0 {
		goto E
	}
	u = d
F:
	L = base.F64_ge(u, float64(1))
	if L != 0 {
		P = L
		H = u
		goto p
	}
	c = 0
	l = u
	V = j
	goto s
E:
	u = base.F64_neg(d)
	goto F
m:
	O = 0
	m.StepsLeft = b - 1
	Fn5099(m, q, 25314365, O)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		C = q
		J = t
		D = n
		E = j
		F = k
		G = O
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Q = 0
	as = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = Q + 1
	I = base.F64_mul(as, float64(2.3283064365386963e-10))
	S = base.F64_ge(I, float64(1))
	if S != 0 {
		Q = R
		as = I
		goto G
	}
	T = R
	at = I
	U = S
	goto r
t:
	a3 = *(*int32)(unsafe.Add(a, _consts[16]))
	r = base.F64_ge(d, float64(0))
	s = a3
	goto u
v:
	m.StepsLeft = b - 1
	a5 = Fn4236(m, s, c, r)
	a = m.M
	b = m.StepsLeft
	W = 1
	a6 = m.G1
	if a6 == W {
		C = c
		J = l
		D = r
		E = s
		F = k
		G = W
		goto a
	}
	f = a5
	goto w
x:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if a8&64 != 0 {
		goto H
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	x = a9
I:
	if c == 0 {
		goto b
	}
	X = c & 3
	if X == 0 {
		goto J
	}
	au = l
	y = x + c<<2 - 4
	Y = c
	Z = X
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = base.F64_mul(au, float64(4.294967296e+09))
	aa = base.I32_trunc_sat_f64_u(av)
	*(*int32)(unsafe.Add(a, uint32(y))) = aa
	aw = base.F64_sub(av, base.F64_convert_i32_u(aa))
	ab = 1
	ac = Y - ab
	ad = Z - ab
	if ad != 0 {
		au = aw
		y = y - 4
		Y = ac
		Z = ad
		goto K
	}
	ax = aw
	z = ac
L:
	if uint32(c) < 4 {
		goto b
	}
	ay = ax
	g = x + z<<2 - 16
	ae = z
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = float64(4.294967296e+09)
	az = base.F64_mul(ay, v)
	af = base.I32_trunc_sat_f64_u(az)
	*(*int32)(unsafe.Add(a, uint32(g+12))) = af
	aA = base.F64_mul(base.F64_sub(az, base.F64_convert_i32_u(af)), v)
	ag = base.I32_trunc_sat_f64_u(aA)
	*(*int32)(unsafe.Add(a, uint32(g+8))) = ag
	ah = 4
	aB = base.F64_mul(base.F64_sub(aA, base.F64_convert_i32_u(ag)), v)
	ai = base.I32_trunc_sat_f64_u(aB)
	*(*int32)(unsafe.Add(a, uint32(g+ah))) = ai
	aC = base.F64_mul(base.F64_sub(aB, base.F64_convert_i32_u(ai)), v)
	aj = base.I32_trunc_sat_f64_u(aC)
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	ak = ae - ah
	if ak != 0 {
		ay = base.F64_sub(aC, base.F64_convert_i32_u(aj))
		g = g - 16
		ae = ak
		goto M
	}
b:
	m.StepsLeft = b
	return f
H:
	x = f + 12
	goto I
J:
	ax = l
	z = c
	goto L
z:
	if base.F64_lt(d, float64(0)) != 0 {
		goto N
	}
	ap = 25166591
O:
	bb = *(*int32)(unsafe.Add(a, _consts[8]))
	A = bb
	B = ap
	goto A
N:
	ap = 25166580
	goto O
B:
	m.StepsLeft = b - 1
	Fn5099(m, A, B, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		C = A
		J = aD
		D = am
		E = B
		F = ao
		G = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aI, aJ, aK, aL, aM, c, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, y, L, N, j, k, v, w, x, O, ap, P, Q, aZ int32
	var a0, a1, a2, a3, a4, a5, g, a6, a7, F, a8, aq, R, a9, ba, bb int32
	var bc, bd, z, be, bf, bg, bh, bi, S, T, G, ar, as, bj, bk, bl int32
	var bm, bn, bo, bp, at, bq, br, U, au, bs, bt, bu, V, W, bv, av int32
	var bw, bx, aw, by, bz, bA, bB, bC, bD, bE, A, bF, bG, bH, ax, bI int32
	var f, bJ, X, bK, bL, ay, bM, az, Y, aA, bN, bO, H, h, bP, bQ int32
	var aB, bR, d, bS, B, bT, bU, aC, aD, aE, aF, l, n, Z, bV, C int32
	var bW, aG, aa, ab, ac, bX, bY, bZ, aH, D, b0, b1, ad, I, i, b2 int32
	var ae, af, b3, b4, ag, b5, J, b6, ah, ai, b7, b8, aj, b9, K, ca int32
	var cb, cc, cd, ak, al, am, an, ao, ce, cf, cg, o, p, q, r, s int32
	var t, u, ch, ci, cj, ck, cl, cm, e, cn, co, cp int32
	E = 0
	aI = m.G1
	if aI == 2 {
		goto g
	}
	y = l0
	L = l1
	N = l2
	j = l3
	k = l4
	v = l5
	w = l6
	x = l7
	O = l8
	ap = E
	P = E
	Q = E
h:
	aZ = m.G1
	if aZ == 2 {
		goto i
	}
	g = E
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	F = ap
l:
	a8 = m.G1
	aq = 0
	if base.B2i32(a8 == aq)|base.B2i32(g == aq) != 0 {
		goto m
	}
	f = F
n:
	bJ = m.G1
	if bJ == 0 {
		goto o
	}
	H = P
	h = Q
p:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	d = H
r:
	bS = m.G1
	if bS != 0 {
		goto s
	}
	B = d & 3
t:
	bT = m.G1
	if bT == 0 {
		goto u
	}
	aF = B
	l = j
	n = k
	Z = f
v:
	bV = m.G1
	if bV == 0 {
		goto w
	}
	ab = aF
	ac = Z
x:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	aH = ab
	D = ac
B:
	b0 = m.G1
	if b0 == 0 {
		goto C
	}
	I = aH
	i = h
D:
	b2 = m.G1
	if b2 == 0 {
		goto E
	}
	af = I
F:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
H:
	ag = af
c:
	b5 = m.G1
	if b5 == 0 {
		goto I
	}
	J = ag
J:
	b6 = m.G1
	if b6 == 0 {
		goto K
	}
	ai = J
L:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	aj = ai
d:
	b9 = m.G1
	if b9 == 0 {
		goto O
	}
	K = aj
P:
	ca = m.G1
	if ca == 0 {
		goto Q
	}
R:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
b:
	cd = m.G1
	if cd == 0 {
		goto T
	}
	ak = K
	al = l
	am = n
	an = D
	ao = i
e:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(g == 6) != 0 {
		goto U
	}
V:
	cg = m.G1
	if cg == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	y = aN
	L = aY
	N = aO
	j = aP
	k = aQ
	v = aR
	w = aS
	x = aT
	O = aU
	ap = aV
	P = aW
	Q = aX
	goto h
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = u
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = t
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 48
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
	a7 = *(*int32)(unsafe.Add(a, _consts[33]))
	F = a7
	goto l
m:
	R = 0
	a9 = m.G1
	if a9 == 2 {
		goto X
	}
	S = F
	T = 64
	G = 27759136
	ar = R
	as = R
Y:
	bj = m.G1
	if bj == 2 {
		goto Z
	}
	at = R
aa:
	bq = m.G1
	if bq == 0 {
		goto ab
	}
	V = ar
	W = as
ac:
	bv = m.G1
	av = 0
	if base.B2i32(bv == av)|base.B2i32(at == av) != 0 {
		goto ad
	}
	aw = G
ae:
	by = m.G1
	if by == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bI = m.G1
	if bI == 1 {
		o = y
		p = j
		q = k
		r = F
		s = P
		t = Q
		u = 0
		goto a
	}
	f = ax
	goto n
X:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	bf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(z)+16))
	S = be
	T = bf
	G = bg
	ar = bi
	as = bh
	goto Y
ag:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(A))) = S
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = V
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	ax = 0
	goto f
Z:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	at = bp
	goto aa
ab:
	br = m.G0
	U = br - 16
	m.G0 = U
	m.StepsLeft = b - 1
	au = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = au
	bs = *(*int32)(unsafe.Add(a, uint32(au+28)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+12)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+328)))
	V = bu
	W = U
	goto ac
ad:
	m.StepsLeft = b - 1
	bw = Fn5676(m, V, S, T, G)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto ag
	}
	aw = bw
	goto ae
af:
	m.G0 = W + 16
	ax = aw
	goto f
o:
	X = f + 20
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if bK&1 != 0 {
		goto ah
	}
	bL = *(*int32)(unsafe.Add(a, uint32(X)))
	ay = bL
ai:
	*(*int32)(unsafe.Add(a, uint32(ay))) = 10
	bM = m.G0
	az = 16
	Y = bM - az
	m.G0 = Y
	m.StepsLeft = b - 1
	aA = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aA
	bN = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	m.StepsLeft = b - 1
	bO = Fn10861(m, bN)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + az
	H = bO
	h = X
	goto p
ah:
	ay = X
	goto ai
q:
	m.StepsLeft = b - 1
	bQ = Fn4935(m, f, y, L, N, j, k, 2, H)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bR = m.G1
	if bR == aB {
		o = y
		p = j
		q = k
		r = f
		s = H
		t = h
		u = aB
		goto a
	}
	d = bQ
	goto r
s:
	B = y
	goto t
u:
	if B != 0 {
		ak = B
		al = j
		am = k
		an = f
		ao = h
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if bU&31 != 12 {
		ak = B
		al = j
		am = k
		an = f
		ao = h
		goto e
	}
	aC = f + 16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = aD & -2
	aF = aC
	l = aE
	n = aD
	Z = aE
	goto v
w:
	C = Z
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = base.B2i32(C == 27759072)
	if C == 27759072 {
		aH = bW
		D = C
		goto B
	}
	aG = C + 52
	aa = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aa != 0 {
		C = aa
		goto aj
	}
	ab = aG
	ac = aa
	goto x
y:
	m.StepsLeft = b - 1
	Fn5139(m, l, 27759072)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		o = ab
		p = l
		q = n
		r = ac
		s = d
		t = h
		u = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if n&1 == 0 {
		goto ak
	}
	ad = h
al:
	*(*int32)(unsafe.Add(a, uint32(ad+48))) = v
	I = base.B2i32(v == 0)
	i = ad
	goto D
ak:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = b1
	goto al
E:
	if I != 0 {
		ag = I
		goto c
	}
	ae = v & 3
	if ae != 0 {
		ag = ae
		goto c
	}
	af = ae
	goto F
G:
	m.StepsLeft = b - 1
	Fn5669(m, d, v)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		o = af
		p = l
		q = n
		r = D
		s = d
		t = i
		u = 3
		goto a
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(i+52))) = w
	J = base.B2i32(w == 0)
	goto J
K:
	if J != 0 {
		aj = J
		goto d
	}
	ah = w & 3
	if ah != 0 {
		aj = ah
		goto d
	}
	ai = ah
	goto L
M:
	m.StepsLeft = b - 1
	Fn5669(m, d, w)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		o = ai
		p = l
		q = n
		r = D
		s = d
		t = i
		u = 4
		goto a
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(i+56))) = x
	K = base.B2i32(x == 0)
	goto P
Q:
	if K != 0 {
		goto b
	}
	if x&3 != 0 {
		goto b
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn5669(m, d, x)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		o = K
		p = l
		q = n
		r = D
		s = d
		t = i
		u = 5
		goto a
	}
	goto b
T:
	*(*uint8)(unsafe.Add(a, uint32(i+60))) = uint8(base.B2i32(O != 0))
	m.StepsLeft = b
	return d
U:
	m.StepsLeft = b - 1
	Fn5140(m, d, 25212954)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		o = ak
		p = al
		q = am
		r = an
		s = d
		t = ao
		u = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, a9, ba, bb, bc, bd, f, be, bf, bg, bh, bi, bj, bk, bl, e int32
	var g, l, S, T, aq, ar, as, bm, bn, bo, bp, bq, br, bs, j, bt int32
	var bu, d, U, at, au, av, V, bv, bw, aw, bx, W, X, n, c, E int32
	var F, by, ax, bz, bA, h, bB, bC, ay, bD, bE, bF, bG, bH, az, bI int32
	var bJ, G, aA, bK, bL, Y, bM, bN, bO, bP, bQ, bR, bS, bT, aB, bU int32
	var bV, aC, bW, bX, bY, bZ, b0, b1, b2, aD, b3, b4, b5, aE, aF, b6 int32
	var k, b7, o, b8, b9, y, ca, z, cb, cc, cd, ce, cf, H, cg, ch int32
	var ci, cj, A, aG, aH, aI, ck, cl, cm, cn, co, cp, cq, aJ, cr, cs int32
	var aK, aL, aM, aN, ct, aO, aP, aQ, cu, cv, cw, Z, aR, aa, ab, ac int32
	var aS, aT, ad, cx, aU, cy, cz, cA, cB, cC, cD, cE, cF, I, cG, cH int32
	var cI, aV, cJ, ae, cK, J, K, cL, aW, aX, af, ag, cM, cN, cO, ah int32
	var cP, cQ, cR, aY, aZ, a0, ai, a1, L, p, N, cS, cT, aj, cU, a2 int32
	var ak, al, a3, cV, B, cW, cX, O, cY, cZ, C, c0, c1, c2, c3, P int32
	var Q, R, c4, c5, c6, c7, c8, am, c9, da, an, db, dc, dd, de, df int32
	var dg, dh, di, ao, dj, dk, dl, dm, dn, do, dp, a4, dq, a5, dr, ap int32
	var ds, a6, a7, dt, du, dv, dw, dx, dy, dz, a8, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, q, r, s, t, u, v, w, x, dJ, dK, dL, dM int32
	var dN, dO, i, dP, dQ, dR int32
	_ = c5
	D = 0
	a9 = m.G1
	if a9 == 2 {
		goto h
	}
	e = l0
	g = l1
	l = l2
	S = l3
	T = l4
	aq = D
	ar = D
	as = D
i:
	bm = m.G1
	if bm == 2 {
		goto j
	}
	j = D
k:
	bt = m.G1
	if bt == 0 {
		goto l
	}
	X = S
	n = T
	c = aq
	E = ar
	F = as
m:
	by = m.G1
	ax = 0
	if base.B2i32(by == ax)|base.B2i32(j == ax) != 0 {
		goto n
	}
	h = X
o:
	bB = m.G1
	if bB == 0 {
		goto p
	}
q:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	k = E
s:
	b7 = m.G1
	if b7 != 0 {
		goto t
	}
	o = base.B2i32(k == 0)
u:
	b8 = m.G1
	if b8 == 0 {
		goto v
	}
	y = e
w:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
	ae = l
y:
	cK = m.G1
	if cK == 0 {
		ai = y
		a1 = g
		L = ae
		p = h
		N = n
		goto z
	}
	J = y
	K = ae
A:
	cL = m.G1
	if cL == 0 {
		goto B
	}
	af = h
	ag = n
C:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
	ah = g
E:
	cP = m.G1
	if cP == 0 {
		goto F
	}
	aY = K
	aZ = af
	a0 = ag
G:
	ai = J
	a1 = ah
	L = aY
	p = aZ
	N = a0
z:
	cS = m.G1
	if cS == 0 {
		goto H
	}
	P = ai
	Q = a1
	R = p
I:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
K:
	c7 = m.G1
	if c7 == 0 {
		goto L
	}
	am = P
M:
	c9 = m.G1
	if c9 == 0 {
		goto N
	}
	an = am
O:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(j == 5) != 0 {
		goto P
	}
Q:
	dG = m.G1
	if dG == 0 {
		goto R
	}
S:
	dH = m.G1
	if dH == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 32
	bd = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = be
	g = bl
	l = bf
	S = bg
	T = bh
	aq = bi
	ar = bj
	as = bk
	goto i
a:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = x
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = w
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 32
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
	j = bs
	goto k
l:
	bu = m.G0
	d = bu - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 10
	U = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = U
	at = 12
	au = *(*int32)(unsafe.Add(a, uint32(e+at)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = au
	av = *(*int32)(unsafe.Add(a, uint32(e+28)))
	V = *(*int32)(unsafe.Add(a, uint32(av+16)))
	bv = *(*int32)(unsafe.Add(a, uint32(V+44)))
	bw = *(*int32)(unsafe.Add(a, uint32(av+at)))
	aw = base.B2i32(bv != bw)
	if aw == U {
		goto U
	}
	W = U
V:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = W
	X = W
	n = au
	c = d
	E = aw
	F = V
	goto m
U:
	bx = *(*int32)(unsafe.Add(a, uint32(V+48)))
	W = bx
	goto V
n:
	m.StepsLeft = b - 1
	bz = Fn5838(m, 98328)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		q = e
		r = g
		s = l
		t = X
		u = n
		v = E
		w = F
		x = 0
		goto a
	}
	h = bz
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	goto q
r:
	ay = 0
	bD = m.G1
	if bD == 2 {
		goto W
	}
	G = h
	aA = ay
X:
	bK = m.G0
	bL = m.G1
	if bL != 0 {
		goto Y
	}
	Y = bK
Z:
	bM = m.G1
	bN = m.G1
	if bN == 2 {
		goto aa
	}
	aB = ay
ab:
	if base.B2i32(bM == 0)|base.B2i32(aB == 0) != 0 {
		goto ac
	}
	aC = G
ad:
	bW = m.G1
	if bW == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = 1
	b6 = m.G1
	if b6 == aF {
		q = e
		r = g
		s = l
		t = h
		u = n
		v = E
		w = F
		x = aF
		goto a
	}
	k = aE
	goto s
af:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = G
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = Y
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	aE = 0
	goto d
W:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 8
	bH = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(az)))
	bJ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	G = bI
	aA = bJ
	goto X
Y:
	Y = aA
	goto Z
aa:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aB = bT
	goto ab
ac:
	m.StepsLeft = b - 1
	bU = Fn12435(m, G)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto af
	}
	aC = bU
	goto ad
ae:
	m.G0 = Y
	aE = aC
	goto d
t:
	o = F
	goto u
v:
	if o != 0 {
		J = e
		K = l
		goto A
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = b9
	goto w
x:
	z = 0
	cb = m.G1
	if cb == 2 {
		goto ag
	}
	A = y
	aG = z
	aH = z
	aI = z
ah:
	ck = m.G1
	if ck == 2 {
		goto ai
	}
	aJ = z
aj:
	cr = m.G1
	cs = m.G1
	if cs != 0 {
		goto ak
	}
	aK = 12
	aL = *(*int32)(unsafe.Add(a, uint32(A+aK)))
	aM = 16
	aN = aL + aM
	ct = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(A+28)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+aM)))
	cu = *(*int32)(unsafe.Add(a, uint32(aQ+44)))
	cv = *(*int32)(unsafe.Add(a, uint32(aP+aK)))
	if cu == cv {
		goto al
	}
	Z = aO
am:
	aR = *(*int32)(unsafe.Add(a, uint32(aL+20)))
	aa = ct
	ab = aR
	ac = Z
	aS = base.B2i32(Z == aR)
an:
	if aS != 0 {
		goto ao
	}
	aT = 1
ap:
	ad = 0
	cx = m.G1
	if base.B2i32(cx == ad)|base.B2i32(aJ == ad) != 0 {
		goto aq
	}
	aU = ad
ar:
	if aU != 0 {
		goto as
	}
at:
	cz = m.G1
	if cz == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cJ = m.G1
	if cJ == 1 {
		q = y
		r = g
		s = l
		t = h
		u = n
		v = k
		w = o
		x = 2
		goto a
	}
	ae = aV
	goto y
ag:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 16
	cf = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	ch = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(H)+12))
	A = cg
	aG = cj
	aH = ch
	aI = ci
	goto ah
av:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(I))) = A
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aa
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	aV = 0
	goto e
ai:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aJ = cq
	goto aj
ak:
	aa = aG
	ab = aH
	ac = aI
	aS = z
	goto an
al:
	cw = *(*int32)(unsafe.Add(a, uint32(aQ+48)))
	Z = cw
	goto am
ao:
	aT = cr
	goto ap
aq:
	aU = aT
	goto ar
as:
	m.StepsLeft = b - 1
	Fn11525(m, A, ab, ac)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto av
	}
	goto at
au:
	aV = aa
	goto e
B:
	aW = J + 12
	aX = c + 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	af = aW
	ag = aX
	goto C
D:
	m.StepsLeft = b - 1
	cN = m.T0[g].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		q = J
		r = g
		s = K
		t = af
		u = ag
		v = k
		w = o
		x = 3
		goto a
	}
	ah = cN
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ah
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = 0
	aZ = cQ
	a0 = cR
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = N
	cT = m.G0
	aj = cT - 16
	m.G0 = aj
	if p == 0 {
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, _consts[35]))
	if cU != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn12770(m, p)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = aj + 16
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	C = *(*int32)(unsafe.Add(a, uint32(cZ+76)))
	if C == 2 {
		goto f
	}
	if C == 0 {
		goto g
	}
	if C&3 != 0 {
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if c0&31 == 1 {
		goto f
	}
g:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c1+76))) = 2
f:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	P = C
	Q = c3
	R = c2
	goto I
aw:
	a2 = *(*int32)(unsafe.Add(a, _consts[36]))
	if a2 == 0 {
		goto ax
	}
	B = a2
ay:
	if B == 0 {
		O = B
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, _consts[37]))
	if cW != 0 {
		O = B
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(B+328)))
	m.StepsLeft = b - 1
	Fn5763(m, cX, p)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b - 1
	cY = Fn5645(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, cY, p)
	a = m.M
	b = m.StepsLeft
	goto c
ax:
	m.StepsLeft = b - 1
	ak = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ak
	al = 0
	if ak == al {
		O = al
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	if a3 == 0 {
		O = al
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	B = cV
	goto ay
J:
	m.StepsLeft = b - 1
	c5 = m.T0[R].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		q = P
		r = Q
		s = L
		t = R
		u = N
		v = k
		w = o
		x = 4
		goto a
	}
	goto K
L:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c8+76))) = P
	am = base.B2i32(k == 0)
	goto M
N:
	if am != 0 {
		goto S
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+44))
	an = da
	goto O
P:
	dc = m.G1
	if dc == 2 {
		goto az
	}
	ao = an
aA:
	dj = m.G1
	if dj == 2 {
		goto aB
	}
	a4 = 0
aC:
	dq = m.G1
	if dq == 0 {
		goto aD
	}
	ap = ao
aE:
	ds = m.G1
	a6 = 0
	if base.B2i32(ds == a6)|base.B2i32(a4 == a6) != 0 {
		goto aF
	}
aG:
	du = m.G1
	if du == 0 {
		goto aH
	}
aI:
	dF = m.G1
	if dF == 1 {
		q = an
		r = Q
		s = L
		t = R
		u = N
		v = k
		w = o
		x = 5
		goto a
	}
	goto Q
az:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	ao = di
	goto aA
aJ:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	a8 = 4
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + a8
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = ap
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + a8
	goto aI
aB:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	a4 = dp
	goto aC
aD:
	a5 = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	*(*int32)(unsafe.Add(a, uint32(a5+16))) = L
	dr = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	ap = dr
	goto aE
aF:
	a7 = 1
	m.StepsLeft = b - 1
	Fn12436(m, ap, a7)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == a7 {
		goto aJ
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.G0 = c + 48
	m.StepsLeft = b
	return dI
}
func Fn5484(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, ci, cj, ck, cl, cm, F, cn, co, cp, cq, cr, g, c, bd, be int32
	var w, cs, ct, cu, cv, cw, cx, cy, f, cz, cA, bf, aK, p, cB, bg int32
	var cC, cD, G, cE, bh, cF, bi, cG, cH, aL, cI, H, cJ, aM, cK, cL int32
	var cM, cN, cO, I, cP, cQ, cR, cS, cT, ai, aN, aO, aP, aQ, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, bj, bk, c2, c3, bl, c4, c5, c6, c7, c8 int32
	var c9, da, J, db, dc, dd, bm, bn, de, aR, df, aj, dg, aS, dh, di int32
	var dj, dk, dl, bo, dm, dn, ak, bp, do, dp, dq, dr, ds, dt, du, bq int32
	var dv, br, s, bs, dw, dx, dy, bt, dz, dA, aT, dB, bu, dC, dD, dE int32
	var dF, dG, dH, dI, bv, dJ, dK, dL, bw, dM, bx, dN, dO, by, al, bz int32
	var dP, am, dQ, an, dR, dS, dT, dU, dV, ao, dW, dX, dY, dZ, d, bA int32
	var bB, K, d0, d1, d2, d3, d4, d5, d6, x, d7, d8, bC, bD, ap, aU int32
	var d9, bE, aV, ea, bF, eb, ec, h, ed, aq, ee, ar, bG, bH, L, aW int32
	var ef, eg, bI, eh, N, ei, ej, ek, as, at, el, em, en, bJ, t, y int32
	var z, A, eo, ep, eq, au, er, es, et, bK, eu, O, P, Q, R, S int32
	var ev, ew, ex, ey, ez, eA, av, eB, eC, eD, bL, eE, q, eF, r, eG int32
	var aX, eH, bM, eI, eJ, T, eK, bN, eL, eM, eN, aY, eO, U, eP, aZ int32
	var eQ, eR, eS, eT, eU, V, eV, eW, eX, eY, eZ, aw, a0, a1, a2, a3 int32
	var e0, e1, e2, e3, e4, e5, e6, e7, bO, bP, e8, e9, bQ, fa, fb, fc int32
	var fd, fe, ff, fg, W, fh, fi, fj, bR, fk, a4, fl, ax, fm, a5, fn int32
	var fo, fp, fq, fr, bS, fs, ft, ay, bT, fu, fv, fw, fx, fy, fz, fA int32
	var bU, fB, bV, u, bW, fC, fD, fE, bX, fF, fG, a6, fH, bY, fI, fJ int32
	var fK, fL, fM, fN, fO, bZ, fP, fQ, fR, b0, fS, b1, fT, fU, b2, az int32
	var a7, fV, aA, fW, fX, fY, fZ, f0, aB, f1, f2, f3, f4, e, b3, b4 int32
	var X, f5, f6, f7, f8, f9, ga, gb, B, gc, gd, b5, b6, aC, a8, ge int32
	var b7, a9, gf, b8, gg, gh, i, gi, aD, gj, aE, b9, ca, Y, ba, gk int32
	var gl, cb, gm, Z, gn, gp, gq, aF, aG, gr, gs, gt, cc, v, C, D int32
	var E, gu, gv, gw, aH, gx, gy, gz, cd, gA, aa, ab, ac, ad, ae, gB int32
	var gC, gD, gE, gF, gG, aI, gH, gI, gJ, ce, gK, cf, bb, aJ, gL, cg int32
	var ch, gM, gN, af, gO, gP, bc, gQ, gR, gS, gT, j, k, l, n, o int32
	var gU, gV, gW, gX, gY, gZ, ag, g0, g1, g2 int32
	_ = gR
	ah = 0
	ci = m.G1
	if ci == 2 {
		goto p
	}
	g = l0
	c = l1
	bd = ah
	be = ah
	w = ah
q:
	cs = m.G1
	if cs == 2 {
		goto r
	}
	f = ah
s:
	cz = m.G1
	if cz == 0 {
		goto t
	}
	aK = bd
	p = be
u:
	cB = m.G1
	if cB == 0 {
		goto v
	}
	G = aK
w:
	cE = m.G1
	if G != 0 {
		goto x
	}
	bh = 1
y:
	if bh != 0 {
		goto z
	}
	H = G
A:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	aR = g
C:
	df = m.G1
	if df == 0 {
		goto D
	}
	aj = aR
E:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	bx = aj
G:
	dN = m.G1
	if dN == 0 {
		goto H
	}
	by = bx
I:
	al = by
	bz = H
J:
	dP = m.G1
	if dP != 0 {
		goto K
	}
	am = 2
L:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
	q = al
N:
	eF = m.G1
	if eF != 0 {
		goto O
	}
	r = base.B2i32(c == 2)
P:
	eG = m.G1
	if eG == 0 {
		goto Q
	}
	aX = am
R:
	eH = m.G1
	if eH == 0 {
		goto S
	}
	T = aX
T:
	eK = m.G1
	if T != 0 {
		goto U
	}
	bN = 1
V:
	if bN != 0 {
		goto W
	}
	U = T
X:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
	a4 = c
Z:
	fl = m.G1
	if fl == 0 {
		goto aa
	}
	ax = a4
ab:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	b1 = ax
ad:
	fT = m.G1
	if fT == 0 {
		goto ae
	}
	b2 = b1
af:
	az = b2
	a7 = U
ag:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(f == 7) != 0 {
		goto ah
	}
	cf = a7
ai:
	bb = az
	aJ = cf
aj:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
	af = q
al:
	gO = m.G1
	if gO == 0 {
		goto am
	}
	bc = bb
an:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(f == 9) != 0 {
		goto ao
	}
ap:
	gT = m.G1
	if gT == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 20
	cm = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(F)))
	co = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g = cn
	c = cr
	bd = co
	be = cp
	w = cq
	goto q
a:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = o
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = j
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = n
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 20
	m.StepsLeft = b
	return 0
r:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	f = cy
	goto s
t:
	cA = m.G0
	bf = cA - 16
	m.G0 = bf
	aK = base.B2i32(g == 0)
	p = bf
	goto u
v:
	if aK != 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	cC = base.B2i32(bg&31 == 5)
	if bg&31 == 5 {
		al = g
		bz = cC
		goto J
	}
f:
	cD = *(*int32)(unsafe.Add(a, _consts[38]))
	G = cD
	goto w
x:
	bh = cE
	goto y
z:
	cF = m.G1
	bi = 0
	if base.B2i32(cF == bi)|base.B2i32(f == bi) != 0 {
		goto ar
	}
	aL = G
as:
	cI = m.G1
	if cI == 0 {
		goto at
	}
au:
	H = aL
	goto A
ar:
	m.StepsLeft = b - 1
	cG = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		j = g
		k = c
		l = G
		n = w
		o = 0
		goto a
	}
	aL = cG
	goto as
at:
	*(*int32)(unsafe.Add(a, _consts[38])) = aL
	goto au
B:
	aM = 0
	cK = m.G1
	if cK == 2 {
		goto av
	}
	ai = g
	aN = H
	aO = aM
	aP = aM
	aQ = g
aw:
	cU = m.G1
	cV = m.G1
	if cV == 2 {
		goto ax
	}
	bj = aM
ay:
	if base.B2i32(cU == 0)|base.B2i32(bj == 0) != 0 {
		goto az
	}
	bl = ai
aA:
	c4 = m.G1
	if c4 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bn = 1
	de = m.G1
	if de == bn {
		j = g
		k = c
		l = H
		n = w
		o = bn
		goto a
	}
	aR = bm
	goto C
av:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 20
	cO = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	cQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ai = cP
	aN = cQ
	aO = cR
	aP = cS
	aQ = cT
	goto aw
aC:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = bk
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ai
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aQ
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	bm = 0
	goto g
ax:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	bj = c1
	goto ay
az:
	bk = 0
	m.StepsLeft = b - 1
	c2 = Fn10930(m, ai, aN, aO, aP, aQ, bk)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto aC
	}
	bl = c2
	goto aA
aB:
	bm = bl
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aR
	aj = p + 8
	goto E
F:
	aS = 0
	dh = m.G1
	if dh == 2 {
		goto aD
	}
	ak = aj
	bp = aS
aE:
	do = m.G1
	if do == 2 {
		goto aF
	}
	bq = aS
aG:
	dv = m.G1
	if dv == 0 {
		goto aH
	}
	s = bp
	bs = aS
aI:
	dw = m.G1
	if dw == 0 {
		goto aJ
	}
aK:
	dy = m.G1
	bt = 0
	if base.B2i32(dy == bt)|base.B2i32(bq == bt) != 0 {
		goto aL
	}
	aT = s
aM:
	dB = m.G1
	if dB == 0 {
		goto aN
	}
aO:
	bu = aT
aP:
	dC = m.G1
	if dC == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dM = m.G1
	if dM == 1 {
		j = aj
		k = c
		l = H
		n = w
		o = 2
		goto a
	}
	bx = bw
	goto G
aD:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 8
	dl = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(bo)))
	dn = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	ak = dm
	bp = dn
	goto aE
aR:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ak
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = s
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 8
	bw = 0
	goto h
aF:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bq = du
	goto aG
aH:
	br = *(*int32)(unsafe.Add(a, uint32(ak)))
	s = br
	bs = base.B2i32(br == 0)
	goto aI
aJ:
	if bs != 0 {
		goto i
	}
	if s&3 != 0 {
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(s)))
	if dx&31 == 5 {
		bu = s
		goto aP
	}
i:
	goto aK
aL:
	m.StepsLeft = b - 1
	dz = Fn7699(m, s, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		goto aR
	}
	aT = dz
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT
	goto aO
aQ:
	bw = bu
	goto h
H:
	dO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	by = dO
	goto I
K:
	am = bz
	goto L
M:
	an = 0
	dR = m.G1
	if dR == 2 {
		goto aS
	}
	d = al
	bA = an
	bB = an
	K = an
aT:
	d0 = m.G1
	if d0 == 2 {
		goto aU
	}
	x = an
aV:
	d7 = m.G1
	if d7 == 0 {
		goto aW
	}
	ap = bA
	aU = bB
aX:
	d9 = m.G1
	if ap != 0 {
		goto aY
	}
	bE = 1
aZ:
	aV = 0
	ea = m.G1
	if base.B2i32(ea == aV)|base.B2i32(x == aV) != 0 {
		goto a0
	}
	bF = aV
a1:
	if bF != 0 {
		goto a2
	}
	h = aU
a3:
	ed = m.G1
	if ed != 0 {
		goto a4
	}
	aq = base.B2i32(h&-3 == 0)
a5:
	ee = m.G1
	if ee == 0 {
		goto a6
	}
	L = aq
	aW = K
a7:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(x == 1) != 0 {
		goto a8
	}
	N = aW
a9:
	ei = m.G1
	if ei == 0 {
		goto ba
	}
	as = L
	at = h
bb:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(x == 2) != 0 {
		goto bc
	}
	bJ = d
bd:
	t = bJ
	y = as
	z = at
	A = N
d:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(x == 3) != 0 {
		goto be
	}
	au = t
bf:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(x == 4) != 0 {
		goto bg
	}
	bK = au
bh:
	eu = m.G1
	if eu == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eE = m.G1
	if eE == 1 {
		j = al
		k = c
		l = am
		n = w
		o = 3
		goto a
	}
	q = bL
	goto N
aS:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 16
	dV = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(ao)))
	dX = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	d = dW
	bA = dZ
	bB = dY
	K = dX
	goto aT
b:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = S
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(av))) = O
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = R
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 16
	bL = 0
	goto j
aU:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	x = d6
	goto aV
aW:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = 127
	bD = int32(uint32(d8)>>22) & bC
	ap = base.B2i32(bD != bC)
	aU = bD
	goto aX
aY:
	bE = d9
	goto aZ
a0:
	bF = bE
	goto a1
a2:
	m.StepsLeft = b - 1
	eb = Fn4623(m, d)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		O = d
		P = ap
		Q = aU
		R = K
		S = 0
		goto b
	}
	h = eb
	goto a3
a4:
	aq = ap
	goto a5
a6:
	if aq != 0 {
		t = d
		y = aq
		z = h
		A = K
		goto d
	}
	m.StepsLeft = b - 1
	ar = Fn4680(m)
	a = m.M
	b = m.StepsLeft
	if ar == h {
		t = d
		y = ar
		z = h
		A = K
		goto d
	}
	m.StepsLeft = b - 1
	bG = Fn4686(m)
	a = m.M
	b = m.StepsLeft
	bH = base.B2i32(bG == 0)
	if bG == 0 {
		t = d
		y = ar
		z = h
		A = bH
		goto d
	}
	L = ar
	aW = bH
	goto a7
a8:
	m.StepsLeft = b - 1
	eg = Fn9575(m, d)
	a = m.M
	b = m.StepsLeft
	bI = 1
	eh = m.G1
	if eh == bI {
		O = d
		P = L
		Q = h
		R = aW
		S = bI
		goto b
	}
	N = eg
	goto a9
ba:
	if N != 0 {
		t = d
		y = L
		z = h
		A = N
		goto d
	}
	m.StepsLeft = b - 1
	ej = Fn4630(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ek = Fn4630(m, L)
	a = m.M
	b = m.StepsLeft
	as = ek
	at = ej
	goto bb
bc:
	m.StepsLeft = b - 1
	em = Fn9600(m, d, at, as)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		O = d
		P = as
		Q = at
		R = N
		S = 2
		goto b
	}
	bJ = em
	goto bd
be:
	m.StepsLeft = b - 1
	ep = Fn5461(m, t)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		O = t
		P = y
		Q = z
		R = A
		S = 3
		goto b
	}
	au = ep
	goto bf
bg:
	m.StepsLeft = b - 1
	es = Fn9608(m, au)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		O = au
		P = y
		Q = z
		R = A
		S = 4
		goto b
	}
	bK = es
	goto bh
bi:
	bL = bK
	goto j
O:
	r = w
	goto P
Q:
	if r != 0 {
		bb = c
		aJ = am
		goto aj
	}
	aX = base.B2i32(c == 0)
	goto R
S:
	if aX != 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	eI = base.B2i32(bM&31 == 5)
	if bM&31 == 5 {
		az = c
		a7 = eI
		goto ag
	}
k:
	eJ = *(*int32)(unsafe.Add(a, _consts[38]))
	T = eJ
	goto T
U:
	bN = eK
	goto V
W:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 4) != 0 {
		goto bj
	}
	aY = T
bk:
	eO = m.G1
	if eO == 0 {
		goto bl
	}
bm:
	U = aY
	goto X
bj:
	m.StepsLeft = b - 1
	eM = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		j = q
		k = c
		l = T
		n = r
		o = 4
		goto a
	}
	aY = eM
	goto bk
bl:
	*(*int32)(unsafe.Add(a, _consts[38])) = aY
	goto bm
Y:
	aZ = 0
	eQ = m.G1
	if eQ == 2 {
		goto bn
	}
	aw = c
	a0 = U
	a1 = aZ
	a2 = aZ
	a3 = c
bo:
	e0 = m.G1
	e1 = m.G1
	if e1 == 2 {
		goto bp
	}
	bO = aZ
bq:
	if base.B2i32(e0 == 0)|base.B2i32(bO == 0) != 0 {
		goto br
	}
	bQ = aw
bs:
	fa = m.G1
	if fa == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fk = m.G1
	if fk == 1 {
		j = q
		k = c
		l = U
		n = r
		o = 5
		goto a
	}
	a4 = bR
	goto Z
bn:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 20
	eU = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(V)))
	eW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(V)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aw = eV
	a0 = eW
	a1 = eX
	a2 = eY
	a3 = eZ
	goto bo
bu:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = bP
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aw
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = a3
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 20
	bR = 0
	goto l
bp:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	bO = e7
	goto bq
br:
	bP = 0
	m.StepsLeft = b - 1
	e8 = Fn10930(m, aw, a0, a1, a2, a3, bP)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		goto bu
	}
	bQ = e8
	goto bs
bt:
	bR = bQ
	goto l
aa:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = a4
	ax = p + 12
	goto ab
ac:
	a5 = 0
	fn = m.G1
	if fn == 2 {
		goto bv
	}
	ay = ax
	bT = a5
bw:
	fu = m.G1
	if fu == 2 {
		goto bx
	}
	bU = a5
by:
	fB = m.G1
	if fB == 0 {
		goto bz
	}
	u = bT
	bW = a5
bA:
	fC = m.G1
	if fC == 0 {
		goto bB
	}
bC:
	fE = m.G1
	bX = 0
	if base.B2i32(fE == bX)|base.B2i32(bU == bX) != 0 {
		goto bD
	}
	a6 = u
bE:
	fH = m.G1
	if fH == 0 {
		goto bF
	}
bG:
	bY = a6
bH:
	fI = m.G1
	if fI == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fS = m.G1
	if fS == 1 {
		j = q
		k = ax
		l = U
		n = r
		o = 6
		goto a
	}
	b1 = b0
	goto ad
bv:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 8
	fr = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(bS)))
	ft = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	ay = fs
	bT = ft
	goto bw
bJ:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ay
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = u
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 8
	b0 = 0
	goto m
bx:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	bU = fA
	goto by
bz:
	bV = *(*int32)(unsafe.Add(a, uint32(ay)))
	u = bV
	bW = base.B2i32(bV == 0)
	goto bA
bB:
	if bW != 0 {
		goto n
	}
	if u&3 != 0 {
		goto n
	}
	fD = *(*int32)(unsafe.Add(a, uint32(u)))
	if fD&31 == 5 {
		bY = u
		goto bH
	}
n:
	goto bC
bD:
	m.StepsLeft = b - 1
	fF = Fn7699(m, u, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		goto bJ
	}
	a6 = fF
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(ay))) = a6
	goto bG
bI:
	b0 = bY
	goto m
ae:
	fU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b2 = fU
	goto af
ah:
	aA = 0
	fW = m.G1
	if fW == 2 {
		goto bK
	}
	e = az
	b3 = aA
	b4 = aA
	X = aA
bL:
	f5 = m.G1
	if f5 == 2 {
		goto bM
	}
	B = aA
bN:
	gc = m.G1
	if gc == 0 {
		goto bO
	}
	aC = b3
	a8 = b4
bP:
	ge = m.G1
	if aC != 0 {
		goto bQ
	}
	b7 = 1
bR:
	a9 = 0
	gf = m.G1
	if base.B2i32(gf == a9)|base.B2i32(B == a9) != 0 {
		goto bS
	}
	b8 = a9
bT:
	if b8 != 0 {
		goto bU
	}
	i = a8
bV:
	gi = m.G1
	if gi != 0 {
		goto bW
	}
	aD = base.B2i32(i&-3 == 0)
bX:
	gj = m.G1
	if gj == 0 {
		goto bY
	}
	Y = aD
	ba = X
bZ:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(B == 1) != 0 {
		goto b0
	}
	Z = ba
b1:
	gn = m.G1
	if gn == 0 {
		goto b2
	}
	aF = Y
	aG = i
b3:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(B == 2) != 0 {
		goto b4
	}
	cc = e
b5:
	v = cc
	C = aF
	D = aG
	E = Z
e:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(B == 3) != 0 {
		goto b6
	}
	aH = v
b7:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(B == 4) != 0 {
		goto b8
	}
	cd = aH
b9:
	gA = m.G1
	if gA == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gK = m.G1
	if gK == 1 {
		j = q
		k = az
		l = a7
		n = r
		o = 7
		goto a
	}
	cf = ce
	goto ai
bK:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 16
	f0 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	f2 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	e = f1
	b3 = f4
	b4 = f3
	X = f2
	goto bL
c:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = ae
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aa
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = ad
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 16
	ce = 0
	goto o
bM:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	B = gb
	goto bN
bO:
	gd = *(*int32)(unsafe.Add(a, uint32(e)))
	b5 = 127
	b6 = int32(uint32(gd)>>22) & b5
	aC = base.B2i32(b6 != b5)
	a8 = b6
	goto bP
bQ:
	b7 = ge
	goto bR
bS:
	b8 = b7
	goto bT
bU:
	m.StepsLeft = b - 1
	gg = Fn4623(m, e)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		aa = e
		ab = aC
		ac = a8
		ad = X
		ae = 0
		goto c
	}
	i = gg
	goto bV
bW:
	aD = aC
	goto bX
bY:
	if aD != 0 {
		v = e
		C = aD
		D = i
		E = X
		goto e
	}
	m.StepsLeft = b - 1
	aE = Fn4680(m)
	a = m.M
	b = m.StepsLeft
	if aE == i {
		v = e
		C = aE
		D = i
		E = X
		goto e
	}
	m.StepsLeft = b - 1
	b9 = Fn4686(m)
	a = m.M
	b = m.StepsLeft
	ca = base.B2i32(b9 == 0)
	if b9 == 0 {
		v = e
		C = aE
		D = i
		E = ca
		goto e
	}
	Y = aE
	ba = ca
	goto bZ
b0:
	m.StepsLeft = b - 1
	gl = Fn9575(m, e)
	a = m.M
	b = m.StepsLeft
	cb = 1
	gm = m.G1
	if gm == cb {
		aa = e
		ab = Y
		ac = i
		ad = ba
		ae = cb
		goto c
	}
	Z = gl
	goto b1
b2:
	if Z != 0 {
		v = e
		C = Y
		D = i
		E = Z
		goto e
	}
	m.StepsLeft = b - 1
	gp = Fn4630(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gq = Fn4630(m, Y)
	a = m.M
	b = m.StepsLeft
	aF = gq
	aG = gp
	goto b3
b4:
	m.StepsLeft = b - 1
	gs = Fn9600(m, e, aG, aF)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		aa = e
		ab = aF
		ac = aG
		ad = Z
		ae = 2
		goto c
	}
	cc = gs
	goto b5
b6:
	m.StepsLeft = b - 1
	gv = Fn5461(m, v)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		aa = v
		ab = C
		ac = D
		ad = E
		ae = 3
		goto c
	}
	aH = gv
	goto b7
b8:
	m.StepsLeft = b - 1
	gy = Fn9608(m, aH)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		aa = aH
		ab = C
		ac = D
		ad = E
		ae = 4
		goto c
	}
	cd = gy
	goto b9
ca:
	ce = cd
	goto o
ak:
	cg = 0
	ch = 1
	m.StepsLeft = b - 1
	gM = Fn5481(m, q, aJ, cg, ch, cg)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == ch {
		j = q
		k = bb
		l = aJ
		n = r
		o = 8
		goto a
	}
	af = gM
	goto al
am:
	gP = *(*int32)(unsafe.Add(a, uint32(af+12)))
	bc = gP
	goto an
ao:
	m.StepsLeft = b - 1
	gR = Fn9557(m, af, bc)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		j = af
		k = bc
		l = aJ
		n = r
		o = 9
		goto a
	}
	goto ap
aq:
	m.G0 = p + 16
	m.StepsLeft = b
	return af
}
func Fn5486(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, ch, ci, cj, ck, cl, F, cm, cn, co, cp, cq, g, c, be, bf int32
	var w, cr, cs, ct, cu, cv, cw, cx, f, cy, cz, bg, aK, p, cA, bh int32
	var cB, cC, G, cD, bi, cE, bj, cF, cG, aL, cH, H, cI, aM, cJ, cK int32
	var cL, cM, cN, I, cO, cP, cQ, cR, cS, ai, aN, aO, aP, aQ, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, bk, bl, c1, c2, bm, c3, c4, c5, c6, c7 int32
	var c8, c9, J, da, db, dc, bn, bo, dd, aR, de, aj, df, aS, dg, dh int32
	var di, dj, dk, bp, dl, dm, ak, bq, dn, do, dp, dq, dr, ds, dt, br int32
	var du, bs, s, bt, dv, dw, dx, bu, dy, dz, aT, dA, bv, dB, dC, dD int32
	var dE, dF, dG, dH, bw, dI, dJ, dK, bx, dL, by, dM, dN, bz, al, bA int32
	var dO, am, dP, an, dQ, dR, dS, dT, dU, ao, dV, dW, dX, dY, d, bB int32
	var bC, K, dZ, d0, d1, d2, d3, d4, d5, x, d6, d7, bD, bE, ap, aU int32
	var d8, bF, aV, d9, bG, ea, eb, h, ec, aq, ed, ar, bH, bI, L, aW int32
	var ee, ef, bJ, eg, N, eh, ei, ej, as, at, ek, el, em, bK, t, y int32
	var z, A, en, eo, ep, au, eq, er, es, bL, et, O, P, Q, R, S int32
	var eu, ev, ew, ex, ey, ez, av, eA, eB, eC, bM, eD, q, eE, r, eF int32
	var aX, eG, bN, eH, eI, T, eJ, bO, eK, eL, eM, aY, eN, U, eO, aZ int32
	var eP, eQ, eR, eS, eT, V, eU, eV, eW, eX, eY, aw, a0, a1, a2, a3 int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, bP, bQ, e7, e8, bR, e9, fa, fb int32
	var fc, fd, fe, ff, W, fg, fh, fi, bS, fj, a4, fk, ax, fl, a5, fm int32
	var fn, fo, fp, fq, bT, fr, fs, ay, bU, ft, fu, fv, fw, fx, fy, fz int32
	var bV, fA, bW, u, bX, fB, fC, fD, bY, fE, fF, a6, fG, bZ, fH, fI int32
	var fJ, fK, fL, fM, fN, b0, fO, fP, fQ, b1, fR, b2, fS, fT, b3, az int32
	var a7, fU, aA, fV, fW, fX, fY, fZ, aB, f0, f1, f2, f3, e, b4, b5 int32
	var X, f4, f5, f6, f7, f8, f9, ga, B, gb, gc, b6, b7, aC, a8, gd int32
	var b8, a9, ge, b9, gf, gg, i, gh, aD, gi, aE, ca, cb, Y, ba, gj int32
	var gk, cc, gl, Z, gm, gn, gp, aF, aG, gq, gr, gs, cd, v, C, D int32
	var E, gt, gu, gv, aH, gw, gx, gy, ce, gz, aa, ab, ac, ad, ae, gA int32
	var gB, gC, gD, gE, gF, aI, gG, gH, gI, cf, gJ, cg, bb, aJ, gK, bc int32
	var gL, gM, af, gN, gO, bd, gP, gQ, gR, gS, j, k, l, n, o, gT int32
	var gU, gV, gW, gX, gY, ag, gZ, g0, g1 int32
	_ = gQ
	ah = 0
	ch = m.G1
	if ch == 2 {
		goto p
	}
	g = l0
	c = l1
	be = ah
	bf = ah
	w = ah
q:
	cr = m.G1
	if cr == 2 {
		goto r
	}
	f = ah
s:
	cy = m.G1
	if cy == 0 {
		goto t
	}
	aK = be
	p = bf
u:
	cA = m.G1
	if cA == 0 {
		goto v
	}
	G = aK
w:
	cD = m.G1
	if G != 0 {
		goto x
	}
	bi = 1
y:
	if bi != 0 {
		goto z
	}
	H = G
A:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	aR = g
C:
	de = m.G1
	if de == 0 {
		goto D
	}
	aj = aR
E:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	by = aj
G:
	dM = m.G1
	if dM == 0 {
		goto H
	}
	bz = by
I:
	al = bz
	bA = H
J:
	dO = m.G1
	if dO != 0 {
		goto K
	}
	am = 2
L:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
	q = al
N:
	eE = m.G1
	if eE != 0 {
		goto O
	}
	r = base.B2i32(c == 2)
P:
	eF = m.G1
	if eF == 0 {
		goto Q
	}
	aX = am
R:
	eG = m.G1
	if eG == 0 {
		goto S
	}
	T = aX
T:
	eJ = m.G1
	if T != 0 {
		goto U
	}
	bO = 1
V:
	if bO != 0 {
		goto W
	}
	U = T
X:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
	a4 = c
Z:
	fk = m.G1
	if fk == 0 {
		goto aa
	}
	ax = a4
ab:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	b2 = ax
ad:
	fS = m.G1
	if fS == 0 {
		goto ae
	}
	b3 = b2
af:
	az = b3
	a7 = U
ag:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(f == 7) != 0 {
		goto ah
	}
	cg = a7
ai:
	bb = az
	aJ = cg
aj:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
	af = q
al:
	gN = m.G1
	if gN == 0 {
		goto am
	}
	bd = bb
an:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(f == 9) != 0 {
		goto ao
	}
ap:
	gS = m.G1
	if gS == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 20
	cl = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	cn = *(*int32)(unsafe.Add(a, uint32(F)+8))
	co = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g = cm
	c = cq
	be = cn
	bf = co
	w = cp
	goto q
a:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = o
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = j
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = n
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 20
	m.StepsLeft = b
	return 0
r:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	f = cx
	goto s
t:
	cz = m.G0
	bg = cz - 16
	m.G0 = bg
	aK = base.B2i32(g == 0)
	p = bg
	goto u
v:
	if aK != 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	cB = base.B2i32(bh&31 == 5)
	if bh&31 == 5 {
		al = g
		bA = cB
		goto J
	}
f:
	cC = *(*int32)(unsafe.Add(a, _consts[38]))
	G = cC
	goto w
x:
	bi = cD
	goto y
z:
	cE = m.G1
	bj = 0
	if base.B2i32(cE == bj)|base.B2i32(f == bj) != 0 {
		goto ar
	}
	aL = G
as:
	cH = m.G1
	if cH == 0 {
		goto at
	}
au:
	H = aL
	goto A
ar:
	m.StepsLeft = b - 1
	cF = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		j = g
		k = c
		l = G
		n = w
		o = 0
		goto a
	}
	aL = cF
	goto as
at:
	*(*int32)(unsafe.Add(a, _consts[38])) = aL
	goto au
B:
	aM = 0
	cJ = m.G1
	if cJ == 2 {
		goto av
	}
	ai = g
	aN = H
	aO = aM
	aP = aM
	aQ = g
aw:
	cT = m.G1
	cU = m.G1
	if cU == 2 {
		goto ax
	}
	bk = aM
ay:
	if base.B2i32(cT == 0)|base.B2i32(bk == 0) != 0 {
		goto az
	}
	bm = ai
aA:
	c3 = m.G1
	if c3 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bo = 1
	dd = m.G1
	if dd == bo {
		j = g
		k = c
		l = H
		n = w
		o = bo
		goto a
	}
	aR = bn
	goto C
av:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 20
	cN = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(I)))
	cP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ai = cO
	aN = cP
	aO = cQ
	aP = cR
	aQ = cS
	goto aw
aC:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = bl
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ai
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aQ
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 20
	bn = 0
	goto g
ax:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	bk = c0
	goto ay
az:
	bl = 0
	m.StepsLeft = b - 1
	c1 = Fn10930(m, ai, aN, aO, aP, aQ, bl)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto aC
	}
	bm = c1
	goto aA
aB:
	bn = bm
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aR
	aj = p + 8
	goto E
F:
	aS = 0
	dg = m.G1
	if dg == 2 {
		goto aD
	}
	ak = aj
	bq = aS
aE:
	dn = m.G1
	if dn == 2 {
		goto aF
	}
	br = aS
aG:
	du = m.G1
	if du == 0 {
		goto aH
	}
	s = bq
	bt = aS
aI:
	dv = m.G1
	if dv == 0 {
		goto aJ
	}
aK:
	dx = m.G1
	bu = 0
	if base.B2i32(dx == bu)|base.B2i32(br == bu) != 0 {
		goto aL
	}
	aT = s
aM:
	dA = m.G1
	if dA == 0 {
		goto aN
	}
aO:
	bv = aT
aP:
	dB = m.G1
	if dB == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dL = m.G1
	if dL == 1 {
		j = aj
		k = c
		l = H
		n = w
		o = 2
		goto a
	}
	by = bx
	goto G
aD:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(bp)))
	dm = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	ak = dl
	bq = dm
	goto aE
aR:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ak
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = s
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 8
	bx = 0
	goto h
aF:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	br = dt
	goto aG
aH:
	bs = *(*int32)(unsafe.Add(a, uint32(ak)))
	s = bs
	bt = base.B2i32(bs == 0)
	goto aI
aJ:
	if bt != 0 {
		goto i
	}
	if s&3 != 0 {
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(s)))
	if dw&31 == 5 {
		bv = s
		goto aP
	}
i:
	goto aK
aL:
	m.StepsLeft = b - 1
	dy = Fn7699(m, s, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto aR
	}
	aT = dy
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT
	goto aO
aQ:
	bx = bv
	goto h
H:
	dN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bz = dN
	goto I
K:
	am = bA
	goto L
M:
	an = 0
	dQ = m.G1
	if dQ == 2 {
		goto aS
	}
	d = al
	bB = an
	bC = an
	K = an
aT:
	dZ = m.G1
	if dZ == 2 {
		goto aU
	}
	x = an
aV:
	d6 = m.G1
	if d6 == 0 {
		goto aW
	}
	ap = bB
	aU = bC
aX:
	d8 = m.G1
	if ap != 0 {
		goto aY
	}
	bF = 1
aZ:
	aV = 0
	d9 = m.G1
	if base.B2i32(d9 == aV)|base.B2i32(x == aV) != 0 {
		goto a0
	}
	bG = aV
a1:
	if bG != 0 {
		goto a2
	}
	h = aU
a3:
	ec = m.G1
	if ec != 0 {
		goto a4
	}
	aq = base.B2i32(h&-3 == 0)
a5:
	ed = m.G1
	if ed == 0 {
		goto a6
	}
	L = aq
	aW = K
a7:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(x == 1) != 0 {
		goto a8
	}
	N = aW
a9:
	eh = m.G1
	if eh == 0 {
		goto ba
	}
	as = L
	at = h
bb:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(x == 2) != 0 {
		goto bc
	}
	bK = d
bd:
	t = bK
	y = as
	z = at
	A = N
d:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(x == 3) != 0 {
		goto be
	}
	au = t
bf:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(x == 4) != 0 {
		goto bg
	}
	bL = au
bh:
	et = m.G1
	if et == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eD = m.G1
	if eD == 1 {
		j = al
		k = c
		l = am
		n = w
		o = 3
		goto a
	}
	q = bM
	goto N
aS:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 16
	dU = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(ao)))
	dW = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	d = dV
	bB = dY
	bC = dX
	K = dW
	goto aT
b:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = S
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(av))) = O
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = R
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 16
	bM = 0
	goto j
aU:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	x = d5
	goto aV
aW:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = 127
	bE = int32(uint32(d7)>>22) & bD
	ap = base.B2i32(bE != bD)
	aU = bE
	goto aX
aY:
	bF = d8
	goto aZ
a0:
	bG = bF
	goto a1
a2:
	m.StepsLeft = b - 1
	ea = Fn4623(m, d)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		O = d
		P = ap
		Q = aU
		R = K
		S = 0
		goto b
	}
	h = ea
	goto a3
a4:
	aq = ap
	goto a5
a6:
	if aq != 0 {
		t = d
		y = aq
		z = h
		A = K
		goto d
	}
	m.StepsLeft = b - 1
	ar = Fn4680(m)
	a = m.M
	b = m.StepsLeft
	if ar == h {
		t = d
		y = ar
		z = h
		A = K
		goto d
	}
	m.StepsLeft = b - 1
	bH = Fn4686(m)
	a = m.M
	b = m.StepsLeft
	bI = base.B2i32(bH == 0)
	if bH == 0 {
		t = d
		y = ar
		z = h
		A = bI
		goto d
	}
	L = ar
	aW = bI
	goto a7
a8:
	m.StepsLeft = b - 1
	ef = Fn9575(m, d)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	eg = m.G1
	if eg == bJ {
		O = d
		P = L
		Q = h
		R = aW
		S = bJ
		goto b
	}
	N = ef
	goto a9
ba:
	if N != 0 {
		t = d
		y = L
		z = h
		A = N
		goto d
	}
	m.StepsLeft = b - 1
	ei = Fn4630(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ej = Fn4630(m, L)
	a = m.M
	b = m.StepsLeft
	as = ej
	at = ei
	goto bb
bc:
	m.StepsLeft = b - 1
	el = Fn9600(m, d, at, as)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		O = d
		P = as
		Q = at
		R = N
		S = 2
		goto b
	}
	bK = el
	goto bd
be:
	m.StepsLeft = b - 1
	eo = Fn5461(m, t)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		O = t
		P = y
		Q = z
		R = A
		S = 3
		goto b
	}
	au = eo
	goto bf
bg:
	m.StepsLeft = b - 1
	er = Fn9608(m, au)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		O = au
		P = y
		Q = z
		R = A
		S = 4
		goto b
	}
	bL = er
	goto bh
bi:
	bM = bL
	goto j
O:
	r = w
	goto P
Q:
	if r != 0 {
		bb = c
		aJ = am
		goto aj
	}
	aX = base.B2i32(c == 0)
	goto R
S:
	if aX != 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	eH = base.B2i32(bN&31 == 5)
	if bN&31 == 5 {
		az = c
		a7 = eH
		goto ag
	}
k:
	eI = *(*int32)(unsafe.Add(a, _consts[38]))
	T = eI
	goto T
U:
	bO = eJ
	goto V
W:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 4) != 0 {
		goto bj
	}
	aY = T
bk:
	eN = m.G1
	if eN == 0 {
		goto bl
	}
bm:
	U = aY
	goto X
bj:
	m.StepsLeft = b - 1
	eL = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		j = q
		k = c
		l = T
		n = r
		o = 4
		goto a
	}
	aY = eL
	goto bk
bl:
	*(*int32)(unsafe.Add(a, _consts[38])) = aY
	goto bm
Y:
	aZ = 0
	eP = m.G1
	if eP == 2 {
		goto bn
	}
	aw = c
	a0 = U
	a1 = aZ
	a2 = aZ
	a3 = c
bo:
	eZ = m.G1
	e0 = m.G1
	if e0 == 2 {
		goto bp
	}
	bP = aZ
bq:
	if base.B2i32(eZ == 0)|base.B2i32(bP == 0) != 0 {
		goto br
	}
	bR = aw
bs:
	e9 = m.G1
	if e9 == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fj = m.G1
	if fj == 1 {
		j = q
		k = c
		l = U
		n = r
		o = 5
		goto a
	}
	a4 = bS
	goto Z
bn:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 20
	eT = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(V)))
	eV = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(V)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aw = eU
	a0 = eV
	a1 = eW
	a2 = eX
	a3 = eY
	goto bo
bu:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = bQ
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aw
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = a3
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 20
	bS = 0
	goto l
bp:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bP = e6
	goto bq
br:
	bQ = 0
	m.StepsLeft = b - 1
	e7 = Fn10930(m, aw, a0, a1, a2, a3, bQ)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		goto bu
	}
	bR = e7
	goto bs
bt:
	bS = bR
	goto l
aa:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = a4
	ax = p + 12
	goto ab
ac:
	a5 = 0
	fm = m.G1
	if fm == 2 {
		goto bv
	}
	ay = ax
	bU = a5
bw:
	ft = m.G1
	if ft == 2 {
		goto bx
	}
	bV = a5
by:
	fA = m.G1
	if fA == 0 {
		goto bz
	}
	u = bU
	bX = a5
bA:
	fB = m.G1
	if fB == 0 {
		goto bB
	}
bC:
	fD = m.G1
	bY = 0
	if base.B2i32(fD == bY)|base.B2i32(bV == bY) != 0 {
		goto bD
	}
	a6 = u
bE:
	fG = m.G1
	if fG == 0 {
		goto bF
	}
bG:
	bZ = a6
bH:
	fH = m.G1
	if fH == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fR = m.G1
	if fR == 1 {
		j = q
		k = ax
		l = U
		n = r
		o = 6
		goto a
	}
	b2 = b1
	goto ad
bv:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 8
	fq = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(bT)))
	fs = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	ay = fr
	bU = fs
	goto bw
bJ:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 0
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ay
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = u
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 8
	b1 = 0
	goto m
bx:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	bV = fz
	goto by
bz:
	bW = *(*int32)(unsafe.Add(a, uint32(ay)))
	u = bW
	bX = base.B2i32(bW == 0)
	goto bA
bB:
	if bX != 0 {
		goto n
	}
	if u&3 != 0 {
		goto n
	}
	fC = *(*int32)(unsafe.Add(a, uint32(u)))
	if fC&31 == 5 {
		bZ = u
		goto bH
	}
n:
	goto bC
bD:
	m.StepsLeft = b - 1
	fE = Fn7699(m, u, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		goto bJ
	}
	a6 = fE
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(ay))) = a6
	goto bG
bI:
	b1 = bZ
	goto m
ae:
	fT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b3 = fT
	goto af
ah:
	aA = 0
	fV = m.G1
	if fV == 2 {
		goto bK
	}
	e = az
	b4 = aA
	b5 = aA
	X = aA
bL:
	f4 = m.G1
	if f4 == 2 {
		goto bM
	}
	B = aA
bN:
	gb = m.G1
	if gb == 0 {
		goto bO
	}
	aC = b4
	a8 = b5
bP:
	gd = m.G1
	if aC != 0 {
		goto bQ
	}
	b8 = 1
bR:
	a9 = 0
	ge = m.G1
	if base.B2i32(ge == a9)|base.B2i32(B == a9) != 0 {
		goto bS
	}
	b9 = a9
bT:
	if b9 != 0 {
		goto bU
	}
	i = a8
bV:
	gh = m.G1
	if gh != 0 {
		goto bW
	}
	aD = base.B2i32(i&-3 == 0)
bX:
	gi = m.G1
	if gi == 0 {
		goto bY
	}
	Y = aD
	ba = X
bZ:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(B == 1) != 0 {
		goto b0
	}
	Z = ba
b1:
	gm = m.G1
	if gm == 0 {
		goto b2
	}
	aF = Y
	aG = i
b3:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(B == 2) != 0 {
		goto b4
	}
	cd = e
b5:
	v = cd
	C = aF
	D = aG
	E = Z
e:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(B == 3) != 0 {
		goto b6
	}
	aH = v
b7:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(B == 4) != 0 {
		goto b8
	}
	ce = aH
b9:
	gz = m.G1
	if gz == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gJ = m.G1
	if gJ == 1 {
		j = q
		k = az
		l = a7
		n = r
		o = 7
		goto a
	}
	cg = cf
	goto ai
bK:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 16
	fZ = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	f1 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	e = f0
	b4 = f3
	b5 = f2
	X = f1
	goto bL
c:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = ae
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aa
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = ad
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 16
	cf = 0
	goto o
bM:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	B = ga
	goto bN
bO:
	gc = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = 127
	b7 = int32(uint32(gc)>>22) & b6
	aC = base.B2i32(b7 != b6)
	a8 = b7
	goto bP
bQ:
	b8 = gd
	goto bR
bS:
	b9 = b8
	goto bT
bU:
	m.StepsLeft = b - 1
	gf = Fn4623(m, e)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		aa = e
		ab = aC
		ac = a8
		ad = X
		ae = 0
		goto c
	}
	i = gf
	goto bV
bW:
	aD = aC
	goto bX
bY:
	if aD != 0 {
		v = e
		C = aD
		D = i
		E = X
		goto e
	}
	m.StepsLeft = b - 1
	aE = Fn4680(m)
	a = m.M
	b = m.StepsLeft
	if aE == i {
		v = e
		C = aE
		D = i
		E = X
		goto e
	}
	m.StepsLeft = b - 1
	ca = Fn4686(m)
	a = m.M
	b = m.StepsLeft
	cb = base.B2i32(ca == 0)
	if ca == 0 {
		v = e
		C = aE
		D = i
		E = cb
		goto e
	}
	Y = aE
	ba = cb
	goto bZ
b0:
	m.StepsLeft = b - 1
	gk = Fn9575(m, e)
	a = m.M
	b = m.StepsLeft
	cc = 1
	gl = m.G1
	if gl == cc {
		aa = e
		ab = Y
		ac = i
		ad = ba
		ae = cc
		goto c
	}
	Z = gk
	goto b1
b2:
	if Z != 0 {
		v = e
		C = Y
		D = i
		E = Z
		goto e
	}
	m.StepsLeft = b - 1
	gn = Fn4630(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gp = Fn4630(m, Y)
	a = m.M
	b = m.StepsLeft
	aF = gp
	aG = gn
	goto b3
b4:
	m.StepsLeft = b - 1
	gr = Fn9600(m, e, aG, aF)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		aa = e
		ab = aF
		ac = aG
		ad = Z
		ae = 2
		goto c
	}
	cd = gr
	goto b5
b6:
	m.StepsLeft = b - 1
	gu = Fn5461(m, v)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		aa = v
		ab = C
		ac = D
		ad = E
		ae = 3
		goto c
	}
	aH = gu
	goto b7
b8:
	m.StepsLeft = b - 1
	gx = Fn9608(m, aH)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		aa = aH
		ab = C
		ac = D
		ad = E
		ae = 4
		goto c
	}
	ce = gx
	goto b9
ca:
	cf = ce
	goto o
ak:
	bc = 1
	m.StepsLeft = b - 1
	gL = Fn5481(m, q, aJ, bc, bc, 0)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == bc {
		j = q
		k = bb
		l = aJ
		n = r
		o = 8
		goto a
	}
	af = gL
	goto al
am:
	gO = *(*int32)(unsafe.Add(a, uint32(af+12)))
	bd = gO
	goto an
ao:
	m.StepsLeft = b - 1
	gQ = Fn9557(m, af, bd)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		j = af
		k = bd
		l = aJ
		n = r
		o = 9
		goto a
	}
	goto ap
aq:
	m.G0 = p + 16
	m.StepsLeft = b
	return af
}
func Fn6067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ar, as, at, au, av, o, aw, ax, ay, az, aA, aB, d, e, w int32
	var F, Y, Z, aC, aD, aE, aF, aG, aH, aI, f, aJ, aK, aa, c, p int32
	var aL, aM, x, q, G, ab, ac, aN, ad, aO, aP, aQ, ae, R, aR, S int32
	var aS, af, y, H, aT, ag, T, aU, ah, U, ai, aV, aj, g, aW, aX int32
	var ak, aY, al, aZ, am, I, z, a0, V, W, a1, a2, J, a3, A, X int32
	var K, B, a4, a5, a6, C, L, an, a7, ao, h, a8, a9, ba, ap, bb int32
	var aq, n, D, bc, bd, be, bf, E, N, bg, bh, r, s, t, bi, O int32
	var P, Q, bj, bk, bl, i, j, k, l, bm, bn, bo, bp, bq, br, u int32
	var bs, bt, bu int32
	v = 0
	ar = m.G1
	if ar == 2 {
		goto h
	}
	d = l0
	e = l1
	w = l2
	F = v
	Y = v
	Z = v
i:
	aC = m.G1
	if aC == 2 {
		goto j
	}
	f = v
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	c = Y
	p = Z
m:
	aL = m.G1
	aM = m.G1
	if aM != 0 {
		goto n
	}
	if p != 0 {
		O = e
		P = F
		Q = p
		goto d
	}
	if d&3 != 0 {
		O = e
		P = F
		Q = p
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x&2048 != 0 {
		O = e
		P = x
		Q = p
		goto d
	}
	q = x
	G = x
	ab = base.B2i32(x&16415 != 16389)
o:
	if ab != 0 {
		goto p
	}
	ac = 1
q:
	if ac != 0 {
		goto r
	}
	R = G
s:
	aR = m.G1
	if aR != 0 {
		goto t
	}
	S = R & 16777216
u:
	aS = m.G1
	if aS == 0 {
		goto v
	}
	g = S
w:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	al = e
y:
	aZ = m.G1
	if aZ == 0 {
		goto z
	}
	I = al
	z = q
A:
	a0 = m.G1
	if a0 == 0 {
		goto B
	}
	W = I
C:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
E:
	J = W
f:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
	K = J
	B = z
G:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
I:
	a6 = m.G1
	if a6 == 0 {
		r = K
		s = B
		t = g
		goto b
	}
	C = K
	L = B
	an = g
J:
	a7 = m.G1
	if a7 == 0 {
		goto K
	}
	h = an
L:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
	ap = C
N:
	bb = m.G1
	if bb == 0 {
		goto O
	}
	n = ap
	D = L
P:
	bc = m.G1
	if bc == 0 {
		goto Q
	}
R:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
e:
	bf = m.G1
	if bf == 0 {
		goto T
	}
	N = D
U:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
W:
	r = n
	s = N
	t = h
b:
	bi = m.G1
	if bi == 0 {
		goto X
	}
	O = r
	P = s
	Q = t
d:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 7) != 0 {
		goto Y
	}
Z:
	bl = m.G1
	if bl == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 24
	av = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+8))
	az = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+20))
	d = aw
	e = ax
	w = ay
	F = aB
	Y = aA
	Z = az
	goto i
a:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = l
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = j
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 24
	m.StepsLeft = b
	return 0
j:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	f = aI
	goto k
l:
	aK = m.G0
	aa = aK - 32
	m.G0 = aa
	c = aa
	p = base.B2i32(d == 0)
	goto m
n:
	q = F
	G = p
	ab = v
	goto o
p:
	ac = aL
	goto q
r:
	aN = m.G1
	ad = 0
	if base.B2i32(aN == ad)|base.B2i32(f == ad) != 0 {
		goto ab
	}
ac:
	aP = m.G1
	if aP != 0 {
		goto ad
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = aQ
ae:
	R = ae
	goto s
ab:
	m.StepsLeft = b - 1
	Fn9598(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		i = e
		j = q
		k = G
		l = 0
		goto a
	}
	goto ac
ad:
	ae = G
	goto ae
t:
	S = R
	goto u
v:
	if S == 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	if 33554431 < uint32(q) {
		goto ah
	}
	aj = 2948
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	g = c + 12
	goto w
af:
	if e == 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	y = e + 4
c:
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if H == 0 {
		goto aj
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if aT&8220 != 0 {
		goto ak
	}
	ah = H
al:
	U = ah
am:
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	aV = base.B2i32(U == ai)
	if U == ai {
		C = e
		L = q
		an = aV
		goto J
	}
	goto ag
g:
	switch e {
	case 0:
		y = 28518452
		goto c
	default:
	case 2:
		goto an
	case 6:
		goto ao
	}
	if e&1 != 0 {
		goto ap
	}
	af = 28520028
aq:
	y = af
	goto c
ao:
	y = 28518448
	goto c
an:
	y = 28518444
	goto c
ap:
	af = 28518380
	goto aq
aj:
	U = 0
	goto am
ak:
	ag = H
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(ag+20)))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if aU&8220 != 0 {
		ag = T
		goto ar
	}
	ah = T
	goto al
ah:
	aj = 2947
	goto ai
x:
	m.StepsLeft = b - 1
	aX = Fn6038(m, d, e, 2949, g)
	a = m.M
	b = m.StepsLeft
	ak = 1
	aY = m.G1
	if aY == ak {
		i = e
		j = q
		k = g
		l = ak
		goto a
	}
	al = aX
	goto y
z:
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	I = base.B2i32(am == 0)
	z = am
	goto A
B:
	if I != 0 {
		J = I
		goto f
	}
	V = z & 3
	if V != 0 {
		J = V
		goto f
	}
	W = V
	goto C
D:
	m.StepsLeft = b - 1
	Fn5669(m, d, z)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		i = W
		j = z
		k = g
		l = 2
		goto a
	}
	goto E
F:
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if A == 0 {
		r = J
		s = A
		t = g
		goto b
	}
	X = A & 3
	if X != 0 {
		r = X
		s = A
		t = g
		goto b
	}
	K = X
	B = A
	goto G
H:
	m.StepsLeft = b - 1
	Fn5669(m, d, B)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		i = K
		j = B
		k = g
		l = 3
		goto a
	}
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	if 33554431 < uint32(L) {
		goto as
	}
	ao = 2951
at:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao
	h = c + 12
	goto L
as:
	ao = 2950
	goto at
M:
	m.StepsLeft = b - 1
	a9 = Fn6038(m, d, C, 2949, h)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		i = C
		j = L
		k = h
		l = 4
		goto a
	}
	ap = a9
	goto N
O:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = base.B2i32(aq == 0)
	D = aq
	goto P
Q:
	if n != 0 {
		goto e
	}
	if D&3 != 0 {
		goto e
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn5669(m, d, D)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		i = n
		j = D
		k = h
		l = 5
		goto a
	}
	goto e
T:
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if E == 0 {
		r = n
		s = E
		t = h
		goto b
	}
	if E&3 != 0 {
		r = n
		s = E
		t = h
		goto b
	}
	N = E
	goto U
V:
	m.StepsLeft = b - 1
	Fn5669(m, d, N)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		i = n
		j = N
		k = h
		l = 6
		goto a
	}
	goto W
X:
	m.G0 = c + 32
	m.StepsLeft = b
	return w
Y:
	m.StepsLeft = b - 1
	Fn5243(m, d)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		i = O
		j = P
		k = Q
		l = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, bm, bn, bo, bp, bq, r, br, bs, bt, bu, bv, s, t, c, av int32
	var aw, bw, bx, by, bz, bA, bB, bC, e, bD, bE, ax, o, u, bF, D int32
	var bG, ay, v, E, bH, bI, az, bJ, bK, aA, l, bL, aB, F, d, bM int32
	var bN, aC, G, bO, aD, bP, bQ, bR, bS, bT, aE, bU, bV, H, aF, bW int32
	var bX, bY, bZ, b0, b1, b2, aG, b3, b4, aa, b5, aH, b6, b7, aI, b8 int32
	var b9, ca, cb, cc, cd, ce, aJ, cf, cg, ch, aK, aL, ci, w, cj, ck int32
	var cl, ab, cm, cn, aM, I, co, aN, cp, cq, cr, cs, ct, aO, cu, cv int32
	var J, aP, cw, cx, cy, cz, cA, cB, cC, aQ, cD, cE, ac, cF, aR, cG int32
	var cH, aS, cI, cJ, cK, cL, cM, cN, cO, aT, cP, cQ, cR, aU, cS, f int32
	var cT, cU, cV, aV, K, L, cW, aW, cX, N, x, cY, cZ, c0, c1, c2 int32
	var c3, O, c4, c5, c6, c7, P, ad, ae, af, c8, c9, da, db, dc, dd int32
	var de, df, aX, aY, dg, dh, aZ, di, dj, dk, dl, dm, dn, do, Q, dp int32
	var dq, dr, a0, ds, ag, dt, ah, p, du, dv, y, dw, ai, dx, dy, dz int32
	var dA, dB, R, dC, dD, dE, dF, aj, ak, al, am, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, a1, a2, dO, dP, dQ, dR, dS, dT, dU, dV, dW, S, dX int32
	var dY, dZ, d0, d1, a3, T, n, U, d2, a4, d3, a5, V, d4, a6, d5 int32
	var d6, d7, d8, d9, a7, ea, eb, W, a8, ec, ed, ee, ef, eg, eh, ei int32
	var a9, ej, ek, an, el, ba, em, en, bb, eo, ep, eq, er, es, et, eu int32
	var bc, ev, ew, ex, bd, ey, X, ez, eA, q, z, A, B, eB, ao, be int32
	var bf, bg, eC, bh, eD, eE, eF, eG, eH, ap, eI, eJ, eK, Y, aq, ar int32
	var eL, eM, eN, eO, eP, eQ, eR, as, eS, bi, eT, eU, at, eV, bj, eW int32
	var eX, bk, bl, eY, eZ, e0, e1, e2, e3, au, e4, e5, e6, e7, e8, g int32
	var h, i, j, k, e9, fa, fb, fc, fd, fe, C, ff, fg, fh int32
	_ = dO
	Z = 0
	bm = m.G1
	if bm == 2 {
		goto i
	}
	s = l0
	t = l1
	c = l2
	av = Z
	aw = Z
j:
	bw = m.G1
	if bw == 2 {
		goto k
	}
	e = Z
l:
	bD = m.G1
	if bD == 0 {
		goto m
	}
	o = av
	u = aw
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	D = s
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	v = D
	E = t
r:
	bH = m.G1
	if bH|E == 0 {
		l = v >> 1
		goto s
	}
	bI = m.G1
	az = 0
	if base.B2i32(bI == az)|base.B2i32(e == az) != 0 {
		goto t
	}
	aA = E
u:
	l = aA
s:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	F = v
	d = o
w:
	bM = m.G1
	if bM == 0 {
		goto x
	}
	G = F
y:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	w = G
A:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
C:
	cl = m.G1
	if cl == 0 {
		q = w
		z = l
		A = c
		B = d
		goto b
	}
	ab = w
D:
	cm = m.G1
	if cm == 0 {
		goto E
	}
	I = ab
F:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	f = I
H:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	cV = m.G1
	if cV == 0 {
		goto K
	}
	K = l
	L = c
L:
	cW = m.G1
	if cW == 0 {
		goto M
	}
	N = K
	x = L
N:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
	ag = N
P:
	dt = m.G1
	if dt == 0 {
		q = f
		z = ag
		A = x
		B = d
		goto b
	}
	ah = ag
	p = x
Q:
	du = m.G1
	if du == 0 {
		goto R
	}
	y = ah
S:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	d1 = m.G1
	if d1 == 0 {
		q = f
		z = y
		A = p
		B = d
		goto b
	}
	a3 = f
	T = y
	n = p
	U = d
V:
	d2 = m.G1
	if d2 == 0 {
		goto W
	}
	V = a3
X:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
	X = V
Z:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 8) != 0 {
		goto aa
	}
ab:
	q = X
	z = T
	A = n
	B = U
b:
	eB = m.G1
	if eB == 0 {
		goto ac
	}
	ao = q
	be = z
	bf = A
	bg = B
ad:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 9) != 0 {
		goto ae
	}
af:
	e8 = m.G1
	if e8 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 20
	bq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = br
	t = bv
	c = bs
	av = bt
	aw = bu
	goto j
a:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = k
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = u
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 20
	m.StepsLeft = b
	return 0
k:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	e = bC
	goto l
m:
	bE = m.G0
	ax = bE - 16
	m.G0 = ax
	o = base.B2i32(2 <= uint32(s))
	u = ax
	goto n
o:
	if o != 0 {
		ao = s
		be = t
		bf = c
		bg = o
		goto ad
	}
	D = base.B2i32(s == 0)
	goto p
q:
	if D != 0 {
		a3 = D
		T = t
		n = c
		U = o
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ay
	E = base.B2i32(ay&1 == 0)
	goto r
t:
	m.StepsLeft = b - 1
	bJ = Fn7484(m, v)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		g = v
		h = E
		i = c
		j = o
		k = 0
		goto a
	}
	aA = bJ
	goto u
v:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	F = aB & 32768
	d = aB
	goto w
x:
	if l != 0 {
		ab = F
		goto D
	}
	if F != 0 {
		goto ah
	}
	aC = int32(uint32(d)>>16) & 15
ai:
	G = aC
	goto y
ah:
	bN = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aC = bN
	goto ai
z:
	aD = 0
	bP = m.G1
	if bP == 2 {
		goto aj
	}
	H = G
	aF = aD
ak:
	bW = m.G1
	if bW == 2 {
		goto al
	}
	aG = aD
am:
	b3 = m.G1
	if b3 == 0 {
		goto an
	}
	aa = aF
ao:
	b5 = m.G1
	aH = 0
	if base.B2i32(b5 == aH)|base.B2i32(aG == aH) != 0 {
		goto ap
	}
	aI = H
aq:
	b8 = m.G1
	if b8 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aL = 1
	ci = m.G1
	if ci == aL {
		g = G
		h = l
		i = c
		j = d
		k = aL
		goto a
	}
	w = aK
	goto A
aj:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aE)))
	bV = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	H = bU
	aF = bV
	goto ak
as:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = H
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aa
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 8
	aK = 0
	goto c
al:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aG = b2
	goto am
an:
	b4 = *(*int32)(unsafe.Add(a, _consts[32]))
	aa = b4
	goto ao
ap:
	m.StepsLeft = b - 1
	b6 = Fn4026(m, aa, H)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto as
	}
	aI = b6
	goto aq
ar:
	aK = aI
	goto c
B:
	m.StepsLeft = b - 1
	Fn6021(m, c, 3065, w)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		g = w
		h = l
		i = c
		j = d
		k = 2
		goto a
	}
	goto C
E:
	if ab != 0 {
		goto at
	}
	aM = int32(uint32(d)>>16) & 15
au:
	I = aM << 1
	goto F
at:
	cn = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aM = cn
	goto au
G:
	aN = 0
	cp = m.G1
	if cp == 2 {
		goto av
	}
	J = I
	aP = aN
aw:
	cw = m.G1
	if cw == 2 {
		goto ax
	}
	aQ = aN
ay:
	cD = m.G1
	if cD == 0 {
		goto az
	}
	ac = aP
aA:
	cF = m.G1
	aR = 0
	if base.B2i32(cF == aR)|base.B2i32(aQ == aR) != 0 {
		goto aB
	}
	aS = J
aC:
	cI = m.G1
	if cI == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cS = m.G1
	if cS == 1 {
		g = I
		h = l
		i = c
		j = d
		k = 3
		goto a
	}
	f = aU
	goto H
av:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(aO)))
	cv = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	J = cu
	aP = cv
	goto aw
aE:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = J
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = ac
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 8
	aU = 0
	goto d
ax:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aQ = cC
	goto ay
az:
	cE = *(*int32)(unsafe.Add(a, _consts[32]))
	ac = cE
	goto aA
aB:
	m.StepsLeft = b - 1
	cG = Fn4026(m, ac, J)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aE
	}
	aS = cG
	goto aC
aD:
	aU = aS
	goto d
I:
	m.StepsLeft = b - 1
	Fn6021(m, c, 3076, f)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		g = f
		h = l
		i = c
		j = d
		k = 4
		goto a
	}
	goto J
K:
	aV = l - 1
	K = base.B2i32(aV <= 0)
	L = aV
	goto L
M:
	if K != 0 {
		ah = K
		p = L
		goto Q
	}
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = L<<(uint(aW)%32) | aW
	cX = *(*int32)(unsafe.Add(a, _consts[39]))
	N = cX
	x = u + 12
	goto N
O:
	cZ = m.G1
	if cZ == 2 {
		goto aF
	}
	P = f
	ad = N
	ae = 1
	af = x
aG:
	c8 = m.G1
	c9 = m.G1
	if c9 == 2 {
		goto aH
	}
	aX = 0
aI:
	if base.B2i32(c8 == 0)|base.B2i32(aX == 0) != 0 {
		goto aJ
	}
	aZ = P
aK:
	di = m.G1
	if di == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ds = m.G1
	if ds == 1 {
		g = f
		h = N
		i = x
		j = d
		k = 5
		goto a
	}
	ag = a0
	goto P
aF:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 16
	c3 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(O)))
	c5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = c4
	ad = c5
	ae = c6
	af = c7
	goto aG
aM:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = af
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	a0 = 0
	goto e
aH:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	aX = df
	goto aI
aJ:
	aY = 1
	m.StepsLeft = b - 1
	dg = Fn10948(m, P, ad, ae, af, aY)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == aY {
		goto aM
	}
	aZ = dg
	goto aK
aL:
	a0 = aZ
	goto e
R:
	if 0 <= p {
		q = f
		z = ah
		A = p
		B = d
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, _consts[39]))
	y = dv
	goto S
T:
	ai = 0
	dx = m.G1
	if dx == 2 {
		goto aN
	}
	aj = f
	ak = y
	al = ai
	am = ai
aO:
	dG = m.G1
	dH = m.G1
	if dH == 2 {
		goto aP
	}
	a1 = ai
aQ:
	if base.B2i32(dG == 0)|base.B2i32(a1 == 0) != 0 {
		goto aR
	}
aS:
	dQ = m.G1
	if dQ == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d0 = m.G1
	if d0 == 1 {
		g = f
		h = y
		i = p
		j = d
		k = 6
		goto a
	}
	goto U
aN:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 16
	dB = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(R)))
	dD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	aj = dC
	ak = dD
	al = dE
	am = dF
	goto aO
aT:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aj
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = am
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	goto f
aP:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	a1 = dN
	goto aQ
aR:
	a2 = 1
	m.StepsLeft = b - 1
	dO = Fn10948(m, aj, ak, al, am, a2)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == a2 {
		goto aT
	}
	goto aS
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a4&32768 == 0 {
		goto aU
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(n+28)))
	a5 = d3
aV:
	V = a5 << 1
	goto X
aU:
	a5 = int32(uint32(a4)>>16) & 15
	goto aV
Y:
	a6 = 0
	d5 = m.G1
	if d5 == 2 {
		goto aW
	}
	W = V
	a8 = a6
aX:
	ec = m.G1
	if ec == 2 {
		goto aY
	}
	a9 = a6
aZ:
	ej = m.G1
	if ej == 0 {
		goto a0
	}
	an = a8
a1:
	el = m.G1
	ba = 0
	if base.B2i32(el == ba)|base.B2i32(a9 == ba) != 0 {
		goto a2
	}
	bb = W
a3:
	eo = m.G1
	if eo == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ey = m.G1
	if ey == 1 {
		g = V
		h = T
		i = n
		j = U
		k = 7
		goto a
	}
	X = bd
	goto Z
aW:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(a7)))
	eb = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	W = ea
	a8 = eb
	goto aX
a5:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = W
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = an
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 8
	bd = 0
	goto g
aY:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	a9 = ei
	goto aZ
a0:
	ek = *(*int32)(unsafe.Add(a, _consts[32]))
	an = ek
	goto a1
a2:
	m.StepsLeft = b - 1
	em = Fn4026(m, an, W)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto a5
	}
	bb = em
	goto a3
a4:
	bd = bb
	goto g
aa:
	m.StepsLeft = b - 1
	Fn6021(m, n, 3076, X)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		g = X
		h = T
		i = n
		j = U
		k = 8
		goto a
	}
	goto ab
ac:
	m.G0 = u + 16
	m.StepsLeft = b
	return q
ae:
	bh = 0
	eD = m.G1
	if eD == 2 {
		goto a6
	}
	Y = ao
	aq = bh
	ar = 1
a7:
	eL = m.G1
	if eL == 2 {
		goto a8
	}
	as = bh
a9:
	eS = m.G1
	bi = 0
	if base.B2i32(eS == bi)|base.B2i32(as == bi) != 0 {
		goto ba
	}
	at = Y
bb:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(as == 1) != 0 {
		goto bc
	}
bd:
	eX = m.G1
	if eX == 0 {
		goto be
	}
bf:
	e7 = m.G1
	if e7 == 1 {
		g = ao
		h = be
		i = bf
		j = bg
		k = 9
		goto a
	}
	goto af
a6:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 12
	eH = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(ap)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	Y = eI
	aq = eJ
	ar = eK
	goto a7
h:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bl
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bk
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ar
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 12
	goto bf
a8:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	as = eR
	goto a9
ba:
	m.StepsLeft = b - 1
	eT = Fn10881(m, Y, aq, ar)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		bk = Y
		bl = 0
		goto h
	}
	at = eT
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5273(m, at)
	a = m.M
	b = m.StepsLeft
	bj = 1
	eW = m.G1
	if eW == bj {
		bk = at
		bl = bj
		goto h
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ay, az, aA, aB, aC, c, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, d, g, z, o, af, p, q, h, r, i, aN, aO, aP, aQ, aR int32
	var aS, aT, s, aU, j, aV, aW, ag, ah, Y, A, B, aX, t, ai, Z int32
	var aa, ab, aY, aj, aZ, a0, ak, ac, a1, al, a2, C, am, a3, an, a4 int32
	var D, ad, ae, E, a5, a6, ao, a7, k, a8, ap, aq, ar, u, F, v int32
	var as, at, l, a9, au, ba, bb, av, n, aw, w, bc, bd, x, y, be int32
	var ax, bf, bg, bh, G, bi, bj, H, bk, I, J, K, L, N, O, P int32
	var bl, bm, bn, Q, R, S, T, U, V, W, X, bo, bp, bq, br, bs int32
	var bt, e, bu, bv, bw int32
	f = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	d = l0
	g = l1
	z = l2
	o = l3
	af = f
	p = f
	q = f
	h = f
	r = f
	i = f
h:
	aN = m.G1
	if aN == 2 {
		goto i
	}
	s = f
j:
	aU = m.G1
	if aU != 0 {
		goto k
	}
	j = base.B2i32(d == 0)
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	Y = j
	A = p
	B = q
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	aa = Y
	ab = r
p:
	aY = m.G1
	aj = 0
	if base.B2i32(aY == aj)|base.B2i32(s == aj) != 0 {
		goto q
	}
r:
	a0 = m.G1
	if a0 == 0 {
		goto s
	}
	ak = aa
	ac = ab
t:
	a1 = m.G1
	if a1 == 0 {
		goto u
	}
	D = g
	ad = ak
	ae = A
	E = B
v:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(s == 1) != 0 {
		goto w
	}
	k = h
x:
	a8 = m.G1
	if a8 == 0 {
		goto y
	}
	aq = D
	ar = E
	u = ac
	F = i
z:
	v = aq
	as = ad
	at = ae
	l = ar
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = m.G1
	if a9 == 0 {
		goto B
	}
	x = as
	y = at
C:
	be = m.G1
	if y != 0 {
		goto D
	}
	ax = 1
E:
	if ax == 0 {
		H = x
		goto d
	}
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(s == 2) != 0 {
		goto F
	}
	G = x
G:
	bi = m.G1
	if bi == 0 {
		goto H
	}
	H = G
d:
	bk = m.G1
	if bk == 0 {
		goto I
	}
	I = v
	J = H
	K = y
	L = l
	N = k
	O = u
	P = F
c:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(s == 3) != 0 {
		goto J
	}
K:
	bn = m.G1
	if bn == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 40
	aC = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = aD
	g = aM
	z = aE
	o = aF
	af = aG
	p = aH
	q = aI
	h = aK
	r = aJ
	i = aL
	goto h
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = X
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = W
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 40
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
	s = aT
	goto j
k:
	j = af
	goto l
m:
	if j != 0 {
		I = g
		J = j
		K = p
		L = q
		N = h
		O = r
		P = i
		goto c
	}
	if d&3 != 0 {
		I = g
		J = j
		K = p
		L = q
		N = h
		O = r
		P = i
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW&31 != 12 {
		I = g
		J = j
		K = p
		L = q
		N = h
		O = r
		P = i
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ah = ag & -2
	Y = ah
	A = ah
	B = ag
	goto n
o:
	t = Y
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = base.B2i32(t == 27761820)
	if t == 27761820 {
		ak = t
		ac = ai
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if Z != 0 {
		t = Z
		goto M
	}
	aa = Z
	ab = ai
	goto p
q:
	m.StepsLeft = b - 1
	Fn5139(m, A, 27761820)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		Q = g
		R = aa
		S = A
		T = B
		U = h
		V = ab
		W = i
		X = 0
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	al = d + 20
	if B&1 == 0 {
		goto N
	}
	C = al
O:
	am = *(*int32)(unsafe.Add(a, uint32(C+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(am+20)))
	an = base.B2i32(a3 != z)
	if an == 0 {
		goto P
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	D = a4
	ad = C
	ae = an
	E = am
	goto v
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(al)))
	C = a2
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o+4))) = g
	m.StepsLeft = b
	return 1
w:
	m.StepsLeft = b - 1
	a6 = Fn6277(m, D, E)
	a = m.M
	b = m.StepsLeft
	ao = 1
	a7 = m.G1
	if a7 == ao {
		Q = D
		R = ad
		S = ae
		T = E
		U = h
		V = ac
		W = i
		X = ao
		goto b
	}
	k = a6
	goto x
y:
	ap = 0
	aq = ap
	ar = ap
	u = k + 12
	F = k + 20
	goto z
B:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if au&8192 == 0 {
		goto Q
	}
	if uint32(l) < uint32(int32(uint32(au)>>15)&127) {
		av = u
		goto e
	}
	m.StepsLeft = b
	return 0
a:
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	bd = *(*int32)(unsafe.Add(a, _consts[40]))
	x = n
	y = base.B2i32(bc != bd)
	goto C
f:
	switch n {
	case 0:
		w = 28518452
		goto a
	default:
	case 2:
		goto R
	case 6:
		goto S
	}
	if n&1 != 0 {
		goto T
	}
	aw = 28520028
U:
	w = aw
	goto a
e:
	n = *(*int32)(unsafe.Add(a, uint32(av+v)))
	if n == 0 {
		goto f
	}
	if n&3 != 0 {
		goto f
	}
	w = n + 4
	goto a
V:
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	av = bb
	goto e
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if l < ba {
		goto V
	}
	m.StepsLeft = b
	return 0
S:
	w = 28518448
	goto a
R:
	w = 28518444
	goto a
T:
	aw = 28518380
	goto U
D:
	ax = be
	goto E
F:
	m.StepsLeft = b - 1
	bg = Fn6275(m, x, d, z, o)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		Q = v
		R = x
		S = y
		T = l
		U = k
		V = u
		W = F
		X = 2
		goto b
	}
	G = bg
	goto G
H:
	bj = base.B2i32(G == 0)
	if G == 0 {
		H = bj
		goto d
	}
	m.StepsLeft = b
	return 1
I:
	v = v + 4
	as = H
	at = y
	l = l + 1
	goto A
J:
	m.StepsLeft = b - 1
	Fn5140(m, d, 25275702)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		Q = I
		R = J
		S = K
		T = L
		U = N
		V = O
		W = P
		X = 3
		goto b
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6354(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aU, aV, aW, aX, aY, x, aZ, a0, a1, a2, j, ao, P, Q, a3 int32
	var a4, a5, a6, a7, a8, a9, c, ba, R, bb, ap, bc, bd, y, be, aq int32
	var S, bf, bg, T, bh, q, ar, bi, as, z, n, bj, at, i, bk, au int32
	var U, V, d, A, r, bl, av, bm, aw, bn, bo, bp, o, bq, ax, k int32
	var B, ay, az, br, bs, bt, C, bu, bv, aA, s, bw, aB, bx, aC, aD int32
	var by, aE, bz, bA, aF, W, X, bB, bC, D, bD, bE, bF, p, t, u int32
	var bG, bH, bI, aG, Y, Z, bJ, bK, E, bL, bM, bN, aa, F, G, bO int32
	var ab, bP, bQ, bR, bS, bT, aH, bU, bV, aI, aJ, bW, bX, bY, bZ, b0 int32
	var b1, b2, aK, b3, b4, ac, aL, ad, ae, b5, aM, b6, b7, b8, b9, ca int32
	var cb, cc, cd, aN, ce, cf, cg, ch, ci, cj, H, ck, cl, cm, aO, af int32
	var aP, cn, ag, co, cp, cq, cr, cs, ah, ct, cu, cv, l, aQ, aR, cw int32
	var cx, cy, cz, cA, cB, cC, I, cD, cE, cF, cG, J, v, cH, aS, cI int32
	var cJ, w, cK, K, cL, cM, cN, L, cO, cP, aT, cQ, ai, cR, cS, cT int32
	var aj, ak, al, am, cU, cV, cW, cX, cY, cZ, an, c0, c1, c2, c3, c4 int32
	var e, f, g, h, c5, c6, c7, c8, c9, da, N, db, dc, dd int32
	_ = cP
	O = 0
	aU = m.G1
	if aU == 2 {
		goto g
	}
	j = l0
	ao = l1
	P = O
	Q = O
h:
	a3 = m.G1
	if a3 == 2 {
		goto i
	}
	c = O
j:
	ba = m.G1
	if ba != 0 {
		goto k
	}
	R = base.B2i32(j == 0)
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	y = R
n:
	be = m.G1
	aq = 0
	if base.B2i32(be == aq)|base.B2i32(c == aq) != 0 {
		goto o
	}
	T = j
p:
	bh = m.G1
	if bh == 0 {
		goto q
	}
	q = T
	ar = y
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	z = ar
	n = P
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
	d = q
	A = z
	r = n
v:
	bl = m.G1
	if A != 0 {
		goto w
	}
	av = 1
x:
	if av != 0 {
		goto y
	}
z:
	bo = m.G1
	bp = m.G1
	if bp != 0 {
		goto A
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if o == 0 {
		aG = d
		Y = o
		Z = r
		goto B
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bq < 0 {
		aa = d
		F = o
		G = r
		goto C
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o+12)))
	k = o
	B = ax
	ay = base.B2i32(ax&2 == 0)
D:
	if ay != 0 {
		goto E
	}
	az = 1
F:
	if az != 0 {
		goto G
	}
	s = B
H:
	bw = m.G1
	aB = 1
	bx = m.G1
	if bx != 0 {
		goto I
	}
	aC = base.B2i32(s&aB == 0)
J:
	if aC != 0 {
		goto K
	}
	aD = aB
L:
	if aD != 0 {
		goto M
	}
N:
	bA = m.G1
	if bA == 0 {
		goto O
	}
	aF = d
	W = k
	X = s
P:
	bB = m.G1
	if bB == 0 {
		goto Q
	}
	D = aF
R:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(c == 4) != 0 {
		goto S
	}
T:
	bF = m.G1
	if bF == 0 {
		goto U
	}
	p = D
	t = W
	u = X
b:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(c == 5) != 0 {
		goto V
	}
W:
	bI = m.G1
	if bI == 0 {
		goto X
	}
	aG = p
	Y = t
	Z = u
B:
	bJ = m.G1
	if bJ == 0 {
		goto Y
	}
	E = aG
Z:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(c == 6) != 0 {
		goto aa
	}
ab:
	bN = m.G1
	if bN == 0 {
		goto ac
	}
	aa = E
	F = Y
	G = Z
C:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(c == 7) != 0 {
		goto ad
	}
ae:
	ci = m.G1
	if ci == 0 {
		goto af
	}
	H = aa
ag:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(c == 8) != 0 {
		goto ah
	}
ai:
	cm = m.G1
	if cm == 0 {
		goto aj
	}
	aO = H
	af = F
	aP = G
ak:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(c == 9) != 0 {
		goto al
	}
am:
	c4 = m.G1
	if c4 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 16
	aY = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	j = aZ
	ao = a2
	P = a0
	Q = a1
	goto h
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = h
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = Q
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 16
	m.StepsLeft = b
	return 0
i:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	c = a9
	goto j
k:
	R = ao
	goto l
m:
	if R != 0 {
		goto d
	}
	if j&3 != 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	bc = base.B2i32(ap&31 == 11)
	if ap&31 == 11 {
		q = j
		ar = bc
		goto r
	}
d:
	bd = *(*int32)(unsafe.Add(a, _consts[41]))
	y = bd
	goto n
o:
	S = 0
	m.StepsLeft = b - 1
	bf = Fn10915(m, j, y, S, S)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		e = j
		f = y
		g = P
		h = S
		goto a
	}
	T = bf
	goto p
q:
	m.StepsLeft = b
	return T
s:
	as = *(*int32)(unsafe.Add(a, uint32(q+12)))
	z = as
	n = base.B2i32(as == 0)
	goto t
u:
	if n != 0 {
		aF = q
		W = z
		X = n
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(z - -64)))
	if at != 0 {
		goto ao
	}
	i = q
ap:
	bk = base.B2i32(i == 0)
	if i == 0 {
		p = i
		t = bk
		u = n
		goto b
	}
	au = i & 3
	if au != 0 {
		p = i
		t = au
		u = n
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = U & 2048
	if V != 0 {
		p = i
		t = U
		u = V
		goto b
	}
	d = i
	A = base.B2i32(U&16415 != 16389)
	r = V
	goto v
ao:
	i = at
	goto ap
w:
	av = bl
	goto x
y:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(c == 1) != 0 {
		goto aq
	}
ar:
	goto z
aq:
	m.StepsLeft = b - 1
	Fn9598(m, d)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bn = m.G1
	if bn == aw {
		e = d
		f = A
		g = r
		h = aw
		goto a
	}
	goto ar
A:
	k = A
	B = r
	ay = Q
	goto D
E:
	az = bo
	goto F
G:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(c == 2) != 0 {
		goto as
	}
	C = B
at:
	bu = m.G1
	if bu != 0 {
		goto au
	}
	if C < 0 {
		aO = d
		af = k
		aP = C
		goto ak
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k+12)))
	aA = bv
av:
	s = aA
	goto H
as:
	m.StepsLeft = b - 1
	bs = Fn6339(m, k)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		e = d
		f = k
		g = B
		h = 2
		goto a
	}
	C = bs
	goto at
au:
	aA = C
	goto av
I:
	aC = s
	goto J
K:
	aD = bw
	goto L
M:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(c == 3) != 0 {
		goto aw
	}
ax:
	goto N
aw:
	aE = 1
	m.StepsLeft = b - 1
	Fn6344(m, k, aE)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == aE {
		e = d
		f = k
		g = s
		h = 3
		goto a
	}
	goto ax
O:
	m.StepsLeft = b
	return d
Q:
	bC = *(*int32)(unsafe.Add(a, _consts[42]))
	D = bC
	goto R
S:
	m.StepsLeft = b - 1
	Fn5099(m, D, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		e = D
		f = W
		g = X
		h = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn5243(m, p)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		e = p
		f = t
		g = u
		h = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bK = *(*int32)(unsafe.Add(a, _consts[42]))
	E = bK
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5099(m, E, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		e = E
		f = Y
		g = Z
		h = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ab = 0
	bP = m.G1
	if bP == 2 {
		goto ay
	}
	aI = ab
	aJ = ab
az:
	bW = m.G1
	if bW == 2 {
		goto aA
	}
	aK = ab
aB:
	b3 = m.G1
	if b3 == 0 {
		goto aC
	}
	ad = aI
	ae = aJ
aD:
	b5 = m.G1
	aM = 0
	if base.B2i32(b5 == aM)|base.B2i32(aK == aM) != 0 {
		goto aE
	}
aF:
	b7 = m.G1
	if b7 == 0 {
		goto aG
	}
e:
	ch = m.G1
	if ch == 1 {
		e = aa
		f = F
		g = G
		h = 7
		goto a
	}
	goto ae
ay:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aH)))
	bV = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = bV
	aJ = bU
	goto az
aH:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ae
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = ad
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	goto e
aA:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aK = b2
	goto aB
aC:
	b4 = m.G0
	ac = b4 - 16
	m.G0 = ac
	m.StepsLeft = b - 1
	aL = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aL
	ad = aL
	ae = ac
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn10226(m, ad)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto aH
	}
	goto aF
aG:
	m.G0 = ae + 16
	goto e
af:
	cj = *(*int32)(unsafe.Add(a, _consts[42]))
	H = cj
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5099(m, H, 27762368, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		e = H
		f = F
		g = G
		h = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	ag = 0
	co = m.G1
	if co == 2 {
		goto aI
	}
	l = af
	aQ = ag
	aR = ag
aJ:
	cw = m.G1
	if cw == 2 {
		goto aK
	}
	I = ag
aL:
	cD = m.G1
	if cD == 0 {
		goto aM
	}
	J = aQ
	v = aR
aN:
	cH = m.G1
	aS = 0
	if base.B2i32(cH == aS)|base.B2i32(I == aS) != 0 {
		goto aO
	}
	w = J
aP:
	cK = m.G1
	if cK != 0 {
		goto aQ
	}
	K = base.B2i32(v != 64)
aR:
	cL = m.G1
	if cL == 0 {
		goto aS
	}
	L = l
aT:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(I == 1) != 0 {
		goto aU
	}
aV:
	ai = L
f:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(I == 2) != 0 {
		goto aW
	}
aX:
	cT = m.G1
	if cT == 0 {
		goto aY
	}
aZ:
	c3 = m.G1
	if c3 == 1 {
		e = aO
		f = af
		g = aP
		h = 9
		goto a
	}
	goto am
aI:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 12
	cs = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	cu = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	l = ct
	aQ = cv
	aR = cu
	goto aJ
c:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = am
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aj
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = ak
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 12
	goto aZ
aK:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	I = cC
	goto aL
aM:
	m.StepsLeft = b - 1
	cE = Fn5365(m)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(l+24)))
	J = cG
	v = cF
	goto aN
aO:
	m.StepsLeft = b - 1
	cI = Fn5235(m, 25258639, v, J)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		aj = l
		ak = J
		al = v
		am = 0
		goto c
	}
	w = cI
	goto aP
aQ:
	K = v
	goto aR
aS:
	if K != 0 {
		ai = l
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if cM&131072 == 0 {
		ai = l
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, _consts[43]))
	L = cN
	goto aT
aU:
	m.StepsLeft = b - 1
	cP = Fn10742(m, w, L, 27)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cQ = m.G1
	if cQ == aT {
		aj = L
		ak = w
		al = K
		am = aT
		goto c
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5273(m, w)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aj = ai
		ak = w
		al = K
		am = 2
		goto c
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6357(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ca, cb, cc, cd, ce, t, cf, cg, ch, ci, cj, ck, c, a6, ag int32
	var a7, O, P, cl, cm, cn, co, cp, cq, cr, f, cs, ct, a8, cu, Q int32
	var d, cv, cw, cx, a9, ah, R, S, cy, ba, bb, cz, cA, ai, cB, bc int32
	var bd, cC, cD, T, aj, cE, u, g, be, bf, cF, cG, cH, U, V, cI int32
	var cJ, bg, cK, v, cL, bh, q, cM, ak, cN, cO, cP, cQ, cR, al, cS int32
	var cT, cU, r, bi, bj, cV, cW, cX, cY, cZ, c0, c1, w, c2, c3, c4 int32
	var c5, W, X, c6, bk, c7, c8, e, c9, x, da, db, Y, dc, bl, dd int32
	var de, am, df, dg, dh, bm, an, Z, di, bn, bo, bp, dj, ao, D, dk int32
	var bq, dl, ap, dm, dn, do, dp, aq, dq, dr, ds, ar, dt, E, F, G int32
	var H, du, dv, dw, dx, dy, dz, as, dA, dB, dC, br, dD, aa, dE, bs int32
	var dF, dG, bt, at, y, dH, ab, dI, dJ, dK, dL, dM, I, dN, dO, dP int32
	var dQ, dR, au, ac, bu, av, bv, dS, dT, dU, dV, dW, dX, dY, aw, dZ int32
	var bw, ax, ay, az, d0, bx, d1, d2, z, d3, by, d4, d5, bz, aA, d6 int32
	var bA, d7, d8, bB, bC, bD, d9, ea, eb, ec, ed, ee, J, ef, eg, eh int32
	var bE, ei, A, ej, bF, K, L, ek, bG, el, aB, em, en, eo, ep, eq int32
	var aC, er, es, et, aD, h, bH, eu, ev, ew, ex, ey, ez, eA, aE, eB int32
	var eC, aF, bI, ad, eD, eE, eF, bJ, eG, eH, aG, eI, ae, eJ, eK, bK int32
	var eL, bL, eM, bM, bN, eN, eO, eP, eQ, eR, eS, aH, eT, eU, eV, bO int32
	var eW, bP, aI, eX, eY, eZ, e0, e1, e2, aJ, e3, e4, e5, af, aK, aL int32
	var e6, e7, e8, e9, fa, fb, fc, aM, fd, bQ, fe, ff, aN, fg, bR, fh int32
	var fi, bS, bT, fj, fk, fl, fm, fn, fo, aO, fp, fq, fr, fs, ft, B int32
	var N, aP, aQ, aR, fu, fv, aS, bU, bV, bW, bX, bY, bZ, b0, aT, aU int32
	var b1, b2, fw, aV, aW, aX, aY, aZ, a0, fx, a1, fy, fz, fA, fB, fC int32
	var b3, fD, fE, b4, b5, fF, fG, fH, fI, fJ, fK, fL, b6, fM, fN, a2 int32
	var b7, a3, a4, fO, b8, fP, fQ, fR, fS, fT, fU, fV, fW, b9, fX, fY int32
	var fZ, f0, f1, f2, a5, f3, f4, f5, i, j, k, l, n, o, p, f6 int32
	var f7, f8, f9, ga, gb, C, gc, gd, ge int32
	s = 0
	ca = m.G1
	if ca == 2 {
		goto l
	}
	c = l0
	a6 = s
	ag = s
	a7 = s
	O = s
	P = s
m:
	cl = m.G1
	if cl == 2 {
		goto n
	}
	f = s
o:
	cs = m.G1
	if cs == 0 {
		goto p
	}
	Q = a6
	d = a7
q:
	cv = m.G1
	if cv == 0 {
		goto r
	}
	R = Q
	S = ag
s:
	cy = m.G1
	ba = 0
	if base.B2i32(cy == ba)|base.B2i32(f == ba) != 0 {
		goto t
	}
	ai = R
u:
	cB = m.G1
	if cB == 0 {
		goto v
	}
w:
	bc = ai
	bd = S
x:
	cC = m.G1
	if cC == 0 {
		goto y
	}
	T = bc
	aj = bd
z:
	cE = m.G1
	if cE == 0 {
		goto A
	}
	u = aj
	g = P
B:
	be = T
	bf = O
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = m.G1
	if cF == 0 {
		goto D
	}
	U = be
	V = bf
E:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
	v = U
G:
	cL = m.G1
	if cL == 0 {
		goto H
	}
	q = V
I:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
	aa = v
K:
	dE = m.G1
	if aa != 0 {
		goto L
	}
	bs = 1
M:
	if bs == 0 {
		be = aa
		bf = q
		goto C
	}
	dF = m.G1
	if dF == 0 {
		goto N
	}
	at = aa
	y = u
O:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	A = at
Q:
	ej = m.G1
	if ej == 0 {
		goto R
	}
	K = c
	L = d
S:
	ek = m.G1
	if L != 0 {
		goto T
	}
	bG = 1
U:
	if bG != 0 {
		goto V
	}
	aI = K
W:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	ft = m.G1
	if ft == 0 {
		goto Z
	}
	B = aI
	N = A
	aP = y
	aQ = L
	aR = q
aa:
	fu = m.G1
	if fu == 0 {
		goto ab
	}
	bW = B
	bX = N
	bY = aP
ac:
	bZ = bW
	b0 = bX
	aT = bY
	aU = aQ
	b1 = aR
	b2 = g
ad:
	fw = m.G1
	if fw == 0 {
		goto ae
	}
	aV = bZ
	aW = b0
	aX = aT
	aY = aU
	aZ = b1
	a0 = b2
af:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 6) != 0 {
		goto ag
	}
ah:
	f1 = m.G1
	if f1 == 0 {
		goto ai
	}
	a5 = aV
aj:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
al:
	f5 = m.G1
	if f5 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 24
	ce = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(t)))
	cg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = cf
	a6 = ck
	ag = cg
	a7 = ch
	O = ci
	P = cj
	goto m
a:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = p
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 24
	m.StepsLeft = b
	return 0
n:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	f = cr
	goto o
p:
	ct = m.G0
	a8 = ct - 16
	m.G0 = a8
	cu = *(*int32)(unsafe.Add(a, uint32(c+48)))
	Q = cu
	d = a8
	goto q
r:
	if Q != 0 {
		bc = Q
		bd = ag
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(c+52))) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if cw == 0 {
		goto an
	}
	ah = 131072
ao:
	*(*int32)(unsafe.Add(a, uint32(c+60))) = ah
	R = ah
	S = c + 48
	goto s
an:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	if cx&16 != 0 {
		goto ap
	}
	a9 = 8192
aq:
	ah = a9
	goto ao
ap:
	a9 = 131072
	goto aq
t:
	bb = 1
	m.StepsLeft = b - 1
	cz = Fn5762(m, R, bb)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == bb {
		i = c
		j = R
		k = S
		l = d
		n = O
		o = P
		p = 0
		goto a
	}
	ai = cz
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(S))) = ai
	goto w
y:
	cD = *(*int32)(unsafe.Add(a, uint32(c+56)))
	T = cD
	aj = 0
	goto z
A:
	if T != 0 {
		bZ = c
		b0 = T
		aT = aj
		aU = d
		b1 = O
		b2 = P
		goto ad
	}
	u = c + 60
	g = c + 48
	goto B
D:
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	U = cH
	V = cG
	goto E
F:
	m.StepsLeft = b - 1
	cJ = Fn6359(m, c, U, V)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cK = m.G1
	if cK == bg {
		i = c
		j = U
		k = u
		l = d
		n = V
		o = g
		p = bg
		goto a
	}
	v = cJ
	goto G
H:
	bh = base.B2i32(0 <= v)
	if 0 <= v {
		B = c
		N = v
		aP = u
		aQ = d
		aR = bh
		goto aa
	}
	q = bh
	goto I
J:
	ak = 0
	cN = m.G1
	if cN == 2 {
		goto ar
	}
	r = c
	bi = ak
	bj = ak
as:
	cV = m.G1
	if cV == 2 {
		goto at
	}
	w = ak
au:
	c2 = m.G1
	if c2 == 0 {
		goto av
	}
	W = bi
	X = bj
aw:
	c6 = m.G1
	bk = 0
	if base.B2i32(c6 == bk)|base.B2i32(w == bk) != 0 {
		goto ax
	}
	e = W
ay:
	c9 = m.G1
	if c9 != 0 {
		goto az
	}
	x = base.B2i32(e&-3 == 0)
aA:
	da = m.G1
	if da == 0 {
		goto aB
	}
	Y = r
aC:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(w == 1) != 0 {
		goto aD
	}
aE:
	de = m.G1
	if de == 0 {
		goto aF
	}
	am = Y
aG:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(w == 2) != 0 {
		goto aH
	}
	bm = e
aI:
	an = am
	Z = bm
aJ:
	di = m.G1
	if Z != 0 {
		goto aK
	}
	bn = 1
aL:
	if bn == 0 {
		ao = an
		D = Z
		goto aM
	}
	bo = an
	bp = Z
aN:
	dj = m.G1
	if dj == 0 {
		goto aO
	}
	ao = bo
	D = bp
aM:
	dk = m.G1
	if dk == 0 {
		goto aP
	}
	ap = ao
aQ:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(w == 3) != 0 {
		goto aR
	}
aS:
	do = m.G1
	if do == 0 {
		goto aT
	}
	aq = ap
aU:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(w == 4) != 0 {
		goto aV
	}
aW:
	ds = m.G1
	if ds == 0 {
		goto aX
	}
	ar = D
c:
	dt = m.G1
	if dt == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dD = m.G1
	if dD == 1 {
		i = c
		j = v
		k = u
		l = d
		n = q
		o = g
		p = 2
		goto a
	}
	aa = br
	goto K
ar:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 12
	cR = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	cT = *(*int32)(unsafe.Add(a, uint32(al)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(al)+4))
	r = cS
	bi = cU
	bj = cT
	goto as
b:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = H
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(as))) = E
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = G
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 12
	br = 0
	goto d
at:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	w = c1
	goto au
av:
	m.StepsLeft = b - 1
	c3 = Fn5365(m)
	a = m.M
	b = m.StepsLeft
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(r)))
	W = c4
	X = c5
	goto aw
ax:
	m.StepsLeft = b - 1
	c7 = Fn6342(m, W, X, 3, 2)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		E = r
		F = W
		G = X
		H = 0
		goto b
	}
	e = c7
	goto ay
az:
	x = X
	goto aA
aB:
	if x == 0 {
		goto aZ
	}
	if e != 0 {
		bo = r
		bp = e
		goto aN
	}
	db = *(*int32)(unsafe.Add(a, _consts[44]))
	Y = db
	goto aC
aZ:
	if e&1 == 0 {
		am = r
		goto aG
	}
	an = r
	Z = e >> 1
	goto aJ
aD:
	m.StepsLeft = b - 1
	Fn5099(m, Y, 25377302, 0)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dd = m.G1
	if dd == bl {
		E = Y
		F = e
		G = x
		H = bl
		goto b
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	dg = Fn7484(m, e)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		E = am
		F = e
		G = x
		H = 2
		goto b
	}
	bm = dg
	goto aI
aK:
	bn = di
	goto aL
aO:
	ar = 0
	goto c
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	dl = base.B2i32(0 <= bq)
	if 0 <= bq {
		ar = D
		goto c
	}
	ap = dl
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn10227(m)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		E = ap
		F = D
		G = x
		H = 3
		goto b
	}
	goto aS
aT:
	dp = *(*int32)(unsafe.Add(a, _consts[42]))
	aq = dp
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5099(m, aq, 27762368, 0)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		E = aq
		F = D
		G = x
		H = 4
		goto b
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	br = ar
	goto d
L:
	bs = dE
	goto M
N:
	dG = *(*int32)(unsafe.Add(a, _consts[45]))
	bt = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	at = bt
	y = dG
	goto O
P:
	ab = 0
	dI = m.G1
	if dI == 2 {
		goto a0
	}
	au = 25379157
	ac = d
	bu = ab
	av = ab
	bv = ab
a1:
	dS = m.G1
	if dS == 2 {
		goto a2
	}
	aw = ab
a3:
	dZ = m.G1
	if dZ == 0 {
		goto a4
	}
	ay = bu
	az = bv
a5:
	d0 = m.G1
	bx = 0
	if base.B2i32(d0 == bx)|base.B2i32(aw == bx) != 0 {
		goto a6
	}
	z = ay
a7:
	d3 = m.G1
	if d3 == 0 {
		goto a8
	}
	aA = av
a9:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(aw == 1) != 0 {
		goto ba
	}
bb:
	d8 = m.G1
	if d8 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ei = m.G1
	if ei == 1 {
		i = c
		j = at
		k = y
		l = d
		n = q
		o = g
		p = 3
		goto a
	}
	A = bE
	goto Q
a0:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 20
	dM = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(I)))
	dO = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(I)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	au = dN
	ac = dR
	bu = dO
	av = dP
	bv = dQ
	goto a1
f:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bD
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(J))) = au
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = az
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 20
	bE = 0
	goto e
a2:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aw = dY
	goto a3
a4:
	bw = m.G0
	ax = bw - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ac
	ay = bw
	az = ax
	goto a5
a6:
	m.StepsLeft = b - 1
	d1 = Fn9592(m, 120)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		bB = ay
		bC = av
		bD = 0
		goto f
	}
	z = d1
	goto a7
a8:
	by = z + 16
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if d4&32 != 0 {
		goto bd
	}
	bz = by
be:
	aA = bz
	goto a9
bd:
	d5 = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = d5
	goto be
ba:
	m.StepsLeft = b - 1
	Fn9443(m, z, aA, au, ac)
	a = m.M
	b = m.StepsLeft
	bA = 1
	d7 = m.G1
	if d7 == bA {
		bB = z
		bC = aA
		bD = bA
		goto f
	}
	goto bb
bc:
	m.G0 = az + 16
	bE = z
	goto e
R:
	bF = *(*int32)(unsafe.Add(a, uint32(c+24)))
	K = bF
	L = base.B2i32(bF == 2)
	goto S
T:
	bG = ek
	goto U
V:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 4) != 0 {
		goto bf
	}
	bP = K
bg:
	aI = bP
	goto W
bf:
	aB = 0
	em = m.G1
	if em == 2 {
		goto bh
	}
	aD = A
	h = K
	bH = aB
bi:
	eu = m.G1
	if eu == 2 {
		goto bj
	}
	aE = aB
bk:
	eB = m.G1
	if eB == 0 {
		goto bl
	}
	bI = aB
	ad = bH
bm:
	eD = m.G1
	if eD == 0 {
		goto bn
	}
bo:
	eF = m.G1
	bJ = 0
	if base.B2i32(eF == bJ)|base.B2i32(aE == bJ) != 0 {
		goto bp
	}
	aG = h
bq:
	eI = m.G1
	if eI == 0 {
		goto br
	}
bs:
	ae = aG
bt:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(aE == 1) != 0 {
		goto bu
	}
	bL = ae
bv:
	eM = m.G1
	if eM == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eW = m.G1
	if eW == 1 {
		i = K
		j = A
		k = y
		l = L
		n = q
		o = g
		p = 4
		goto a
	}
	bP = bO
	goto bg
bh:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 12
	eq = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(aC)))
	es = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	et = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = er
	h = es
	bH = et
	goto bi
h:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = bN
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = ad
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 12
	bO = 0
	goto g
bj:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	aE = eA
	goto bk
bl:
	eC = m.G0
	aF = eC - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = h
	bI = base.B2i32(h == 0)
	ad = aF
	goto bm
bn:
	if bI != 0 {
		goto i
	}
	if h&3 != 0 {
		goto i
	}
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	if eE&31 == 5 {
		ae = h
		goto bt
	}
i:
	goto bo
bp:
	m.StepsLeft = b - 1
	eG = Fn7699(m, h, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		bM = h
		bN = 0
		goto h
	}
	aG = eG
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aG
	goto bs
bu:
	m.StepsLeft = b - 1
	eK = Fn9688(m, aD, ae)
	a = m.M
	b = m.StepsLeft
	bK = 1
	eL = m.G1
	if eL == bK {
		bM = ae
		bN = bK
		goto h
	}
	bL = eK
	goto bv
bw:
	m.G0 = ad + 16
	bO = bL
	goto g
X:
	eY = m.G1
	if eY == 2 {
		goto bx
	}
	af = 25253423
	aK = y
	aL = A
by:
	e6 = m.G1
	if e6 == 2 {
		goto bz
	}
	aM = 0
bA:
	fd = m.G1
	bQ = 0
	if base.B2i32(fd == bQ)|base.B2i32(aM == bQ) != 0 {
		goto bB
	}
	aN = af
bC:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(aM == 1) != 0 {
		goto bD
	}
bE:
	fi = m.G1
	if fi == 0 {
		goto bF
	}
bG:
	fs = m.G1
	if fs == 1 {
		i = aI
		j = A
		k = y
		l = L
		n = q
		o = g
		p = 5
		goto a
	}
	goto Y
bx:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 12
	e2 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	e4 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	af = e3
	aK = e4
	aL = e5
	goto by
j:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bT
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bS
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aL
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 12
	goto bG
bz:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	aM = fc
	goto bA
bB:
	m.StepsLeft = b - 1
	fe = Fn5235(m, af, aK, aL)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		bS = af
		bT = 0
		goto j
	}
	aN = fe
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn5273(m, aN)
	a = m.M
	b = m.StepsLeft
	bR = 1
	fh = m.G1
	if fh == bR {
		bS = aN
		bT = bR
		goto j
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if N == 0 {
		goto bH
	}
	fv = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if fv < 0 {
		aV = B
		aW = N
		aX = aP
		aY = aQ
		aZ = aR
		a0 = g
		goto af
	}
	aS = N
	bU = 0
bI:
	*(*int32)(unsafe.Add(a, uint32(B+56))) = aS
	bV = B + 52
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = bV
	bX = aS
	bY = bU
	goto ac
bH:
	aS = 0
	bU = -1
	goto bI
ae:
	m.G0 = aU + 16
	m.StepsLeft = b
	return aT
ag:
	a1 = 0
	fy = m.G1
	if fy == 2 {
		goto bJ
	}
	b4 = a1
	b5 = a1
bK:
	fF = m.G1
	if fF == 2 {
		goto bL
	}
	b6 = a1
bM:
	fM = m.G1
	if fM == 0 {
		goto bN
	}
	a3 = b4
	a4 = b5
bO:
	fO = m.G1
	b8 = 0
	if base.B2i32(fO == b8)|base.B2i32(b6 == b8) != 0 {
		goto bP
	}
bQ:
	fQ = m.G1
	if fQ == 0 {
		goto bR
	}
k:
	f0 = m.G1
	if f0 == 1 {
		i = aV
		j = aW
		k = aX
		l = aY
		n = aZ
		o = a0
		p = 6
		goto a
	}
	goto ah
bJ:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 8
	fC = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(b3)))
	fE = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	b4 = fE
	b5 = fD
	goto bK
bS:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = 0
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = a4
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = a3
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 8
	goto k
bL:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	b6 = fL
	goto bM
bN:
	fN = m.G0
	a2 = fN - 16
	m.G0 = a2
	m.StepsLeft = b - 1
	b7 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = b7
	a3 = b7
	a4 = a2
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn10226(m, a3)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		goto bS
	}
	goto bQ
bR:
	m.G0 = a4 + 16
	goto k
ai:
	f2 = *(*int32)(unsafe.Add(a, _consts[42]))
	a5 = f2
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5099(m, a5, 27762368, 0)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		i = a5
		j = aW
		k = aX
		l = aY
		n = aZ
		o = a0
		p = 7
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6402(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bh, bi, bj, bk, bl, x, bm, bn, bo, bp, bq, br, c, at, L int32
	var j, ab, au, bs, bt, bu, bv, bw, bx, by, g, bz, av, aw, ac, k int32
	var bA, ax, bB, bC, h, bD, N, bE, bF, ay, B, l, bG, az, O, bH int32
	var ad, bI, bJ, bK, bL, bM, aA, bN, bO, aB, aC, bP, bQ, bR, bS, bT int32
	var bU, bV, aD, bW, bX, aE, bY, ae, P, bZ, aF, af, ag, aG, b0, C int32
	var b1, b2, Q, b3, aH, ah, b4, aI, D, aJ, b5, b6, b7, b8, b9, ca int32
	var cb, cc, aK, cd, ce, cf, aL, cg, ch, ci, cj, E, ck, aM, aN, R int32
	var S, cl, T, U, F, cm, aO, aP, cn, e, V, f, y, co, aQ, ai int32
	var cp, aR, cq, cr, W, cs, ct, aS, cu, G, aT, cv, aU, aV, d, n int32
	var cw, o, cx, aW, aj, i, X, cy, cz, cA, ak, cB, aX, cC, aY, cD int32
	var p, aZ, cE, a0, a1, a2, H, I, J, K, z, cF, al, am, an, Y int32
	var ao, cG, cH, cI, cJ, cK, cL, cM, a3, cN, cO, ap, Z, cP, cQ, cR int32
	var cS, cT, cU, cV, a4, cW, cX, a5, cY, a6, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, a7, c7, c8, c9, da, db, a8, a9, ba, aq, bb, dc, ar, dd int32
	var de, df, dg, dh, di, bc, dj, dk, as, aa, dl, dm, dn, do, dp, dq int32
	var dr, bd, ds, dt, be, du, bf, dv, dw, dx, dy, dz, dA, dB, dC, bg int32
	var dD, dE, dF, dG, dH, q, r, s, t, u, v, dI, dJ, dK, dL, dM int32
	var dN, A, dO, dP, dQ int32
	_, _ = cu, cD
	w = 0
	bh = m.G1
	if bh == 2 {
		goto i
	}
	c = l0
	at = w
	L = w
	j = w
	ab = w
	au = w
j:
	bs = m.G1
	if bs == 2 {
		goto k
	}
	g = w
l:
	bz = m.G1
	if bz == 0 {
		goto m
	}
	ac = at
	k = au
n:
	bA = m.G1
	ax = 0
	if base.B2i32(bA == ax)|base.B2i32(g == ax) != 0 {
		goto o
	}
	h = ab
p:
	bD = m.G1
	if bD != 0 {
		goto q
	}
	N = base.B2i32(0 <= h)
r:
	bE = m.G1
	if bE == 0 {
		goto s
	}
	B = N
	l = L
t:
	bG = m.G1
	if bG == 0 {
		goto u
	}
	O = B
v:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	E = h
z:
	ck = m.G1
	if ck == 0 {
		goto A
	}
	aN = O
B:
	R = aN
	S = E
d:
	cl = m.G1
	if cl == 0 {
		goto C
	}
	T = R
	U = l
	F = S
e:
	cm = m.G1
	if cm == 0 {
		goto D
	}
	e = T
	V = U
	f = j
	y = F
E:
	co = m.G1
	if co == 0 {
		goto F
	}
	ai = V
G:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
	W = ai
I:
	cs = m.G1
	if cs == 0 {
		goto J
	}
	aU = e
	aV = W
K:
	d = aU
	n = aV
f:
	cw = m.G1
	if cw == 0 {
		goto L
	}
	aj = c
	i = f
	X = y
M:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
	ak = aj
O:
	cB = m.G1
	if cB == 0 {
		goto P
	}
	a0 = ak
	a1 = d
	a2 = n
Q:
	H = a0
	I = a1
	J = a2
	K = i
	z = X
b:
	cF = m.G1
	if cF == 0 {
		goto R
	}
	al = H
	am = I
	an = J
	Y = K
	ao = z
S:
	cG = m.G1
	if cG == 0 {
		goto T
	}
U:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
W:
	db = m.G1
	if db == 0 {
		goto X
	}
	a8 = al
	a9 = am
	ba = an
	aq = Y
	bb = ao
Y:
	dc = m.G1
	if dc == 0 {
		goto Z
	}
	ar = a8
aa:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(g == 6) != 0 {
		goto ab
	}
ac:
	dH = m.G1
	if dH == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 24
	bl = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	bn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	br = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = bm
	at = br
	L = bq
	j = bn
	ab = bo
	au = bp
	goto j
a:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = v
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = k
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 24
	m.StepsLeft = b
	return 0
k:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	g = by
	goto l
m:
	av = m.G0
	aw = av - 32
	m.G0 = aw
	ac = av
	k = aw
	goto n
o:
	m.StepsLeft = b - 1
	bB = Fn6329(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		q = c
		r = ac
		s = L
		t = j
		u = ab
		v = 0
		goto a
	}
	h = bB
	goto p
q:
	N = ac
	goto r
s:
	if N != 0 {
		T = N
		U = L
		F = h
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, _consts[45]))
	ay = bF - 33
	B = ay
	l = base.B2i32(15 < uint32(ay))
	goto t
u:
	if l != 0 {
		R = B
		S = h
		goto d
	}
	az = base.B2i32(int32(1)<<(uint(B)%32)&33025 == 0)
	if int32(1)<<(uint(B)%32)&33025 == 0 {
		R = az
		S = h
		goto d
	}
	O = az
	goto v
w:
	ad = 0
	bI = m.G1
	if bI == 2 {
		goto ae
	}
	aB = ad
	aC = ad
af:
	bP = m.G1
	if bP == 2 {
		goto ag
	}
	aD = ad
ah:
	bW = m.G1
	if bW == 0 {
		goto ai
	}
	ae = aB
	P = aC
aj:
	bZ = m.G1
	if bZ == 0 {
		goto ak
	}
	ah = ae
al:
	b4 = m.G1
	aI = 0
	if base.B2i32(b4 == aI)|base.B2i32(aD == aI) != 0 {
		goto am
	}
g:
	b6 = m.G1
	if b6 == 0 {
		goto an
	}
h:
	aL = 1
	cg = m.G1
	if cg == aL {
		q = c
		r = O
		s = l
		t = j
		u = h
		v = aL
		goto a
	}
	goto x
ae:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 8
	bM = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(aA)))
	bO = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = bN
	aC = bO
	goto af
ao:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aJ
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ah
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = P
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 8
	goto h
ag:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aD = bV
	goto ah
ai:
	bX = m.G0
	aE = bX - 16
	m.G0 = aE
	bY = *(*int32)(unsafe.Add(a, _consts[35]))
	ae = base.B2i32(bY == 0)
	P = aE
	goto aj
ak:
	if ae != 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, _consts[36]))
	if aF == 0 {
		goto ap
	}
	C = aF
aq:
	if C == 0 {
		Q = C
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[37]))
	if b1 != 0 {
		Q = C
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(C+328)))
	aH = b2
ar:
	ah = aH
	goto al
c:
	m.StepsLeft = b - 1
	b3 = Fn5645(m, Q)
	a = m.M
	b = m.StepsLeft
	aH = b3
	goto ar
ap:
	m.StepsLeft = b - 1
	af = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = af
	ag = 0
	if af == ag {
		Q = ag
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(af+28)))
	if aG == 0 {
		Q = ag
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	C = b0
	goto aq
am:
	D = 1
	aJ = 0
	m.StepsLeft = b - 1
	Fn5816(m, ah, D, D, D, aJ, D)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == D {
		goto ao
	}
	goto g
an:
	m.G0 = P + 16
	goto h
y:
	m.StepsLeft = b - 1
	ci = Fn6329(m, c)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		q = c
		r = O
		s = l
		t = j
		u = h
		v = 2
		goto a
	}
	E = ci
	goto z
A:
	aM = base.B2i32(0 <= E)
	if 0 <= E {
		T = aM
		U = l
		F = E
		goto e
	}
	aN = aM
	goto B
C:
	H = 28757620
	I = R
	J = l
	K = j
	z = S
	goto b
D:
	if F != 0 {
		H = c
		I = T
		J = U
		K = j
		z = F
		goto b
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	cn = *(*int32)(unsafe.Add(a, _consts[46]))
	e = cn
	V = base.B2i32(aP < aO)
	f = aP
	y = aO
	goto E
F:
	if V != 0 {
		d = e
		n = V
		goto f
	}
	aQ = base.B2i32(uint32(f) <= uint32(e))
	if uint32(f) <= uint32(e) {
		d = e
		n = aQ
		goto f
	}
	ai = aQ
	goto G
H:
	aR = 3
	m.StepsLeft = b - 1
	cq = Fn12493(m, f, aR, 0)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		q = c
		r = e
		s = ai
		t = f
		u = y
		v = aR
		goto a
	}
	W = cq
	goto I
J:
	if W == -1 {
		goto as
	}
at:
	aS = e
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = 28484344
	G = *(*int32)(unsafe.Add(a, _consts[46]))
	if G == aS {
		goto av
	}
	aT = G
aw:
	*(*int32)(unsafe.Add(a, _consts[46])) = aT
	if uint32(G) < uint32(f) {
		aS = G
		goto au
	}
	cv = *(*int32)(unsafe.Add(a, _consts[46]))
	aU = cv
	aV = G
	goto K
as:
	ct = *(*int32)(unsafe.Add(a, _consts[45]))
	if ct == 8 {
		al = c
		am = e
		an = W
		Y = f
		ao = y
		goto S
	}
	goto at
av:
	aT = f
	goto aw
L:
	o = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cx = base.B2i32(o < 0)
	if o < 0 {
		H = cx
		I = d
		J = n
		K = o
		z = y
		goto b
	}
	aW = base.B2i32(uint32(o) <= uint32(d))
	if uint32(o) <= uint32(d) {
		H = aW
		I = d
		J = n
		K = o
		z = y
		goto b
	}
	aj = aW
	i = o
	X = 0
	goto M
N:
	m.StepsLeft = b - 1
	cz = Fn12493(m, i, 3, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		q = aj
		r = d
		s = n
		t = i
		u = X
		v = 4
		goto a
	}
	ak = cz
	goto O
P:
	if ak == -1 {
		goto ax
	}
ay:
	aY = d
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = 28484344
	p = *(*int32)(unsafe.Add(a, _consts[46]))
	if p == aY {
		goto aA
	}
	aZ = p
aB:
	*(*int32)(unsafe.Add(a, _consts[46])) = aZ
	cE = base.B2i32(uint32(p) < uint32(i))
	if uint32(p) < uint32(i) {
		aY = p
		goto az
	}
	a0 = cE
	a1 = p
	a2 = p
	goto Q
ax:
	aX = *(*int32)(unsafe.Add(a, _consts[45]))
	cC = base.B2i32(aX == 8)
	if aX == 8 {
		a8 = cC
		a9 = d
		ba = n
		aq = i
		bb = X
		goto Y
	}
	goto ay
aA:
	aZ = i
	goto aB
R:
	m.G0 = k + 32
	m.StepsLeft = b
	return z
T:
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	goto U
V:
	cI = m.G1
	if cI == 2 {
		goto aC
	}
	ap = 25345960
	Z = k
aD:
	cP = m.G1
	if cP == 2 {
		goto aE
	}
	a4 = 0
aF:
	cW = m.G1
	if cW == 0 {
		goto aG
	}
aH:
	cY = m.G1
	a6 = 0
	if base.B2i32(cY == a6)|base.B2i32(a4 == a6) != 0 {
		goto aI
	}
aJ:
	c0 = m.G1
	if c0 == 0 {
		goto aK
	}
aL:
	da = m.G1
	if da == 1 {
		q = al
		r = am
		s = an
		t = Y
		u = ao
		v = 5
		goto a
	}
	goto W
aC:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 8
	cM = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(a3)))
	cO = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ap = cN
	Z = cO
	goto aD
aM:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ap
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = Z
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	goto aL
aE:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	a4 = cV
	goto aF
aG:
	cX = m.G0
	a5 = cX - 16
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = Z
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5127(m, ap, Z)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aM
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aq
	ar = k + 16
	goto aa
ab:
	de = m.G1
	if de == 2 {
		goto aN
	}
	as = 25345960
	aa = ar
aO:
	dl = m.G1
	if dl == 2 {
		goto aP
	}
	bd = 0
aQ:
	ds = m.G1
	if ds == 0 {
		goto aR
	}
aS:
	du = m.G1
	bf = 0
	if base.B2i32(du == bf)|base.B2i32(bd == bf) != 0 {
		goto aT
	}
aU:
	dw = m.G1
	if dw == 0 {
		goto aV
	}
aW:
	dG = m.G1
	if dG == 1 {
		q = ar
		r = a9
		s = ba
		t = aq
		u = bb
		v = 6
		goto a
	}
	goto ac
aN:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 8
	di = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(bc)))
	dk = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	as = dj
	aa = dk
	goto aO
aX:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = as
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = aa
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 8
	goto aW
aP:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bd = dr
	goto aQ
aR:
	dt = m.G0
	be = dt - 16
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = aa
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5127(m, as, aa)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aX
	}
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6758(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a2, a3, a4, a5, a6, f, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var z, an, ao, ap, aq, A, j, ar, x, bg, bh, bi, bj, bk, bl, bm int32
	var h, bn, bo, H, bp, bq, br, I, c, B, k, l, J, bs, as, bt int32
	var bu, K, bv, at, d, L, bw, bx, au, av, aw, ax, X, Y, Z, aa int32
	var by, ay, bz, bA, bB, bC, bD, ab, bE, bF, bG, C, ac, az, bH, bI int32
	var bJ, bK, bL, bM, bN, ad, bO, bP, N, aA, bQ, aB, aC, bR, bS, bT int32
	var bU, ae, bV, aD, bW, bX, aE, aF, bY, bZ, b0, b1, b2, b3, af, b4 int32
	var b5, b6, aG, b7, b8, ag, O, b9, ca, cb, ah, cc, aH, aI, aJ, cd int32
	var ce, aK, ai, i, aj, cf, cg, P, Q, R, S, n, ch, ci, cj, aL int32
	var ak, aM, ck, cl, D, aN, aO, E, al, cm, cn, o, T, co, cp, cq int32
	var F, cr, G, cs, ct, aP, cu, cv, cw, cx, cy, aQ, cz, cA, U, aR int32
	var cB, cC, cD, cE, cF, cG, cH, aS, cI, cJ, V, cK, aT, am, cL, cM int32
	var y, cN, aU, cO, aV, cP, cQ, cR, cS, cT, cU, aW, cV, cW, cX, aX int32
	var cY, aY, aZ, W, cZ, c0, c1, c2, a0, c3, a1, c4, p, q, r, s int32
	var t, u, v, w, c5, c6, c7, c8, c9, da, g, db, dc, dd int32
	e = 0
	a2 = m.G1
	if a2 == 2 {
		goto g
	}
	z = l0
	an = e
	ao = e
	ap = e
	aq = e
	A = e
	j = e
	ar = e
	x = e
h:
	bg = m.G1
	if bg == 2 {
		goto i
	}
	h = e
j:
	bn = m.G1
	if bn == 0 {
		goto k
	}
	I = z
	c = an
	B = ao
	k = ap
	l = aq
	J = ar
l:
	bs = m.G1
	as = 0
	if base.B2i32(bs == as)|base.B2i32(h == as) != 0 {
		goto m
	}
n:
	bu = m.G1
	if bu != 0 {
		goto o
	}
	K = base.B2i32(l <= 0)
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	d = K
	L = B
r:
	bw = m.G1
	if bw == 0 {
		goto s
	}
	Z = L
	aa = j
t:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
v:
	b8 = m.G1
	if b8 == 0 {
		goto w
	}
	ag = Z
	O = aa
x:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	ah = ag
z:
	cc = m.G1
	if cc == 0 {
		ai = d
		i = ah
		aj = O
		goto b
	}
	aH = d
	aI = ah
	aJ = O
A:
	cd = m.G1
	if cd == 0 {
		goto B
	}
	aK = aI
C:
	ai = aH
	i = aK
	aj = aJ
b:
	cf = m.G1
	if cf == 0 {
		goto D
	}
	P = ai
	Q = k
	R = l
	S = A
	n = aj
E:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
G:
	cj = m.G1
	if cj == 0 {
		goto H
	}
	ak = P
	aM = R
I:
	ck = m.G1
	if ck == 0 {
		goto J
	}
	D = S
K:
	aN = ak
	aO = Q
	E = aM
	al = x
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = m.G1
	if cm == 0 {
		goto M
	}
	o = aN
	T = aO
N:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
	F = T
P:
	cr = m.G1
	if cr != 0 {
		goto Q
	}
	G = base.B2i32(1073741823 < uint32(o))
R:
	cs = m.G1
	if G|cs != 0 {
		goto S
	}
	aZ = 1
	W = o<<(uint(aZ)%32) | aZ
T:
	cZ = m.G1
	if cZ == 0 {
		goto U
	}
V:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(h == 6) != 0 {
		goto W
	}
	a0 = W
X:
	c3 = m.G1
	if c3 == 0 {
		goto Y
	}
c:
	c4 = m.G1
	if c4 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 36
	a6 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+32))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = a7
	an = bf
	ao = be
	ap = a8
	aq = a9
	A = ba
	j = bb
	ar = bc
	x = bd
	goto h
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = w
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = v
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 36
	m.StepsLeft = b
	return 0
i:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	h = bm
	goto j
k:
	bo = m.G0
	H = bo - 32
	m.G0 = H
	bp = *(*int32)(unsafe.Add(a, uint32(z+8)))
	bq = *(*int32)(unsafe.Add(a, uint32(z+4)))
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	I = H + 28
	c = H
	B = H + 24
	k = bp
	l = bq
	J = br
	goto l
m:
	m.StepsLeft = b - 1
	Fn6676(m, J, I, B)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		p = I
		q = B
		r = k
		s = l
		t = A
		u = j
		v = x
		w = 0
		goto a
	}
	goto n
o:
	K = I
	goto p
q:
	if K != 0 {
		aH = K
		aI = B
		aJ = j
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	d = at
	L = base.B2i32(at&255 == 14)
	goto r
s:
	if L != 0 {
		ag = L
		O = j
		goto x
	}
	bx = base.B2i32(d == 0)
	if d == 0 {
		X = bx
		Y = j
		goto d
	}
	au = d & 3
	if au != 0 {
		X = au
		Y = j
		goto d
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = base.B2i32(aw&31 == 20)
	if aw&31 == 20 {
		ai = d
		i = av
		aj = ax
		goto b
	}
	X = av
	Y = ax
d:
	Z = X
	aa = Y
	goto t
u:
	ay = 0
	bz = m.G1
	if bz == 2 {
		goto aa
	}
	C = d
	ac = 20
	az = ay
ab:
	bH = m.G1
	if bH == 2 {
		goto ac
	}
	ad = ay
ad:
	bO = m.G1
	bP = m.G1
	if bP != 0 {
		goto ae
	}
	N = base.B2i32(C != 10)
af:
	if N != 0 {
		goto ag
	}
	aA = 1
ah:
	if aA != 0 {
		goto ai
	}
aj:
	bT = m.G1
	if bT == 0 {
		goto ak
	}
	ae = N
al:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(ad == 1) != 0 {
		goto am
	}
an:
	bX = m.G1
	if bX == 0 {
		goto ao
	}
ap:
	aG = 1
	b7 = m.G1
	if b7 == aG {
		p = d
		q = Z
		r = k
		s = l
		t = A
		u = aa
		v = x
		w = aG
		goto a
	}
	goto v
aa:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 12
	bD = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(ab)))
	bF = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	C = bE
	ac = bF
	az = bG
	goto ab
e:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aF
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(af))) = C
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aE
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
	goto ap
ac:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ad = bN
	goto ad
ae:
	N = az
	goto af
ag:
	aA = bO
	goto ah
ai:
	bQ = m.G1
	aB = 0
	if base.B2i32(bQ == aB)|base.B2i32(ad == aB) != 0 {
		goto aq
	}
ar:
	bS = m.G1
	if bS == 0 {
		goto as
	}
	goto aj
aq:
	aC = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, aC)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		aE = N
		aF = aC
		goto e
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	bU = Fn5143(m, C)
	a = m.M
	b = m.StepsLeft
	ae = bU
	goto al
am:
	m.StepsLeft = b - 1
	Fn5142(m, C, ae, ac)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bW = m.G1
	if bW == aD {
		aE = ae
		aF = aD
		goto e
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	ca = Fn10017(m, d)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		p = d
		q = ag
		r = k
		s = l
		t = A
		u = O
		v = x
		w = 2
		goto a
	}
	ah = ca
	goto z
B:
	ce = *(*int32)(unsafe.Add(a, _consts[47]))
	aK = ce
	goto C
D:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	P = l - 1
	Q = c + 20
	R = k + 4
	S = c + 16
	n = cg
	goto E
F:
	m.StepsLeft = b - 1
	Fn6759(m, i, n, P, R, Q, S)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		p = P
		q = i
		r = Q
		s = R
		t = S
		u = n
		v = x
		w = 3
		goto a
	}
	goto G
H:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = base.B2i32(aL == 0)
	aM = aL
	goto I
J:
	if ak != 0 {
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	D = cl
	goto K
M:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = cn
	T = c + 20
	goto N
O:
	m.StepsLeft = b - 1
	cp = Fn6757(m, D, n, i, T)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		p = o
		q = i
		r = T
		s = E
		t = D
		u = n
		v = al
		w = 4
		goto a
	}
	F = cp
	goto P
Q:
	G = al
	goto R
S:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(h == 5) != 0 {
		goto at
	}
	aY = o
au:
	W = aY
	goto T
at:
	aP = 0
	cu = m.G1
	if cu == 2 {
		goto av
	}
	U = o
	aR = aP
aw:
	cB = m.G1
	if cB == 2 {
		goto ax
	}
	aS = aP
ay:
	cI = m.G1
	if cI == 0 {
		goto az
	}
	V = aR
aA:
	cK = m.G1
	aT = 0
	if base.B2i32(cK == aT)|base.B2i32(aS == aT) != 0 {
		goto aB
	}
	y = V
aC:
	cN = m.G1
	if cN == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cY = m.G1
	if cY == 1 {
		p = o
		q = i
		r = F
		s = E
		t = D
		u = n
		v = G
		w = 5
		goto a
	}
	aY = aX
	goto au
av:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 8
	cy = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cA = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	U = cz
	aR = cA
	goto aw
aE:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = U
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = V
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	aX = 0
	goto f
ax:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aS = cH
	goto ay
az:
	cJ = *(*int32)(unsafe.Add(a, _consts[16]))
	V = cJ
	goto aA
aB:
	am = 1
	m.StepsLeft = b - 1
	cL = Fn4236(m, V, am, am)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == am {
		goto aE
	}
	y = cL
	goto aC
aD:
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if aU&16384 != 0 {
		goto aF
	}
	cO = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = U
	aV = 1
aG:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = aV
	aX = y
	goto f
aF:
	*(*int32)(unsafe.Add(a, uint32(y))) = aU&-16744449 | 32768
	aV = U
	goto aG
U:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	goto V
W:
	m.StepsLeft = b - 1
	c1 = Fn11116(m, 2, c)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		p = W
		q = i
		r = F
		s = E
		t = D
		u = n
		v = G
		w = 6
		goto a
	}
	a0 = c1
	goto X
Y:
	a1 = E - 1
	if a1 != 0 {
		aN = a0
		aO = F
		E = a1
		al = G
		goto L
	}
	goto c
Z:
	m.G0 = c + 32
	m.StepsLeft = b
	return J
}
func Fn6827(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bx, by, bz, bA, bB, f, bC, bD, bE, bF, bG, bH, bI, d, ay int32
	var az, aA, r, s, t, bJ, bK, bL, bM, bN, bO, bP, l, bQ, aB, aC int32
	var V, u, n, bR, aD, bS, v, bT, aE, bU, aF, bV, aG, aH, w, x int32
	var bW, aI, bX, bY, c, bZ, j, aJ, W, b0, b1, X, y, b2, Y, aK int32
	var Z, aL, aM, aN, aO, o, g, aP, z, p, b3, b4, b5, b6, aa, A int32
	var ab, b7, aQ, b8, B, C, b9, D, ca, cb, cc, cd, ce, E, cf, cg int32
	var ch, ci, F, aR, aS, aT, cj, ck, cl, cm, cn, co, cp, ac, cq, cr int32
	var ad, cs, k, G, ae, ct, aU, cu, cv, af, cw, cx, cy, cz, aV, cA int32
	var cB, aW, aX, cC, cD, cE, cF, cG, cH, H, cI, cJ, cK, aY, aZ, cL int32
	var I, cM, cN, a0, a1, cO, ag, ah, ai, cP, aj, cQ, cR, cS, cT, cU int32
	var ak, cV, cW, cX, al, am, a2, cY, cZ, c0, c1, c2, c3, c4, a3, c5 int32
	var a4, c6, c7, q, an, c8, a5, c9, a6, da, db, h, dc, dd, a7, J int32
	var a8, a9, ba, de, df, dg, dh, di, dj, dk, ao, dl, dm, dn, ap, do int32
	var aq, dp, ar, K, as, L, dq, dr, ds, dt, bb, bc, bd, be, bf, at int32
	var bg, bh, bi, bj, bk, du, au, bl, bm, bn, bo, bp, dv, bq, dw, dx int32
	var dy, dz, dA, br, dB, dC, av, bs, dD, dE, dF, dG, dH, dI, dJ, bt int32
	var dK, dL, N, dM, aw, ax, dN, bu, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var bv, dW, dX, dY, dZ, d0, O, P, Q, R, S, T, U, d1, d2, d3 int32
	var d4, d5, d6, i, d7, d8, d9 int32
	var bw int64
	e = 0
	bx = m.G1
	if bx == 2 {
		goto f
	}
	d = l0
	ay = e
	az = e
	aA = e
	r = e
	s = e
	t = e
g:
	bJ = m.G1
	if bJ == 2 {
		goto h
	}
	l = e
i:
	bQ = m.G1
	if bQ == 0 {
		goto j
	}
	V = ay
	u = az
	n = aA
k:
	bR = m.G1
	if bR == 0 {
		goto l
	}
	w = V
	x = u
m:
	bW = m.G1
	aI = 0
	if base.B2i32(bW == aI)|base.B2i32(l == aI) != 0 {
		goto n
	}
	c = r
o:
	bZ = m.G1
	if bZ == 0 {
		goto p
	}
	aL = w
	aM = x
	aN = n
	aO = s
	o = t
q:
	g = aL
	aP = aM
	z = aN
	p = aO
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = m.G1
	if b3 == 0 {
		goto s
	}
	A = aP
	ab = z
t:
	b7 = m.G1
	if b7 == 0 {
		goto u
	}
	B = A
	C = ab
v:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	I = p
x:
	cM = m.G1
	if cM == 0 {
		goto y
	}
	ag = B
	ah = C
	ai = I
z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	aq = ag
B:
	dp = m.G1
	if dp == 0 {
		goto C
	}
	bc = g
	bd = aq
	be = ah
	bf = o
D:
	at = bc
	bg = bd
	bh = be
	bi = c
	bj = ai
	bk = bf
E:
	du = m.G1
	if du == 0 {
		goto F
	}
	au = at
	bl = bg
	bm = bh
	bn = bi
	bo = bj
	bp = bk
G:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(l == 3) != 0 {
		goto H
	}
I:
	d0 = m.G1
	if d0 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 28
	bB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = bC
	ay = bI
	az = bH
	aA = bD
	r = bE
	s = bG
	t = bF
	goto g
a:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = U
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = S
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 28
	m.StepsLeft = b
	return 0
h:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	l = bP
	goto i
j:
	aB = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+80)))
	V = aB
	u = base.B2i32(aC == 0)
	n = aC
	goto k
l:
	if u == 0 {
		goto K
	}
	v = V
L:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(v+86))))
	if bT&128 == 0 {
		goto M
	}
	bU = *(*int32)(unsafe.Add(a, uint32(v+80)))
	aF = bU + 24
	bV = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = aF
	aH = bV
N:
	w = aH
	x = aG
	goto m
K:
	aD = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if aD != 0 {
		at = aD
		bg = u
		bh = n
		bi = r
		bj = s
		bk = t
		goto E
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	v = bS
	goto L
M:
	aE = *(*int32)(unsafe.Add(a, uint32(v+88)))
	aG = aE
	aH = aE & 8191
	goto N
n:
	m.StepsLeft = b - 1
	bX = Fn5762(m, w, 4)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		O = w
		P = x
		Q = n
		R = r
		S = s
		T = t
		U = 0
		goto a
	}
	c = bX
	goto o
p:
	j = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(j+86))))
	if W&128 == 0 {
		goto O
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j+80)))
	X = *(*int32)(unsafe.Add(a, uint32(b1+24)))
	if 1073741824 <= uint32(X) {
		au = X
		bl = x
		bm = j
		bn = c
		bo = W
		bp = aJ
		goto G
	}
	y = X
P:
	b2 = base.B2i32(y == 0)
	if y == 0 {
		Z = b2
		goto c
	}
	Y = y << 2
	aK = base.B2i32(Y == 0)
	if Y == 0 {
		Z = aK
		goto c
	}
	base.MemoryCopy(m, c, aJ, Y)
	Z = aK
c:
	aL = 0
	aM = Z
	aN = j
	aO = W
	o = d + 4
	goto q
O:
	b0 = *(*int32)(unsafe.Add(a, uint32(j+88)))
	y = b0 & 8191
	goto P
s:
	if p&128 == 0 {
		goto Q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(z+80)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+24)))
	aa = b6
R:
	A = base.B2i32(uint32(aa) <= uint32(g))
	ab = aa
	goto t
Q:
	b4 = *(*int32)(unsafe.Add(a, uint32(z+88)))
	aa = b4 & 8191
	goto R
u:
	if A != 0 {
		ag = A
		ah = ab
		ai = p
		goto z
	}
	aQ = c + g<<2
	b8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	B = b8
	C = aQ
	goto v
w:
	D = 0
	ca = m.G1
	if ca == 2 {
		goto S
	}
	F = B
	aR = D
	aS = D
	aT = D
T:
	cj = m.G1
	if cj == 2 {
		goto U
	}
	ac = D
V:
	cq = m.G1
	if cq == 0 {
		goto W
	}
	k = aR
	G = aS
	ae = aT
X:
	ct = m.G1
	aU = 0
	if base.B2i32(ct == aU)|base.B2i32(ac == aU) != 0 {
		goto Y
	}
	af = G
Z:
	cw = m.G1
	if cw == 0 {
		goto aa
	}
ab:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(ac == 1) != 0 {
		goto ac
	}
ad:
	cB = m.G1
	if cB == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aZ = 1
	cL = m.G1
	if cL == aZ {
		O = g
		P = B
		Q = C
		R = c
		S = p
		T = o
		U = aZ
		goto a
	}
	I = aY
	goto x
S:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	cg = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = cf
	aR = ci
	aS = ch
	aT = cg
	goto T
e:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aX
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ae
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	aY = 0
	goto d
U:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	ac = cp
	goto V
W:
	cr = m.G0
	ad = cr - 16
	m.G0 = ad
	cs = *(*int32)(unsafe.Add(a, _consts[48]))
	k = ad
	G = cs
	ae = ad + 12
	goto X
Y:
	m.StepsLeft = b - 1
	cu = Fn9464(m, G, F, ae)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		aW = G
		aX = 0
		goto e
	}
	af = cu
	goto Z
aa:
	if af == 0 {
		*(*int32)(unsafe.Add(a, uint32(k))) = F
		goto ab
	}
	cx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	m.G0 = k + 16
	aY = cy
	goto d
ac:
	m.StepsLeft = b - 1
	Fn5129(m, 25224675, k)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cA = m.G1
	if cA == aV {
		aW = af
		aX = aV
		goto e
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(C))) = I
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[49]))))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	a1 = a0 + 86
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	g = g + cN
	aP = a1
	z = a0
	p = cO
	goto r
A:
	aj = 0
	cQ = m.G1
	if cQ == 2 {
		goto af
	}
	al = d
	am = aj
	a2 = aj
ag:
	cY = m.G1
	if cY == 2 {
		goto ah
	}
	a3 = aj
ai:
	c5 = m.G1
	if c5 == 0 {
		goto aj
	}
	q = al
	an = a2
ak:
	c8 = m.G1
	if q != 0 {
		goto al
	}
	a5 = 1
am:
	if a5 != 0 {
		goto an
	}
	ba = q
ao:
	de = m.G1
	if de == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	do = m.G1
	if do == 1 {
		O = g
		P = ag
		Q = ah
		R = c
		S = ai
		T = o
		U = 2
		goto a
	}
	aq = ap
	goto B
af:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(ak)))
	cW = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = cV
	am = cW
	a2 = cX
	goto ag
aq:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = q
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 12
	ap = 0
	goto b
ah:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	a3 = c4
	goto ai
aj:
	a4 = al + 4
	c6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+80)))
	q = c7
	an = a4
	goto ak
al:
	a5 = c8
	goto am
an:
	c9 = m.G1
	a6 = 0
	if base.B2i32(c9 == a6)|base.B2i32(a3 == a6) != 0 {
		goto ar
	}
	h = am
as:
	dc = m.G1
	if dc == 0 {
		goto at
	}
	a9 = q
au:
	ba = a9
	goto ao
ar:
	m.StepsLeft = b - 1
	da = Fn5838(m, 24)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aq
	}
	h = da
	goto as
at:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(h))) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bw
	dd = *(*int32)(unsafe.Add(a, uint32(an)))
	a7 = dd + 80
	J = *(*int32)(unsafe.Add(a, uint32(a7)))
	if J != 0 {
		goto av
	}
	a8 = h
aw:
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	if J == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn5863(m, h, 24)
	a = m.M
	b = m.StepsLeft
	a9 = J
	goto au
av:
	a8 = J
	goto aw
ax:
	ap = h
	goto b
ap:
	ap = ba
	goto b
C:
	ar = aq + 16
	K = *(*int32)(unsafe.Add(a, uint32(ar)))
	if K != 0 {
		goto ay
	}
	as = c
az:
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if K == 0 {
		goto aA
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(L+86))))
	if dq&128 == 0 {
		goto aB
	}
	ds = *(*int32)(unsafe.Add(a, uint32(L+80)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+24)))
	bb = dt
aC:
	m.StepsLeft = b - 1
	Fn5863(m, c, bb<<2)
	a = m.M
	b = m.StepsLeft
	bc = K
	bd = ar
	be = L
	bf = as
	goto D
ay:
	as = K
	goto az
aA:
	m.StepsLeft = b
	return c
aB:
	dr = *(*int32)(unsafe.Add(a, uint32(L+88)))
	bb = dr & 8191
	goto aC
F:
	m.StepsLeft = b
	return at
H:
	bq = 0
	dw = m.G1
	if dw == 2 {
		goto aD
	}
	av = 4
	bs = bq
aE:
	dD = m.G1
	if dD == 2 {
		goto aF
	}
	bt = bq
aG:
	dK = m.G1
	if dK == 0 {
		goto aH
	}
	aw = av
	ax = bs
aI:
	dN = m.G1
	bu = 0
	if base.B2i32(dN == bu)|base.B2i32(bt == bu) != 0 {
		goto aJ
	}
aK:
	dP = m.G1
	if dP == 0 {
		goto aL
	}
aM:
	dZ = m.G1
	if dZ == 1 {
		O = au
		P = bl
		Q = bm
		R = bn
		S = bo
		T = bp
		U = 3
		goto a
	}
	goto I
aD:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 8
	dA = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(br)))
	dC = *(*int32)(unsafe.Add(a, uint32(br)+4))
	av = dB
	bs = dC
	goto aE
aN:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aw
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = ax
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	goto aM
aF:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bt = dJ
	goto aG
aH:
	dL = m.G0
	N = dL - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N))) = av
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = au
	dM = *(*int32)(unsafe.Add(a, _consts[11]))
	aw = dM
	ax = N
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5099(m, aw, 25350671, ax)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto aN
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, al, am, an, ao, ap, e, aq, ar, as, at, au, av, aw, ax, d int32
	var k, t, g, h, c, D, E, ay, az, aA, aB, aC, aD, aE, u, aF int32
	var aG, l, F, aH, aI, G, H, v, I, J, K, aJ, aK, L, aL, aM int32
	var w, N, n, i, aN, aO, O, P, aP, aQ, aR, x, Q, y, o, p int32
	var aS, R, aT, aU, j, aV, S, T, z, aW, A, U, V, W, aX, aY int32
	var X, aZ, a0, q, Y, Z, aa, a1, a2, ab, ac, B, a3, a4, a5, C int32
	var ad, ae, a6, af, a7, a8, ag, ah, ai, aj, a9, ba, bb, bc, bd, be int32
	var f, bf, bg, bh int32
	var r, ak int64
	s = 0
	al = m.G1
	if al == 2 {
		goto f
	}
	d = l0
	k = l1
	t = l2
	g = l3
	h = l4
	c = l5
	D = s
	E = s
g:
	ay = m.G1
	if ay == 2 {
		goto h
	}
	u = s
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	o = D
	p = E
k:
	aS = m.G1
	R = 0
	if base.B2i32(aS == R)|base.B2i32(u == R) != 0 {
		goto l
	}
	j = o
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	z = k
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	C = z
	ad = g
	ae = j
q:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(u == 1) != 0 {
		goto r
	}
a:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 32
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	av = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aq
	k = ax
	t = ar
	g = as
	h = at
	c = au
	D = av
	E = aw
	goto g
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = aj
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 32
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
	u = aE
	goto i
j:
	aG = m.G0
	l = aG - 16
	m.G0 = l
	if c == 0 {
		n = d
		goto c
	}
	if c&1 != 0 {
		goto u
	}
	H = c
	v = d
v:
	if c == 1 {
		n = v
		goto c
	}
	I = H
	J = v
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(J+K)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+104)))
	L = *(*int32)(unsafe.Add(a, uint32(aK+K)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(L+86))))
	if aL&32 != 0 {
		goto x
	}
	w = 0
y:
	N = I - 2
	if N != 0 {
		I = N
		J = w
		goto w
	}
	n = w
c:
	i = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(i+86))))
	if aN&32 != 0 {
		goto z
	}
A:
	r = *(*int64)(unsafe.Add(a, uint32(i+16)))
	O = base.I32_wrap_i64(r)
	ak = r & 1
	if ak == 0 {
		goto B
	}
	P = i + 17
C:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aP&64 == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ak == 0 {
		goto D
	}
	if r&16384 == 0 {
		x = 0
		goto e
	}
	x = base.I32_wrap_i64(int64(uint64(r)>>40))&255 - 1
e:
	if aQ-x == h {
		Q = 30
		goto E
	}
d:
	Q = 28
E:
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c<<(uint(y)%32) | y
	*(*int32)(unsafe.Add(a, uint32(l))) = h<<(uint(y)%32) + 5
	o = Q
	p = l
	goto k
u:
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(F+86))))
	if aH&32 != 0 {
		goto F
	}
	G = 0
G:
	H = c - 1
	v = G
	goto v
F:
	aI = *(*int32)(unsafe.Add(a, uint32(F+104)))
	G = aI
	goto G
x:
	aM = *(*int32)(unsafe.Add(a, uint32(L+104)))
	w = aM
	goto y
z:
	aO = *(*int32)(unsafe.Add(a, uint32(i+108)))
	if n != aO {
		goto d
	}
	goto A
B:
	P = O
	goto C
D:
	aR = *(*int32)(unsafe.Add(a, uint32(O+20)))
	x = aR
	goto e
l:
	m.StepsLeft = b - 1
	aT = Fn6813(m, d, t, g, o, 2, p)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		ag = k
		ah = g
		ai = o
		aj = 0
		goto b
	}
	j = aT
	goto m
n:
	S = k + 12
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = T
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	*(*int32)(unsafe.Add(a, uint32(T+4))) = j
	z = base.B2i32(c <= 0)
	goto o
p:
	if z != 0 {
		goto a
	}
	if c != 1 {
		goto H
	}
	Z = g
	aa = d
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+104)))
	ab = Z
	ac = a2
J:
	B = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(B+24)))
	a4 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3+(a4-h)<<2)))
	C = a5
	ad = ab
	ae = B
	goto q
H:
	A = c & 1
	U = c & 2147483646
	V = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 4
	aX = *(*int32)(unsafe.Add(a, uint32(V+W)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+104)))
	X = *(*int32)(unsafe.Add(a, uint32(aY+W)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(X+86))))
	if aZ&32 != 0 {
		goto L
	}
	q = 0
M:
	Y = U - 2
	if Y != 0 {
		U = Y
		V = q
		goto K
	}
	if A == 0 {
		ab = A
		ac = q
		goto J
	}
	Z = A
	aa = q
	goto I
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(X+104)))
	q = a0
	goto M
r:
	m.StepsLeft = b - 1
	Fn6826(m, d, c, C)
	a = m.M
	b = m.StepsLeft
	af = 1
	a7 = m.G1
	if a7 == af {
		ag = C
		ah = ad
		ai = ae
		aj = af
		goto b
	}
	goto a
s:
	m.G0 = p + 16
	goto t
}
func Fn6901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aD, aE, aF, aG, aH, c, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, h, F, e, U, w, ah, ai, aj, ak, G, H, I int32
	var J, aV, aW, aX, aY, aZ, a0, a1, j, a2, a3, V, al, am, a4, a5 int32
	var f, i, x, W, a6, an, a7, a8, a9, ao, ba, N, bb, bc, bd, O int32
	var be, bf, ap, bg, X, bh, bi, y, aq, bj, ar, bk, Y, bl, bm, as int32
	var P, z, A, B, C, D, bn, bo, bp, E, bq, br, Q, bs, Z, bt int32
	var at, aa, ab, au, bu, K, bv, bw, R, bx, by, av, ac, bz, aw, bA int32
	var bB, bC, bD, bE, bF, bG, ad, bH, bI, bJ, bK, bL, bM, bN, bO, ax int32
	var ay, bP, bQ, ae, bR, bS, bT, bU, bV, bW, az, bX, bY, bZ, b0, b1 int32
	var aA, b2, k, b3, b4, b5, S, T, b6, b7, b8, L, b9, af, aB, ag int32
	var aC, ca, cb, cc, cd, ce, l, n, o, p, q, r, s, t, u, v int32
	var cf, cg, ch, ci, cj, ck, d, cl, cm, cn int32
	g = 0
	aD = m.G1
	if aD == 2 {
		goto h
	}
	h = l0
	F = l1
	e = l2
	U = l3
	w = l4
	ah = g
	ai = g
	aj = g
	ak = g
	G = g
	H = g
	I = g
	J = g
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	j = g
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	f = ah
	i = ai
	x = aj
	W = ak
m:
	a6 = m.G1
	an = 0
	if base.B2i32(a6 == an)|base.B2i32(j == an) != 0 {
		goto n
	}
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	N = F
q:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(j == 2) != 0 {
		goto r
	}
	O = N
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	P = w
	z = x
	A = G
	B = H
	C = I
	D = J
u:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(j == 3) != 0 {
		goto v
	}
	E = P
w:
	bq = m.G1
	if bq == 0 {
		goto x
	}
	ac = O
y:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(j == 4) != 0 {
		goto z
	}
	k = f
A:
	b3 = m.G1
	if b3 == 0 {
		goto B
	}
	S = ac
	T = e
C:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(j == 5) != 0 {
		goto D
	}
	L = T
E:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	ag = S
	aC = E
G:
	ca = m.G1
	if ca == 0 {
		goto H
	}
I:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(j == 6) != 0 {
		goto J
	}
c:
	cd = m.G1
	if cd == 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 52
	aH = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aI
	F = aU
	e = aJ
	U = aK
	w = aL
	ah = aN
	ai = aM
	aj = aO
	ak = aP
	G = aQ
	H = aR
	I = aS
	J = aT
	goto i
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = v
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = u
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 52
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
	j = a1
	goto k
l:
	a3 = m.G0
	V = a3 - 128
	m.G0 = V
	al = 8
	am = h + al
	a4 = *(*int32)(unsafe.Add(a, uint32(am)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+32)))
	f = am
	i = V
	x = V + al
	W = a5
	goto m
n:
	m.StepsLeft = b - 1
	Fn6855(m, F, x, w)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		l = F
		n = e
		o = w
		p = f
		q = x
		r = G
		s = H
		t = I
		u = J
		v = 0
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	a9 = Fn6891(m, h)
	a = m.M
	b = m.StepsLeft
	ao = 1
	ba = m.G1
	if ba == ao {
		l = F
		n = e
		o = w
		p = f
		q = x
		r = G
		s = H
		t = I
		u = J
		v = ao
		goto a
	}
	N = a9
	goto q
r:
	m.StepsLeft = b - 1
	bc = Fn9553(m, N)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		l = N
		n = e
		o = w
		p = f
		q = x
		r = G
		s = H
		t = I
		u = J
		v = 2
		goto a
	}
	O = bc
	goto s
t:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(bf+76)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bh = *(*int32)(unsafe.Add(a, uint32(X+28)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(X+84))))
	if bi&64 != 0 {
		Y = 2
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(X+28)))
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if y == 0 {
		goto f
	}
	if y&3 != 0 {
		goto f
	}
	if aq&31 == 5 {
		Y = y
		goto e
	}
f:
	if aq&8192 != 0 {
		goto M
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y+20)))
	ar = bj
N:
	bk = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	Y = bk
e:
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+100)))
	if ap != 0 {
		goto O
	}
	as = 0
P:
	P = as
	z = bg
	A = i + 8
	B = bh
	C = Y
	D = bm
	goto u
M:
	ar = y + 12
	goto N
O:
	as = ap + 1
	goto P
v:
	m.StepsLeft = b - 1
	bo = Fn7181(m, A, O, B, C, z, h, P, 8, D)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		l = O
		n = e
		o = P
		p = f
		q = z
		r = A
		s = B
		t = C
		u = D
		v = 3
		goto a
	}
	E = bo
	goto w
x:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(i)+104)))
	if br == 1 {
		goto Q
	}
R:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	av = by + 32
	*(*int32)(unsafe.Add(a, uint32(av))) = E
	ac = av
	goto y
Q:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+96))
	bs = m.G0
	Z = bs - 16
	m.G0 = Z
	if Q == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, _consts[35]))
	if bt != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn12770(m, Q)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = Z + 16
	goto R
S:
	at = *(*int32)(unsafe.Add(a, _consts[36]))
	if at == 0 {
		goto T
	}
	K = at
U:
	if K == 0 {
		R = K
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, _consts[37]))
	if bv != 0 {
		R = K
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(K+328)))
	m.StepsLeft = b - 1
	Fn5763(m, bw, Q)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	bx = Fn5645(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, bx, Q)
	a = m.M
	b = m.StepsLeft
	goto d
T:
	m.StepsLeft = b - 1
	aa = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	ab = 0
	if aa == ab {
		R = ab
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	if au == 0 {
		R = ab
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(au+12)))
	K = bu
	goto U
z:
	aw = 0
	bA = m.G1
	if bA == 2 {
		goto V
	}
	ad = aw
W:
	bH = m.G1
	bI = m.G1
	if bI == 2 {
		goto X
	}
	ax = aw
Y:
	if base.B2i32(bH == 0)|base.B2i32(ax == 0) != 0 {
		goto Z
	}
	ae = ad
aa:
	bR = m.G1
	if bR == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b2 = m.G1
	if b2 == 1 {
		l = ac
		n = e
		o = E
		p = f
		q = z
		r = A
		s = B
		t = C
		u = D
		v = 4
		goto a
	}
	k = aA
	goto A
V:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ad = bG
	goto W
ac:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ay
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	az = 4
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + az
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = ad
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + az
	aA = 0
	goto g
X:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ax = bO
	goto Y
Z:
	ay = 0
	m.StepsLeft = b - 1
	bP = Fn5665(m, ay, 65818, 12)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto ac
	}
	ae = bP
	goto aa
ab:
	*(*int64)(unsafe.Add(a, uint32(ae+4))) = 2
	aA = ae
	goto g
B:
	b4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	S = b4
	T = b5
	goto C
D:
	m.StepsLeft = b - 1
	b7 = Fn6813(m, h, T, S, 87, 2, i)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		l = S
		n = T
		o = E
		p = k
		q = z
		r = A
		s = B
		t = C
		u = D
		v = 5
		goto a
	}
	L = b7
	goto E
F:
	af = U + 12
	aB = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = aB
	*(*int32)(unsafe.Add(a, uint32(af))) = L
	*(*int32)(unsafe.Add(a, uint32(aB+4))) = L
	ag = base.B2i32(k == 0)
	aC = af
	goto G
H:
	if ag != 0 {
		goto c
	}
	if k&3 != 0 {
		goto c
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn5669(m, h, k)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		l = ag
		n = L
		o = aC
		p = k
		q = z
		r = A
		s = B
		t = C
		u = D
		v = 6
		goto a
	}
	goto c
K:
	ce = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(ce+32))) = W
	m.G0 = i + 128
	goto L
}
func Fn7047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bZ, b0, b1, b2, b3, c, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, ar, as, A, aZ, S, T, U, V, a0, W, at, cf, cg, ch int32
	var ci, cj, ck, cl, g, cm, a1, a2, cn, E, X, F, co, a3, a4, cp int32
	var cq, cr, cs, ct, cu, cv, a5, cw, cx, cy, cz, cA, cB, cC, a6, cD int32
	var cE, Y, cF, a7, cG, cH, au, cI, cJ, cK, cL, cM, cN, a8, cO, cP int32
	var cQ, cR, cS, a9, cT, d, cU, B, cV, cW, cX, cY, cZ, G, c0, c1 int32
	var c2, c3, c4, ba, bb, bc, av, Z, c5, c6, c7, c8, c9, da, db, aa int32
	var dc, dd, bd, de, df, H, ab, ac, dg, be, dh, bf, di, dj, aw, dk int32
	var ad, dl, bg, ae, dm, dn, bh, do, I, dp, bi, bj, ax, ay, dq, dr int32
	var ds, bk, dt, bl, du, az, aA, aB, aC, dv, dw, dx, dy, dz, dA, J int32
	var dB, dC, dD, bm, bn, dE, e, dF, aD, dG, bo, bp, h, bq, br, i int32
	var bs, j, dH, bt, bu, af, K, y, dI, bv, dJ, aE, dK, dL, dM, dN int32
	var dO, aF, dP, dQ, dR, aG, bw, bx, dS, dT, dU, dV, dW, dX, dY, by int32
	var dZ, aH, d0, d1, d2, ag, aI, aJ, d3, bz, d4, d5, ah, d6, d7, d8 int32
	var d9, ea, eb, ec, ed, aK, ee, ef, eg, aL, eh, aM, ei, L, ej, N int32
	var ek, aN, el, em, en, eo, ep, bA, eq, er, bB, bC, es, et, eu, ev int32
	var ew, ex, ey, bD, ez, eA, bE, eB, ai, O, eC, eD, bF, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, eM, bG, eN, eO, eP, bH, eQ, aj, eR, ak, eS int32
	var C, eT, eU, eV, eW, eX, l, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var P, al, aO, Q, bI, bJ, bK, bL, bM, e7, e8, e9, fa, fb, fc, fd int32
	var am, fe, ff, aP, bN, fg, aQ, fh, bO, aR, aS, an, aT, aU, fi, bP int32
	var bQ, fj, fk, x, fl, fm, ao, fn, fo, bR, fp, fq, fr, fs, ft, fu int32
	var fv, aV, aW, aX, fw, fx, fy, fz, fA, fB, n, fC, fD, fE, fF, fG int32
	var bS, z, aY, fH, fI, fJ, R, fK, D, fL, ap, fM, fN, fO, fP, bT int32
	var bU, aq, fQ, fR, fS, fT, fU, fV, fW, bV, bW, bX, fX, bY, fY, o int32
	var p, q, r, s, t, u, v, w, fZ, f0, f1, f2, f3, f4, f, f5 int32
	var f6, f7 int32
	_ = fR
	k = 0
	bZ = m.G1
	if bZ == 2 {
		goto l
	}
	ar = l0
	as = l1
	A = l2
	aZ = k
	S = k
	T = k
	U = k
	V = k
	a0 = k
	W = k
	at = k
m:
	cf = m.G1
	if cf == 2 {
		goto n
	}
	g = k
o:
	cm = m.G1
	if cm == 0 {
		goto p
	}
	E = as
	X = aZ
	F = a0
q:
	co = m.G1
	a3 = 0
	if base.B2i32(co == a3)|base.B2i32(g == a3) != 0 {
		goto r
	}
	d = at
s:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	e = V
u:
	dF = m.G1
	if dF != 0 {
		goto v
	}
	aD = base.B2i32(E == 0)
w:
	dG = m.G1
	if dG == 0 {
		goto x
	}
	bo = T
	bp = W
y:
	h = E
	bq = aD
	br = S
	i = bo
	bs = U
	j = bp
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = m.G1
	if dH == 0 {
		goto A
	}
	af = bq
	K = br
	y = bs
B:
	dI = m.G1
	if y != 0 {
		goto C
	}
	bv = 1
D:
	if bv != 0 {
		goto E
	}
	L = af
F:
	ej = m.G1
	if ej != 0 {
		goto G
	}
	N = int32(uint32(L)>>8) & 127
H:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	aj = N
J:
	eR = m.G1
	if eR == 0 {
		goto K
	}
	ak = L
L:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	fG = m.G1
	if fG != 0 {
		goto O
	}
	bS = 2
P:
	z = bS
	aY = aj
Q:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	R = aY
S:
	fK = m.G1
	if fK != 0 {
		goto T
	}
	D = base.B2i32(R == 2)
U:
	fL = m.G1
	if fL == 0 {
		goto V
	}
	ap = R
W:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(g == 6) != 0 {
		goto X
	}
Y:
	fO = m.G1
	if fO == 0 {
		goto Z
	}
	bU = ap
aa:
	aq = bU
ab:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(g == 7) != 0 {
		goto ac
	}
ad:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(g == 8) != 0 {
		goto ae
	}
af:
	fV = m.G1
	if fV == 0 {
		goto ag
	}
g:
	fY = m.G1
	if fY == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 44
	b3 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = b4
	as = ce
	A = b5
	aZ = b6
	S = b7
	T = b8
	U = b9
	V = cb
	a0 = ca
	W = cc
	at = cd
	goto m
a:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = w
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = v
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 44
	m.StepsLeft = b
	return 0
n:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	g = cl
	goto o
p:
	a1 = m.G0
	a2 = a1 - 16
	m.G0 = a2
	cn = *(*int32)(unsafe.Add(a, uint32(as+24)))
	E = cn
	X = a1
	F = a2
	goto q
r:
	a4 = 0
	cp = m.G1
	if cp == 2 {
		goto ai
	}
	a5 = a4
aj:
	cw = m.G1
	if cw == 2 {
		goto ak
	}
	a6 = a4
al:
	cD = m.G1
	if cD == 0 {
		goto am
	}
	Y = a5
an:
	cF = m.G1
	a7 = 0
	if base.B2i32(cF == a7)|base.B2i32(a6 == a7) != 0 {
		goto ao
	}
	au = Y
ap:
	cI = m.G1
	if cI == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cT = m.G1
	if cT == 1 {
		o = E
		p = X
		q = S
		r = T
		s = U
		t = V
		u = W
		v = at
		w = 0
		goto a
	}
	d = a9
	goto s
ai:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	a5 = cv
	goto aj
ar:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	a8 = 4
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + a8
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = Y
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + a8
	a9 = 0
	goto h
ak:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	a6 = cC
	goto al
am:
	cE = *(*int32)(unsafe.Add(a, _consts[50]))
	Y = cE
	goto an
ao:
	m.StepsLeft = b - 1
	cG = Fn5665(m, Y, 8, 40)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto ar
	}
	au = cG
	goto ap
aq:
	*(*int64)(unsafe.Add(a, uint32(au+12))) = 2
	a9 = au
	goto h
t:
	B = 0
	cV = m.G1
	if cV == 2 {
		goto as
	}
	ba = B
	bb = B
	bc = B
	av = B
	Z = B
at:
	c5 = m.G1
	if c5 == 2 {
		goto au
	}
	aa = B
av:
	dc = m.G1
	if dc == 0 {
		goto aw
	}
	H = ba
	ab = bb
	ac = bc
ax:
	dg = m.G1
	if ab != 0 {
		goto ay
	}
	be = 1
az:
	if be != 0 {
		goto aA
	}
	ad = H
aB:
	dl = m.G1
	if dl == 0 {
		goto aC
	}
	ae = ab
aD:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(aa == 1) != 0 {
		goto aE
	}
	I = ad
aF:
	dp = m.G1
	if dp == 0 {
		goto aG
	}
	ax = ae
	ay = Z
aH:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(aa == 2) != 0 {
		goto aI
	}
	bk = av
aJ:
	dt = m.G1
	if dt == 0 {
		goto aK
	}
aL:
	bl = I
aM:
	du = m.G1
	if du == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bn = 1
	dE = m.G1
	if dE == bn {
		o = E
		p = X
		q = S
		r = T
		s = U
		t = V
		u = W
		v = d
		w = bn
		goto a
	}
	e = bm
	goto u
as:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 20
	cZ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(G)))
	c1 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ba = c0
	bb = c4
	bc = c1
	av = c3
	Z = c2
	goto at
b:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aC
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(J))) = az
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = av
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 20
	bm = 0
	goto i
au:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	aa = db
	goto av
aw:
	dd = m.G0
	bd = dd - 16
	m.G0 = bd
	de = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	df = Fn5818(m, 24)
	a = m.M
	b = m.StepsLeft
	H = de
	ab = base.B2i32(df == 0)
	ac = bd
	goto ax
ay:
	be = dg
	goto az
aA:
	dh = m.G1
	bf = 0
	if base.B2i32(dh == bf)|base.B2i32(aa == bf) != 0 {
		goto aO
	}
	aw = H
aP:
	dk = m.G1
	if dk == 0 {
		bl = aw
		goto aM
	}
	ad = aw
	goto aB
aO:
	m.StepsLeft = b - 1
	di = Fn5665(m, H, 8199, 24)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		az = H
		aA = ab
		aB = Z
		aC = 0
		goto b
	}
	aw = di
	goto aP
aC:
	m.StepsLeft = b - 1
	bg = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bg
	ae = bg
	goto aD
aE:
	m.StepsLeft = b - 1
	dn = Fn5664(m, ae, ad, 7, 24)
	a = m.M
	b = m.StepsLeft
	bh = 1
	do = m.G1
	if do == bh {
		az = ad
		aA = ae
		aB = Z
		aC = bh
		goto b
	}
	I = dn
	goto aF
aG:
	bi = I + 20
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = I + 12
	*(*int64)(unsafe.Add(a, uint32(bj))) = 0
	ax = bi
	ay = bj
	goto aH
aI:
	m.StepsLeft = b - 1
	dr = Fn5762(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		az = I
		aA = ax
		aB = ay
		aC = 2
		goto b
	}
	bk = dr
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	*(*int32)(unsafe.Add(a, uint32(ax))) = bk
	goto aL
aN:
	m.G0 = ac + 16
	bm = bl
	goto i
v:
	aD = X
	goto w
x:
	if aD != 0 {
		goto g
	}
	bo = 1
	bp = 0
	goto y
A:
	bt = *(*int32)(unsafe.Add(a, uint32(h+24)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	af = bu
	K = bt
	y = base.B2i32(bu&32512 != 25856)
	goto B
C:
	bv = dI
	goto D
E:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(g == 2) != 0 {
		goto aQ
	}
	aM = af
aR:
	ei = m.G1
	if ei == 0 {
		z = aM
		aY = K
		goto Q
	}
	L = aM
	goto F
aQ:
	aE = 0
	dK = m.G1
	if dK == 2 {
		goto aS
	}
	aG = K
	bw = aE
	bx = aE
aT:
	dS = m.G1
	if dS == 2 {
		goto aU
	}
	by = aE
aV:
	dZ = m.G1
	if dZ == 0 {
		goto aW
	}
	ag = aG
	aI = bw
	aJ = bx
aX:
	d3 = m.G1
	bz = 0
	if base.B2i32(d3 == bz)|base.B2i32(by == bz) != 0 {
		goto aY
	}
	ah = ag
aZ:
	d6 = m.G1
	if d6 == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eh = m.G1
	if eh == 1 {
		o = h
		p = af
		q = K
		r = i
		s = y
		t = e
		u = j
		v = d
		w = 2
		goto a
	}
	aM = aL
	goto aR
aS:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 12
	dO = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(aF)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	aG = dP
	bw = dR
	bx = dQ
	goto aT
a1:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ag
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aI
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	aL = 0
	goto c
aU:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	by = dY
	goto aV
aW:
	aH = *(*int32)(unsafe.Add(a, uint32(aG+24)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	ag = d2
	aI = d1
	aJ = d0
	goto aX
aY:
	m.StepsLeft = b - 1
	d4 = Fn10025(m, aJ, aI, ag)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		goto a1
	}
	ah = d4
	goto aZ
a0:
	if ah&1 == 0 {
		m.StepsLeft = b - 1
		d7 = Fn10035(m, ah)
		a = m.M
		b = m.StepsLeft
		aL = d7
		goto c
	}
	aL = ah<<8 | 14
	goto c
G:
	N = K
	goto H
I:
	aN = 0
	el = m.G1
	if el == 2 {
		goto a2
	}
	bB = aN
	bC = aN
a3:
	es = m.G1
	if es == 2 {
		goto a4
	}
	bD = aN
a5:
	ez = m.G1
	if ez == 0 {
		goto a6
	}
	ai = bB
	O = bC
a7:
	eC = m.G1
	if eC == 0 {
		goto a8
	}
a9:
	eD = m.G1
	bF = 0
	if base.B2i32(eD == bF)|base.B2i32(bD == bF) != 0 {
		goto ba
	}
bb:
	eF = m.G1
	if eF == 0 {
		goto bc
	}
bd:
	eG = m.G1
	if eG == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eQ = m.G1
	if eQ == 1 {
		o = h
		p = L
		q = N
		r = i
		s = y
		t = e
		u = j
		v = d
		w = 3
		goto a
	}
	aj = bH
	goto J
a2:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 8
	ep = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(bA)))
	er = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	bB = er
	bC = eq
	goto a3
bf:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = O
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = ai
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 8
	bH = 0
	goto j
a4:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bD = ey
	goto a5
a6:
	eA = m.G0
	bE = eA - 16
	m.G0 = bE
	m.StepsLeft = b - 1
	eB = Fn7441(m, N)
	a = m.M
	b = m.StepsLeft
	ai = eB
	O = bE
	goto a7
a8:
	if ai != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn5129(m, 25297726, O)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto bf
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.G0 = O + 16
	bH = ai
	goto j
K:
	*(*int32)(unsafe.Add(a, uint32(F))) = aj
	ak = L >> 15
	goto L
M:
	C = 0
	eT = m.G1
	if eT == 2 {
		goto bg
	}
	P = ar
	al = ak
	aO = 25353825
	Q = F
	bI = C
	bJ = C
	bK = C
	bL = C
	bM = C
bh:
	e7 = m.G1
	if e7 == 2 {
		goto bi
	}
	am = C
bj:
	fe = m.G1
	if fe == 0 {
		goto bk
	}
	aR = bI
	aS = bJ
	an = bK
	aT = bL
	aU = bM
bl:
	fi = m.G1
	bP = 0
	if base.B2i32(fi == bP)|base.B2i32(am == bP) != 0 {
		goto bm
	}
	x = Q
bn:
	fl = m.G1
	if fl == 0 {
		goto bo
	}
	ao = al
bp:
	fn = m.G1
	if fn == 0 {
		goto bq
	}
br:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(am == 1) != 0 {
		goto bs
	}
d:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(am == 2) != 0 {
		goto bt
	}
bu:
	fs = m.G1
	if fs == 0 {
		goto e
	}
bv:
	ft = m.G1
	if ft == 0 {
		goto bw
	}
e:
	fv = m.G1
	if fv == 0 {
		goto bx
	}
k:
	fF = m.G1
	if fF == 1 {
		o = h
		p = ak
		q = aj
		r = i
		s = y
		t = e
		u = j
		v = d
		w = 4
		goto a
	}
	goto N
bg:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 36
	eX = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(l)))
	eZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	e3 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	e4 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	e5 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	e6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	P = eY
	al = e6
	aO = eZ
	Q = e0
	bI = e1
	bJ = e2
	bK = e3
	bL = e4
	bM = e5
	goto bh
f:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = aX
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = aT
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = aU
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 36
	goto k
bi:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	am = fd
	goto bj
bk:
	ff = m.G0
	aP = ff - 16
	m.G0 = aP
	bN = P + 8
	fg = *(*int32)(unsafe.Add(a, uint32(bN)))
	aQ = *(*int32)(unsafe.Add(a, uint32(fg)))
	m.StepsLeft = b - 1
	fh = Fn7186(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = Q
	if aQ != 6 {
		goto by
	}
	bO = 0
bz:
	aR = aQ
	aS = aP
	an = bN
	aT = bO
	aU = fh
	goto bl
by:
	bO = aQ
	goto bz
bm:
	bQ = 0
	m.StepsLeft = b - 1
	fj = Fn5098(m, aT, aU, al, -1, bQ, aO, Q)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		aV = al
		aW = Q
		aX = bQ
		goto f
	}
	x = fj
	goto bn
bo:
	switch aR {
	case 0:
		goto bv
	default:
		goto e
	case 2:
	}
	fm = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = x
	ao = base.B2i32(x == 0)
	goto bp
bq:
	if ao != 0 {
		goto d
	}
	if x&3 != 0 {
		goto d
	}
	goto br
bs:
	m.StepsLeft = b - 1
	Fn5669(m, P, x)
	a = m.M
	b = m.StepsLeft
	bR = 1
	fp = m.G1
	if fp == bR {
		aV = ao
		aW = x
		aX = bR
		goto f
	}
	goto d
bt:
	m.StepsLeft = b - 1
	Fn5331(m, x)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		aV = ao
		aW = x
		aX = 2
		goto f
	}
	goto bu
bw:
	fu = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = 6
	goto e
bx:
	m.G0 = aS + 16
	goto k
O:
	bS = ak
	goto P
R:
	m.StepsLeft = b - 1
	fI = Fn6051(m, d, z)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		o = h
		p = z
		q = aY
		r = i
		s = y
		t = e
		u = j
		v = d
		w = 5
		goto a
	}
	R = fI
	goto S
T:
	D = y
	goto U
V:
	if D != 0 {
		aq = R
		goto ab
	}
	ap = R >> 1
	goto W
X:
	m.StepsLeft = b - 1
	Fn4043(m, e, ap, 0)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		o = h
		p = z
		q = ap
		r = i
		s = D
		t = e
		u = j
		v = d
		w = 6
		goto a
	}
	goto Y
Z:
	fP = *(*int32)(unsafe.Add(a, uint32(A)))
	bT = fP - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	bU = bT
	goto aa
ac:
	m.StepsLeft = b - 1
	fR = Fn6067(m, d, z, i)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		o = h
		p = z
		q = aq
		r = i
		s = D
		t = e
		u = j
		v = d
		w = 7
		goto a
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4043(m, e, j, 6)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		o = h
		p = z
		q = aq
		r = i
		s = D
		t = e
		u = j
		v = d
		w = 8
		goto a
	}
	goto af
ag:
	fW = *(*int32)(unsafe.Add(a, uint32(A)))
	bV = 1
	bW = fW + bV
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	bX = 32
	fX = *(*int32)(unsafe.Add(a, uint32(h+bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(fX+bX)))
	if bY != 0 {
		h = bY
		bq = bW
		br = aq
		i = i + 2
		bs = D
		j = j + bV
		goto z
	}
	goto g
ah:
	m.G0 = F + 16
	m.StepsLeft = b
	return e
}
func Fn7115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aq, ar, as, at, au, c, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, i, g, k, l, y, z, A, B, R, S, T, aG, aH, aI int32
	var aJ, aK, aL, aM, C, aN, aO, n, D, U, f, o, E, h, V, aP int32
	var p, F, aQ, W, G, H, q, X, Y, Z, aa, I, J, ab, aR, ac int32
	var r, aS, ad, s, K, t, u, aT, v, L, ae, aU, aV, w, aW, aX int32
	var N, O, x, P, aY, af, aZ, a0, d, a1, a2, ag, ah, Q, a3, a4 int32
	var ai, a5, aj, a6, a7, ak, al, am, an, ao, a8, a9, ba, bb, bc, bd int32
	var e, be, bf, bg int32
	var ap int64
	_ = aT
	j = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	i = l0
	g = l1
	k = l2
	l = l3
	y = l4
	z = l5
	A = l6
	B = l7
	R = j
	S = j
	T = j
f:
	aG = m.G1
	if aG == 2 {
		goto g
	}
	C = j
h:
	aN = m.G1
	if aN == 0 {
		goto i
	}
	O = R
	x = S
	P = T
j:
	aY = m.G1
	af = 0
	if base.B2i32(aY == af)|base.B2i32(C == af) != 0 {
		goto k
	}
	d = O
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	ai = x
n:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(C == 1) != 0 {
		goto o
	}
p:
	a7 = m.G1
	if a7 == 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 44
	au = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = av
	g = aF
	k = aw
	l = ax
	y = ay
	z = az
	A = aA
	B = aB
	R = aC
	S = aD
	T = aE
	goto f
c:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ao
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = P
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 44
	m.StepsLeft = b
	return
g:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	C = aM
	goto h
i:
	aO = m.G0
	n = aO - 16
	m.G0 = n
	D = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	U = 8
	f = *(*int32)(unsafe.Add(a, uint32(k+U)))
	o = *(*int32)(unsafe.Add(a, uint32(g+60)))
	E = *(*int32)(unsafe.Add(a, uint32(o+U)))
	h = *(*int32)(unsafe.Add(a, uint32(g+112)))
	V = E + h<<2
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(aP) <= uint32(f) {
		goto s
	}
	Z = h - 8
	if uint32(h) < uint32(Z) {
		goto t
	}
	aa = Z
u:
	I = h
	J = V - 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(I) <= uint32(aa) {
		goto a
	}
	ab = I - 1
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(f) < uint32(aR) {
		I = ab
		J = J - 4
		goto v
	}
	w = ab
b:
	*(*int32)(unsafe.Add(a, uint32(g+112))) = w
d:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if aW&16 != 0 {
		goto w
	}
	N = 0
x:
	O = N
	x = N + 44
	P = n
	goto j
a:
	ac = 8
	r = n + ac
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = *(*int32)(unsafe.Add(a, uint32(o+ac)))
	s = 0
	K = aS - 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(uint32(K-s)>>1) + s
	u = *(*int32)(unsafe.Add(a, uint32(ad+t<<2)))
	if f == u {
		goto z
	}
	aT = base.B2i32(uint32(u) < uint32(f))
	if uint32(u) < uint32(f) {
		goto A
	}
	v = s
B:
	if uint32(u) < uint32(f) {
		goto C
	}
	L = t - 1
D:
	if uint32(v) <= uint32(L) {
		s = v
		K = L
		goto y
	}
	ae = v - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae + D
	aU = *(*int32)(unsafe.Add(a, uint32(ad+ae<<2)))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f - aU
E:
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	w = aV - D
	goto b
s:
	p = h + 1
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(F) <= uint32(p) {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p<<2+E)))
	if uint32(f) < uint32(aQ) {
		goto d
	}
	W = h + 9
	if uint32(W) < uint32(F) {
		goto F
	}
	G = F
G:
	if uint32(G) <= uint32(p) {
		goto a
	}
	H = h<<2 + E + 4
	q = p
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(f) < uint32(X) {
		goto I
	}
	if X == f {
		goto J
	}
	Y = q + 1
	if G != Y {
		H = H + 4
		q = Y
		goto H
	}
	goto a
F:
	G = W
	goto G
I:
	w = q - 1
	goto b
J:
	w = q
	goto b
t:
	aa = 0
	goto u
z:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = D + t
	goto E
A:
	v = t + 1
	goto B
C:
	L = K
	goto D
w:
	aX = *(*int32)(unsafe.Add(a, uint32(i+8)))
	N = aX
	goto x
k:
	m.StepsLeft = b - 1
	aZ = Fn6814(m, x, 36)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		am = O
		an = x
		ao = 0
		goto c
	}
	d = aZ
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	a2 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ag = a2 + 68
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + 1
	ap = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = ap
	*(*int64)(unsafe.Add(a, uint32(d+16))) = ap
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ah
	Q = d + 32
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	a4 = a3 & 192
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(a4)
	ai = Q
	goto n
o:
	m.StepsLeft = b - 1
	Fn6907(m, i, g, k, l, d, y, z, A, B)
	a = m.M
	b = m.StepsLeft
	aj = 1
	a6 = m.G1
	if a6 == aj {
		am = d
		an = ai
		ao = aj
		goto c
	}
	goto p
q:
	ak = l + 12
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = al
	*(*int32)(unsafe.Add(a, uint32(ak))) = d
	*(*int32)(unsafe.Add(a, uint32(al+4))) = d
	m.G0 = P + 16
	goto r
}
func Fn7199(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aO, aP, aQ, aR, aS, c, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var g, r, Q, R, x, S, y, z, A, a2, a3, a4, a5, a6, a7, a8 int32
	var B, a9, ba, T, U, bb, h, C, f, bc, bd, V, be, W, bf, X int32
	var Y, Z, aa, n, i, s, ab, ac, D, bg, bh, bi, bj, bk, j, k int32
	var t, bl, bm, u, o, bn, ad, bo, bp, v, bq, br, bs, ae, E, F int32
	var G, bt, bu, p, af, ag, ah, ai, bv, bw, aj, H, l, ak, al, am int32
	var an, bx, q, I, by, ao, ap, aq, J, ar, as, K, at, au, bz, av int32
	var L, bA, N, O, aw, ax, ay, az, aA, bB, bC, bD, bE, bF, bG, bH int32
	var aB, bI, bJ, P, w, bK, bL, bM, bN, bO, bP, bQ, aC, bR, bS, aD int32
	var bT, aE, bU, bV, bW, bX, bY, bZ, b0, b1, aF, b2, b3, b4, aG, b5 int32
	var b6, aH, aI, aJ, aK, aL, aM, aN, b7, b8, b9, ca, cb, cc, d, cd int32
	var ce, cf int32
	var cg, ch, ci int64
	e = 0
	aO = m.G1
	if aO == 2 {
		goto c
	}
	g = l0
	r = l1
	Q = e
	R = e
	x = e
	S = e
	y = e
	z = e
	A = e
d:
	a2 = m.G1
	if a2 == 2 {
		goto e
	}
	B = e
f:
	a9 = m.G1
	if a9 == 0 {
		goto g
	}
	h = Q
	C = R
	f = S
h:
	bc = m.G1
	if bc == 0 {
		goto i
	}
	Z = h
	aa = C
	n = y
	i = z
j:
	s = Z
	ab = aa
	ac = x
	D = A
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = m.G1
	if bg == 0 {
		goto l
	}
	j = s
	k = ab
	t = ac
m:
	bl = m.G1
	if bl == 0 {
		goto n
	}
	u = t
	o = D
o:
	bn = m.G1
	ad = 0
	if base.B2i32(bn == ad)|base.B2i32(B == ad) != 0 {
		goto p
	}
	v = u
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	ae = j
s:
	E = ae
	F = v
	G = o
t:
	bt = m.G1
	if bt == 0 {
		goto u
	}
	ah = E
	ai = F
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	aj = ah
x:
	H = aj
	l = k
	ak = ai
	al = n
	am = i
	an = G
y:
	bx = m.G1
	if bx == 0 {
		goto z
	}
	O = H
	aw = l
	ax = ak
	ay = al
	az = am
	aA = an
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
C:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(B == 1) != 0 {
		goto D
	}
E:
	b6 = m.G1
	if b6 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 36
	aS = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aT
	r = a1
	Q = aU
	R = aV
	x = aW
	S = aX
	y = aY
	z = aZ
	A = a0
	goto d
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aN
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aM
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 36
	m.StepsLeft = b
	return 0
e:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	B = a8
	goto f
g:
	ba = m.G0
	T = ba - 16
	m.G0 = T
	U = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bb = int32(*(*int8)(unsafe.Add(a, uint32(U+84))))
	h = U
	C = base.B2i32(bb < 0)
	f = T
	goto h
i:
	if C == 0 {
		goto G
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(h+86))))
	if bd&128 == 0 {
		goto H
	}
	be = *(*int32)(unsafe.Add(a, uint32(h+80)))
	W = be + 24
	bf = *(*int32)(unsafe.Add(a, uint32(W)))
	X = W
	Y = bf
I:
	Z = 0
	aa = X
	n = g + 4
	i = Y
	goto j
G:
	H = h
	l = r
	ak = x
	al = y
	am = z
	an = A
	goto y
H:
	V = *(*int32)(unsafe.Add(a, uint32(h+88)))
	X = V
	Y = V & 8191
	goto I
l:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+s<<2)))
	j = bk
	k = s
	t = base.B2i32(bh&32 == 0)
	goto m
n:
	if t != 0 {
		E = j
		F = t
		G = D
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, _consts[48]))
	u = bm
	o = f + 12
	goto o
p:
	m.StepsLeft = b - 1
	bo = Fn9464(m, u, j, o)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		aH = j
		aI = k
		aJ = u
		aK = n
		aL = i
		aM = o
		aN = 0
		goto a
	}
	v = bo
	goto q
r:
	if v == 0 {
		O = j
		aw = k
		ax = v
		ay = n
		az = i
		aA = o
		goto A
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ae = bs
	goto s
u:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[49]))))
	p = k + bu
	if uint32(p) <= uint32(r) {
		goto J
	}
	ag = F
K:
	ah = p
	ai = ag
	goto v
J:
	af = base.B2i32(uint32(p) < uint32(i))
	if uint32(p) < uint32(i) {
		s = p
		ab = k
		ac = af
		D = G
		goto k
	}
	ag = af
	goto K
w:
	bw = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aj = bw
	goto x
z:
	q = *(*int32)(unsafe.Add(a, uint32(H+60)))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	switch I {
	case 0:
		N = I
		goto b
	case 1:
		goto L
	default:
	}
	by = *(*int32)(unsafe.Add(a, uint32(q+4)))
	ao = (by+I<<3+15)&-8 + q
	if l <= 53 {
		goto M
	}
	J = l - 54
	ar = ao + int32(uint32(J)>>9)*80
	as = ar + 48
	K = int32(uint32(J)>>6) & 7
	if K != 0 {
		goto N
	}
	au = 0
O:
	ci = *(*int64)(unsafe.Add(a, uint32(as+K<<3+16)))
	bz = *(*int32)(unsafe.Add(a, uint32(as)))
	av = base.I32_wrap_i64(base.I64_popcnt(ci<<(uint(base.I64_extend_i32_u(J^-1))%64))) + (bz + au)
P:
	L = av<<3 + q
Q:
	if L == 0 {
		goto R
	}
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	N = bA
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return N
L:
	L = q + 8
	goto Q
M:
	ap = 9
	aq = base.I32_div_s(l, ap)
	cg = *(*int64)(unsafe.Add(a, uint32(aq<<3+ao)))
	av = base.I32_wrap_i64(int64(uint64(cg)>>(uint(base.I64_extend_i32_u((l-aq*ap)*7))%64))) & 127
	goto P
N:
	ch = *(*int64)(unsafe.Add(a, uint32(ar+56)))
	at = 9
	au = base.I32_wrap_i64(int64(uint64(ch)>>(uint(base.I64_extend_i32_u(K*at-at))%64))) & 511
	goto O
R:
	N = 0
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	goto C
D:
	bD = m.G1
	if bD == 2 {
		goto S
	}
	P = 25224675
	w = f
T:
	bK = m.G1
	if bK == 2 {
		goto U
	}
	aC = 0
V:
	bR = m.G1
	if bR == 0 {
		goto W
	}
X:
	bT = m.G1
	aE = 0
	if base.B2i32(bT == aE)|base.B2i32(aC == aE) != 0 {
		goto Y
	}
Z:
	bV = m.G1
	if bV == 0 {
		goto aa
	}
ab:
	aG = 1
	b5 = m.G1
	if b5 == aG {
		aH = O
		aI = aw
		aJ = ax
		aK = ay
		aL = az
		aM = aA
		aN = aG
		goto a
	}
	goto E
S:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 8
	bH = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(aB)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	P = bI
	w = bJ
	goto T
ac:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = P
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = w
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 8
	goto ab
U:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aC = bQ
	goto V
W:
	bS = m.G0
	aD = bS - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = w
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5127(m, P, w)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto ac
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7548(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bN, eV, eW, eX, eY, eZ, aC, e0, e1, e2, e3, q, e, cM, bO, e4 int32
	var e5, e6, e7, e8, e9, fa, d, fb, L, fc, c, fd, cN, fe, cO, ff int32
	var fg, cP, fh, aD, fi, cQ, fj, N, cR, fk, bP, fl, fm, fn, fo, fp int32
	var bQ, fq, fr, fs, O, cS, cT, ft, fu, fv, fw, fx, fy, fz, cU, fA int32
	var cV, fB, aE, aF, fC, cW, bR, fD, fE, r, fF, bS, cX, fG, cY, cZ int32
	var fH, fI, fJ, fK, fL, fM, bT, fN, fO, fP, c0, c1, fQ, aG, fR, bU int32
	var fS, fT, fU, fV, fW, aH, fX, fY, fZ, f0, bV, aI, c2, P, f1, f2 int32
	var f3, f4, f5, f6, f7, B, f8, c3, f9, aJ, c4, s, f, c5, ga, aK int32
	var gb, c6, c7, c8, aL, gc, c9, da, gd, ge, aM, gf, gg, db, gh, bW int32
	var gi, C, Q, gj, gk, gl, R, gm, dc, dd, aN, S, de, gn, bX, df int32
	var dg, aO, aP, aQ, gp, gq, gr, aR, gs, gt, gu, dh, gv, T, U, V int32
	var W, X, gw, gx, gy, gz, gA, gB, aS, gC, gD, gE, bY, gF, bZ, gG int32
	var aT, gH, b0, t, aU, b1, gI, di, p, u, gJ, dj, b2, gK, b3, gL int32
	var gM, gN, gO, gP, b4, gQ, gR, gS, Y, dk, dl, gT, gU, gV, gW, gX int32
	var gY, gZ, dm, g0, dn, g1, aV, aW, g2, do, b5, g3, g4, v, g5, b6 int32
	var dp, g6, dq, dr, g7, g8, g9, ha, hb, hc, b7, hd, he, hf, ds, hg int32
	var b8, hh, b9, hi, ca, hj, hk, hl, hm, hn, cb, ho, hp, hq, Z, dt int32
	var du, hr, hs, ht, hu, hv, hw, hx, dv, hy, dw, hz, aX, aY, hA, dx int32
	var cc, hB, hC, w, hD, cd, dy, hE, dz, dA, hF, hG, hH, hI, hJ, hK int32
	var ce, hL, hM, hN, dB, hO, cf, hP, dC, dD, aZ, cg, dE, hQ, a0, hR int32
	var ch, hS, hT, hU, hV, hW, a1, hX, hY, hZ, h0, ci, a2, dF, aa, h1 int32
	var h2, h3, h4, h5, h6, h7, D, h8, dG, h9, a3, dH, x, g, dI, ia int32
	var a4, ib, dJ, dK, dL, a5, ic, dM, dN, id, ie, a6, ig, ih, dO, ii int32
	var cj, ij, E, ab, ik, il, im, ac, in, dP, dQ, a7, a8, dR, io, dS int32
	var ck, dT, dU, a9, ba, bb, ip, iq, ir, bc, is, it, iu, dV, iv, ad int32
	var ae, af, ag, ah, iw, ix, iy, iz, iA, iB, bd, iC, iD, iE, cl, iF int32
	var cm, iG, ai, cn, be, iH, dW, iI, iJ, iK, iL, iM, dX, iN, iO, bf int32
	var dY, iP, iQ, iR, iS, iT, iU, iV, dZ, iW, iX, bg, iY, d0, co, iZ int32
	var i0, F, i1, d1, i2, d2, i3, i4, i5, i6, i7, i8, d3, i9, ja, jb int32
	var d4, jc, bh, jd, cp, je, jf, jg, jh, ji, bi, jj, jk, jl, jm, cq int32
	var bj, d5, aj, jn, jo, jp, jq, jr, js, jt, G, ju, d6, jv, bk, d7 int32
	var y, h, d8, jw, bl, jx, d9, ea, eb, bm, jy, ec, ed, jz, jA, bn int32
	var jB, jC, ee, jD, cr, jE, H, ak, jF, jG, jH, al, jI, ef, eg, bo int32
	var bp, eh, jJ, ei, cs, ej, ek, bq, br, bs, jK, jL, jM, bt, jN, jO int32
	var jP, el, jQ, am, an, ao, ap, aq, jR, jS, jT, jU, jV, jW, bu, jX int32
	var jY, jZ, ct, j0, cu, j1, em, cv, cw, j2, cx, en, eo, ep, bv, cy int32
	var j3, cz, j4, j5, j6, j7, j8, cA, j9, ka, kb, ar, eq, er, kc, kd int32
	var ke, kf, kg, kh, ki, es, kj, et, kk, bw, bx, kl, eu, cB, km, kn int32
	var z, ko, cC, ev, kp, ew, ex, kq, kr, ks, kt, ku, kv, cD, kw, kx int32
	var ky, ey, kz, cE, kA, by, ez, eA, kB, eB, I, cF, eC, eD, kC, bz int32
	var kD, cG, kE, cH, kF, kG, kH, kI, kJ, bA, kK, kL, kM, kN, cI, bB int32
	var eE, as, kO, kP, kQ, kR, kS, kT, kU, J, kV, eF, kW, bC, eG, A int32
	var i, eH, kX, bD, kY, eI, eJ, eK, bE, kZ, eL, eM, k0, k1, bF, k2 int32
	var k3, eN, k4, cJ, k5, K, at, k6, k7, k8, au, k9, eO, eP, bG, av int32
	var eQ, la, cK, eR, eS, bH, bI, bJ, lb, lc, ld, bK, le, lf, lg, eT int32
	var lh, aw, ax, ay, az, aA, li, lj, lk, ll, lm, ln, bL, lo, lp, lq int32
	var cL, lr, eU, aB, ls, j, k, l, n, o, lt, lu, lv, lw, lx, ly int32
	var bM, lz, lA, lB int32
	bN = 0
	eV = m.G1
	if eV == 2 {
		goto t
	}
	q = l0
	e = l1
	cM = bN
	bO = bN
u:
	e4 = m.G1
	if e4 == 2 {
		goto v
	}
	d = bN
w:
	fb = m.G1
	if fb != 0 {
		goto x
	}
	L = base.B2i32(q&1 == 0)
y:
	fc = m.G1
	if fc == 0 {
		goto z
	}
	c = bO
A:
	fd = m.G1
	if c != 0 {
		goto B
	}
	cN = 1
C:
	if cN != 0 {
		goto D
	}
	aD = q
E:
	fi = m.G1
	cQ = 1
	fj = m.G1
	if fj != 0 {
		goto F
	}
	N = e & cQ
G:
	if N != 0 {
		goto H
	}
	cR = cQ
I:
	if cR != 0 {
		goto J
	}
	aT = aD
K:
	gH = m.G1
	if gH == 0 {
		goto L
	}
	t = aT
	aU = e
	b1 = N
M:
	gI = m.G1
	if gI == 0 {
		goto N
	}
	p = aU
	u = b1
O:
	gJ = m.G1
	if gJ == 0 {
		goto P
	}
	b2 = t
Q:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(d == 3) != 0 {
		goto R
	}
	b8 = b2
S:
	hh = m.G1
	if hh == 0 {
		aZ = b8
		cg = u
		goto T
	}
	b9 = b8
U:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
	cf = b9
W:
	hP = m.G1
	if hP == 0 {
		goto X
	}
	dD = u
Y:
	aZ = cf
	cg = dD
T:
	dE = 1
	hQ = m.G1
	if hQ != 0 {
		goto Z
	}
	a0 = p<<(uint(dE)%32) | dE
aa:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(d == 5) != 0 {
		goto ab
	}
	cm = aZ
ac:
	iG = m.G1
	if iG == 0 {
		goto ad
	}
	ai = cm
	cn = a0
	be = cg
ae:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(d == 6) != 0 {
		goto af
	}
	bh = cn
ag:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(d == 7) != 0 {
		goto ah
	}
	cu = ai
ai:
	j1 = m.G1
	if j1 == 0 {
		goto aj
	}
	em = cu
	cv = bh
	cw = be
ak:
	j2 = m.G1
	if j2 == 0 {
		goto al
	}
	bv = em
	cy = cv
am:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(d == 8) != 0 {
		goto an
	}
	cE = bv
ao:
	kA = m.G1
	if kA == 0 {
		goto ap
	}
	by = cE
	ez = cy
	eA = cw
aq:
	kB = m.G1
	if kB == 0 {
		goto ar
	}
	I = by
	cF = ez
	eC = eA
	eD = c
as:
	kC = m.G1
	if kC == 0 {
		goto at
	}
	cG = eC
au:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(d == 9) != 0 {
		goto av
	}
	eU = cG
aw:
	aB = eU
f:
	ls = m.G1
	if ls == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 16
	eZ = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	q = e0
	e = e3
	cM = e1
	bO = e2
	goto u
a:
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = o
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 4
	ly = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = j
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = n
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 16
	m.StepsLeft = b
	return 0
v:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	d = fa
	goto w
x:
	L = cM
	goto y
z:
	if L != 0 {
		I = q
		cF = e
		eC = L
		eD = bO
		goto as
	}
	c = q >> 1
	goto A
B:
	cN = fd
	goto C
D:
	fe = m.G1
	cO = 0
	if base.B2i32(fe == cO)|base.B2i32(d == cO) != 0 {
		goto ay
	}
	cP = q
az:
	fh = m.G1
	if fh == 0 {
		goto aA
	}
	aD = cP
	goto E
ay:
	m.StepsLeft = b - 1
	ff = Fn7704(m, e)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		j = q
		k = e
		l = L
		n = c
		o = 0
		goto a
	}
	cP = ff
	goto az
aA:
	m.StepsLeft = b
	return 1
F:
	N = L
	goto G
H:
	cR = fi
	goto I
J:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(d == 1) != 0 {
		goto aB
	}
	aG = aD
aC:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(d == 2) != 0 {
		goto aD
	}
	bZ = aG
aE:
	gG = m.G1
	if gG == 0 {
		goto aF
	}
	aT = bZ
	goto K
aB:
	bP = 0
	fl = m.G1
	if fl == 2 {
		goto aG
	}
	O = c
	cS = bP
	cT = bP
aH:
	ft = m.G1
	if ft == 2 {
		goto aI
	}
	cU = bP
aJ:
	fA = m.G1
	if fA == 0 {
		goto aK
	}
	aE = cS
	aF = cT
aL:
	fC = m.G1
	cW = 0
	if base.B2i32(fC == cW)|base.B2i32(cU == cW) != 0 {
		goto aM
	}
	r = aE
aN:
	fF = m.G1
	if fF == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c1 = 1
	fQ = m.G1
	if fQ == c1 {
		j = aD
		k = e
		l = N
		n = c
		o = c1
		goto a
	}
	aG = c0
	goto aC
aG:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 12
	fp = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(bQ)))
	fr = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	O = fq
	cS = fr
	cT = fs
	goto aH
aP:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = 0
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = O
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = aF
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 12
	c0 = 0
	goto o
aI:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	cU = fz
	goto aJ
aK:
	cV = O >> 31
	fB = *(*int32)(unsafe.Add(a, _consts[16]))
	aE = fB
	aF = cV ^ O - cV
	goto aL
aM:
	bR = 1
	m.StepsLeft = b - 1
	fD = Fn4236(m, aE, bR, bR)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == bR {
		goto aP
	}
	r = fD
	goto aN
aO:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if bS&16384 != 0 {
		goto aQ
	}
	fG = *(*int32)(unsafe.Add(a, uint32(r+16)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = aF
	cY = bS
	cZ = 1
aR:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = cZ
	if O < 0 {
		goto aS
	}
aT:
	c0 = r
	goto o
aQ:
	cX = bS&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(r))) = cX
	cY = cX
	cZ = aF
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(r))) = cY & -8193
	goto aT
aD:
	bU = 0
	fS = m.G1
	if fS == 2 {
		goto aU
	}
	bV = aG
	aI = e
	c2 = bU
	P = bU
aV:
	f1 = m.G1
	if f1 == 2 {
		goto aW
	}
	B = bU
aX:
	f8 = m.G1
	c3 = 1
	f9 = m.G1
	if f9 != 0 {
		goto aY
	}
	aJ = aI & c3
aZ:
	if aJ != 0 {
		goto a0
	}
	c4 = c3
a1:
	if c4 != 0 {
		goto a2
	}
	aN = bV
	S = aI
	de = aJ
a3:
	gn = m.G1
	if gn == 0 {
		goto a4
	}
	aO = S
	aP = de
	aQ = P
a5:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(B == 3) != 0 {
		goto a6
	}
	aR = aN
a7:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(B == 4) != 0 {
		goto a8
	}
	dh = aR
a9:
	gv = m.G1
	if gv == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gF = m.G1
	if gF == 1 {
		j = aG
		k = e
		l = N
		n = c
		o = 2
		goto a
	}
	bZ = bY
	goto aE
aU:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 16
	fW = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(aH)))
	fY = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bV = fX
	aI = f0
	c2 = fY
	P = fZ
	goto aV
b:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = X
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = T
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = W
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 16
	bY = 0
	goto g
aW:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	B = f7
	goto aX
aY:
	aJ = c2
	goto aZ
a0:
	c4 = f8
	goto a1
a2:
	s = bV
	f = aI
	c5 = aJ
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = m.G1
	if ga != 0 {
		goto bc
	}
	aK = base.B2i32(f == 0)
bd:
	gb = m.G1
	if gb == 0 {
		goto be
	}
	aL = aK
bf:
	gc = m.G1
	c9 = 0
	if base.B2i32(gc == c9)|base.B2i32(B == c9) != 0 {
		goto bg
	}
	aM = s
bh:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(B == 1) != 0 {
		goto bi
	}
	bW = aM
bj:
	gi = m.G1
	if gi == 0 {
		goto bk
	}
	C = bW
	Q = aL
h:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(B == 2) != 0 {
		goto bl
	}
	R = f
bm:
	gm = m.G1
	if gm == 0 {
		goto bn
	}
	dd = Q
bo:
	aN = C
	S = R
	de = dd
	goto a3
bc:
	aK = c5
	goto bd
be:
	if aK != 0 {
		C = s
		Q = aK
		goto h
	}
	c6 = f & 2
	if c6 != 0 {
		C = s
		Q = c6
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	c8 = base.B2i32(c7&31 != 10)
	if c7&31 != 10 {
		C = s
		Q = c8
		goto h
	}
	aL = c8
	goto bf
bg:
	da = 0
	m.StepsLeft = b - 1
	gd = Fn4337(m, s, da, f)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		T = s
		U = f
		V = aL
		W = P
		X = da
		goto b
	}
	aM = gd
	goto bh
bi:
	m.StepsLeft = b - 1
	gg = Fn4255(m, aM)
	a = m.M
	b = m.StepsLeft
	db = 1
	gh = m.G1
	if gh == db {
		T = aM
		U = f
		V = aL
		W = P
		X = db
		goto b
	}
	bW = gg
	goto bj
bk:
	bY = bW
	goto g
bl:
	m.StepsLeft = b - 1
	gk = Fn7704(m, f)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		T = C
		U = f
		V = Q
		W = P
		X = 2
		goto b
	}
	R = gk
	goto bm
bn:
	dc = base.B2i32(R&1 == 0)
	if R&1 == 0 {
		s = C
		f = R
		c5 = dc
		goto bb
	}
	dd = dc
	goto bo
a4:
	bX = 31
	df = S >> (uint(bX) % 32)
	dg = S>>1 ^ df - df
	aO = dg & bX
	aP = int32(uint32(S) >> (uint(bX) % 32))
	aQ = int32(uint32(dg) >> 5)
	goto a5
a6:
	m.StepsLeft = b - 1
	gq = Fn4330(m, aN, aP, aQ, aO)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		T = aN
		U = aO
		V = aP
		W = aQ
		X = 3
		goto b
	}
	aR = gq
	goto a7
a8:
	m.StepsLeft = b - 1
	gt = Fn4255(m, aR)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		T = aR
		U = aO
		V = aP
		W = aQ
		X = 4
		goto b
	}
	dh = gt
	goto a9
ba:
	bY = dh
	goto g
aF:
	m.StepsLeft = b
	return bZ
L:
	b0 = e >> 1
	if b0 == 0 {
		aB = aT
		goto f
	}
	t = b0
	aU = base.B2i32(0 <= b0)
	b1 = aT
	goto M
N:
	if aU != 0 {
		by = t
		ez = aU
		eA = b1
		goto aq
	}
	di = 0 - t
	p = di
	u = base.B2i32(31 < uint32(di))
	goto O
P:
	if u != 0 {
		b9 = t
		goto U
	}
	dj = base.B2i32(int32(uint32(c)>>(uint(t+31)%32)) == 0)
	if int32(uint32(c)>>(uint(t+31)%32)) == 0 {
		em = dj
		cv = p
		cw = u
		goto ak
	}
	b2 = dj
	goto Q
R:
	b3 = 0
	gL = m.G1
	if gL == 2 {
		goto bp
	}
	Y = c
	dk = b3
	dl = b3
bq:
	gT = m.G1
	if gT == 2 {
		goto br
	}
	dm = b3
bs:
	g0 = m.G1
	if g0 == 0 {
		goto bt
	}
	aV = dk
	aW = dl
bu:
	g2 = m.G1
	do = 0
	if base.B2i32(g2 == do)|base.B2i32(dm == do) != 0 {
		goto bv
	}
	v = aV
bw:
	g5 = m.G1
	if g5 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hg = m.G1
	if hg == 1 {
		j = b2
		k = p
		l = u
		n = c
		o = 3
		goto a
	}
	b8 = ds
	goto S
bp:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 12
	gP = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(b4)))
	gR = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	Y = gQ
	dk = gR
	dl = gS
	goto bq
by:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = 0
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = Y
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = aW
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 12
	ds = 0
	goto p
br:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	dm = gZ
	goto bs
bt:
	dn = Y >> 31
	g1 = *(*int32)(unsafe.Add(a, _consts[16]))
	aV = g1
	aW = dn ^ Y - dn
	goto bu
bv:
	b5 = 1
	m.StepsLeft = b - 1
	g3 = Fn4236(m, aV, b5, b5)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == b5 {
		goto by
	}
	v = g3
	goto bw
bx:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b6&16384 != 0 {
		goto bz
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = aW
	dq = b6
	dr = 1
bA:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = dr
	if Y < 0 {
		goto bB
	}
bC:
	ds = v
	goto p
bz:
	dp = b6&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(v))) = dp
	dq = dp
	dr = aW
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(v))) = dq & -8193
	goto bC
V:
	ca = 0
	hj = m.G1
	if hj == 2 {
		goto bD
	}
	Z = c
	dt = ca
	du = ca
bE:
	hr = m.G1
	if hr == 2 {
		goto bF
	}
	dv = ca
bG:
	hy = m.G1
	if hy == 0 {
		goto bH
	}
	aX = dt
	aY = du
bI:
	hA = m.G1
	dx = 0
	if base.B2i32(hA == dx)|base.B2i32(dv == dx) != 0 {
		goto bJ
	}
	w = aX
bK:
	hD = m.G1
	if hD == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hO = m.G1
	if hO == 1 {
		j = b9
		k = p
		l = u
		n = c
		o = 4
		goto a
	}
	cf = dB
	goto W
bD:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 12
	hn = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = *(*int32)(unsafe.Add(a, uint32(cb)))
	hp = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	Z = ho
	dt = hp
	du = hq
	goto bE
bM:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = 0
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = Z
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = aY
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 12
	dB = 0
	goto q
bF:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	dv = hx
	goto bG
bH:
	dw = Z >> 31
	hz = *(*int32)(unsafe.Add(a, _consts[16]))
	aX = hz
	aY = dw ^ Z - dw
	goto bI
bJ:
	cc = 1
	m.StepsLeft = b - 1
	hB = Fn4236(m, aX, cc, cc)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == cc {
		goto bM
	}
	w = hB
	goto bK
bL:
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if cd&16384 != 0 {
		goto bN
	}
	hE = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = aY
	dz = cd
	dA = 1
bO:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = dA
	if Z < 0 {
		goto bP
	}
bQ:
	dB = w
	goto q
bN:
	dy = cd&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(w))) = dy
	dz = dy
	dA = aY
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(w))) = dz & -8193
	goto bQ
X:
	dC = base.B2i32(1073741823 < uint32(p))
	if 1073741823 < uint32(p) {
		ai = cf
		cn = p
		be = dC
		goto ae
	}
	dD = dC
	goto Y
Z:
	a0 = p
	goto aa
ab:
	ch = 0
	hS = m.G1
	if hS == 2 {
		goto bR
	}
	ci = aZ
	a2 = a0
	dF = ch
	aa = ch
bS:
	h1 = m.G1
	if h1 == 2 {
		goto bT
	}
	D = ch
bU:
	h8 = m.G1
	dG = 1
	h9 = m.G1
	if h9 != 0 {
		goto bV
	}
	a3 = a2 & dG
bW:
	if a3 != 0 {
		goto bX
	}
	dH = dG
bY:
	if dH != 0 {
		goto bZ
	}
	a7 = ci
	a8 = a2
	dR = a3
b0:
	io = m.G1
	if io == 0 {
		goto b1
	}
	a9 = a8
	ba = dR
	bb = aa
b2:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(D == 3) != 0 {
		goto b3
	}
	bc = a7
b4:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(D == 4) != 0 {
		goto b5
	}
	dV = bc
b6:
	iv = m.G1
	if iv == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iF = m.G1
	if iF == 1 {
		j = aZ
		k = a0
		l = cg
		n = c
		o = 5
		goto a
	}
	cm = cl
	goto ac
bR:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 16
	hW = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(a1)))
	hY = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	ci = hX
	a2 = h0
	dF = hY
	aa = hZ
	goto bS
c:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = ah
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ad
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = ag
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 16
	cl = 0
	goto i
bT:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	D = h7
	goto bU
bV:
	a3 = dF
	goto bW
bX:
	dH = h8
	goto bY
bZ:
	x = ci
	g = a2
	dI = a3
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = m.G1
	if ia != 0 {
		goto b9
	}
	a4 = base.B2i32(g == 0)
ca:
	ib = m.G1
	if ib == 0 {
		goto cb
	}
	a5 = a4
cc:
	ic = m.G1
	dM = 0
	if base.B2i32(ic == dM)|base.B2i32(D == dM) != 0 {
		goto cd
	}
	a6 = x
ce:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(D == 1) != 0 {
		goto cf
	}
	cj = a6
cg:
	ij = m.G1
	if ij == 0 {
		goto ch
	}
	E = cj
	ab = a5
j:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(D == 2) != 0 {
		goto ci
	}
	ac = g
cj:
	in = m.G1
	if in == 0 {
		goto ck
	}
	dQ = ab
cl:
	a7 = E
	a8 = ac
	dR = dQ
	goto b0
b9:
	a4 = dI
	goto ca
cb:
	if a4 != 0 {
		E = x
		ab = a4
		goto j
	}
	dJ = g & 2
	if dJ != 0 {
		E = x
		ab = dJ
		goto j
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	dL = base.B2i32(dK&31 != 10)
	if dK&31 != 10 {
		E = x
		ab = dL
		goto j
	}
	a5 = dL
	goto cc
cd:
	dN = 1
	m.StepsLeft = b - 1
	id = Fn4337(m, x, dN, g)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == dN {
		ad = x
		ae = g
		af = a5
		ag = aa
		ah = 0
		goto c
	}
	a6 = id
	goto ce
cf:
	m.StepsLeft = b - 1
	ih = Fn4255(m, a6)
	a = m.M
	b = m.StepsLeft
	dO = 1
	ii = m.G1
	if ii == dO {
		ad = a6
		ae = g
		af = a5
		ag = aa
		ah = dO
		goto c
	}
	cj = ih
	goto cg
ch:
	cl = cj
	goto i
ci:
	m.StepsLeft = b - 1
	il = Fn7704(m, g)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		ad = E
		ae = g
		af = ab
		ag = aa
		ah = 2
		goto c
	}
	ac = il
	goto cj
ck:
	dP = base.B2i32(ac&1 == 0)
	if ac&1 == 0 {
		x = E
		g = ac
		dI = dP
		goto b8
	}
	dQ = dP
	goto cl
b1:
	dS = a8 >> 1
	ck = 31
	dT = a8 >> (uint(ck) % 32)
	dU = dS ^ dT - dT
	a9 = dU & ck
	ba = int32(uint32(dU) >> 5)
	bb = int32(uint32(dS^-1) >> (uint(ck) % 32))
	goto b2
b3:
	m.StepsLeft = b - 1
	iq = Fn4330(m, a7, bb, ba, a9)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		ad = a7
		ae = a9
		af = ba
		ag = bb
		ah = 3
		goto c
	}
	bc = iq
	goto b4
b5:
	m.StepsLeft = b - 1
	it = Fn4255(m, bc)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		ad = bc
		ae = a9
		af = ba
		ag = bb
		ah = 4
		goto c
	}
	dV = it
	goto b6
b7:
	cl = dV
	goto i
ad:
	m.StepsLeft = b
	return cm
af:
	dW = 0
	iI = m.G1
	if iI == 2 {
		goto cm
	}
	bf = 1073741824
	dY = dW
cn:
	iP = m.G1
	if iP == 2 {
		goto co
	}
	dZ = dW
cp:
	iW = m.G1
	if iW == 0 {
		goto cq
	}
	bg = dY
cr:
	iY = m.G1
	d0 = 0
	if base.B2i32(iY == d0)|base.B2i32(dZ == d0) != 0 {
		goto cs
	}
	F = bg
ct:
	i1 = m.G1
	if i1 == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jc = m.G1
	if jc == 1 {
		j = ai
		k = cn
		l = be
		n = c
		o = 6
		goto a
	}
	bh = d4
	goto ag
cm:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 8
	iM = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(dX)))
	iO = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	bf = iN
	dY = iO
	goto cn
cv:
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = 0
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 4
	i8 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bf
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = bg
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 8
	d4 = 0
	goto r
co:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	dZ = iV
	goto cp
cq:
	iX = *(*int32)(unsafe.Add(a, _consts[16]))
	bg = iX
	goto cr
cs:
	co = 1
	m.StepsLeft = b - 1
	iZ = Fn4236(m, bg, co, co)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == co {
		goto cv
	}
	F = iZ
	goto ct
cu:
	d1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if d1&16384 != 0 {
		goto cw
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(F+16)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = bf
	d2 = 1
cx:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = d2
	d4 = F
	goto r
cw:
	*(*int32)(unsafe.Add(a, uint32(F))) = d1&-16744449 | 32768
	d2 = bf
	goto cx
ah:
	cp = 0
	je = m.G1
	if je == 2 {
		goto cy
	}
	cq = ai
	bj = bh
	d5 = cp
	aj = cp
cz:
	jn = m.G1
	if jn == 2 {
		goto cA
	}
	G = cp
cB:
	ju = m.G1
	d6 = 1
	jv = m.G1
	if jv != 0 {
		goto cC
	}
	bk = bj & d6
cD:
	if bk != 0 {
		goto cE
	}
	d7 = d6
cF:
	if d7 != 0 {
		goto cG
	}
	bo = cq
	bp = bj
	eh = bk
cH:
	jJ = m.G1
	if jJ == 0 {
		goto cI
	}
	bq = bp
	br = eh
	bs = aj
cJ:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(G == 3) != 0 {
		goto cK
	}
	bt = bo
cL:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(G == 4) != 0 {
		goto cM
	}
	el = bt
cN:
	jQ = m.G1
	if jQ == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	j0 = m.G1
	if j0 == 1 {
		j = ai
		k = bh
		l = be
		n = c
		o = 7
		goto a
	}
	cu = ct
	goto ai
cy:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 16
	ji = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(ji)))
	jj = *(*int32)(unsafe.Add(a, uint32(bi)))
	jk = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	jm = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	cq = jj
	bj = jm
	d5 = jk
	aj = jl
	goto cz
d:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = aq
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 4
	jW = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = am
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = ap
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 16
	ct = 0
	goto k
cA:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 4
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	G = jt
	goto cB
cC:
	bk = d5
	goto cD
cE:
	d7 = ju
	goto cF
cG:
	y = cq
	h = bj
	d8 = bk
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = m.G1
	if jw != 0 {
		goto cQ
	}
	bl = base.B2i32(h == 0)
cR:
	jx = m.G1
	if jx == 0 {
		goto cS
	}
	bm = bl
cT:
	jy = m.G1
	ec = 0
	if base.B2i32(jy == ec)|base.B2i32(G == ec) != 0 {
		goto cU
	}
	bn = y
cV:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(G == 1) != 0 {
		goto cW
	}
	cr = bn
cX:
	jE = m.G1
	if jE == 0 {
		goto cY
	}
	H = cr
	ak = bm
l:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(G == 2) != 0 {
		goto cZ
	}
	al = h
c0:
	jI = m.G1
	if jI == 0 {
		goto c1
	}
	eg = ak
c2:
	bo = H
	bp = al
	eh = eg
	goto cH
cQ:
	bl = d8
	goto cR
cS:
	if bl != 0 {
		H = y
		ak = bl
		goto l
	}
	d9 = h & 2
	if d9 != 0 {
		H = y
		ak = d9
		goto l
	}
	ea = *(*int32)(unsafe.Add(a, uint32(h)))
	eb = base.B2i32(ea&31 != 10)
	if ea&31 != 10 {
		H = y
		ak = eb
		goto l
	}
	bm = eb
	goto cT
cU:
	ed = 1
	m.StepsLeft = b - 1
	jz = Fn4337(m, y, ed, h)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == ed {
		am = y
		an = h
		ao = bm
		ap = aj
		aq = 0
		goto d
	}
	bn = jz
	goto cV
cW:
	m.StepsLeft = b - 1
	jC = Fn4255(m, bn)
	a = m.M
	b = m.StepsLeft
	ee = 1
	jD = m.G1
	if jD == ee {
		am = bn
		an = h
		ao = bm
		ap = aj
		aq = ee
		goto d
	}
	cr = jC
	goto cX
cY:
	ct = cr
	goto k
cZ:
	m.StepsLeft = b - 1
	jG = Fn7704(m, h)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		am = H
		an = h
		ao = ak
		ap = aj
		aq = 2
		goto d
	}
	al = jG
	goto c0
c1:
	ef = base.B2i32(al&1 == 0)
	if al&1 == 0 {
		y = H
		h = al
		d8 = ef
		goto cP
	}
	eg = ef
	goto c2
cI:
	ei = bp >> 1
	cs = 31
	ej = bp >> (uint(cs) % 32)
	ek = ei ^ ej - ej
	bq = ek & cs
	br = int32(uint32(ek) >> 5)
	bs = int32(uint32(ei^-1) >> (uint(cs) % 32))
	goto cJ
cK:
	m.StepsLeft = b - 1
	jL = Fn4330(m, bo, bs, br, bq)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		am = bo
		an = bq
		ao = br
		ap = bs
		aq = 3
		goto d
	}
	bt = jL
	goto cL
cM:
	m.StepsLeft = b - 1
	jO = Fn4255(m, bt)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		am = bt
		an = bq
		ao = br
		ap = bs
		aq = 4
		goto d
	}
	el = jO
	goto cN
cO:
	ct = el
	goto k
aj:
	m.StepsLeft = b
	return cu
al:
	cx = c << (uint(cv) % 32)
	en = 0
	eo = base.B2i32(int32(int64(cx)+int64(int32(1073741824))) < en)
	if eo != en {
		bv = cx
		cy = eo
		goto am
	}
	ep = 1
	m.StepsLeft = b
	return cx<<(uint(ep)%32) | ep
an:
	cz = 0
	j4 = m.G1
	if j4 == 2 {
		goto c3
	}
	ar = bv
	eq = cz
	er = cz
c4:
	kc = m.G1
	if kc == 2 {
		goto c5
	}
	es = cz
c6:
	kj = m.G1
	if kj == 0 {
		goto c7
	}
	bw = eq
	bx = er
c8:
	kl = m.G1
	eu = 0
	if base.B2i32(kl == eu)|base.B2i32(es == eu) != 0 {
		goto c9
	}
	z = bw
da:
	ko = m.G1
	if ko == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	kz = m.G1
	if kz == 1 {
		j = bv
		k = cy
		l = cw
		n = c
		o = 8
		goto a
	}
	cE = ey
	goto ao
c3:
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 - 12
	j8 = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(j8)))
	j9 = *(*int32)(unsafe.Add(a, uint32(cA)))
	ka = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	ar = j9
	eq = ka
	er = kb
	goto c4
dc:
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = 0
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 4
	kv = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = ar
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = bx
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 12
	ey = 0
	goto s
c5:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 4
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	es = ki
	goto c6
c7:
	et = ar >> 31
	kk = *(*int32)(unsafe.Add(a, _consts[16]))
	bw = kk
	bx = et ^ ar - et
	goto c8
c9:
	cB = 1
	m.StepsLeft = b - 1
	km = Fn4236(m, bw, cB, cB)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == cB {
		goto dc
	}
	z = km
	goto da
db:
	cC = *(*int32)(unsafe.Add(a, uint32(z)))
	if cC&16384 != 0 {
		goto dd
	}
	kp = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = bx
	ew = cC
	ex = 1
de:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = ex
	if ar < 0 {
		goto df
	}
dg:
	ey = z
	goto s
dd:
	ev = cC&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(z))) = ev
	ew = ev
	ex = bx
	goto de
df:
	*(*int32)(unsafe.Add(a, uint32(z))) = ew & -8193
	goto dg
ap:
	m.StepsLeft = b
	return cE
ar:
	if !(31 <= uint32(by)) {
		eB = 1
		m.StepsLeft = b
		return c>>(uint(by)%32)<<(uint(eB)%32) | eB
	}
	m.StepsLeft = b
	return c>>31 | 1
at:
	bz = 2
	if I == 0 {
		aB = bz
		goto f
	}
	if I&2 != 0 {
		aB = bz
		goto f
	}
	kD = *(*int32)(unsafe.Add(a, uint32(I)))
	if kD&31 != 10 {
		aB = bz
		goto f
	}
	cG = bz
	goto au
av:
	cH = 0
	kF = m.G1
	if kF == 2 {
		goto dh
	}
	cI = I
	bB = cF
	eE = cH
	as = cH
di:
	kO = m.G1
	if kO == 2 {
		goto dj
	}
	J = cH
dk:
	kV = m.G1
	eF = 1
	kW = m.G1
	if kW != 0 {
		goto dl
	}
	bC = bB & eF
dm:
	if bC != 0 {
		goto dn
	}
	eG = eF
do:
	if eG != 0 {
		goto dp
	}
	bG = cI
	av = bB
	eQ = bC
dq:
	la = m.G1
	if la == 0 {
		goto dr
	}
	bH = av
	bI = eQ
	bJ = as
ds:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(J == 3) != 0 {
		goto dt
	}
	bK = bG
du:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(J == 4) != 0 {
		goto dv
	}
	eT = bK
dw:
	lh = m.G1
	if lh == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	lr = m.G1
	if lr == 1 {
		j = I
		k = cF
		l = cG
		n = eD
		o = 9
		goto a
	}
	eU = cL
	goto aw
dh:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 16
	kJ = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kK = *(*int32)(unsafe.Add(a, uint32(bA)))
	kL = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	kM = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	kN = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	cI = kK
	bB = kN
	eE = kL
	as = kM
	goto di
e:
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = aA
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 4
	ln = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aw
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = az
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 16
	cL = 0
	goto m
dj:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 4
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	J = kU
	goto dk
dl:
	bC = eE
	goto dm
dn:
	eG = kV
	goto do
dp:
	A = cI
	i = bB
	eH = bC
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = m.G1
	if kX != 0 {
		goto dz
	}
	bD = base.B2i32(i == 0)
dA:
	kY = m.G1
	if kY == 0 {
		goto dB
	}
	bE = bD
dC:
	kZ = m.G1
	eL = 0
	if base.B2i32(kZ == eL)|base.B2i32(J == eL) != 0 {
		goto dD
	}
	bF = A
dE:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(J == 1) != 0 {
		goto dF
	}
	cJ = bF
dG:
	k5 = m.G1
	if k5 == 0 {
		goto dH
	}
	K = cJ
	at = bE
n:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(J == 2) != 0 {
		goto dI
	}
	au = i
dJ:
	k9 = m.G1
	if k9 == 0 {
		goto dK
	}
	eP = at
dL:
	bG = K
	av = au
	eQ = eP
	goto dq
dz:
	bD = eH
	goto dA
dB:
	if bD != 0 {
		K = A
		at = bD
		goto n
	}
	eI = i & 2
	if eI != 0 {
		K = A
		at = eI
		goto n
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(i)))
	eK = base.B2i32(eJ&31 != 10)
	if eJ&31 != 10 {
		K = A
		at = eK
		goto n
	}
	bE = eK
	goto dC
dD:
	eM = 0
	m.StepsLeft = b - 1
	k0 = Fn4337(m, A, eM, i)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		aw = A
		ax = i
		ay = bE
		az = as
		aA = eM
		goto e
	}
	bF = k0
	goto dE
dF:
	m.StepsLeft = b - 1
	k3 = Fn4255(m, bF)
	a = m.M
	b = m.StepsLeft
	eN = 1
	k4 = m.G1
	if k4 == eN {
		aw = bF
		ax = i
		ay = bE
		az = as
		aA = eN
		goto e
	}
	cJ = k3
	goto dG
dH:
	cL = cJ
	goto m
dI:
	m.StepsLeft = b - 1
	k7 = Fn7704(m, i)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		aw = K
		ax = i
		ay = at
		az = as
		aA = 2
		goto e
	}
	au = k7
	goto dJ
dK:
	eO = base.B2i32(au&1 == 0)
	if au&1 == 0 {
		A = K
		i = au
		eH = eO
		goto dy
	}
	eP = eO
	goto dL
dr:
	cK = 31
	eR = av >> (uint(cK) % 32)
	eS = av>>1 ^ eR - eR
	bH = eS & cK
	bI = int32(uint32(av) >> (uint(cK) % 32))
	bJ = int32(uint32(eS) >> 5)
	goto ds
dt:
	m.StepsLeft = b - 1
	lc = Fn4330(m, bG, bI, bJ, bH)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		aw = bG
		ax = bH
		ay = bI
		az = bJ
		aA = 3
		goto e
	}
	bK = lc
	goto du
dv:
	m.StepsLeft = b - 1
	lf = Fn4255(m, bK)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		aw = bK
		ax = bH
		ay = bI
		az = bJ
		aA = 4
		goto e
	}
	eT = lf
	goto dw
dx:
	cL = eT
	goto m
ax:
	m.StepsLeft = b
	return aB
}
func Fn7611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bf, bg, bh, bi, bj, e, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var c, g, w, x, N, aw, ax, ay, O, bt, bu, bv, bw, bx, by, bz int32
	var j, bA, bB, az, P, d, bC, Q, bD, bE, aA, R, aB, bF, S, y int32
	var bG, aC, z, T, A, bH, aD, U, bI, bJ, bK, bL, bM, aE, bN, bO int32
	var k, aF, bP, bQ, bR, bS, bT, bU, bV, V, bW, aG, B, aH, bX, C int32
	var bY, aI, bZ, b0, W, b1, p, aJ, b2, b3, X, b4, b5, aK, b6, aL int32
	var b7, aM, aN, aO, b8, b9, ca, cb, cc, cd, aP, ce, cf, cg, Y, ch int32
	var Z, ci, aQ, aR, aS, aa, ab, ac, aT, cj, ad, ae, af, ck, cl, aU int32
	var aV, h, ag, D, l, cm, aW, ah, ai, cn, aX, aY, E, aj, ak, al int32
	var am, co, aZ, a0, cp, cq, cr, cs, ct, an, cu, cv, cw, F, ao, ap int32
	var cx, cy, cz, cA, cB, cC, cD, aq, cE, a1, cF, cG, ar, cH, a2, cI int32
	var cJ, a3, a4, cK, cL, cM, cN, cO, cP, as, cQ, cR, cS, a5, cT, cU int32
	var a6, at, i, n, G, cV, au, cW, cX, cY, H, cZ, a7, c0, c1, a8 int32
	var c2, a9, I, J, c3, c4, K, c5, c6, c7, ba, c8, bb, c9, L, da int32
	var db, dc, av, dd, bc, bd, be, de, df, q, r, s, t, u, v, dg int32
	var dh, di, dj, dk, dl, f, dm, dn, do int32
	o = 0
	bf = m.G1
	if bf == 2 {
		goto g
	}
	c = l0
	g = l1
	w = l2
	x = l3
	N = l4
	aw = o
	ax = o
	ay = o
	O = o
h:
	bt = m.G1
	if bt == 2 {
		goto i
	}
	j = o
j:
	bA = m.G1
	if bA == 0 {
		goto k
	}
	P = aw
	d = ax
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	z = P
	T = ay
	A = O
n:
	bH = m.G1
	aD = 0
	if base.B2i32(bH == aD)|base.B2i32(j == aD) != 0 {
		goto o
	}
	Z = T
p:
	ci = m.G1
	if ci == 0 {
		goto q
	}
	aR = z
	aS = A
r:
	aa = aR
	ab = Z
	ac = aS
s:
	aT = 0
	cj = m.G1
	if cj == aT {
		h = aa
		ag = ab
		D = ac
		l = aT
		goto t
	}
	ad = aa
	ae = ab
	af = ac
d:
	ck = m.G1
	if ck != 0 {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = cl
	aV = 1
v:
	h = ad
	ag = ae
	D = aU
	l = aV
t:
	cm = m.G1
	if cm == 0 {
		goto w
	}
	aX = l
	aY = g
x:
	E = aX
	aj = aY
	ak = h
	al = ag
	am = D
y:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(j == 1) != 0 {
		goto z
	}
A:
	cU = m.G1
	if cU == 0 {
		goto B
	}
	a6 = E
	at = aj
	i = ak
	n = al
	G = am
C:
	cV = m.G1
	if cV != 0 {
		goto D
	}
	au = base.B2i32(n == 2)
E:
	cW = m.G1
	if cW == 0 {
		goto F
	}
	H = au
G:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(j == 2) != 0 {
		goto H
	}
	a8 = H
I:
	c2 = m.G1
	if c2 == 0 {
		goto J
	}
	I = a8
	J = at
K:
	c3 = m.G1
	if c3 == 0 {
		goto L
	}
	K = I
M:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(j == 3) != 0 {
		goto N
	}
O:
	c7 = m.G1
	if c7 == 0 {
		goto P
	}
	ba = K
Q:
	c8 = m.G1
	if c8 == 0 {
		goto R
	}
	L = ba
S:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(j == 4) != 0 {
		goto T
	}
U:
	dc = m.G1
	if dc == 0 {
		goto V
	}
	av = L
W:
	dd = m.G1
	if dd == 0 {
		goto X
	}
	bd = av
Y:
	be = bd
Z:
	de = m.G1
	if de == 0 {
		goto aa
	}
b:
	df = m.G1
	if df == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 36
	bj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+28))
	br = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bk
	g = bs
	w = bl
	x = bm
	N = bn
	aw = bo
	ax = bp
	ay = bq
	O = br
	goto h
a:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = v
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 36
	m.StepsLeft = b
	return 0
i:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	j = bz
	goto j
k:
	bB = m.G0
	az = bB - 16
	m.G0 = az
	P = base.B2i32(c <= 0)
	d = az
	goto l
m:
	if P == 0 {
		goto ac
	}
	y = 0
	bG = base.B2i32(c < y)
	if c < y {
		E = c
		aj = g
		ak = y
		al = bG
		am = O
		goto y
	}
	aC = 2
	aa = y
	ab = aC
	ac = aC
	goto s
ad:
	z = bD
	T = Q
	A = S
	goto n
ac:
	Q = 2
	bD = *(*int32)(unsafe.Add(a, uint32(c<<(uint(Q)%32)+g-4)))
	bE = m.G0
	aA = 16
	R = bE - aA
	m.G0 = R
	m.StepsLeft = b - 1
	aB = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aB
	bF = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	m.StepsLeft = b - 1
	S = Fn10861(m, bF)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + aA
	if S != 0 {
		goto ad
	}
	ad = c
	ae = Q
	af = S
	goto d
o:
	U = 0
	bI = m.G1
	if bI == 2 {
		goto ae
	}
	k = z
	aF = U
af:
	bP = m.G1
	if bP == 2 {
		goto ag
	}
	V = U
ah:
	bW = m.G1
	if bW == 0 {
		goto ai
	}
	B = aF
	aH = U
aj:
	bX = m.G1
	if bX == 0 {
		goto ak
	}
	C = B
al:
	bY = m.G1
	aI = 0
	if base.B2i32(bY == aI)|base.B2i32(V == aI) != 0 {
		goto am
	}
	W = k
an:
	b1 = m.G1
	if b1 == 0 {
		goto ao
	}
	p = W
	aJ = C
ap:
	b2 = m.G1
	if b2 == 0 {
		goto aq
	}
	X = aJ
ar:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(V == 1) != 0 {
		goto as
	}
	aL = p
at:
	b7 = m.G1
	if b7 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ch = m.G1
	if ch == 1 {
		q = c
		r = g
		s = z
		t = T
		u = A
		v = 0
		goto a
	}
	Z = Y
	goto p
ae:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 8
	bM = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	bO = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	k = bN
	aF = bO
	goto af
e:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aO
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aM
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aN
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	Y = 0
	goto c
ag:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	V = bV
	goto ah
ai:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	B = aG
	aH = aG & 32768
	goto aj
ak:
	if aH != 0 {
		p = k
		aJ = B
		goto ap
	}
	C = int32(uint32(B)>>16) & 15
	goto al
am:
	m.StepsLeft = b - 1
	bZ = Fn6033(m, k, C)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		aM = k
		aN = C
		aO = 0
		goto e
	}
	W = bZ
	goto an
ao:
	Y = W
	goto c
aq:
	b3 = *(*int32)(unsafe.Add(a, uint32(p+28)))
	X = b3
	goto ar
as:
	m.StepsLeft = b - 1
	b5 = Fn6033(m, p, X)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b6 = m.G1
	if b6 == aK {
		aM = p
		aN = X
		aO = aK
		goto e
	}
	aL = b5
	goto at
au:
	Y = aL
	goto c
q:
	aQ = c - 1
	if aQ != 0 {
		ad = aQ
		ae = Z
		af = A
		goto d
	}
	aR = 0
	aS = 2
	goto r
u:
	aU = af
	aV = c
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(w))) = D
	if uint32(h) <= uint32(l) {
		goto av
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l<<2+g)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	ah = l + 1
	ai = aW
aw:
	cn = base.B2i32(ah == h)
	if ah == h {
		a6 = cn
		at = ai
		i = h
		n = ag
		G = D
		goto C
	}
	aX = h
	aY = ai
	goto x
av:
	*(*int32)(unsafe.Add(a, uint32(x))) = 2
	ah = l
	ai = g
	goto aw
z:
	aZ = 0
	a0 = 2
	cp = m.G1
	if cp == a0 {
		goto ax
	}
	F = E
	ao = aZ
	ap = a0
ay:
	cx = m.G1
	if cx == 2 {
		goto az
	}
	aq = aZ
aA:
	cE = m.G1
	a1 = 0
	if base.B2i32(cE == a1)|base.B2i32(aq == a1) != 0 {
		goto aB
	}
	ar = F
aC:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(aq == 1) != 0 {
		goto aD
	}
aE:
	cJ = m.G1
	if cJ == 0 {
		goto aF
	}
aG:
	a5 = 1
	cT = m.G1
	if cT == a5 {
		q = E
		r = aj
		s = ak
		t = al
		u = am
		v = a5
		goto a
	}
	goto A
ax:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 12
	ct = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(an)))
	cv = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(an)+8))
	F = cu
	ao = cv
	ap = cw
	goto ay
f:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = a4
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(as))) = a3
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ap
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
	goto aG
az:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aq = cD
	goto aA
aB:
	m.StepsLeft = b - 1
	cF = Fn10881(m, F, ao, ap)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		a3 = F
		a4 = 0
		goto f
	}
	ar = cF
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5273(m, ar)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cI = m.G1
	if cI == a2 {
		a3 = ar
		a4 = a2
		goto f
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	au = a6
	goto E
F:
	if au != 0 {
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cX
	cY = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cY
	H = d + 8
	goto G
H:
	a7 = 2
	m.StepsLeft = b - 1
	c0 = Fn4514(m, n, H, 0, a7, d)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		q = H
		r = at
		s = i
		t = n
		u = G
		v = a7
		goto a
	}
	a8 = c0
	goto I
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	I = a9
	J = base.B2i32(a9 == 10)
	goto K
L:
	if J != 0 {
		ba = I
		goto Q
	}
	if i == 0 {
		av = I
		goto W
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[11]))
	K = c4
	goto M
N:
	m.StepsLeft = b - 1
	Fn5099(m, K, 25280536, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		q = K
		r = J
		s = i
		t = n
		u = G
		v = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bb == 10 {
		goto b
	}
	if uint32(i) < 2 {
		be = bb
		goto Z
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[11]))
	L = c9
	goto S
T:
	m.StepsLeft = b - 1
	Fn5099(m, L, 25280516, 0)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		q = L
		r = J
		s = i
		t = n
		u = G
		v = 4
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bc == 10 {
		goto b
	}
	bd = bc
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(N))) = be
	goto b
ab:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
}
func Fn7867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var V, az, aA, aB, aC, aD, d, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, j, p, g, E, F, h, q, s, t, u, G, aP, aQ, aR int32
	var aS, aT, aU, aV, v, aW, W, w, aX, aY, aZ, a0, a1, H, a2, a3 int32
	var a4, x, k, X, a5, a6, a7, a8, a9, ba, bb, I, bc, Y, Z, J int32
	var aa, bd, ab, y, be, z, K, n, ac, bf, A, ad, ae, bg, af, ag int32
	var l, bh, bi, B, L, bj, ah, bk, o, i, bl, N, bm, ai, bn, aj int32
	var ak, al, bo, bp, bq, br, bs, bt, O, bu, bv, bw, bx, by, r, bz int32
	var bA, bB, am, bC, C, bD, bE, an, bF, e, bG, P, ao, bH, bI, ap int32
	var aq, ar, Q, as, at, bJ, bK, D, bL, bM, bN, b, bO, au, av, bP int32
	var bQ, aw, bR, R, S, T, U, bS, bT, bU, bV, bW, bX, f, bY, bZ int32
	var b0 int32
	var b1, b2, ax, b3, b4, ay, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	V = 0
	az = m.G1
	if az == 2 {
		goto e
	}
	j = l0
	p = l1
	g = l2
	E = l3
	F = l4
	h = l5
	q = l6
	s = l7
	t = l8
	u = l9
	G = V
f:
	aP = m.G1
	if aP == 2 {
		goto g
	}
	v = V
h:
	aW = m.G1
	W = 0
	if base.B2i32(aW == W)|base.B2i32(v == W) != 0 {
		goto i
	}
j:
	by = m.G1
	if by != 0 {
		goto k
	}
	r = base.B2i32(g == 0)
l:
	bz = m.G1
	if bz == 0 {
		goto m
	}
	C = g
n:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(v == 1) != 0 {
		goto o
	}
	e = C
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	aq = h
	ar = r
r:
	Q = e
	as = aq
	at = ar
s:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
	D = as
u:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(v == 2) != 0 {
		goto v
	}
	b = D
w:
	bO = m.G1
	if bO == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 44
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
	aN = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = aE
	p = aO
	g = aF
	E = aG
	F = aH
	h = aI
	q = aJ
	s = aK
	t = aL
	u = aM
	G = aN
	goto f
c:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = U
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = T
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 44
	m.StepsLeft = c
	return 0
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	v = aV
	goto h
i:
	w = 0
	aX = m.G1
	if aX == 2 {
		goto y
	}
	x = j
	k = g
	X = w
z:
	a5 = m.G1
	if a5 == 2 {
		goto A
	}
	I = w
B:
	bc = m.G1
	if bc == 0 {
		goto C
	}
	Z = w
	J = X
	aa = w
D:
	bd = m.G1
	if bd == 0 {
		goto E
	}
	B = k
	L = J
F:
	bj = m.G1
	ah = 0
	if base.B2i32(bj == ah)|base.B2i32(I == ah) != 0 {
		goto G
	}
H:
	o = B
	i = L
a:
	bl = m.G1
	if bl == 0 {
		goto I
	}
	N = o
J:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(I == 1) != 0 {
		goto K
	}
b:
	bx = m.G1
	if bx == 1 {
		R = g
		S = h
		T = G
		U = 0
		goto c
	}
	goto j
y:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	x = a2
	k = a3
	X = a4
	goto z
d:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = al
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(O))) = x
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ak
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 12
	goto b
A:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	I = bb
	goto B
C:
	if k == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = Y
	J = 0
	aa = base.B2i32(Y&32512 == 20224)
	goto D
E:
	if aa != 0 {
		goto L
	}
	z = k
	K = Z
	n = J
M:
	switch int32(uint32(K)>>8)&127 - 76 {
	case 0:
		goto N
	case 1:
		goto O
	default:
		A = z
		ad = K
	}
P:
	if ad&32512 != 11008 {
		o = A
		i = n
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+32)))
	if ae != 0 {
		goto Q
	}
	af = A
R:
	ag = af + 24
S:
	l = *(*int32)(unsafe.Add(a, uint32(ag)))
	if l == 0 {
		o = l
		i = n
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if bh&32512 != 11520 {
		o = l
		i = n
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if bi != 0 {
		o = l
		i = n
		goto a
	}
	B = l + 4
	L = n
	goto F
L:
	ab = *(*int32)(unsafe.Add(a, uint32(k+28)))
	y = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if y == 0 {
		o = y
		i = ab
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	z = y
	K = be
	n = ab
	goto M
N:
	ac = *(*int32)(unsafe.Add(a, uint32(z+28)))
	bf = *(*int32)(unsafe.Add(a, uint32(ac)))
	A = ac
	ad = bf
	goto P
O:
	ag = z + 28
	goto S
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	af = bg
	goto R
G:
	m.StepsLeft = c - 1
	Fn7851(m, x, B, 25180137)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		aj = B
		ak = L
		al = 0
		goto d
	}
	goto H
I:
	if i == 0 {
		goto b
	}
	N = i + 4
	goto J
K:
	m.StepsLeft = c - 1
	Fn7851(m, x, N, 25180101)
	a = m.M
	c = m.StepsLeft
	ai = 1
	bn = m.G1
	if bn == ai {
		aj = N
		ak = i
		al = ai
		goto d
	}
	goto b
k:
	r = G
	goto l
m:
	if r != 0 {
		bC = *(*int32)(unsafe.Add(a, uint32(j+204)))
		C = bC
		goto n
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(g+12))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g+4))) = b2
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	am = bA&32767 | bB<<15
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	Q = g
	as = am
	at = r
	goto s
o:
	m.StepsLeft = c - 1
	bE = Fn7443(m, C, 44, 24, 4)
	a = m.M
	c = m.StepsLeft
	an = 1
	bF = m.G1
	if bF == an {
		R = C
		S = h
		T = r
		U = an
		goto c
	}
	e = bE
	goto p
q:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = ax
	*(*int64)(unsafe.Add(a, uint32(e+12))) = ax
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 11264
	b3 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e+12))) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e+4))) = b4
	P = j + 208
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ao
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = bH&32767 | bI<<15
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	aq = ap
	ar = P
	goto r
t:
	bK = *(*int32)(unsafe.Add(a, uint32(j+204)))
	D = bK
	goto u
v:
	m.StepsLeft = c - 1
	bM = Fn7443(m, D, 31, 104, 4)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		R = Q
		S = D
		T = at
		U = 2
		goto c
	}
	b = bM
	goto w
x:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ay
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ay
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 7936
	b5 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = b6
	au = j + 208
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(b+36))) = F
	*(*int32)(unsafe.Add(a, uint32(b+32))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+28))) = E
	*(*int32)(unsafe.Add(a, uint32(b+24))) = p
	*(*int32)(unsafe.Add(a, uint32(b+20))) = av
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	b7 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b+48))) = b7
	b8 = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = b8
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = bQ & 32767
	*(*int32)(unsafe.Add(a, uint32(b))) = aw | bP<<15
	b9 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b+56))) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b+72))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b+80))) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b+88))) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b+96))) = ce
	if p != 0 {
		goto T
	}
U:
	m.StepsLeft = c
	return b
T:
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bR&-32768 | aw
	goto U
}
func Fn7934(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, E, F, G, H, I, J, K, h, L, N, O, P, Q, R, S int32
	var n, T, o, p, U, q, r, V, s, d, W, t, e, X, Y, Z int32
	var aa, ab, i, ac, ad, ae, f, u, v, af, ag, ah, ai, aj, ak, al int32
	var w, am, an, x, y, ao, j, c, z, ap, aq, k, ar, A, as, at int32
	var au, av, aw, ax, ay, az, aA, l, aB, aC, aD, B, aE, C, aF, aG int32
	var aH, aI, aJ, aK, D, aL, aM, aN, aO, aP int32
	g = 0
	E = m.G1
	if E == 2 {
		goto b
	}
	h = l0
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	n = g
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	d = h
g:
	W = m.G1
	t = 0
	if base.B2i32(W == t)|base.B2i32(n == t) != 0 {
		goto h
	}
	C = d
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	h = K
	goto c
k:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + D
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = d
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + D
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
	n = S
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(h+128)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 2 <= uint32(p) {
		goto l
	}
	q = g
m:
	r = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if 2 <= uint32(r) {
		goto n
	}
	s = g
o:
	d = q + s
	goto g
l:
	U = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = U
	goto m
n:
	V = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = V
	goto o
h:
	e = 0
	X = m.G1
	if X == 2 {
		goto p
	}
	f = d
	u = e
	v = e
q:
	af = m.G1
	if af == 2 {
		goto r
	}
	w = e
s:
	am = m.G1
	if am == 0 {
		goto t
	}
	j = u
	c = v
	z = e
u:
	ap = m.G1
	if ap == 0 {
		goto v
	}
	k = f
w:
	ar = m.G1
	A = 0
	if base.B2i32(ar == A)|base.B2i32(w == A) != 0 {
		goto x
	}
y:
	at = m.G1
	if at == 0 {
		goto z
	}
A:
	au = m.G1
	if au == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aE = m.G1
	if aE == 1 {
		goto k
	}
	C = B
	goto i
p:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	f = ac
	u = ae
	v = ad
	goto q
C:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 12
	B = 0
	goto a
r:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	w = al
	goto s
t:
	an = m.G0
	x = an - 16
	m.G0 = x
	y = 268369920 - f
	ao = *(*int32)(unsafe.Add(a, _consts[55]))
	j = y
	c = x
	z = base.B2i32(uint32(ao) <= uint32(y))
	goto u
v:
	if z != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	aq = *(*int32)(unsafe.Add(a, _consts[12]))
	k = aq
	goto w
x:
	m.StepsLeft = b - 1
	Fn5099(m, k, 25281699, c)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		goto C
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.G0 = c + 16
	B = j<<4 | 15
	goto a
j:
	m.StepsLeft = b
	return C
}
func Fn8007(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aI, aJ, aK, aL, aM, g, aN, aO, aP, aQ, aR, aS, aT, d, n int32
	var P, y, Q, R, z, aU, aV, aW, aX, aY, aZ, a0, p, a1, a2, S int32
	var T, A, q, c, a3, r, e, U, V, a4, a5, a6, s, h, a7, t int32
	var a8, W, a9, X, ba, Y, Z, aa, bb, ab, B, ac, ad, ae, af, ag int32
	var C, ah, D, bc, ai, E, u, bd, v, f, aj, ak, be, bf, bg, w int32
	var i, bh, x, bi, al, bj, am, bk, an, ao, ap, bl, aq, F, ar, as int32
	var at, au, av, aw, ax, ay, bm, az, aA, G, bn, H, j, aB, aC, bo int32
	var bp, bq, I, o, br, bs, bt, bu, aD, aE, aF, bv, aG, aH, bw, bx int32
	var J, K, L, N, O, by, bz, bA, bB, bC, bD, k, bE, bF, bG int32
	l = 0
	aI = m.G1
	if aI == 2 {
		goto d
	}
	d = l0
	n = l1
	P = l
	y = l
	Q = l
	R = l
	z = l
e:
	aU = m.G1
	if aU == 2 {
		goto f
	}
	p = l
g:
	a1 = m.G1
	if a1 == 0 {
		goto h
	}
	A = P
	q = Q
	c = R
i:
	a3 = m.G1
	if a3 == 0 {
		goto j
	}
	r = z
k:
	e = A
	U = y
	V = q
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = m.G1
	if a4 == 0 {
		goto m
	}
	s = U
	h = V
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	t = s
p:
	a8 = m.G1
	W = 0
	if base.B2i32(a8 == W)|base.B2i32(p == W) != 0 {
		goto q
	}
r:
	X = t
s:
	ba = m.G1
	if ba == 0 {
		goto t
	}
	ad = e
	ae = X
	af = h
u:
	ag = ad
	C = ae
	ah = af
	D = r
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	E = ag
	u = ah
x:
	bd = m.G1
	if bd == 0 {
		goto y
	}
	v = D
z:
	f = E
	aj = C
	ak = u
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = m.G1
	if be == 0 {
		goto B
	}
	w = aj
	i = ak
C:
	bh = m.G1
	if bh == 0 {
		goto D
	}
	x = w
E:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(p == 1) != 0 {
		goto F
	}
G:
	am = x
H:
	bk = m.G1
	if bk == 0 {
		goto I
	}
	as = f
	at = am
	au = i
J:
	av = as
	aw = at
	ax = au
	ay = v
K:
	bm = m.G1
	if bm == 0 {
		goto L
	}
	aA = av
	G = ax
M:
	bn = m.G1
	if bn == 0 {
		goto N
	}
	H = ay
O:
	j = aA
	aB = aw
	aC = G
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = m.G1
	if bo == 0 {
		goto Q
	}
	I = aB
	o = aC
R:
	br = m.G1
	if br == 0 {
		goto S
	}
T:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(p == 2) != 0 {
		goto U
	}
b:
	bu = m.G1
	if bu == 0 {
		goto V
	}
c:
	bx = m.G1
	if bx == 0 {
		goto W
	}
X:
	m.StepsLeft = b
	return
d:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 28
	aM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aN
	n = aT
	P = aO
	y = aQ
	Q = aP
	R = aR
	z = aS
	goto e
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = O
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = N
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 28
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
	p = a0
	goto g
h:
	a2 = m.G0
	S = a2 - 48
	m.G0 = S
	T = *(*int32)(unsafe.Add(a, uint32(n+8)))
	A = T
	q = base.B2i32(uint32(T) < 2)
	c = S
	goto i
j:
	if q != 0 {
		ag = A
		C = y
		ah = q
		D = z
		goto v
	}
	r = d + 241
	goto k
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = base.B2i32(a6&1 == 0)
	h = a5
	goto n
o:
	if s != 0 {
		X = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25270906
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 15447
	t = c + 32
	goto p
q:
	m.StepsLeft = b - 1
	Fn7832(m, d, 25402130, t)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		J = e
		K = t
		L = h
		N = r
		O = 0
		goto a
	}
	goto r
t:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = 0
	aa = base.B2i32(Y == Z)
	if aa == Z {
		goto Y
	}
	B = aa
Z:
	m.StepsLeft = b - 1
	Fn5863(m, e, 16)
	a = m.M
	b = m.StepsLeft
	ac = base.B2i32(1 < uint32(h))
	if 1 < uint32(h) {
		e = h
		U = B
		V = ac
		goto l
	}
	ad = h
	ae = B
	af = ac
	goto u
Y:
	bb = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ab = bb << 2
	m.StepsLeft = b - 1
	Fn5863(m, Y, ab)
	a = m.M
	b = m.StepsLeft
	B = ab
	goto Z
w:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	E = ai
	u = base.B2i32(uint32(ai) < 2)
	goto x
y:
	if u != 0 {
		av = E
		aw = C
		ax = u
		ay = D
		goto K
	}
	v = d + 241
	goto z
B:
	bf = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	w = base.B2i32(bg&1 == 0)
	i = bf
	goto C
D:
	if w != 0 {
		am = w
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25270906
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 15447
	x = c + 16
	goto E
F:
	m.StepsLeft = b - 1
	Fn7832(m, d, 25402130, x)
	a = m.M
	b = m.StepsLeft
	al = 1
	bj = m.G1
	if bj == al {
		J = f
		K = x
		L = i
		N = v
		O = al
		goto a
	}
	goto G
I:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = 0
	ap = base.B2i32(an == ao)
	if ap == ao {
		goto aa
	}
	F = ap
ab:
	m.StepsLeft = b - 1
	Fn5863(m, f, 16)
	a = m.M
	b = m.StepsLeft
	ar = base.B2i32(1 < uint32(i))
	if 1 < uint32(i) {
		f = i
		aj = F
		ak = ar
		goto A
	}
	as = i
	at = F
	au = ar
	goto J
aa:
	bl = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aq = bl << 2
	m.StepsLeft = b - 1
	Fn5863(m, an, aq)
	a = m.M
	b = m.StepsLeft
	F = aq
	goto ab
L:
	az = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aA = az
	G = base.B2i32(uint32(az) < 2)
	goto M
N:
	if G != 0 {
		goto c
	}
	H = d + 241
	goto O
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = base.B2i32(bq&1 == 0)
	o = bp
	goto R
S:
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25270906
	*(*int32)(unsafe.Add(a, uint32(c))) = 15447
	goto T
U:
	m.StepsLeft = b - 1
	Fn7832(m, d, 25402130, c)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		J = j
		K = I
		L = o
		N = H
		O = 2
		goto a
	}
	goto b
V:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = 0
	aF = base.B2i32(aD == aE)
	if aF == aE {
		goto ac
	}
	aH = aF
ad:
	m.StepsLeft = b - 1
	Fn5863(m, j, 16)
	a = m.M
	b = m.StepsLeft
	bw = base.B2i32(1 < uint32(o))
	if 1 < uint32(o) {
		j = o
		aB = aH
		aC = bw
		goto P
	}
	goto c
ac:
	bv = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aG = bv << 2
	m.StepsLeft = b - 1
	Fn5863(m, aD, aG)
	a = m.M
	b = m.StepsLeft
	aH = aG
	goto ad
W:
	m.StepsLeft = b - 1
	Fn5863(m, n, 32)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 48
	goto X
}
func Fn8087(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bu, bv, bw, bx, by, e, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var c, v, aA, aB, aC, w, aD, aE, n, bI, bJ, bK, bL, bM, bN, bO int32
	var o, bP, bQ, aF, bR, aG, bS, bT, p, x, q, y, r, bU, aH, bV int32
	var bW, j, bX, z, bY, bZ, aI, ac, b0, k, b1, b2, b3, b4, b5, f int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, d, s, ad, A, ae, aJ, aK int32
	var aL, af, cf, cg, ch, ci, cj, ck, cl, ag, cm, cn, aM, co, cp, cq int32
	var aN, aO, cr, cs, B, C, ah, ai, ct, aP, cu, cv, aQ, cw, aR, cx int32
	var cy, aS, cz, cA, cB, D, aj, ak, al, cC, cD, aT, cE, aU, cF, aV int32
	var aW, aX, aY, aZ, cG, cH, cI, cJ, cK, cL, g, cM, cN, cO, a0, cP int32
	var cQ, l, cR, am, a1, a2, cS, cT, a3, a4, E, F, t, G, cU, a5 int32
	var cV, H, I, cW, cX, cY, cZ, c0, c1, an, c2, c3, c4, J, ao, ap int32
	var c5, c6, c7, c8, c9, da, db, dc, a6, a7, dd, de, a8, df, dg, dh int32
	var di, dj, dk, dl, aq, dm, dn, do, a9, dp, ar, dq, ba, bb, dr, bc int32
	var as, bd, ds, be, bf, dt, at, bg, K, L, u, au, av, du, bh, N int32
	var bi, dv, O, P, Q, dw, dx, dy, dz, dA, dB, aw, dC, dD, dE, R int32
	var ax, ay, dF, dG, dH, dI, dJ, dK, dL, dM, bj, bk, dN, dO, bl, dP int32
	var dQ, dR, dS, dT, dU, dV, az, dW, dX, dY, bm, dZ, S, d0, d1, d2 int32
	var bn, bo, bp, d3, d4, bq, br, bs, bt, d5, T, d6, U, V, W, X int32
	var Y, Z, aa, ab, d7, d8, d9, ea, eb, ec, h, ed, ee, ef int32
	i = 0
	bu = m.G1
	if bu == 2 {
		goto g
	}
	c = l0
	v = l1
	aA = i
	aB = i
	aC = i
	w = i
	aD = i
	aE = i
	n = i
h:
	bI = m.G1
	if bI == 2 {
		goto i
	}
	o = i
j:
	bP = m.G1
	if bP == 0 {
		goto k
	}
	p = aA
	x = aB
	q = aC
	y = aD
	r = aE
l:
	bU = m.G1
	aH = 0
	if base.B2i32(bU == aH)|base.B2i32(o == aH) != 0 {
		goto m
	}
	j = y
n:
	bX = m.G1
	if bX != 0 {
		goto o
	}
	z = base.B2i32(0 < j)
p:
	bY = m.G1
	if bY == 0 {
		goto q
	}
	ac = v
r:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	cQ = m.G1
	if cQ == 0 {
		goto u
	}
	l = ac
v:
	cR = m.G1
	if cR == 0 {
		goto w
	}
	E = p
	F = z
	t = q
	G = w
x:
	cU = m.G1
	if cU == 0 {
		goto y
	}
	H = E
	I = F
z:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
	ar = H
B:
	dq = m.G1
	if dq == 0 {
		goto C
	}
D:
	ba = ar
	bb = I
E:
	dr = m.G1
	if dr == 0 {
		goto F
	}
	K = ba
	L = bb
	u = t
	au = G
	av = n
G:
	du = m.G1
	if du == 0 {
		goto H
	}
	O = K
	P = L
	Q = au
I:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(o == 3) != 0 {
		goto J
	}
	S = O
K:
	d0 = m.G1
	if d0 == 0 {
		goto L
	}
	bn = S
	bo = P
	bp = Q
M:
	d3 = m.G1
	if d3 == 0 {
		goto N
	}
	bq = bn
O:
	br = bq
	bs = bo
	bt = bp
P:
	d5 = m.G1
	if d5 == 0 {
		goto Q
	}
R:
	T = l
b:
	d6 = m.G1
	if d6 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 36
	by = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bz
	v = bH
	aA = bA
	aB = bB
	aC = bC
	w = bD
	aD = bE
	aE = bF
	n = bG
	goto h
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ab
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aa
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 36
	m.StepsLeft = b
	return 0
i:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	o = bO
	goto j
k:
	bQ = m.G0
	aF = bQ - 16
	m.G0 = aF
	bR = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aG = c + 156
	bS = *(*int32)(unsafe.Add(a, uint32(aG)))
	bT = *(*int32)(unsafe.Add(a, uint32(c+40)))
	p = aG
	x = bT - 1
	q = bR
	y = bS
	r = aF
	goto l
m:
	m.StepsLeft = b - 1
	bV = Fn4668(m, x, q, y)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		U = v
		V = p
		W = x
		X = q
		Y = w
		Z = y
		aa = n
		ab = 0
		goto a
	}
	j = bV
	goto n
o:
	z = x
	goto p
q:
	if z != 0 {
		l = v
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	ac = aI
	goto r
s:
	k = 0
	b1 = m.G1
	if b1 == 2 {
		goto T
	}
	d = c
	s = k
	ad = 25353559
	A = r
	ae = k
	aJ = k
	aK = k
	aL = k
	af = k
U:
	cf = m.G1
	if cf == 2 {
		goto V
	}
	ag = k
W:
	cm = m.G1
	if cm == 0 {
		goto X
	}
	B = s
	C = aJ
	ah = aK
	ai = aL
Y:
	ct = m.G1
	aP = 0
	if base.B2i32(ct == aP)|base.B2i32(ag == aP) != 0 {
		goto Z
	}
	aQ = B
aa:
	cw = m.G1
	if cw == 0 {
		goto ab
	}
	D = d
	aj = aQ
	ak = ae
	al = af
ac:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(ag == 1) != 0 {
		goto ad
	}
	aU = D
ae:
	cF = m.G1
	if cF == 0 {
		goto af
	}
c:
	a0 = 1
	cP = m.G1
	if cP == a0 {
		U = ac
		V = p
		W = z
		X = q
		Y = w
		Z = j
		aa = n
		ab = a0
		goto a
	}
	goto t
T:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 36
	b5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = b6
	s = ce
	ad = b7
	A = b8
	ae = b9
	aJ = ca
	aK = cb
	aL = cc
	af = cd
	goto U
d:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aZ
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aY
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 36
	goto c
V:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	ag = cl
	goto W
X:
	cn = m.G0
	aM = cn - 16
	m.G0 = aM
	if s != 0 {
		goto ag
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d+40)))
	cq = *(*int32)(unsafe.Add(a, uint32(d+36)))
	aN = cp - cq
	aO = d + 144
ah:
	cr = *(*int32)(unsafe.Add(a, uint32(aO)))
	cs = *(*int32)(unsafe.Add(a, uint32(d+180)))
	B = cs
	C = aM
	ah = aN
	ai = cr
	goto Y
ag:
	co = *(*int32)(unsafe.Add(a, uint32(s+12)))
	aN = co
	aO = s + 8
	goto ah
Z:
	m.StepsLeft = b - 1
	cu = Fn6355(m, B)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		aV = d
		aW = B
		aX = ae
		aY = af
		aZ = 0
		goto d
	}
	aQ = cu
	goto aa
ab:
	aR = d + 240
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	cy = cx | 4096
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	aS = d + 260
	cz = *(*int32)(unsafe.Add(a, uint32(aS)))
	cA = *(*int32)(unsafe.Add(a, uint32(d+152)))
	cB = *(*int32)(unsafe.Add(a, uint32(d+156)))
	D = cB
	aj = aS
	ak = cz
	al = cA
	goto ac
ad:
	m.StepsLeft = b - 1
	cD = Fn5098(m, ak, al, ai, ah, D, ad, A)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cE = m.G1
	if cE == aT {
		aV = D
		aW = aj
		aX = ak
		aY = al
		aZ = aT
		goto d
	}
	aU = cD
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU
	m.G0 = C + 16
	goto c
u:
	T = -1
	goto b
w:
	am = c + 104
	a1 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a1 + 1
	a2 = c + 124
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*uint8)(unsafe.Add(a, uint32(cS+a1))) = uint8(l)
	cT = *(*int32)(unsafe.Add(a, uint32(am)))
	a3 = c + 108
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	E = a3
	F = a4
	t = a2
	G = base.B2i32(cT < a4)
	goto x
y:
	if G != 0 {
		ba = E
		bb = F
		goto E
	}
	a5 = F << 1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	H = cV
	I = a5
	goto z
A:
	cX = m.G1
	if cX == 2 {
		goto ai
	}
	J = H
	ao = I
	ap = 1
aj:
	c5 = m.G1
	c6 = m.G1
	if c6 == 2 {
		goto ak
	}
	a6 = 0
al:
	if base.B2i32(c5 == 0)|base.B2i32(a6 == 0) != 0 {
		goto am
	}
	a8 = J
an:
	df = m.G1
	if df == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dp = m.G1
	if dp == 1 {
		U = l
		V = H
		W = I
		X = t
		Y = G
		Z = j
		aa = n
		ab = 2
		goto a
	}
	ar = a9
	goto B
ai:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 12
	c1 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(an)))
	c3 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	J = c2
	ao = c3
	ap = c4
	goto aj
ap:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = a7
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = J
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 12
	a9 = 0
	goto e
ak:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	a6 = dc
	goto al
am:
	a7 = 0
	m.StepsLeft = b - 1
	dd = Fn5861(m, J, ao, ap, a7)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto ap
	}
	a8 = dd
	goto an
ao:
	a9 = a8
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	goto D
F:
	bc = 1
	as = j - bc
	bd = c + 40
	ds = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = as + ds
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	if j == bc {
		T = l
		goto b
	}
	bf = c + 104
	dt = *(*int32)(unsafe.Add(a, uint32(bf)))
	at = as + dt
	*(*int32)(unsafe.Add(a, uint32(bf))) = at
	bg = *(*int32)(unsafe.Add(a, uint32(c+108)))
	K = bg
	L = at
	u = as
	au = be
	av = base.B2i32(at < bg)
	goto G
H:
	if av != 0 {
		bn = K
		bo = L
		bp = au
		goto M
	}
	bh = K
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = bh << 1
	if N <= L {
		bh = N
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c+108))) = N
	bi = c + 124
	dv = *(*int32)(unsafe.Add(a, uint32(bi)))
	O = N
	P = bi
	Q = dv
	goto I
J:
	dx = m.G1
	if dx == 2 {
		goto ar
	}
	R = Q
	ax = O
	ay = 1
as:
	dF = m.G1
	dG = m.G1
	if dG == 2 {
		goto at
	}
	bj = 0
au:
	if base.B2i32(dF == 0)|base.B2i32(bj == 0) != 0 {
		goto av
	}
	bl = R
aw:
	dP = m.G1
	if dP == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dZ = m.G1
	if dZ == 1 {
		U = l
		V = O
		W = P
		X = u
		Y = Q
		Z = j
		aa = av
		ab = 3
		goto a
	}
	S = bm
	goto K
ar:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 12
	dB = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aw)))
	dD = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	R = dC
	ax = dD
	ay = dE
	goto as
ay:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bk
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(az))) = R
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ay
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 12
	bm = 0
	goto f
at:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bj = dM
	goto au
av:
	bk = 0
	m.StepsLeft = b - 1
	dN = Fn5861(m, R, ax, ay, bk)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto ay
	}
	bl = dN
	goto aw
ax:
	bm = bl
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(P))) = S
	d1 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	d2 = *(*int32)(unsafe.Add(a, uint32(c+104)))
	br = S
	bs = d2
	bt = d1
	goto P
N:
	d4 = *(*int32)(unsafe.Add(a, uint32(c+124)))
	bq = d4
	goto O
Q:
	if u == 0 {
		T = l
		goto b
	}
	base.MemoryCopy(m, br+(bs-u), bt-j+1, u)
	goto R
S:
	m.G0 = r + 16
	m.StepsLeft = b
	return T
}
func Fn8293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a9, ba, bb, bc, bd, c, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, r, w, U, h, V, aw, W, X, Y, ax, Z int32
	var aa, ab, ac, bs, bt, bu, bv, bw, bx, by, x, bz, bA, ay, y, s int32
	var bB, az, i, aA, aB, k, l, o, aC, j, aD, t, z, e, n, bC int32
	var A, aE, bD, bE, bF, aF, B, bG, bH, aG, aH, aI, f, p, q, bI int32
	var aJ, ad, bJ, bK, bL, bM, bN, C, bO, bP, bQ, bR, ae, D, aK, aL int32
	var bS, bT, bU, bV, bW, bX, bY, aM, bZ, b0, af, ag, E, b1, aN, b2 int32
	var b3, aO, b4, b5, aP, b6, b7, b8, b9, ca, cb, F, cc, cd, ce, aQ int32
	var cf, G, cg, ch, ci, cj, ck, aR, cl, ah, H, cm, cn, aS, co, cp int32
	var cq, u, cr, aT, cs, ct, cu, aU, cv, I, cw, aV, aW, aX, aY, J int32
	var v, K, L, N, O, P, Q, R, S, T, cx, aZ, a0, ai, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, cy, cz, aj, cA, cB, cC, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, cD, cE, cF, cG, cH, cI, d, cJ int32
	var cK, cL int32
	_ = cn
	g = 0
	a9 = m.G1
	if a9 == 2 {
		goto e
	}
	r = l0
	w = l1
	U = l2
	h = l3
	V = g
	aw = g
	W = g
	X = g
	Y = g
	ax = g
	Z = g
	aa = g
	ab = g
	ac = g
f:
	bs = m.G1
	if bs == 2 {
		goto g
	}
	x = g
h:
	bz = m.G1
	if bz == 0 {
		goto i
	}
	y = aw
	s = ax
j:
	bB = m.G1
	if bB == 0 {
		goto k
	}
	i = y
	aA = Y
	aB = Z
	k = aa
	l = ab
	o = ac
l:
	aC = r
	j = U
	aD = V
	t = W
	z = X
	e = aA
	n = aB
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = m.G1
	if bC == 0 {
		goto n
	}
	f = aC
	p = aD
	q = z
o:
	bI = m.G1
	aJ = 0
	if base.B2i32(bI == aJ)|base.B2i32(x == aJ) != 0 {
		goto p
	}
	G = t
q:
	cg = m.G1
	if cg == 0 {
		goto r
	}
	H = G
s:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(x == 1) != 0 {
		goto t
	}
u:
	cp = m.G1
	if cp == 0 {
		goto v
	}
	J = f
	v = j
	K = p
	L = i
	N = H
	O = q
	P = e
	Q = n
	R = k
	S = l
	T = o
a:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	aZ = J
	a0 = v
	ai = K
	a1 = L
	a2 = N
	a3 = O
	a4 = P
	a5 = Q
	a6 = R
	a7 = S
	a8 = T
x:
	cy = m.G1
	if cy == 0 {
		goto y
	}
	aj = aZ
z:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(x == 2) != 0 {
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
e:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 56
	bd = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = be
	w = br
	U = bf
	h = bg
	V = bh
	aw = bi
	W = bk
	X = bj
	Y = bl
	ax = bm
	Z = bn
	aa = bo
	ab = bp
	ac = bq
	goto f
b:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = av
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = au
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 56
	m.StepsLeft = b
	return 0
g:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	x = by
	goto h
i:
	bA = m.G0
	ay = bA - 16
	m.G0 = ay
	y = base.B2i32(h == 0)
	s = ay
	goto j
k:
	if y != 0 {
		J = r
		v = U
		K = V
		L = y
		N = W
		O = X
		P = Y
		Q = Z
		R = aa
		S = ab
		T = ac
		goto a
	}
	az = 0
	i = h + 12
	aA = az
	aB = az
	k = r + 68
	l = r + 80
	o = h + 20
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A&8192 == 0 {
		goto D
	}
	bF = base.B2i32(uint32(int32(uint32(A)>>15)&127) <= uint32(e))
	if uint32(int32(uint32(A)>>15)&127) <= uint32(e) {
		J = i
		v = j
		K = bF
		L = i
		N = t
		O = z
		P = e
		Q = n
		R = k
		S = l
		T = o
		goto a
	}
	aF = i
E:
	B = *(*int32)(unsafe.Add(a, uint32(aF+n)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if bG&32 != 0 {
		goto F
	}
	bH = *(*int32)(unsafe.Add(a, uint32(B+20)))
	aG = bH
G:
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = 1
	f = B
	p = aH >> (uint(aI) % 32)
	q = aH | aI
	goto o
D:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	bD = base.B2i32(aE <= e)
	if aE <= e {
		J = bD
		v = j
		K = A
		L = i
		N = t
		O = z
		P = e
		Q = n
		R = k
		S = l
		T = o
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	aF = bE
	goto E
F:
	aG = B + 12
	goto G
p:
	ad = 0
	bJ = m.G1
	if bJ == 2 {
		goto H
	}
	ae = w
	D = q
	aK = ad
	aL = ad
I:
	bS = m.G1
	if bS == 2 {
		goto J
	}
	aM = ad
K:
	bZ = m.G1
	if bZ == 0 {
		goto L
	}
	ag = aK
	E = aL
M:
	b1 = m.G1
	aN = 0
	if base.B2i32(b1 == aN)|base.B2i32(aM == aN) != 0 {
		goto N
	}
	aO = D
O:
	b4 = m.G1
	if b4 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cf = m.G1
	if cf == 1 {
		ak = f
		al = j
		am = p
		an = i
		ao = t
		ap = q
		aq = e
		ar = n
		as = k
		at = l
		au = o
		av = 0
		goto b
	}
	G = aQ
	goto q
H:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 16
	bN = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	bP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ae = bO
	D = bP
	aK = bR
	aL = bQ
	goto I
Q:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ag
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	aQ = 0
	goto c
J:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aM = bY
	goto K
L:
	b0 = m.G0
	af = b0 - 16
	m.G0 = af
	ag = af + 12
	E = af
	goto M
N:
	m.StepsLeft = b - 1
	b2 = Fn6050(m, ae, D, ag)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto Q
	}
	aO = b2
	goto O
P:
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.G0 = E + 16
	if aO != 0 {
		goto R
	}
	aP = 2
S:
	aQ = aP
	goto c
R:
	aP = b5
	goto S
r:
	if G&-3 != 0 {
		aZ = f
		a0 = j
		ai = p
		a1 = i
		a2 = G
		a3 = q
		a4 = e
		a5 = n
		a6 = k
		a7 = l
		a8 = o
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if h == ch {
		ah = 6
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if h != ci {
		ah = -1
		goto d
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cj&32 != 0 {
		goto T
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aR = ck
U:
	cl = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	ah = cl
d:
	H = ah
	goto s
T:
	aR = f + 12
	goto U
t:
	m.StepsLeft = b - 1
	cn = Fn6067(m, w, q, H)
	a = m.M
	b = m.StepsLeft
	aS = 1
	co = m.G1
	if co == aS {
		ak = f
		al = j
		am = p
		an = i
		ao = H
		ap = q
		aq = e
		ar = n
		as = k
		at = l
		au = o
		av = aS
		goto b
	}
	goto u
v:
	cq = base.B2i32(p < j)
	if p < j {
		goto V
	}
	u = p
W:
	cr = *(*int32)(unsafe.Add(a, uint32(k)))
	if h != cr {
		goto X
	}
Y:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ct&32 != 0 {
		goto Z
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aU = cu
aa:
	cv = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	I = cv >> 1
	cw = base.B2i32(I < u)
	if I < u {
		goto ab
	}
	aV = I
ac:
	aW = I
	aX = aV
	aY = cw
ad:
	aC = aW
	j = aX
	aD = aY
	t = cq
	z = q
	e = e + 1
	n = n + 4
	goto m
V:
	u = j
	goto W
X:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	cs = base.B2i32(aT != h)
	if aT != h {
		aW = f
		aX = u
		aY = cs
		goto ad
	}
	goto Y
Z:
	aU = f + 12
	goto aa
ab:
	aV = u
	goto ac
w:
	m.G0 = s + 16
	m.StepsLeft = b
	return v
y:
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	cz = *(*int32)(unsafe.Add(a, _consts[11]))
	aj = cz
	goto z
A:
	m.StepsLeft = b - 1
	Fn5099(m, aj, 25280992, s)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ak = aj
		al = a0
		am = ai
		an = a1
		ao = a2
		ap = a3
		aq = a4
		ar = a5
		as = a6
		at = a7
		au = a8
		av = 2
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, b1, b2, b3, b4, b5, h, b6, b7, b8, b9, ca, cb, cc, cd, v int32
	var n, i, aK, aL, aM, aN, aO, ce, cf, cg, ch, ci, cj, ck, w, cl int32
	var cm, aP, aQ, cn, co, cp, Z, aR, j, c, x, e, o, cq, aa, aS int32
	var ab, aT, aU, cr, cs, aV, ct, aW, ac, cu, cv, cw, cx, cy, I, cz int32
	var cA, cB, cC, y, p, ad, aX, cD, cE, cF, cG, cH, cI, cJ, ae, cK int32
	var cL, f, cM, aY, aZ, a0, a1, J, q, cN, a2, cO, cP, cQ, a3, a4 int32
	var af, cR, cS, cT, a5, ag, a6, cU, a7, cV, cW, a8, cX, cY, cZ, c0 int32
	var a9, ba, bb, c1, c2, c3, c4, c5, c6, K, c7, c8, c9, bc, da, ah int32
	var db, z, dc, bd, ai, A, dd, be, de, df, dg, dh, di, L, dj, dk int32
	var dl, dm, B, r, aj, bf, dn, do, dp, dq, dr, ds, dt, ak, du, dv int32
	var g, dw, bg, bh, bi, bj, N, s, dx, bk, dy, dz, dA, bl, bm, al int32
	var dB, dC, dD, bn, am, bo, dE, bp, dF, dG, bq, dH, dI, dJ, dK, br int32
	var bs, bt, dL, dM, dN, dO, dP, dQ, O, dR, dS, dT, bu, bv, dU, an int32
	var dV, bw, ao, ap, dW, aq, dX, dY, dZ, d0, d1, bx, d2, d3, by, bz int32
	var d4, d5, d6, d7, d8, d9, ea, ar, eb, ec, as, P, k, ed, bA, ee int32
	var ef, at, eg, au, eh, av, ei, bB, ej, ek, bC, bD, el, em, en, eo int32
	var ep, eq, bE, er, es, et, eu, ev, bF, C, D, E, u, ew, aw, bG int32
	var bH, ex, ey, bI, ez, bJ, bK, bL, eA, ax, eB, bM, bN, bO, d, bP int32
	var bQ, bR, eC, ay, bS, az, aA, eD, aB, aC, Q, bT, eE, eF, eG, aD int32
	var eH, aE, aF, aG, aH, eI, eJ, R, S, T, U, V, W, X, eK, eL int32
	var eM, eN, eO, eP, l, eQ, eR, eS int32
	var eT, F, aI, G, eU, bU, eV, bV, eW, bW, bX, bY, bZ, b0, aJ, eX int64
	var H, Y int64
	t = 0
	b1 = m.G1
	if b1 == 2 {
		goto k
	}
	v = l0
	n = l1
	i = l2
	aK = t
	aL = t
	aM = t
	aN = t
	aO = t
	F = 0
l:
	ce = m.G1
	if ce == 2 {
		goto m
	}
	w = t
n:
	cl = m.G1
	if cl == 0 {
		goto o
	}
	j = aK
	c = aL
	x = aM
	e = aN
	o = aO
p:
	cq = m.G1
	if cq|o == 0 {
		goto q
	}
	cs = m.G1
	if i != 0 {
		goto r
	}
	aV = 1
s:
	if aV != 0 {
		goto t
	}
	z = v
u:
	dc = m.G1
	if dc == 0 {
		goto v
	}
	A = j
	G = F
w:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(w == 1) != 0 {
		goto x
	}
	an = z
y:
	dV = m.G1
	if dV == 0 {
		goto z
	}
	ap = an
A:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(w == 2) != 0 {
		goto B
	}
	aJ = G
C:
	ev = m.G1
	if ev != 0 {
		goto D
	}
	eX = *(*int64)(unsafe.Add(a, uint32(i)))
	bF = base.B2i32(uint64(aJ) < uint64(eX))
E:
	C = ap
	D = A
	E = e
	H = aJ
	u = bF
a:
	ew = m.G1
	if ew == 0 {
		goto F
	}
	bK = C
	bL = D
G:
	eA = m.G1
	if eA == 0 {
		goto H
	}
	bM = bK
	bN = bL
I:
	bO = bM
	d = bN
	bP = x
	bQ = E
	bR = o
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = m.G1
	if eC == 0 {
		goto K
	}
	aB = bO
	aC = bP
	Q = bQ
	bT = bR
L:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(w == 3) != 0 {
		goto M
	}
	aD = aC
N:
	eH = m.G1
	if eH == 0 {
		goto O
	}
b:
	eJ = m.G1
	if eJ == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 40
	b5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+28))
	eT = *(*int64)(unsafe.Add(a, uint32(h)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = b6
	n = cd
	i = b7
	aK = b8
	aL = b9
	aM = ca
	aN = cb
	aO = cc
	F = eT
	goto l
c:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = X
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = W
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = Y
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 40
	m.StepsLeft = b
	return 0
m:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	w = ck
	goto n
o:
	cm = m.G0
	aP = cm - 16
	m.G0 = aP
	aQ = *(*int32)(unsafe.Add(a, _consts[56]))
	if aQ != 0 {
		goto Q
	}
R:
	Z = *(*int32)(unsafe.Add(a, uint32(n+68)))
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	j = Z
	c = aP
	x = n - -64
	e = aR
	o = base.B2i32(Z == aR)
	goto p
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+12)))
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(co+320))) = uint8(cp)
	goto R
q:
	aa = 4
	aS = j + aa
	ab = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	aT = e + aa
	aU = c + aa
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	*(*int32)(unsafe.Add(a, uint32(aS))) = j
	cr = 256
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cr)
	*(*int32)(unsafe.Add(a, uint32(ab))) = aU
	*(*int32)(unsafe.Add(a, uint32(j))) = j
	C = ab
	D = j
	E = aT
	H = F
	u = 1
	goto a
r:
	aV = cs
	goto s
t:
	ct = m.G1
	aW = 0
	if base.B2i32(ct == aW)|base.B2i32(w == aW) != 0 {
		goto S
	}
	ah = v
T:
	db = m.G1
	if db == 0 {
		C = ah
		D = j
		E = e
		H = F
		u = 1
		goto a
	}
	z = ah
	goto u
S:
	ac = 0
	cu = m.G1
	if cu == 2 {
		goto U
	}
	y = v
	p = n
	ad = ac
	aX = ac
V:
	cD = m.G1
	if cD == 2 {
		goto W
	}
	ae = ac
X:
	cK = m.G1
	if cK == 0 {
		goto Y
	}
	J = ad
	q = aX
Z:
	cN = m.G1
	a2 = 0
	if base.B2i32(cN == a2)|base.B2i32(ae == a2) != 0 {
		goto aa
	}
ab:
	cP = m.G1
	if cP == 0 {
		goto ac
	}
	ag = p
	a6 = J
ad:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(ae == 1) != 0 {
		goto ae
	}
af:
	cW = m.G1
	if cW == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	da = m.G1
	if da == 1 {
		R = v
		S = i
		T = j
		U = x
		V = e
		W = o
		Y = F
		X = 0
		goto c
	}
	ah = bc
	goto T
U:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(I)))
	cA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+12))
	y = cz
	p = cA
	ad = cB
	aX = cC
	goto V
e:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = bb
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(K))) = y
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = q
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	bc = 0
	goto d
W:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	ae = cJ
	goto X
Y:
	cL = m.G0
	f = cL - 32
	m.G0 = f
	cM = *(*int32)(unsafe.Add(a, uint32(y+28)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p + 72
	aY = p + 76
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ad
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aZ
	J = f + 8
	q = f
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn10134(m, y, p, 4078, J)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		a9 = p
		ba = J
		bb = 0
		goto e
	}
	goto ab
ac:
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cQ == 0 {
		goto ah
	}
ai:
	m.StepsLeft = b - 1
	af = Fn11172(m)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto aj
	}
ak:
	a5 = p - -64
	m.StepsLeft = b - 1
	Fn10115(m, a5)
	a = m.M
	b = m.StepsLeft
	ag = a5
	a6 = af
	goto ad
ah:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	*(*int32)(unsafe.Add(a, uint32(a4+4))) = a3
	goto ai
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(af+28)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+12)))
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(cS+320))) = uint8(cT)
	goto ak
ae:
	m.StepsLeft = b - 1
	Fn10226(m, y)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cV = m.G1
	if cV == a7 {
		a9 = ag
		ba = a6
		bb = a7
		goto e
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn10114(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a8 = Fn11172(m)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto al
	}
am:
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.G0 = q + 32
	bc = c0
	goto d
al:
	cX = *(*int32)(unsafe.Add(a, uint32(a8+28)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+12)))
	cZ = 1
	*(*uint8)(unsafe.Add(a, uint32(cY+320))) = uint8(cZ)
	goto am
v:
	bd = 0
	aI = *(*int64)(unsafe.Add(a, uint32(i)))
	ai = base.B2i32(aI != 0)
	if ai == bd {
		C = z
		D = ai
		E = e
		H = aI
		u = bd
		goto a
	}
	A = ai
	G = aI
	goto w
x:
	be = 0
	de = m.G1
	if de == 2 {
		goto an
	}
	B = z
	r = n
	aj = i
	bf = be
ao:
	dn = m.G1
	if dn == 2 {
		goto ap
	}
	ak = be
aq:
	du = m.G1
	if du == 0 {
		goto ar
	}
	N = aj
	s = bf
as:
	dx = m.G1
	bk = 0
	if base.B2i32(dx == bk)|base.B2i32(ak == bk) != 0 {
		goto at
	}
au:
	dz = m.G1
	if dz == 0 {
		goto av
	}
	am = r
	bo = N
aw:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(ak == 1) != 0 {
		goto ax
	}
ay:
	dG = m.G1
	if dG == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bv = 1
	dU = m.G1
	if dU == bv {
		R = z
		S = i
		T = A
		U = x
		V = e
		W = o
		Y = G
		X = bv
		goto c
	}
	an = bu
	goto y
an:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 16
	di = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	dk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	B = dj
	r = dk
	aj = dl
	bf = dm
	goto ao
g:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bt
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(O))) = B
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = s
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 16
	bu = 0
	goto f
ap:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	ak = dt
	goto aq
ar:
	dv = m.G0
	g = dv - 32
	m.G0 = g
	dw = *(*int32)(unsafe.Add(a, uint32(B+28)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r + 72
	bg = r + 76
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = g + 16
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aj
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bj
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dw
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bh
	N = g + 8
	s = g
	goto as
at:
	m.StepsLeft = b - 1
	Fn10134(m, B, r, 4078, N)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		br = r
		bs = N
		bt = 0
		goto g
	}
	goto au
av:
	dA = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if dA == 0 {
		goto aA
	}
aB:
	m.StepsLeft = b - 1
	al = Fn11172(m)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		goto aC
	}
aD:
	bn = r - -64
	m.StepsLeft = b - 1
	Fn10115(m, bn)
	a = m.M
	b = m.StepsLeft
	am = bn
	bo = al
	goto aw
aA:
	bl = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	*(*int32)(unsafe.Add(a, uint32(bm+4))) = bl
	goto aB
aC:
	dB = *(*int32)(unsafe.Add(a, uint32(al+28)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB+12)))
	dD = 0
	*(*uint8)(unsafe.Add(a, uint32(dC+320))) = uint8(dD)
	goto aD
ax:
	m.StepsLeft = b - 1
	Fn10226(m, B)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dF = m.G1
	if dF == bp {
		br = am
		bs = bo
		bt = bp
		goto g
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn10114(m, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bq = Fn11172(m)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		goto aE
	}
aF:
	dK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.G0 = s + 32
	bu = dK
	goto f
aE:
	dH = *(*int32)(unsafe.Add(a, uint32(bq+28)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH+12)))
	dJ = 1
	*(*uint8)(unsafe.Add(a, uint32(dI+320))) = uint8(dJ)
	goto aF
z:
	bw = 0
	ao = base.B2i32(an == bw)
	if ao == bw {
		C = ao
		D = A
		E = e
		H = G
		u = 1
		goto a
	}
	ap = ao
	goto A
B:
	aq = 0
	dX = m.G1
	if dX == 2 {
		goto aG
	}
	by = aq
	bz = aq
aH:
	d4 = m.G1
	if d4 == 2 {
		goto aI
	}
	ar = aq
aJ:
	eb = m.G1
	if eb == 0 {
		goto aK
	}
	P = by
	k = bz
aL:
	ed = m.G1
	bA = 0
	if base.B2i32(ed == bA)|base.B2i32(ar == bA) != 0 {
		goto aM
	}
	at = P
aN:
	eg = m.G1
	if eg != 0 {
		goto aO
	}
	au = base.B2i32(at == 0)
aP:
	eh = m.G1
	if eh == 0 {
		goto aQ
	}
	av = au
aR:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(ar == 1) != 0 {
		goto aS
	}
h:
	ek = m.G1
	if ek == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eu = m.G1
	if eu == 1 {
		R = ap
		S = i
		T = A
		U = x
		V = e
		W = o
		Y = G
		X = 2
		goto c
	}
	aJ = b0
	goto C
aG:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 8
	d1 = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = d3
	bz = d2
	goto aH
j:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bD
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = k
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bC
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 8
	b0 = 0
	goto i
aI:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ar = ea
	goto aJ
aK:
	ec = m.G0
	as = ec - 32
	m.G0 = as
	P = as + 16
	k = as
	goto aL
aM:
	m.StepsLeft = b - 1
	ee = Fn12506(m, 28457840, P)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		bC = P
		bD = 0
		goto j
	}
	at = ee
	goto aN
aO:
	au = at
	goto aP
aQ:
	if au != 0 {
		goto h
	}
	av = k + 16
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn10397(m, av)
	a = m.M
	b = m.StepsLeft
	bB = 1
	ej = m.G1
	if ej == bB {
		bC = av
		bD = bB
		goto j
	}
	goto h
aT:
	eU = *(*int64)(unsafe.Add(a, uint32(k)+16))
	bU = 0
	m.StepsLeft = b - 1
	Fn12792(m, k, eU, bU, 1000000000, bU)
	a = m.M
	b = m.StepsLeft
	eV = int64(*(*int32)(unsafe.Add(a, uint32(k)+24)))
	bV = *(*int64)(unsafe.Add(a, uint32(k)))
	eW = *(*int64)(unsafe.Add(a, uint32(k)+8))
	m.G0 = k + 32
	bW = eV + bV
	bX = -1
	if uint64(bW) < uint64(bV) {
		goto aU
	}
	bY = bW
aV:
	if eW != 0 {
		goto aW
	}
	bZ = bY
aX:
	b0 = bZ
	goto i
aU:
	bY = bX
	goto aV
aW:
	bZ = bX
	goto aX
D:
	bF = i
	goto E
F:
	aw = *(*int32)(unsafe.Add(a, _consts[56]))
	bG = 0
	bH = base.B2i32(aw == bG)
	if bH == bG {
		goto aY
	}
	bJ = bH
aZ:
	bK = bJ
	bL = aw
	goto G
aY:
	ex = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+12)))
	bI = ey + 320
	ez = 0
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(ez)
	bJ = bI
	goto aZ
H:
	if o != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = base.B2i32(ax == c+4)
	if ax == c+4 {
		goto b
	}
	bM = eB
	bN = ax
	goto I
K:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	bS = 4
	az = d + bS
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay+bS))) = aA
	*(*int32)(unsafe.Add(a, uint32(aA))) = ay
	if d == 12 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	eD = *(*int32)(unsafe.Add(a, uint32(d-8)))
	aB = eD
	aC = ay
	Q = az
	bT = aA
	goto L
M:
	m.StepsLeft = b - 1
	eF = Fn8566(m, n, aB, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		R = aB
		S = u
		T = d
		U = aC
		V = Q
		W = bT
		Y = H
		X = 3
		goto c
	}
	aD = eF
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	aE = 4
	aF = aD + aE
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG
	*(*int32)(unsafe.Add(a, uint32(aG))) = d
	*(*int32)(unsafe.Add(a, uint32(aF))) = d
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eI = base.B2i32(aH != c+aE)
	if aH != c+aE {
		bO = eI
		d = aH
		bP = aF
		bQ = Q
		bR = aG
		goto J
	}
	goto b
P:
	m.G0 = c + 16
	m.StepsLeft = b
	return u
}
func Fn9191(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, a8, a9, ba, bb, bc, x, bd, be, bf, bg, c, ar, D, as, bh int32
	var bi, bj, bk, bl, bm, bn, e, bo, bp, at, Y, y, bq, E, br, au int32
	var av, s, o, bs, aw, bt, F, G, bu, ax, bv, bw, p, bx, ay, Z int32
	var by, az, bz, bA, aA, aB, bB, aC, bC, H, I, bD, bE, bF, q, bG int32
	var J, bH, aa, ab, bI, bJ, ac, bK, aD, bL, K, z, bM, bN, bO, r int32
	var bP, bQ, bR, bS, ad, ae, bT, aE, af, bU, L, bV, bW, bX, bY, bZ int32
	var N, b0, b1, b2, aF, aG, aH, b3, b4, b5, b6, b7, b8, b9, ag, ca int32
	var cb, ah, aI, cc, O, P, ai, cd, aJ, ce, cf, n, cg, aj, ch, ci int32
	var cj, aK, ck, cl, aL, aM, aN, cm, cn, co, cp, cq, cr, Q, cs, ct int32
	var cu, aO, cv, ak, cw, t, u, v, cx, al, cy, cz, cA, cB, cC, aP int32
	var cD, cE, f, aQ, cF, cG, cH, cI, cJ, cK, cL, aR, cM, R, aS, cN int32
	var cO, am, an, cP, aT, cQ, cR, aU, S, cS, cT, cU, cV, cW, cX, cY int32
	var aV, cZ, c0, c1, T, c2, U, c3, c4, c5, c6, c7, c8, c9, aW, da int32
	var db, ao, V, dc, dd, de, df, dg, dh, di, aX, dj, dk, aY, dl, aZ int32
	var dm, dn, do, dp, dq, dr, ds, dt, a0, du, dv, dw, dx, dy, A, ap int32
	var a1, dz, dA, dB, dC, dD, dE, dF, dG, dH, W, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, a2, dQ, dR, a3, dS, dT, dU, dV, dW, dX, a4, dY, dZ int32
	var d0, d1, d2, a5, d3, a6, l, d4, g, h, i, j, d5, d6, d7, d8 int32
	var d9, ea, B, eb, ec, ed int32
	var ee, d, ef, X, eg, aq, w, a7, k float64
	C = 0
	a8 = m.G1
	if a8 == 2 {
		goto l
	}
	c = l0
	ar = C
	D = C
	as = C
	d = float64(0)
m:
	bh = m.G1
	if bh == 2 {
		goto n
	}
	e = C
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	Y = ar
	y = as
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	E = Y
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	s = E
	o = D
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	F = s
	G = o
w:
	bu = m.G1
	ax = 0
	if base.B2i32(bu == ax)|base.B2i32(e == ax) != 0 {
		goto x
	}
	p = F
y:
	bx = m.G1
	if bx == 0 {
		goto z
	}
	Z = G
A:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	bA = m.G1
	if bA == 0 {
		l = c
		goto b
	}
	aA = p
	aB = Z
D:
	bB = m.G1
	if bB == 0 {
		goto E
	}
	H = aA
	I = aB
F:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	q = H
H:
	bG = m.G1
	if bG == 0 {
		goto I
	}
	J = I
J:
	bH = m.G1
	if bH == 0 {
		goto K
	}
	ab = J
L:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
N:
	ac = ab
g:
	bK = m.G1
	if bK == 0 {
		goto O
	}
	K = q
	z = ac
P:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 4) != 0 {
		goto Q
	}
	r = K
R:
	bP = m.G1
	if bP == 0 {
		goto S
	}
T:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
V:
	bS = m.G1
	if bS == 0 {
		l = c
		goto b
	}
	ad = r
	ae = z
W:
	bT = m.G1
	if bT == 0 {
		goto X
	}
	af = c
	X = d
Y:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
	ak = af
aa:
	cw = m.G1
	if cw == 0 {
		l = ak
		goto b
	}
	t = ak
	u = ad
	v = ae
	w = X
e:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	U = t
ac:
	c3 = m.G1
	if c3 == 0 {
		goto ad
	}
ae:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 8) != 0 {
		goto af
	}
ag:
	dy = m.G1
	if dy == 0 {
		goto ah
	}
	A = U
	ap = u
	a1 = v
	a7 = w
ai:
	dz = m.G1
	if dz == 0 {
		goto aj
	}
ak:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(e == 9) != 0 {
		goto al
	}
	a6 = A
am:
	l = a6
b:
	d4 = m.G1
	if d4 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	be = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ee = *(*float64)(unsafe.Add(a, uint32(x)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = bd
	ar = bg
	D = be
	as = bf
	d = ee
	goto m
a:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = j
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = y
	*(*float64)(unsafe.Add(a, uint32(B)+16)) = k
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 24
	m.StepsLeft = b
	return 0
n:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	e = bn
	goto o
p:
	bp = m.G0
	at = bp - 16
	m.G0 = at
	Y = base.B2i32(c&1 == 0)
	y = at
	goto q
r:
	if Y != 0 {
		E = base.B2i32(c == 0)
		goto s
	}
	l = 1 - c&-2
	goto b
t:
	if E != 0 {
		t = c
		u = E
		v = D
		w = d
		goto e
	}
	au = c & 2
	if au != 0 {
		t = c
		u = au
		v = D
		w = d
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	s = av
	o = av&31 - 4
	goto u
v:
	switch o {
	case 0:
		ad = s
		ae = o
		goto W
	default:
		t = c
		u = s
		v = o
		w = d
		goto e
	case 6:
		A = c
		ap = s
		a1 = o
		a7 = d
		goto ai
	case 10:
		aA = s
		aB = o
		goto D
	case 11:
	}
	aw = c + 12
	bt = *(*int32)(unsafe.Add(a, uint32(aw)))
	F = bt
	G = aw
	goto w
x:
	m.StepsLeft = b - 1
	bv = Fn9191(m, F)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		g = c
		h = F
		i = G
		k = d
		j = 0
		goto a
	}
	p = bv
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	if p == 0 {
		l = c
		goto b
	}
	ay = p & 3
	if ay != 0 {
		l = c
		goto b
	}
	Z = ay
	goto A
B:
	m.StepsLeft = b - 1
	Fn5669(m, c, p)
	a = m.M
	b = m.StepsLeft
	az = 1
	bz = m.G1
	if bz == az {
		g = c
		h = p
		i = Z
		k = d
		j = az
		goto a
	}
	goto C
E:
	aC = c + 12
	bC = *(*int32)(unsafe.Add(a, uint32(aC)))
	H = bC
	I = aC
	goto F
G:
	m.StepsLeft = b - 1
	bE = Fn9191(m, H)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		g = c
		h = H
		i = I
		k = d
		j = 2
		goto a
	}
	q = bE
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	J = base.B2i32(q == 0)
	goto J
K:
	if J != 0 {
		ac = J
		goto g
	}
	aa = q & 3
	if aa != 0 {
		ac = aa
		goto g
	}
	ab = aa
	goto L
M:
	m.StepsLeft = b - 1
	Fn5669(m, c, q)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		g = c
		h = q
		i = ab
		k = d
		j = 3
		goto a
	}
	goto N
O:
	aD = c + 16
	bL = *(*int32)(unsafe.Add(a, uint32(aD)))
	K = bL
	z = aD
	goto P
Q:
	m.StepsLeft = b - 1
	bN = Fn9191(m, K)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = c
		h = K
		i = z
		k = d
		j = 4
		goto a
	}
	r = bN
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(z))) = r
	if r == 0 {
		l = c
		goto b
	}
	if r&3 != 0 {
		l = c
		goto b
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn5669(m, c, r)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		g = c
		h = r
		i = z
		k = d
		j = 5
		goto a
	}
	goto V
X:
	aE = c + 12
	ef = *(*float64)(unsafe.Add(a, uint32(aE)))
	af = aE
	X = base.F64_neg(ef)
	goto Y
Z:
	L = 0
	bV = m.G1
	if bV == 2 {
		goto ao
	}
	aq = X
	aF = L
	aG = L
	aH = L
ap:
	b3 = m.G1
	if b3 == 2 {
		goto aq
	}
	ag = L
ar:
	ca = m.G1
	if ca == 0 {
		goto as
	}
	O = aF
	P = aG
	ai = aH
at:
	cd = m.G1
	aJ = 0
	if base.B2i32(cd == aJ)|base.B2i32(ag == aJ) != 0 {
		goto au
	}
	n = O
av:
	cg = m.G1
	if cg == 0 {
		goto aw
	}
	aj = P
ax:
	ch = m.G1
	if ch == 0 {
		goto ay
	}
az:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(ag == 1) != 0 {
		goto aA
	}
c:
	cl = m.G1
	if cl == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cv = m.G1
	if cv == 1 {
		g = af
		h = ad
		i = ae
		k = X
		j = 6
		goto a
	}
	ak = aO
	goto aa
ao:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 20
	bZ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bZ)))
	eg = *(*float64)(unsafe.Add(a, uint32(N)))
	b0 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	aq = eg
	aF = b2
	aG = b0
	aH = b1
	goto ap
i:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aN
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*float64)(unsafe.Add(a, uint32(Q))) = aq
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = ai
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	aO = 0
	goto h
aq:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ag = b9
	goto ar
as:
	cb = m.G0
	ah = cb - 16
	m.G0 = ah
	m.StepsLeft = b - 1
	aI = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aI
	cc = *(*int32)(unsafe.Add(a, _consts[57]))
	O = aI
	P = cc
	ai = ah
	goto at
au:
	m.StepsLeft = b - 1
	ce = Fn5664(m, O, P, 4, 20)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aL = O
		aM = P
		aN = 0
		goto i
	}
	n = ce
	goto av
aw:
	*(*float64)(unsafe.Add(a, uint32(n+12))) = aq
	aj = base.B2i32(n == 0)
	goto ax
ay:
	if aj != 0 {
		goto c
	}
	if n&3 != 0 {
		goto c
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if ci&8 != 0 {
		goto c
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn10641(m, n)
	a = m.M
	b = m.StepsLeft
	aK = 1
	ck = m.G1
	if ck == aK {
		aL = n
		aM = aj
		aN = aK
		goto i
	}
	goto c
aB:
	m.G0 = ai + 16
	aO = n
	goto h
ab:
	al = 0
	cy = m.G1
	if cy == 2 {
		goto aC
	}
	f = t
	aQ = al
aD:
	cF = m.G1
	if cF == 2 {
		goto aE
	}
	aR = al
aF:
	cM = m.G1
	if cM == 0 {
		goto aG
	}
	R = aQ
	aS = al
aH:
	cN = m.G1
	if cN == 0 {
		goto aI
	}
	an = R
aJ:
	cP = m.G1
	aT = 0
	if base.B2i32(cP == aT)|base.B2i32(aR == aT) != 0 {
		goto aK
	}
	aU = an
aL:
	S = aU
f:
	cS = m.G1
	if cS == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c2 = m.G1
	if c2 == 1 {
		g = t
		h = u
		i = v
		k = w
		j = 7
		goto a
	}
	U = T
	goto ac
aC:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 8
	cC = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(aP)))
	cE = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	f = cD
	aQ = cE
	goto aD
aN:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = f
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = an
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 8
	T = 0
	goto d
aE:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aR = cL
	goto aF
aG:
	if f == 2 {
		goto aO
	}
	if f&1 != 0 {
		goto aP
	}
	R = 25239421
	aS = base.B2i32(f&254 == 14)
	goto aH
aO:
	T = 25240492
	goto d
aP:
	T = 25219080
	goto d
aI:
	if aS != 0 {
		S = R
		goto f
	}
	if f == 0 {
		goto j
	}
	if f&2 != 0 {
		goto j
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if cO&31 == 20 {
		S = R
		goto f
	}
j:
	if f == 6 {
		goto aQ
	}
	am = 25263229
aR:
	switch f {
	case 0, 6:
		S = am
		goto f
	default:
	}
	an = am
	goto aJ
aQ:
	am = 25257037
	goto aR
aK:
	m.StepsLeft = b - 1
	cQ = Fn10653(m, f)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aN
	}
	aU = cQ
	goto aL
aM:
	T = S
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	goto ae
af:
	c5 = m.G1
	if c5 == 2 {
		goto aS
	}
	ao = 25298746
	V = y
aT:
	dc = m.G1
	if dc == 2 {
		goto aU
	}
	aX = 0
aV:
	dj = m.G1
	if dj == 0 {
		goto aW
	}
aX:
	dl = m.G1
	aZ = 0
	if base.B2i32(dl == aZ)|base.B2i32(aX == aZ) != 0 {
		goto aY
	}
aZ:
	dn = m.G1
	if dn == 0 {
		goto a0
	}
a1:
	dx = m.G1
	if dx == 1 {
		g = U
		h = u
		i = v
		k = w
		j = 8
		goto a
	}
	goto ag
aS:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 8
	c9 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(aW)))
	db = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ao = da
	V = db
	goto aT
a2:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = ao
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = V
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 8
	goto a1
aU:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aX = di
	goto aV
aW:
	dk = m.G0
	aY = dk - 16
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = V
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5127(m, ao, V)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto a2
	}
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(A))) = ap ^ 8192
	goto ak
al:
	dB = m.G1
	if dB == 2 {
		goto a3
	}
	W = A
a4:
	dI = m.G1
	dJ = m.G1
	if dJ == 2 {
		goto a5
	}
	a2 = 0
a6:
	if base.B2i32(dI == 0)|base.B2i32(a2 == 0) != 0 {
		goto a7
	}
	a3 = W
a8:
	dS = m.G1
	if dS == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d3 = m.G1
	if d3 == 1 {
		g = A
		h = ap
		i = a1
		k = a7
		j = 9
		goto a
	}
	a6 = a5
	goto am
a3:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	W = dH
	goto a4
ba:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + a4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = W
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + a4
	a5 = 0
	goto k
a5:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	a2 = dP
	goto a6
a7:
	m.StepsLeft = b - 1
	dQ = Fn4255(m, W)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto ba
	}
	a3 = dQ
	goto a8
a9:
	a5 = a3
	goto k
an:
	m.G0 = y + 16
	m.StepsLeft = b
	return l
}
func Fn9270(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bb, bc, bd, be, bf, k, bg, bh, bi, bj, bk, bl, bm, c, g int32
	var d, z, aC, aD, A, bn, bo, bp, bq, br, bs, bt, h, bu, bv, aE int32
	var u, i, bw, bx, aF, aG, Z, D, f, by, E, aa, ab, bz, aH, bA int32
	var bB, aI, bC, aJ, bD, ac, bE, ad, j, bF, aK, B, e, bG, F, bH int32
	var bI, aL, bJ, ae, bK, v, bL, G, bM, bN, H, bO, bP, bQ, bR, bS int32
	var bT, aM, bU, bV, I, af, bW, bX, bY, bZ, b0, b1, b2, b3, aN, b4 int32
	var b5, aO, b6, b7, b8, b9, ca, cb, cc, aP, cd, ce, cf, aQ, cg, ag int32
	var ch, aR, J, aS, ci, K, ah, ai, cj, ck, cl, L, aT, aU, cm, aV int32
	var aW, aX, aY, N, aZ, O, cn, co, a0, P, Q, cp, cq, cr, cs, ct int32
	var cu, aj, cv, cw, cx, ak, al, am, cy, cz, cA, cB, cC, cD, cE, cF int32
	var a1, cG, cH, cI, cJ, cK, cL, cM, cN, an, cO, cP, cQ, cR, R, a2 int32
	var ao, ap, cS, S, cT, aq, cU, cV, cW, cX, cY, w, cZ, c0, c1, c2 int32
	var c3, c4, ar, as, at, T, a3, a4, c5, c6, c7, c8, c9, da, db, a5 int32
	var dc, dd, au, a6, av, aw, de, a7, df, dg, a8, dh, di, dj, dk, dl int32
	var dm, dn, x, do, dp, dq, a9, dr, ba, ax, ay, az, aA, aB, ds, C int32
	var U, V, W, X, Y, dt, du, dv, l, n, o, p, q, r, s, dw int32
	var dx, dy, dz, dA, dB, t, dC, dD, dE int32
	_ = cG
	y = 0
	bb = m.G1
	if bb == 2 {
		goto g
	}
	c = l0
	g = l1
	d = l2
	z = y
	aC = y
	aD = y
	A = y
h:
	bn = m.G1
	if bn == 2 {
		goto i
	}
	h = y
j:
	bu = m.G1
	if bu == 0 {
		goto k
	}
	u = aC
	i = aD
l:
	bw = m.G1
	if bw == 0 {
		goto m
	}
	Z = z
	D = u
	f = A
n:
	by = m.G1
	if by == 0 {
		goto o
	}
	ab = Z
p:
	bz = m.G1
	aH = 0
	if base.B2i32(bz == aH)|base.B2i32(h == aH) != 0 {
		goto q
	}
r:
	bB = m.G1
	if bB == 0 {
		goto s
	}
	aI = ab
t:
	bC = m.G1
	if bC == 0 {
		goto u
	}
	ad = aI
	j = D
v:
	bF = m.G1
	if bF == 0 {
		goto w
	}
	B = g
	e = ad
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
	F = c
z:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	ae = F
B:
	bK = m.G1
	if bK == 0 {
		ax = ae
		ay = B
		az = d
		aA = e
		aB = f
		goto c
	}
	v = ae
C:
	bL = m.G1
	if bL != 0 {
		goto D
	}
	G = base.B2i32(uint32(e) < 4261412864)
E:
	bM = m.G1
	if bM == 0 {
		goto F
	}
	H = G
G:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
	ag = H
I:
	ch = m.G1
	if ch == 0 {
		goto J
	}
	K = v
	ah = ag
	ai = f
K:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
M:
	cl = m.G1
	if cl == 0 {
		goto N
	}
	L = K
	aT = ah
	aU = ai
O:
	cm = m.G1
	if cm == 0 {
		goto P
	}
	aX = aT
	aY = aU
Q:
	N = L
	aZ = aX
	O = aY
R:
	cn = m.G1
	if cn == 0 {
		goto S
	}
	P = aZ
	Q = d
T:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
V:
	R = N
	a2 = P
	ao = Q
	ap = O
W:
	cS = m.G1
	if cS != 0 {
		goto X
	}
	S = i + 4
Y:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
	ba = R
aa:
	ax = ba
	ay = S
	az = ao
	aA = e
	aB = ap
c:
	ds = m.G1
	if ds == 0 {
		goto ab
	}
	C = ax
	U = ay
	V = az
	W = aA
	X = j
	Y = aB
b:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(h == 6) != 0 {
		goto ac
	}
ad:
	dv = m.G1
	if dv == 0 {
		goto ae
	}
	m.StepsLeft = b
	return
g:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 28
	bf = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = bg
	g = bm
	d = bh
	z = bi
	aC = bj
	aD = bk
	A = bl
	goto h
a:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = s
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = r
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 28
	m.StepsLeft = b
	return
i:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	h = bt
	goto j
k:
	bv = m.G0
	aE = bv - 16
	m.G0 = aE
	u = base.B2i32(c == 0)
	i = aE
	goto l
m:
	if u != 0 {
		C = c
		U = g
		V = d
		W = z
		X = u
		Y = A
		goto b
	}
	if c&3 != 0 {
		C = c
		U = g
		V = d
		W = z
		X = u
		Y = A
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx&31 != 12 {
		C = c
		U = g
		V = d
		W = z
		X = u
		Y = A
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aG = aF & -2
	Z = aG
	D = aG
	f = aF
	goto n
o:
	E = Z
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 27874220 {
		aI = E
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if aa != 0 {
		E = aa
		goto af
	}
	ab = aa
	goto p
q:
	m.StepsLeft = b - 1
	Fn5139(m, D, 27874220)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		l = c
		n = g
		o = d
		p = ab
		q = D
		r = f
		s = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aJ = c + 20
	if f&1 == 0 {
		goto ag
	}
	ac = aJ
ah:
	bE = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	ad = ac
	j = base.B2i32(bE == 0)
	goto v
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ac = bD
	goto ah
w:
	if j != 0 {
		ax = c
		ay = g
		az = d
		aA = ad
		aB = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	B = base.B2i32(aK&2048 == 0)
	e = aK
	goto x
y:
	if B != 0 {
		v = c
		goto C
	}
	F = i + 4
	goto z
A:
	m.StepsLeft = b - 1
	bI = Fn9271(m, F)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bJ = m.G1
	if bJ == aL {
		l = F
		n = B
		o = d
		p = e
		q = j
		r = f
		s = aL
		goto a
	}
	ae = bI
	goto B
D:
	G = B
	goto E
F:
	if G != 0 {
		L = v
		aT = G
		aU = f
		goto O
	}
	bN = *(*int32)(unsafe.Add(a, _consts[58]))
	H = bN
	goto G
H:
	bP = m.G1
	if bP == 2 {
		goto ai
	}
	I = v
	af = H
aj:
	bW = m.G1
	bX = m.G1
	if bX == 2 {
		goto ak
	}
	aN = 0
al:
	if base.B2i32(bW == 0)|base.B2i32(aN == 0) != 0 {
		goto am
	}
	aO = I
an:
	b6 = m.G1
	if b6 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cg = m.G1
	if cg == 1 {
		l = v
		n = H
		o = d
		p = e
		q = j
		r = f
		s = 2
		goto a
	}
	ag = aQ
	goto I
ai:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aM)))
	bV = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	I = bU
	af = bV
	goto aj
ap:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = I
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = af
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 8
	aQ = 0
	goto d
ak:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aN = b3
	goto al
am:
	m.StepsLeft = b - 1
	b4 = Fn10723(m, I, af, 2)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ap
	}
	aO = b4
	goto an
ao:
	aQ = aO
	goto d
J:
	aR = 1
	J = ag>>(uint(aR)%32) + aR
	aS = base.B2i32(uint32(J) < 1073741824)
	if uint32(J) < 1073741824 {
		N = v
		aZ = aS
		O = J
		goto R
	}
	ci = *(*int32)(unsafe.Add(a, _consts[12]))
	K = ci
	ah = aS
	ai = J
	goto K
L:
	m.StepsLeft = b - 1
	Fn5099(m, K, 25195290, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		l = K
		n = ah
		o = d
		p = e
		q = j
		r = ai
		s = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(L))) = e&-2049 + 33554432
	aV = 127
	aW = base.B2i32(uint32(e) < 4227858432)
	if uint32(e) < 4227858432 {
		R = L
		a2 = aW
		ao = d
		ap = aV
		goto W
	}
	aX = aW
	aY = aV
	goto Q
S:
	co = *(*int32)(unsafe.Add(a, _consts[58]))
	a0 = 1
	P = O<<(uint(a0)%32) | a0
	Q = co
	goto T
U:
	cq = m.G1
	if cq == 2 {
		goto aq
	}
	ak = N
	al = Q
	am = P
ar:
	cy = m.G1
	cz = m.G1
	if cz == 2 {
		goto as
	}
	a1 = 0
at:
	if base.B2i32(cy == 0)|base.B2i32(a1 == 0) != 0 {
		goto au
	}
e:
	cR = m.G1
	if cR == 1 {
		l = N
		n = P
		o = Q
		p = e
		q = j
		r = O
		s = 4
		goto a
	}
	goto V
aq:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	cw = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = cv
	al = cw
	am = cx
	goto ar
av:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 12
	goto e
as:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	a1 = cF
	goto at
au:
	m.StepsLeft = b - 1
	cG = Fn10743(m, ak, al, am)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto av
	}
	goto e
X:
	S = a2
	goto Y
Z:
	aq = 0
	cU = m.G1
	if cU == 2 {
		goto aw
	}
	ar = 4375
	as = S
	at = 4376
	T = R
	a3 = aq
	a4 = aq
ax:
	c5 = m.G1
	if c5 == 2 {
		goto ay
	}
	a5 = aq
az:
	dc = m.G1
	if dc == 0 {
		goto aA
	}
	av = a3
	aw = a4
aB:
	de = m.G1
	a7 = 0
	if base.B2i32(de == a7)|base.B2i32(a5 == a7) != 0 {
		goto aC
	}
	a8 = T
aD:
	dh = m.G1
	if dh == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dr = m.G1
	if dr == 1 {
		l = R
		n = S
		o = ao
		p = e
		q = j
		r = ap
		s = 5
		goto a
	}
	ba = a9
	goto aa
aw:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 24
	cY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(w)))
	c0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ar = cZ
	as = c0
	at = c1
	T = c2
	a3 = c4
	a4 = c3
	goto ax
aF:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = av
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 24
	a9 = 0
	goto f
ay:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	a5 = db
	goto az
aA:
	dd = m.G0
	au = dd - 16
	m.G0 = au
	m.StepsLeft = b - 1
	a6 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a6
	av = a6
	aw = au
	goto aB
aC:
	m.StepsLeft = b - 1
	df = Fn5316(m, av, ar, as, at, T)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aF
	}
	a8 = df
	goto aD
aE:
	m.G0 = aw + 16
	a9 = a8
	goto f
ab:
	m.G0 = i + 16
	m.StepsLeft = b
	return
ac:
	m.StepsLeft = b - 1
	Fn5140(m, C, 25185429)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		l = C
		n = U
		o = V
		p = W
		q = X
		r = Y
		s = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9299(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bb, bc, bd, be, bf, v, bg, bh, bi, bj, bk, w, av, W, n int32
	var f, bl, bm, bn, bo, bp, bq, br, e, bs, bt, aw, X, ax, bu, bv int32
	var G, bw, bx, Y, ay, by, az, bz, bA, H, aA, aB, aC, bB, aD, aE int32
	var Z, I, bC, aF, J, bD, bE, bF, bG, bH, q, bI, bJ, bK, bL, bM int32
	var bN, K, aa, ab, ac, ad, aG, bO, bP, bQ, bR, bS, bT, bU, aH, bV int32
	var bW, ae, bX, aI, bY, bZ, aJ, b0, b1, b2, b3, b4, b5, b6, r, b7 int32
	var b8, b9, aK, ca, af, cb, c, aL, L, cc, s, cd, N, O, P, ce int32
	var aM, cf, aN, cg, ch, aO, x, Q, ci, aP, ag, cj, aQ, aR, R, ck int32
	var ah, cl, cm, cn, co, cp, y, cq, cr, cs, ct, cu, ai, aj, S, aS int32
	var aT, cv, cw, cx, cy, cz, cA, cB, aU, cC, cD, ak, aV, cE, cF, cG int32
	var al, am, cH, aW, cI, cJ, aX, cK, cL, cM, cN, cO, cP, cQ, z, cR int32
	var cS, cT, aY, cU, d, cV, aZ, cW, a0, cX, a1, T, U, cY, cZ, c0 int32
	var an, c1, c2, a2, a3, ao, o, p, c3, V, ap, aq, c4, c5, c6, ar int32
	var c7, c8, as, c9, a4, da, A, a5, a6, db, dc, dd, de, df, dg, dh int32
	var di, at, dj, t, B, C, D, E, dk, dl, dm, au, a7, a8, a9, ba int32
	var dn, do, dp, g, h, i, j, k, l, dq, dr, ds, dt, du, dv, F int32
	var dw, dx, dy int32
	_ = dc
	u = 0
	bb = m.G1
	if bb == 2 {
		goto g
	}
	w = l0
	av = u
	W = u
	n = u
	f = u
h:
	bl = m.G1
	if bl == 2 {
		goto i
	}
	e = u
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	G = av
l:
	bw = m.G1
	if bw == 0 {
		goto m
	}
	Z = G
	I = W
n:
	bC = m.G1
	aF = 0
	if base.B2i32(bC == aF)|base.B2i32(e == aF) != 0 {
		goto o
	}
	af = w
p:
	cb = m.G1
	if cb == 0 {
		goto q
	}
	c = af
	aL = Z
	L = I
r:
	cc = m.G1
	if cc != 0 {
		goto s
	}
	s = base.B2i32(c == 0)
t:
	cd = m.G1
	if cd == 0 {
		goto u
	}
	O = s
	P = L
v:
	ce = m.G1
	if O != 0 {
		goto w
	}
	aM = 1
x:
	if aM != 0 {
		goto y
	}
z:
	ch = m.G1
	if ch == 0 {
		goto A
	}
	R = O
B:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	d = P
D:
	cV = m.G1
	if cV == 0 {
		goto E
	}
	T = R
	U = n
F:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	an = T
H:
	c1 = m.G1
	if c1 == 0 {
		goto I
	}
	ao = an
	o = U
	p = f
J:
	c3 = m.G1
	if c3 == 0 {
		goto K
	}
	aq = ao
L:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
N:
	c6 = m.G1
	if c6 == 0 {
		goto O
	}
	ar = aq
P:
	c7 = m.G1
	c8 = m.G1
	if c8 != 0 {
		goto Q
	}
	as = c + 20
	if p&1 != 0 {
		goto R
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(as)))
	a4 = c9
S:
	da = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	A = as
	a5 = base.B2i32(da != 27874284)
T:
	if a5 != 0 {
		goto U
	}
	a6 = 1
V:
	if a6 != 0 {
		goto W
	}
X:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 6) != 0 {
		goto Y
	}
Z:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
	at = c
ab:
	dj = m.G1
	if dj == 0 {
		goto ac
	}
	t = at
	B = A
	C = d
	D = o
	E = p
c:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 8) != 0 {
		goto ad
	}
ae:
	dm = m.G1
	if dm == 0 {
		goto af
	}
	au = t
	a7 = B
	a8 = C
	a9 = D
	ba = E
ag:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 9) != 0 {
		goto ah
	}
ai:
	dp = m.G1
	if dp == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	bh = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = bg
	av = bk
	W = bh
	n = bi
	f = bj
	goto h
a:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = l
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = k
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 20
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
	e = br
	goto j
k:
	bt = m.G0
	aw = 16
	X = bt - aw
	m.G0 = X
	m.StepsLeft = b - 1
	ax = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ax
	bu = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	m.StepsLeft = b - 1
	bv = Fn10862(m, bu)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + aw
	G = base.B2i32(bv != 0)
	goto l
m:
	if G != 0 {
		c = w
		aL = G
		L = W
		goto r
	}
	bx = m.G0
	Y = bx - 16
	m.G0 = Y
	m.StepsLeft = b - 1
	ay = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ay
	by = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	az = Fn10886(m, by)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto ak
	}
	H = 0
al:
	m.G0 = Y + 16
	aA = 0
	aB = base.B2i32(H&1 == aA)
	if aB == aA {
		goto am
	}
	m.StepsLeft = b - 1
	bB = Fn10035(m, H)
	a = m.M
	b = m.StepsLeft
	aD = aB
	aE = bB
an:
	Z = aD
	I = aE
	goto n
ak:
	bz = *(*int32)(unsafe.Add(a, uint32(az+8)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+32)))
	H = bA
	goto al
am:
	aC = H << 8
	aD = aC
	aE = aC | 14
	goto an
o:
	J = 0
	bD = m.G1
	if bD == 2 {
		goto ao
	}
	K = w
	aa = I
	ab = J
	ac = J
	ad = 4435
	aG = J
ap:
	bO = m.G1
	if bO == 2 {
		goto aq
	}
	aH = J
ar:
	bV = m.G1
	if bV == 0 {
		goto as
	}
	ae = aG
at:
	bX = m.G1
	aI = 0
	if base.B2i32(bX == aI)|base.B2i32(aH == aI) != 0 {
		goto au
	}
	aJ = K
av:
	b0 = m.G1
	if b0 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ca = m.G1
	if ca == 1 {
		g = w
		h = Z
		i = I
		j = n
		k = f
		l = 0
		goto a
	}
	af = aK
	goto p
ao:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 24
	bH = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+20))
	K = bI
	aa = bJ
	ab = bK
	ac = bL
	ad = bM
	aG = bN
	goto ap
ax:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ae
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 24
	aK = 0
	goto d
aq:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aH = bU
	goto ar
as:
	m.StepsLeft = b - 1
	bW = Fn5310(m)
	a = m.M
	b = m.StepsLeft
	ae = bW
	goto at
au:
	m.StepsLeft = b - 1
	bY = Fn4933(m, K, aa, ab, ac, ad, ae)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ax
	}
	aJ = bY
	goto av
aw:
	aK = aJ
	goto d
q:
	m.StepsLeft = b
	return af
s:
	s = aL
	goto t
u:
	if s != 0 {
		t = c
		B = s
		C = L
		D = n
		E = f
		goto c
	}
	if c&3 != 0 {
		t = c
		B = s
		C = L
		D = n
		E = f
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N&2048 != 0 {
		t = c
		B = s
		C = N
		D = n
		E = f
		goto c
	}
	O = base.B2i32(N&16415 != 16389)
	P = N
	goto v
w:
	aM = ce
	goto x
y:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(e == 1) != 0 {
		goto ay
	}
az:
	goto z
ay:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cg = m.G1
	if cg == aN {
		g = c
		h = O
		i = P
		j = n
		k = f
		l = aN
		goto a
	}
	goto az
A:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	x = c + 4
b:
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q == 0 {
		goto aA
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if ci&8220 != 0 {
		goto aB
	}
	aQ = Q
aC:
	aR = aQ
aD:
	R = aR
	goto B
e:
	switch c {
	case 0:
		x = 28518452
		goto b
	default:
	case 2:
		goto aE
	case 6:
		goto aF
	}
	if c&1 != 0 {
		goto aG
	}
	aO = 28520028
aH:
	x = aO
	goto b
aF:
	x = 28518448
	goto b
aE:
	x = 28518444
	goto b
aG:
	aO = 28518380
	goto aH
aA:
	aR = 0
	goto aD
aB:
	aP = Q
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(aP+20)))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if cj&8220 != 0 {
		aP = ag
		goto aI
	}
	aQ = ag
	goto aC
C:
	ah = 0
	cl = m.G1
	if cl == 2 {
		goto aJ
	}
	ai = R
	aj = 24
	S = 27874220
	aS = ah
	aT = ah
aK:
	cv = m.G1
	if cv == 2 {
		goto aL
	}
	aU = ah
aM:
	cC = m.G1
	if cC == 0 {
		goto aN
	}
	al = aS
	am = aT
aO:
	cH = m.G1
	aW = 0
	if base.B2i32(cH == aW)|base.B2i32(aU == aW) != 0 {
		goto aP
	}
	aX = S
aQ:
	cK = m.G1
	if cK == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cU = m.G1
	if cU == 1 {
		g = c
		h = R
		i = P
		j = n
		k = f
		l = 2
		goto a
	}
	d = aY
	goto D
aJ:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 20
	cp = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ai = cq
	aj = cr
	S = cs
	aS = cu
	aT = ct
	goto aK
aS:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ai
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = al
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 20
	aY = 0
	goto f
aL:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aU = cB
	goto aM
aN:
	cD = m.G0
	ak = cD - 16
	m.G0 = ak
	m.StepsLeft = b - 1
	aV = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aV
	cE = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+12)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF+328)))
	al = cG
	am = ak
	goto aO
aP:
	m.StepsLeft = b - 1
	cI = Fn5676(m, al, ai, aj, S)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aS
	}
	aX = cI
	goto aQ
aR:
	m.G0 = am + 16
	aY = aX
	goto f
E:
	aZ = d + 20
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	a0 = cW & 1
	if a0 != 0 {
		goto aT
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = cX
aU:
	T = a1
	U = a0
	goto F
aT:
	a1 = aZ
	goto aU
G:
	m.StepsLeft = b - 1
	cZ = Fn9503(m, T, 27874292, 0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		g = c
		h = T
		i = d
		j = U
		k = f
		l = 3
		goto a
	}
	an = cZ
	goto H
I:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c2&31 != 12 {
		au = c
		a7 = an
		a8 = d
		a9 = U
		ba = f
		goto ag
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a3 = a2 & -2
	ao = a3
	o = a3
	p = a2
	goto J
K:
	V = ao
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 27874220 {
		ar = V
		goto P
	}
	ap = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if ap != 0 {
		V = ap
		goto aV
	}
	aq = ap
	goto L
M:
	m.StepsLeft = b - 1
	Fn5139(m, o, 27874220)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		g = c
		h = aq
		i = d
		j = o
		k = p
		l = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	A = ar
	a5 = ar
	goto T
R:
	a4 = as
	goto S
U:
	a6 = c7
	goto V
W:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 5) != 0 {
		goto aW
	}
aX:
	goto X
aW:
	m.StepsLeft = b - 1
	dc = Fn9300(m, d)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		g = c
		h = A
		i = d
		j = o
		k = p
		l = 5
		goto a
	}
	goto aX
Y:
	m.StepsLeft = b - 1
	Fn9270(m, c, 4437, d)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		g = c
		h = A
		i = d
		j = o
		k = p
		l = 6
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	dh = Fn9290(m, c, d)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		g = c
		h = A
		i = d
		j = o
		k = p
		l = 7
		goto a
	}
	at = dh
	goto ab
ac:
	m.StepsLeft = b
	return at
ad:
	m.StepsLeft = b - 1
	Fn5243(m, t)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		g = t
		h = B
		i = C
		j = D
		k = E
		l = 8
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	Fn5140(m, au, 25185429)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		g = au
		h = a7
		i = a8
		j = a9
		k = ba
		l = 9
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9410(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bK, bL, bM, bN, bO, d, bP, bQ, bR, bS, bT, bU, bV, bW, E int32
	var j, aB, aC, aD, aE, aF, W, bX, bY, bZ, b0, b1, b2, b3, k, b4 int32
	var b5, F, X, aG, aH, c, G, e, H, I, b6, aI, Y, aJ, aK, aL int32
	var Z, b7, b8, aM, b9, aa, ab, J, p, K, ca, aN, cb, cc, f, cd int32
	var ce, aO, cf, cg, ch, ci, cj, aP, ck, cl, L, aQ, cm, cn, ac, co int32
	var cp, cq, cr, cs, ct, cu, cv, aR, cw, cx, aS, cy, cz, cA, cB, cC int32
	var cD, cE, aT, cF, cG, cH, aU, aV, cI, g, cJ, l, cK, cL, y, cM int32
	var z, cN, cO, cP, cQ, cR, N, cS, cT, cU, cV, A, aW, aX, aY, cW int32
	var cX, cY, cZ, c0, c1, c2, aZ, c3, c4, a0, a1, a2, a3, c5, a4, a5 int32
	var a6, c6, c7, c8, ad, a7, ae, af, ag, a8, a9, ah, c9, ba, da, db int32
	var dc, dd, de, df, dg, dh, O, di, dj, dk, bb, dl, ai, dm, q, B int32
	var dn, bc, P, Q, do, bd, be, dp, aj, dq, dr, ds, dt, du, ak, dv int32
	var dw, dx, C, bf, bg, dy, dz, dA, dB, dC, dD, dE, bh, dF, bi, dG int32
	var R, S, dH, bj, al, dI, dJ, n, dK, am, bk, dL, bl, bm, dM, dN int32
	var dO, dP, dQ, dR, an, dS, dT, dU, bn, dV, bo, bp, ao, dW, ap, T int32
	var dX, bq, dY, dZ, d0, d1, d2, br, bs, aq, o, ar, U, d3, d4, as int32
	var d5, bt, at, au, bu, d6, D, d7, d8, V, d9, av, ea, bv, bw, bx int32
	var by, bz, bA, aw, eb, ax, bB, ay, bC, bD, bE, ec, ed, ee, ef, eg int32
	var eh, ei, ej, az, ek, el, em, en, eo, ep, eq, bF, er, bG, es, aA int32
	var et, bH, bI, eu, ev, ew, ex, ey, ez, eA, bJ, eB, eC, eD, eE, eF int32
	var eG, eH, r, s, t, u, v, w, x, eI, eJ, eK, eL, eM, eN, h int32
	var eO, eP, eQ int32
	_ = dY
	i = 0
	bK = m.G1
	if bK == 2 {
		goto g
	}
	E = l0
	j = l1
	aB = i
	aC = i
	aD = i
	aE = i
	aF = i
	W = i
h:
	bX = m.G1
	if bX == 2 {
		goto i
	}
	k = i
j:
	b4 = m.G1
	if b4 == 0 {
		goto k
	}
	c = aB
	G = aC
	e = aD
	H = aE
	I = aF
l:
	b6 = m.G1
	if b6 == 0 {
		goto m
	}
	ab = G
	J = H
	p = I
	K = W
n:
	ca = m.G1
	aN = 0
	if base.B2i32(ca == aN)|base.B2i32(k == aN) != 0 {
		goto o
	}
	f = ab
p:
	cd = m.G1
	if cd == 0 {
		goto q
	}
r:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	g = J
t:
	cJ = m.G1
	if cJ != 0 {
		goto u
	}
	l = base.B2i32(g == 0)
v:
	cK = m.G1
	if cK == 0 {
		goto w
	}
	y = e
x:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
	ai = j
z:
	dm = m.G1
	if dm == 0 {
		aq = ai
		o = f
		ar = y
		U = p
		goto A
	}
	q = ai
	B = y
B:
	dn = m.G1
	if dn == 0 {
		goto C
	}
	P = f
	Q = p
D:
	do = m.G1
	if do|P == 0 {
		goto E
	}
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	bo = P
G:
	bp = q
	ao = bo
H:
	dW = m.G1
	if dW == 0 {
		goto I
	}
	ap = bp
	T = ao
J:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	d0 = m.G1
	if d0 == 0 {
		goto M
	}
	br = T
	bs = Q
N:
	aq = ap
	o = br
	ar = B
	U = bs
A:
	d3 = m.G1
	if d3 != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = U
	d4 = m.G0
	as = d4 - 16
	m.G0 = as
	if o == 0 {
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[35]))
	if d5 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn12770(m, o)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = as + 16
	av = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av
	ea = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(av+20))) = ea
	if g != 0 {
		ax = aq
		bB = o
		ay = av
		bC = g
		bD = U
		bE = l
		goto Q
	}
	bv = 1
R:
	bw = aq
	bx = o
	by = g
	bz = U
	bA = l
	aw = bv
S:
	eb = m.G1
	if eb == 0 {
		goto T
	}
	ax = bw
	bB = bx
	ay = aw
	bC = by
	bD = bz
	bE = bA
Q:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(k == 5) != 0 {
		goto U
	}
V:
	eH = m.G1
	if eH == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 32
	bO = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = bP
	j = bW
	aB = bQ
	aC = bR
	aD = bS
	aE = bT
	aF = bU
	W = bV
	goto h
a:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = x
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = w
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 32
	m.StepsLeft = b
	return 0
i:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	k = b3
	goto j
k:
	b5 = m.G0
	F = b5 - 48
	m.G0 = F
	X = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = X
	aG = X + 20
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = aH
	c = F
	G = aG
	e = X
	H = base.B2i32(E&3 == 0)
	I = aH
	goto l
m:
	aI = 0
	if H == aI {
		bw = j
		bx = G
		by = H
		bz = I
		bA = W
		aw = aI
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = I | 8
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y
	aJ = 12
	aK = *(*int32)(unsafe.Add(a, uint32(e+aJ)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e+28)))
	Z = *(*int32)(unsafe.Add(a, uint32(aL+16)))
	b7 = *(*int32)(unsafe.Add(a, uint32(Z+44)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aL+aJ)))
	aM = base.B2i32(b7 != b8)
	if aM == Y {
		goto X
	}
	aa = Y
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aa
	ab = aa
	J = aM
	p = aK
	K = Z
	goto n
X:
	b9 = *(*int32)(unsafe.Add(a, uint32(Z+48)))
	aa = b9
	goto Y
o:
	m.StepsLeft = b - 1
	cb = Fn5838(m, 98328)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		r = j
		s = ab
		t = e
		u = J
		v = p
		w = K
		x = 0
		goto a
	}
	f = cb
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	goto r
s:
	aO = 0
	cf = m.G1
	if cf == 2 {
		goto Z
	}
	L = f
	aQ = aO
aa:
	cm = m.G0
	cn = m.G1
	if cn != 0 {
		goto ab
	}
	ac = cm
ac:
	co = m.G1
	cp = m.G1
	if cp == 2 {
		goto ad
	}
	aR = aO
ae:
	if base.B2i32(co == 0)|base.B2i32(aR == 0) != 0 {
		goto af
	}
	aS = L
ag:
	cy = m.G1
	if cy == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aV = 1
	cI = m.G1
	if cI == aV {
		r = j
		s = f
		t = e
		u = J
		v = p
		w = K
		x = aV
		goto a
	}
	g = aU
	goto t
ai:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = L
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = ac
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 8
	aU = 0
	goto d
Z:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aP)))
	cl = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	L = ck
	aQ = cl
	goto aa
ab:
	ac = aQ
	goto ac
ad:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aR = cv
	goto ae
af:
	m.StepsLeft = b - 1
	cw = Fn12435(m, L)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto ai
	}
	aS = cw
	goto ag
ah:
	m.G0 = ac
	aU = aS
	goto d
u:
	l = K
	goto v
w:
	if l != 0 {
		q = j
		B = e
		goto B
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	y = cL
	goto x
y:
	z = 0
	cN = m.G1
	if cN == 2 {
		goto aj
	}
	A = y
	aW = z
	aX = z
	aY = z
ak:
	cW = m.G1
	if cW == 2 {
		goto al
	}
	aZ = z
am:
	c3 = m.G1
	c4 = m.G1
	if c4 != 0 {
		goto an
	}
	a0 = 12
	a1 = *(*int32)(unsafe.Add(a, uint32(A+a0)))
	a2 = 16
	a3 = a1 + a2
	c5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(A+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+a2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(a6+44)))
	c7 = *(*int32)(unsafe.Add(a, uint32(a5+a0)))
	if c6 == c7 {
		goto ao
	}
	ad = a4
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(a1+20)))
	ae = c5
	af = a7
	ag = ad
	a8 = base.B2i32(ad == a7)
aq:
	if a8 != 0 {
		goto ar
	}
	a9 = 1
as:
	ah = 0
	c9 = m.G1
	if base.B2i32(c9 == ah)|base.B2i32(aZ == ah) != 0 {
		goto at
	}
	ba = ah
au:
	if ba != 0 {
		goto av
	}
aw:
	db = m.G1
	if db == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dl = m.G1
	if dl == 1 {
		r = j
		s = f
		t = y
		u = g
		v = p
		w = l
		x = 2
		goto a
	}
	ai = bb
	goto z
aj:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 16
	cR = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(N)))
	cT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(N)+12))
	A = cS
	aW = cV
	aX = cT
	aY = cU
	goto ak
ay:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(O))) = A
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ae
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	bb = 0
	goto e
al:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aZ = c2
	goto am
an:
	ae = aW
	af = aX
	ag = aY
	a8 = z
	goto aq
ao:
	c8 = *(*int32)(unsafe.Add(a, uint32(a6+48)))
	ad = c8
	goto ap
ar:
	a9 = c3
	goto as
at:
	ba = a9
	goto au
av:
	m.StepsLeft = b - 1
	Fn11525(m, A, af, ag)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto ay
	}
	goto aw
ax:
	bb = ae
	goto e
C:
	bc = c + 16
	*(*int32)(unsafe.Add(a, uint32(B+12))) = bc
	P = base.B2i32(q+1073741824 < 0)
	Q = bc
	goto D
E:
	bd = 1
	be = q << (uint(bd) % 32)
	bp = be
	ao = be | bd
	goto H
F:
	aj = 0
	dq = m.G1
	if dq == 2 {
		goto az
	}
	C = q
	bf = aj
	bg = aj
aA:
	dy = m.G1
	if dy == 2 {
		goto aB
	}
	bh = aj
aC:
	dF = m.G1
	if dF == 0 {
		goto aD
	}
	R = bf
	S = bg
aE:
	dH = m.G1
	bj = 0
	if base.B2i32(dH == bj)|base.B2i32(bh == bj) != 0 {
		goto aF
	}
	n = R
aG:
	dK = m.G1
	if dK == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dV = m.G1
	if dV == 1 {
		r = q
		s = P
		t = B
		u = g
		v = Q
		w = l
		x = 3
		goto a
	}
	bo = bn
	goto G
az:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 12
	du = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(ak)))
	dw = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	C = dv
	bf = dw
	bg = dx
	goto aA
aI:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(an))) = C
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = S
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 12
	bn = 0
	goto f
aB:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bh = dE
	goto aC
aD:
	bi = C >> 31
	dG = *(*int32)(unsafe.Add(a, _consts[16]))
	R = dG
	S = bi ^ C - bi
	goto aE
aF:
	al = 1
	m.StepsLeft = b - 1
	dI = Fn4236(m, R, al, al)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == al {
		goto aI
	}
	n = dI
	goto aG
aH:
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if am&16384 != 0 {
		goto aJ
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n+16)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = S
	bl = am
	bm = 1
aK:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = bm
	if C < 0 {
		goto aL
	}
aM:
	bn = n
	goto f
aJ:
	bk = am&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	bl = bk
	bm = S
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(n))) = bl & -8193
	goto aM
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	ap = 0
	T = c + 12
	goto J
K:
	bq = 1
	m.StepsLeft = b - 1
	dY = Fn11135(m, E, bq, T, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == bq {
		r = ap
		s = T
		t = B
		u = g
		v = Q
		w = l
		x = 4
		goto a
	}
	goto L
M:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	br = d2
	bs = d1
	goto N
O:
	bv = ar
	goto R
P:
	bt = *(*int32)(unsafe.Add(a, _consts[36]))
	if bt == 0 {
		goto aN
	}
	D = bt
aO:
	if D == 0 {
		V = D
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[37]))
	if d7 != 0 {
		V = D
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(D+328)))
	m.StepsLeft = b - 1
	Fn5763(m, d8, o)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b - 1
	d9 = Fn5645(m, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, d9, o)
	a = m.M
	b = m.StepsLeft
	goto c
aN:
	m.StepsLeft = b - 1
	at = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	au = 0
	if at == au {
		V = au
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if bu == 0 {
		V = au
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	D = d6
	goto aO
T:
	m.G0 = c + 48
	m.StepsLeft = b
	return aw
U:
	ed = m.G1
	if ed == 2 {
		goto aP
	}
	az = ay
aQ:
	ek = m.G1
	if ek == 2 {
		goto aR
	}
	bF = 0
aS:
	er = m.G1
	if er == 0 {
		goto aT
	}
	aA = az
aU:
	et = m.G1
	bH = 0
	if base.B2i32(et == bH)|base.B2i32(bF == bH) != 0 {
		goto aV
	}
aW:
	ev = m.G1
	if ev == 0 {
		goto aX
	}
aY:
	eG = m.G1
	if eG == 1 {
		r = ax
		s = bB
		t = ay
		u = bC
		v = bD
		w = bE
		x = 5
		goto a
	}
	goto V
aP:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	az = ej
	goto aQ
aZ:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bJ = 4
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + bJ
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = aA
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + bJ
	goto aY
aR:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bF = eq
	goto aS
aT:
	bG = *(*int32)(unsafe.Add(a, uint32(az+12)))
	*(*int32)(unsafe.Add(a, uint32(bG+16))) = ax
	es = *(*int32)(unsafe.Add(a, uint32(bG+8)))
	aA = es
	goto aU
aV:
	bI = 1
	m.StepsLeft = b - 1
	Fn12436(m, aA, bI)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == bI {
		goto aZ
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9733(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aD, aE, aF, aG, aH, i, aI, aJ, aK, aL, aM, aN, e, f, J int32
	var Y, Z, t, aO, aP, aQ, aR, aS, aT, aU, g, aV, aW, K, w, c int32
	var aX, aa, ab, ac, L, N, aY, ad, aZ, a0, O, a1, d, ae, a2, af int32
	var x, y, a3, ag, ah, z, A, a4, ai, a5, a6, aj, a7, ak, B, a8 int32
	var al, am, an, a9, ba, P, bb, bc, bd, ao, C, D, E, be, bf, bg int32
	var Q, bh, bi, ap, aq, j, R, u, bj, F, bk, bl, ar, bm, as, at int32
	var G, h, au, av, bn, bo, bp, aw, H, bq, ax, ay, br, bs, k, az int32
	var bt, bu, aA, S, bv, bw, bx, I, by, bz, bA, v, T, U, bB, bC int32
	var bD, bE, V, bF, bG, aB, W, X, aC, bH, bI, bJ, l, n, o, p int32
	var q, bK, bL, bM, bN, bO, bP, r, bQ, bR, bS int32
	s = 0
	aD = m.G1
	if aD == 2 {
		goto f
	}
	e = l0
	f = l1
	J = s
	Y = s
	Z = s
	t = s
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	g = s
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	w = Y
	c = Z
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	N = w
m:
	aY = m.G1
	ad = 0
	if base.B2i32(aY == ad)|base.B2i32(g == ad) != 0 {
		goto n
	}
	O = e
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
q:
	d = O
	ae = N
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	x = J
	y = ae
t:
	a3 = m.G1
	if a3 == 0 {
		goto u
	}
	z = x
	A = y
v:
	a4 = m.G1
	if z != 0 {
		goto w
	}
	ai = 1
x:
	if ai != 0 {
		goto y
	}
	B = A
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	C = z
	D = B
	E = t
B:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	Q = C
D:
	bh = m.G1
	if bh == 0 {
		goto E
	}
	aq = D
F:
	j = Q
	R = aq
	u = E
G:
	bj = m.G1
	if bj != 0 {
		goto H
	}
	F = base.B2i32(j == 3145728)
I:
	bk = m.G1
	bl = m.G1
	if bl != 0 {
		goto J
	}
	if F != 0 {
		aA = F
		S = R
		goto K
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = 127
	at = int32(uint32(bm)>>22) & as
	G = at
	h = ar
	au = base.B2i32(at != as)
L:
	if au != 0 {
		goto M
	}
	av = 1
N:
	if av != 0 {
		goto O
	}
	H = G
P:
	bq = m.G1
	if bq == 0 {
		goto Q
	}
	aA = H
	S = h
K:
	bv = m.G1
	if bv == 0 {
		goto R
	}
	I = aA
S:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
U:
	bA = m.G1
	if bA == 0 {
		goto V
	}
	v = I
	T = j
	U = S
b:
	bB = m.G1
	if bB == 0 {
		goto W
	}
	W = v
	X = T
	aC = U
X:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
Z:
	bJ = m.G1
	if bJ == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = aI
	f = aN
	J = aJ
	Y = aK
	Z = aL
	t = aM
	goto g
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = q
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = p
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 24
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
	g = aU
	goto i
j:
	aW = m.G0
	K = aW - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = e
	w = base.B2i32(e == 0)
	c = K
	goto k
l:
	if w != 0 {
		L = w
		goto c
	}
	aa = e & 3
	if aa != 0 {
		L = aa
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = base.B2i32(ab&31 == 5)
	if ab&31 == 5 {
		d = e
		ae = ac
		goto r
	}
	L = ac
c:
	N = L
	goto m
n:
	m.StepsLeft = b - 1
	aZ = Fn7699(m, e, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		l = e
		n = J
		o = N
		p = t
		q = 0
		goto a
	}
	O = aZ
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	x = af & 3145728
	y = af
	goto t
u:
	if x != 0 {
		j = x
		R = y
		u = t
		goto G
	}
	ag = 127
	ah = int32(uint32(y)>>22) & ag
	z = base.B2i32(ah != ag)
	A = ah
	goto v
w:
	ai = a4
	goto x
y:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 1) != 0 {
		goto ab
	}
	ak = A
ac:
	B = ak
	goto z
ab:
	m.StepsLeft = b - 1
	a6 = Fn4623(m, d)
	a = m.M
	b = m.StepsLeft
	aj = 1
	a7 = m.G1
	if a7 == aj {
		l = d
		n = z
		o = A
		p = t
		q = aj
		goto a
	}
	ak = a6
	goto ac
A:
	al = d + 16
	am = 0
	if B < am {
		P = am
		goto d
	}
	an = B & 16777215
	a9 = *(*int32)(unsafe.Add(a, _consts[59]))
	if a9 <= an {
		P = 0
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(an<<4)+uint32(_consts[60])))
	P = ba
d:
	bb = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bc&32 != 0 {
		goto ad
	}
	ao = al
ae:
	C = ao
	D = P
	E = bb
	goto B
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(al)))
	ao = bd
	goto ae
C:
	m.StepsLeft = b - 1
	bf = Fn9573(m, C, E, D)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		l = d
		n = C
		o = D
		p = E
		q = 2
		goto a
	}
	Q = bf
	goto D
E:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = Q | bi&-3145729
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = ap
	goto F
H:
	F = d
	goto I
J:
	G = F
	h = R
	au = u
	goto L
M:
	av = bk
	goto N
O:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 3) != 0 {
		goto af
	}
	aw = G
ag:
	H = aw
	goto P
af:
	m.StepsLeft = b - 1
	bo = Fn4623(m, h)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		l = G
		n = j
		o = h
		p = u
		q = 3
		goto a
	}
	aw = bo
	goto ag
Q:
	ax = 0
	if H < ax {
		k = ax
		goto e
	}
	ay = H & 16777215
	br = *(*int32)(unsafe.Add(a, _consts[59]))
	if br <= ay {
		k = 0
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ay<<4)+uint32(_consts[60])))
	k = bs
e:
	if j == 1048576 {
		goto ah
	}
	bu = base.B2i32(k != f)
	if k != f {
		v = k
		T = bu
		U = h
		goto b
	}
ai:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
ah:
	az = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bt = base.B2i32(az == 1)
	if az == 1 {
		goto ai
	}
	v = k
	T = bt
	U = h
	goto b
R:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	bx = *(*int32)(unsafe.Add(a, _consts[11]))
	I = bx
	goto S
T:
	m.StepsLeft = b - 1
	Fn5099(m, I, 25371358, c)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		l = I
		n = j
		o = S
		p = u
		q = 4
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bC = *(*int32)(unsafe.Add(a, _consts[61]))
	bD = *(*int32)(unsafe.Add(a, _consts[62]))
	if bD == f {
		goto aj
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	V = bE
ak:
	bF = *(*int32)(unsafe.Add(a, _consts[62]))
	if bF == v {
		goto al
	}
	bG = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aB = bG
am:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	W = c + 16
	X = bC
	aC = V
	goto X
aj:
	V = 25361532
	goto ak
al:
	aB = 25361532
	goto am
Y:
	m.StepsLeft = b - 1
	Fn5099(m, X, 25203963, W)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		l = W
		n = X
		o = aC
		p = u
		q = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9743(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var q, aE, aF, aG, aH, aI, n, aJ, aK, aL, aM, aN, aO, b, e, ad int32
	var ae, af, ag, aP, aQ, aR, aS, aT, aU, aV, w, aW, aX, E, ah, x int32
	var c, f, g, aY, o, ai, aZ, F, l, a0, a1, a2, y, aj, z, a3 int32
	var ak, G, H, al, am, a4, an, a5, ao, ap, I, aq, ar, J, r, s int32
	var as, at, K, L, N, O, a6, au, a7, a8, a9, ba, bb, A, bc, bd int32
	var be, bf, P, Q, R, S, bg, bh, bi, bj, bk, bl, bm, bn, av, T int32
	var bo, bp, bq, br, bs, bt, bu, bv, B, bw, bx, by, bz, bA, h, i int32
	var j, k, bB, aw, ax, ay, az, aA, aB, bC, C, t, u, v, bD, bE int32
	var bF, D, bG, bH, aC, bI, U, bJ, V, W, bK, bL, bM, aD, bN, X int32
	var Y, Z, aa, ab, ac, bO, bP, bQ, bR, bS, bT, p, bU, bV, bW int32
	q = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	b = l0
	e = l1
	ad = q
	ae = q
	af = q
	ag = q
i:
	aP = m.G1
	if aP == 2 {
		goto j
	}
	w = q
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	x = ad
	c = ae
	f = af
	g = ag
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
	K = b
	L = x
	N = f
	O = g
o:
	a6 = m.G1
	au = 0
	if base.B2i32(a6 == au)|base.B2i32(w == au) != 0 {
		goto p
	}
q:
	bA = m.G1
	if bA == 0 {
		goto r
	}
	h = K
	i = L
	j = N
	k = O
a:
	bB = m.G1
	if bB != 0 {
		goto s
	}
	aw = 2097152
	ax = -1073733627
t:
	ay = h
	az = i
	aA = aw
	aB = ax
u:
	bC = m.G1
	if bC == 0 {
		goto v
	}
w:
	C = ay
	t = az
	u = aB
	v = aA
c:
	bD = m.G1
	if bD == 0 {
		goto x
	}
	D = C
y:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(w == 1) != 0 {
		goto z
	}
	U = D
A:
	bJ = m.G1
	if bJ == 0 {
		goto B
	}
	V = U
	W = e
C:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(w == 2) != 0 {
		goto D
	}
	aD = t
E:
	bN = m.G1
	if bN == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b = aJ
	e = aO
	ad = aK
	ae = aL
	af = aM
	ag = aN
	goto i
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ac
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ab
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 24
	m.StepsLeft = d
	return 0
j:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	w = aV
	goto k
l:
	aX = m.G0
	E = aX - 32
	m.G0 = E
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ah
	x = base.B2i32(e <= ah)
	c = E
	f = -1065345019
	g = 1048576
	goto m
n:
	if x != 0 {
		J = x
		r = f
		s = g
		goto d
	}
	o = b + e
	if uint32(b) < uint32(o) {
		goto G
	}
H:
	if uint32(e) < 4 {
		H = b
		goto e
	}
	F = b & 3
	if F != 0 {
		goto I
	}
	y = b
J:
	aj = o - 3
	if uint32(aj) <= uint32(y) {
		H = y
		goto e
	}
	z = y
K:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	ak = a3 & -2139062144
	if ak != 0 {
		goto L
	}
	G = z + 4
	if uint32(G) < uint32(aj) {
		z = G
		goto K
	}
	H = G
e:
	al = o - H
	switch al - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto M
	default:
		J = al
		r = f
		s = g
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1610612736
	if b != 0 {
		C = b
		t = J
		u = r
		v = s
		goto c
	}
	as = 25404899
	at = base.B2i32(e == 0)
	if e == 0 {
		C = as
		t = at
		u = r
		v = s
		goto c
	}
	K = as
	L = at
	N = r
	O = s
	goto o
G:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	aZ = base.B2i32(ai < 0)
	if ai < 0 {
		h = b
		i = aZ
		j = f
		k = g
		goto a
	}
	goto H
L:
	I = int32(uint32(base.I32_ctz(ak))>>3) + z
	if I != 0 {
		goto N
	}
	aq = -1065345019
O:
	if I != 0 {
		goto P
	}
	ar = 1048576
Q:
	J = I
	r = aq
	s = ar
	goto d
I:
	l = b - F + 4
	switch F - 2 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(l-3))))
	if a0 < 0 {
		h = b
		i = l
		j = f
		k = g
		goto a
	}
R:
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(l-2))))
	if a1 < 0 {
		h = b
		i = l
		j = f
		k = g
		goto a
	}
S:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(l-1))))
	if a2 < 0 {
		h = b
		i = l
		j = f
		k = g
		goto a
	}
	y = l
	goto J
f:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(o-1))))
	ap = base.B2i32(ao < 0)
	if ao < 0 {
		h = b
		i = ap
		j = f
		k = g
		goto a
	}
	ay = b
	az = ap
	aA = 1048576
	aB = -1065345019
	goto u
g:
	an = int32(*(*int8)(unsafe.Add(a, uint32(o-2))))
	a5 = base.B2i32(an < 0)
	if an < 0 {
		h = b
		i = a5
		j = f
		k = g
		goto a
	}
	goto f
M:
	am = int32(*(*int8)(unsafe.Add(a, uint32(o-3))))
	a4 = base.B2i32(am < 0)
	if am < 0 {
		h = b
		i = a4
		j = f
		k = g
		goto a
	}
	goto g
N:
	aq = -1073733627
	goto O
P:
	ar = 2097152
	goto Q
p:
	a7 = m.G1
	if a7 == 2 {
		goto T
	}
	P = 25299558
	Q = 755
	R = 25209693
	S = 25343082
U:
	bg = m.G1
	bh = m.G1
	if bh == 2 {
		goto V
	}
	av = 0
W:
	if base.B2i32(bg == 0)|base.B2i32(av == 0) != 0 {
		goto X
	}
Y:
	bp = m.G1
	if bp == 0 {
		goto Z
	}
aa:
	bz = m.G1
	if bz == 1 {
		X = K
		Y = e
		Z = L
		aa = N
		ab = O
		ac = 0
		goto b
	}
	goto q
T:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	bd = *(*int32)(unsafe.Add(a, uint32(A)+4))
	be = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(A)+12))
	P = bc
	Q = bd
	R = be
	S = bf
	goto U
ab:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = T
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(B))) = P
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = S
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 16
	goto aa
V:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	av = bn
	goto W
X:
	T = 0
	m.StepsLeft = d - 1
	Fn5136(m, P, Q, R, S, T, T)
	a = m.M
	d = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aw = k
	ax = j
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1610612736
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	bE = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u | v
	bF = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(bF)
	D = c + 4
	goto y
z:
	m.StepsLeft = d - 1
	bH = Fn9558(m, D)
	a = m.M
	d = m.StepsLeft
	aC = 1
	bI = m.G1
	if bI == aC {
		X = D
		Y = e
		Z = t
		aa = u
		ab = v
		ac = aC
		goto b
	}
	U = bH
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	V = c + 4
	W = c + 30
	goto C
D:
	m.StepsLeft = d - 1
	bL = Fn9532(m, 28519984, V, W)
	a = m.M
	d = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		X = V
		Y = W
		Z = t
		aa = u
		ab = v
		ac = 2
		goto b
	}
	aD = bL
	goto E
F:
	m.G0 = c + 32
	m.StepsLeft = d
	return aD
}
func Fn10073(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aG, aH, aI, aJ, aK, c, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, g, G, H, U, V, W, X, Y, Z, aa, aV, aW, aX, aY, aZ int32
	var a0, a1, I, a2, a3, ab, ac, J, i, ad, a4, ae, n, af, ag, s int32
	var h, K, a5, ah, t, u, a6, a7, L, j, a8, o, v, e, a9, ba int32
	var w, bb, N, ai, aj, bc, bd, O, ak, be, bf, P, al, bg, bh, am int32
	var k, bi, x, an, p, y, bj, ao, bk, bl, Q, bm, z, A, q, bn int32
	var ap, aq, ar, R, r, l, bo, bp, bq, B, br, bs, as, bt, S, bu int32
	var at, T, bv, C, bw, au, bx, av, by, aw, bz, ax, ay, az, aA, D int32
	var E, F, bA, aB, bB, aC, aD, aE, aF, bC, bD, bE, bF, bG, bH, d int32
	var bI, bJ, bK int32
	f = 0
	aG = m.G1
	if aG == 2 {
		goto g
	}
	g = l0
	G = l1
	H = l2
	U = f
	V = f
	W = f
	X = f
	Y = f
	Z = f
	aa = f
h:
	aV = m.G1
	if aV == 2 {
		goto i
	}
	I = f
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	J = U
	i = Y
	ad = aa
l:
	a4 = m.G1
	if a4 == 0 {
		goto m
	}
	ae = X
	n = Z
n:
	af = J
	ag = V
	s = W
	h = ae
	K = ad
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	t = af
	u = ag
q:
	a6 = m.G1
	if a6 == 0 {
		goto r
	}
	o = t
	v = u
	e = s
s:
	a9 = m.G1
	if a9 == 0 {
		goto t
	}
	w = v
u:
	bb = m.G1
	if bb == 0 {
		goto v
	}
	p = o
	y = w
w:
	bj = m.G1
	ao = 0
	if base.B2i32(bj == ao)|base.B2i32(I == ao) != 0 {
		goto x
	}
	Q = e
y:
	bm = m.G1
	if bm == 0 {
		R = p
		r = y
		l = Q
		goto d
	}
	z = p
	A = y
	q = Q
a:
	bn = m.G1
	if bn == 0 {
		goto z
	}
	aq = z
	ar = q
A:
	R = aq
	r = A
	l = ar
d:
	bo = m.G1
	if bo == 0 {
		goto B
	}
	B = R
C:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(I == 1) != 0 {
		goto D
	}
	S = B
E:
	bu = m.G1
	if bu == 0 {
		goto F
	}
	ay = S
	az = r
	aA = l
G:
	D = ay
	E = az
	F = aA
b:
	bA = m.G1
	if bA == 0 {
		goto H
	}
c:
	bB = m.G1
	if bB == 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return
g:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 40
	aK = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aL
	G = aU
	H = aM
	U = aN
	V = aO
	W = aP
	X = aQ
	Y = aR
	Z = aS
	aa = aT
	goto h
e:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = aF
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = K
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 40
	m.StepsLeft = b
	return
i:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	I = a1
	goto j
k:
	a3 = m.G0
	ab = a3 - 16
	m.G0 = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	J = base.B2i32(ac <= 0)
	i = ab
	ad = ac
	goto l
m:
	if J != 0 {
		goto c
	}
	ae = 0
	n = g + 12
	goto n
p:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	t = ah
	u = base.B2i32(ah == 0)
	goto q
r:
	if u != 0 {
		D = t
		E = u
		F = s
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	L = 2
	j = *(*int32)(unsafe.Add(a, uint32(h+(a7<<(uint(L)%32)+t))))
	a8 = base.B2i32(uint32(j) < uint32(L))
	if uint32(j) < uint32(L) {
		D = j
		E = a8
		F = s
		goto b
	}
	o = j
	v = base.B2i32(uint32(j) < 350)
	e = int32(uint32(j) >> 1)
	goto s
t:
	if v != 0 {
		R = o
		r = v
		l = e
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, _consts[55]))
	w = base.B2i32(uint32(ba) <= uint32(e))
	goto u
v:
	if w != 0 {
		z = o
		A = w
		q = e
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	ai = int32(uint32(o) >> 10)
	aj = N + 20
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if bc&1 == 0 {
		goto K
	}
	O = aj
L:
	ak = 0
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(be) <= uint32(ai) {
		k = ak
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = *(*int32)(unsafe.Add(a, uint32(bf+ai<<2)))
	if P == 0 {
		k = ak
		goto f
	}
	al = P + 20
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if bg&1 != 0 {
		goto M
	}
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bh
N:
	k = am + e&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	bi = base.B2i32(k == 0)
	if k == 0 {
		z = bi
		A = k
		q = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	an = base.B2i32(x == 0)
	if x == 0 {
		z = x
		A = an
		q = e
		goto a
	}
	p = x
	y = an
	goto w
K:
	bd = *(*int32)(unsafe.Add(a, uint32(aj)))
	O = bd
	goto L
M:
	am = al
	goto N
x:
	m.StepsLeft = b - 1
	bk = Fn10017(m, p)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		aC = p
		aD = y
		aE = e
		aF = 0
		goto e
	}
	Q = bk
	goto y
z:
	ap = q << 4
	aq = ap
	ar = ap | 15
	goto A
B:
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	bq = *(*int32)(unsafe.Add(a, uint32(h+bp)))
	B = bq
	goto C
D:
	m.StepsLeft = b - 1
	bs = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l, B, H)
	a = m.M
	b = m.StepsLeft
	as = 1
	bt = m.G1
	if bt == as {
		aC = B
		aD = r
		aE = l
		aF = as
		goto e
	}
	S = bs
	goto E
F:
	at = S - 1
	switch at {
	case 0:
		goto c
	case 1:
	default:
		D = at
		E = r
		F = l
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	C = h + (T + bv<<2)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bw&1 == 0 {
		goto O
	}
P:
	av = g + 4
	by = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(av))) = by - aw
	*(*int32)(unsafe.Add(a, uint32(T+h))) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	ax = bz & aw
	*(*int32)(unsafe.Add(a, uint32(C))) = ax
	ay = C
	az = ax
	aA = T
	goto G
O:
	au = g + 8
	bx = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bx - 1
	goto P
H:
	aB = K - 1
	if aB != 0 {
		af = D
		ag = E
		s = F
		h = h + 4
		K = aB
		goto o
	}
	goto c
I:
	m.G0 = i + 16
	goto J
}
func Fn10189(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, au, av, aw, ax, ay, f, az, aA, aB, aC, aD, aE, aF, H, c int32
	var g, I, V, W, X, aG, aH, aI, aJ, aK, aL, aM, h, aN, Y, Z int32
	var aa, aO, aP, ab, z, u, v, i, aQ, aR, ac, aS, aT, ad, e, aU int32
	var A, aV, aW, ae, af, aX, ag, ah, J, B, l, aY, C, K, L, aZ int32
	var ai, a0, a1, aj, a2, ak, a3, d, a4, N, D, al, am, a5, O, an int32
	var ao, E, F, P, a6, a7, a8, ap, Q, R, S, a9, ba, G, bb, bc int32
	var bd, w, n, x, y, be, bf, bg, aq, T, ar, as, bh, bi, U, bj int32
	var bk, bl, o, p, q, r, s, t, bm, bn, bo, bp, bq, br, j, bs int32
	var bt, bu int32
	var at, bv int64
	k = 0
	au = m.G1
	if au == 2 {
		goto c
	}
	H = l0
	c = l1
	g = k
	I = k
	V = k
	W = k
	X = k
d:
	aG = m.G1
	if aG == 2 {
		goto e
	}
	h = k
f:
	aN = m.G1
	if aN == 0 {
		goto g
	}
	z = H
	u = V
	v = W
	i = X
h:
	aQ = m.G1
	if aQ|z == 0 {
		e = v >> 1
		goto i
	}
	aR = m.G1
	ac = 0
	if base.B2i32(aR == ac)|base.B2i32(h == ac) != 0 {
		goto j
	}
	ad = I
k:
	e = ad
i:
	aU = m.G1
	if aU != 0 {
		goto l
	}
	A = base.B2i32(e <= 0)
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	J = A
	B = g
	l = i
o:
	aY = m.G1
	if aY == 0 {
		goto p
	}
	L = J
q:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	a1 = m.G1
	if a1 == 0 {
		goto t
	}
	aj = L
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	E = aj
	F = c
	P = B
w:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
y:
	a8 = m.G1
	if a8 == 0 {
		goto z
	}
	ap = E
	Q = F
	R = P
	S = l
A:
	a9 = m.G1
	if a9 == 0 {
		goto B
	}
	G = ap
C:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	bd = m.G1
	if bd == 0 {
		goto F
	}
	w = G
	n = Q
	x = R
	y = S
b:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	aq = w
	T = n
	ar = x
	as = y
J:
	bh = m.G1
	if bh == 0 {
		goto K
	}
	U = aq
L:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(h == 5) != 0 {
		goto M
	}
N:
	bl = m.G1
	if bl == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 28
	ay = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = az
	c = aF
	g = aA
	I = aB
	V = aC
	W = aD
	X = aE
	goto d
a:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = t
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = s
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 28
	m.StepsLeft = b
	return 0
e:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	h = aM
	goto f
g:
	Y = m.G0
	Z = 16
	aa = Y - Z
	m.G0 = aa
	aO = *(*int32)(unsafe.Add(a, uint32(H+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aP-12)))
	z = base.B2i32(ab&1 == 0)
	u = aa
	v = ab
	i = Y
	goto h
j:
	m.StepsLeft = b - 1
	aS = Fn7484(m, v)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		o = z
		p = c
		q = g
		r = I
		s = i
		t = 0
		goto a
	}
	ad = aS
	goto k
l:
	A = z
	goto m
n:
	if A != 0 {
		ap = A
		Q = c
		R = g
		S = i
		goto A
	}
	aW = base.B2i32(c == 0)
	if c == 0 {
		w = aW
		n = c
		x = g
		y = i
		goto b
	}
	ae = c & 3
	if ae != 0 {
		w = ae
		n = c
		x = g
		y = i
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = base.B2i32(af&31 != 12)
	if af&31 != 12 {
		w = aX
		n = c
		x = g
		y = i
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ah = ag & -2
	J = ah
	B = ag
	l = ah
	goto o
p:
	C = J
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 27878320 {
		aj = C
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if K != 0 {
		C = K
		goto P
	}
	L = K
	goto q
r:
	m.StepsLeft = b - 1
	Fn5139(m, l, 27878320)
	a = m.M
	b = m.StepsLeft
	ai = 1
	a0 = m.G1
	if a0 == ai {
		o = L
		p = c
		q = B
		r = e
		s = l
		t = ai
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ak = c + 20
	if B&1 == 0 {
		goto Q
	}
	d = ak
R:
	a4 = *(*int32)(unsafe.Add(a, _consts[35]))
	at = *(*int64)(unsafe.Add(a, uint32(a4+192)))
	N = d + 8
	bv = *(*int64)(unsafe.Add(a, uint32(N)))
	if at != bv {
		goto S
	}
	am = N
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if a5 == 0 {
		aq = d
		T = c
		ar = am
		as = l
		goto J
	}
	O = d + 52
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = e
	if an < e {
		goto U
	}
	ao = 0
V:
	E = d + 44
	F = ao
	P = O
	goto w
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	d = a3
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(N))) = at
	D = d + 44
	*(*int32)(unsafe.Add(a, uint32(d+48))) = D
	al = 0
	*(*int32)(unsafe.Add(a, uint32(d+32))) = al
	*(*int32)(unsafe.Add(a, uint32(d+40))) = al
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	*(*int32)(unsafe.Add(a, uint32(D))) = D
	am = D
	goto T
U:
	ao = e - an
	goto V
x:
	m.StepsLeft = b - 1
	Fn10172(m, E, F)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		o = E
		p = F
		q = P
		r = e
		s = l
		t = 2
		goto a
	}
	goto y
z:
	m.G0 = u + 16
	m.StepsLeft = b
	return v
B:
	ba = *(*int32)(unsafe.Add(a, _consts[11]))
	G = ba
	goto C
D:
	m.StepsLeft = b - 1
	Fn5099(m, G, 25255738, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		o = G
		p = Q
		q = R
		r = e
		s = S
		t = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	Fn5140(m, n, 25258105)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		o = w
		p = n
		q = x
		r = e
		s = y
		t = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	U = bi
	goto L
M:
	m.StepsLeft = b - 1
	Fn5099(m, U, 25286533, u)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		o = U
		p = T
		q = ar
		r = e
		s = as
		t = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a4, a5, a6, a7, a8, v, a9, ba, bb, bc, bd, d, i, j, aj int32
	var ak, be, bf, bg, bh, bi, bj, bk, f, bl, bm, H, I, al, g, c int32
	var J, am, bn, bo, bp, bq, an, ao, br, ap, aq, bs, bt, K, ar, z int32
	var k, w, bu, as, L, bv, bw, bx, by, bz, l, bA, bB, bC, bD, bE int32
	var bF, N, O, P, A, at, au, bG, bH, bI, bJ, bK, bL, bM, av, bN int32
	var bO, Q, aw, R, S, bP, ax, bQ, bR, ay, bS, bT, bU, bV, bW, bX int32
	var bY, n, bZ, b0, b1, az, b2, x, b3, T, o, U, b4, b5, aA, B int32
	var e, b6, h, b7, aB, V, b8, b9, ca, cb, cc, cd, aC, ce, cf, W int32
	var C, cg, ch, ci, cj, ck, cl, cm, aD, cn, co, aE, cp, aF, cq, cr int32
	var cs, ct, cu, cv, cw, cx, aG, cy, cz, cA, aH, cB, cC, aI, cD, cE int32
	var aJ, aK, aL, X, Y, cF, cG, cH, cI, cJ, cK, cL, cM, Z, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, aM, cV, cW, cX, cY, cZ, c0, c1, aN, c2 int32
	var c3, c4, c5, c6, c7, c8, D, aa, c9, da, aO, aP, aQ, aR, ab, db int32
	var aS, ac, ad, ae, dc, dd, E, de, df, dg, aT, af, ag, ah, dh, di int32
	var F, dj, dk, dl, aU, aV, aW, aX, dm, aY, dn, do, dp, dq, dr, aZ int32
	var ds, dt, ai, G, du, dv, dw, dx, dy, dz, dA, a0, dB, dC, a1, dD int32
	var a2, dE, dF, dG, dH, dI, dJ, dK, dL, a3, dM, dN, dO, dP, dQ, p int32
	var q, r, s, t, dR, dS, dT, dU, dV, dW, y, dX, dY, dZ int32
	u = 0
	a4 = m.G1
	if a4 == 2 {
		goto f
	}
	d = l0
	i = l1
	j = l2
	aj = u
	ak = u
g:
	be = m.G1
	if be == 2 {
		goto h
	}
	f = u
i:
	bl = m.G1
	if bl == 0 {
		goto j
	}
	g = aj
	c = ak
	J = u
	am = u
k:
	bn = m.G1
	if bn == 0 {
		goto l
	}
	ao = J
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	z = i
	k = j
	w = g
o:
	bu = m.G1
	as = 0
	if base.B2i32(bu == as)|base.B2i32(f == as) != 0 {
		goto p
	}
	x = z
q:
	b3 = m.G1
	if b3 == 0 {
		goto r
	}
	T = x
	o = k
	U = w
b:
	b4 = m.G1
	if b4 == 0 {
		goto s
	}
	B = T
	e = U
t:
	b6 = m.G1
	if b6 == 0 {
		goto u
	}
	h = B
v:
	b7 = m.G1
	if b7 == 0 {
		goto w
	}
	V = d
x:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
z:
	cC = m.G1
	if cC == 0 {
		goto A
	}
	aI = V
B:
	cD = m.G1
	if cD == 0 {
		goto C
	}
	Y = aI
D:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
F:
	c8 = m.G1
	if c8 == 0 {
		goto G
	}
	D = Y
	aa = h
c:
	c9 = m.G1
	if c9 != 0 {
		goto H
	}
	da = *(*int32)(unsafe.Add(a, uint32(D+8)))
	aO = da
I:
	aP = aa
	aQ = o
	aR = e
	ab = aO
J:
	db = m.G1
	if db == 0 {
		goto K
	}
	aS = ab
	ac = aP
	ad = aQ
	ae = aR
L:
	dc = m.G1
	if dc == 0 {
		goto M
	}
	E = aS
N:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
P:
	dg = m.G1
	if dg == 0 {
		goto Q
	}
	aT = E
	af = ac
	ag = ad
	ah = ae
R:
	dh = m.G1
	if dh == 0 {
		goto S
	}
	F = aT
T:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
V:
	dl = m.G1
	if dl == 0 {
		goto W
	}
	aU = F
	aV = af
	aW = ag
	aX = ah
X:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
Z:
	dQ = m.G1
	if dQ == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 20
	a8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = a9
	i = ba
	j = bb
	aj = bd
	ak = bc
	goto g
a:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = t
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = s
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 20
	m.StepsLeft = b
	return 0
h:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	f = bk
	goto i
j:
	bm = m.G0
	H = bm - 32
	m.G0 = H
	I = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = I
	al = *(*int32)(unsafe.Add(a, uint32(I+28)))
	g = al
	c = H
	J = base.B2i32(al == d)
	am = I
	goto k
l:
	if J != 0 {
		aS = d
		ac = i
		ad = j
		ae = g
		goto L
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+232)))
	if bp == d {
		aT = d
		af = i
		ag = j
		ah = g
		goto R
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d+160))))
	an = 3
	ao = base.B2i32(bq&an == an)
	goto m
n:
	if ao != 0 {
		T = i
		o = j
		U = g
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(am+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	aq = d + 220
	bs = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bs
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[65]))))
	*(*int32)(unsafe.Add(a, uint32(aq))) = c + 20
	if int32(uint32(bt)>>3)&1 != 0 {
		goto ab
	}
	K = ap
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	ar = c + 4
	z = ar
	k = ar
	w = K
	goto o
ab:
	K = 0
	goto ac
p:
	L = 0
	bv = m.G1
	if bv == 2 {
		goto ad
	}
	N = 4813
	O = z
	P = 4814
	A = k
	at = L
	au = L
ae:
	bG = m.G1
	if bG == 2 {
		goto af
	}
	av = L
ag:
	bN = m.G1
	if bN == 0 {
		goto ah
	}
	R = at
	S = au
ai:
	bP = m.G1
	ax = 0
	if base.B2i32(bP == ax)|base.B2i32(av == ax) != 0 {
		goto aj
	}
	ay = A
ak:
	bS = m.G1
	if bS == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b2 = m.G1
	if b2 == 1 {
		p = d
		q = z
		r = k
		s = w
		t = 0
		goto a
	}
	x = az
	goto q
ad:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	bB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+20))
	N = bA
	O = bB
	P = bC
	A = bD
	at = bF
	au = bE
	goto ae
am:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = R
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 24
	az = 0
	goto d
af:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	av = bM
	goto ag
ah:
	bO = m.G0
	Q = bO - 16
	m.G0 = Q
	m.StepsLeft = b - 1
	aw = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aw
	R = aw
	S = Q
	goto ai
aj:
	m.StepsLeft = b - 1
	bQ = Fn5316(m, R, N, O, P, A)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto am
	}
	ay = bQ
	goto ak
al:
	m.G0 = S + 16
	az = ay
	goto d
r:
	if x != 0 {
		T = x
		o = k
		U = w
		goto b
	}
	aP = x
	aQ = k
	aR = w
	ab = 2
	goto J
s:
	b5 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aA = *(*int32)(unsafe.Add(a, uint32(b5+76)))
	B = base.B2i32(aA == 2)
	e = aA
	goto t
u:
	if B != 0 {
		D = d
		aa = B
		goto c
	}
	h = base.B2i32(e&1 == 0)
	goto v
w:
	if h != 0 {
		aI = d
		goto B
	}
	switch e - 5 {
	case 0, 12:
		D = d
		aa = h
		goto c
	default:
	}
	aB = e >> 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	V = aB
	goto x
y:
	b9 = m.G1
	if b9 == 2 {
		goto an
	}
	W = 25346600
	C = c
ao:
	cg = m.G1
	if cg == 2 {
		goto ap
	}
	aD = 0
aq:
	cn = m.G1
	if cn == 0 {
		goto ar
	}
as:
	cp = m.G1
	aF = 0
	if base.B2i32(cp == aF)|base.B2i32(aD == aF) != 0 {
		goto at
	}
au:
	cr = m.G1
	if cr == 0 {
		goto av
	}
aw:
	aH = 1
	cB = m.G1
	if cB == aH {
		p = V
		q = h
		r = o
		s = e
		t = aH
		goto a
	}
	goto z
an:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	cf = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	W = ce
	C = cf
	goto ao
ax:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = W
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = C
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 8
	goto aw
ap:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aD = cm
	goto aq
ar:
	co = m.G0
	aE = co - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = C
	goto as
at:
	m.StepsLeft = b - 1
	Fn5127(m, W, C)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto ax
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cE = base.B2i32(e == 0)
	if e == 0 {
		X = cE
		goto e
	}
	aJ = e & 2
	if aJ != 0 {
		X = aJ
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = base.B2i32(aK&31 == 26)
	if aK&31 == 26 {
		aU = aL
		aV = h
		aW = o
		aX = e
		goto X
	}
	X = aL
e:
	Y = X
	goto D
E:
	cG = m.G1
	if cG == 2 {
		goto ay
	}
	Z = e
az:
	cN = m.G1
	cO = m.G1
	if cO == 2 {
		goto aA
	}
	aM = 0
aB:
	if base.B2i32(cN == 0)|base.B2i32(aM == 0) != 0 {
		goto aC
	}
aD:
	cW = m.G1
	if cW == 0 {
		goto aE
	}
aF:
	c7 = m.G1
	if c7 == 1 {
		p = Y
		q = h
		r = o
		s = e
		t = 2
		goto a
	}
	goto F
ay:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	Z = cM
	goto az
aG:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + aN
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = Z
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + aN
	goto aF
aA:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aM = cU
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5297(m, Z, 6, 10)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto aG
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aO = D
	goto I
K:
	m.G0 = c + 32
	m.StepsLeft = b
	return ab
M:
	dd = *(*int32)(unsafe.Add(a, _consts[64]))
	E = dd
	goto N
O:
	m.StepsLeft = b - 1
	Fn5099(m, E, 25294182, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		p = E
		q = ac
		r = ad
		s = ae
		t = 3
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	di = *(*int32)(unsafe.Add(a, _consts[64]))
	F = di
	goto T
U:
	m.StepsLeft = b - 1
	Fn5099(m, F, 25294255, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		p = F
		q = af
		r = ag
		s = ah
		t = 4
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aY = 0
	dn = m.G1
	if dn == 2 {
		goto aH
	}
	ai = 25346553
	G = aY
aI:
	du = m.G1
	if du == 2 {
		goto aJ
	}
	a0 = aY
aK:
	dB = m.G1
	if dB == 0 {
		goto aL
	}
aM:
	dD = m.G1
	a2 = 0
	if base.B2i32(dD == a2)|base.B2i32(a0 == a2) != 0 {
		goto aN
	}
aO:
	dF = m.G1
	if dF == 0 {
		goto aP
	}
aQ:
	dP = m.G1
	if dP == 1 {
		p = aU
		q = aV
		r = aW
		s = aX
		t = 5
		goto a
	}
	goto Z
aH:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(aZ)))
	dt = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ai = ds
	G = dt
	goto aI
aR:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ai
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = G
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	goto aQ
aJ:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	a0 = dA
	goto aK
aL:
	dC = m.G0
	a1 = dC - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = G
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5127(m, ai, G)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto aR
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, br, bs, bt, bu, bv, g, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, T, U, A, o, B, L, ae, af, aC, aD, ag, bH, bI, bJ int32
	var bK, bL, bM, bN, l, bO, bP, aE, V, j, bQ, aF, aG, bR, bS, h int32
	var bT, ah, bU, aH, ai, aI, W, X, N, bV, aJ, bW, bX, aK, bY, aL int32
	var Y, bZ, aM, p, Z, aj, aN, aO, d, b0, aa, c, ab, b1, b2, b3 int32
	var C, b4, b5, q, D, b6, aP, ak, b7, E, b8, b9, ca, cb, cc, F int32
	var cd, ce, cf, cg, ch, ci, e, aQ, al, aR, aS, aT, cj, ck, cl, cm int32
	var cn, co, cp, aU, cq, cr, cs, aV, aW, aX, ct, am, aY, an, cu, aZ int32
	var a0, ac, O, ao, a1, cv, cw, cx, ap, cy, a2, cz, cA, cB, a3, a4 int32
	var cC, aq, a5, cD, cE, cF, a6, cG, cH, cI, cJ, cK, cL, cM, cN, G int32
	var cO, cP, cQ, cR, cS, ar, cT, n, P, cU, a7, cV, cW, cX, k, cY int32
	var as, cZ, c0, c1, a8, Q, r, c2, at, au, H, c3, c4, I, c5, c6 int32
	var c7, c8, c9, J, da, db, dc, dd, de, df, f, a9, av, ba, bb, bc int32
	var dg, dh, di, dj, dk, dl, dm, bd, dn, do, dp, be, bf, bg, dq, aw int32
	var bh, ax, dr, bi, bj, ad, R, ay, bk, ds, dt, du, az, dv, bl, dw int32
	var dx, dy, bm, bn, dz, aA, bo, dA, dB, dC, bp, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, K, dL, dM, dN, dO, dP, bq, aB, dQ, s, t, u, v int32
	var w, x, y, z, dR, dS, dT, dU, dV, dW, i, dX, dY, dZ int32
	S = 0
	br = m.G1
	if br == 2 {
		goto i
	}
	T = l0
	U = l1
	A = l2
	o = l3
	B = l4
	L = l5
	ae = l6
	af = l7
	aC = S
	aD = S
	ag = S
j:
	bH = m.G1
	if bH == 2 {
		goto k
	}
	l = S
l:
	bO = m.G1
	if bO == 0 {
		goto m
	}
	V = aC
	j = aD
n:
	bQ = m.G1
	aF = 0
	if base.B2i32(bQ == aF)|base.B2i32(l == aF) != 0 {
		goto o
	}
	h = ag
p:
	bT = m.G1
	if bT != 0 {
		goto q
	}
	ah = base.B2i32(h == 0)
r:
	bU = m.G1
	if bU == 0 {
		goto s
	}
	W = ah
	X = U
	N = V
t:
	bV = m.G1
	if N != 0 {
		goto u
	}
	aJ = 1
v:
	if aJ != 0 {
		goto w
	}
	Y = N
x:
	bZ = m.G1
	if bZ == 0 {
		goto y
	}
	aM = W
	p = A
z:
	Z = aM
	aj = X
	aN = o
	aO = L
	d = Y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = m.G1
	if b0 == 0 {
		goto B
	}
	aa = aj
	c = aN
	ab = aO
C:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(l == 2) != 0 {
		goto D
	}
	C = aa
E:
	b4 = m.G1
	if b4 == 0 {
		goto F
	}
	q = Z
	D = ab
G:
	b6 = m.G1
	if b6 == 0 {
		goto H
	}
	ak = C
I:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(l == 3) != 0 {
		goto J
	}
K:
	cS = m.G1
	if cS == 0 {
		goto L
	}
	ar = ak
M:
	cT = m.G1
	if cT == 0 {
		goto N
	}
	n = ar
	P = D
O:
	cU = m.G1
	if P != 0 {
		goto P
	}
	a7 = 1
Q:
	if a7 != 0 {
		goto R
	}
	as = P
S:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(l == 5) != 0 {
		goto T
	}
	a8 = d
U:
	Q = as
	r = a8
b:
	c2 = m.G1
	if c2 == 0 {
		goto V
	}
	at = n
	au = Q
	H = r
c:
	c3 = m.G1
	if base.B2i32(c3 == 0)&base.B2i32(B != H) != 0 {
		goto W
	}
X:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(l == 6) != 0 {
		goto Y
	}
Z:
	dP = m.G1
	if dP != 0 {
		goto aa
	}
	bq = 0
ab:
	aB = bq
d:
	dQ = m.G1
	if dQ == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 44
	bv = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	by = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = bw
	U = bG
	A = bx
	o = by
	B = bz
	L = bA
	ae = bB
	af = bC
	aC = bD
	aD = bE
	ag = bF
	goto j
a:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = z
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = y
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 44
	m.StepsLeft = b
	return 0
k:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	l = bN
	goto l
m:
	bP = m.G0
	aE = bP - 16
	m.G0 = aE
	V = 0
	j = aE
	goto n
o:
	aG = 0
	m.StepsLeft = b - 1
	bR = Fn10532(m, T, U, aG)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		s = T
		t = U
		u = A
		v = o
		w = L
		x = V
		y = ag
		z = aG
		goto a
	}
	h = bR
	goto p
q:
	ah = T
	goto r
s:
	if ah != 0 {
		aB = V
		goto d
	}
	aH = 1
	if uint32(o) <= uint32(aH) {
		goto ad
	}
	ai = o
ae:
	if B != 0 {
		goto af
	}
	aI = ai
ag:
	W = ai
	X = aI
	N = B
	goto t
ad:
	ai = aH
	goto ae
af:
	aI = L
	goto ag
u:
	aJ = bV
	goto v
w:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(l == 1) != 0 {
		goto ah
	}
	aL = N
ai:
	Y = aL
	goto x
ah:
	m.StepsLeft = b - 1
	bX = Fn5838(m, W)
	a = m.M
	b = m.StepsLeft
	aK = 1
	bY = m.G1
	if bY == aK {
		s = W
		t = X
		u = A
		v = o
		w = L
		x = N
		y = h
		z = aK
		goto a
	}
	aL = bX
	goto ai
y:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	aM = X + Y
	p = A + o
	goto z
B:
	aa = j + 12
	c = aj
	ab = j + 8
	goto C
D:
	m.StepsLeft = b - 1
	b2 = Fn10540(m, h, aa, p, ab, Z, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		s = Z
		t = aa
		u = p
		v = c
		w = ab
		x = d
		y = h
		z = 2
		goto a
	}
	C = b2
	goto E
F:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	q = b5 - d
	D = base.B2i32(C == 2)
	goto G
H:
	if D != 0 {
		ar = C
		goto M
	}
	aP = base.B2i32(C != 4)
	if C != 4 {
		at = aP
		au = D
		H = d
		goto c
	}
	ak = aP
	goto I
J:
	E = 0
	b8 = m.G1
	if b8 == 2 {
		goto aj
	}
	e = h
	aQ = E
	al = E
	aR = E
	aS = E
	aT = E
ak:
	cj = m.G1
	if cj == 2 {
		goto al
	}
	aU = E
am:
	cq = m.G1
	if cq == 0 {
		goto an
	}
	am = aQ
	aY = al
	an = aT
ao:
	cu = m.G1
	if cu == 0 {
		goto ap
	}
	aZ = am
	a0 = aY
	ac = aS
aq:
	O = aZ
	ao = a0
	a1 = aR
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = m.G1
	if cv == 0 {
		goto as
	}
	ap = a1
at:
	cy = m.G1
	a2 = 0
	if base.B2i32(cy == a2)|base.B2i32(aU == a2) != 0 {
		goto au
	}
av:
	cA = m.G1
	if cA == 0 {
		goto aw
	}
e:
	cE = m.G1
	if cE == 0 {
		goto ax
	}
f:
	cR = m.G1
	if cR == 1 {
		s = q
		t = ak
		u = p
		v = c
		w = D
		x = d
		y = h
		z = 3
		goto a
	}
	goto K
aj:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 24
	cc = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(F)))
	ce = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e = cd
	aQ = ci
	al = ce
	aR = cf
	aS = cg
	aT = ch
	goto ak
ay:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(G))) = e
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = an
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 24
	goto f
al:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aU = cp
	goto am
an:
	cr = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if cr != 0 {
		goto az
	}
	aW = al
aA:
	aX = e + 60
	ct = *(*int32)(unsafe.Add(a, uint32(aX)))
	am = base.B2i32(ct <= 0)
	aY = aW
	an = aX
	goto ao
az:
	cs = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aV = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn5863(m, cs, aV)
	a = m.M
	b = m.StepsLeft
	aW = aV
	goto aA
ap:
	if am != 0 {
		goto e
	}
	aZ = 16
	a0 = 0
	ac = e + 48
	goto aq
as:
	cw = *(*int32)(unsafe.Add(a, uint32(ac)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+O-16)))
	ap = cx
	goto at
au:
	m.StepsLeft = b - 1
	Fn10539(m, ap)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto ay
	}
	goto av
aw:
	cB = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = cB + O
	a4 = *(*int32)(unsafe.Add(a, uint32(a3-12)))
	cC = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.StepsLeft = b - 1
	Fn5863(m, a4, cC-a4)
	a = m.M
	b = m.StepsLeft
	aq = ao + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(an)))
	cD = base.B2i32(aq < a5)
	if aq < a5 {
		O = O + 24
		ao = aq
		a1 = cD
		goto ar
	}
	goto e
ax:
	cF = *(*int32)(unsafe.Add(a, uint32(e+44)))
	a6 = *(*int32)(unsafe.Add(a, uint32(e+32)))
	m.StepsLeft = b - 1
	Fn5863(m, a6, cF-a6)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(e+48)))
	cH = *(*int32)(unsafe.Add(a, uint32(e+56)))
	m.StepsLeft = b - 1
	Fn5863(m, cG, cH*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, e, 108)
	a = m.M
	b = m.StepsLeft
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(ae))) = q
	*(*int32)(unsafe.Add(a, uint32(af))) = c
	aB = d
	goto d
N:
	if c < 0 {
		at = ar
		au = D
		H = d
		goto c
	}
	n = c << 1
	P = base.B2i32(B != d)
	goto O
P:
	a7 = cU
	goto Q
R:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(l == 4) != 0 {
		goto aB
	}
	k = P
aC:
	cY = m.G1
	if cY == 0 {
		goto aD
	}
	as = k
	goto S
aB:
	m.StepsLeft = b - 1
	cW = Fn5838(m, n)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		s = q
		t = n
		u = p
		v = c
		w = P
		x = d
		y = h
		z = 4
		goto a
	}
	k = cW
	goto aC
aD:
	if c == 0 {
		Q = k
		r = k
		goto b
	}
	if c == 0 {
		Q = k
		r = k
		goto b
	}
	base.MemoryCopy(m, k, d, c)
	Q = k
	r = k
	goto b
T:
	m.StepsLeft = b - 1
	c0 = Fn5858(m, d, n, c)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		s = q
		t = n
		u = p
		v = c
		w = as
		x = d
		y = h
		z = 5
		goto a
	}
	a8 = c0
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q + r
	Z = n + r
	aj = n
	aN = c
	aO = Q
	d = r
	goto A
W:
	m.StepsLeft = b - 1
	Fn5863(m, H, c)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	I = 0
	c5 = m.G1
	if c5 == 2 {
		goto aE
	}
	f = h
	a9 = I
	av = I
	ba = I
	bb = I
	bc = I
aF:
	dg = m.G1
	if dg == 2 {
		goto aG
	}
	bd = I
aH:
	dn = m.G1
	if dn == 0 {
		goto aI
	}
	aw = a9
	bh = av
	ax = bc
aJ:
	dr = m.G1
	if dr == 0 {
		goto aK
	}
	bi = aw
	bj = bh
	ad = bb
aL:
	R = bi
	ay = bj
	bk = ba
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = m.G1
	if ds == 0 {
		goto aN
	}
	az = bk
aO:
	dv = m.G1
	bl = 0
	if base.B2i32(dv == bl)|base.B2i32(bd == bl) != 0 {
		goto aP
	}
aQ:
	dx = m.G1
	if dx == 0 {
		goto aR
	}
g:
	dB = m.G1
	if dB == 0 {
		goto aS
	}
h:
	dO = m.G1
	if dO == 1 {
		s = q
		t = at
		u = p
		v = c
		w = au
		x = H
		y = h
		z = 6
		goto a
	}
	goto Z
aE:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 24
	c9 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(J)))
	db = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(J)+16))
	de = *(*int32)(unsafe.Add(a, uint32(J)+20))
	df = *(*int32)(unsafe.Add(a, uint32(J)+4))
	f = da
	a9 = df
	av = db
	ba = dc
	bb = dd
	bc = de
	goto aF
aT:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(K))) = f
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = ax
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 24
	goto h
aG:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bd = dm
	goto aH
aI:
	do = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if do != 0 {
		goto aU
	}
	bf = av
aV:
	bg = f + 60
	dq = *(*int32)(unsafe.Add(a, uint32(bg)))
	aw = base.B2i32(dq <= 0)
	bh = bf
	ax = bg
	goto aJ
aU:
	dp = *(*int32)(unsafe.Add(a, uint32(f+16)))
	be = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b - 1
	Fn5863(m, dp, be)
	a = m.M
	b = m.StepsLeft
	bf = be
	goto aV
aK:
	if aw != 0 {
		goto g
	}
	bi = 16
	bj = 0
	ad = f + 48
	goto aL
aN:
	dt = *(*int32)(unsafe.Add(a, uint32(ad)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+R-16)))
	az = du
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn10539(m, az)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto aT
	}
	goto aQ
aR:
	dy = *(*int32)(unsafe.Add(a, uint32(ad)))
	bm = dy + R
	bn = *(*int32)(unsafe.Add(a, uint32(bm-12)))
	dz = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.StepsLeft = b - 1
	Fn5863(m, bn, dz-bn)
	a = m.M
	b = m.StepsLeft
	aA = ay + 1
	bo = *(*int32)(unsafe.Add(a, uint32(ax)))
	dA = base.B2i32(aA < bo)
	if aA < bo {
		R = R + 24
		ay = aA
		bk = dA
		goto aM
	}
	goto g
aS:
	dC = *(*int32)(unsafe.Add(a, uint32(f+44)))
	bp = *(*int32)(unsafe.Add(a, uint32(f+32)))
	m.StepsLeft = b - 1
	Fn5863(m, bp, dC-bp)
	a = m.M
	b = m.StepsLeft
	dD = *(*int32)(unsafe.Add(a, uint32(f+48)))
	dE = *(*int32)(unsafe.Add(a, uint32(f+56)))
	m.StepsLeft = b - 1
	Fn5863(m, dD, dE*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, f, 108)
	a = m.M
	b = m.StepsLeft
	goto h
aa:
	bq = H
	goto ab
ac:
	m.G0 = j + 16
	m.StepsLeft = b
	return aB
}
func Fn10592(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bm, bn, bo, bp, bq, r, br, bs, bt, bu, bv, d, ax, s, t int32
	var u, bw, bx, by, bz, bA, bB, bC, e, bD, f, bE, bF, ay, az, Y int32
	var g, h, bG, v, aA, Z, aa, ab, bH, aB, bI, bJ, ac, E, bK, aC int32
	var bL, w, bM, c, ad, bN, bO, aD, ae, af, bP, bQ, bR, F, bS, ag int32
	var G, H, I, bT, bU, bV, J, bW, aE, bX, bY, bZ, b0, b1, aF, b2 int32
	var b3, K, aG, b4, ah, b5, b6, b7, b8, b9, ca, cb, cc, aH, cd, ce int32
	var ai, cf, aI, aJ, aK, cg, ch, aL, ci, cj, ck, cl, cm, cn, aM, co int32
	var cp, cq, aN, aO, cr, aP, cs, aj, ak, x, y, aQ, aR, aS, aT, al int32
	var am, aU, L, aV, aW, aX, aY, aZ, a0, an, ao, N, ct, O, P, ap int32
	var Q, cu, a1, cv, cw, cx, cy, cz, a2, cA, cB, R, a3, cC, aq, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, a4, cL, cM, ar, cN, a5, a6, a7, cO int32
	var cP, a8, cQ, cR, cS, cT, cU, cV, a9, cW, cX, cY, ba, cZ, S, c0 int32
	var c1, c2, T, U, c3, bb, c4, c5, c6, c7, c8, V, c9, da, db, dc int32
	var W, as, at, bc, dd, de, df, dg, dh, di, dj, bd, dk, dl, au, dm int32
	var be, dn, do, bf, dp, dq, dr, ds, dt, du, dv, X, dw, dx, dy, bg int32
	var dz, av, dA, i, z, A, B, C, dB, dC, dD, bh, bi, bj, bk, bl int32
	var dE, dF, aw, dG, dH, dI, j, k, l, n, o, p, dJ, dK, dL, dM int32
	var dN, dO, D, dP, dQ, dR int32
	q = 0
	bm = m.G1
	if bm == 2 {
		goto g
	}
	d = l0
	ax = q
	s = q
	t = q
	u = q
h:
	bw = m.G1
	if bw == 2 {
		goto i
	}
	e = q
j:
	bD = m.G1
	if bD != 0 {
		goto k
	}
	f = base.B2i32(d == 0)
l:
	bE = m.G1
	if bE == 0 {
		goto m
	}
	Y = f
	g = s
	h = t
n:
	bG = m.G1
	if bG == 0 {
		goto o
	}
	aa = Y
	ab = u
p:
	bH = m.G1
	aB = 0
	if base.B2i32(bH == aB)|base.B2i32(e == aB) != 0 {
		goto q
	}
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	ac = aa
	E = ab
t:
	bK = m.G1
	if bK == 0 {
		goto u
	}
	c = d
	ad = ac
v:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	ag = ad
	G = g
	H = h
	I = E
x:
	bT = m.G1
	if bT == 0 {
		goto y
	}
	J = ag
z:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	aP = J
B:
	cs = m.G1
	if cs != 0 {
		goto C
	}
	aj = G
	ak = 25337579
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if y != 0 {
		goto E
	}
	aQ = 0
F:
	if aQ == 0 {
		goto G
	}
	aT = 1
	if uint32((x-65)&255) < 26 {
		goto H
	}
	al = x
I:
	if uint32((y-65)&255) < 26 {
		goto J
	}
	am = y
K:
	if al == am&255 {
		aj = aj + aT
		ak = ak + aT
		goto D
	}
	if base.I32_extend8_s(am) < base.I32_extend8_s(al) {
		goto L
	}
	aU = -1
M:
	L = aU
N:
	if L != 0 {
		goto O
	}
	aV = 25165834
P:
	if L != 0 {
		goto Q
	}
	aW = 25337579
R:
	if L != 0 {
		goto S
	}
	aX = 3
T:
	aY = aW
	aZ = aV
	a0 = aX
U:
	an = aY
	ao = aZ
	N = a0
V:
	ct = m.G1
	if ct == 0 {
		goto W
	}
X:
	O = an
	P = N
	ap = ao
	Q = I
Y:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 2) != 0 {
		goto Z
	}
	S = O
aa:
	c0 = m.G1
	if c0 == 0 {
		goto ab
	}
	T = c
	U = ap
ac:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 3) != 0 {
		goto ad
	}
	av = T
ae:
	dA = m.G1
	if dA == 0 {
		goto af
	}
	i = av
	z = S
	A = P
	B = U
	C = Q
b:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(e == 4) != 0 {
		goto ag
	}
ah:
	dD = m.G1
	if dD == 0 {
		goto ai
	}
	bh = i
	bi = z
	bj = A
	bk = B
	bl = C
aj:
	dE = m.G1
	if dE == 0 {
		goto ak
	}
	aw = bh
al:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 5) != 0 {
		goto am
	}
an:
	dI = m.G1
	if dI == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 20
	bq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = br
	ax = bv
	s = bs
	t = bt
	u = bu
	goto h
a:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = p
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = o
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 20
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
	e = bC
	goto j
k:
	f = ax
	goto l
m:
	if f != 0 {
		i = d
		z = f
		A = s
		B = t
		C = u
		goto b
	}
	if d&3 != 0 {
		i = d
		z = f
		A = s
		B = t
		C = u
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if bF&31 != 12 {
		i = d
		z = f
		A = s
		B = t
		C = u
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+16)))
	az = ay & -2
	Y = az
	g = ay
	h = az
	goto n
o:
	v = Y
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = base.B2i32(v == 27880992)
	if v == 27880992 {
		ac = v
		E = aA
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if Z != 0 {
		v = Z
		goto ap
	}
	aa = Z
	ab = aA
	goto p
q:
	m.StepsLeft = b - 1
	Fn5139(m, h, 27880992)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		j = d
		k = aa
		l = g
		n = h
		o = ab
		p = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aC = d + 20
	if g&1 == 0 {
		goto aq
	}
	w = aC
ar:
	if w == 0 {
		bh = w
		bi = ac
		bj = g
		bk = h
		bl = E
		goto aj
	}
	bM = *(*int32)(unsafe.Add(a, uint32(w+16)))
	c = w
	ad = base.B2i32(bM == 0)
	goto v
aq:
	bL = *(*int32)(unsafe.Add(a, uint32(aC)))
	w = bL
	goto ar
w:
	if ad == 0 {
		goto as
	}
	aD = 25404899
	ae = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if ae == 0 {
		F = aD
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	bP = *(*int32)(unsafe.Add(a, uint32(af+44)))
	if bP == 2 {
		goto at
	}
	bR = *(*int32)(unsafe.Add(a, uint32(af+4)))
	F = bR
c:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ag = aD
	G = F
	H = ae
	I = bS
	goto x
as:
	bO = *(*int32)(unsafe.Add(a, uint32(c+28)))
	O = bO
	P = g
	ap = h
	Q = E
	goto Y
at:
	bQ = *(*int32)(unsafe.Add(a, uint32(af)))
	F = bQ
	goto c
y:
	if I != 0 {
		bU = *(*int32)(unsafe.Add(a, uint32(H)))
		bV = *(*int32)(unsafe.Add(a, uint32(bU+4)))
		J = bV
		goto z
	}
	an = ag
	ao = 25331721
	N = 1
	goto V
A:
	aE = 0
	bX = m.G1
	if bX == 2 {
		goto au
	}
	K = J
	aG = aE
av:
	b4 = m.G1
	if b4 != 0 {
		goto aw
	}
	ah = 0
ax:
	b5 = m.G1
	b6 = m.G1
	if b6 == 2 {
		goto ay
	}
	aH = aE
az:
	if base.B2i32(b5 == 0)|base.B2i32(aH == 0) != 0 {
		goto aA
	}
	ai = K
aB:
	cf = m.G1
	if cf == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aO = 1
	cr = m.G1
	if cr == aO {
		j = c
		k = J
		l = G
		n = H
		o = I
		p = aO
		goto a
	}
	aP = aN
	goto B
aD:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = K
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = ah
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	aN = 0
	goto d
au:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 8
	b1 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	K = b2
	aG = b3
	goto av
aw:
	ah = aG
	goto ax
ay:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aH = cc
	goto az
aA:
	m.StepsLeft = b - 1
	cd = Fn4624(m, K)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto aD
	}
	ai = cd
	goto aB
aC:
	aI = 0
	if aI < ai {
		goto aE
	}
	aJ = aI
aF:
	aK = aJ & 16777215
	cg = *(*int32)(unsafe.Add(a, _consts[59]))
	if aK < cg {
		goto aG
	}
	aL = ah
aH:
	aN = aL
	goto d
aE:
	aJ = ai
	goto aF
aG:
	ch = *(*int32)(unsafe.Add(a, uint32(aK<<4)+uint32(_consts[60])))
	aL = ch
	goto aH
C:
	aY = aP
	aZ = H
	a0 = G
	goto U
E:
	aQ = x
	goto F
G:
	if y&255 != 0 {
		goto aI
	}
	aR = 0
aJ:
	if x != 0 {
		goto aK
	}
	aS = aR
aL:
	L = aS
	goto N
aI:
	aR = -1
	goto aJ
aK:
	aS = 1
	goto aL
H:
	al = x | 32
	goto I
J:
	am = y | 32
	goto K
L:
	aU = 1
	goto M
O:
	aV = 25331721
	goto P
Q:
	aW = 25318049
	goto R
S:
	aX = 1
	goto T
W:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = an
	*(*int32)(unsafe.Add(a, uint32(c+24))) = N
	*(*int32)(unsafe.Add(a, uint32(c+20))) = N
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ao
	goto X
Z:
	a1 = 0
	cv = m.G1
	if cv == 2 {
		goto aM
	}
	R = O
	a3 = a1
aN:
	cC = m.G1
	if cC != 0 {
		goto aO
	}
	aq = 0
aP:
	cD = m.G1
	cE = m.G1
	if cE == 2 {
		goto aQ
	}
	a4 = a1
aR:
	if base.B2i32(cD == 0)|base.B2i32(a4 == 0) != 0 {
		goto aS
	}
	ar = R
aT:
	cN = m.G1
	if cN == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cZ = m.G1
	if cZ == 1 {
		j = c
		k = O
		l = P
		n = ap
		o = Q
		p = 2
		goto a
	}
	S = ba
	goto aa
aV:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = R
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = aq
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 8
	ba = 0
	goto e
aM:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(a2)))
	cB = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	R = cA
	a3 = cB
	goto aN
aO:
	aq = a3
	goto aP
aQ:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	a4 = cK
	goto aR
aS:
	m.StepsLeft = b - 1
	cL = Fn4624(m, R)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto aV
	}
	ar = cL
	goto aT
aU:
	a5 = 0
	if a5 < ar {
		goto aW
	}
	a6 = a5
aX:
	a7 = a6 & 16777215
	cO = *(*int32)(unsafe.Add(a, _consts[59]))
	if a7 < cO {
		goto aY
	}
	a8 = aq
aZ:
	ba = a8
	goto e
aW:
	a6 = ar
	goto aX
aY:
	cP = *(*int32)(unsafe.Add(a, uint32(a7<<4)+uint32(_consts[60])))
	a8 = cP
	goto aZ
ab:
	c1 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	T = c2
	U = c1
	goto ac
ad:
	bb = 0
	c4 = m.G1
	if c4 == 2 {
		goto a0
	}
	W = U
	as = T
	at = S
	bc = bb
a1:
	dd = m.G1
	if dd == 2 {
		goto a2
	}
	bd = bb
a3:
	dk = m.G1
	if dk == 0 {
		goto a4
	}
	au = bc
a5:
	dm = m.G1
	be = 0
	if base.B2i32(dm == be)|base.B2i32(bd == be) != 0 {
		goto a6
	}
	bf = W
a7:
	dp = m.G1
	if dp == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dz = m.G1
	if dz == 1 {
		j = T
		k = S
		l = P
		n = U
		o = Q
		p = 3
		goto a
	}
	av = bg
	goto ae
a0:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 16
	c8 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	da = *(*int32)(unsafe.Add(a, uint32(V)+4))
	db = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = c9
	as = da
	at = db
	bc = dc
	goto a1
a9:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = au
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 16
	bg = 0
	goto f
a2:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bd = dj
	goto a3
a4:
	dl = *(*int32)(unsafe.Add(a, _consts[2]))
	au = dl
	goto a5
a6:
	m.StepsLeft = b - 1
	dn = Fn9554(m, au, W, as, at)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto a9
	}
	bf = dn
	goto a7
a8:
	bg = bf
	goto f
af:
	m.StepsLeft = b
	return av
ag:
	m.StepsLeft = b - 1
	Fn5140(m, i, 25172694)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		j = i
		k = z
		l = A
		n = B
		o = C
		p = 4
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dF = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = dF
	goto al
am:
	m.StepsLeft = b - 1
	Fn5099(m, aw, 25215606, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		j = aw
		k = bi
		l = bj
		n = bk
		o = bl
		p = 5
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11053(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bU, bV, bW, bX, bY, v, bZ, b0, b1, b2, b3, b4, d, c, a3 int32
	var a4, w, ai, b5, b6, b7, b8, b9, ca, cb, i, cc, cd, a5, E, t int32
	var ce, a6, cf, a7, aj, cg, ch, ci, cj, ck, cl, cm, h, cn, co, cp int32
	var cq, cr, cs, ct, N, cu, ak, cv, a8, a9, ba, cw, cx, bb, O, cy int32
	var bc, cz, cA, P, cB, bd, cC, cD, Q, cE, be, cF, cG, al, am, cH int32
	var cI, cJ, cK, cL, bf, cM, cN, cO, cP, cQ, cR, cS, R, cT, cU, S int32
	var cV, an, F, cW, ao, bg, cX, cY, ap, bh, cZ, c0, aq, bi, c1, c2 int32
	var bj, T, ar, as, bk, c3, c4, u, at, c5, U, c6, c7, c8, c9, da int32
	var G, db, dc, dd, de, df, H, x, bl, bm, au, dg, dh, di, dj, dk int32
	var dl, dm, V, dn, do, bn, dp, dq, av, k, dr, W, ds, bo, dt, du int32
	var X, dv, dw, Y, dx, dy, bp, dz, aw, dA, dB, dC, ax, ay, az, dD int32
	var bq, dE, dF, dG, aA, aB, aC, aD, aE, dH, dI, dJ, dK, dL, dM, I int32
	var dN, dO, dP, br, dQ, J, dR, bs, dS, dT, e, dU, dV, bt, dW, Z int32
	var bu, bv, dX, dY, dZ, K, d0, aF, bw, y, d1, d2, aG, aH, bx, by int32
	var bz, aI, d3, bA, d4, d5, d6, bB, d7, d8, bC, bD, aa, ab, ac, d9 int32
	var bE, ea, eb, bF, ec, bG, aJ, aK, aL, ed, ee, ad, ef, eg, eh, j int32
	var g, l, n, ei, ae, ej, aM, L, ek, aN, bH, el, em, aO, bI, en int32
	var eo, aP, bJ, ep, eq, bK, af, er, aQ, bL, aR, es, aS, et, eu, ev int32
	var ew, ex, aT, ey, ez, eA, f, aU, bM, eB, eC, eD, eE, eF, eG, eH int32
	var ag, eI, bN, z, bO, eJ, aV, eK, bP, bQ, aW, eL, bR, eM, eN, ah int32
	var eO, A, B, eP, eQ, bS, eR, bT, aX, aY, eS, eT, eU, aZ, a0, a1 int32
	var eV, eW, eX, eY, eZ, e0, a2, e1, e2, e3, e4, e5, o, p, q, r int32
	var s, e6, e7, e8, e9, fa, fb, C, fc, fd, fe int32
	_ = dE
	D = 0
	bU = m.G1
	if bU == 2 {
		goto q
	}
	d = l0
	c = l1
	a3 = D
	a4 = D
	w = D
	ai = D
r:
	b5 = m.G1
	if b5 == 2 {
		goto s
	}
	i = D
t:
	cc = m.G1
	if cc == 0 {
		goto u
	}
	E = a3
	t = a4
v:
	ce = m.G1
	if E != 0 {
		goto w
	}
	a6 = 1
x:
	if a6 != 0 {
		goto y
	}
	bG = d
	aJ = c
	aK = E
	aL = w
z:
	ed = m.G1
	if ed == 0 {
		goto A
	}
	ad = bG
B:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(i == 6) != 0 {
		goto C
	}
D:
	eh = m.G1
	if eh == 0 {
		goto E
	}
	j = ad
	g = aJ
	l = aK
	n = aL
b:
	ei = m.G1
	if ei == 0 {
		goto F
	}
	aR = g
G:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(i == 7) != 0 {
		goto H
	}
I:
	e5 = m.G1
	if e5 == 0 {
		goto J
	}
	m.StepsLeft = b
	return
q:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 24
	bY = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = bZ
	c = b4
	a3 = b0
	a4 = b1
	w = b2
	ai = b3
	goto r
a:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = s
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ai
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 24
	m.StepsLeft = b
	return
s:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	i = cb
	goto t
u:
	cd = m.G0
	a5 = cd - 16
	m.G0 = a5
	E = base.B2i32(d == 2)
	t = a5
	goto v
w:
	a6 = ce
	goto x
y:
	cf = m.G1
	a7 = 0
	if base.B2i32(cf == a7)|base.B2i32(i == a7) != 0 {
		goto K
	}
L:
	cS = m.G1
	if cS != 0 {
		goto M
	}
	R = c - 2897
N:
	cT = m.G1
	if cT == 0 {
		goto O
	}
	at = R
P:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(i == 1) != 0 {
		goto Q
	}
R:
	J = at
h:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(i == 2) != 0 {
		goto S
	}
	e = w
T:
	dU = m.G1
	dV = m.G1
	if dV != 0 {
		goto U
	}
	if e == 0 {
		j = d
		g = c
		l = J
		n = e
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e+8)))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	Z = bt
	bu = base.B2i32(dW&15 != 11)
V:
	if bu != 0 {
		goto W
	}
	bv = 1
X:
	if bv != 0 {
		goto Y
	}
	y = Z
Z:
	d1 = m.G1
	if d1 == 0 {
		goto aa
	}
	aI = y
ab:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(i == 4) != 0 {
		goto ac
	}
ad:
	d5 = m.G1
	if d5 == 0 {
		goto ae
	}
	aa = d
	ab = c
	ac = aI
af:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(i == 5) != 0 {
		goto ag
	}
	bF = aa
ah:
	ec = m.G1
	if ec == 0 {
		goto ai
	}
	bG = bF
	aJ = ab
	aK = ac
	aL = e
	goto z
K:
	aj = 0
	cg = m.G1
	if cg == 2 {
		goto aj
	}
	h = d
ak:
	cn = m.G1
	if cn == 2 {
		goto al
	}
	N = aj
am:
	cu = m.G1
	if cu != 0 {
		goto an
	}
	ak = base.B2i32(h == 0)
ao:
	cv = m.G1
	if cv == 0 {
		goto ap
	}
	a9 = ak
	ba = aj
aq:
	cw = m.G1
	if cw == 0 {
		goto ar
	}
	O = h
as:
	cy = m.G1
	bc = 0
	if base.B2i32(cy == bc)|base.B2i32(N == bc) != 0 {
		goto at
	}
au:
	cA = m.G1
	if cA == 0 {
		goto av
	}
	P = O
aw:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(N == 1) != 0 {
		goto ax
	}
ay:
	cD = m.G1
	if cD == 0 {
		goto i
	}
	Q = P
j:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(N == 2) != 0 {
		goto az
	}
aA:
	cG = m.G1
	if cG == 0 {
		goto aB
	}
i:
	cR = m.G1
	if cR == 1 {
		o = d
		p = c
		q = E
		r = w
		s = 0
		goto a
	}
	goto L
aj:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	h = cm
	goto ak
e:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = am
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + bf
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = al
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + bf
	goto i
al:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	N = ct
	goto am
an:
	ak = aj
	goto ao
ap:
	if ak != 0 {
		Q = h
		goto j
	}
	if h&3 != 0 {
		Q = h
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	a9 = a8
	ba = base.B2i32(a8&2048 == 0)
	goto aq
ar:
	if ba != 0 {
		P = h
		goto aw
	}
	if a9&8223 == 8194 {
		goto aC
	}
	bb = h
aD:
	O = bb
	goto as
aC:
	cx = *(*int32)(unsafe.Add(a, uint32(h+68)))
	bb = cx
	goto aD
at:
	m.StepsLeft = b - 1
	Fn5243(m, O)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		al = O
		am = 0
		goto e
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn4425(m, P)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cC = m.G1
	if cC == bd {
		al = P
		am = bd
		goto e
	}
	goto ay
az:
	be = 2
	m.StepsLeft = b - 1
	Fn5102(m, Q, be)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		al = Q
		am = be
		goto e
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	R = E
	goto N
O:
	switch R {
	case 0, 16:
		goto k
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		J = R
		goto h
	default:
	}
	if c == 3281 {
		goto k
	}
	cU = base.B2i32(c != 3233)
	if c != 3233 {
		J = cU
		goto h
	}
k:
	S = 0
	cV = m.G0
	an = cV - 16
	if 174 < uint32(c) {
		goto aE
	}
	F = c
aF:
	if F == 0 {
		u = S
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(cW) <= uint32(F) {
		u = S
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ao
	bg = ao + 20
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ao+16))))
	if cX&1 == 0 {
		goto aG
	}
	ap = bg
aH:
	bh = int32(uint32(F) >> 9)
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(cZ) <= uint32(bh) {
		T = S
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(c0+bh<<2)))
	if aq == 0 {
		T = S
		goto l
	}
	bi = aq + 20
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+16))))
	if c1&1 == 0 {
		goto aI
	}
	bj = bi
aJ:
	T = bj + F&511<<3 + 8
l:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = an + 12
	ar = 0
	if T == ar {
		u = ar
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if as == 0 {
		u = ar
		goto c
	}
	bk = as + 16
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if c3&32 == 0 {
		u = bk
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	u = c4
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	at = u
	goto P
aE:
	F = int32(uint32(c) >> 4)
	goto aF
aG:
	cY = *(*int32)(unsafe.Add(a, uint32(bg)))
	ap = cY
	goto aH
aI:
	c2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = c2
	goto aJ
Q:
	U = 0
	c6 = m.G1
	if c6 == 2 {
		goto aK
	}
	H = 25196255
	x = t
	bl = U
	bm = U
	au = U
aL:
	dg = m.G1
	if dg == 2 {
		goto aM
	}
	V = U
aN:
	dn = m.G1
	if dn == 0 {
		goto aO
	}
	av = bl
	k = bm
aP:
	dr = m.G1
	if dr == 0 {
		goto aQ
	}
	W = av
aR:
	ds = m.G1
	bo = 0
	if base.B2i32(ds == bo)|base.B2i32(V == bo) != 0 {
		goto aS
	}
	X = W
aT:
	dv = m.G1
	if dv == 0 {
		goto aU
	}
	Y = au
aV:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(V == 1) != 0 {
		goto aW
	}
	aw = x
aX:
	dA = m.G1
	if dA == 0 {
		goto aY
	}
	ax = H
	ay = aw
	az = X
aZ:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(V == 2) != 0 {
		goto a0
	}
m:
	dG = m.G1
	if dG == 0 {
		goto a1
	}
n:
	br = 1
	dQ = m.G1
	if dQ == br {
		o = d
		p = c
		q = at
		r = w
		s = br
		goto a
	}
	goto R
aK:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 20
	da = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(G)))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	de = *(*int32)(unsafe.Add(a, uint32(G)+16))
	df = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = db
	x = df
	bl = dc
	bm = dd
	au = de
	goto aL
f:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = aE
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aA
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aD
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 20
	goto n
aM:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	V = dm
	goto aN
aO:
	do = m.G0
	bn = do - 16
	m.G0 = bn
	m.StepsLeft = b - 1
	dp = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	av = base.B2i32(dq == 2)
	k = bn
	goto aP
aQ:
	if av != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	W = k + 8
	goto aR
aS:
	m.StepsLeft = b - 1
	dt = Fn11179(m, W)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		aA = H
		aB = x
		aC = W
		aD = au
		aE = 0
		goto f
	}
	X = dt
	goto aT
aU:
	dw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Y = dw
	goto aV
aW:
	m.StepsLeft = b - 1
	dy = Fn5107(m, 0, X, Y, H, x)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dz = m.G1
	if dz == bp {
		aA = H
		aB = x
		aC = X
		aD = Y
		aE = bp
		goto f
	}
	aw = dy
	goto aX
aY:
	dB = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aw
	dC = *(*int32)(unsafe.Add(a, _consts[67]))
	ax = dB
	ay = dC
	az = k + 12
	goto aZ
a0:
	bq = 1
	m.StepsLeft = b - 1
	dE = Fn11034(m, ax, ay, bq, az)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == bq {
		aA = ax
		aB = ay
		aC = az
		aD = Y
		aE = 2
		goto f
	}
	goto m
a1:
	m.G0 = k + 16
	goto n
S:
	bs = 0
	m.StepsLeft = b - 1
	dS = Fn10978(m, d, c, bs, bs)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		o = d
		p = c
		q = J
		r = w
		s = 2
		goto a
	}
	e = dS
	goto T
U:
	Z = J
	bu = ai
	goto V
W:
	bv = dU
	goto X
Y:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(i == 3) != 0 {
		goto a2
	}
	K = Z
a3:
	d0 = m.G1
	if d0 == 0 {
		goto a4
	}
	bw = K
a5:
	y = bw
	goto Z
a2:
	m.StepsLeft = b - 1
	dY = Fn11039(m, 2, e, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		o = d
		p = c
		q = Z
		r = e
		s = 3
		goto a
	}
	K = dY
	goto a3
a4:
	if K == 0 {
		j = d
		g = c
		l = K
		n = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if aF == 0 {
		j = d
		g = c
		l = aF
		n = e
		goto b
	}
	bw = aF
	goto a5
aa:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	switch d2&15 - 7 {
	case 0:
		j = d
		g = c
		l = y
		n = e
		goto b
	default:
		bz = y
	case 4:
		goto a6
	}
a7:
	aI = bz
	goto ab
a6:
	aG = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if aG == 0 {
		j = d
		g = c
		l = aG
		n = e
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	if aH == 0 {
		j = d
		g = c
		l = aH
		n = e
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	by = base.B2i32(bx&15 == 7)
	if bx&15 == 7 {
		j = d
		g = c
		l = by
		n = e
		goto b
	}
	bz = by
	goto a7
ac:
	bA = 1
	m.StepsLeft = b - 1
	Fn10996(m, d, c, 7, 0, bA)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == bA {
		o = d
		p = c
		q = aI
		r = e
		s = 4
		goto a
	}
	goto ad
ae:
	if c&1 != 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	d6 = Fn10035(m, c)
	a = m.M
	b = m.StepsLeft
	bB = d6
a9:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bB
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d7&8223 == 8194 {
		goto ba
	}
	bC = 3041
	bD = d
bb:
	aa = bD
	ab = bC
	ac = t + 12
	goto af
a8:
	bB = c<<8 | 14
	goto a9
ba:
	d8 = *(*int32)(unsafe.Add(a, uint32(d+68)))
	bC = 3057
	bD = d8
	goto bb
ag:
	bE = 1
	m.StepsLeft = b - 1
	ea = Fn10999(m, aa, ab, bE, ac)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == bE {
		o = aa
		p = ab
		q = ac
		r = e
		s = 5
		goto a
	}
	bF = ea
	goto ah
ai:
	m.G0 = t + 16
	m.StepsLeft = b
	return
A:
	ee = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = ee
	goto B
C:
	m.StepsLeft = b - 1
	Fn5099(m, ad, 25282674, 0)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		o = ad
		p = aJ
		q = aK
		r = aL
		s = 6
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ae = 0
	ej = m.G0
	aM = ej - 16
	if 174 < uint32(g) {
		goto bc
	}
	L = g
bd:
	if L == 0 {
		aQ = ae
		goto o
	}
	ek = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(ek) <= uint32(L) {
		aQ = ae
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aN
	bH = aN + 20
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aN+16))))
	if el&1 == 0 {
		goto be
	}
	aO = bH
bf:
	bI = int32(uint32(L) >> 9)
	en = *(*int32)(unsafe.Add(a, uint32(aO)))
	if uint32(en) <= uint32(bI) {
		af = ae
		goto p
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(eo+bI<<2)))
	if aP == 0 {
		af = ae
		goto p
	}
	bJ = aP + 20
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aP+16))))
	if ep&1 == 0 {
		goto bg
	}
	bK = bJ
bh:
	af = bK + L&511<<3 + 8
p:
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aM + 12
	if af == 0 {
		goto bi
	}
	er = *(*int32)(unsafe.Add(a, uint32(af+4)))
	aQ = er
o:
	bL = aQ
bj:
	aR = bL
	goto G
bc:
	L = int32(uint32(g) >> 4)
	goto bd
be:
	em = *(*int32)(unsafe.Add(a, uint32(bH)))
	aO = em
	goto bf
bg:
	eq = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = eq
	goto bh
bi:
	bL = 0
	goto bj
H:
	aS = 0
	et = m.G1
	if et == 2 {
		goto bk
	}
	f = j
	aU = aR
	bM = aS
bl:
	eB = m.G1
	if eB == 2 {
		goto bm
	}
	ag = aS
bn:
	eI = m.G1
	if eI == 0 {
		goto bo
	}
	z = bM
	bO = aS
bp:
	eJ = m.G1
	if eJ == 0 {
		goto bq
	}
	aW = z
br:
	eL = m.G1
	bR = 0
	if base.B2i32(eL == bR)|base.B2i32(ag == bR) != 0 {
		goto bs
	}
	ah = aW
bt:
	eO = m.G1
	if base.B2i32(eO == 0)&base.B2i32(ah != 10) != 0 {
		aX = f
		aY = ah
		goto bu
	}
	A = f
	B = ah
d:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(ag == 1) != 0 {
		goto bv
	}
	bT = B
bw:
	aX = A
	aY = bT
bu:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(ag == 2) != 0 {
		goto bx
	}
by:
	eU = m.G1
	if eU == 0 {
		goto bz
	}
bA:
	e4 = m.G1
	if e4 == 1 {
		o = j
		p = aR
		q = l
		r = n
		s = 7
		goto a
	}
	goto I
bk:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 12
	ex = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(aT)))
	ez = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	f = ey
	aU = eA
	bM = ez
	goto bl
g:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = a1
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 12
	goto bA
bm:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	ag = eH
	goto bn
bo:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	z = bN
	bO = base.B2i32(bN&8223 != 8194)
	goto bp
bq:
	if bO == 0 {
		goto bB
	}
	if f == 0 {
		A = f
		B = z
		goto d
	}
	if f&3 != 0 {
		A = f
		B = z
		goto d
	}
	bQ = base.B2i32(z&31 != 3)
	if z&31 != 3 {
		A = f
		B = bQ
		goto d
	}
	aW = bQ
	goto br
bB:
	aV = *(*int32)(unsafe.Add(a, uint32(f+68)))
	eK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if eK&30 == 2 {
		goto bC
	}
	bP = f
bD:
	A = bP
	B = aV
	goto d
bC:
	bP = aV
	goto bD
bs:
	m.StepsLeft = b - 1
	eM = Fn9568(m, 25368981, 41)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		aZ = f
		a0 = aW
		a1 = 0
		goto g
	}
	ah = eM
	goto bt
bv:
	m.StepsLeft = b - 1
	eQ = Fn9568(m, 25368793, 40)
	a = m.M
	b = m.StepsLeft
	bS = 1
	eR = m.G1
	if eR == bS {
		aZ = A
		a0 = B
		a1 = bS
		goto g
	}
	bT = eQ
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn8156(m, aY, aX, aU)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		aZ = aX
		a0 = aY
		a1 = 2
		goto g
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11608(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aZ, a0, a1, a2, a3, d, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, g, au, H, h, av, l, I, r, J, i, j, bf, bg, bh int32
	var bi, bj, bk, bl, n, bm, bn, aw, s, o, bo, bp, ax, ay, P, ai int32
	var t, bq, K, az, aj, ak, al, br, aA, bs, bt, Q, R, bu, aB, bv int32
	var am, bw, bx, S, k, by, bz, bA, bB, bC, bD, bE, bF, T, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, aC, aD, bO, bP, aE, bQ, bR, bS, bT, bU int32
	var bV, aF, bW, bX, bY, bZ, b0, aG, aH, b1, f, b2, b3, U, b4, aI int32
	var b5, b6, b7, b8, b9, V, ca, cb, cc, cd, an, ao, W, aJ, ce, cf int32
	var cg, ch, ci, cj, ck, aK, cl, cm, L, ap, aq, cn, aL, ar, co, cp int32
	var aM, cq, cr, cs, ct, cu, cv, cw, X, cx, cy, cz, aN, cA, aO, cB int32
	var aP, aQ, aR, u, N, aS, p, aT, v, aU, cC, aV, cD, cE, aW, cF int32
	var cG, q, Y, w, cH, cI, cJ, as, cK, cL, O, aX, cM, cN, cO, aY int32
	var at, cP, Z, aa, ab, ac, ad, ae, af, ag, ah, cQ, cR, cS, x, y int32
	var z, A, B, C, D, E, F, G, cT, cU, cV, cW, cX, cY, e, cZ int32
	var c0, c1 int32
	c = 0
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	g = l0
	au = c
	H = c
	h = c
	av = c
	l = c
	I = c
	r = c
	J = c
	i = c
	j = c
g:
	bf = m.G1
	if bf == 2 {
		goto h
	}
	n = c
i:
	bm = m.G1
	if bm == 0 {
		goto j
	}
	s = au
	o = av
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	P = s
	ai = H
	t = I
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	ak = ai
	al = J
o:
	br = m.G1
	aA = 0
	if base.B2i32(br == aA)|base.B2i32(n == aA) != 0 {
		goto p
	}
q:
	bt = m.G1
	if bt == 0 {
		goto r
	}
	Q = ak
	R = al
s:
	bu = m.G1
	if bu == 0 {
		goto t
	}
	S = P
	k = r
u:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	f = l
w:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	U = S
y:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
	aO = U
A:
	cB = m.G1
	if cB == 0 {
		goto B
	}
	aQ = Q
	aR = t
	u = R
	N = i
C:
	aS = aO
	p = aQ
	aT = h
	v = aR
	aU = j
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = m.G1
	if cC == 0 {
		goto E
	}
	q = aS
	Y = aT
	w = aU
F:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(n == 3) != 0 {
		goto G
	}
	as = Y
H:
	cK = m.G1
	cL = m.G1
	if cL != 0 {
		goto I
	}
	O = base.B2i32(as == 0)
J:
	if O != 0 {
		goto K
	}
	aX = 1
L:
	if aX != 0 {
		goto M
	}
	at = q
N:
	cP = m.G1
	if cP == 0 {
		goto O
	}
	Z = at
	aa = p
	ab = O
	ac = f
	ad = v
	ae = k
	af = u
	ag = N
	ah = w
b:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(n == 5) != 0 {
		goto P
	}
Q:
	cS = m.G1
	if cS == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 44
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
	bc = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+40))
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = a4
	au = be
	H = a5
	h = a6
	av = a7
	l = ba
	I = a8
	r = a9
	J = bb
	i = bc
	j = bd
	goto g
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = G
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = F
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 44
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
	n = bl
	goto i
j:
	bn = m.G0
	aw = bn - 16
	m.G0 = aw
	s = base.B2i32(g == 0)
	o = aw
	goto k
l:
	if s != 0 {
		Z = s
		aa = H
		ab = h
		ac = l
		ad = I
		ae = r
		af = J
		ag = i
		ah = j
		goto b
	}
	if g&3 != 0 {
		Z = s
		aa = H
		ab = h
		ac = l
		ad = I
		ae = r
		af = J
		ag = i
		ah = j
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if bp&31 != 12 {
		Z = s
		aa = H
		ab = h
		ac = l
		ad = I
		ae = r
		af = J
		ag = i
		ah = j
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ay = ax & -2
	P = ay
	ai = ay
	t = ax
	goto m
n:
	K = ai
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = base.B2i32(K == 27884644)
	if K == 27884644 {
		Q = K
		R = az
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if aj != 0 {
		K = aj
		goto S
	}
	ak = aj
	al = az
	goto o
p:
	m.StepsLeft = b - 1
	Fn5139(m, P, 27884644)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		x = P
		y = ak
		z = h
		A = l
		B = t
		C = r
		D = al
		E = i
		F = j
		G = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aB = g + 20
	if t&1 == 0 {
		goto T
	}
	am = aB
U:
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	S = bx << 1
	k = am
	goto u
T:
	bv = *(*int32)(unsafe.Add(a, uint32(aB)))
	am = bv
	goto U
v:
	bz = m.G1
	if bz == 2 {
		goto V
	}
	T = S
W:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto X
	}
	aC = 0
Y:
	if base.B2i32(bG == 0)|base.B2i32(aC == 0) != 0 {
		goto Z
	}
	aE = T
aa:
	bQ = m.G1
	if bQ == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aH = 1
	b1 = m.G1
	if b1 == aH {
		x = S
		y = Q
		z = h
		A = l
		B = t
		C = k
		D = R
		E = i
		F = j
		G = aH
		goto a
	}
	f = aG
	goto w
V:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	T = bF
	goto W
ac:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aD
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aF = 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + aF
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = T
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + aF
	aG = 0
	goto c
X:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aC = bN
	goto Y
Z:
	aD = 0
	m.StepsLeft = b - 1
	bO = Fn4026(m, aD, T)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto ac
	}
	aE = bO
	goto aa
ab:
	aG = aE
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	U = b3
	goto y
z:
	aI = 0
	b5 = m.G1
	if b5 == 2 {
		goto ad
	}
	an = U
	ao = 5311
	W = f
	aJ = aI
ae:
	ce = m.G1
	if ce == 2 {
		goto af
	}
	aK = aI
ag:
	cl = m.G1
	if cl == 0 {
		goto ah
	}
	ap = ao
	aq = aJ
ai:
	cn = m.G1
	aL = 0
	if base.B2i32(cn == aL)|base.B2i32(aK == aL) != 0 {
		goto aj
	}
	aM = W
ak:
	cq = m.G1
	if cq == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cA = m.G1
	if cA == 1 {
		x = U
		y = Q
		z = h
		A = f
		B = t
		C = k
		D = R
		E = i
		F = j
		G = 2
		goto a
	}
	aO = aN
	goto A
ad:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(V)))
	cb = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(V)+12))
	an = ca
	ao = cb
	W = cc
	aJ = cd
	goto ae
am:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ar
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(X))) = an
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aq
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	aN = 0
	goto d
af:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aK = ck
	goto ag
ah:
	cm = m.G0
	L = cm - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ao
	ap = L + 8
	aq = L
	goto ai
aj:
	ar = 0
	m.StepsLeft = b - 1
	co = Fn9484(m, an, 4482, ar, ap, ar)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto am
	}
	aM = co
	goto ak
al:
	m.G0 = aq + 16
	aN = aM
	goto d
B:
	aP = 0
	aQ = aP
	aR = aP
	u = f + 12
	N = f + 20
	goto C
E:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if aV&8192 == 0 {
		goto an
	}
	if p < int32(uint32(aV)>>15)&127 {
		aW = u
		goto e
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = o + 12
	m.G0 = o + 16
	m.StepsLeft = b
	return g
e:
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	cG = *(*int32)(unsafe.Add(a, uint32(aW+v)))
	q = cG
	Y = cF
	w = o + 8
	goto F
an:
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if cD <= p {
		goto ao
	}
	cE = *(*int32)(unsafe.Add(a, uint32(N)))
	aW = cE
	goto e
G:
	m.StepsLeft = b - 1
	cI = Fn9464(m, Y, q, w)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		x = q
		y = p
		z = Y
		A = f
		B = v
		C = k
		D = u
		E = N
		F = w
		G = 3
		goto a
	}
	as = cI
	goto H
I:
	O = as
	goto J
K:
	aX = cK
	goto L
M:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(n == 4) != 0 {
		goto ap
	}
	aY = q
aq:
	at = aY
	goto N
ap:
	m.StepsLeft = b - 1
	cN = Fn11114(m, q)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		x = q
		y = p
		z = O
		A = f
		B = v
		C = k
		D = u
		E = N
		F = w
		G = 4
		goto a
	}
	aY = cN
	goto aq
O:
	aS = at
	p = p + 2
	aT = O
	v = v + 8
	aU = w
	goto D
P:
	m.StepsLeft = b - 1
	Fn5140(m, g, 25223763)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		x = Z
		y = aa
		z = ab
		A = ac
		B = ad
		C = ae
		D = af
		E = ag
		F = ah
		G = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ax, C, D, t, E, F, G, u, H, I, J, K, L, N, v, f int32
	var O, P, w, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var x, ad, g, d, ay, ae, az, af, aA, e, h, n, ag, o, p, ah int32
	var ai, aj, ak, al, y, q, r, am, j, an, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, i, aM, c, ao, ap, aq, ar int32
	var k, aN, aO, aP, aQ, aR, z, as, aS, at, A, au, aT, aU, aV, aW int64
	var s, av, B, aX, aY, aZ, aw, l, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf int64
	ax = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	C = ax - 1
	k = base.I64_extend_i32_u(l2)
	if uint32(l2) <= 8 {
		goto g
	}
	if 17 <= uint32(l2) {
		goto h
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l1+l2-8)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	aw = 5871781006564002453
	l = (aY ^ (aZ^k)*aw) * aw
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = base.I32_wrap_i64(int64(uint64(l)>>32) ^ l)
	T = C & S
	U = R + T<<3
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = V & 1073741823
	if W != 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return 0
g:
	if 4 <= uint32(l2) {
		goto k
	}
	if l2 == 0 {
		z = 0
		goto e
	}
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(l1))))
	D = 1
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(l1+int32(uint32(l2)>>(uint(D)%32))))))
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(l1+l2-D))))
	z = aP | aQ<<8 | aR<<16 ^ k
e:
	l = z * 5871781006564002453
	goto d
k:
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(l1+l2-4))))
	z = aN | aO<<32 ^ k
	goto e
h:
	t = l2 - 8
	E = 24
	if t&E == E {
		goto l
	}
	F = 3
	G = (int32(uint32(t)>>(uint(F)%32)) + 1) & F
	as = k
	u = l1
	H = l2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 8
	J = H - I
	K = u + I
	aS = *(*int64)(unsafe.Add(a, uint32(u)))
	at = (aS ^ as) * 5871781006564002453
	L = G - 1
	if L != 0 {
		G = L
		as = at
		u = K
		H = J
		goto m
	}
	A = at
	N = K
	v = J
n:
	if 24 <= uint32(t) {
		goto o
	}
	B = A
	Q = v
p:
	if Q == 0 {
		l = B
		goto d
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l1+l2-8)))
	l = (aX ^ B) * 5871781006564002453
	goto d
l:
	A = k
	N = l1
	v = l2
	goto n
o:
	au = A
	f = N
	O = v
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int64)(unsafe.Add(a, uint32(f+24)))
	aU = *(*int64)(unsafe.Add(a, uint32(f+16)))
	aV = *(*int64)(unsafe.Add(a, uint32(f+8)))
	aW = *(*int64)(unsafe.Add(a, uint32(f)))
	s = 5871781006564002453
	av = (aT ^ (aU^(aV^(aW^au)*s)*s)*s) * s
	P = 32
	w = O - P
	if 7 < uint32(w) {
		au = av
		f = f + P
		O = w
		goto q
	}
	B = av
	Q = w
	goto p
i:
	X = 8
	Y = l2 - X
	Z = l2 - 4
	aa = 2
	ab = l2 - aa
	ac = W
	x = U
	ad = T
	g = V
	d = R
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if ay != S {
		c = d
		goto a
	}
	ae = 4
	az = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	af = az + ac<<3
	aA = *(*int32)(unsafe.Add(a, uint32(af-ae)))
	if aA != l2 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(af-8)))
	if base.B2i32(uint32(l2) < 17) == 0 {
		goto s
	}
	if base.B2i32(uint32(l2) < uint32(X)) == 0 {
		goto t
	}
	if 4 <= uint32(l2) {
		goto u
	}
	if base.B2i32(uint32(l2) < uint32(aa)) == 0 {
		goto v
	}
	if l2 != 1 {
		i = g
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aK != aL {
		c = d
		goto a
	}
	i = g
b:
	m.StepsLeft = b
	return i & 1073741823
a:
	ao = (ad + 1) & C
	ap = c + ao<<3
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = aq & 1073741823
	if ar != 0 {
		ac = ar
		x = ap
		ad = ao
		g = aq
		d = c
		goto r
	}
	goto j
w:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = aM
	goto a
s:
	h = 0
	if 32 <= uint32(l2) {
		goto x
	}
	y = h
y:
	q = l2 - 8
	if uint32(q) <= uint32(y) {
		goto f
	}
	r = y
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(e+r)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l1+r)))
	if a8 == a9 {
		goto A
	}
	an = 0
B:
	if an == 0 {
		goto w
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	i = aB
	goto b
c:
	an = j
	goto B
x:
	n = h
	ag = l2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = l1 + n
	a0 = *(*int64)(unsafe.Add(a, uint32(o)))
	p = e + n
	a1 = *(*int64)(unsafe.Add(a, uint32(p)))
	if a0 != a1 {
		j = h
		goto c
	}
	ah = 8
	a2 = *(*int64)(unsafe.Add(a, uint32(o+ah)))
	a3 = *(*int64)(unsafe.Add(a, uint32(p+ah)))
	if a2 != a3 {
		j = h
		goto c
	}
	ai = 16
	a4 = *(*int64)(unsafe.Add(a, uint32(o+ai)))
	a5 = *(*int64)(unsafe.Add(a, uint32(p+ai)))
	if a4 != a5 {
		j = h
		goto c
	}
	aj = 24
	a6 = *(*int64)(unsafe.Add(a, uint32(o+aj)))
	a7 = *(*int64)(unsafe.Add(a, uint32(p+aj)))
	if a6 != a7 {
		j = h
		goto c
	}
	ak = 32
	al = ag - ak
	if 31 < uint32(al) {
		n = n + ak
		ag = al
		goto C
	}
	y = l2 & -32
	goto y
f:
	ba = *(*int64)(unsafe.Add(a, uint32(e+q)))
	bb = *(*int64)(unsafe.Add(a, uint32(l1+q)))
	j = base.B2i32(ba == bb)
	goto c
A:
	am = r + 8
	if uint32(am) < uint32(q) {
		r = am
		goto z
	}
	goto f
t:
	bc = *(*int64)(unsafe.Add(a, uint32(e)))
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	if bc != bd {
		c = d
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(e+Y)))
	bf = *(*int64)(unsafe.Add(a, uint32(l1+Y)))
	if be == bf {
		i = g
		goto b
	}
	c = d
	goto a
u:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aC != aD {
		c = d
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e+Z)))
	aF = *(*int32)(unsafe.Add(a, uint32(l1+Z)))
	if aE == aF {
		i = g
		goto b
	}
	c = d
	goto a
v:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if aG != aH {
		c = d
		goto a
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(e+ab))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l1+ab))))
	if aI == aJ {
		i = g
		goto b
	}
	c = d
	goto a
}
func Fn11714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, aA, aB, aC, aD, aE, d, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, p, q, j, b, g, X, Y, Z, k, D, aP, aQ, aR, aS, aT int32
	var aU, aV, E, aW, aa, ab, ac, ad, F, G, r, H, I, aX, J, ae int32
	var s, af, t, ag, K, ah, u, h, ai, i, aY, aZ, aj, v, ak, L int32
	var a0, al, am, a1, a2, an, n, a3, l, N, O, a4, a5, w, x, P int32
	var Q, R, a6, a7, y, S, T, U, V, a8, a9, z, o, ba, ao, A int32
	var B, C, bb, ap, bc, bd, be, bf, bg, bh, bi, aq, bj, bk, bl, bm int32
	var bn, bo, bp, ar, bq, br, W, bs, as, at, bt, bu, bv, bw, bx, by int32
	var bz, bA, au, bB, bC, bD, bE, bF, av, bG, bH, aw, ax, ay, az, bI int32
	var bJ, bK, bL, bM, bN, e, bO, bP, bQ int32
	_ = bt
	f = 0
	aA = m.G1
	if aA == 2 {
		goto f
	}
	p = l0
	q = l1
	j = l2
	b = l3
	g = l4
	X = f
	Y = f
	Z = f
	k = f
	D = f
g:
	aP = m.G1
	if aP == 2 {
		goto h
	}
	E = f
i:
	aW = m.G1
	if aW == 0 {
		goto j
	}
	F = f
	G = X
	r = Y
	H = f
	I = Z
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	u = F
	h = r
	ai = H
	i = D
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
	L = k
o:
	a0 = m.G1
	al = 0
	if base.B2i32(a0 == al)|base.B2i32(E == al) != 0 {
		goto p
	}
	an = L
q:
	n = an
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	A = h
	B = n
	C = i
a:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(E == 1) != 0 {
		goto t
	}
u:
	bH = m.G1
	if bH == 0 {
		goto v
	}
	m.StepsLeft = c
	return
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 40
	aE = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	p = aF
	q = aG
	j = aH
	b = aI
	g = aJ
	X = aO
	Y = aK
	Z = aL
	k = aM
	D = aN
	goto g
c:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = az
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = G
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 40
	m.StepsLeft = c
	return
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	E = aV
	goto i
j:
	aa = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ab = j + 6
	ac = ab + g
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	F = ad
	G = ac
	r = aa
	H = base.B2i32(uint32(-2-ad) < uint32(aa))
	I = ab
	goto k
l:
	if H != 0 {
		A = r
		B = k
		C = D
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = 1
	s = r + (F + ae)
	if g == ae {
		K = s
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(s^-1) < uint32(af) {
		A = s
		B = k
		C = J
		goto a
	}
	t = af + s
	if g == 2 {
		K = t
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if uint32(t^-1) < uint32(ag) {
		A = t
		B = k
		C = J
		goto a
	}
	K = ag + t
d:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	u = ah
	h = K
	ai = base.B2i32(ah == 0)
	i = J
	goto m
n:
	if ai != 0 {
		ak = k
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u+4)))
	aj = u + 8
	v = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(aZ-v) < uint32(h) {
		ak = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = h + v
	n = u + v + 12
	goto r
e:
	L = ak
	goto o
p:
	am = 1
	m.StepsLeft = c - 1
	a1 = Fn11646(m, q, h, am)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == am {
		aw = h
		ax = L
		ay = i
		az = 0
		goto c
	}
	an = a1
	goto q
s:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if l != 0 {
		goto w
	}
x:
	N = l + n
	O = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if O != 0 {
		goto y
	}
	w = N
z:
	if g == 1 {
		z = w
		o = l
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	P = x - l
	if P != 0 {
		goto A
	}
B:
	Q = w + P
	R = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if R != 0 {
		goto C
	}
	y = Q
D:
	if g == 2 {
		goto E
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	T = S - x
	if T != 0 {
		goto F
	}
G:
	U = y + T
	V = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if V == 0 {
		z = U
		o = S
		goto b
	}
	if V != 0 {
		goto H
	}
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	z = a9 + U
	o = S
b:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ao = ba - o + 1
	if ao != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	m.StepsLeft = c
	return
w:
	base.MemoryCopy(m, n, i, l)
	goto x
y:
	if O != 0 {
		goto L
	}
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	w = a5 + N
	goto z
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, N, a4, O)
	goto M
A:
	base.MemoryCopy(m, w, l+i, P)
	goto B
C:
	if R != 0 {
		goto N
	}
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	y = a7 + Q
	goto D
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	base.MemoryCopy(m, Q, a6, R)
	goto O
E:
	z = y
	o = x
	goto b
F:
	base.MemoryCopy(m, y, x+i, T)
	goto G
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	base.MemoryCopy(m, U, a8, V)
	goto I
J:
	base.MemoryCopy(m, z, o+i, ao)
	goto K
t:
	ap = 0
	bc = m.G1
	if bc == 2 {
		goto P
	}
	aq = ap
Q:
	bj = m.G1
	if bj == 2 {
		goto R
	}
	ar = ap
S:
	bq = m.G1
	if bq == 0 {
		goto T
	}
	W = aq
U:
	bs = m.G1
	as = 0
	if base.B2i32(bs == as)|base.B2i32(ar == as) != 0 {
		goto V
	}
W:
	bv = m.G1
	if bv == 0 {
		goto X
	}
Y:
	av = 1
	bG = m.G1
	if bG == av {
		aw = A
		ax = B
		ay = C
		az = av
		goto c
	}
	goto u
P:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	aq = bi
	goto Q
Z:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + au
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = W
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + au
	goto Y
R:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ar = bp
	goto S
T:
	br = *(*int32)(unsafe.Add(a, _consts[68]))
	W = br
	goto U
V:
	at = 1
	m.StepsLeft = c - 1
	bt = Fn12712(m, 25394043, 33, at, W)
	a = m.M
	c = m.StepsLeft
	bu = m.G1
	if bu == at {
		goto Z
	}
	goto W
X:
	m.StepsLeft = c - 1
	Fn12559(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12010(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var l, aN, aO, aP, aQ, aR, i, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var w, g, ah, ai, A, t, aj, u, B, a1, a2, a3, a4, a5, a6, a7 int32
	var C, a8, a9, ak, al, ba, D, x, o, bb, bc, am, L, bd, h, N int32
	var b, y, be, bf, bg, v, E, an, j, bh, ao, O, P, Q, F, G int32
	var H, bi, ap, bj, bk, R, bl, f, aq, ar, as, bm, bn, e, c, p int32
	var bo, I, S, bp, at, bq, J, br, z, T, U, V, W, bs, bt, au int32
	var bu, av, X, K, bv, n, q, r, s, bw, Y, aw, ax, ay, az, aA int32
	var bx, aB, aC, aD, aE, aF, aG, by, aH, bz, bA, bB, bC, bD, bE, bF int32
	var aI, bG, bH, bI, bJ, bK, bL, bM, aJ, bN, bO, Z, bP, aK, aL, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, aM, bY, bZ, b0, b1, b2, b3, b4, aa int32
	var ab, ac, ad, ae, af, ag, b5, b6, b7, b8, b9, ca, k, cb, cc, cd int32
	var ce int64
	_ = bQ
	l = 0
	aN = m.G1
	if aN == 2 {
		goto e
	}
	w = l0
	g = l1
	ah = l
	ai = l
	A = l
	t = l
	aj = l
	u = l
	B = l
f:
	a1 = m.G1
	if a1 == 2 {
		goto g
	}
	C = l
h:
	a8 = m.G1
	if a8 == 0 {
		goto i
	}
	D = ah
	x = ai
	o = aj
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	h = D
	N = x
	b = A
	y = B
l:
	be = m.G1
	if be == 0 {
		goto m
	}
	F = N
	G = t
	H = u
n:
	bi = m.G1
	ap = 0
	if base.B2i32(bi == ap)|base.B2i32(C == ap) != 0 {
		goto o
	}
	R = h
p:
	bl = m.G1
	if bl == 0 {
		n = R
		q = F
		r = G
		s = H
		goto a
	}
	f = R
	aq = F
	ar = G
	as = H
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	e = aq
	c = ar
	p = as
s:
	bo = m.G1
	if bo == 0 {
		goto t
	}
	V = f
	W = p
u:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(C == 1) != 0 {
		goto v
	}
	av = V
w:
	X = W
	K = av
x:
	bv = m.G1
	if bv == 0 {
		goto y
	}
z:
	n = K
	q = e
	r = c
	s = X
a:
	bw = m.G1
	if bw == 0 {
		goto A
	}
B:
	Y = n
	aw = q
	ax = b
	ay = r
	az = s
	aA = y
C:
	bx = m.G1
	if bx == 0 {
		goto D
	}
	aB = Y
	aC = aw
	aD = ax
	aE = ay
	aF = az
	aG = aA
E:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(C == 2) != 0 {
		goto F
	}
G:
	b4 = m.G1
	if b4 == 0 {
		goto H
	}
	m.StepsLeft = d
	return
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 36
	aR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = aS
	g = a0
	ah = aT
	ai = aU
	A = aV
	t = aW
	aj = aX
	u = aY
	B = aZ
	goto f
b:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = ag
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = af
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 36
	m.StepsLeft = d
	return
g:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	C = a7
	goto h
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ak = int32(uint32(a9) >> 6)
	al = ak - 1
	ba = *(*int32)(unsafe.Add(a, uint32(g+12)))
	D = ak
	x = base.B2i32(al == ba)
	o = al
	goto j
k:
	if x == 0 {
		goto I
	}
	if D == 0 {
		aB = D
		aC = x
		aD = A
		aE = t
		aF = u
		aG = B
		goto E
	}
	am = o << 1
	if o != 0 {
		goto J
	}
	L = 2
K:
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	h = bd
	N = am
	b = L << 3
	y = L
	goto l
I:
	bc = *(*int32)(unsafe.Add(a, uint32(g+16)))
	Y = bc
	aw = x
	ax = A
	ay = t
	az = u
	aA = B
	goto C
J:
	L = am
	goto K
m:
	if o != 0 {
		f = h
		aq = N
		ar = t
		as = u
		goto q
	}
	bf = base.B2i32(h == 0)
	if h == 0 {
		O = bf
		P = t
		Q = u
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h+4)))
	v = *(*int32)(unsafe.Add(a, uint32(h+8)))
	E = bg - v
	an = h + v
	j = (-12 - an) & 7
	bh = base.B2i32(uint32(E) < uint32(j))
	if uint32(E) < uint32(j) {
		O = v
		P = j
		Q = bh
		goto c
	}
	ao = base.B2i32(uint32(E-j) < uint32(b))
	if uint32(E-j) < uint32(b) {
		O = v
		P = j
		Q = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h+8))) = j + (v + b)
	n = j + (an + 12)
	q = v
	r = j
	s = ao
	goto a
c:
	F = O
	G = P
	H = Q
	goto n
o:
	m.StepsLeft = d - 1
	bj = Fn11646(m, w, b, 8)
	a = m.M
	d = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		aa = h
		ab = F
		ac = b
		ad = G
		ae = H
		af = y
		ag = 0
		goto b
	}
	R = bj
	goto p
r:
	bn = *(*int32)(unsafe.Add(a, uint32(g+16)))
	e = bn
	c = o << 3
	p = base.B2i32(f == 0)
	goto s
t:
	if p == 0 {
		goto L
	}
	bq = base.B2i32(uint32(c) < uint32(b))
	if uint32(c) < uint32(b) {
		T = bq
		U = p
		goto d
	}
	n = e
	q = e
	r = c
	s = p
	goto a
d:
	V = T
	W = U
	goto u
M:
	J = (0 - S) & 7
	br = *(*int32)(unsafe.Add(a, uint32(f+4)))
	z = br - I
	if uint32(z) < uint32(J) {
		T = f
		U = z
		goto d
	}
	if uint32(z-J) < uint32(b) {
		T = f
		U = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f+8))) = J + (I + b)
	X = z
	K = J + S
	goto x
L:
	I = *(*int32)(unsafe.Add(a, uint32(f+8)))
	S = I + f + 12
	if S != e+c {
		goto N
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f+4)))
	at = I - c
	if !(uint32(bp-at) < uint32(b)) {
		*(*int32)(unsafe.Add(a, uint32(f+8))) = b + at
		n = e
		q = e
		r = c
		s = p
		goto a
	}
N:
	if uint32(c) < uint32(b) {
		goto M
	}
	n = e
	q = e
	r = c
	s = p
	goto a
v:
	m.StepsLeft = d - 1
	bt = Fn11646(m, w, b, 8)
	a = m.M
	d = m.StepsLeft
	au = 1
	bu = m.G1
	if bu == au {
		aa = V
		ab = e
		ac = b
		ad = c
		ae = W
		af = y
		ag = au
		goto b
	}
	av = bt
	goto w
y:
	if c == 0 {
		n = K
		q = e
		r = c
		s = X
		goto a
	}
	base.MemoryCopy(m, K, e, c)
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = y
	*(*int32)(unsafe.Add(a, uint32(g+16))) = n
	goto B
D:
	ce = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(Y+o<<3))) = ce
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	m.StepsLeft = d
	return
F:
	aH = 0
	bz = m.G1
	if bz == 2 {
		goto O
	}
	aI = aH
P:
	bG = m.G1
	if bG == 2 {
		goto Q
	}
	aJ = aH
R:
	bN = m.G1
	if bN == 0 {
		goto S
	}
	Z = aI
T:
	bP = m.G1
	aK = 0
	if base.B2i32(bP == aK)|base.B2i32(aJ == aK) != 0 {
		goto U
	}
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
X:
	b3 = m.G1
	if b3 == 1 {
		aa = aB
		ab = aC
		ac = aD
		ad = aE
		ae = aF
		af = aG
		ag = 2
		goto b
	}
	goto G
O:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	aI = bF
	goto P
Y:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + aM
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = Z
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + aM
	goto X
Q:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aJ = bM
	goto R
S:
	bO = *(*int32)(unsafe.Add(a, _consts[68]))
	Z = bO
	goto T
U:
	aL = 1
	m.StepsLeft = d - 1
	bQ = Fn12712(m, 25394043, 33, aL, Z)
	a = m.M
	d = m.StepsLeft
	bR = m.G1
	if bR == aL {
		goto Y
	}
	goto V
W:
	m.StepsLeft = d - 1
	Fn12559(m)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, a8, a9, ba, bb, bc, f, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var h, d, D, i, P, av, aw, ae, ax, bm, bn, bo, bp, bq, br, bs int32
	var j, bt, bu, Q, ay, az, c, af, E, bv, aA, bw, bx, aB, k, R int32
	var by, F, bz, aC, bA, ag, bB, bC, bD, bE, bF, aD, bG, bH, v, aE int32
	var bI, bJ, bK, bL, bM, bN, bO, aF, bP, G, aG, bQ, aH, bR, ah, bS int32
	var aI, bT, bU, aJ, bV, aK, bW, bX, aL, ai, bY, bZ, b0, b1, b2, b3 int32
	var b4, aM, b5, b6, b7, aj, aN, b8, H, b9, ak, aO, ca, aP, w, S int32
	var cb, n, o, cc, T, cd, ce, cf, aQ, cg, U, ch, ci, cj, al, ck int32
	var cl, l, V, W, X, cm, Y, cn, co, cp, x, cq, am, cr, cs, Z int32
	var ct, cu, cv, I, cw, an, cx, cy, cz, cA, cB, aa, cC, cD, cE, cF int32
	var e, J, y, aR, cG, cH, cI, cJ, cK, cL, cM, ao, cN, cO, cP, aS int32
	var cQ, cR, z, aT, cS, cT, A, cU, cV, cW, aU, cX, aV, aW, ab, K int32
	var aX, aY, cY, aZ, cZ, c0, c1, a0, ac, c2, c3, L, ap, c4, c5, a1 int32
	var N, O, c6, c7, c8, aq, ar, as, at, c9, a2, da, a3, a4, a5, a6 int32
	var a7, db, dc, dd, de, df, dg, ad, dh, di, dj, dk, dl, au, dm, dn int32
	var p, q, r, s, t, u, do, dp, dq, dr, ds, dt, g, du, dv, dw int32
	var dx, B int64
	C = 0
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	h = l0
	d = l1
	D = l2
	i = l3
	P = l4
	av = C
	aw = C
	ae = C
	ax = C
l:
	bm = m.G1
	if bm == 2 {
		goto m
	}
	j = C
n:
	bt = m.G1
	if bt == 0 {
		goto o
	}
	c = av
	af = aw
	E = ax
p:
	bv = m.G1
	aA = 0
	if base.B2i32(bv == aA)|base.B2i32(j == aA) != 0 {
		goto q
	}
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	k = af
	R = ae
t:
	by = m.G1
	if by == 0 {
		goto u
	}
	F = R
v:
	bz = m.G1
	if F != 0 {
		goto w
	}
	aC = 1
x:
	if aC != 0 {
		goto y
	}
	w = k
	S = F
z:
	cb = m.G1
	if cb == 0 {
		goto A
	}
B:
	n = w
	o = S
c:
	cc = m.G1
	if cc == 0 {
		goto C
	}
	T = D
D:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
	aQ = T
F:
	cg = m.G1
	if cg != 0 {
		goto G
	}
	U = c + 48
H:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(j == 3) != 0 {
		goto I
	}
	al = d
J:
	ck = m.G1
	if ck == 0 {
		goto K
	}
	l = al
	V = U
	W = n
	X = o
L:
	cm = m.G1
	if cm != 0 {
		goto M
	}
	Y = l + 184
N:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(j == 4) != 0 {
		goto O
	}
	x = Y
P:
	cq = m.G1
	if cq != 0 {
		goto Q
	}
	am = base.B2i32(V != 2)
R:
	cr = m.G1
	if cr == 0 {
		goto S
	}
	Z = am
T:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(j == 5) != 0 {
		goto U
	}
	I = x
V:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(j == 6) != 0 {
		goto W
	}
X:
	dl = m.G1
	if dl == 0 {
		goto Y
	}
	au = I
h:
	dm = m.G1
	if dm == 0 {
		goto Z
	}
e:
	dn = m.G1
	if dn == 0 {
		goto aa
	}
ab:
	m.StepsLeft = b
	return
k:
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
	h = bd
	d = bl
	D = be
	i = bf
	P = bg
	av = bh
	aw = bi
	ae = bj
	ax = bk
	goto l
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = u
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = E
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 36
	m.StepsLeft = b
	return
m:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	j = bs
	goto n
o:
	bu = m.G0
	Q = bu + -64
	m.G0 = Q
	ay = *(*int32)(unsafe.Add(a, uint32(d+204)))
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = ay
	az = d + 196
	dx = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(Q)+48)) = dx
	c = Q
	af = ay
	E = az
	goto p
q:
	m.StepsLeft = b - 1
	Fn12017(m, d)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		p = d
		q = D
		r = i
		s = af
		t = ae
		u = 0
		goto a
	}
	goto r
s:
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	k = aB
	R = base.B2i32(aB == 129)
	goto t
u:
	if R != 0 {
		n = k
		o = R
		goto c
	}
	F = base.B2i32(i&1 == 0)
	goto v
w:
	aC = bz
	goto x
y:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(j == 1) != 0 {
		goto ac
	}
	H = F
ad:
	b9 = m.G1
	if b9 != 0 {
		goto ae
	}
	if H != 0 {
		n = k
		o = H
		goto c
	}
	ak = k - 158
	if int32(1)<<(uint(ak)%32)&385 != 0 {
		goto af
	}
	aO = 0
ag:
	if aO != 0 {
		n = ak
		o = H
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(E)))
	aP = ca
ah:
	w = aP
	S = H
	goto z
ac:
	ag = 0
	bB = m.G1
	if bB == 2 {
		goto ai
	}
	v = k
	aE = ag
aj:
	bI = m.G1
	if bI == 2 {
		goto ak
	}
	aF = ag
al:
	bP = m.G1
	if bP == 0 {
		goto am
	}
	G = aE
	aG = ag
an:
	bQ = m.G1
	if bQ == 0 {
		goto ao
	}
	ah = v
ap:
	bS = m.G1
	aI = 0
	if base.B2i32(bS == aI)|base.B2i32(aF == aI) != 0 {
		goto aq
	}
ar:
	bU = m.G1
	if bU == 0 {
		goto as
	}
	aJ = ah
at:
	bV = m.G1
	if bV == 0 {
		goto au
	}
	aK = aJ
av:
	bW = m.G1
	if bW == 0 {
		goto aw
	}
	aL = G
ax:
	ai = aL
i:
	bY = m.G1
	if bY == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = 1
	b8 = m.G1
	if b8 == aN {
		p = d
		q = D
		r = i
		s = k
		t = F
		u = aN
		goto a
	}
	H = aj
	goto ad
ai:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 8
	bF = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(aD)))
	bH = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	v = bG
	aE = bH
	goto aj
az:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = ah
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = G
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 8
	aj = 0
	goto f
ak:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aF = bO
	goto al
am:
	G = 0
	aG = v - 1
	goto an
ao:
	switch aG {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 16, 18, 36, 41, 84, 85, 86, 117:
	case 10, 56, 157:
		ai = G
		goto i
	default:
		aK = v
		goto av
	case 26, 156, 158, 159, 160, 161, 162, 163:
		aJ = v
		goto at
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v*12)+uint32(_consts[69])))
	bR = base.B2i32(aH == 0)
	if aH == 0 {
		ai = G
		goto i
	}
	ah = bR
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn12616(m, 25308053, 25299486, 13365, 25223994)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto az
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	aj = 1
	goto f
aw:
	bX = *(*int32)(unsafe.Add(a, uint32(aK*12)+uint32(_consts[69])))
	aL = base.B2i32(bX == 0)
	goto ax
ay:
	aj = ai
	goto f
ae:
	aP = k
	goto ah
af:
	aO = base.B2i32(uint32(ak) <= 8)
	goto ag
A:
	if w == 30 {
		n = w
		o = S
		goto c
	}
	if w != 6 {
		l = d
		V = D
		W = w
		X = S
		goto L
	}
	goto B
C:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	T = (P + 1) & 65535
	goto D
E:
	m.StepsLeft = b - 1
	ce = Fn12089(m, d, c, 0, i, T)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		p = d
		q = T
		r = i
		s = n
		t = o
		u = 2
		goto a
	}
	aQ = ce
	goto F
G:
	U = aQ
	goto H
I:
	m.StepsLeft = b - 1
	ci = Fn12151(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		p = d
		q = U
		r = i
		s = n
		t = o
		u = 3
		goto a
	}
	al = ci
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	cl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cl
	goto e
M:
	Y = i
	goto N
O:
	m.StepsLeft = b - 1
	co = Fn12189(m, l, Y)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		p = l
		q = V
		r = Y
		s = W
		t = X
		u = 4
		goto a
	}
	x = co
	goto P
Q:
	am = V
	goto R
S:
	if am != 0 {
		au = x
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	if cs != 3 {
		au = x
		goto h
	}
	Z = (P + 1) & 65535
	goto T
U:
	m.StepsLeft = b - 1
	cu = Fn12172(m, l, x, Z)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		p = l
		q = Z
		r = x
		s = W
		t = X
		u = 5
		goto a
	}
	I = cu
	goto V
W:
	an = 0
	cx = m.G1
	if cx == 2 {
		goto aA
	}
	e = l
	J = I
	y = 1
	aR = an
aB:
	cG = m.G1
	if cG == 2 {
		goto aC
	}
	ao = an
aD:
	cN = m.G1
	if cN == 0 {
		goto aE
	}
	z = aR
	aT = an
aF:
	cS = m.G1
	cT = m.G1
	if cT != 0 {
		goto aG
	}
	switch z {
	case 0:
		goto aH
	default:
		N = y
		O = z
	case 8:
		goto aI
	case 9:
		goto aJ
	}
d:
	c6 = m.G1
	if c6 == 0 {
		goto aK
	}
	aq = e
	ar = J
	as = N
	at = O
aL:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(ao == 1) != 0 {
		goto aM
	}
b:
	dk = m.G1
	if dk == 1 {
		p = l
		q = Z
		r = I
		s = W
		t = X
		u = 6
		goto a
	}
	goto X
aA:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 16
	cB = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	cD = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	e = cC
	J = cD
	y = cE
	aR = cF
	goto aB
j:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = a7
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = a6
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 16
	goto b
aC:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	ao = cM
	goto aD
aE:
	if y != 0 {
		goto aN
	}
aO:
	cP = *(*int32)(unsafe.Add(a, uint32(e+320)))
	aS = cP << 3
	cQ = *(*int32)(unsafe.Add(a, uint32(e+316)))
	cR = *(*int32)(unsafe.Add(a, uint32(aS+cQ)))
	z = cR - 16
	aT = aS
	goto aF
aN:
	cO = *(*int32)(unsafe.Add(a, uint32(e+196)))
	if cO == 54 {
		goto b
	}
	goto aO
g:
	c4 = m.G1
	if c4 == 0 {
		goto aP
	}
	a1 = L
aQ:
	N = a1
	O = ap
	goto d
aG:
	ab = y
	K = z
	aX = aT
aR:
	if aX != 0 {
		goto aS
	}
	aY = 1
aT:
	if aY != 0 {
		goto aU
	}
	ac = ab
aV:
	c2 = m.G1
	if c2 == 0 {
		goto aW
	}
	L = ac
	ap = K
	goto g
aJ:
	cX = base.B2i32(y == 0)
	if y == 0 {
		N = cX
		O = z
		goto d
	}
	aV = e + 196
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	ab = aW
	K = aV
	aX = base.B2i32(aW != 15)
	goto aR
aH:
	cW = *(*int32)(unsafe.Add(a, uint32(e+196)))
	aU = cW - 3
	switch aU {
	case 0, 8:
		goto b
	default:
		N = aU
		O = z
		goto d
	}
aI:
	A = *(*int32)(unsafe.Add(a, uint32(e+196)))
	cU = base.B2i32(17 < uint32(A))
	if 17 < uint32(A) {
		L = A
		ap = cU
		goto g
	}
	cV = base.B2i32(int32(1)<<(uint(A)%32)&165896 == 0)
	if int32(1)<<(uint(A)%32)&165896 == 0 {
		L = A
		ap = cV
		goto g
	}
	goto b
aS:
	aY = cS
	goto aT
aU:
	cY = m.G1
	aZ = 0
	if base.B2i32(cY == aZ)|base.B2i32(ao == aZ) != 0 {
		goto aX
	}
aY:
	c0 = m.G1
	if c0 != 0 {
		goto aZ
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(K)))
	a0 = c1
a0:
	ac = a0
	goto aV
aX:
	m.StepsLeft = b - 1
	Fn12017(m, e)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		a3 = e
		a4 = J
		a5 = ab
		a6 = K
		a7 = 0
		goto j
	}
	goto aY
aZ:
	a0 = ab
	goto a0
aW:
	c3 = base.B2i32(ac == 17)
	if ac == 17 {
		goto b
	}
	N = c3
	O = K
	goto d
aP:
	c5 = base.B2i32(L == 54)
	if L == 54 {
		goto b
	}
	a1 = c5
	goto aQ
aK:
	c7 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	c8 = *(*int32)(unsafe.Add(a, uint32(J+12)))
	aq = e + 276
	ar = c8
	as = e + 4
	at = c7
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn11712(m, as, aq, at, ar, 299)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	da = m.G1
	if da == a2 {
		a3 = aq
		a4 = ar
		a5 = as
		a6 = at
		a7 = a2
		goto j
	}
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	goto e
Z:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	goto e
aa:
	m.G0 = c - -64
	goto ab
}
func Fn12227(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, aY, aZ, a0, a1, a2, e, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, b, h, ap, aq, ar, as, u, at, j, v, bd, be, bf, bg, bh int32
	var bi, bj, w, bk, bl, au, av, bm, aw, ax, x, d, y, z, i, bn int32
	var ay, bo, p, bp, O, bq, az, A, q, aA, P, aB, br, aC, Q, aD int32
	var B, C, R, D, bs, aE, bt, r, s, k, l, bu, bv, aF, aG, bw int32
	var S, n, E, o, bx, by, aH, bz, F, G, H, I, bA, bB, bC, bD int32
	var bE, bF, J, bG, bH, bI, bJ, K, T, U, V, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, aI, aJ, bS, bT, aK, bU, bV, bW, bX, bY, bZ, b0, L int32
	var b1, b2, b3, aL, aM, b4, W, b5, aN, aO, N, aP, aQ, aR, aS, b6 int32
	var b7, b8, b9, X, ca, aT, Y, Z, aa, cb, t, aU, cc, cd, ab, ac int32
	var aV, ad, ae, ce, cf, cg, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ch, ci, cj, ck, cl, cm, f, cn, co, cp int32
	var cq, aW, aX, cr int64
	g = 0
	aY = m.G1
	if aY == 2 {
		goto e
	}
	b = l0
	h = l1
	ap = g
	aq = g
	ar = g
	as = g
	u = g
	at = g
	j = g
	v = g
f:
	bd = m.G1
	if bd == 2 {
		goto g
	}
	w = g
h:
	bk = m.G1
	if bk == 0 {
		goto i
	}
	x = ap
	d = aq
	y = ar
	z = as
	i = at
j:
	bn = m.G1
	if bn == 0 {
		goto k
	}
	B = d
	C = y
	R = u
	D = j
l:
	bs = m.G1
	aE = 0
	if base.B2i32(bs == aE)|base.B2i32(w == aE) != 0 {
		goto m
	}
n:
	r = B
	s = C
	k = R
	l = D
a:
	bu = m.G1
	if bu == 0 {
		goto o
	}
	S = x
	n = r
	E = s
	o = z
p:
	bx = m.G1
	if bx == 0 {
		goto q
	}
	F = S
	G = k
	H = l
	I = v
r:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(w == 1) != 0 {
		goto s
	}
	W = F
t:
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
	aO = G
v:
	N = W
	aP = n
	aQ = aO
	aR = H
	aS = I
w:
	b6 = m.G1
	if b6 == 0 {
		goto x
	}
	Y = N
	Z = aP
	aa = o
y:
	cb = m.G1
	if cb == 0 {
		goto z
	}
	ab = b
	ac = h
	aV = Y
	ad = E
	ae = aQ
A:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(w == 2) != 0 {
		goto B
	}
b:
	cg = m.G1
	if cg == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 40
	a2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = a3
	h = bc
	ap = a4
	aq = a5
	ar = a6
	as = a7
	u = a8
	at = a9
	j = ba
	v = bb
	goto f
c:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ao
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = an
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 40
	m.StepsLeft = c
	return 0
g:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	w = bj
	goto h
i:
	bl = m.G0
	au = bl - 16
	m.G0 = au
	av = h + 8
	bm = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = h + 4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	x = aw
	d = ax
	y = base.B2i32(bm-ax != 2)
	z = av
	i = au
	goto j
k:
	if y != 0 {
		r = d
		s = y
		k = u
		l = j
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bo = base.B2i32(ay != 95)
	if ay != 95 {
		r = d
		s = bo
		k = u
		l = j
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	bp = base.B2i32(p == 48)
	if p == 48 {
		r = d
		s = p
		k = bp
		l = j
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+172)))
	bq = base.B2i32(base.B2i32(uint32((p-48)&255) < 10) == 0)
	if base.B2i32(uint32((p-48)&255) < 10) == 0 {
		r = d
		s = bq
		k = O
		l = j
		goto a
	}
	az = 0
	A = d
	q = 2
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(q) < 8 {
		goto E
	}
	aA = 8
	cq = *(*int64)(unsafe.Add(a, uint32(A)))
	aW = cq ^ base.I64_extend_i32_u(az)*72340172838076673
	aX = -9187201950435737472
	if (72340172838076672-aW|aW)&aX == aX {
		A = A + aA
		q = q - aA
		goto D
	}
F:
	P = 0
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aB = P + A
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if br == az {
		Q = aB
		goto H
	}
	aC = P + 1
	if q != aC {
		P = aC
		goto G
	}
I:
	Q = 0
H:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	if Q != 0 {
		goto J
	}
	aD = 2
K:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aD
	cr = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = cr
	B = d - O
	C = b + 4
	R = O
	D = b + 276
	goto l
E:
	if q == 0 {
		goto I
	}
	goto F
J:
	aD = Q - d
	goto K
m:
	m.StepsLeft = c - 1
	Fn11718(m, C, D, B, 2, 213, i)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		af = b
		ag = h
		ah = x
		ai = B
		aj = C
		ak = z
		al = R
		am = D
		an = v
		ao = 0
		goto c
	}
	goto n
o:
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	aG = b + 32
	bw = *(*int32)(unsafe.Add(a, uint32(aG)))
	S = base.B2i32(aF != bw)
	n = bv
	E = aG
	o = aF
	goto p
q:
	if S != 0 {
		goto L
	}
	by = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if by == n {
		aH = b + 40
		bz = *(*int32)(unsafe.Add(a, uint32(aH)))
		N = bz
		aP = aH
		aQ = k
		aR = l
		aS = v
		goto w
	}
L:
	F = b + 4
	G = b + 40
	H = b + 364
	I = n - o
	goto r
s:
	bB = m.G1
	if bB == 2 {
		goto M
	}
	K = F
	T = H
	U = o
	V = I
N:
	bK = m.G1
	bL = m.G1
	if bL == 2 {
		goto O
	}
	aI = 0
P:
	if base.B2i32(bK == 0)|base.B2i32(aI == 0) != 0 {
		goto Q
	}
	aK = K
R:
	bU = m.G1
	if bU == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aM = 1
	b4 = m.G1
	if b4 == aM {
		af = b
		ag = h
		ah = F
		ai = n
		aj = E
		ak = o
		al = G
		am = H
		an = I
		ao = aM
		goto c
	}
	W = aL
	goto t
M:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 16
	bF = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	bH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = bG
	T = bH
	U = bI
	V = bJ
	goto N
T:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aJ
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = V
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	aL = 0
	goto d
O:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aI = bR
	goto P
Q:
	aJ = 0
	m.StepsLeft = c - 1
	bS = Fn11700(m, K, T, U, V, aJ)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto T
	}
	aK = bS
	goto R
S:
	aL = aK
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(G))) = W
	aN = b + 36
	*(*int32)(unsafe.Add(a, uint32(aN))) = n
	*(*int32)(unsafe.Add(a, uint32(E))) = o
	aO = aN
	goto v
x:
	b7 = *(*int32)(unsafe.Add(a, uint32(b+308)))
	if uint32(N) < uint32(b7) {
		goto U
	}
	X = 0
V:
	ca = *(*int32)(unsafe.Add(a, uint32(b+288)))
	aT = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	Y = base.B2i32(uint32(X) < uint32(aT))
	Z = aT
	aa = X
	goto y
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(b+304)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+N<<2)))
	X = b9
	goto V
z:
	if Y != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if uint32(aU) <= uint32(t) {
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cc == 95 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b+172)))
	ab = t - cd
	ac = aU - t
	aV = t
	ad = b + 4
	ae = b + 276
	goto A
B:
	m.StepsLeft = c - 1
	Fn11712(m, ad, ae, ab, ac, 210)
	a = m.M
	c = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		af = ab
		ag = ac
		ah = aV
		ai = Z
		aj = ad
		ak = aa
		al = ae
		am = aR
		an = aS
		ao = 2
		goto c
	}
	goto b
C:
	m.G0 = i + 16
	m.StepsLeft = c
	return base.B2i32(uint32(Z) <= uint32(aa))
}
func Fn12289(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, a3, a4, a5, a6, a7, j, a8, a9, ba, bb, bc, bd, be, bf, k int32
	var c, y, U, t, V, W, u, bg, bh, bi, bj, bk, bl, bm, D, bn int32
	var bo, X, Y, bp, Z, l, v, bq, br, r, aa, ab, E, ac, ad, w int32
	var e, x, ae, z, bs, bt, F, af, ag, A, bu, ah, bv, bw, ai, s int32
	var bx, aj, G, B, ak, by, H, al, bz, am, I, an, bA, C, ao, ap int32
	var aq, J, ar, as, at, au, av, bB, bC, aw, ax, bD, ay, az, K, aA int32
	var n, f, aB, aC, aD, aE, aF, aG, aH, o, g, aI, bE, aJ, bF, p int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, d, aK, L, aL int32
	var h, aM, bS, aN, aO, bT, aP, bU, N, O, P, Q, bV, aQ, bW, bX int32
	var bY, bZ, b0, b1, b2, aR, b3, b4, b5, b6, b7, b8, b9, aS, ca, cb int32
	var R, cc, aT, aU, cd, ce, cf, cg, ch, ci, cj, ck, aV, cl, cm, cn int32
	var co, cp, aW, cq, cr, aX, aY, aZ, a0, a1, cs, ct, cu, cv, cw, cx int32
	var q, cy, cz, cA int32
	var a2, S, T, cB, cC, cD, cE, cF, cG int64
	_ = cd
	i = 0
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	k = l0
	c = l1
	y = l2
	U = i
	t = i
	V = i
	W = i
	u = i
h:
	bg = m.G1
	if bg == 2 {
		goto i
	}
	D = i
j:
	bn = m.G1
	if bn == 0 {
		goto k
	}
	Z = U
	l = V
	v = W
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	w = i
	e = Z
	x = t
	ae = i
	z = u
n:
	bs = m.G1
	if bs == 0 {
		goto o
	}
p:
	bu = m.G1
	ah = 0
	if base.B2i32(bu == ah)|base.B2i32(D == ah) != 0 {
		goto q
	}
	ai = k
r:
	s = ai
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	ar = e
u:
	as = s
	at = ar
	au = x
	av = z
v:
	bB = m.G1
	if bB == 0 {
		goto w
	}
	N = as
	O = at
	P = au
	Q = av
c:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(D == 1) != 0 {
		goto x
	}
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	m.StepsLeft = b
	return
g:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 32
	a7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+20))
	be = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+28))
	k = a8
	c = a9
	y = ba
	U = bb
	t = bf
	V = bc
	W = bd
	u = be
	goto h
d:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = a1
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aX
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = aZ
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 32
	m.StepsLeft = b
	return
i:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	D = bm
	goto j
k:
	bo = m.G0
	X = bo - 16
	m.G0 = X
	Y = c + 12
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = Y
	l = X
	v = bp
	goto l
m:
	if v == 0 {
		goto A
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if uint32(br) < uint32(int32(uint32(r)>>2)*3) {
		as = k
		at = r
		au = t
		av = u
		goto v
	}
	if r < 0 {
		N = k
		O = r
		P = t
		Q = u
		goto c
	}
	if 134217728 <= uint32(r) {
		N = k
		O = r
		P = t
		Q = u
		goto c
	}
	aa = 1
	ab = r << (uint(aa) % 32)
	E = ab
	ac = ab - aa
B:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	w = ad
	e = E << 4
	x = ac
	ae = base.B2i32(ad == 0)
	z = E
	goto n
A:
	E = 16
	ac = 15
	goto B
o:
	if ae != 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w+4)))
	F = *(*int32)(unsafe.Add(a, uint32(w+8)))
	af = bt - F
	ag = w + F
	A = (-12 - ag) & 7
	if uint32(af) < uint32(A) {
		goto e
	}
	if !(uint32(af-A) < uint32(e)) {
		*(*int32)(unsafe.Add(a, uint32(w+8))) = A + (e + F)
		s = A + (ag + 12)
		goto s
	}
e:
	goto p
q:
	m.StepsLeft = b - 1
	bv = Fn11646(m, k, e, 8)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		aX = k
		aY = e
		aZ = x
		a0 = z
		a1 = 0
		goto d
	}
	ai = bv
	goto r
t:
	if e != 0 {
		goto C
	}
D:
	if v == 0 {
		J = e
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aj == 0 {
		J = e
		goto f
	}
	G = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = v + G<<4
	ak = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ak != 0 {
		goto F
	}
	ap = B
G:
	aq = G + 1
	if aj != aq {
		G = aq
		goto E
	}
	J = ap
f:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = z
	*(*int32)(unsafe.Add(a, uint32(c+12))) = s
	ar = J
	goto u
C:
	base.MemoryFill(m, s, int32(0), e)
	goto D
F:
	by = *(*int32)(unsafe.Add(a, uint32(B)+12))
	a2 = *(*int64)(unsafe.Add(a, uint32(B)))
	H = x & base.I32_wrap_i64(a2)
	al = H<<4 + s
	bz = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if bz != 0 {
		goto H
	}
	C = al
	ao = H
I:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = by
	*(*int64)(unsafe.Add(a, uint32(C))) = a2
	*(*int32)(unsafe.Add(a, uint32(C+8))) = ak
	ap = ao
	goto G
H:
	am = H
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = x & (am + 1)
	an = I<<4 + s
	bA = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if bA != 0 {
		am = I
		goto J
	}
	C = an
	ao = I
	goto I
w:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int64)(unsafe.Add(a, uint32(bC+y<<3)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = S
	m.StepsLeft = b - 1
	T = Fn12327(m, base.I32_wrap_i64(S), base.I32_wrap_i64(int64(uint64(S)>>32)))
	a = m.M
	b = m.StepsLeft
	cB = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = cB
	aw = c + 12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	bD = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ay = bD - 1
	az = ay & base.I32_wrap_i64(T)
	K = ax + az<<4
	aA = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if aA == 0 {
		h = K
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	f = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aB = 8
	aC = f - aB
	aD = 4
	aE = f - aD
	aF = 2
	aG = f - aF
	aH = aA
	o = K
	g = ax
	aI = az
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int64)(unsafe.Add(a, uint32(o)))
	if cC != T {
		d = g
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = bE + aH<<3
	bF = *(*int32)(unsafe.Add(a, uint32(aJ-4)))
	if bF != f {
		d = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(aJ-8)))
	if base.B2i32(uint32(f) < 17) == 0 {
		goto L
	}
	if base.B2i32(uint32(f) < uint32(aB)) == 0 {
		goto M
	}
	if base.B2i32(uint32(f) < uint32(aD)) == 0 {
		goto N
	}
	if base.B2i32(uint32(f) < uint32(aF)) == 0 {
		goto O
	}
	if f != 1 {
		h = o
		goto b
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bQ == bR {
		h = o
		goto b
	}
	d = g
a:
	aK = (aI + 1) & ay
	L = d + aK<<4
	aL = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if aL != 0 {
		aH = aL
		o = L
		g = d
		aI = aK
		goto K
	}
	h = L
b:
	aM = h + 8
	bS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bS == 0 {
		goto P
	}
Q:
	aP = h + 12
	bU = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bU + 1
	m.G0 = l + 16
	m.StepsLeft = b
	return
L:
	m.StepsLeft = b - 1
	bG = Fn11747(m, p, n, f)
	a = m.M
	b = m.StepsLeft
	if bG != 0 {
		h = o
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aw)))
	d = bH
	goto a
M:
	cD = *(*int64)(unsafe.Add(a, uint32(p)))
	cE = *(*int64)(unsafe.Add(a, uint32(n)))
	if cD != cE {
		d = g
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(p+aC)))
	cG = *(*int64)(unsafe.Add(a, uint32(n+aC)))
	if cF != cG {
		d = g
		goto a
	}
	h = o
	goto b
N:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if bI != bJ {
		d = g
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(p+aE)))
	bL = *(*int32)(unsafe.Add(a, uint32(n+aE)))
	if bK != bL {
		d = g
		goto a
	}
	h = o
	goto b
O:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if bM != bN {
		d = g
		goto a
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(p+aG))))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(n+aG))))
	if bO != bP {
		d = g
		goto a
	}
	h = o
	goto b
P:
	*(*int64)(unsafe.Add(a, uint32(h))) = T
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = y + aN
	aO = c + 16
	bT = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bT + aN
	goto Q
x:
	aQ = 0
	bW = m.G1
	if bW == 2 {
		goto R
	}
	aR = aQ
S:
	b3 = m.G1
	if b3 == 2 {
		goto T
	}
	aS = aQ
U:
	ca = m.G1
	if ca == 0 {
		goto V
	}
	R = aR
W:
	cc = m.G1
	aT = 0
	if base.B2i32(cc == aT)|base.B2i32(aS == aT) != 0 {
		goto X
	}
Y:
	cf = m.G1
	if cf == 0 {
		goto Z
	}
aa:
	aW = 1
	cq = m.G1
	if cq == aW {
		aX = N
		aY = O
		aZ = P
		a0 = Q
		a1 = aW
		goto d
	}
	goto y
R:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aR = b2
	goto S
ab:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aV = 4
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + aV
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = R
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aV
	goto aa
T:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aS = b9
	goto U
V:
	cb = *(*int32)(unsafe.Add(a, _consts[68]))
	R = cb
	goto W
X:
	aU = 1
	m.StepsLeft = b - 1
	cd = Fn12712(m, 25394043, 33, aU, R)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == aU {
		goto ab
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12294(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c1, c2, c3, c4, c5, e, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, c, y, d, a3, h, aC, aD, i, j, o, k, l, di int32
	var dj, dk, dl, dm, dn, do, p, dp, bT, dq, dr, ds, z, dt, A, du int32
	var dv, dw, dx, dy, q, dz, dA, dB, dC, dD, dE, dF, dG, r, B, bU int32
	var aE, aF, a4, V, W, dH, dI, dJ, dK, dL, dM, dN, a5, dO, af, dP int32
	var aG, bV, bW, C, aH, s, X, dQ, dR, bX, a6, aI, a7, bY, bZ, dS int32
	var ag, aJ, aK, dT, b0, dU, dV, a8, dW, aL, a9, ba, bb, dX, bc, bd int32
	var be, bf, bg, bh, dY, bi, bj, bk, bl, bm, bn, dZ, b1, d0, d1, b2 int32
	var b3, b4, b5, b6, b7, b8, d2, d3, d4, d5, d6, d7, t, d8, d9, ea int32
	var b9, eb, ec, ca, ed, n, ah, ee, ef, eg, eh, ei, cb, aM, aN, ej int32
	var bo, aO, cc, ek, aP, bp, bq, D, el, E, em, en, eo, ep, eq, u int32
	var er, es, et, eu, ev, ew, ex, ey, v, F, cd, aQ, aR, br, Y, Z int32
	var ez, eA, eB, eC, eD, eE, eF, bs, eG, ai, eH, aS, ce, cf, G, aT int32
	var w, aa, eI, eJ, cg, bt, aU, bu, ch, ci, eK, aj, aV, aW, eL, cj int32
	var eM, eN, bv, eO, aX, bw, bx, by, eP, bz, bA, bB, bC, bD, bE, eQ int32
	var bF, bG, bH, bI, bJ, bK, eR, ck, eS, eT, cl, cm, cn, co, cp, cq int32
	var cr, eU, eV, eW, eX, eY, eZ, x, e0, e1, e2, e3, e4, cs, ct, aY int32
	var bL, ab, e5, cu, cv, cw, ac, ad, ae, H, bM, aZ, cx, cy, a0, e6 int32
	var e7, e8, cz, ak, al, e9, bN, fa, cA, cB, cC, fb, cD, fc, cE, fd int32
	var a1, am, an, ao, ap, fe, ff, fg, bO, fh, fi, cF, aq, bP, cG, bQ int32
	var bR, fj, cH, a2, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, fk, ar, as, at, au, av, aw, ax, ay, az, aA, aB, fl, cV, fm int32
	var fn, fo, fp, fq, fr, fs, cW, ft, fu, fv, fw, fx, fy, fz, cX, fA int32
	var fB, bS, fC, cY, cZ, fD, fE, fF, fG, fH, fI, fJ, fK, c0, fL, fM int32
	var fN, fO, fP, fQ, fR, I, J, K, L, N, O, P, Q, R, S, T int32
	var U, fS, fT, fU, fV, fW, fX, f, fY, fZ, f0 int32
	_ = fD
	g = 0
	c1 = m.G1
	if c1 == 2 {
		goto k
	}
	c = l0
	y = l1
	d = l2
	a3 = g
	h = g
	aC = g
	aD = g
	i = g
	j = g
	o = g
	k = g
	l = g
l:
	di = m.G1
	if di == 2 {
		goto m
	}
	p = g
n:
	dp = m.G1
	bT = 0
	if base.B2i32(dp == bT)|base.B2i32(p == bT) != 0 {
		goto o
	}
p:
	dr = m.G1
	if dr == 0 {
		goto q
	}
	z = a3
r:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
t:
	ec = m.G1
	if ec == 0 {
		goto u
	}
	n = aC
	ah = aD
v:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(p == 2) != 0 {
		goto w
	}
x:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(p == 3) != 0 {
		goto y
	}
z:
	ei = m.G1
	if ei == 0 {
		goto A
	}
	aM = y
	aN = ah
B:
	ej = m.G1
	if ej == 0 {
		goto C
	}
	aP = aM
	bp = z
	bq = aN
	D = o
D:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(p == 4) != 0 {
		goto E
	}
F:
	e4 = m.G1
	if e4 == 0 {
		goto G
	}
	aY = aP
	bL = bp
	ab = bq
H:
	e5 = m.G1
	if e5 == 0 {
		goto I
	}
	cv = c
	cw = aY
	ac = k
	ad = l
J:
	ae = cv
	H = cw
	bM = bL
	aZ = h
	cx = n
	cy = i
	a0 = j
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = m.G1
	if e6 == 0 {
		goto L
	}
	ak = cx
	al = cy
M:
	e9 = m.G1
	if e9 == 0 {
		goto N
	}
	a1 = bM
	am = aZ
	an = ak
	ao = al
	ap = a0
O:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(p == 5) != 0 {
		goto P
	}
Q:
	fg = m.G1
	if fg == 0 {
		goto R
	}
	cF = a1
S:
	aq = cF
	bP = am
	cG = an
	bQ = ao
	bR = ap
T:
	fj = m.G1
	if fj == 0 {
		goto U
	}
	cJ = ae
	cK = H
	cL = cG
V:
	cM = cJ
	cN = cK
	cO = aq
	cP = bP
	cQ = cL
	cR = bQ
	cS = bR
	cT = ac
	cU = ad
W:
	fk = m.G1
	if fk == 0 {
		goto X
	}
	ar = cM
	as = cN
	at = cO
	au = cP
	av = cQ
	aw = ab
	ax = cR
	ay = cS
	az = D
	aA = cT
	aB = cU
b:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(p == 6) != 0 {
		goto Y
	}
Z:
	fR = m.G1
	if fR == 0 {
		goto aa
	}
	m.StepsLeft = b
	return
k:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 48
	c5 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	da = *(*int32)(unsafe.Add(a, uint32(e)+16))
	db = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	de = *(*int32)(unsafe.Add(a, uint32(e)+32))
	df = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dg = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+44))
	c = c6
	y = c7
	d = c8
	a3 = c9
	h = dh
	aC = da
	aD = db
	i = dc
	j = dd
	o = de
	k = df
	l = dg
	goto l
a:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = U
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = L
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 48
	m.StepsLeft = b
	return
m:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	p = do
	goto n
o:
	m.StepsLeft = b - 1
	Fn12295(m, c, d)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		I = c
		J = y
		K = a3
		L = h
		N = aC
		O = aD
		P = i
		Q = j
		R = o
		S = k
		T = l
		U = 0
		goto a
	}
	goto p
q:
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	z = ds
	goto r
s:
	A = 0
	du = m.G1
	if du == 2 {
		goto ab
	}
	r = d
	B = 4
	bU = A
	aE = A
	aF = A
	a4 = A
	V = A
	W = A
ac:
	dH = m.G1
	if dH == 2 {
		goto ad
	}
	a5 = A
ae:
	dO = m.G1
	if dO != 0 {
		goto af
	}
	af = base.B2i32(B == 0)
ag:
	dP = m.G1
	if dP == 0 {
		goto ah
	}
	C = af
	aH = aE
	s = aF
	X = a4
ai:
	dQ = m.G1
	if dQ == 0 {
		goto aj
	}
	ag = aH
	aJ = V
	aK = W
ak:
	dT = m.G1
	b0 = 0
	if base.B2i32(dT == b0)|base.B2i32(a5 == b0) != 0 {
		goto al
	}
	a8 = C
am:
	dW = m.G1
	if dW == 0 {
		goto an
	}
ao:
	aL = a8
	a9 = ag
	ba = aJ
	bb = aK
ap:
	dX = m.G1
	if dX == 0 {
		goto aq
	}
ar:
	bc = aL
	bd = a9
	be = s
	bf = X
	bg = ba
	bh = bb
c:
	dY = m.G1
	if dY == 0 {
		goto d
	}
	bi = bc
	bj = bd
	bk = be
	bl = bf
	bm = bg
	bn = bh
e:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(a5 == 1) != 0 {
		goto as
	}
at:
	d1 = m.G1
	if d1 == 0 {
		goto au
	}
d:
	b9 = 1
	eb = m.G1
	if eb == b9 {
		I = c
		J = y
		K = z
		L = h
		N = aC
		O = aD
		P = i
		Q = j
		R = o
		S = k
		T = l
		U = b9
		goto a
	}
	goto t
ab:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 32
	dy = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(q)))
	dA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(q)+24))
	dF = *(*int32)(unsafe.Add(a, uint32(q)+28))
	dG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = dz
	B = dG
	bU = dA
	aE = dB
	aF = dC
	a4 = dD
	V = dE
	W = dF
	goto ac
f:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = b8
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(t))) = r
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = b4
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = b5
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = b6
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = b7
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 32
	goto d
ad:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	a5 = dN
	goto ae
af:
	af = bU
	goto ag
ah:
	if af != 0 {
		bc = af
		bd = aE
		be = aF
		bf = a4
		bg = V
		bh = W
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aG^-1) < uint32(B) {
		bi = af
		bj = aE
		bk = aF
		bl = aG
		bm = V
		bn = W
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r+4)))
	bW = B + aG
	C = bV
	aH = base.B2i32(uint32(bV) < uint32(bW))
	s = bW
	X = aG
	goto ai
aj:
	if aH == 0 {
		goto av
	}
	bX = 1
	if uint32(C) <= uint32(bX) {
		goto aw
	}
	a6 = C
ax:
	if 2 <= uint32(s) {
		goto ay
	}
	bY = a6
az:
	bZ = r + 8
	dS = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ag = bY
	aJ = dS
	aK = bZ
	goto ak
av:
	dR = *(*int32)(unsafe.Add(a, uint32(r+8)))
	aL = dR
	a9 = aH
	ba = V
	bb = W
	goto ap
aw:
	a6 = bX
	goto ax
ay:
	aI = a6
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI < 0 {
		bi = C
		bj = aI
		bk = s
		bl = X
		bm = V
		bn = W
		goto e
	}
	a7 = aI << 1
	if uint32(a7) < uint32(s) {
		aI = a7
		goto aA
	}
	bY = a7
	goto az
al:
	m.StepsLeft = b - 1
	dU = Fn5858(m, aJ, ag, C)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		b2 = C
		b3 = ag
		b4 = s
		b5 = X
		b6 = aJ
		b7 = aK
		b8 = 0
		goto f
	}
	a8 = dU
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = ag
	*(*int32)(unsafe.Add(a, uint32(aK))) = a8
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if B == 0 {
		bc = aL
		bd = a9
		be = s
		bf = X
		bg = ba
		bh = bb
		goto c
	}
	base.MemoryFill(m, aL+X, int32(0), B)
	goto ar
as:
	m.StepsLeft = b - 1
	Fn11655(m)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	d0 = m.G1
	if d0 == b1 {
		b2 = bi
		b3 = bj
		b4 = bk
		b5 = bl
		b6 = bm
		b7 = bn
		b8 = b1
		goto f
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ca = c + 372
	ed = *(*int32)(unsafe.Add(a, uint32(ca)))
	n = ca
	ah = ed
	goto v
w:
	m.StepsLeft = b - 1
	Fn11667(m, d, ah)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		I = c
		J = y
		K = z
		L = h
		N = n
		O = ah
		P = i
		Q = j
		R = o
		S = k
		T = l
		U = 2
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn12296(m, y, d)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		I = c
		J = y
		K = z
		L = h
		N = n
		O = ah
		P = i
		Q = j
		R = o
		S = k
		T = l
		U = 3
		goto a
	}
	goto z
A:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = cb
	aN = base.B2i32(cb == -1)
	goto B
C:
	if aN != 0 {
		ar = c
		as = aM
		at = z
		au = h
		av = n
		aw = aN
		ax = i
		ay = j
		az = o
		aA = k
		aB = l
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(bo+z))) = aM
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	cc = base.B2i32(536870912 <= uint32(aO))
	if 536870912 <= uint32(aO) {
		ar = c
		as = aO
		at = cc
		au = h
		av = n
		aw = bo
		ax = i
		ay = j
		az = o
		aA = k
		aB = l
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = aO << 3
	bp = cc
	bq = bo
	D = ek
	goto D
E:
	E = 0
	em = m.G1
	if em == 2 {
		goto aB
	}
	v = d
	F = aP
	cd = E
	aQ = E
	aR = E
	br = E
	Y = E
	Z = E
aC:
	ez = m.G1
	if ez == 2 {
		goto aD
	}
	bs = E
aE:
	eG = m.G1
	if eG != 0 {
		goto aF
	}
	ai = base.B2i32(F == 0)
aG:
	eH = m.G1
	if eH == 0 {
		goto aH
	}
	G = ai
	aT = aQ
	w = aR
	aa = br
aI:
	eI = m.G1
	if eI == 0 {
		goto aJ
	}
	aj = aT
	aV = Y
	aW = Z
aK:
	eL = m.G1
	cj = 0
	if base.B2i32(eL == cj)|base.B2i32(bs == cj) != 0 {
		goto aL
	}
	bv = G
aM:
	eO = m.G1
	if eO == 0 {
		goto aN
	}
aO:
	aX = bv
	bw = aj
	bx = aV
	by = aW
aP:
	eP = m.G1
	if eP == 0 {
		goto aQ
	}
aR:
	bz = aX
	bA = bw
	bB = w
	bC = aa
	bD = bx
	bE = by
g:
	eQ = m.G1
	if eQ == 0 {
		goto h
	}
	bF = bz
	bG = bA
	bH = bB
	bI = bC
	bJ = bD
	bK = bE
i:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(bs == 1) != 0 {
		goto aS
	}
aT:
	eT = m.G1
	if eT == 0 {
		goto aU
	}
h:
	e3 = m.G1
	if e3 == 1 {
		I = c
		J = aP
		K = bp
		L = h
		N = n
		O = bq
		P = i
		Q = j
		R = D
		S = k
		T = l
		U = 4
		goto a
	}
	goto F
aB:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 32
	eq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(u)))
	es = *(*int32)(unsafe.Add(a, uint32(u)+8))
	et = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(u)+24))
	ex = *(*int32)(unsafe.Add(a, uint32(u)+28))
	ey = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = er
	F = ey
	cd = es
	aQ = et
	aR = eu
	br = ev
	Y = ew
	Z = ex
	goto aC
j:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = cr
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = v
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cn
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = co
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = cp
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = cq
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 32
	goto h
aD:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	bs = eF
	goto aE
aF:
	ai = cd
	goto aG
aH:
	if ai != 0 {
		bz = ai
		bA = aQ
		bB = aR
		bC = br
		bD = Y
		bE = Z
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(aS^-1) < uint32(F) {
		bF = ai
		bG = aQ
		bH = aR
		bI = aS
		bJ = Y
		bK = Z
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(v+4)))
	cf = F + aS
	G = ce
	aT = base.B2i32(uint32(ce) < uint32(cf))
	w = cf
	aa = aS
	goto aI
aJ:
	if aT == 0 {
		goto aV
	}
	cg = 1
	if uint32(G) <= uint32(cg) {
		goto aW
	}
	bt = G
aX:
	if 2 <= uint32(w) {
		goto aY
	}
	ch = bt
aZ:
	ci = v + 8
	eK = *(*int32)(unsafe.Add(a, uint32(ci)))
	aj = ch
	aV = eK
	aW = ci
	goto aK
aV:
	eJ = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aX = eJ
	bw = aT
	bx = Y
	by = Z
	goto aP
aW:
	bt = cg
	goto aX
aY:
	aU = bt
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aU < 0 {
		bF = G
		bG = aU
		bH = w
		bI = aa
		bJ = Y
		bK = Z
		goto i
	}
	bu = aU << 1
	if uint32(bu) < uint32(w) {
		aU = bu
		goto a0
	}
	ch = bu
	goto aZ
aL:
	m.StepsLeft = b - 1
	eM = Fn5858(m, aV, aj, G)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		cl = G
		cm = aj
		cn = w
		co = aa
		cp = aV
		cq = aW
		cr = 0
		goto j
	}
	bv = eM
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(v+4))) = aj
	*(*int32)(unsafe.Add(a, uint32(aW))) = bv
	goto aO
aQ:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if F == 0 {
		bz = aX
		bA = bw
		bB = w
		bC = aa
		bD = bx
		bE = by
		goto g
	}
	base.MemoryFill(m, aX+aa, int32(0), F)
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn11655(m)
	a = m.M
	b = m.StepsLeft
	ck = 1
	eS = m.G1
	if eS == ck {
		cl = bF
		cm = bG
		cn = bH
		co = bI
		cp = bJ
		cq = bK
		cr = ck
		goto j
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cs = c + 376
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aY = base.B2i32(ct == 0)
	bL = ct
	ab = cs
	goto H
I:
	if aY != 0 {
		cM = c
		cN = aY
		cO = bL
		cP = h
		cQ = n
		cR = i
		cS = j
		cT = k
		cU = l
		goto W
	}
	cu = 0
	cv = cu
	cw = cu
	ac = c + 364
	ad = c + 368
	goto J
L:
	e7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7+H)))
	cz = e8 & 1073741823
	ak = cz
	al = base.B2i32(cz == 0)
	goto M
N:
	if al != 0 {
		aq = bM
		bP = aZ
		cG = ak
		bQ = al
		bR = a0
		goto T
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if bN == -1 {
		ar = ae
		as = H
		at = bN
		au = aZ
		av = ak
		aw = ab
		ax = al
		ay = a0
		az = D
		aA = ac
		aB = ad
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ad)))
	cA = (ak - 1) << 3
	cB = D + cA
	cC = d + 8
	fb = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB+fb))) = bN
	cD = cA + fa
	fc = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = cD + 4
	fd = *(*int32)(unsafe.Add(a, uint32(cE)))
	a1 = cE
	am = cB
	an = fc
	ao = cC
	ap = fd
	goto O
P:
	m.StepsLeft = b - 1
	Fn11665(m, d, an, ap)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		I = ae
		J = H
		K = a1
		L = am
		N = an
		O = ab
		P = ao
		Q = ap
		R = D
		S = ac
		T = ad
		U = 5
		goto a
	}
	goto Q
R:
	bO = *(*int32)(unsafe.Add(a, uint32(a1)))
	if bO == -1 {
		ar = ae
		as = H
		at = bO
		au = am
		av = an
		aw = ab
		ax = ao
		ay = ap
		az = D
		aA = ac
		aB = ad
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(am+fh+4))) = bO
	fi = *(*int32)(unsafe.Add(a, uint32(ab)))
	cF = fi
	goto S
U:
	cH = H + 8
	a2 = ae + 1
	cI = base.B2i32(uint32(a2) < uint32(aq))
	if uint32(a2) < uint32(aq) {
		ae = a2
		H = cH
		bM = aq
		aZ = bP
		cx = cI
		cy = bQ
		a0 = bR
		goto K
	}
	cJ = a2
	cK = cH
	cL = cI
	goto V
X:
	m.StepsLeft = b
	return
Y:
	cV = 0
	fm = m.G1
	if fm == 2 {
		goto a1
	}
	cW = cV
a2:
	ft = m.G1
	if ft == 2 {
		goto a3
	}
	cX = cV
a4:
	fA = m.G1
	if fA == 0 {
		goto a5
	}
	bS = cW
a6:
	fC = m.G1
	cY = 0
	if base.B2i32(fC == cY)|base.B2i32(cX == cY) != 0 {
		goto a7
	}
a8:
	fF = m.G1
	if fF == 0 {
		goto a9
	}
ba:
	fQ = m.G1
	if fQ == 1 {
		I = ar
		J = as
		K = at
		L = au
		N = av
		O = aw
		P = ax
		Q = ay
		R = az
		S = aA
		T = aB
		U = 6
		goto a
	}
	goto Z
a1:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	cW = fs
	goto a2
bb:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = 0
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	c0 = 4
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + c0
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = bS
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + c0
	goto ba
a3:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	cX = fz
	goto a4
a5:
	fB = *(*int32)(unsafe.Add(a, _consts[68]))
	bS = fB
	goto a6
a7:
	cZ = 1
	m.StepsLeft = b - 1
	fD = Fn12712(m, 25394043, 33, cZ, bS)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == cZ {
		goto bb
	}
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12702(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aY, aZ, a0, a1, a2, f, a3, a4, a5, a6, a7, z, V, u, g int32
	var h, a8, a9, ba, bb, bc, bd, be, e, bf, al, bg, A, B, bh, bi int32
	var C, bj, am, bk, bl, an, ao, v, bm, bn, D, bo, bp, E, bq, br int32
	var ap, bs, W, bt, aq, ar, X, bu, as, Y, F, bv, at, c, w, au int32
	var av, x, bw, aw, bx, G, y, by, bz, H, bA, ax, bB, bC, ay, bD int32
	var az, aA, aB, I, J, K, bE, bF, L, bG, aC, bH, aD, bI, N, O int32
	var P, Q, bJ, Z, aE, aF, aa, aG, aH, aI, bK, d, aJ, aK, ab, ac int32
	var bL, aL, bM, R, ad, bN, bO, S, bP, aM, bQ, bR, aN, bS, aO, ae int32
	var bT, aP, aQ, af, ag, ah, bU, bV, ai, bW, aR, bX, bY, aS, i, j int32
	var k, l, n, o, bZ, b0, b1, b2, b3, b4, p, b5, b6, b7 int32
	var b8, q, r, T, b9, aT, aU, aV, U, aW, aj, ak, ca, aX, s int64
	_ = ca
	t = 0
	aY = m.G1
	if aY == 2 {
		goto e
	}
	z = l0
	V = t
	u = t
	q = 0
	g = t
	h = t
f:
	a8 = m.G1
	if a8 == 2 {
		goto g
	}
	e = t
h:
	bf = m.G1
	if bf == 0 {
		goto i
	}
	A = z
	B = V
j:
	bh = m.G1
	if bh == 0 {
		goto k
	}
	C = A
l:
	bj = m.G1
	am = 0
	if base.B2i32(bj == am)|base.B2i32(e == am) != 0 {
		goto m
	}
	an = B
n:
	ao = C
	v = an
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	D = ao
q:
	bo = m.G1
	if bo == 0 {
		goto r
	}
	E = D
s:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	W = E
u:
	bt = m.G1
	if bt != 0 {
		goto v
	}
	aq = W | v
w:
	ar = W
	X = aq
x:
	bu = m.G1
	if bu == 0 {
		goto y
	}
	Y = ar
	F = u
z:
	bv = m.G1
	if F != 0 {
		goto A
	}
	at = 1
B:
	if at != 0 {
		goto C
	}
	aF = Y
	aa = X
	aG = F
	aW = q
	aH = g
	aI = h
D:
	bK = m.G1
	if bK == 0 {
		goto E
	}
	d = aF
	aJ = aa
	aK = aG
	aj = aW
	ab = aH
	ac = aI
F:
	bL = m.G1
	if bL == 0 {
		goto G
	}
	R = aJ
	ad = aK
H:
	bN = m.G1
	if bN == 0 {
		goto I
	}
	S = R
J:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	aN = S
L:
	bS = m.G1
	if bS == 0 {
		goto M
	}
	ae = aN
b:
	bT = m.G1
	if bT == 0 {
		goto N
	}
	af = ae
	ag = ad
	ah = ab
O:
	bU = m.G1
	if bU == 0 {
		goto P
	}
	ai = af
	ak = aj
Q:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
c:
	bY = m.G1
	if bY == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 28
	a2 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b8 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = a3
	V = a7
	u = a4
	q = b8
	g = a5
	h = a6
	goto f
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = o
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = n
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 28
	m.StepsLeft = b
	return 0
g:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	e = be
	goto h
i:
	if z != 0 {
		d = z
		aJ = V
		aK = u
		aj = q
		ab = g
		ac = h
		goto F
	}
	al = 0
	bg = *(*int32)(unsafe.Add(a, _consts[70]))
	A = base.B2i32(bg == al)
	B = al
	goto j
k:
	if A != 0 {
		ao = A
		v = B
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, _consts[70]))
	C = bi
	goto l
m:
	m.StepsLeft = b - 1
	bk = Fn12702(m, C)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		i = C
		j = B
		k = u
		s = q
		l = g
		n = h
		o = 0
		goto a
	}
	an = bk
	goto n
p:
	bn = *(*int32)(unsafe.Add(a, _consts[71]))
	D = base.B2i32(bn == 0)
	goto q
r:
	if D != 0 {
		ar = D
		X = v
		goto x
	}
	bp = *(*int32)(unsafe.Add(a, _consts[71]))
	E = bp
	goto s
t:
	m.StepsLeft = b - 1
	br = Fn12702(m, E)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bs = m.G1
	if bs == ap {
		i = E
		j = v
		k = u
		s = q
		l = g
		n = h
		o = ap
		goto a
	}
	W = br
	goto u
v:
	aq = v
	goto w
y:
	as = *(*int32)(unsafe.Add(a, _consts[72]))
	Y = as
	F = base.B2i32(as == 0)
	goto z
A:
	at = bv
	goto B
C:
	c = Y
	w = X
	au = F
	r = q
	av = g
	x = h
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto U
	}
	G = au
	y = av
V:
	by = m.G1
	if by == 0 {
		goto W
	}
	H = G
X:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 2) != 0 {
		goto Y
	}
	ay = H
Z:
	bD = m.G1
	if bD == 0 {
		goto aa
	}
	I = ay
	J = y
	K = x
ab:
	bE = m.G1
	if bE == 0 {
		goto ac
	}
	L = I
	T = r
ad:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 3) != 0 {
		goto ae
	}
	aT = T
af:
	aD = L
	aU = aT
ag:
	bI = m.G1
	if bI == 0 {
		goto ah
	}
ai:
	N = w
	O = aD
	U = aU
	P = J
	Q = K
d:
	bJ = m.G1
	if bJ == 0 {
		goto aj
	}
	aE = c
ak:
	aF = aE
	aa = N
	aG = O
	aW = U
	aH = P
	aI = Q
	goto D
U:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = base.B2i32(aw == bx)
	y = aw
	goto V
W:
	if G != 0 {
		N = w
		O = G
		U = r
		P = y
		Q = x
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	H = bz
	goto X
Y:
	ax = 0
	m.StepsLeft = b - 1
	bB = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, ax)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		i = c
		j = w
		k = H
		s = r
		l = y
		n = x
		o = 2
		goto a
	}
	ay = bB
	goto Z
aa:
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if az != 0 {
		aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
		aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
		I = aA
		J = aB
		K = base.B2i32(aA == aB)
		goto ab
	}
	N = -1
	O = az
	U = r
	P = y
	Q = x
	goto d
ac:
	if K != 0 {
		aD = I
		aU = r
		goto ag
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	L = bF
	T = base.I64_extend_i32_s(I - J)
	goto ad
ae:
	aC = 1
	m.StepsLeft = b - 1
	b9 = m.T0[L].(func(*base.Module, int32, int64, int32) int64)(m, c, T, aC)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == aC {
		i = c
		j = w
		k = L
		s = T
		l = J
		n = K
		o = 3
		goto a
	}
	aT = b9
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aV
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aV
	goto ai
aj:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if Z != 0 {
		c = Z
		w = N
		au = O
		r = U
		av = P
		x = Q
		goto T
	}
	aE = Z
	goto ak
E:
	m.StepsLeft = b
	return aa
G:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = base.B2i32(aL == bM)
	ad = aL
	goto H
I:
	if R != 0 {
		ae = R
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+32))
	S = bO
	goto J
K:
	aM = 0
	m.StepsLeft = b - 1
	bQ = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d, aM, aM)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		i = d
		j = S
		k = ad
		s = aj
		l = ab
		n = ac
		o = 4
		goto a
	}
	aN = bQ
	goto L
M:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aO != 0 {
		ae = aO
		goto b
	}
	m.StepsLeft = b
	return -1
N:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = base.B2i32(aP == aQ)
	ag = aP
	ah = aQ
	goto O
P:
	if af != 0 {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ai = bV
	ak = base.I64_extend_i32_s(ag - ah)
	goto Q
R:
	aR = 1
	m.StepsLeft = b - 1
	ca = m.T0[ai].(func(*base.Module, int32, int64, int32) int64)(m, d, ak, aR)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == aR {
		i = d
		j = ai
		k = ag
		s = ak
		l = ah
		n = ac
		o = 5
		goto a
	}
	goto c
S:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aS
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = aX
	m.StepsLeft = b
	return aS
}
