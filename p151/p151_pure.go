package p151

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p141"
	"math"
	"unsafe"
)

func Fn62(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, Y, Z, aa, ab, x, ac, ad, ae, F, e, c, af, ag, ah, ai int32
	var aj, ak, al, g, am, l, an, ao, G, ap, aq, H, h, ar, n, as int32
	var at, au, I, av, J, d, aw, o, ax, ay, p, az, aA, aB, q, aC int32
	var K, L, y, aD, r, aE, aF, aG, aH, aI, i, aJ, aK, aL, aM, aN int32
	var z, A, B, C, N, aO, aP, aQ, aR, aS, aT, aU, D, aV, aW, s int32
	var aX, O, aY, aZ, f, a0, P, a1, a2, j, Q, a3, a4, R, a5, a6 int32
	var S, T, U, a7, a8, a9, ba, bb, bc, k, bd, be, bf, V, bg, W int32
	var bh, t, u, v, w, bi, bj, bk, bl, bm, bn, E, bo, bp, bq int32
	_ = a4
	X = m.G1
	if X == 2 {
		goto d
	}
	F = l0
	e = l1
	c = l2
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	g = 0
g:
	am = m.G1
	if am != 0 {
		goto h
	}
	l = base.B2i32(e&1 == 0)
i:
	an = m.G1
	if l|an != 0 {
		goto j
	}
	h = e >> 1
k:
	ar = m.G1
	if ar != 0 {
		goto l
	}
	n = base.B2i32(c&1 == 0)
m:
	as = m.G1
	if n|as != 0 {
		goto n
	}
	d = c >> 1
o:
	aw = m.G1
	if aw != 0 {
		goto p
	}
	o = base.B2i32(h <= 0)
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
	p = h
s:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
u:
	aB = m.G1
	if aB == 0 {
		goto v
	}
	q = p
w:
	aC = m.G1
	if aC == 0 {
		goto x
	}
	y = d
y:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 3) != 0 {
		goto z
	}
	W = q
A:
	bh = m.G1
	if bh == 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	ad = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(x)+8))
	F = ac
	e = ad
	c = ae
	goto e
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = w
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(E))) = t
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = v
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 12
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
	g = al
	goto g
h:
	l = F
	goto i
j:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(g == G) != 0 {
		goto C
	}
	H = l
D:
	h = H
	goto k
C:
	m.StepsLeft = b - 1
	ap = Fn7454(m, e)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		t = l
		u = e
		v = c
		w = 0
		goto a
	}
	H = ap
	goto D
l:
	n = e
	goto m
n:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
	J = n
F:
	d = J
	goto o
E:
	m.StepsLeft = b - 1
	au = Fn7454(m, c)
	a = m.M
	b = m.StepsLeft
	I = 1
	av = m.G1
	if av == I {
		t = h
		u = n
		v = c
		w = I
		goto a
	}
	J = au
	goto F
p:
	o = c
	goto q
r:
	if base.B2i32(o == 0)&base.B2i32(4294966913 < uint32(d-256)) != 0 {
		q = h
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	p = ay
	goto s
t:
	m.StepsLeft = b - 1
	Fn5083(m, p, 25188996, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		t = p
		u = d
		v = o
		w = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	K = 0
	if d < K {
		goto G
	}
	L = d << 8
H:
	y = L
	goto y
G:
	L = K - d
	goto H
z:
	r = 0
	aE = m.G1
	if aE == 2 {
		goto I
	}
	z = q
	A = y
	B = r
	C = r
	N = r
J:
	aO = m.G1
	if aO == 2 {
		goto K
	}
	D = r
L:
	aV = m.G1
	if aV == 0 {
		goto M
	}
	s = N
N:
	aX = m.G1
	O = 0
	if base.B2i32(aX == O)|base.B2i32(D == O) != 0 {
		goto O
	}
	f = C
P:
	a0 = m.G1
	if a0 == 0 {
		goto Q
	}
	Q = s
R:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(D == 1) != 0 {
		goto S
	}
T:
	a6 = m.G1
	if a6 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bg = m.G1
	if bg == 1 {
		t = q
		u = y
		v = o
		w = 3
		goto a
	}
	W = V
	goto A
I:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	z = aJ
	A = aK
	B = aL
	C = aN
	N = aM
	goto J
c:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = U
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = S
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 20
	V = 0
	goto b
K:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	D = aU
	goto L
M:
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	s = aW
	goto N
O:
	m.StepsLeft = b - 1
	aY = Fn5659(m, s, 12, 27860204)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		S = C
		T = s
		U = 0
		goto c
	}
	f = aY
	goto P
Q:
	P = f + 20
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if a1&1 == 0 {
		goto V
	}
	j = P
W:
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j+8))) = B
	*(*int32)(unsafe.Add(a, uint32(j+4))) = A
	Q = j
	goto R
V:
	a2 = *(*int32)(unsafe.Add(a, uint32(P)))
	j = a2
	goto W
S:
	m.StepsLeft = b - 1
	a4 = Fn7649(m, f)
	a = m.M
	b = m.StepsLeft
	R = 1
	a5 = m.G1
	if a5 == R {
		S = f
		T = Q
		U = R
		goto c
	}
	goto T
U:
	V = f
	goto b
B:
	m.StepsLeft = b
	return W
}
func Fn72(m *base.Module, l0 int32) int32 {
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
	aq = Fn7645(m, d, k)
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
	av = Fn9997(m, 25189031, 6)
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
	aA = Fn9997(m, 25274910, 12)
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
	aE = Fn10885(m, d, g, L, L)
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
	a0 = Fn10885(m, c, 3473, B, B)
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
	a6 = Fn7642(m, c)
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
func Fn79(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aB, aC, aD, aE, aF, F, aG, aH, aI, d, Z, aa, aJ, aK, aL int32
	var aM, aN, aO, aP, o, aQ, aR, G, p, c, aS, ab, aT, aU, q, aV int32
	var ac, ad, ae, r, s, aW, af, aX, aY, aZ, a0, a1, e, a2, a3, a4 int32
	var a5, a6, H, I, J, f, ag, a7, a8, a9, ba, bb, bc, bd, ah, be int32
	var bf, K, L, bg, ai, bh, bi, aj, bj, bk, bl, bm, bn, bo, bp, g int32
	var bq, br, bs, ak, al, bt, am, bu, t, bv, u, bw, bx, by, bz, bA int32
	var h, bB, bC, bD, bE, bF, i, N, an, ao, v, bG, bH, bI, bJ, bK int32
	var bL, bM, w, bN, bO, ap, j, x, bP, k, bQ, aq, ar, bR, bS, O int32
	var bT, y, as, bU, bV, z, A, bW, bX, at, bY, au, B, av, aw, bZ int32
	var ax, P, Q, b0, b1, C, b2, b3, b4, ay, az, b5, R, S, T, U int32
	var b6, b7, b8, b9, ca, cb, l, cc, cd, ce, aA, cf, n, cg, ch, D int32
	var ci, V, W, X, cj, ck, cl, cm, cn, co, Y, cp, cq, cr int32
	E = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	d = l0
	Z = E
	aa = E
g:
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	o = E
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	p = Z
	c = aa
k:
	aS = m.G1
	ab = 0
	if base.B2i32(aS == ab)|base.B2i32(o == ab) != 0 {
		goto l
	}
	q = p
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	r = d
	s = q
o:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	am = r
q:
	bu = m.G1
	if bu != 0 {
		goto r
	}
	t = c + 16
s:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(o == 2) != 0 {
		goto t
	}
	n = t
u:
	cg = m.G1
	if cg == 0 {
		goto v
	}
w:
	D = n
a:
	ci = m.G1
	if ci == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 12
	aF = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	aH = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d = aG
	Z = aI
	aa = aH
	goto g
b:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = X
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = c
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	m.StepsLeft = b
	return 0
h:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	o = aP
	goto i
j:
	aR = m.G0
	G = aR - 48
	m.G0 = G
	p = G + 16
	c = G
	goto k
l:
	m.StepsLeft = b - 1
	aT = Fn12504(m, d, p)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		V = d
		W = p
		X = 0
		goto b
	}
	q = aT
	goto m
n:
	if q != 0 {
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ad = ac<<25&67108864 | ac<<22&268435456
	if ad != 0 {
		goto z
	}
	ae = 58
A:
	*(*int32)(unsafe.Add(a, _consts[5])) = ae
	D = -1
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	r = c + 16
	s = ad
	goto o
y:
	ae = q
	goto A
p:
	af = 0
	aX = m.G1
	if aX == 2 {
		goto B
	}
	H = r
	I = 32
	J = 25295198
	f = c
	ag = af
C:
	a7 = m.G1
	if a7 == 2 {
		goto D
	}
	ah = af
E:
	be = m.G1
	if be == 0 {
		goto F
	}
	L = ag
G:
	bg = m.G1
	ai = 0
	if base.B2i32(bg == ai)|base.B2i32(ah == ai) != 0 {
		goto H
	}
	aj = f
I:
	bj = m.G1
	if bj == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = 1
	bt = m.G1
	if bt == al {
		V = r
		W = s
		X = al
		goto b
	}
	am = ak
	goto q
B:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 20
	a1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = a2
	I = a3
	J = a4
	f = a5
	ag = a6
	goto C
K:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 20
	ak = 0
	goto d
D:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ah = bd
	goto E
F:
	bf = m.G0
	K = bf - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = f
	L = K
	goto G
H:
	m.StepsLeft = b - 1
	bh = Fn12696(m, H, I, J, f)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto K
	}
	aj = bh
	goto I
J:
	m.G0 = L + 16
	ak = aj
	goto d
r:
	t = am
	goto s
t:
	u = 0
	bw = m.G1
	if bw == 2 {
		goto L
	}
	i = t
	N = s
	an = u
	ao = u
	v = u
M:
	bG = m.G1
	if bG == 2 {
		goto N
	}
	w = u
O:
	bN = m.G1
	if bN == 0 {
		goto P
	}
	j = an
	x = ao
Q:
	bP = m.G1
	if bP == 0 {
		goto R
	}
	k = x
S:
	bQ = m.G1
	aq = 0
	if base.B2i32(bQ == aq)|base.B2i32(w == aq) != 0 {
		goto T
	}
	O = i
U:
	bT = m.G1
	if bT == 0 {
		B = O
		av = k
		aw = v
		goto V
	}
	y = O
	as = k
W:
	bU = m.G1
	if bU == 0 {
		goto X
	}
	z = as
	A = v
Y:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(w == 1) != 0 {
		goto Z
	}
	au = y
aa:
	B = au
	av = z
	aw = A
V:
	bZ = m.G1
	if bZ == 0 {
		goto ab
	}
	P = av
	Q = aw
ac:
	b0 = m.G1
	if b0 == 0 {
		goto ad
	}
	C = P
ae:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(w == 2) != 0 {
		goto af
	}
	ay = C
ag:
	az = ay
ah:
	b5 = m.G1
	if b5 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cf = m.G1
	if cf == 1 {
		V = t
		W = s
		X = 2
		goto b
	}
	n = aA
	goto u
L:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 20
	bA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = bB
	N = bF
	an = bC
	ao = bD
	v = bE
	goto M
c:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = U
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = T
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
	aA = 0
	goto e
N:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	w = bM
	goto O
P:
	bO = m.G0
	ap = bO - 16
	m.G0 = ap
	j = ap
	x = 0
	goto Q
R:
	if x != 0 {
		y = i
		as = x
		goto W
	}
	k = j + 12
	goto S
T:
	ar = 1
	m.StepsLeft = b - 1
	bR = Fn12553(m, i, k, 28749844, 28749848, ar)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == ar {
		R = i
		S = k
		T = v
		U = 0
		goto c
	}
	O = bR
	goto U
X:
	bV = *(*int32)(unsafe.Add(a, _consts[6]))
	z = j + 12
	A = bV
	goto Y
Z:
	m.StepsLeft = b - 1
	bX = Fn12580(m, y, z, 28749844, A)
	a = m.M
	b = m.StepsLeft
	at = 1
	bY = m.G1
	if bY == at {
		R = y
		S = z
		T = A
		U = at
		goto c
	}
	au = bX
	goto aa
ab:
	ax = -1
	P = ax
	Q = base.B2i32(B != ax)
	goto ac
ad:
	if Q != 0 {
		b1 = *(*int32)(unsafe.Add(a, _consts[7]))
		C = b1
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 44
	az = P
	goto ah
af:
	m.StepsLeft = b - 1
	b3 = Fn12534(m, B, C, N)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		R = B
		S = C
		T = Q
		U = 2
		goto c
	}
	ay = b3
	goto ag
ai:
	m.G0 = j + 16
	aA = az
	goto e
v:
	if 0 <= n {
		D = n
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, _consts[5]))
	if ch != 44 {
		D = n
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 58
	goto w
x:
	m.G0 = c + 48
	m.StepsLeft = b
	return D
}
func Fn377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ay, az, aA, aB, aC, o, aD, aE, aF, aG, c, d, W, H, aH int32
	var aI, aJ, aK, aL, aM, aN, h, aO, p, aP, aQ, aR, X, I, Y, aS int32
	var aT, q, Z, f, aU, aV, aa, J, aW, aX, aY, aZ, a0, ab, a1, a2 int32
	var g, ac, a3, a4, a5, a6, a7, a8, a9, K, ba, ad, r, ae, bb, s int32
	var bc, af, bd, be, L, bf, i, ag, bg, bh, N, bi, bj, ah, bk, ai int32
	var bl, aj, ak, al, bm, bn, bo, bp, bq, br, am, bs, bt, bu, O, bv int32
	var t, bw, an, j, e, bx, ao, ap, u, k, l, by, aq, bz, bA, ar int32
	var bB, as, v, bC, bD, bE, P, bF, n, w, x, y, bG, at, bH, bI int32
	var bJ, bK, bL, Q, bM, bN, bO, z, R, S, bP, bQ, bR, bS, bT, bU int32
	var bV, T, bW, au, bX, bY, U, bZ, av, b0, b1, aw, ax, b2, b3, b4 int32
	var b5, b6, b7, V, b8, b9, ca, cb, cc, A, B, C, D, E, cd, ce int32
	var cf, cg, ch, ci, F, cj, ck, cl int32
	G = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	c = l0
	d = l1
	W = l2
	H = G
h:
	aH = m.G1
	if aH == 2 {
		goto i
	}
	h = G
j:
	aO = m.G1
	if aO != 0 {
		goto k
	}
	p = base.B2i32(c <= 0)
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	q = p
	Z = G
	f = H
n:
	aU = m.G1
	if Z&base.B2i32(aU == 0) != 0 {
		j = c
		e = q
		goto d
	}
	aV = m.G1
	aa = 0
	if base.B2i32(aV == aa)|base.B2i32(h == aa) != 0 {
		goto o
	}
	t = q
p:
	bw = m.G1
	if bw == 0 {
		goto q
	}
	j = c
	e = t
d:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	u = j
	k = d
	l = f
s:
	by = m.G1
	if l != 0 {
		goto t
	}
	aq = 1
u:
	if aq != 0 {
		goto v
	}
	v = u
w:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	P = v
y:
	bF = m.G1
	if bF == 0 {
		goto z
	}
	n = P
	w = k
	x = e
	y = l
b:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
B:
	cc = m.G1
	if cc == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	aE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = aD
	d = aE
	W = aF
	H = aG
	goto h
a:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = E
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 16
	m.StepsLeft = b
	return 0
i:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	h = aN
	goto j
k:
	p = W
	goto l
m:
	if p != 0 {
		n = c
		w = d
		x = p
		y = H
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c<<2+d-4)))
	aR = m.G0
	X = 16
	I = aR - X
	m.G0 = I
	m.StepsLeft = b - 1
	Y = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = Y
	aS = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	m.StepsLeft = b - 1
	aT = Fn10831(m, aS)
	a = m.M
	b = m.StepsLeft
	m.G0 = I + X
	q = 2
	Z = base.B2i32(aT == 0)
	f = aQ
	goto n
o:
	J = 0
	aW = m.G1
	if aW == 2 {
		goto D
	}
	g = f
	ac = J
E:
	a3 = m.G1
	if a3 == 2 {
		goto F
	}
	K = J
G:
	ba = m.G1
	if ba == 0 {
		goto H
	}
	r = ac
	ae = J
I:
	bb = m.G1
	if bb == 0 {
		goto J
	}
	s = r
K:
	bc = m.G1
	af = 0
	if base.B2i32(bc == af)|base.B2i32(K == af) != 0 {
		goto L
	}
	L = g
M:
	bf = m.G1
	if bf == 0 {
		goto N
	}
	i = L
	ag = s
O:
	bg = m.G1
	if bg == 0 {
		goto P
	}
	N = ag
Q:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(K == 1) != 0 {
		goto R
	}
	ai = i
S:
	bl = m.G1
	if bl == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bv = m.G1
	if bv == 1 {
		A = c
		B = d
		C = q
		D = f
		E = 0
		goto a
	}
	t = O
	goto p
D:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 8
	a0 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	g = a1
	ac = a2
	goto E
e:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = al
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aj
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	O = 0
	goto c
F:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	K = a9
	goto G
H:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	r = ad
	ae = ad & 32768
	goto I
J:
	if ae != 0 {
		i = g
		ag = r
		goto O
	}
	s = int32(uint32(r)>>16) & 15
	goto K
L:
	m.StepsLeft = b - 1
	bd = Fn6003(m, g, s)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		aj = g
		ak = s
		al = 0
		goto e
	}
	L = bd
	goto M
N:
	O = L
	goto c
P:
	bh = *(*int32)(unsafe.Add(a, uint32(i+28)))
	N = bh
	goto Q
R:
	m.StepsLeft = b - 1
	bj = Fn6003(m, i, N)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bk = m.G1
	if bk == ah {
		aj = i
		ak = N
		al = ah
		goto e
	}
	ai = bj
	goto S
T:
	O = ai
	goto c
q:
	an = c - 1
	if an != 0 {
		j = an
		e = t
		goto d
	}
	n = 0
	w = d
	x = t
	y = f
	goto b
r:
	if j != 1 {
		n = j
		w = d
		x = e
		y = f
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = 2
	u = ap
	k = ao
	l = base.B2i32(ao == ap)
	goto s
t:
	aq = by
	goto u
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 1) != 0 {
		goto U
	}
	as = u
V:
	v = as
	goto w
U:
	m.StepsLeft = b - 1
	bA = Fn499(m, k, e)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bB = m.G1
	if bB == ar {
		A = u
		B = k
		C = e
		D = l
		E = ar
		goto a
	}
	as = bA
	goto V
x:
	m.StepsLeft = b - 1
	bD = Fn593(m, v)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		A = v
		B = k
		C = e
		D = l
		E = 2
		goto a
	}
	P = bD
	goto y
z:
	m.StepsLeft = b
	return P
A:
	at = 1
	bH = m.G1
	if bH == 2 {
		goto W
	}
	z = n
	R = at
	S = at
X:
	bP = m.G1
	if bP == 2 {
		goto Y
	}
	T = 0
Z:
	bW = m.G1
	au = 0
	if base.B2i32(bW == au)|base.B2i32(T == au) != 0 {
		goto aa
	}
	U = z
ab:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(T == 1) != 0 {
		goto ac
	}
ad:
	b1 = m.G1
	if b1 == 0 {
		goto ae
	}
af:
	cb = m.G1
	if cb == 1 {
		A = n
		B = w
		C = x
		D = y
		E = 3
		goto a
	}
	goto B
W:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 12
	bL = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	z = bM
	R = bN
	S = bO
	goto X
f:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ax
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aw
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = S
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 12
	goto af
Y:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	T = bV
	goto Z
aa:
	m.StepsLeft = b - 1
	bX = Fn10851(m, z, R, S)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aw = z
		ax = 0
		goto f
	}
	U = bX
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5257(m, U)
	a = m.M
	b = m.StepsLeft
	av = 1
	b0 = m.G1
	if b0 == av {
		aw = U
		ax = av
		goto f
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ay, az, aA, aB, aC, o, aD, aE, aF, aG, c, d, W, H, aH int32
	var aI, aJ, aK, aL, aM, aN, h, aO, p, aP, aQ, aR, X, I, Y, aS int32
	var aT, q, Z, f, aU, aV, aa, J, aW, aX, aY, aZ, a0, ab, a1, a2 int32
	var g, ac, a3, a4, a5, a6, a7, a8, a9, K, ba, ad, r, ae, bb, s int32
	var bc, af, bd, be, L, bf, i, ag, bg, bh, N, bi, bj, ah, bk, ai int32
	var bl, aj, ak, al, bm, bn, bo, bp, bq, br, am, bs, bt, bu, O, bv int32
	var t, bw, an, j, e, bx, ao, ap, u, k, l, by, aq, bz, bA, ar int32
	var bB, as, v, bC, bD, bE, P, bF, n, w, x, y, bG, at, bH, bI int32
	var bJ, bK, bL, Q, bM, bN, bO, z, R, S, bP, bQ, bR, bS, bT, bU int32
	var bV, T, bW, au, bX, bY, U, bZ, av, b0, b1, aw, ax, b2, b3, b4 int32
	var b5, b6, b7, V, b8, b9, ca, cb, cc, A, B, C, D, E, cd, ce int32
	var cf, cg, ch, ci, F, cj, ck, cl int32
	G = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	c = l0
	d = l1
	W = l2
	H = G
h:
	aH = m.G1
	if aH == 2 {
		goto i
	}
	h = G
j:
	aO = m.G1
	if aO != 0 {
		goto k
	}
	p = base.B2i32(c <= 0)
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	q = p
	Z = G
	f = H
n:
	aU = m.G1
	if Z&base.B2i32(aU == 0) != 0 {
		j = c
		e = q
		goto d
	}
	aV = m.G1
	aa = 0
	if base.B2i32(aV == aa)|base.B2i32(h == aa) != 0 {
		goto o
	}
	t = q
p:
	bw = m.G1
	if bw == 0 {
		goto q
	}
	j = c
	e = t
d:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	u = j
	k = d
	l = f
s:
	by = m.G1
	if l != 0 {
		goto t
	}
	aq = 1
u:
	if aq != 0 {
		goto v
	}
	v = u
w:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	P = v
y:
	bF = m.G1
	if bF == 0 {
		goto z
	}
	n = P
	w = k
	x = e
	y = l
b:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
B:
	cc = m.G1
	if cc == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	aE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = aD
	d = aE
	W = aF
	H = aG
	goto h
a:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = E
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 16
	m.StepsLeft = b
	return 0
i:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	h = aN
	goto j
k:
	p = W
	goto l
m:
	if p != 0 {
		n = c
		w = d
		x = p
		y = H
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c<<2+d-4)))
	aR = m.G0
	X = 16
	I = aR - X
	m.G0 = I
	m.StepsLeft = b - 1
	Y = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = Y
	aS = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	m.StepsLeft = b - 1
	aT = Fn10831(m, aS)
	a = m.M
	b = m.StepsLeft
	m.G0 = I + X
	q = 2
	Z = base.B2i32(aT == 0)
	f = aQ
	goto n
o:
	J = 0
	aW = m.G1
	if aW == 2 {
		goto D
	}
	g = f
	ac = J
E:
	a3 = m.G1
	if a3 == 2 {
		goto F
	}
	K = J
G:
	ba = m.G1
	if ba == 0 {
		goto H
	}
	r = ac
	ae = J
I:
	bb = m.G1
	if bb == 0 {
		goto J
	}
	s = r
K:
	bc = m.G1
	af = 0
	if base.B2i32(bc == af)|base.B2i32(K == af) != 0 {
		goto L
	}
	L = g
M:
	bf = m.G1
	if bf == 0 {
		goto N
	}
	i = L
	ag = s
O:
	bg = m.G1
	if bg == 0 {
		goto P
	}
	N = ag
Q:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(K == 1) != 0 {
		goto R
	}
	ai = i
S:
	bl = m.G1
	if bl == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bv = m.G1
	if bv == 1 {
		A = c
		B = d
		C = q
		D = f
		E = 0
		goto a
	}
	t = O
	goto p
D:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 8
	a0 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	g = a1
	ac = a2
	goto E
e:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = al
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aj
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	O = 0
	goto c
F:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	K = a9
	goto G
H:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	r = ad
	ae = ad & 32768
	goto I
J:
	if ae != 0 {
		i = g
		ag = r
		goto O
	}
	s = int32(uint32(r)>>16) & 15
	goto K
L:
	m.StepsLeft = b - 1
	bd = Fn6003(m, g, s)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		aj = g
		ak = s
		al = 0
		goto e
	}
	L = bd
	goto M
N:
	O = L
	goto c
P:
	bh = *(*int32)(unsafe.Add(a, uint32(i+28)))
	N = bh
	goto Q
R:
	m.StepsLeft = b - 1
	bj = Fn6003(m, i, N)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bk = m.G1
	if bk == ah {
		aj = i
		ak = N
		al = ah
		goto e
	}
	ai = bj
	goto S
T:
	O = ai
	goto c
q:
	an = c - 1
	if an != 0 {
		j = an
		e = t
		goto d
	}
	n = 0
	w = d
	x = t
	y = f
	goto b
r:
	if j != 1 {
		n = j
		w = d
		x = e
		y = f
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = 2
	u = ap
	k = ao
	l = base.B2i32(ao == ap)
	goto s
t:
	aq = by
	goto u
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 1) != 0 {
		goto U
	}
	as = u
V:
	v = as
	goto w
U:
	m.StepsLeft = b - 1
	bA = Fn499(m, k, e)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bB = m.G1
	if bB == ar {
		A = u
		B = k
		C = e
		D = l
		E = ar
		goto a
	}
	as = bA
	goto V
x:
	m.StepsLeft = b - 1
	bD = Fn596(m, v)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		A = v
		B = k
		C = e
		D = l
		E = 2
		goto a
	}
	P = bD
	goto y
z:
	m.StepsLeft = b
	return P
A:
	at = 1
	bH = m.G1
	if bH == 2 {
		goto W
	}
	z = n
	R = at
	S = at
X:
	bP = m.G1
	if bP == 2 {
		goto Y
	}
	T = 0
Z:
	bW = m.G1
	au = 0
	if base.B2i32(bW == au)|base.B2i32(T == au) != 0 {
		goto aa
	}
	U = z
ab:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(T == 1) != 0 {
		goto ac
	}
ad:
	b1 = m.G1
	if b1 == 0 {
		goto ae
	}
af:
	cb = m.G1
	if cb == 1 {
		A = n
		B = w
		C = x
		D = y
		E = 3
		goto a
	}
	goto B
W:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 12
	bL = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	z = bM
	R = bN
	S = bO
	goto X
f:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ax
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aw
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = S
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 12
	goto af
Y:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	T = bV
	goto Z
aa:
	m.StepsLeft = b - 1
	bX = Fn10851(m, z, R, S)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aw = z
		ax = 0
		goto f
	}
	U = bX
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5257(m, U)
	a = m.M
	b = m.StepsLeft
	av = 1
	b0 = m.G1
	if b0 == av {
		aw = U
		ax = av
		goto f
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ay, az, aA, aB, aC, o, aD, aE, aF, aG, c, d, W, H, aH int32
	var aI, aJ, aK, aL, aM, aN, h, aO, p, aP, aQ, aR, X, I, Y, aS int32
	var aT, q, Z, f, aU, aV, aa, J, aW, aX, aY, aZ, a0, ab, a1, a2 int32
	var g, ac, a3, a4, a5, a6, a7, a8, a9, K, ba, ad, r, ae, bb, s int32
	var bc, af, bd, be, L, bf, i, ag, bg, bh, N, bi, bj, ah, bk, ai int32
	var bl, aj, ak, al, bm, bn, bo, bp, bq, br, am, bs, bt, bu, O, bv int32
	var t, bw, an, j, e, bx, ao, ap, u, k, l, by, aq, bz, bA, ar int32
	var bB, as, v, bC, bD, bE, P, bF, n, w, x, y, bG, at, bH, bI int32
	var bJ, bK, bL, Q, bM, bN, bO, z, R, S, bP, bQ, bR, bS, bT, bU int32
	var bV, T, bW, au, bX, bY, U, bZ, av, b0, b1, aw, ax, b2, b3, b4 int32
	var b5, b6, b7, V, b8, b9, ca, cb, cc, A, B, C, D, E, cd, ce int32
	var cf, cg, ch, ci, F, cj, ck, cl int32
	G = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	c = l0
	d = l1
	W = l2
	H = G
h:
	aH = m.G1
	if aH == 2 {
		goto i
	}
	h = G
j:
	aO = m.G1
	if aO != 0 {
		goto k
	}
	p = base.B2i32(c <= 0)
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	q = p
	Z = G
	f = H
n:
	aU = m.G1
	if Z&base.B2i32(aU == 0) != 0 {
		j = c
		e = q
		goto d
	}
	aV = m.G1
	aa = 0
	if base.B2i32(aV == aa)|base.B2i32(h == aa) != 0 {
		goto o
	}
	t = q
p:
	bw = m.G1
	if bw == 0 {
		goto q
	}
	j = c
	e = t
d:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	u = j
	k = d
	l = f
s:
	by = m.G1
	if l != 0 {
		goto t
	}
	aq = 1
u:
	if aq != 0 {
		goto v
	}
	v = u
w:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	P = v
y:
	bF = m.G1
	if bF == 0 {
		goto z
	}
	n = P
	w = k
	x = e
	y = l
b:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
B:
	cc = m.G1
	if cc == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	aE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = aD
	d = aE
	W = aF
	H = aG
	goto h
a:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = E
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 16
	m.StepsLeft = b
	return 0
i:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	h = aN
	goto j
k:
	p = W
	goto l
m:
	if p != 0 {
		n = c
		w = d
		x = p
		y = H
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c<<2+d-4)))
	aR = m.G0
	X = 16
	I = aR - X
	m.G0 = I
	m.StepsLeft = b - 1
	Y = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = Y
	aS = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	m.StepsLeft = b - 1
	aT = Fn10831(m, aS)
	a = m.M
	b = m.StepsLeft
	m.G0 = I + X
	q = 2
	Z = base.B2i32(aT == 0)
	f = aQ
	goto n
o:
	J = 0
	aW = m.G1
	if aW == 2 {
		goto D
	}
	g = f
	ac = J
E:
	a3 = m.G1
	if a3 == 2 {
		goto F
	}
	K = J
G:
	ba = m.G1
	if ba == 0 {
		goto H
	}
	r = ac
	ae = J
I:
	bb = m.G1
	if bb == 0 {
		goto J
	}
	s = r
K:
	bc = m.G1
	af = 0
	if base.B2i32(bc == af)|base.B2i32(K == af) != 0 {
		goto L
	}
	L = g
M:
	bf = m.G1
	if bf == 0 {
		goto N
	}
	i = L
	ag = s
O:
	bg = m.G1
	if bg == 0 {
		goto P
	}
	N = ag
Q:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(K == 1) != 0 {
		goto R
	}
	ai = i
S:
	bl = m.G1
	if bl == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bv = m.G1
	if bv == 1 {
		A = c
		B = d
		C = q
		D = f
		E = 0
		goto a
	}
	t = O
	goto p
D:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 8
	a0 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	g = a1
	ac = a2
	goto E
e:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = al
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aj
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	O = 0
	goto c
F:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	K = a9
	goto G
H:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	r = ad
	ae = ad & 32768
	goto I
J:
	if ae != 0 {
		i = g
		ag = r
		goto O
	}
	s = int32(uint32(r)>>16) & 15
	goto K
L:
	m.StepsLeft = b - 1
	bd = Fn6003(m, g, s)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		aj = g
		ak = s
		al = 0
		goto e
	}
	L = bd
	goto M
N:
	O = L
	goto c
P:
	bh = *(*int32)(unsafe.Add(a, uint32(i+28)))
	N = bh
	goto Q
R:
	m.StepsLeft = b - 1
	bj = Fn6003(m, i, N)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bk = m.G1
	if bk == ah {
		aj = i
		ak = N
		al = ah
		goto e
	}
	ai = bj
	goto S
T:
	O = ai
	goto c
q:
	an = c - 1
	if an != 0 {
		j = an
		e = t
		goto d
	}
	n = 0
	w = d
	x = t
	y = f
	goto b
r:
	if j != 1 {
		n = j
		w = d
		x = e
		y = f
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = 2
	u = ap
	k = ao
	l = base.B2i32(ao == ap)
	goto s
t:
	aq = by
	goto u
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 1) != 0 {
		goto U
	}
	as = u
V:
	v = as
	goto w
U:
	m.StepsLeft = b - 1
	bA = Fn499(m, k, e)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bB = m.G1
	if bB == ar {
		A = u
		B = k
		C = e
		D = l
		E = ar
		goto a
	}
	as = bA
	goto V
x:
	m.StepsLeft = b - 1
	bD = Fn597(m, v)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		A = v
		B = k
		C = e
		D = l
		E = 2
		goto a
	}
	P = bD
	goto y
z:
	m.StepsLeft = b
	return P
A:
	at = 1
	bH = m.G1
	if bH == 2 {
		goto W
	}
	z = n
	R = at
	S = at
X:
	bP = m.G1
	if bP == 2 {
		goto Y
	}
	T = 0
Z:
	bW = m.G1
	au = 0
	if base.B2i32(bW == au)|base.B2i32(T == au) != 0 {
		goto aa
	}
	U = z
ab:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(T == 1) != 0 {
		goto ac
	}
ad:
	b1 = m.G1
	if b1 == 0 {
		goto ae
	}
af:
	cb = m.G1
	if cb == 1 {
		A = n
		B = w
		C = x
		D = y
		E = 3
		goto a
	}
	goto B
W:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 12
	bL = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	z = bM
	R = bN
	S = bO
	goto X
f:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ax
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aw
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = S
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 12
	goto af
Y:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	T = bV
	goto Z
aa:
	m.StepsLeft = b - 1
	bX = Fn10851(m, z, R, S)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aw = z
		ax = 0
		goto f
	}
	U = bX
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5257(m, U)
	a = m.M
	b = m.StepsLeft
	av = 1
	b0 = m.G1
	if b0 == av {
		aw = U
		ax = av
		goto f
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ay, az, aA, aB, aC, o, aD, aE, aF, aG, c, d, W, H, aH int32
	var aI, aJ, aK, aL, aM, aN, h, aO, p, aP, aQ, aR, X, I, Y, aS int32
	var aT, q, Z, f, aU, aV, aa, J, aW, aX, aY, aZ, a0, ab, a1, a2 int32
	var g, ac, a3, a4, a5, a6, a7, a8, a9, K, ba, ad, r, ae, bb, s int32
	var bc, af, bd, be, L, bf, i, ag, bg, bh, N, bi, bj, ah, bk, ai int32
	var bl, aj, ak, al, bm, bn, bo, bp, bq, br, am, bs, bt, bu, O, bv int32
	var t, bw, an, j, e, bx, ao, ap, u, k, l, by, aq, bz, bA, ar int32
	var bB, as, v, bC, bD, bE, P, bF, n, w, x, y, bG, at, bH, bI int32
	var bJ, bK, bL, Q, bM, bN, bO, z, R, S, bP, bQ, bR, bS, bT, bU int32
	var bV, T, bW, au, bX, bY, U, bZ, av, b0, b1, aw, ax, b2, b3, b4 int32
	var b5, b6, b7, V, b8, b9, ca, cb, cc, A, B, C, D, E, cd, ce int32
	var cf, cg, ch, ci, F, cj, ck, cl int32
	G = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	c = l0
	d = l1
	W = l2
	H = G
h:
	aH = m.G1
	if aH == 2 {
		goto i
	}
	h = G
j:
	aO = m.G1
	if aO != 0 {
		goto k
	}
	p = base.B2i32(c <= 0)
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	q = p
	Z = G
	f = H
n:
	aU = m.G1
	if Z&base.B2i32(aU == 0) != 0 {
		j = c
		e = q
		goto d
	}
	aV = m.G1
	aa = 0
	if base.B2i32(aV == aa)|base.B2i32(h == aa) != 0 {
		goto o
	}
	t = q
p:
	bw = m.G1
	if bw == 0 {
		goto q
	}
	j = c
	e = t
d:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	u = j
	k = d
	l = f
s:
	by = m.G1
	if l != 0 {
		goto t
	}
	aq = 1
u:
	if aq != 0 {
		goto v
	}
	v = u
w:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	P = v
y:
	bF = m.G1
	if bF == 0 {
		goto z
	}
	n = P
	w = k
	x = e
	y = l
b:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
B:
	cc = m.G1
	if cc == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	aE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = aD
	d = aE
	W = aF
	H = aG
	goto h
a:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = E
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 16
	m.StepsLeft = b
	return 0
i:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	h = aN
	goto j
k:
	p = W
	goto l
m:
	if p != 0 {
		n = c
		w = d
		x = p
		y = H
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c<<2+d-4)))
	aR = m.G0
	X = 16
	I = aR - X
	m.G0 = I
	m.StepsLeft = b - 1
	Y = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = Y
	aS = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	m.StepsLeft = b - 1
	aT = Fn10831(m, aS)
	a = m.M
	b = m.StepsLeft
	m.G0 = I + X
	q = 2
	Z = base.B2i32(aT == 0)
	f = aQ
	goto n
o:
	J = 0
	aW = m.G1
	if aW == 2 {
		goto D
	}
	g = f
	ac = J
E:
	a3 = m.G1
	if a3 == 2 {
		goto F
	}
	K = J
G:
	ba = m.G1
	if ba == 0 {
		goto H
	}
	r = ac
	ae = J
I:
	bb = m.G1
	if bb == 0 {
		goto J
	}
	s = r
K:
	bc = m.G1
	af = 0
	if base.B2i32(bc == af)|base.B2i32(K == af) != 0 {
		goto L
	}
	L = g
M:
	bf = m.G1
	if bf == 0 {
		goto N
	}
	i = L
	ag = s
O:
	bg = m.G1
	if bg == 0 {
		goto P
	}
	N = ag
Q:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(K == 1) != 0 {
		goto R
	}
	ai = i
S:
	bl = m.G1
	if bl == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bv = m.G1
	if bv == 1 {
		A = c
		B = d
		C = q
		D = f
		E = 0
		goto a
	}
	t = O
	goto p
D:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 8
	a0 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	g = a1
	ac = a2
	goto E
e:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = al
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aj
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	O = 0
	goto c
F:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	K = a9
	goto G
H:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	r = ad
	ae = ad & 32768
	goto I
J:
	if ae != 0 {
		i = g
		ag = r
		goto O
	}
	s = int32(uint32(r)>>16) & 15
	goto K
L:
	m.StepsLeft = b - 1
	bd = Fn6003(m, g, s)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		aj = g
		ak = s
		al = 0
		goto e
	}
	L = bd
	goto M
N:
	O = L
	goto c
P:
	bh = *(*int32)(unsafe.Add(a, uint32(i+28)))
	N = bh
	goto Q
R:
	m.StepsLeft = b - 1
	bj = Fn6003(m, i, N)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bk = m.G1
	if bk == ah {
		aj = i
		ak = N
		al = ah
		goto e
	}
	ai = bj
	goto S
T:
	O = ai
	goto c
q:
	an = c - 1
	if an != 0 {
		j = an
		e = t
		goto d
	}
	n = 0
	w = d
	x = t
	y = f
	goto b
r:
	if j != 1 {
		n = j
		w = d
		x = e
		y = f
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = 2
	u = ap
	k = ao
	l = base.B2i32(ao == ap)
	goto s
t:
	aq = by
	goto u
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 1) != 0 {
		goto U
	}
	as = u
V:
	v = as
	goto w
U:
	m.StepsLeft = b - 1
	bA = Fn499(m, k, e)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bB = m.G1
	if bB == ar {
		A = u
		B = k
		C = e
		D = l
		E = ar
		goto a
	}
	as = bA
	goto V
x:
	m.StepsLeft = b - 1
	bD = Fn598(m, v)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		A = v
		B = k
		C = e
		D = l
		E = 2
		goto a
	}
	P = bD
	goto y
z:
	m.StepsLeft = b
	return P
A:
	at = 1
	bH = m.G1
	if bH == 2 {
		goto W
	}
	z = n
	R = at
	S = at
X:
	bP = m.G1
	if bP == 2 {
		goto Y
	}
	T = 0
Z:
	bW = m.G1
	au = 0
	if base.B2i32(bW == au)|base.B2i32(T == au) != 0 {
		goto aa
	}
	U = z
ab:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(T == 1) != 0 {
		goto ac
	}
ad:
	b1 = m.G1
	if b1 == 0 {
		goto ae
	}
af:
	cb = m.G1
	if cb == 1 {
		A = n
		B = w
		C = x
		D = y
		E = 3
		goto a
	}
	goto B
W:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 12
	bL = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	z = bM
	R = bN
	S = bO
	goto X
f:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ax
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aw
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = S
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 12
	goto af
Y:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	T = bV
	goto Z
aa:
	m.StepsLeft = b - 1
	bX = Fn10851(m, z, R, S)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aw = z
		ax = 0
		goto f
	}
	U = bX
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5257(m, U)
	a = m.M
	b = m.StepsLeft
	av = 1
	b0 = m.G1
	if b0 == av {
		aw = U
		ax = av
		goto f
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ay, az, aA, aB, aC, o, aD, aE, aF, aG, c, d, W, H, aH int32
	var aI, aJ, aK, aL, aM, aN, h, aO, p, aP, aQ, aR, X, I, Y, aS int32
	var aT, q, Z, f, aU, aV, aa, J, aW, aX, aY, aZ, a0, ab, a1, a2 int32
	var g, ac, a3, a4, a5, a6, a7, a8, a9, K, ba, ad, r, ae, bb, s int32
	var bc, af, bd, be, L, bf, i, ag, bg, bh, N, bi, bj, ah, bk, ai int32
	var bl, aj, ak, al, bm, bn, bo, bp, bq, br, am, bs, bt, bu, O, bv int32
	var t, bw, an, j, e, bx, ao, ap, u, k, l, by, aq, bz, bA, ar int32
	var bB, as, v, bC, bD, bE, P, bF, n, w, x, y, bG, at, bH, bI int32
	var bJ, bK, bL, Q, bM, bN, bO, z, R, S, bP, bQ, bR, bS, bT, bU int32
	var bV, T, bW, au, bX, bY, U, bZ, av, b0, b1, aw, ax, b2, b3, b4 int32
	var b5, b6, b7, V, b8, b9, ca, cb, cc, A, B, C, D, E, cd, ce int32
	var cf, cg, ch, ci, F, cj, ck, cl int32
	G = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	c = l0
	d = l1
	W = l2
	H = G
h:
	aH = m.G1
	if aH == 2 {
		goto i
	}
	h = G
j:
	aO = m.G1
	if aO != 0 {
		goto k
	}
	p = base.B2i32(c <= 0)
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	q = p
	Z = G
	f = H
n:
	aU = m.G1
	if Z&base.B2i32(aU == 0) != 0 {
		j = c
		e = q
		goto d
	}
	aV = m.G1
	aa = 0
	if base.B2i32(aV == aa)|base.B2i32(h == aa) != 0 {
		goto o
	}
	t = q
p:
	bw = m.G1
	if bw == 0 {
		goto q
	}
	j = c
	e = t
d:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	u = j
	k = d
	l = f
s:
	by = m.G1
	if l != 0 {
		goto t
	}
	aq = 1
u:
	if aq != 0 {
		goto v
	}
	v = u
w:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	P = v
y:
	bF = m.G1
	if bF == 0 {
		goto z
	}
	n = P
	w = k
	x = e
	y = l
b:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
B:
	cc = m.G1
	if cc == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	aE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = aD
	d = aE
	W = aF
	H = aG
	goto h
a:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = E
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 16
	m.StepsLeft = b
	return 0
i:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	h = aN
	goto j
k:
	p = W
	goto l
m:
	if p != 0 {
		n = c
		w = d
		x = p
		y = H
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c<<2+d-4)))
	aR = m.G0
	X = 16
	I = aR - X
	m.G0 = I
	m.StepsLeft = b - 1
	Y = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = Y
	aS = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	m.StepsLeft = b - 1
	aT = Fn10831(m, aS)
	a = m.M
	b = m.StepsLeft
	m.G0 = I + X
	q = 2
	Z = base.B2i32(aT == 0)
	f = aQ
	goto n
o:
	J = 0
	aW = m.G1
	if aW == 2 {
		goto D
	}
	g = f
	ac = J
E:
	a3 = m.G1
	if a3 == 2 {
		goto F
	}
	K = J
G:
	ba = m.G1
	if ba == 0 {
		goto H
	}
	r = ac
	ae = J
I:
	bb = m.G1
	if bb == 0 {
		goto J
	}
	s = r
K:
	bc = m.G1
	af = 0
	if base.B2i32(bc == af)|base.B2i32(K == af) != 0 {
		goto L
	}
	L = g
M:
	bf = m.G1
	if bf == 0 {
		goto N
	}
	i = L
	ag = s
O:
	bg = m.G1
	if bg == 0 {
		goto P
	}
	N = ag
Q:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(K == 1) != 0 {
		goto R
	}
	ai = i
S:
	bl = m.G1
	if bl == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bv = m.G1
	if bv == 1 {
		A = c
		B = d
		C = q
		D = f
		E = 0
		goto a
	}
	t = O
	goto p
D:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 8
	a0 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	g = a1
	ac = a2
	goto E
e:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = al
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aj
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	O = 0
	goto c
F:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	K = a9
	goto G
H:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	r = ad
	ae = ad & 32768
	goto I
J:
	if ae != 0 {
		i = g
		ag = r
		goto O
	}
	s = int32(uint32(r)>>16) & 15
	goto K
L:
	m.StepsLeft = b - 1
	bd = Fn6003(m, g, s)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		aj = g
		ak = s
		al = 0
		goto e
	}
	L = bd
	goto M
N:
	O = L
	goto c
P:
	bh = *(*int32)(unsafe.Add(a, uint32(i+28)))
	N = bh
	goto Q
R:
	m.StepsLeft = b - 1
	bj = Fn6003(m, i, N)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bk = m.G1
	if bk == ah {
		aj = i
		ak = N
		al = ah
		goto e
	}
	ai = bj
	goto S
T:
	O = ai
	goto c
q:
	an = c - 1
	if an != 0 {
		j = an
		e = t
		goto d
	}
	n = 0
	w = d
	x = t
	y = f
	goto b
r:
	if j != 1 {
		n = j
		w = d
		x = e
		y = f
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = 2
	u = ap
	k = ao
	l = base.B2i32(ao == ap)
	goto s
t:
	aq = by
	goto u
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 1) != 0 {
		goto U
	}
	as = u
V:
	v = as
	goto w
U:
	m.StepsLeft = b - 1
	bA = Fn499(m, k, e)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bB = m.G1
	if bB == ar {
		A = u
		B = k
		C = e
		D = l
		E = ar
		goto a
	}
	as = bA
	goto V
x:
	m.StepsLeft = b - 1
	bD = Fn601(m, v)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		A = v
		B = k
		C = e
		D = l
		E = 2
		goto a
	}
	P = bD
	goto y
z:
	m.StepsLeft = b
	return P
A:
	at = 1
	bH = m.G1
	if bH == 2 {
		goto W
	}
	z = n
	R = at
	S = at
X:
	bP = m.G1
	if bP == 2 {
		goto Y
	}
	T = 0
Z:
	bW = m.G1
	au = 0
	if base.B2i32(bW == au)|base.B2i32(T == au) != 0 {
		goto aa
	}
	U = z
ab:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(T == 1) != 0 {
		goto ac
	}
ad:
	b1 = m.G1
	if b1 == 0 {
		goto ae
	}
af:
	cb = m.G1
	if cb == 1 {
		A = n
		B = w
		C = x
		D = y
		E = 3
		goto a
	}
	goto B
W:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 12
	bL = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	z = bM
	R = bN
	S = bO
	goto X
f:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ax
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aw
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = S
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 12
	goto af
Y:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	T = bV
	goto Z
aa:
	m.StepsLeft = b - 1
	bX = Fn10851(m, z, R, S)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aw = z
		ax = 0
		goto f
	}
	U = bX
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5257(m, U)
	a = m.M
	b = m.StepsLeft
	av = 1
	b0 = m.G1
	if b0 == av {
		aw = U
		ax = av
		goto f
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ay, az, aA, aB, aC, o, aD, aE, aF, aG, c, d, W, H, aH int32
	var aI, aJ, aK, aL, aM, aN, h, aO, p, aP, aQ, aR, X, I, Y, aS int32
	var aT, q, Z, f, aU, aV, aa, J, aW, aX, aY, aZ, a0, ab, a1, a2 int32
	var g, ac, a3, a4, a5, a6, a7, a8, a9, K, ba, ad, r, ae, bb, s int32
	var bc, af, bd, be, L, bf, i, ag, bg, bh, N, bi, bj, ah, bk, ai int32
	var bl, aj, ak, al, bm, bn, bo, bp, bq, br, am, bs, bt, bu, O, bv int32
	var t, bw, an, j, e, bx, ao, ap, u, k, l, by, aq, bz, bA, ar int32
	var bB, as, v, bC, bD, bE, P, bF, n, w, x, y, bG, at, bH, bI int32
	var bJ, bK, bL, Q, bM, bN, bO, z, R, S, bP, bQ, bR, bS, bT, bU int32
	var bV, T, bW, au, bX, bY, U, bZ, av, b0, b1, aw, ax, b2, b3, b4 int32
	var b5, b6, b7, V, b8, b9, ca, cb, cc, A, B, C, D, E, cd, ce int32
	var cf, cg, ch, ci, F, cj, ck, cl int32
	G = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	c = l0
	d = l1
	W = l2
	H = G
h:
	aH = m.G1
	if aH == 2 {
		goto i
	}
	h = G
j:
	aO = m.G1
	if aO != 0 {
		goto k
	}
	p = base.B2i32(c <= 0)
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	q = p
	Z = G
	f = H
n:
	aU = m.G1
	if Z&base.B2i32(aU == 0) != 0 {
		j = c
		e = q
		goto d
	}
	aV = m.G1
	aa = 0
	if base.B2i32(aV == aa)|base.B2i32(h == aa) != 0 {
		goto o
	}
	t = q
p:
	bw = m.G1
	if bw == 0 {
		goto q
	}
	j = c
	e = t
d:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	u = j
	k = d
	l = f
s:
	by = m.G1
	if l != 0 {
		goto t
	}
	aq = 1
u:
	if aq != 0 {
		goto v
	}
	v = u
w:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	P = v
y:
	bF = m.G1
	if bF == 0 {
		goto z
	}
	n = P
	w = k
	x = e
	y = l
b:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
B:
	cc = m.G1
	if cc == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	aE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = aD
	d = aE
	W = aF
	H = aG
	goto h
a:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = E
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 16
	m.StepsLeft = b
	return 0
i:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	h = aN
	goto j
k:
	p = W
	goto l
m:
	if p != 0 {
		n = c
		w = d
		x = p
		y = H
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c<<2+d-4)))
	aR = m.G0
	X = 16
	I = aR - X
	m.G0 = I
	m.StepsLeft = b - 1
	Y = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = Y
	aS = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	m.StepsLeft = b - 1
	aT = Fn10831(m, aS)
	a = m.M
	b = m.StepsLeft
	m.G0 = I + X
	q = 2
	Z = base.B2i32(aT == 0)
	f = aQ
	goto n
o:
	J = 0
	aW = m.G1
	if aW == 2 {
		goto D
	}
	g = f
	ac = J
E:
	a3 = m.G1
	if a3 == 2 {
		goto F
	}
	K = J
G:
	ba = m.G1
	if ba == 0 {
		goto H
	}
	r = ac
	ae = J
I:
	bb = m.G1
	if bb == 0 {
		goto J
	}
	s = r
K:
	bc = m.G1
	af = 0
	if base.B2i32(bc == af)|base.B2i32(K == af) != 0 {
		goto L
	}
	L = g
M:
	bf = m.G1
	if bf == 0 {
		goto N
	}
	i = L
	ag = s
O:
	bg = m.G1
	if bg == 0 {
		goto P
	}
	N = ag
Q:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(K == 1) != 0 {
		goto R
	}
	ai = i
S:
	bl = m.G1
	if bl == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bv = m.G1
	if bv == 1 {
		A = c
		B = d
		C = q
		D = f
		E = 0
		goto a
	}
	t = O
	goto p
D:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 8
	a0 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	g = a1
	ac = a2
	goto E
e:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = al
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aj
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	O = 0
	goto c
F:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	K = a9
	goto G
H:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	r = ad
	ae = ad & 32768
	goto I
J:
	if ae != 0 {
		i = g
		ag = r
		goto O
	}
	s = int32(uint32(r)>>16) & 15
	goto K
L:
	m.StepsLeft = b - 1
	bd = Fn6003(m, g, s)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		aj = g
		ak = s
		al = 0
		goto e
	}
	L = bd
	goto M
N:
	O = L
	goto c
P:
	bh = *(*int32)(unsafe.Add(a, uint32(i+28)))
	N = bh
	goto Q
R:
	m.StepsLeft = b - 1
	bj = Fn6003(m, i, N)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bk = m.G1
	if bk == ah {
		aj = i
		ak = N
		al = ah
		goto e
	}
	ai = bj
	goto S
T:
	O = ai
	goto c
q:
	an = c - 1
	if an != 0 {
		j = an
		e = t
		goto d
	}
	n = 0
	w = d
	x = t
	y = f
	goto b
r:
	if j != 1 {
		n = j
		w = d
		x = e
		y = f
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = 2
	u = ap
	k = ao
	l = base.B2i32(ao == ap)
	goto s
t:
	aq = by
	goto u
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 1) != 0 {
		goto U
	}
	as = u
V:
	v = as
	goto w
U:
	m.StepsLeft = b - 1
	bA = Fn499(m, k, e)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bB = m.G1
	if bB == ar {
		A = u
		B = k
		C = e
		D = l
		E = ar
		goto a
	}
	as = bA
	goto V
x:
	m.StepsLeft = b - 1
	bD = Fn602(m, v)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		A = v
		B = k
		C = e
		D = l
		E = 2
		goto a
	}
	P = bD
	goto y
z:
	m.StepsLeft = b
	return P
A:
	at = 1
	bH = m.G1
	if bH == 2 {
		goto W
	}
	z = n
	R = at
	S = at
X:
	bP = m.G1
	if bP == 2 {
		goto Y
	}
	T = 0
Z:
	bW = m.G1
	au = 0
	if base.B2i32(bW == au)|base.B2i32(T == au) != 0 {
		goto aa
	}
	U = z
ab:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(T == 1) != 0 {
		goto ac
	}
ad:
	b1 = m.G1
	if b1 == 0 {
		goto ae
	}
af:
	cb = m.G1
	if cb == 1 {
		A = n
		B = w
		C = x
		D = y
		E = 3
		goto a
	}
	goto B
W:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 12
	bL = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	z = bM
	R = bN
	S = bO
	goto X
f:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ax
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aw
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = S
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 12
	goto af
Y:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	T = bV
	goto Z
aa:
	m.StepsLeft = b - 1
	bX = Fn10851(m, z, R, S)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aw = z
		ax = 0
		goto f
	}
	U = bX
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5257(m, U)
	a = m.M
	b = m.StepsLeft
	av = 1
	b0 = m.G1
	if b0 == av {
		aw = U
		ax = av
		goto f
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn403(m *base.Module, l0 int32) int32 {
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
	if q == 25603396 {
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
	Fn5123(m, g, 25603396)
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
	ai = Fn503(m, l)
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
	Fn5124(m, i, 25261644)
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
func Fn428(m *base.Module, l0 int32, l1 int32) int32 {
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
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	l = V
	goto g
h:
	m.StepsLeft = b - 1
	X = Fn7645(m, d, l)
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
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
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
	ae = Fn9997(m, 25328826, 2)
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
	*(*int32)(unsafe.Add(a, _consts[10])) = r
	goto F
r:
	A = 0
	m.StepsLeft = b - 1
	ai = Fn10885(m, d, g, A, A)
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
	al = Fn427(m, c, o)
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
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	t = ap
	goto y
z:
	m.StepsLeft = b - 1
	Fn5083(m, t, 25298611, 0)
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
func Fn587(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, af, ag, ah, ai, aj, k, ak, al, am, an, v, w, H, e, ao int32
	var ap, aq, ar, as, at, au, d, av, aw, f, ax, I, ay, J, K, az int32
	var aA, aB, aC, aD, l, aE, aF, aG, aH, n, x, y, L, aI, aJ, aK int32
	var aL, aM, aN, aO, N, aP, aQ, z, aR, O, aS, aT, P, aU, aV, aW int32
	var aX, aY, aZ, a0, o, a1, a2, a3, Q, a4, c, a5, a6, R, a7, S int32
	var a8, a9, p, T, U, A, ba, bb, bc, bd, be, bf, bg, bh, g, bi int32
	var bj, bk, bl, bm, bn, bo, V, bp, bq, W, br, bs, bt, bu, bv, bw int32
	var X, bx, by, bz, bA, bB, bC, q, r, bD, Y, bE, bF, bG, bH, bI int32
	var B, bJ, bK, bL, s, C, Z, bM, bN, bO, bP, bQ, bR, bS, aa, bT int32
	var bU, D, bV, ab, ac, bW, bX, ad, bY, bZ, b0, b1, b2, b3, b4, E int32
	var b5, b6, b7, ae, b8, F, b9, ca, G, cb, cc, cd, h, i, j, ce int32
	var cf, cg, ch, ci, cj, t, ck, cl, cm int32
	_, _ = a9, cc
	u = 0
	af = m.G1
	if af == 2 {
		goto g
	}
	v = l0
	w = l1
	H = u
	e = u
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	d = u
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	f = H
l:
	ax = m.G1
	if f != 0 {
		goto m
	}
	I = 1
n:
	if I == 0 {
		q = f
		r = e
		goto c
	}
	ay = m.G1
	J = 0
	if base.B2i32(ay == J)|base.B2i32(d == J) != 0 {
		goto o
	}
	c = f
p:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
	S = e
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	A = S
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(d == 2) != 0 {
		goto u
	}
v:
	q = c
	r = A
c:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(d == 3) != 0 {
		goto w
	}
	F = q
x:
	b9 = m.G1
	if b9 == 0 {
		goto y
	}
	G = r
z:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(d == 4) != 0 {
		goto A
	}
d:
	m.StepsLeft = b
	return
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 16
	aj = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	al = *(*int32)(unsafe.Add(a, uint32(k)+8))
	am = *(*int32)(unsafe.Add(a, uint32(k)+12))
	an = *(*int32)(unsafe.Add(a, uint32(k)+4))
	v = ak
	w = an
	H = al
	e = am
	goto h
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = j
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = i
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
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
	d = au
	goto j
k:
	aw = *(*int32)(unsafe.Add(a, _consts[11]))
	f = base.B2i32(aw != 2)
	goto l
m:
	I = ax
	goto n
o:
	K = 0
	az = m.G1
	if az == 2 {
		goto B
	}
	n = 25612736
	x = 106
	y = 1
	L = K
C:
	aI = m.G1
	if aI == 2 {
		goto D
	}
	N = K
E:
	aP = m.G1
	if aP == 0 {
		goto F
	}
	z = L
G:
	aR = m.G1
	O = 0
	if base.B2i32(aR == O)|base.B2i32(N == O) != 0 {
		goto H
	}
	P = n
I:
	aU = m.G1
	if aU == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a4 = m.G1
	if a4 == 1 {
		h = f
		i = e
		j = 0
		goto a
	}
	c = Q
	goto p
B:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = aE
	x = aF
	y = aG
	L = aH
	goto C
K:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = z
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	Q = 0
	goto e
D:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	N = aO
	goto E
F:
	m.StepsLeft = b - 1
	aQ = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	z = aQ
	goto G
H:
	m.StepsLeft = b - 1
	aS = Fn8814(m, n, x, z, y)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto K
	}
	P = aS
	goto I
J:
	Q = P
	goto e
q:
	m.StepsLeft = b - 1
	a6 = Fn7649(m, c)
	a = m.M
	b = m.StepsLeft
	R = 1
	a7 = m.G1
	if a7 == R {
		h = c
		i = e
		j = R
		goto a
	}
	S = a6
	goto r
s:
	a9 = 28469480
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	if p == 2 {
		goto L
	}
	T = p
M:
	*(*int32)(unsafe.Add(a, _consts[11])) = T
	U = base.B2i32(p != 2)
	if p != 2 {
		q = c
		r = U
		goto c
	}
	A = U
	goto t
L:
	T = c
	goto M
u:
	bb = m.G1
	if bb == 2 {
		goto N
	}
	g = c
O:
	bi = m.G1
	if bi == 2 {
		goto P
	}
	V = 0
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
S:
	bq = m.G1
	W = 0
	if base.B2i32(bq == W)|base.B2i32(V == W) != 0 {
		goto T
	}
b:
	bC = m.G1
	if bC == 1 {
		h = c
		i = A
		j = 2
		goto a
	}
	goto v
N:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	g = bh
	goto O
U:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + X
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = g
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + X
	goto b
P:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	V = bo
	goto Q
R:
	if g == 0 {
		goto b
	}
	if g&3 != 0 {
		goto b
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn11122(m, g)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto U
	}
	goto b
w:
	Y = 0
	bE = m.G1
	if bE == 2 {
		goto V
	}
	s = 25385018
	C = 1
	Z = Y
W:
	bM = m.G1
	if bM == 2 {
		goto X
	}
	aa = Y
Y:
	bT = m.G1
	if bT == 0 {
		goto Z
	}
	D = Z
aa:
	bV = m.G1
	ab = 0
	if base.B2i32(bV == ab)|base.B2i32(aa == ab) != 0 {
		goto ab
	}
	ad = s
ac:
	bY = m.G1
	if bY == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b8 = m.G1
	if b8 == 1 {
		h = q
		i = r
		j = 3
		goto a
	}
	F = ae
	goto x
V:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 12
	bI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	bK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+8))
	s = bJ
	C = bK
	Z = bL
	goto W
ae:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ac
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(E))) = s
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 12
	ae = 0
	goto f
X:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aa = bS
	goto Y
Z:
	bU = *(*int32)(unsafe.Add(a, _consts[12]))
	D = bU
	goto aa
ab:
	ac = 0
	m.StepsLeft = b - 1
	bW = Fn9555(m, D, s, C, ac)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto ae
	}
	ad = bW
	goto ac
ad:
	ae = ad
	goto f
y:
	ca = *(*int32)(unsafe.Add(a, _consts[11]))
	G = ca
	goto z
A:
	m.StepsLeft = b - 1
	cc = Fn567(m, v, F, G, w, 441)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		h = F
		i = G
		j = 4
		goto a
	}
	goto d
	goto d
}
func Fn866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ae = Fn8958(m, i, g, h)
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
func Fn874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ae = Fn8958(m, i, g, h)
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
func Fn882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ae = Fn8958(m, i, g, h)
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
func Fn956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	h := m.StepsLeft
	d := m.M
	var o, q, a, p, c, b, r, s, t, u, v, w, x, A, y, i int32
	var e, g, f, j, k, z, l, n int32
	o = *(*int32)(unsafe.Add(d, uint32(l0)))
	q = *(*int32)(unsafe.Add(d, uint32(l1)))
	if uint32(l2) <= uint32(q) {
		goto e
	}
	if l4-l3 < 2 {
		goto f
	}
	a = o
	p = q
	c = l3
g:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	*(*int32)(unsafe.Add(d, uint32(l1))) = p + 1
	b = int32(*(*uint8)(unsafe.Add(d, uint32(p))))
	if b == 181 {
		e = a
		g = b
		f = c
		goto a
	}
	if b == 223 {
		goto h
	}
	v = int32(*(*uint16)(unsafe.Add(d, uint32(b<<1)+uint32(_consts[13]))))
	if v&1024 == 0 {
		goto d
	}
	if a&540672 == 0 {
		goto d
	}
	w = a | 262144
	if b == 73 {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(d, uint32(b)+uint32(_consts[14]))))
	e = w
	g = A
	f = c
a:
	*(*uint8)(unsafe.Add(d, uint32(f))) = uint8(g)
	if e&32768 != 0 {
		goto j
	}
	j = e
k:
	k = f + 1
	z = *(*int32)(unsafe.Add(d, uint32(l1)))
	if uint32(l2) <= uint32(z) {
		l = j
		n = k
		goto b
	}
	if 1 < l4-k {
		a = j
		p = z
		c = k
		goto g
	}
	l = j
	n = k
b:
	*(*int32)(unsafe.Add(d, uint32(l0))) = l
	m.StepsLeft = h
	return n - l3
e:
	l = o
	n = l3
	goto b
f:
	l = o
	n = l3
	goto b
h:
	if a&8192 != 0 {
		goto l
	}
	if a&524288 == 0 {
		goto m
	}
	t = 115
	*(*uint8)(unsafe.Add(d, uint32(c))) = uint8(t)
	u = t
n:
	e = a | 262144
	g = u
	f = c + 1
	goto a
l:
	r = 83
	*(*uint8)(unsafe.Add(d, uint32(c))) = uint8(r)
	if a&32768 != 0 {
		goto o
	}
	s = r
p:
	u = s
	goto n
o:
	s = 115
	goto p
m:
	e = a
	g = 223
	f = c
	goto a
d:
	if v&64 == 0 {
		e = a
		g = b
		f = c
		goto a
	}
	if a&8192 == 0 {
		e = a
		g = b
		f = c
		goto a
	}
	if b == 185 {
		i = 73
		goto c
	}
	if a&1048576 != 0 {
		goto q
	}
	y = 73
r:
	if b == 105 {
		i = y
		goto c
	}
	if b&240 == 176 {
		i = b - 16
		goto c
	}
	i = b - 32
c:
	e = a | 262144
	g = i
	f = c
	goto a
i:
	if a&1048576 != 0 {
		goto s
	}
	x = 105
t:
	e = w
	g = x
	f = c
	goto a
s:
	x = -71
	goto t
q:
	y = -87
	goto r
j:
	j = e ^ 57344
	goto k
}
func Fn984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	h := m.StepsLeft
	e := m.M
	var n, q, a, o, c, r, b, s, t, u, v, w, x, y, z, A int32
	var D, B, p, d, g, f, i, j, C, k, l int32
	n = *(*int32)(unsafe.Add(e, uint32(l0)))
	q = *(*int32)(unsafe.Add(e, uint32(l1)))
	if uint32(l2) <= uint32(q) {
		goto e
	}
	if l4-l3 < 2 {
		goto f
	}
	a = n
	o = q
	c = l3
g:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	r = 1
	*(*int32)(unsafe.Add(e, uint32(l1))) = o + r
	b = int32(*(*uint8)(unsafe.Add(e, uint32(o))))
	s = b - 170
	if r<<(uint(s)%32)&67585 != 0 {
		goto h
	}
	t = 0
i:
	if t != 0 {
		d = a
		g = b
		f = c
		goto a
	}
	if b == 255 {
		d = a
		g = b
		f = c
		goto a
	}
	if b == 223 {
		goto j
	}
	y = int32(*(*uint16)(unsafe.Add(e, uint32(b<<1)+uint32(_consts[15]))))
	if y&1024 == 0 {
		goto c
	}
	if a&540672 == 0 {
		goto c
	}
	z = a | 262144
	if b == 73 {
		goto k
	}
	D = int32(*(*uint8)(unsafe.Add(e, uint32(b)+uint32(_consts[16]))))
	d = z
	g = D
	f = c
a:
	*(*uint8)(unsafe.Add(e, uint32(f))) = uint8(g)
	if d&32768 != 0 {
		goto l
	}
	i = d
m:
	j = f + 1
	C = *(*int32)(unsafe.Add(e, uint32(l1)))
	if uint32(l2) <= uint32(C) {
		k = i
		l = j
		goto b
	}
	if 1 < l4-j {
		a = i
		o = C
		c = j
		goto g
	}
	k = i
	l = j
b:
	*(*int32)(unsafe.Add(e, uint32(l0))) = k
	m.StepsLeft = h
	return l - l3
e:
	k = n
	l = l3
	goto b
f:
	k = n
	l = l3
	goto b
h:
	t = base.B2i32(uint32(s) <= 16)
	goto i
j:
	if a&8192 != 0 {
		goto n
	}
	if a&524288 == 0 {
		goto o
	}
	w = 115
	*(*uint8)(unsafe.Add(e, uint32(c))) = uint8(w)
	x = w
p:
	d = a | 262144
	g = x
	f = c + 1
	goto a
n:
	u = 83
	*(*uint8)(unsafe.Add(e, uint32(c))) = uint8(u)
	if a&32768 != 0 {
		goto q
	}
	v = u
r:
	x = v
	goto p
q:
	v = 115
	goto r
o:
	d = a
	g = 223
	f = c
	goto a
c:
	if y&64 == 0 {
		d = a
		g = b
		f = c
		goto a
	}
	if a&8192 == 0 {
		d = a
		g = b
		f = c
		goto a
	}
	if b == 253 {
		p = 73
		goto d
	}
	if a&1048576 != 0 {
		goto s
	}
	B = 73
t:
	if b == 105 {
		p = B
		goto d
	}
	p = b - 32
d:
	d = a | 262144
	g = p
	f = c
	goto a
k:
	if a&1048576 != 0 {
		goto u
	}
	A = 105
v:
	d = z
	g = A
	f = c
	goto a
u:
	A = -3
	goto v
s:
	B = -35
	goto t
l:
	i = d ^ 57344
	goto m
}
func Fn1055(m *base.Module, l0 int32, l1 int32) {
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
	aj = *(*int32)(unsafe.Add(a, _consts[17]))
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
	ba = Fn5629(m, L)
	a = m.M
	b = m.StepsLeft
	al = ba
N:
	am = 0
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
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
	an = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bj = Fn5629(m, P)
	a = m.M
	b = m.StepsLeft
	t = bj
U:
	u = 0
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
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
	m.StepsLeft = b - 1
	K = Fn11144(m)
	a = m.M
	b = m.StepsLeft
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
	a9 = *(*int32)(unsafe.Add(a, _consts[19]))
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
	m.StepsLeft = b - 1
	O = Fn11144(m)
	a = m.M
	b = m.StepsLeft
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
	bi = *(*int32)(unsafe.Add(a, _consts[19]))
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
	bO = Fn6020(m, R, y, T)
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
	b5 = Fn6037(m, B, c, 6)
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
	cn = Fn5670(m, C)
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
	cD = *(*int32)(unsafe.Add(a, _consts[20]))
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
	j = 25647068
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
	m.StepsLeft = b - 1
	aF = Fn11144(m)
	a = m.M
	b = m.StepsLeft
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
	c0 = *(*int32)(unsafe.Add(a, _consts[9]))
	H = c0
	goto ay
az:
	aI = 0
	m.StepsLeft = b - 1
	Fn5083(m, H, 25300642, aI)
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
	c9 = Fn5657(m, ad, ac, 0, Y, j, 24)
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
	dp = Fn4031(m, af, ae)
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
func Fn1288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Y = Fn1216(m, d, e, u, f)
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
	af = Fn7413(m, k, 106, 36, 4)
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
func Fn1335(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, G, H, I, J, K, d, L, N, O, P, Q, R, j, b, l int32
	var n, t, u, S, T, U, V, W, X, Y, o, Z, aa, v, k, g int32
	var ab, ac, w, ad, ae, af, ag, x, ah, e, p, h, ai, y, q, aj int32
	var ak, z, al, r, am, an, A, s, B, ao, ap, C, D, E, F, aq int32
	var ar, as, at, au, av, f, aw, ax, ay int32
	i = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	j = l0
	b = l1
	l = l2
	n = i
	t = i
	u = i
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	o = i
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	k = t
	g = u
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
j:
	ac = m.G1
	w = 0
	if base.B2i32(ac == w)|base.B2i32(o == w) != 0 {
		goto k
	}
l:
	ae = m.G1
	if ae == 0 {
		goto a
	}
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	e = j
	p = n
	h = k
o:
	ai = m.G1
	if ai == 0 {
		goto p
	}
	q = p
q:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
	r = h
s:
	am = m.G1
	if am == 0 {
		goto t
	}
	A = e
u:
	s = A
	B = r
v:
	ao = m.G1
	if ao == 0 {
		goto w
	}
a:
	ap = m.G1
	if ap == 0 {
		goto x
	}
y:
	m.StepsLeft = c
	return
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 24
	K = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = L
	b = N
	l = O
	n = R
	t = P
	u = Q
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = F
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = D
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 24
	m.StepsLeft = c
	return
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	o = Y
	goto f
g:
	aa = m.G0
	v = aa - 16
	m.G0 = v
	k = base.B2i32(1 < uint32(b))
	g = v
	goto h
i:
	if k != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	goto j
k:
	m.StepsLeft = c - 1
	Fn7989(m, j, 25355223, g)
	a = m.M
	c = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		C = j
		D = n
		E = k
		F = 0
		goto b
	}
	goto l
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = x
	p = base.B2i32(x != ah)
	h = ag
	goto o
p:
	if p != 0 {
		s = e
		B = h
		goto v
	}
	y = e << 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	q = y
	goto q
r:
	m.StepsLeft = c - 1
	ak = Fn5845(m, h, q, 4, e)
	a = m.M
	c = m.StepsLeft
	z = 1
	al = m.G1
	if al == z {
		C = e
		D = q
		E = h
		F = z
		goto b
	}
	r = ak
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = an
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 1
	*(*int32)(unsafe.Add(a, uint32(B+s<<2))) = l
	goto a
x:
	m.G0 = g + 16
	goto y
}
func Fn1760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	h := m.StepsLeft
	d := m.M
	var o, q, a, p, c, b, r, s, t, u, v, w, x, A, y, i int32
	var e, g, f, j, k, z, l, n int32
	o = *(*int32)(unsafe.Add(d, uint32(l0)))
	q = *(*int32)(unsafe.Add(d, uint32(l1)))
	if uint32(l2) <= uint32(q) {
		goto e
	}
	if l4-l3 < 2 {
		goto f
	}
	a = o
	p = q
	c = l3
g:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	*(*int32)(unsafe.Add(d, uint32(l1))) = p + 1
	b = int32(*(*uint8)(unsafe.Add(d, uint32(p))))
	if b == 181 {
		e = a
		g = b
		f = c
		goto a
	}
	if b == 223 {
		goto h
	}
	v = int32(*(*uint16)(unsafe.Add(d, uint32(b<<1)+uint32(_consts[21]))))
	if v&1024 == 0 {
		goto d
	}
	if a&540672 == 0 {
		goto d
	}
	w = a | 262144
	if b == 73 {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(d, uint32(b)+uint32(_consts[22]))))
	e = w
	g = A
	f = c
a:
	*(*uint8)(unsafe.Add(d, uint32(f))) = uint8(g)
	if e&32768 != 0 {
		goto j
	}
	j = e
k:
	k = f + 1
	z = *(*int32)(unsafe.Add(d, uint32(l1)))
	if uint32(l2) <= uint32(z) {
		l = j
		n = k
		goto b
	}
	if 1 < l4-k {
		a = j
		p = z
		c = k
		goto g
	}
	l = j
	n = k
b:
	*(*int32)(unsafe.Add(d, uint32(l0))) = l
	m.StepsLeft = h
	return n - l3
e:
	l = o
	n = l3
	goto b
f:
	l = o
	n = l3
	goto b
h:
	if a&8192 != 0 {
		goto l
	}
	if a&524288 == 0 {
		goto m
	}
	t = 115
	*(*uint8)(unsafe.Add(d, uint32(c))) = uint8(t)
	u = t
n:
	e = a | 262144
	g = u
	f = c + 1
	goto a
l:
	r = 83
	*(*uint8)(unsafe.Add(d, uint32(c))) = uint8(r)
	if a&32768 != 0 {
		goto o
	}
	s = r
p:
	u = s
	goto n
o:
	s = 115
	goto p
m:
	e = a
	g = 223
	f = c
	goto a
d:
	if v&64 == 0 {
		e = a
		g = b
		f = c
		goto a
	}
	if a&8192 == 0 {
		e = a
		g = b
		f = c
		goto a
	}
	if b == 185 {
		i = 73
		goto c
	}
	if a&1048576 != 0 {
		goto q
	}
	y = 73
r:
	if b == 105 {
		i = y
		goto c
	}
	if b&240 == 176 {
		i = b - 16
		goto c
	}
	i = b - 32
c:
	e = a | 262144
	g = i
	f = c
	goto a
i:
	if a&1048576 != 0 {
		goto s
	}
	x = 105
t:
	e = w
	g = x
	f = c
	goto a
s:
	x = -71
	goto t
q:
	y = -87
	goto r
j:
	j = e ^ 57344
	goto k
}
func Fn1837(m *base.Module, l0 int32) int32 {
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
	if o == 27709880 {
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
	Fn5123(m, g, 27709880)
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
	Fn5124(m, c, 25238374)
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
	am = *(*int32)(unsafe.Add(a, _consts[23]))
	p = am
	goto w
x:
	m.StepsLeft = b - 1
	Fn5083(m, p, 25169620, 0)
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
func Fn1839(m *base.Module, l0 int32) int32 {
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
	if n == 27709880 {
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
	Fn5123(m, g, 27709880)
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
	Fn5124(m, c, 25238374)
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
	ak = *(*int32)(unsafe.Add(a, _consts[23]))
	p = ak
	goto w
x:
	m.StepsLeft = b - 1
	Fn5083(m, p, 25169620, 0)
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
func Fn1856(m *base.Module, l0 int32) int32 {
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
	d = w
l:
	bm = m.G1
	if bm == 0 {
		goto m
	}
	c = h
	E = x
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
	aC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+4))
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
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = s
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
	i = 27709880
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
	m.StepsLeft = b - 1
	Y = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Y
	a5 = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+328)))
	C = a7
	D = B
	goto C
D:
	m.StepsLeft = b - 1
	a9 = Fn5660(m, C, z, A, i)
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
		r = d
		s = E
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
	bF = *(*int32)(unsafe.Add(a, _consts[24]))
	H = bF
	goto O
P:
	m.StepsLeft = b - 1
	bH = Fn5659(m, H, 24, 27869888)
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
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1216
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1217
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 27709956
	T = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	bX = *(*int32)(unsafe.Add(a, _consts[25]))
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
		r = d
		s = l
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
	ce = *(*int32)(unsafe.Add(a, _consts[26]))
	o = ce
	goto aa
ab:
	m.StepsLeft = b - 1
	cg = Fn5649(m, o, 8, 40)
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
		r = d
		s = L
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
	Fn10709(m, p)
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
	cN = Fn10713(m, p, O, P)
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
func Fn1907(m *base.Module, l0 int32, l1 int32) int32 {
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
	if G == 27709968 {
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
	Fn5123(m, g, 27709968)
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
	Fn5124(m, d, 25269485)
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
	bb = *(*int32)(unsafe.Add(a, _consts[27]))
	w = bb
	goto T
U:
	m.StepsLeft = b - 1
	Fn5083(m, w, 25238431, 0)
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
	bg = *(*int32)(unsafe.Add(a, _consts[28]))
	J = bg
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5083(m, J, 25191789, 0)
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
	bA = Fn7454(m, c)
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
	Fn1948(m, h, O, ap)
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
func Fn2077(m *base.Module, l0 int32) int32 {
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
	if n == 27710228 {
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
	Fn5123(m, g, 27710228)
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
	Fn5124(m, c, 25217991)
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
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	q = an
	goto w
x:
	m.StepsLeft = b - 1
	Fn5083(m, q, 25186780, 0)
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
func Fn2164(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aQ, aR, aS, aT, aU, g, aV, aW, aX, aY, aZ, a0, c, F, G int32
	var H, I, J, a1, a2, a3, a4, a5, a6, a7, v, a8, a9, ac, j, ba int32
	var bb, bc, bd, be, k, bf, bg, bh, bi, bj, d, K, L, N, O, bk int32
	var bl, bm, bn, bo, bp, bq, P, br, bs, ad, bt, bu, ae, w, af, ag int32
	var ah, l, x, bv, ai, bw, bx, aj, by, y, bz, ak, bA, bB, al, am int32
	var an, ao, ap, bC, bD, bE, bF, bG, bH, n, bI, bJ, bK, bL, bM, aq int32
	var ar, as, o, at, h, p, au, bN, av, bO, bP, aw, bQ, bR, z, q int32
	var bS, bT, bU, bV, bW, bX, ax, bY, bZ, A, Q, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, ay, b8, b9, az, ca, cb, cc, cd, ce, cf, cg, aA, ch int32
	var ci, cj, aB, aC, ck, B, cl, r, cm, cn, co, cp, cq, s, cr, cs int32
	var ct, cu, cv, e, R, S, T, U, cw, cx, cy, cz, cA, cB, cC, V int32
	var cD, cE, aD, cF, cG, aE, C, aF, aG, aH, t, D, cH, aI, cI, cJ int32
	var aJ, cK, E, cL, aK, cM, cN, aL, aM, aN, aO, aP, cO, cP, cQ, cR int32
	var cS, cT, u, cU, cV, cW, cX, cY, W, X, Y, Z, aa, ab, cZ, c0 int32
	var c1, c2, c3, c4, i, c5, c6, c7 int32
	f = 0
	aQ = m.G1
	if aQ == 2 {
		goto h
	}
	c = l0
	F = f
	G = f
	H = f
	I = f
	J = f
i:
	a1 = m.G1
	if a1 == 2 {
		goto j
	}
	v = f
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
m:
	a9 = m.G1
	ac = 0
	if base.B2i32(a9 == ac)|base.B2i32(v == ac) != 0 {
		goto n
	}
o:
	bM = m.G1
	if bM == 0 {
		goto p
	}
	ar = G
	as = H
	o = J
q:
	at = F
	h = ar
	p = as
	au = I
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = m.G1
	if bN == 0 {
		goto s
	}
	z = at
	q = au
t:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(v == 1) != 0 {
		goto u
	}
	B = z
v:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(v == 2) != 0 {
		goto w
	}
x:
	cY = m.G1
	if cY == 0 {
		goto y
	}
c:
	m.StepsLeft = b
	return
h:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aV
	F = a0
	G = aW
	H = aX
	I = aZ
	J = aY
	goto i
d:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = ab
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = Z
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 24
	m.StepsLeft = b
	return
j:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	v = a7
	goto k
l:
	switch c {
	case 0, 2:
		goto c
	default:
	}
	goto m
n:
	j = 0
	ba = m.G1
	if ba == 2 {
		goto z
	}
	d = c
	K = j
	L = j
	N = j
	O = j
A:
	bk = m.G1
	if bk == 2 {
		goto B
	}
	P = j
C:
	br = m.G1
	if br == 0 {
		goto D
	}
E:
	bs = m.G1
	ad = 0
	if base.B2i32(bs == ad)|base.B2i32(P == ad) != 0 {
		goto F
	}
G:
	bu = m.G1
	if bu == 0 {
		goto H
	}
	w = K
	af = N
	ag = O
I:
	ah = L
	l = af
	x = ag
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = m.G1
	if bv == 0 {
		goto K
	}
	y = ah
L:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(P == 1) != 0 {
		goto M
	}
N:
	bB = m.G1
	if bB == 0 {
		goto O
	}
a:
	bL = m.G1
	if bL == 1 {
		W = F
		X = G
		Y = H
		Z = I
		aa = J
		ab = 0
		goto d
	}
	goto o
z:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d = bf
	K = bj
	L = bg
	N = bh
	O = bi
	goto A
e:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ap
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = al
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	goto a
B:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	P = bq
	goto C
D:
	switch d {
	case 0, 2:
		goto a
	default:
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn5716(m, d)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		al = K
		am = L
		an = N
		ao = O
		ap = 0
		goto e
	}
	goto G
H:
	ae = 0
	w = d + 12
	af = ae
	ag = ae
	goto I
K:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai&8192 == 0 {
		goto P
	}
	if uint32(int32(uint32(ai)>>15)&127) <= uint32(l) {
		goto a
	}
	aj = w
Q:
	by = *(*int32)(unsafe.Add(a, uint32(aj+x)))
	y = by
	goto L
P:
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if bw <= l {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = bx
	goto Q
M:
	m.StepsLeft = b - 1
	Fn5716(m, y)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bA = m.G1
	if bA == ak {
		al = w
		am = y
		an = l
		ao = x
		ap = ak
		goto e
	}
	goto N
O:
	ah = y
	l = l + 1
	x = x + 4
	goto J
p:
	aq = 0
	ar = aq
	as = aq
	o = c + 12
	goto q
s:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av&8192 == 0 {
		goto R
	}
	if uint32(int32(uint32(av)>>15)&127) <= uint32(h) {
		goto c
	}
	aw = o
S:
	bQ = *(*int32)(unsafe.Add(a, _consts[29]))
	bR = *(*int32)(unsafe.Add(a, uint32(aw+p)))
	z = bR
	q = bQ
	goto t
R:
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if bO <= h {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aw = bP
	goto S
u:
	bT = m.G1
	if bT == 2 {
		goto T
	}
	A = z
	Q = q
U:
	b0 = m.G1
	b1 = m.G1
	if b1 == 2 {
		goto V
	}
	ay = 0
W:
	if base.B2i32(b0 == 0)|base.B2i32(ay == 0) != 0 {
		goto X
	}
	az = A
Y:
	ca = m.G1
	if ca == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = 1
	ck = m.G1
	if ck == aC {
		W = z
		X = h
		Y = p
		Z = q
		aa = o
		ab = aC
		goto d
	}
	B = aB
	goto v
T:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 8
	bX = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(ax)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	A = bY
	Q = bZ
	goto U
aa:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = A
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = Q
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	aB = 0
	goto f
V:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ay = b7
	goto W
X:
	m.StepsLeft = b - 1
	b8 = Fn10693(m, A, Q, 2)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto aa
	}
	az = b8
	goto Y
Z:
	aB = az
	goto f
w:
	r = 0
	cm = m.G1
	if cm == 2 {
		goto ab
	}
	e = B
	R = r
	S = r
	T = r
	U = r
ac:
	cw = m.G1
	if cw == 2 {
		goto ad
	}
	V = r
ae:
	cD = m.G1
	if cD == 0 {
		goto af
	}
ag:
	cE = m.G1
	aD = 0
	if base.B2i32(cE == aD)|base.B2i32(V == aD) != 0 {
		goto ah
	}
ai:
	cG = m.G1
	if cG == 0 {
		goto aj
	}
	C = R
	aF = T
	aG = U
ak:
	aH = S
	t = aF
	D = aG
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = m.G1
	if cH == 0 {
		goto am
	}
	E = aH
an:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(V == 1) != 0 {
		goto ao
	}
ap:
	cN = m.G1
	if cN == 0 {
		goto aq
	}
b:
	cX = m.G1
	if cX == 1 {
		W = B
		X = h
		Y = p
		Z = q
		aa = o
		ab = 2
		goto d
	}
	goto x
ab:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 20
	cq = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	cs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+16))
	e = cr
	R = cv
	S = cs
	T = ct
	U = cu
	goto ac
g:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aP
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aL
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
	goto b
ad:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	V = cC
	goto ae
af:
	switch e {
	case 0, 2:
		goto b
	default:
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5716(m, e)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		aL = R
		aM = S
		aN = T
		aO = U
		aP = 0
		goto g
	}
	goto ai
aj:
	aE = 0
	C = e + 12
	aF = aE
	aG = aE
	goto ak
am:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI&8192 == 0 {
		goto ar
	}
	if uint32(int32(uint32(aI)>>15)&127) <= uint32(t) {
		goto b
	}
	aJ = C
as:
	cK = *(*int32)(unsafe.Add(a, uint32(aJ+D)))
	E = cK
	goto an
ar:
	cI = *(*int32)(unsafe.Add(a, uint32(C)))
	if cI <= t {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aJ = cJ
	goto as
ao:
	m.StepsLeft = b - 1
	Fn5716(m, E)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cM = m.G1
	if cM == aK {
		aL = C
		aM = E
		aN = t
		aO = D
		aP = aK
		goto g
	}
	goto ap
aq:
	aH = E
	t = t + 1
	D = D + 4
	goto al
y:
	at = B
	h = h + 1
	p = p + 4
	au = q
	goto r
}
func Fn2222(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aU, aV, aW, aX, aY, h, aZ, a0, a1, a2, a3, c, P, s, Q int32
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
	s = g
	Q = g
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
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aZ
	P = a3
	s = a0
	Q = a1
	t = a2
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
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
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
		K = s
		L = Q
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
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ai = bh
	aj = bl
	ak = bi
	R = bk
	u = bj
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
	bv = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	bw = Fn5802(m, 24)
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
	bz = Fn5649(m, k, 8199, 24)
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
	m.StepsLeft = b - 1
	ao = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ao
	z = ao
	goto P
Q:
	m.StepsLeft = b - 1
	bE = Fn5648(m, z, y, 7, 24)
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
	bI = Fn5746(m, 0, 4)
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
		K = f
		L = e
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
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	E = cl
	goto aj
ak:
	aA = 0
	m.StepsLeft = b - 1
	Fn5083(m, E, 25235409, aA)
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
	cq = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	cr = Fn12728(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cs = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	ad = cr
	ae = cs
	af = cq
	goto ap
aq:
	m.StepsLeft = b - 1
	cu = Fn9524(m, af, q, ad, ae)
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
	cI = Fn4031(m, e, G)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		I = c
		J = G
		K = f
		L = e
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
	cO = Fn4031(m, ag, e)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		I = ag
		J = aR
		K = aS
		L = e
		N = aT
		O = 3
		goto a
	}
	goto C
D:
	m.StepsLeft = b
	return 2
}
func Fn2230(m *base.Module, l0 int32) int32 {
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
	at = *(*int32)(unsafe.Add(a, _consts[31]))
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
	aw = Fn9997(m, 25239771, 4)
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
	*(*int32)(unsafe.Add(a, _consts[31])) = t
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
	aS = *(*int32)(unsafe.Add(a, _consts[32]))
	o = aS
	p = P ^ j - P
	goto G
H:
	w = 1
	m.StepsLeft = b - 1
	aU = Fn4221(m, o, w, w)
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
	ba = Fn10885(m, s, n, X, h)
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
func Fn2461(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2352(m, b)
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
	aj = Fn2348(m, b, d, 0)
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
func Fn2471(m *base.Module, l0 int32, l1 int32) int32 {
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
	af = Fn2296(m, l, C)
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
func Fn2472(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var h, G, H, I, J, K, i, L, N, O, P, f, g, q, r, Q int32
	var R, S, T, U, V, W, s, X, t, u, c, Y, Z, v, w, x int32
	var aa, j, y, z, ab, ac, b, l, n, ad, A, B, ae, af, o, ag int32
	var ah, C, ai, p, aj, D, ak, E, F, d, al, am, an, ao, ap, aq int32
	var ar, k, as, at, au int32
	h = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	f = l0
	g = l1
	q = h
	r = h
c:
	Q = m.G1
	if Q == 2 {
		goto d
	}
	s = h
e:
	X = m.G1
	if X == 0 {
		goto f
	}
	u = h
	c = r
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	b = f
	l = g
	n = q
i:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(s == A) != 0 {
		goto j
	}
	o = c
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
	F = o
m:
	d = F
a:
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
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 16
	K = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = L
	g = N
	q = P
	r = O
	goto c
o:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 16
	m.StepsLeft = e
	return 0
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	s = W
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
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+153)))
	if Z&3 != 0 {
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
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x)+83)))
	j = w + v*80 + g*40
	y = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	z = 514
	if y&z != z {
		goto p
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	if ab == 1 {
		ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
		m.StepsLeft = e
		return ac
	}
p:
	if y&1 != 0 {
		d = c
		goto a
	}
	b = x
	l = j
	n = aa
	goto i
j:
	B = 1
	m.StepsLeft = e - 1
	ae = Fn2296(m, l, B)
	a = m.M
	e = m.StepsLeft
	af = m.G1
	if af == B {
		goto o
	}
	o = ae
	goto k
l:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if uint32(ah) <= uint32(n) {
		d = o
		goto a
	}
	C = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ai != 0 {
		d = C
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(p)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+328))
	D = aj - 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = D
	if D != 0 {
		goto q
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	E = ak
r:
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(E)
	F = C
	goto m
q:
	E = p
	goto r
n:
	m.StepsLeft = e
	return d
}
func Fn2521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, B, C, D, E, F, f, G, H, I, J, K, j, g, d, c int32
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
	g = l1
	d = l2
	c = l3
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
	g = H
	d = I
	c = J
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
	Fn2522(m, k, c, d)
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
	Fn2506(m, h, e, d, c)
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
func Fn2630(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, I, J, K, L, N, e, O, P, Q, R, S, T, c, j, r int32
	var s, t, u, U, V, W, X, Y, Z, aa, v, ab, ac, w, x, ad int32
	var y, b, k, l, n, ae, af, z, ag, ah, ai, h, i, o, aj, A int32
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
	B = i
k:
	am = m.G1
	if am == 0 {
		goto l
	}
	D = c
	E = h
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
	s = Q
	t = R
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
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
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
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x)+28)))
	y = 1
	b = w
	k = y
	l = x
	n = base.B2i32(uint32(y) < uint32(ad))
	goto g
h:
	if n != 0 {
		p = c
		q = k
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l)+29)))
	if af == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
		z = 1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
		ag = *(*int32)(unsafe.Add(a, _consts[33]))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(ag + z)
		ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
		ai = *(*int32)(unsafe.Add(a, _consts[34]))
		h = 0
		i = ah
		o = ai
		goto i
	}
	p = c
	q = 0
	goto a
j:
	m.StepsLeft = d - 1
	ak = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, 12, b)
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
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = an
	G = h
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
func Fn2706(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, C, D, E, F, G, e, H, I, J, K, L, b, f, q, r int32
	var s, N, O, P, Q, R, S, T, t, U, k, n, d, V, W, u int32
	var g, v, X, o, Y, Z, aa, w, x, h, l, p, ab, y, ac, ad int32
	var ae, z, A, B, af, ag, ah, ai, aj, ak, al, am, i, an, ao, ap int32
	_ = ac
	j = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	b = l0
	f = l1
	q = j
	r = j
	s = j
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	t = j
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	h = q
	l = r
	p = s
g:
	ab = m.G1
	y = 0
	if base.B2i32(ab == y)|base.B2i32(t == y) != 0 {
		goto h
	}
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
k:
	m.StepsLeft = c
	return
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 20
	G = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = H
	f = I
	q = L
	r = J
	s = K
	goto c
l:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 20
	m.StepsLeft = c
	return
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	t = T
	goto e
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if V&12 == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+40))
	u = W - k
	if u == 0 {
		goto a
	}
	base.MemoryFill(m, n+k, int32(0), u)
a:
	g = n + k
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(g)+1)) = v
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(f)
	X = *(*int32)(unsafe.Add(a, uint32(d)+40))
	o = 8
	Y = int32(uint32(X) >> (uint(o) % 32))
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if f&o != 0 {
		goto m
	}
	w = 12
n:
	x = k + w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = (aa - x) & 65535
	h = n
	l = x
	p = d
	goto g
m:
	w = o
	goto n
h:
	m.StepsLeft = c - 1
	ac = Fn2707(m, b, f)
	a = m.M
	c = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto l
	}
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h + l
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(z)
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(z)
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(p)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h + B
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h + af
	ag = B - A
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(ag)
	goto k
}
func Fn2814(m *base.Module, l0 int32, l1 int64) int32 {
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
func Fn2957(m *base.Module, l0 int32, l1 int32) {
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
	aB = Fn2965(m, b, c, w)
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
func Fn2983(m *base.Module, l0 int32, l1 int32) int32 {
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
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[35]))))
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
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[36]))))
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
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[36]))))
	if aW&8 == W {
		h = W
		i = 0
		goto b
	}
	X = 1
	Y = (int32(uint32(base.I32_extend8_s(x<<(uint(X)%32)))>>7)&9 + x) & 15
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[36]))))
	if aX&8 == 0 {
		h = Y
		i = X
		goto b
	}
	Z = 4
	aa = (int32(uint32(base.I32_extend8_s(C<<1))>>7)&9+C)&15 | Y<<(uint(Z)%32)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g+Z))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[36]))))
	if aY&8 == 0 {
		goto I
	}
	ab = (int32(uint32(base.I32_extend8_s(D<<1))>>7)&9+D)&15 | aa<<4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[36]))))
	if aZ&8 == 0 {
		h = ab
		i = 3
		goto b
	}
	ac = 4
	ad = (int32(uint32(base.I32_extend8_s(E<<1))>>7)&9+E)&15 | ab<<(uint(ac)%32)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[36]))))
	if a0&8 == 0 {
		h = ad
		i = ac
		goto b
	}
	ae = 7
	af = (int32(uint32(base.I32_extend8_s(F<<1))>>(uint(ae)%32))&9+F)&15 | ad<<4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g+ae))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[36]))))
	if a1&8 == 0 {
		goto J
	}
	ag = (int32(uint32(base.I32_extend8_s(G<<1))>>7)&9+G)&15 | af<<4
	aC = 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g+aC))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[36]))))
	if a2&aC == 0 {
		h = ag
		i = 6
		goto b
	}
	ah = 7
	ai = 9
	aj = (int32(uint32(base.I32_extend8_s(H<<1))>>(uint(ah)%32))&ai+H)&15 | ag<<4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g+ai))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[36]))))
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
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[36]))))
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
func Fn3056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, F, G, H, I, J, e, K, L, N, O, P, Q, f, i, c int32
	var g, j, w, R, S, T, U, V, W, X, k, Y, Z, l, aa, x int32
	var ab, ac, d, ad, ae, n, af, ag, ah, p, ai, aj, y, z, ak, A int32
	var q, B, al, am, o, C, an, ao, D, E, ap, aq, ar, r, s, t int32
	var u, as, at, au, av, aw, ax, h, ay, az, aA int32
	v = 0
	F = m.G1
	if F == 2 {
		goto b
	}
	f = l0
	i = l1
	c = l2
	g = l3
	j = l4
	w = v
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	k = v
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	l = w
g:
	aa = m.G1
	x = 0
	if base.B2i32(aa == x)|base.B2i32(k == x) != 0 {
		goto h
	}
	d = j
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	n = f
k:
	af = m.G1
	if af|n == 0 {
		goto l
	}
	ag = m.G1
	if ag|c != 0 {
		goto m
	}
	z = 0
n:
	ak = m.G1
	if ak != 0 {
		goto o
	}
	A = c
p:
	q = z
	B = A
q:
	al = m.G1
	if al == 0 {
		goto r
	}
s:
	o = B
	C = q
t:
	an = m.G1
	ao = m.G1
	if ao != 0 {
		goto u
	}
	D = base.B2i32(o == 0)
v:
	if D != 0 {
		goto w
	}
	E = 1
x:
	if E != 0 {
		goto y
	}
z:
	ar = m.G1
	if ar == 0 {
		goto A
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
	e = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = K
	i = Q
	c = L
	g = N
	j = O
	w = P
	goto c
a:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = u
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 24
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
	k = X
	goto e
f:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	l = Z
	goto g
h:
	m.StepsLeft = b - 1
	ab = Fn3278(m, f, 129, i, g, j)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		r = f
		s = g
		t = j
		u = 0
		goto a
	}
	d = ab
	goto i
j:
	if d != 0 {
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+242)))
		n = base.B2i32(uint32(ae) <= 1)
		goto k
	}
	o = c
	C = g
	goto t
l:
	q = c
	B = 0
	goto q
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(k == 1) != 0 {
		goto B
	}
	y = g
C:
	z = y
	goto n
B:
	p = 1
	m.StepsLeft = b - 1
	ai = Fn3106(m, l, c, p, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == p {
		r = n
		s = g
		t = d
		u = p
		goto a
	}
	y = ai
	goto C
o:
	A = n
	goto p
r:
	am = 11
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	goto s
u:
	D = i
	goto v
w:
	E = an
	goto x
y:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
E:
	goto z
D:
	m.StepsLeft = b - 1
	Fn2276(m, l, o)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		r = o
		s = C
		t = d
		u = 2
		goto a
	}
	goto E
A:
	m.StepsLeft = b
	return d
}
func Fn3159(m *base.Module, l0 int32, l1 int32) {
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
func Fn3274(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, D, E, F, G, H, i, I, J, K, L, c, d, r, w, x int32
	var N, j, O, P, Q, R, S, T, U, f, V, y, z, e, W, X int32
	var s, Y, t, Z, aa, g, ab, u, ac, k, ad, A, h, ae, af, ag int32
	var B, C, ah, ai, v, aj, ak, l, n, o, al, am, an, ao, ap, aq int32
	var p, ar, as, at int32
	_ = ae
	q = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	c = l0
	d = l1
	r = q
	w = q
c:
	if d != 0 {
		goto d
	}
	x = 27711284
e:
	N = m.G1
	if N != 0 {
		goto f
	}
	j = x
g:
	O = m.G1
	if O == 2 {
		goto h
	}
	f = q
i:
	V = m.G1
	y = 0
	if base.B2i32(V == y)|base.B2i32(f == y) != 0 {
		goto j
	}
	s = r
k:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(f == 1) != 0 {
		goto l
	}
	g = s
m:
	ab = m.G1
	if ab == 0 {
		goto n
	}
	k = d
o:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(f == 2) != 0 {
		goto p
	}
q:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(f == 3) != 0 {
		goto r
	}
	v = c
s:
	aj = m.G1
	if aj == 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 16
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = I
	d = L
	r = K
	w = J
	goto c
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = o
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = n
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 16
	m.StepsLeft = b
	return
d:
	x = 27733776
	goto e
f:
	j = w
	goto g
h:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	f = U
	goto i
j:
	z = 1
	e = 0
	m.StepsLeft = b - 1
	W = Fn2576(m, c, 25273309, 2, z, j, 1534, e, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == z {
		l = d
		n = r
		o = e
		goto a
	}
	s = W
	goto k
l:
	t = 1
	m.StepsLeft = b - 1
	Z = Fn2578(m, c, 25273309, 2, t, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == t {
		l = d
		n = s
		o = t
		goto a
	}
	g = Z
	goto m
n:
	if d != 0 {
		goto v
	}
	u = 4
w:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u | ac&-2097157
	k = u
	goto o
v:
	u = 12
	goto w
p:
	A = 1
	h = 0
	m.StepsLeft = b - 1
	ae = Fn2576(m, c, 25273309, 3, A, j, 1534, h, h, h, h, h)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == A {
		l = k
		n = g
		o = 2
		goto a
	}
	goto q
r:
	B = 3
	C = 1
	m.StepsLeft = b - 1
	ah = Fn2578(m, c, 25273309, B, C, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == C {
		l = k
		n = g
		o = B
		goto a
	}
	v = ah
	goto s
t:
	ak = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ak&-2097157 | k
	goto u
}
func Fn3384(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aU = Fn3385(m, c, j, W)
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
	bo = Fn3385(m, e, o, ak)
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
	Fn3384(m, q, G, h)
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
func Fn3442(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, x, l, n, y, o, z, A, B, C, p, D, E, f, g int32
	var q, c, r, s, d, h, i, F, t, u, G, j, v, H, I, w int32
	if l1 != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
g:
	e = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == 176 {
		goto j
	}
	l = k
k:
	n = l & 255
	if n != 177 {
		goto l
	}
	o = l0
m:
	z = *(*int32)(unsafe.Add(a, uint32(o)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A < 2 {
		f = l0
		goto d
	}
	if k != 139 {
		goto n
	}
o:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = C
p:
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D+e<<4)+8))
	f = E
d:
	m.StepsLeft = b - 1
	g = Fn3215(m, f)
	a = m.M
	b = m.StepsLeft
	q = l2 + e
	c = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if c < 65 {
		goto e
	}
	if g < 65 {
		goto e
	}
	if c == 65 {
		goto a
	}
	r = 67
	if base.B2i32(uint32(c) < uint32(r))&base.B2i32(uint32(g) < uint32(r)) == 0 {
		goto f
	}
a:
	I = 65
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(I)
b:
	w = e + 1
	if w != l1 {
		e = w
		goto i
	}
	goto h
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	l = x
	goto k
l:
	if n != 139 {
		f = l0
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = y
	goto m
n:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if B != 139 {
		p = l0
		goto p
	}
	goto o
f:
	d = f
	h = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 2 <= uint32(i-173) {
		goto r
	}
	if i == 174 {
		goto s
	}
	v = h
t:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d = H
	h = v
	goto q
e:
	if g < 65 {
		goto u
	}
	s = g
v:
	if s&-65 == 1 {
		goto a
	}
	if c == 65 {
		goto a
	}
	goto f
u:
	s = c
	goto v
r:
	if i == 176 {
		goto w
	}
	t = i
x:
	u = t & 255
	switch u - 154 {
	case 0, 2:
		goto y
	case 1:
		goto z
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto b
	case 14:
		goto A
	default:
	}
	if u != 118 {
		goto b
	}
	j = base.B2i32(h == 0) & base.B2i32(c == 66)
c:
	if j == 0 {
		goto b
	}
	goto a
w:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	t = F
	goto x
A:
	if c < 67 {
		goto b
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d)+32)))
	j = int32(uint32(G) >> 15)
	goto c
z:
	j = h ^ 1
	goto c
y:
	j = base.B2i32(66 < c)
	goto c
s:
	v = 1
	goto t
}
func Fn3547(m *base.Module, l0 int32) {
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
	Fn2352(m, b)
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
	a5 = Fn2348(m, b, d, 0)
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
	Fn2352(m, g)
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
func Fn3598(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2352(m, c)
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
	bv = Fn2348(m, c, f, 0)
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
	Fn2415(m, l)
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
	bZ = Fn2432(m, y)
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
	Fn2352(m, n)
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
	Fn2347(m, R, 25167726, 0)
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
func Fn3703(m *base.Module, l0 int32) int32 {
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
	Fn3704(m, c)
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
	aa = *(*int32)(unsafe.Add(a, _consts[37]))
	g = base.B2i32(aa == 0)
	h = x
	goto n
o:
	if g != 0 {
		B = g
		C = h
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, _consts[39]))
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
	ah = 28484856
	ai = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = ai - n
	aj = 28484892
	ak = *(*int32)(unsafe.Add(a, _consts[41]))
	z = ak - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = z
	A = z
	goto t
v:
	am = *(*int32)(unsafe.Add(a, _consts[38]))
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
func Fn3781(m *base.Module, l0 int32, l1 int64) int32 {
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
func Fn3910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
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
func Fn4012(m *base.Module) int32 {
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
	bc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	be = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ad = bb
	ae = bf
	af = bc
	K = be
	r = bd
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
	bp = *(*int32)(unsafe.Add(a, _consts[30]))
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
	m.StepsLeft = b - 1
	am = Fn11144(m)
	a = m.M
	b = m.StepsLeft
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
	bQ = Fn5646(m, o, g, w, ap, x, N)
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
	Fn5647(m, c)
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
	aH = *(*int32)(unsafe.Add(a, _consts[42]))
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
	cA = Fn5646(m, G, D, E, aM, F, V)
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
	Fn5647(m, d)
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
	cV = Fn5746(m, 0, 4)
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
func Fn4384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, aX, aY, aZ, a0, a1, G, a2, a3, a4, c, af, e, a5, a6, a7 int32
	var a8, a9, ba, bb, h, bc, bd, ag, i, ah, be, bf, bg, ai, H, bh int32
	var bi, bj, bk, bl, p, bm, bn, bo, bp, I, q, aj, ak, bq, br, bs int32
	var bt, bu, bv, bw, J, bx, by, j, bz, bA, r, s, f, t, bB, al int32
	var am, bC, bD, an, bE, ao, bF, bG, ap, K, L, N, bH, bI, aq, bJ int32
	var bK, bL, ar, as, at, au, bM, bN, bO, bP, bQ, bR, u, bS, bT, bU int32
	var av, bV, k, bW, bX, bY, l, bZ, b0, aw, b1, O, P, b2, b3, b4 int32
	var b5, b6, b7, ax, b8, b9, Q, v, ca, cb, cc, cd, ce, cf, cg, ay int32
	var ch, ci, az, cj, aA, ck, cl, cm, cn, co, cp, cq, cr, aB, cs, ct int32
	var cu, aC, cv, cw, n, w, cx, R, cy, cz, cA, cB, cC, x, cD, cE int32
	var cF, cG, S, y, aD, aE, cH, cI, cJ, cK, cL, cM, cN, T, cO, cP int32
	var o, cQ, cR, z, A, g, B, cS, aF, aG, cT, cU, aH, cV, aI, cW int32
	var cX, aJ, U, V, W, cY, cZ, aK, c0, c1, c2, aL, aM, aN, aO, c3 int32
	var c4, c5, c6, c7, c8, C, c9, da, db, aP, dc, X, dd, aQ, de, df int32
	var dg, dh, di, Y, dj, dk, dl, aR, d, Z, dm, dn, do, dp, dq, dr int32
	var ds, aS, dt, du, dv, aa, dw, aT, ab, dx, aU, dy, dz, dA, dB, aV int32
	var aW, dC, dD, dE, dF, dG, dH, ac, dI, dJ, dK, dL, dM, D, E, F int32
	var dN, dO, dP, dQ, dR, dS, ad, dT, dU, dV int32
	_, _ = bI, cZ
	ae = 0
	aX = m.G1
	if aX == 2 {
		goto j
	}
	c = l0
	af = l1
	e = l2
k:
	a5 = m.G1
	if a5 == 2 {
		goto l
	}
	h = ae
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	i = af
	ah = ae
o:
	be = m.G1
	if be == 0 {
		goto p
	}
q:
	bg = m.G1
	ai = 0
	if base.B2i32(bg == ai)|base.B2i32(h == ai) != 0 {
		goto r
	}
	k = e
s:
	bW = m.G1
	if bW == 0 {
		goto t
	}
	l = k
b:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	P = c
v:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	cw = m.G1
	if cw == 0 {
		goto y
	}
	n = P
	w = l
z:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	X = w
B:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
c:
	dM = m.G1
	if dM == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c = a2
	af = a3
	e = a4
	goto k
a:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = F
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = D
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = E
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 12
	m.StepsLeft = b
	return 0
l:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	h = bb
	goto m
n:
	bd = m.G0
	ag = bd - 16
	m.G0 = ag
	i = ag
	ah = base.B2i32(c == 0)
	goto o
p:
	if ah != 0 {
		l = e
		goto b
	}
	if c&3 != 0 {
		l = e
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bf & 31 {
	case 0:
		goto c
	default:
		l = e
		goto b
	case 2, 3:
		n = c
		w = e
		goto z
	case 28:
	}
	goto q
r:
	H = 0
	bh = m.G1
	if bh == 2 {
		goto E
	}
	I = c
	q = e
	aj = H
	ak = H
F:
	bq = m.G1
	if bq == 2 {
		goto G
	}
	J = H
H:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	r = I
	s = q
	f = aj
	t = ak
J:
	bB = m.G1
	al = 0
	if base.B2i32(bB == al)|base.B2i32(J == al) != 0 {
		goto K
	}
	an = s
L:
	bE = m.G1
	if bE == 0 {
		goto M
	}
	K = r
	L = an
	N = t
N:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(J == 1) != 0 {
		goto O
	}
P:
	bK = m.G1
	if bK == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bV = m.G1
	if bV == 1 {
		D = c
		E = e
		F = 0
		goto a
	}
	k = av
	goto s
E:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	I = bm
	q = bp
	aj = bn
	ak = bo
	goto F
f:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = au
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = at
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 16
	av = 0
	goto e
G:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	J = bw
	goto H
I:
	by = m.G0
	j = by - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(q+68)))
	r = 0
	s = bA
	f = j
	t = j + 12
	goto J
K:
	am = 0
	m.StepsLeft = b - 1
	bC = Fn9447(m, s, t, am)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		ar = r
		as = s
		at = t
		au = am
		goto f
	}
	an = bC
	goto L
M:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+2)))
	if bF&1 != 0 {
		goto R
	}
	ap = r
S:
	K = ap
	L = f + 4
	N = f + 8
	goto N
R:
	bG = *(*int32)(unsafe.Add(a, uint32(ao+96)))
	ap = bG
	goto S
O:
	m.StepsLeft = b - 1
	bI = Fn9447(m, K, L, N)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bJ = m.G1
	if bJ == aq {
		ar = K
		as = L
		at = N
		au = aq
		goto f
	}
	goto P
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + 16
	av = bL
	goto e
t:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(k+78))))
	if bX&12 == 4 {
		goto T
	}
U:
	m.StepsLeft = b - 1
	Fn5847(m, k, 80)
	a = m.M
	b = m.StepsLeft
	goto c
T:
	bY = *(*int32)(unsafe.Add(a, uint32(k+16)))
	m.StepsLeft = b - 1
	Fn10036(m, bY)
	a = m.M
	b = m.StepsLeft
	goto U
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = b0 & 31
	if uint32(aw) <= 30 {
		goto V
	}
	O = 0
W:
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	P = O
	goto v
V:
	b1 = *(*int32)(unsafe.Add(a, uint32(aw<<2)+uint32(_consts[44])))
	O = b1
	goto W
w:
	b3 = m.G1
	if b3 == 2 {
		goto X
	}
	Q = 25204873
	v = i
Y:
	ca = m.G1
	if ca == 2 {
		goto Z
	}
	ay = 0
aa:
	ch = m.G1
	if ch == 0 {
		goto ab
	}
ac:
	cj = m.G1
	aA = 0
	if base.B2i32(cj == aA)|base.B2i32(ay == aA) != 0 {
		goto ad
	}
ae:
	cl = m.G1
	if cl == 0 {
		goto af
	}
ag:
	aC = 1
	cv = m.G1
	if cv == aC {
		D = P
		E = l
		F = aC
		goto a
	}
	goto x
X:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 8
	b7 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	Q = b8
	v = b9
	goto Y
ah:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = Q
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = v
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 8
	goto ag
Z:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ay = cg
	goto aa
ab:
	ci = m.G0
	az = ci - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = v
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5111(m, Q, v)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto ah
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	R = 0
	cy = m.G1
	if cy == 2 {
		goto ai
	}
	S = n
	y = w
	aD = R
	aE = R
aj:
	cH = m.G1
	if cH == 2 {
		goto ak
	}
	T = R
al:
	cO = m.G1
	if cO == 0 {
		goto am
	}
	z = S
	A = y
	g = aD
	B = aE
an:
	cS = m.G1
	aF = 0
	if base.B2i32(cS == aF)|base.B2i32(T == aF) != 0 {
		goto ao
	}
	aH = A
ap:
	cV = m.G1
	if cV == 0 {
		goto aq
	}
	U = z
	V = aH
	W = B
ar:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(T == 1) != 0 {
		goto as
	}
at:
	c1 = m.G1
	if c1 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dc = m.G1
	if dc == 1 {
		D = n
		E = w
		F = 2
		goto a
	}
	X = aP
	goto B
ai:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 16
	cC = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	cE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	S = cD
	y = cG
	aD = cE
	aE = cF
	goto aj
h:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aO
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aN
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 16
	aP = 0
	goto g
ak:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	T = cN
	goto al
am:
	cP = m.G0
	o = cP - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = S
	cQ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(y+68)))
	z = 0
	A = cR
	g = o
	B = o + 12
	goto an
ao:
	aG = 0
	m.StepsLeft = b - 1
	cT = Fn9447(m, A, B, aG)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		aL = z
		aM = A
		aN = B
		aO = aG
		goto h
	}
	aH = cT
	goto ap
aq:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+2)))
	if cW&1 != 0 {
		goto av
	}
	aJ = z
aw:
	U = aJ
	V = g + 4
	W = g + 8
	goto ar
av:
	cX = *(*int32)(unsafe.Add(a, uint32(aI+96)))
	aJ = cX
	goto aw
as:
	m.StepsLeft = b - 1
	cZ = Fn9447(m, U, V, W)
	a = m.M
	b = m.StepsLeft
	aK = 1
	c0 = m.G1
	if c0 == aK {
		aL = U
		aM = V
		aN = W
		aO = aK
		goto h
	}
	goto at
au:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + 16
	aP = c2
	goto g
C:
	aQ = 0
	de = m.G1
	if de == 2 {
		goto ax
	}
	aR = n
	d = X
	Z = aQ
ay:
	dm = m.G1
	if dm == 2 {
		goto az
	}
	aS = aQ
aA:
	dt = m.G1
	if dt == 0 {
		goto aB
	}
	aa = aR
aC:
	dw = m.G1
	if dw == 0 {
		goto aD
	}
	ab = aa
aE:
	dx = m.G1
	aU = 0
	if base.B2i32(dx == aU)|base.B2i32(aS == aU) != 0 {
		goto aF
	}
d:
	dz = m.G1
	if dz == 0 {
		goto aG
	}
i:
	dL = m.G1
	if dL == 1 {
		D = n
		E = X
		F = 3
		goto a
	}
	goto c
ax:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 12
	di = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(Y)))
	dk = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aR = dj
	d = dk
	Z = dl
	goto ay
aH:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = Z
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	goto i
az:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	aS = ds
	goto aA
aB:
	du = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	Fn10036(m, du)
	a = m.M
	b = m.StepsLeft
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(d+78))))
	aa = dv & 2
	goto aC
aD:
	if aa != 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if aT == 0 {
		goto d
	}
	ab = aT
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn6240(m, ab)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto aH
	}
	goto d
aG:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(d+77))))
	if dA == 1 {
		goto aI
	}
aJ:
	if Z == 0 {
		goto aK
	}
aL:
	goto i
aI:
	dB = *(*int32)(unsafe.Add(a, uint32(d+36)))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(d+72))))
	if aV == 65535 {
		goto aM
	}
	aW = aV<<2 + 4
aN:
	m.StepsLeft = b - 1
	Fn5847(m, dB, aW)
	a = m.M
	b = m.StepsLeft
	goto aJ
aM:
	aW = 262140
	goto aN
aK:
	m.StepsLeft = b - 1
	Fn5847(m, d, 80)
	a = m.M
	b = m.StepsLeft
	goto aL
D:
	m.G0 = i + 16
	m.StepsLeft = b
	return 0
}
func Fn4548(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, R, S, T, U, V, j, W, X, Y, Z, c, u, v, t, aa int32
	var ab, ac, ad, ae, af, ag, g, ah, ai, w, aj, k, d, ak, x, al int32
	var am, an, ao, ap, aq, ar, l, as, at, au, av, aw, ax, ay, az, y int32
	var aA, aB, z, aC, A, aD, aE, aF, aG, aH, B, aI, aJ, aK, aL, aM int32
	var C, aN, e, aO, aP, D, aQ, aR, E, aS, F, h, aT, aU, n, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, o, a3, a4, a5, a6, a7, a8, a9, ba int32
	var G, bb, bc, H, bd, I, be, bf, bg, bh, bi, J, bj, bk, bl, bm int32
	var bn, K, bo, f, bp, bq, L, br, bs, bt, N, O, bu, P, p, q int32
	var r, bv, bw, bx, by, bz, bA, s, bB, bC, bD int32
	var Q int64
	i = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	c = l0
	u = i
	v = i
	t = i
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	g = i
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
	k = u
	d = v
i:
	ak = m.G1
	x = 0
	if base.B2i32(ak == x)|base.B2i32(g == x) != 0 {
		goto j
	}
	e = k
k:
	aO = m.G1
	aP = m.G1
	if aP != 0 {
		goto l
	}
	D = base.B2i32(e&1 == 0)
m:
	if aO|D != 0 {
		goto n
	}
	h = e >> 1
o:
	aT = m.G1
	if aT == 0 {
		goto p
	}
	n = c
q:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	f = n
s:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto t
	}
	L = base.B2i32(f&1 == 0)
u:
	if bp|L != 0 {
		goto v
	}
	O = f >> 1
w:
	bu = m.G1
	if bu == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = W
	u = Z
	v = X
	t = Y
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = r
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(s))) = p
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	m.StepsLeft = b
	return 0
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	g = ag
	goto g
h:
	ai = m.G0
	w = ai - 16
	m.G0 = w
	aj = *(*int32)(unsafe.Add(a, uint32(c+12)))
	k = aj
	d = w
	goto i
j:
	al = m.G1
	if al == 2 {
		goto y
	}
	l = k
z:
	as = m.G1
	at = m.G1
	if at == 2 {
		goto A
	}
	y = 0
B:
	if base.B2i32(as == 0)|base.B2i32(y == 0) != 0 {
		goto C
	}
	z = l
D:
	aC = m.G1
	if aC == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aN = m.G1
	if aN == 1 {
		p = c
		q = k
		r = 0
		goto a
	}
	e = C
	goto k
y:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	l = ar
	goto z
F:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	B = 4
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + B
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = l
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + B
	C = 0
	goto b
A:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	y = az
	goto B
C:
	m.StepsLeft = b - 1
	aA = Fn5981(m, l, 2919)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto F
	}
	z = aA
	goto D
E:
	A = 1
	C = z<<(uint(A)%32) | A
	goto b
l:
	D = t
	goto m
n:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
	F = e
H:
	h = F
	goto o
G:
	m.StepsLeft = b - 1
	aR = Fn7454(m, e)
	a = m.M
	b = m.StepsLeft
	E = 1
	aS = m.G1
	if aS == E {
		p = c
		q = e
		r = E
		goto a
	}
	F = aR
	goto H
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	aU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	n = aU
	goto q
r:
	aW = m.G1
	if aW == 2 {
		goto I
	}
	o = n
J:
	a3 = m.G1
	a4 = m.G1
	if a4 == 2 {
		goto K
	}
	G = 0
L:
	if base.B2i32(a3 == 0)|base.B2i32(G == 0) != 0 {
		goto M
	}
	H = o
N:
	bd = m.G1
	if bd == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bo = m.G1
	if bo == 1 {
		p = n
		q = h
		r = 2
		goto a
	}
	f = K
	goto s
I:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	o = a2
	goto J
P:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + J
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = o
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + J
	K = 0
	goto c
K:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	G = ba
	goto L
M:
	m.StepsLeft = b - 1
	bb = Fn5981(m, o, 2919)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto P
	}
	H = bb
	goto N
O:
	I = 1
	K = H<<(uint(I)%32) | I
	goto c
t:
	L = h
	goto u
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	N = f
R:
	O = N
	goto w
Q:
	m.StepsLeft = b - 1
	bs = Fn7454(m, f)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		p = f
		q = h
		r = 3
		goto a
	}
	N = bs
	goto R
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	P = 8
	m.StepsLeft = b - 1
	Q = Fn8561(m, 28511368, d+P, P)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 16
	m.StepsLeft = b
	return base.I32_wrap_i64(int64(uint64(Q)>>32) ^ Q)
}
func Fn4695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = Fn4041(m, S, e)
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
	aR = *(*int32)(unsafe.Add(a, _consts[45]))
	if aR <= V {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(V<<4)+uint32(_consts[46])))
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
	I = Fn12728(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	ba = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ba
	bb = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(bb)
	r = c + 4
	f = c
	J = I
	goto Q
R:
	m.StepsLeft = b - 1
	bd = Fn9528(m, r)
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
	bh = Fn9502(m, 28512176, s, L)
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
	Fn4028(m, z, e, t)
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
	bM = Fn12728(m, k)
	a = m.M
	b = m.StepsLeft
	O = bM
	goto ad
ae:
	m.StepsLeft = b - 1
	bO = Fn9713(m, k, O)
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
	b2 = Fn6037(m, A, P, u)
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
func Fn4764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a3 = 2353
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
	bC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aD = bB
	aE = bF
	aF = bC
	aa = bE
	y = bD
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
	bP = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	bQ = Fn5802(m, 24)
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
	bT = Fn5649(m, o, 8199, 24)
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
	m.StepsLeft = b - 1
	aJ = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aJ
	D = aJ
	goto R
S:
	m.StepsLeft = b - 1
	bY = Fn5648(m, D, C, 7, 24)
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
	b2 = Fn5746(m, 0, 4)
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
	cy = Fn5649(m, aS, 20506, 16)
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
	m.StepsLeft = b - 1
	aW = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aW
	cO = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	m.StepsLeft = b - 1
	cP = Fn10832(m, cO)
	a = m.M
	b = m.StepsLeft
	m.G0 = am + aV
	H = base.B2i32(base.B2i32(cP != 0) == 0)
	goto t
u:
	if H == 0 {
		ar = H
		N = 2351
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
	dc = Fn10876(m, s, ao, a1)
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
	N = 2352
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
	dR = Fn8097(m, Q, au, a7, -1)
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
	a8 = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = a8
	aA = v + 8
	aB = a8
	goto aJ
aK:
	m.StepsLeft = b - 1
	dV = Fn11092(m, 5056, aA, az, aB)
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
func Fn4769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bz, bA, bB, bC, bD, A, bE, bF, bG, bH, aE, W, c, B, bI, bJ int32
	var bK, bL, bM, bN, bO, g, bP, n, bQ, bR, aF, X, bS, bT, bU, bV int32
	var bW, C, bX, bY, bZ, b0, f, D, aG, Y, b1, b2, b3, b4, b5, b6 int32
	var b7, Z, b8, b9, E, ca, aH, cb, cc, d, cd, aa, ce, cf, aI, cg int32
	var ch, aJ, ci, aK, aL, aM, cj, ck, cl, cm, cn, co, F, cp, cq, cr int32
	var ab, cs, h, ct, aN, ac, cu, i, cv, cw, cx, cy, cz, G, cA, cB int32
	var cC, cD, ad, aO, aP, aQ, cE, cF, cG, cH, cI, cJ, cK, ae, cL, cM int32
	var aR, H, af, cN, aS, aT, aU, j, k, aV, ag, I, aW, cO, aX, cP int32
	var ah, aY, J, o, ai, aj, p, q, ak, al, cQ, aZ, a0, cR, cS, K int32
	var a1, cT, am, cU, L, N, cV, cW, a2, cX, a3, a4, a5, cY, cZ, c0 int32
	var c1, c2, c3, O, c4, c5, c6, a6, a7, c7, an, c8, a8, ao, c9, da int32
	var r, db, dc, dd, ap, de, P, Q, df, e, dg, dh, di, dj, dk, s int32
	var dl, dm, dn, do, dp, aq, ar, a9, ba, bb, dq, dr, ds, dt, du, dv int32
	var dw, as, dx, dy, bc, at, au, dz, bd, be, bf, bg, l, av, aw, ax int32
	var bh, dA, bi, dB, ay, bj, R, az, aA, t, aB, dC, bk, bl, dD, dE int32
	var S, dF, u, dG, bm, dH, bn, dI, bo, bp, dJ, dK, dL, dM, dN, dO int32
	var v, dP, dQ, dR, bq, dS, br, T, w, dT, dU, bs, bt, dV, dW, dX int32
	var dY, dZ, d0, bu, d1, d2, aC, U, d3, d4, d5, d6, d7, d8, d9, aD int32
	var ea, bv, eb, ec, ed, bw, ee, ef, bx, eg, eh, ei, ej, ek, el, by int32
	var em, en, eo, ep, eq, er, x, y, z, es, et, eu, ev, ew, ex, V int32
	var ey, ez, eA int32
	bz = m.G1
	if bz == 2 {
		goto n
	}
	aE = l0
	W = l1
	c = l2
	B = l3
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
	ac = c
y:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	an = ac
A:
	c8 = m.G1
	if c8 == 0 {
		T = h
		w = an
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
		T = r
		w = ap
		goto f
	}
	P = r
	Q = ap
g:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	br = Q
H:
	T = P
	w = br
f:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto I
	}
	bs = base.B2i32(w&-3 == 0)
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
	A = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	bF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aE = bE
	W = bF
	c = bG
	B = bH
	goto o
a:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = z
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(V))) = x
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = B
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
		P = n
		Q = c
		goto g
	case 1:
		a8 = n
		ao = c
		goto B
	default:
	}
	goto u
v:
	X = 0
	bS = m.G1
	if bS == 2 {
		goto P
	}
	f = c
	D = B
	aG = X
	Y = X
Q:
	b1 = m.G1
	if b1 == 2 {
		goto R
	}
	Z = X
S:
	b8 = m.G1
	if b8 == 0 {
		goto T
	}
	E = aG
U:
	ca = m.G1
	aH = 0
	if base.B2i32(ca == aH)|base.B2i32(Z == aH) != 0 {
		goto V
	}
	d = E
W:
	cd = m.G1
	if cd != 0 {
		goto X
	}
	aa = base.B2i32(f <= 0)
Y:
	ce = m.G1
	if ce == 0 {
		goto Z
	}
aa:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(Z == 1) != 0 {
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
		x = n
		y = c
		z = 0
		goto a
	}
	h = ab
	goto w
P:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	bY = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f = bX
	D = b0
	aG = bY
	Y = bZ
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
	F = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aL
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	ab = 0
	goto e
R:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	Z = b7
	goto S
T:
	b9 = *(*int32)(unsafe.Add(a, _consts[30]))
	E = b9
	goto U
V:
	m.StepsLeft = b - 1
	cb = Fn4011(m, E, f)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		aK = E
		aL = Y
		aM = 0
		goto h
	}
	d = cb
	goto W
X:
	aa = Y
	goto Y
Z:
	if aa != 0 {
		goto d
	}
	if D == 0 {
		goto d
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4015(m, d, 0, f, D, d)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cg = m.G1
	if cg == aI {
		aK = d
		aL = aa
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
	ab = d
	goto e
ae:
	ab = d
	goto e
x:
	aN = base.B2i32(c < 2)
	if c < 2 {
		P = h
		Q = aN
		goto g
	}
	ac = aN
	goto y
z:
	i = 0
	cv = m.G1
	if cv == 2 {
		goto af
	}
	ad = h
	aO = i
	aP = i
	aQ = i
ag:
	cE = m.G1
	if cE == 2 {
		goto ah
	}
	ae = i
ai:
	cL = m.G1
	if cL == 0 {
		goto aj
	}
	j = ad
	k = aO
	aV = i
	ag = aP
	I = aQ
	aW = i
ak:
	cO = m.G1
	if cO == 0 {
		goto al
	}
	ak = j
	al = k
am:
	cQ = m.G1
	aZ = 0
	if base.B2i32(cQ == aZ)|base.B2i32(ae == aZ) != 0 {
		goto an
	}
ao:
	cS = m.G1
	if cS == 0 {
		goto ap
	}
	K = ak
	a1 = al
aq:
	cT = m.G1
	if cT != 0 {
		goto ar
	}
	am = I + 12
as:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(ae == 1) != 0 {
		goto at
	}
	a2 = K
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
		x = h
		y = ac
		z = a7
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
	G = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(G)))
	cB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ad = cA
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
	O = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(O))) = a3
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ag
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
	ae = cK
	goto ai
aj:
	cM = m.G0
	aR = 16
	H = cM - aR
	m.G0 = H
	af = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ad
	cN = *(*int32)(unsafe.Add(a, uint32(af+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(cN+aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = aT & 2147418113
	j = aS
	k = aU
	aV = base.B2i32(aU == 858980353)
	ag = af
	I = H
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
	J = j
	o = k
ax:
	if o == 858980353 {
		p = J
		q = o
		goto b
	}
	ai = base.B2i32(o == 1145307137)
	if o == 1145307137 {
		p = J
		q = ai
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(J-4)))
	if aj != 0 {
		K = aj
		a1 = ai
		goto aq
	}
	p = aj
	q = ai
b:
	ak = p
	al = q
	goto am
aw:
	aX = j
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aX-4)))
	ah = cP & -4
	aY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aY&2 == 0 {
		aX = ah
		goto ay
	}
	J = ah
	o = aY & 2147418113
	goto ax
an:
	a0 = 0
	m.StepsLeft = b - 1
	Fn10872(m, 25235486, 2, a0)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		a3 = ak
		a4 = al
		a5 = a0
		goto j
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	am = a1
	goto as
at:
	L = 1
	N = 0
	m.StepsLeft = b - 1
	cV = Fn11083(m, ag, K, L, am, N, N, N, N, L)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == L {
		a3 = K
		a4 = am
		a5 = L
		goto j
	}
	a2 = cV
	goto au
av:
	m.G0 = I + 16
	a6 = a2
	goto i
C:
	da = *(*int32)(unsafe.Add(a, uint32(B)))
	r = da
	goto D
E:
	m.StepsLeft = b - 1
	dc = Fn11084(m, r)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		x = r
		y = ao
		z = 2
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
	S = aB
aK:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(as == 1) != 0 {
		goto aL
	}
	bn = S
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
		x = P
		y = Q
		z = 3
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
	v = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = av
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
	au = *(*int32)(unsafe.Add(a, _consts[42]))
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
	R = l
	az = aw
aP:
	if az == 858980353 {
		t = R
		goto c
	}
	if az == 1145307137 {
		t = R
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(R-4)))
	if aA != 0 {
		S = aA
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
	R = ay
	az = bj & 2147418113
	goto aP
aH:
	bl = 0
	m.StepsLeft = b - 1
	Fn10872(m, 25235486, 2, bl)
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
	u = 0
	m.StepsLeft = b - 1
	dG = Fn11083(m, av, S, aq, ar, u, u, u, u, u)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dH = m.G1
	if dH == bm {
		bo = S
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
	bs = w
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
	aC = T
	U = W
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
		x = T
		y = w
		z = 4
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
	U = d2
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
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = U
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
	Fn4840(m, U, aC)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		bx = 0
		goto m
	}
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(U+12))) = 1
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn11185(m)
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
func Fn4771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bt = *(*int32)(unsafe.Add(a, _consts[30]))
	D = bt
	goto N
O:
	m.StepsLeft = b - 1
	bv = Fn4011(m, D, g)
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
	Fn4015(m, c, 0, g, C, c)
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
	bQ = Fn4837(m, r, h)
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
	ce = Fn4241(m, i)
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
	Fn5653(m, F, j)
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
	aG = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aG
	U = aG
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn11186(m, U, 2)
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
	dM = Fn7489(m, v)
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
	dR = Fn4241(m, -1)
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
	dU = Fn7489(m, H)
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
	Fn5653(m, e, Z)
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
func Fn4780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bs, bt, bu, bv, bw, B, bx, by, bz, bA, aD, f, c, C, bB, bC int32
	var bD, bE, bF, bG, bH, h, bI, o, bJ, bK, aE, X, bL, bM, bN, bO int32
	var bP, D, bQ, bR, bS, bT, g, E, aF, Y, bU, bV, bW, bX, bY, bZ int32
	var b0, Z, b1, b2, F, b3, aG, b4, b5, d, b6, aa, b7, b8, aH, b9 int32
	var ca, aI, cb, aJ, aK, aL, cc, cd, ce, cf, cg, ch, G, ci, cj, ck int32
	var ab, cl, i, cm, aM, ac, cn, j, co, cp, cq, cr, cs, H, ct, cu int32
	var cv, cw, ad, aN, aO, aP, cx, cy, cz, cA, cB, cC, cD, ae, cE, cF int32
	var aQ, I, af, cG, aR, aS, aT, k, l, aU, ag, J, aV, cH, aW, cI int32
	var ah, aX, K, p, ai, aj, q, r, ak, al, cJ, aY, aZ, cK, cL, L int32
	var a0, cM, am, cN, N, O, cO, cP, a1, cQ, a2, a3, a4, cR, cS, cT int32
	var cU, cV, cW, P, cX, cY, cZ, a5, a6, c0, an, c1, a7, ao, c2, c3 int32
	var s, c4, c5, c6, ap, c7, Q, R, c8, e, c9, da, db, dc, dd, t int32
	var de, df, dg, dh, di, aq, ar, a8, a9, ba, dj, dk, dl, dm, dn, do int32
	var dp, as, dq, dr, bb, at, au, ds, bc, bd, be, bf, n, av, aw, ax int32
	var bg, dt, bh, du, ay, bi, S, az, aA, u, aB, dv, bj, bk, dw, dx int32
	var T, dy, v, dz, bl, dA, bm, dB, bn, bo, dC, dD, dE, dF, dG, dH int32
	var w, dI, dJ, dK, bp, dL, bq, U, V, dM, br, dN, aC, dO, dP, dQ int32
	var dR, x, y, z, A, dS, dT, dU, dV, dW, dX, W, dY, dZ, d0 int32
	_ = dP
	bs = m.G1
	if bs == 2 {
		goto m
	}
	aD = l0
	f = l1
	c = l2
	C = l3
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
	ac = c
x:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	an = ac
z:
	c1 = m.G1
	if c1 == 0 {
		U = i
		V = an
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
		U = s
		V = ap
		goto f
	}
	Q = s
	R = ap
g:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
	bq = R
G:
	U = Q
	V = bq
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
	B = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	by = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aD = bx
	f = by
	c = bz
	C = bA
	goto n
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = A
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(W))) = x
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = C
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
		Q = o
		R = c
		goto g
	case 1:
		a7 = o
		ao = c
		goto A
	default:
	}
	goto t
u:
	X = 0
	bL = m.G1
	if bL == 2 {
		goto M
	}
	g = c
	E = C
	aF = X
	Y = X
N:
	bU = m.G1
	if bU == 2 {
		goto O
	}
	Z = X
P:
	b1 = m.G1
	if b1 == 0 {
		goto Q
	}
	F = aF
R:
	b3 = m.G1
	aG = 0
	if base.B2i32(b3 == aG)|base.B2i32(Z == aG) != 0 {
		goto S
	}
	d = F
T:
	b6 = m.G1
	if b6 != 0 {
		goto U
	}
	aa = base.B2i32(g <= 0)
V:
	b7 = m.G1
	if b7 == 0 {
		goto W
	}
X:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(Z == 1) != 0 {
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
		x = o
		y = f
		z = c
		A = 0
		goto a
	}
	i = ab
	goto v
M:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	bR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g = bQ
	E = bT
	aF = bR
	Y = bS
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
	G = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aK
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 16
	ab = 0
	goto e
O:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	Z = b0
	goto P
Q:
	b2 = *(*int32)(unsafe.Add(a, _consts[30]))
	F = b2
	goto R
S:
	m.StepsLeft = b - 1
	b4 = Fn4011(m, F, g)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aJ = F
		aK = Y
		aL = 0
		goto h
	}
	d = b4
	goto T
U:
	aa = Y
	goto V
W:
	if aa != 0 {
		goto d
	}
	if E == 0 {
		goto d
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4015(m, d, 0, g, E, d)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b9 = m.G1
	if b9 == aH {
		aJ = d
		aK = aa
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
	ab = d
	goto e
ab:
	ab = d
	goto e
w:
	aM = base.B2i32(c < 2)
	if c < 2 {
		Q = i
		R = aM
		goto g
	}
	ac = aM
	goto x
y:
	j = 0
	co = m.G1
	if co == 2 {
		goto ac
	}
	ad = i
	aN = j
	aO = j
	aP = j
ad:
	cx = m.G1
	if cx == 2 {
		goto ae
	}
	ae = j
af:
	cE = m.G1
	if cE == 0 {
		goto ag
	}
	k = ad
	l = aN
	aU = j
	ag = aO
	J = aP
	aV = j
ah:
	cH = m.G1
	if cH == 0 {
		goto ai
	}
	ak = k
	al = l
aj:
	cJ = m.G1
	aY = 0
	if base.B2i32(cJ == aY)|base.B2i32(ae == aY) != 0 {
		goto ak
	}
al:
	cL = m.G1
	if cL == 0 {
		goto am
	}
	L = ak
	a0 = al
an:
	cM = m.G1
	if cM != 0 {
		goto ao
	}
	am = J + 12
ap:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(ae == 1) != 0 {
		goto aq
	}
	a1 = L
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
		x = i
		y = f
		z = ac
		A = a6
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
	H = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	cu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ad = ct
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
	P = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(P))) = a2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ag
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
	ae = cD
	goto af
ag:
	cF = m.G0
	aQ = 16
	I = cF - aQ
	m.G0 = I
	af = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ad
	cG = *(*int32)(unsafe.Add(a, uint32(af+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(cG+aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = aS & 2147418113
	k = aR
	l = aT
	aU = base.B2i32(aT == 858980353)
	ag = af
	J = I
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
	K = k
	p = l
au:
	if p == 858980353 {
		q = K
		r = p
		goto b
	}
	ai = base.B2i32(p == 1145307137)
	if p == 1145307137 {
		q = K
		r = ai
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(K-4)))
	if aj != 0 {
		L = aj
		a0 = ai
		goto an
	}
	q = aj
	r = ai
b:
	ak = q
	al = r
	goto aj
at:
	aW = k
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aW-4)))
	ah = cI & -4
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aX&2 == 0 {
		aW = ah
		goto av
	}
	K = ah
	p = aX & 2147418113
	goto au
ak:
	aZ = 0
	m.StepsLeft = b - 1
	Fn10872(m, 25235486, 2, aZ)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		a2 = ak
		a3 = al
		a4 = aZ
		goto j
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	am = a0
	goto ap
aq:
	N = 1
	O = 0
	m.StepsLeft = b - 1
	cO = Fn11083(m, ag, L, N, am, O, O, O, O, N)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == N {
		a2 = L
		a3 = am
		a4 = N
		goto j
	}
	a1 = cO
	goto ar
as:
	m.G0 = J + 16
	a5 = a1
	goto i
B:
	c3 = *(*int32)(unsafe.Add(a, uint32(C)))
	s = c3
	goto C
D:
	m.StepsLeft = b - 1
	c5 = Fn11084(m, s)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		x = s
		y = f
		z = ao
		A = 2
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
	T = aB
aH:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(as == 1) != 0 {
		goto aI
	}
	bm = T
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
		x = Q
		y = f
		z = R
		A = 3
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
	w = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = av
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
	au = *(*int32)(unsafe.Add(a, _consts[42]))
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
	S = n
	az = aw
aM:
	if az == 858980353 {
		u = S
		goto c
	}
	if az == 1145307137 {
		u = S
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(S-4)))
	if aA != 0 {
		T = aA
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
	S = ay
	az = bi & 2147418113
	goto aM
aE:
	bk = 0
	m.StepsLeft = b - 1
	Fn10872(m, 25235486, 2, bk)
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
	v = 0
	m.StepsLeft = b - 1
	dz = Fn11083(m, av, T, aq, ar, v, v, v, v, v)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dA = m.G1
	if dA == bl {
		bn = T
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
	if V&-3 != 0 {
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
	dP = Fn4031(m, aC, U)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		x = U
		y = aC
		z = V
		A = 4
		goto a
	}
	goto K
L:
	m.StepsLeft = b
	return 2
}
func Fn4808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, aU, aV, aW, aX, aY, g, aZ, a0, a1, a2, a3, a4, ag, k, p int32
	var q, K, r, a5, a6, a7, a8, a9, ba, bb, l, bc, bd, ah, h, be int32
	var ai, s, bf, bg, bh, bi, bj, aj, bk, bl, ak, al, bm, bn, bo, bp int32
	var bq, br, bs, am, bt, bu, L, an, ao, bv, ap, n, N, aq, bw, bx int32
	var by, ar, bz, bA, bB, bC, bD, bE, bF, bG, bH, as, bI, bJ, bK, at int32
	var bL, O, bM, t, bN, P, bO, bP, bQ, bR, bS, Q, bT, bU, bV, o int32
	var au, av, bW, bX, bY, bZ, b0, b1, b2, u, b3, b4, aw, v, i, b5 int32
	var ax, ay, az, aA, aB, R, w, b6, aC, b7, b8, S, b9, c, aD, ca int32
	var x, cb, aE, aF, aG, T, cc, cd, aH, ce, U, cf, e, y, cg, V int32
	var ch, ci, cj, aI, z, ck, W, X, Y, cl, cm, cn, co, cp, cq, Z int32
	var cr, cs, ct, aJ, aK, cu, A, cv, B, cw, cx, cy, aa, cz, cA, cB int32
	var cC, cD, C, cE, cF, cG, cH, f, D, aL, ab, cI, cJ, cK, cL, cM int32
	var cN, cO, ac, cP, cQ, E, cR, aM, cS, cT, d, cU, ad, cV, cW, aN int32
	var cX, cY, aO, cZ, aP, aQ, aR, c0, c1, c2, c3, c4, c5, F, c6, c7 int32
	var c8, ae, c9, aS, G, da, db, dc, dd, aT, de, H, I, J, df, dg int32
	var dh, di, dj, dk, j, dl, dm, dn int32
	af = 0
	aU = m.G1
	if aU == 2 {
		goto l
	}
	ag = l0
	k = l1
	p = l2
	q = l3
	K = l4
	r = af
m:
	a5 = m.G1
	if a5 == 2 {
		goto n
	}
	l = af
o:
	bc = m.G1
	if bc == 0 {
		goto p
	}
	h = ag
q:
	be = m.G1
	ai = 0
	if base.B2i32(be == ai)|base.B2i32(l == ai) != 0 {
		goto r
	}
	O = K
s:
	bM = m.G1
	if bM != 0 {
		goto t
	}
	t = O + 12
u:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
	A = r
w:
	cv = m.G1
	if cv == 0 {
		goto x
	}
	B = t
y:
	cw = m.G1
	if cw == 0 {
		goto z
	}
A:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
	aS = B
C:
	G = aS
g:
	da = m.G1
	if da == 0 {
		goto D
	}
E:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(l == 3) != 0 {
		goto F
	}
	aT = k
G:
	de = m.G1
	if de == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 24
	aY = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = aZ
	k = a4
	p = a0
	q = a1
	K = a2
	r = a3
	goto m
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = J
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = I
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 24
	m.StepsLeft = b
	return 0
n:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	l = bb
	goto o
p:
	bd = m.G0
	ah = bd - 16
	m.G0 = ah
	h = ah
	goto q
r:
	s = 0
	bf = m.G1
	if bf == 2 {
		goto I
	}
	ak = s
	al = s
J:
	bm = m.G1
	if bm == 2 {
		goto K
	}
	am = s
L:
	bt = m.G1
	if bt == 0 {
		goto M
	}
	n = ak
	N = al
	aq = s
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
P:
	by = m.G1
	ar = 0
	if base.B2i32(by == ar)|base.B2i32(am == ar) != 0 {
		goto Q
	}
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
T:
	bB = m.G1
	if bB == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bL = m.G1
	if bL == 1 {
		H = K
		I = r
		J = 0
		goto a
	}
	O = at
	goto s
I:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 8
	bj = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	bl = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = bl
	al = bk
	goto J
V:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(as))) = N
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = n
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	at = 0
	goto h
K:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	am = bs
	goto L
M:
	bu = m.G0
	L = bu - 16
	m.G0 = L
	an = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = an
	ao = 8
	bv = *(*int32)(unsafe.Add(a, uint32(an+ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(bv+ao)))
	n = ap
	N = L
	aq = base.B2i32(ap == 0)
	goto N
O:
	if aq != 0 {
		goto i
	}
	if n&3 != 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if bx&127007 == 16410 {
		goto T
	}
i:
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5119(m, 25299409, 3025, 25298375, 25361173)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto V
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.G0 = N + 16
	at = n
	goto h
t:
	t = O
	goto u
v:
	P = 0
	bO = m.G1
	if bO == 2 {
		goto W
	}
	o = k
	au = P
	av = P
X:
	bW = m.G1
	if bW == 2 {
		goto Y
	}
	u = P
Z:
	b3 = m.G1
	if b3 == 0 {
		goto aa
	}
	v = au
	i = av
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	R = o
	w = v
ad:
	b6 = m.G1
	aC = 0
	if base.B2i32(b6 == aC)|base.B2i32(u == aC) != 0 {
		goto ae
	}
	S = R
af:
	b9 = m.G1
	if b9 == 0 {
		z = S
		goto b
	}
	c = S
	aD = w
ag:
	ca = m.G1
	if ca != 0 {
		goto ah
	}
	x = base.B2i32(c == 0)
ai:
	cb = m.G1
	if cb == 0 {
		goto aj
	}
	T = x
ak:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(u == 1) != 0 {
		goto al
	}
	U = c
am:
	cf = m.G1
	if cf == 0 {
		z = U
		goto b
	}
	e = U
	y = T
c:
	cg = m.G1
	if cg == 0 {
		goto an
	}
	V = y
ao:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(u == 2) != 0 {
		goto ap
	}
	aI = e
aq:
	z = aI
b:
	ck = m.G1
	if ck == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aK = 1
	cu = m.G1
	if cu == aK {
		H = t
		I = r
		J = aK
		goto a
	}
	A = aJ
	goto w
W:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 12
	bS = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	bU = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	o = bT
	au = bV
	av = bU
	goto X
d:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = Y
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = i
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 12
	aJ = 0
	goto j
Y:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	u = b2
	goto Z
aa:
	b4 = m.G0
	aw = b4 - 16
	m.G0 = aw
	v = base.B2i32(o&1 == 0)
	i = aw
	goto ab
ac:
	if v != 0 {
		c = o
		aD = v
		goto ag
	}
	ax = 1
	ay = o >> (uint(ax) % 32)
	az = ay + ax
	aA = base.B2i32(ay == 1073741823)
	if aA != 0 {
		R = aA
		w = az
		goto ad
	}
	aB = 1
	z = az<<(uint(aB)%32) | aB
	goto b
ae:
	m.StepsLeft = b - 1
	b7 = Fn4242(m, w)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		W = R
		X = w
		Y = 0
		goto d
	}
	S = b7
	goto af
ah:
	x = aD
	goto ai
aj:
	if x != 0 {
		e = c
		y = x
		goto c
	}
	aE = c & 2
	if aE != 0 {
		e = c
		y = aE
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = base.B2i32(aF&31 != 10)
	if aF&31 != 10 {
		e = c
		y = aG
		goto c
	}
	T = aG
	goto ak
al:
	m.StepsLeft = b - 1
	cd = Fn4295(m, c, 3)
	a = m.M
	b = m.StepsLeft
	aH = 1
	ce = m.G1
	if ce == aH {
		W = c
		X = T
		Y = aH
		goto d
	}
	U = cd
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 43
	V = i + 8
	goto ao
ap:
	m.StepsLeft = b - 1
	ci = Fn10260(m, 3592, 3, e, V)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		W = e
		X = V
		Y = 2
		goto d
	}
	aI = ci
	goto aq
ar:
	m.G0 = i + 16
	aJ = z
	goto j
x:
	*(*int32)(unsafe.Add(a, uint32(t))) = A
	B = 2
	goto y
z:
	switch p {
	case 0:
		G = B
		goto g
	case 1:
		goto as
	default:
	}
	goto A
as:
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	G = cx
	goto g
B:
	aa = 0
	cz = m.G1
	if cz == 2 {
		goto at
	}
	f = p
	D = q
	aL = aa
	ab = aa
au:
	cI = m.G1
	if cI == 2 {
		goto av
	}
	ac = aa
aw:
	cP = m.G1
	if cP == 0 {
		goto ax
	}
	E = aL
ay:
	cR = m.G1
	aM = 0
	if base.B2i32(cR == aM)|base.B2i32(ac == aM) != 0 {
		goto az
	}
	d = E
aA:
	cU = m.G1
	if cU != 0 {
		goto aB
	}
	ad = base.B2i32(f <= 0)
aC:
	cV = m.G1
	if cV == 0 {
		goto aD
	}
aE:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(ac == 1) != 0 {
		goto aF
	}
aG:
	cY = m.G1
	if cY == 0 {
		goto aH
	}
e:
	cZ = m.G1
	if cZ == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c9 = m.G1
	if c9 == 1 {
		H = B
		I = A
		J = 2
		goto a
	}
	aS = ae
	goto C
at:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 16
	cD = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	cF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f = cE
	D = cH
	aL = cF
	ab = cG
	goto au
k:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aR
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aQ
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 16
	ae = 0
	goto f
av:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	ac = cO
	goto aw
ax:
	cQ = *(*int32)(unsafe.Add(a, _consts[30]))
	E = cQ
	goto ay
az:
	m.StepsLeft = b - 1
	cS = Fn4011(m, E, f)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		aP = E
		aQ = ab
		aR = 0
		goto k
	}
	d = cS
	goto aA
aB:
	ad = ab
	goto aC
aD:
	if ad != 0 {
		goto e
	}
	if D == 0 {
		goto e
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4015(m, d, 0, f, D, d)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cX = m.G1
	if cX == aN {
		aP = d
		aQ = ad
		aR = aN
		goto k
	}
	goto aG
aH:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if aO&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO&-4161537 | f<<15
	ae = d
	goto f
aI:
	ae = d
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	goto E
F:
	m.StepsLeft = b - 1
	dc = Fn11086(m, 2, h)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		H = G
		I = A
		J = 3
		goto a
	}
	aT = dc
	goto G
H:
	m.G0 = h + 16
	m.StepsLeft = b
	return aT
}
func Fn4835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aV = *(*int32)(unsafe.Add(a, _consts[30]))
	q = aV
	goto H
I:
	m.StepsLeft = b - 1
	aX = Fn4011(m, q, e)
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
	Fn4015(m, c, 0, e, p, c)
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
	bz = Fn10918(m, v, C, D, E, ac)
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
	bS = Fn4031(m, H, I)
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
func Fn4868(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, y, z, A, B, C, k, D, E, e, g, F, G, H, I, J int32
	var K, L, h, N, l, n, O, P, b, Q, R, o, S, T, f, p int32
	var q, d, i, r, U, s, V, W, t, u, v, X, Y, Z, aa, ab int32
	var ac, w, ad, ae, af int32
	var x int64
	j = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	e = l0
	g = j
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	h = j
e:
	N = m.G1
	l = 0
	if base.B2i32(N == l)|base.B2i32(h == l) != 0 {
		goto f
	}
	b = g
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
	r = e
i:
	U = m.G1
	if base.B2i32(U == 0)|base.B2i32(h == 1) != 0 {
		goto j
	}
k:
	W = m.G1
	if W == 0 {
		goto l
	}
	m.StepsLeft = c
	return
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 8
	C = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = D
	g = E
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = v
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(w))) = t
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 8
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
	h = L
	goto e
f:
	n = 1
	m.StepsLeft = c - 1
	O = Fn5661(m, n, 262448)
	a = m.M
	c = m.StepsLeft
	P = m.G1
	if P == n {
		t = e
		u = g
		v = 0
		goto a
	}
	b = O
	goto g
h:
	R = *(*int32)(unsafe.Add(a, uint32(e+12)))
	o = R + 280
	x = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))))
	T = S&228 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = b + 262396
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b + 196860
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = f
	*(*int32)(unsafe.Add(a, uint32(e+240))) = b
	p = b + 48
	*(*int32)(unsafe.Add(a, uint32(e+24))) = p
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = uint8(q)
	m.StepsLeft = c - 1
	d = Fn12746(m, q, 12)
	a = m.M
	c = m.StepsLeft
	if d == 0 {
		r = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 0
	i = *(*int32)(unsafe.Add(a, _consts[55]))
	if i != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[55])) = d
	*(*int32)(unsafe.Add(a, uint32(d+8))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = d
	m.StepsLeft = c
	return
m:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = d
	goto n
j:
	m.StepsLeft = c - 1
	Fn5634(m)
	a = m.M
	c = m.StepsLeft
	s = 1
	V = m.G1
	if V == s {
		t = r
		u = b
		v = s
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4876(m *base.Module, l0 int32) int32 {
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
	if o == 27751316 {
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
	Fn5123(m, g, 27751316)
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
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[47]))))
	m.StepsLeft = b
	return af << 28 >> 31 & 6
B:
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	l = ae
	goto C
r:
	m.StepsLeft = b - 1
	Fn5124(m, c, 25220444)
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
	ak = *(*int32)(unsafe.Add(a, _consts[57]))
	p = ak
	goto w
x:
	m.StepsLeft = b - 1
	Fn5083(m, p, 25220353, 0)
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
func Fn4962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aZ = Fn10987(m, o, D, X)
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
	bd = *(*int32)(unsafe.Add(a, _consts[58]))
	be = m.G0
	ab = 16
	E = be - ab
	m.G0 = E
	m.StepsLeft = b - 1
	ac = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ac
	bf = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	m.StepsLeft = b - 1
	bg = Fn10831(m, bf)
	a = m.M
	b = m.StepsLeft
	m.G0 = E + ab
	bh = *(*int32)(unsafe.Add(a, _consts[59]))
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
	q = 27751408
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
	m.StepsLeft = b - 1
	ag = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ag
	bC = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+328)))
	J = bE
	K = I
	goto L
M:
	m.StepsLeft = b - 1
	bG = Fn5660(m, J, G, H, q)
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
	bX = Fn4919(m, c, g, h, am, am, 2478, an, i)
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
	b0 = *(*int32)(unsafe.Add(a, _consts[60]))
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
	Fn10709(m, s)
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
	ck = Fn10713(m, s, Q, R)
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
func Fn5072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if o == 27751704 {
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
	Fn5123(m, h, 27751704)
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
	aR = Fn8105(m, s, A, B, C, T)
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
	Fn5124(m, j, 25166915)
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
func Fn5131(m *base.Module, l0 int32, l1 int32) int32 {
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
	aH = *(*int32)(unsafe.Add(a, _consts[61]))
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
	a1 = Fn10900(m, p, x, y, z, 10, U)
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
	bz = Fn10900(m, s, B, C, D, 10, E)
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
	b9 = Fn7672(m, d, 5, 25250815, 3377)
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
func Fn5178(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aU, aV, aW, aX, aY, H, aZ, a0, a1, f, ae, I, a2, a3, a4 int32
	var a5, a6, a7, a8, c, a9, ba, q, bb, af, bc, bd, be, bf, bg, ag int32
	var bh, bi, r, J, bj, bk, bl, bm, bn, bo, bp, bq, ah, br, bs, ai int32
	var bt, bu, bv, bw, bx, by, bz, aj, bA, bB, bC, ak, bD, s, bE, t int32
	var bF, bG, u, bH, bI, bJ, bK, bL, bM, al, bN, bO, v, K, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, am, bX, bY, an, bZ, b0, b1, b2, b3, b4 int32
	var b5, ao, b6, b7, b8, ap, aq, b9, d, ca, cb, g, ar, cc, cd, ce int32
	var cf, cg, ch, ci, cj, w, ck, cl, cm, cn, co, cp, cq, L, cr, as int32
	var cs, ct, x, cu, cv, at, cw, au, cx, av, aw, cy, cz, cA, cB, cC int32
	var ax, cD, cE, cF, cG, cH, ay, cI, h, cJ, az, aA, N, O, cK, e int32
	var cL, cM, cN, cO, cP, i, cQ, cR, cS, cT, cU, aB, aC, aD, P, y int32
	var cV, cW, cX, cY, cZ, c0, c1, z, c2, c3, aE, c4, c5, j, A, B int32
	var c6, aF, c7, aG, c8, c9, Q, da, C, db, aH, D, dc, dd, aI, de int32
	var k, df, aJ, aK, R, S, dg, dh, di, aL, dj, aM, dk, T, U, V int32
	var W, dl, dm, dn, do, dp, dq, l, dr, ds, dt, aN, du, aO, E, aP int32
	var dv, dw, X, dx, dy, dz, dA, dB, dC, Y, dD, dE, dF, F, Z, aa int32
	var dG, dH, dI, dJ, dK, dL, dM, ab, dN, aQ, dO, dP, dQ, aR, dR, dS int32
	var aS, dT, dU, dV, dW, dX, dY, ac, dZ, d0, d1, d2, aT, d3, n, o int32
	var p, d4, d5, d6, d7, d8, d9, ad, ea, eb, ec int32
	_ = dQ
	G = 0
	aU = m.G1
	if aU == 2 {
		goto j
	}
	f = l0
	ae = G
	I = G
k:
	a2 = m.G1
	if a2 == 2 {
		goto l
	}
	c = G
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	q = ae
o:
	bb = m.G1
	af = 0
	if base.B2i32(bb == af)|base.B2i32(c == af) != 0 {
		goto p
	}
	s = q
q:
	bE = m.G1
	if bE != 0 {
		goto r
	}
	t = base.B2i32(s != 2)
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	u = s
u:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(c == 1) != 0 {
		goto v
	}
	d = u
w:
	ca = m.G1
	cb = m.G1
	if cb != 0 {
		goto x
	}
	g = base.B2i32(d == 2)
y:
	if g != 0 {
		goto z
	}
	ar = 1
A:
	if ar != 0 {
		goto B
	}
	N = d
	O = g
C:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(c == 3) != 0 {
		goto D
	}
	aO = N
E:
	E = aO
	aP = O
F:
	dv = m.G1
	if dv == 0 {
		goto G
	}
	X = aP
H:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(c == 4) != 0 {
		goto I
	}
J:
	aT = E
K:
	d3 = m.G1
	if d3 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	f = aZ
	ae = a1
	I = a0
	goto k
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = p
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = f
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = o
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 12
	m.StepsLeft = b
	return 0
l:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	c = a8
	goto m
n:
	ba = *(*int32)(unsafe.Add(a, _consts[62]))
	q = ba
	goto o
p:
	bc = m.G1
	if bc == 2 {
		goto M
	}
	r = f
	J = q
N:
	bj = m.G1
	bk = m.G1
	if bk == 2 {
		goto O
	}
	ah = 0
P:
	if base.B2i32(bj == 0)|base.B2i32(ah == 0) != 0 {
		goto Q
	}
	ai = r
R:
	bt = m.G1
	if bt == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bD = m.G1
	if bD == 1 {
		n = q
		o = I
		p = 0
		goto a
	}
	s = ak
	goto q
M:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(ag)))
	bi = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	r = bh
	J = bi
	goto N
T:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = r
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = J
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	ak = 0
	goto c
O:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ah = bq
	goto P
Q:
	m.StepsLeft = b - 1
	br = Fn10693(m, r, J, 2)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto T
	}
	ai = br
	goto R
S:
	ak = ai
	goto c
r:
	t = I
	goto s
t:
	if t != 0 {
		aT = s
		goto K
	}
	bG = *(*int32)(unsafe.Add(a, _consts[63]))
	u = bG
	goto u
v:
	bI = m.G1
	if bI == 2 {
		goto U
	}
	v = f
	K = u
V:
	bP = m.G1
	bQ = m.G1
	if bQ == 2 {
		goto W
	}
	am = 0
X:
	if base.B2i32(bP == 0)|base.B2i32(am == 0) != 0 {
		goto Y
	}
	an = v
Z:
	bZ = m.G1
	if bZ == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = 1
	b9 = m.G1
	if b9 == aq {
		n = u
		o = t
		p = aq
		goto a
	}
	d = ap
	goto w
U:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 8
	bM = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(al)))
	bO = *(*int32)(unsafe.Add(a, uint32(al)+4))
	v = bN
	K = bO
	goto V
ab:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = v
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = K
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
	ap = 0
	goto d
W:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	am = bW
	goto X
Y:
	m.StepsLeft = b - 1
	bX = Fn10693(m, v, K, 2)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto ab
	}
	an = bX
	goto Z
aa:
	ap = an
	goto d
x:
	g = t
	goto y
z:
	ar = ca
	goto A
B:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(c == 2) != 0 {
		goto ac
	}
	h = d
ad:
	cJ = m.G1
	if cJ == 0 {
		goto ae
	}
	aA = g
af:
	N = h
	O = aA
	goto C
ac:
	cd = m.G1
	if cd == 2 {
		goto ag
	}
	w = d
ah:
	ck = m.G1
	if ck == 2 {
		goto ai
	}
	L = 0
aj:
	cr = m.G1
	as = 0
	if base.B2i32(cr == as)|base.B2i32(L == as) != 0 {
		goto ak
	}
	x = w
al:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(L == 1) != 0 {
		goto am
	}
	au = x
an:
	cx = m.G1
	if cx == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cI = m.G1
	if cI == 1 {
		n = d
		o = g
		p = 2
		goto a
	}
	h = ay
	goto ad
ag:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	w = cj
	goto ah
f:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aw
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + ax
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = av
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + ax
	ay = 0
	goto e
ai:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	L = cq
	goto aj
ak:
	m.StepsLeft = b - 1
	cs = Fn7150(m, w)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		av = w
		aw = 0
		goto f
	}
	x = cs
	goto al
am:
	m.StepsLeft = b - 1
	cv = Fn11155(m, x)
	a = m.M
	b = m.StepsLeft
	at = 1
	cw = m.G1
	if cw == at {
		av = x
		aw = at
		goto f
	}
	au = cv
	goto an
ao:
	ay = au
	goto e
ae:
	az = base.B2i32(h != 2)
	if h != 2 {
		E = h
		aP = az
		goto F
	}
	aA = az
	goto af
D:
	e = 0
	cL = m.G1
	if cL == 2 {
		goto ap
	}
	aB = e
	aC = e
	aD = e
	P = e
	y = e
aq:
	cV = m.G1
	if cV == 2 {
		goto ar
	}
	z = e
as:
	c2 = m.G1
	if c2 == 0 {
		goto at
	}
	j = aB
	A = aC
	B = aD
au:
	c6 = m.G1
	if A != 0 {
		goto av
	}
	aF = 1
aw:
	if aF != 0 {
		goto ax
	}
	C = j
ay:
	db = m.G1
	if db == 0 {
		goto az
	}
	D = A
aA:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(z == 1) != 0 {
		goto aB
	}
	k = C
aC:
	df = m.G1
	if df == 0 {
		goto aD
	}
	R = D
	S = y
aE:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(z == 2) != 0 {
		goto aF
	}
	aL = P
aG:
	dj = m.G1
	if dj == 0 {
		goto aH
	}
aI:
	aM = k
aJ:
	dk = m.G1
	if dk == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	du = m.G1
	if du == 1 {
		n = N
		o = O
		p = 3
		goto a
	}
	aO = aN
	goto E
ap:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 20
	cP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)))
	cR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = cQ
	aC = cU
	aD = cR
	P = cT
	y = cS
	goto aq
b:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = W
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = P
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 20
	aN = 0
	goto g
ar:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	z = c1
	goto as
at:
	c3 = m.G0
	aE = c3 - 16
	m.G0 = aE
	c4 = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	c5 = Fn5802(m, 24)
	a = m.M
	b = m.StepsLeft
	j = c4
	A = base.B2i32(c5 == 0)
	B = aE
	goto au
av:
	aF = c6
	goto aw
ax:
	c7 = m.G1
	aG = 0
	if base.B2i32(c7 == aG)|base.B2i32(z == aG) != 0 {
		goto aL
	}
	Q = j
aM:
	da = m.G1
	if da == 0 {
		aM = Q
		goto aJ
	}
	C = Q
	goto ay
aL:
	m.StepsLeft = b - 1
	c8 = Fn5649(m, j, 8199, 24)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		T = j
		U = A
		V = y
		W = 0
		goto b
	}
	Q = c8
	goto aM
az:
	m.StepsLeft = b - 1
	aH = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aH
	D = aH
	goto aA
aB:
	m.StepsLeft = b - 1
	dd = Fn5648(m, D, C, 7, 24)
	a = m.M
	b = m.StepsLeft
	aI = 1
	de = m.G1
	if de == aI {
		T = C
		U = D
		V = y
		W = aI
		goto b
	}
	k = dd
	goto aC
aD:
	aJ = k + 20
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = k + 12
	*(*int64)(unsafe.Add(a, uint32(aK))) = 0
	R = aJ
	S = aK
	goto aE
aF:
	m.StepsLeft = b - 1
	dh = Fn5746(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		T = k
		U = R
		V = S
		W = 2
		goto b
	}
	aL = dh
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = aL
	goto aI
aK:
	m.G0 = B + 16
	aN = aM
	goto g
G:
	dw = *(*int32)(unsafe.Add(a, _consts[62]))
	X = dw
	goto H
I:
	dy = m.G1
	if dy == 2 {
		goto aN
	}
	F = f
	Z = X
	aa = E
aO:
	dG = m.G1
	if dG == 2 {
		goto aP
	}
	ab = 0
aQ:
	dN = m.G1
	aQ = 0
	if base.B2i32(dN == aQ)|base.B2i32(ab == aQ) != 0 {
		goto aR
	}
aS:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(ab == 1) != 0 {
		goto aT
	}
aU:
	dS = m.G1
	if dS == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d2 = m.G1
	if d2 == 1 {
		n = E
		o = X
		p = 4
		goto a
	}
	goto J
aN:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 12
	dC = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(Y)))
	dE = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	F = dD
	Z = dE
	aa = dF
	goto aO
i:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = aS
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = F
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aa
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 12
	goto h
aP:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	ab = dM
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn10709(m, F)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		aS = 0
		goto i
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	dQ = Fn10713(m, F, Z, aa)
	a = m.M
	b = m.StepsLeft
	aR = 1
	dR = m.G1
	if dR == aR {
		aS = aR
		goto i
	}
	goto aU
L:
	m.StepsLeft = b
	return aT
}
func Fn5246(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, an, ao, ap, aq, ar, v, as, at, au, E, F, G, av, aw, ax int32
	var ay, az, aA, aB, f, aC, H, c, g, p, aD, I, aE, J, w, aF int32
	var aG, aH, aI, aJ, K, aK, aL, L, x, aM, aN, aO, aP, aQ, aR, aS int32
	var y, aT, aU, q, aV, N, aW, aX, d, aY, aZ, z, a0, a1, O, a2 int32
	var a3, a4, P, Q, R, a5, a6, a7, a8, a9, ba, S, bb, bc, bd, T int32
	var be, h, bf, e, bg, bh, bi, bj, bk, bl, U, bm, bn, r, A, bo int32
	var bp, bq, br, bs, bt, bu, bv, V, W, bw, bx, X, by, Y, bz, bA int32
	var bB, bC, bD, bE, Z, bF, bG, bH, aa, ab, bI, i, bJ, ac, bK, bL int32
	var bM, ad, bN, bO, s, bP, bQ, bR, bS, bT, bU, ae, bV, bW, t, B int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, af, b5, b6, ag, b7, b8, b9, ca int32
	var cb, cc, cd, ah, ce, cf, cg, ai, ch, j, ci, aj, ak, cj, al, am int32
	var ck, cl, C, cm, cn, co, k, l, n, o, cp, cq, cr, cs, ct, cu int32
	var D, cv, cw, cx int32
	_ = a1
	u = 0
	an = m.G1
	if an == 2 {
		goto g
	}
	E = l0
	F = u
	G = u
h:
	av = m.G1
	if av == 2 {
		goto i
	}
	f = u
j:
	aC = m.G1
	if aC != 0 {
		goto k
	}
	H = 0
l:
	c = E
	g = H
	p = G
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = m.G1
	if g != 0 {
		goto n
	}
	I = 1
o:
	if I != 0 {
		goto p
	}
	e = g
q:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	i = p
s:
	bJ = m.G1
	if i != 0 {
		goto t
	}
	ac = 1
u:
	if ac == 0 {
		al = c
		am = i
		goto v
	}
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	ad = i
x:
	bN = m.G1
	if bN == 0 {
		goto y
	}
	s = ad
z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
	j = c
B:
	ci = m.G1
	if ci == 0 {
		goto C
	}
	ak = s
D:
	cj = m.G1
	if cj == 0 {
		goto E
	}
	al = j
	am = ak
v:
	ck = m.G1
	if ck == 0 {
		goto F
	}
	C = al
G:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	co = m.G1
	if co == 0 {
		goto J
	}
	m.StepsLeft = b
	return
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	at = *(*int32)(unsafe.Add(a, uint32(v)+8))
	au = *(*int32)(unsafe.Add(a, uint32(v)+4))
	E = as
	F = au
	G = at
	goto h
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = o
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = n
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	m.StepsLeft = b
	return
i:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	f = aB
	goto j
k:
	H = F
	goto l
n:
	I = aD
	goto o
p:
	aE = m.G1
	J = 0
	if base.B2i32(aE == J)|base.B2i32(f == J) != 0 {
		goto K
	}
	h = g
L:
	bf = m.G1
	if bf != 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	if h&3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 0
b:
	e = h
	goto q
K:
	w = 0
	aF = m.G1
	if aF == 2 {
		goto M
	}
	L = w
	x = w
N:
	aM = m.G1
	if aM == 2 {
		goto O
	}
	y = w
P:
	aT = m.G1
	if aT == 0 {
		goto Q
	}
	q = L
R:
	aV = m.G1
	N = 0
	if base.B2i32(aV == N)|base.B2i32(y == N) != 0 {
		goto S
	}
	d = q
T:
	aY = m.G1
	if aY == 0 {
		goto U
	}
	z = x
V:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(y == 1) != 0 {
		goto W
	}
X:
	a3 = m.G1
	if a3 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	be = m.G1
	if be == 1 {
		k = c
		l = g
		n = p
		o = 0
		goto a
	}
	h = T
	goto L
M:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 8
	aJ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	aL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = aK
	x = aL
	goto N
d:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = R
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(S))) = P
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 8
	T = 0
	goto c
O:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	y = aS
	goto P
Q:
	aU = *(*int32)(unsafe.Add(a, _consts[26]))
	q = aU
	goto R
S:
	m.StepsLeft = b - 1
	aW = Fn5649(m, q, 8, 40)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		P = q
		Q = x
		R = 0
		goto d
	}
	d = aW
	goto T
U:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ | 16777216
	z = d + 16
	goto V
W:
	m.StepsLeft = b - 1
	a1 = Fn9418(m, z, 27753968, 0)
	a = m.M
	b = m.StepsLeft
	O = 1
	a2 = m.G1
	if a2 == O {
		P = d
		Q = z
		R = O
		goto d
	}
	goto X
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 | 32768
	m.StepsLeft = b - 1
	Fn5655(m, d)
	a = m.M
	b = m.StepsLeft
	T = d
	goto c
r:
	bh = m.G1
	if bh == 2 {
		goto Z
	}
	r = e
	A = c
aa:
	bo = m.G1
	bp = m.G1
	if bp == 2 {
		goto ab
	}
	V = 0
ac:
	if base.B2i32(bo == 0)|base.B2i32(V == 0) != 0 {
		goto ad
	}
	X = r
ae:
	by = m.G1
	if by == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = 1
	bI = m.G1
	if bI == ab {
		k = c
		l = e
		n = p
		o = ab
		goto a
	}
	i = aa
	goto s
Z:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(U)))
	bn = *(*int32)(unsafe.Add(a, uint32(U)+4))
	r = bm
	A = bn
	goto aa
ag:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = W
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = r
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = A
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 8
	aa = 0
	goto e
ab:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	V = bv
	goto ac
ad:
	W = 0
	m.StepsLeft = b - 1
	bw = Fn6020(m, r, A, W)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto ag
	}
	X = bw
	goto ae
af:
	if X != 0 {
		goto ah
	}
	Y = 0
ai:
	aa = Y
	goto e
ah:
	Y = 6
	goto ai
t:
	ac = bJ
	goto u
w:
	m.StepsLeft = b - 1
	bL = Fn6037(m, e, c, 6)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		k = c
		l = e
		n = i
		o = 2
		goto a
	}
	ad = bL
	goto x
y:
	bO = *(*int32)(unsafe.Add(a, _consts[64]))
	s = bO
	goto z
A:
	bQ = m.G1
	if bQ == 2 {
		goto aj
	}
	t = c
	B = s
ak:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto al
	}
	af = 0
am:
	if base.B2i32(bX == 0)|base.B2i32(af == 0) != 0 {
		goto an
	}
	ag = t
ao:
	b7 = m.G1
	if b7 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ch = m.G1
	if ch == 1 {
		k = c
		l = e
		n = s
		o = 3
		goto a
	}
	j = ai
	goto B
aj:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 8
	bU = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(ae)))
	bW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	t = bV
	B = bW
	goto ak
aq:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = t
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = B
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	ai = 0
	goto f
al:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	af = b4
	goto am
an:
	m.StepsLeft = b - 1
	b5 = Fn10693(m, t, B, 2)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto aq
	}
	ag = b5
	goto ao
ap:
	ai = ag
	goto f
C:
	aj = base.B2i32(j != 2)
	if j != 2 {
		c = j
		g = e
		p = aj
		goto m
	}
	ak = aj
	goto D
E:
	m.StepsLeft = b
	return
F:
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	C = cl
	goto G
H:
	m.StepsLeft = b - 1
	Fn5083(m, C, 25197866, 0)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		k = C
		l = e
		n = am
		o = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5264(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ah, ai, aj, ak, al, s, am, an, ao, E, F, e, ap, aq, ar int32
	var as, at, au, av, f, aw, ax, t, G, ay, i, u, H, v, I, az int32
	var w, J, K, x, aA, g, y, j, aB, aC, k, aD, L, N, aE, aF int32
	var c, aG, z, aH, aI, aJ, aK, aL, O, aM, aN, A, P, aO, aP, aQ int32
	var aR, aS, aT, aU, Q, aV, aW, R, aX, d, S, aY, T, U, aZ, a0 int32
	var a1, a2, B, a3, V, a4, a5, a6, a7, a8, a9, ba, bb, bc, W, bd int32
	var be, bf, X, bg, bh, Y, bi, bj, bk, bl, bm, bn, bo, Z, bp, bq int32
	var br, bs, bt, bu, bv, aa, bw, bx, l, by, ab, ac, bz, bA, ad, bB int32
	var bC, bD, bE, bF, bG, ae, bH, bI, bJ, bK, bL, af, bM, n, bN, bO int32
	var bP, h, bQ, ag, bR, bS, C, bT, o, p, q, bU, bV, bW, bX, bY int32
	var bZ, D, b0, b1, b2 int32
	r = 0
	ah = m.G1
	if ah == 2 {
		goto f
	}
	E = l0
	F = r
	e = r
g:
	ap = m.G1
	if ap == 2 {
		goto h
	}
	f = r
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	y = E
	j = F
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	k = y
m:
	aD = m.G1
	L = 0
	if base.B2i32(aD == L)|base.B2i32(f == L) != 0 {
		goto n
	}
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	c = k
q:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
s:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
	n = e
u:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 3) != 0 {
		goto v
	}
	h = j
w:
	bQ = m.G1
	if bQ == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 12
	al = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	an = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+4))
	E = am
	F = ao
	e = an
	goto g
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = q
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = p
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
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
	f = av
	goto i
j:
	ax = m.G0
	t = ax - 16
	m.G0 = t
	G = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = G
	ay = *(*int32)(unsafe.Add(a, uint32(G+8)))
	i = 0
	u = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	v = H & 2147418113
	if v == 858980353 {
		g = i
		goto b
	}
	if v == 1145307137 {
		g = i
		goto b
	}
	if H&2 == 0 {
		goto y
	}
	K = u
	x = v
z:
	if x == 858980353 {
		g = i
		goto b
	}
	if x == 1145307137 {
		g = i
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(K-4)))
	g = aA
b:
	y = t
	j = g
	goto k
y:
	I = u
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(I-4)))
	w = az & -4
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if J&2 == 0 {
		I = w
		goto A
	}
	K = w
	x = J & 2147418113
	goto z
l:
	if j != 0 {
		c = y
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	k = aC
	goto m
n:
	N = 0
	m.StepsLeft = b - 1
	Fn5083(m, k, 25244605, N)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		o = k
		p = e
		q = N
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	z = 0
	aH = m.G1
	if aH == 2 {
		goto B
	}
	A = 25193249
	P = z
C:
	aO = m.G1
	if aO == 2 {
		goto D
	}
	Q = z
E:
	aV = m.G1
	if aV == 0 {
		goto F
	}
	d = P
	S = z
G:
	aY = m.G1
	if aY == 0 {
		goto H
	}
	B = A
I:
	a3 = m.G1
	V = 0
	if base.B2i32(a3 == V)|base.B2i32(Q == V) != 0 {
		goto J
	}
K:
	a5 = m.G1
	if a5 == 0 {
		goto L
	}
c:
	a6 = m.G1
	if a6 == 0 {
		goto M
	}
d:
	X = 1
	bg = m.G1
	if bg == X {
		o = c
		p = e
		q = X
		goto a
	}
	goto s
B:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 8
	aL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(O)))
	aN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	A = aM
	P = aN
	goto C
N:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(W))) = B
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = d
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 8
	goto d
D:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	Q = aU
	goto E
F:
	aW = m.G0
	R = aW - 16
	m.G0 = R
	aX = *(*int32)(unsafe.Add(a, _consts[17]))
	d = R
	S = aX
	goto G
H:
	if S != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	T = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	U = *(*int32)(unsafe.Add(a, uint32(T+28)))
	aZ = *(*int32)(unsafe.Add(a, uint32(U+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(U+16)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+32)))
	if aZ == a1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	a2 = *(*int32)(unsafe.Add(a, _consts[66]))
	B = a2
	goto I
J:
	m.StepsLeft = b - 1
	Fn5083(m, B, 25208853, d)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto N
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.G0 = d + 16
	goto d
t:
	Y = 0
	bi = m.G1
	if bi == 2 {
		goto O
	}
	Z = Y
P:
	bp = m.G1
	if bp == 2 {
		goto Q
	}
	aa = Y
R:
	bw = m.G1
	if bw == 0 {
		goto S
	}
	l = Z
T:
	by = m.G1
	ab = 0
	if base.B2i32(by == ab)|base.B2i32(aa == ab) != 0 {
		goto U
	}
	ad = l
V:
	bB = m.G1
	if bB == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bM = m.G1
	if bM == 1 {
		o = c
		p = e
		q = 2
		goto a
	}
	n = af
	goto u
O:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	Z = bo
	goto P
X:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ac
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ae
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = l
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ae
	af = 0
	goto e
Q:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	aa = bv
	goto R
S:
	bx = *(*int32)(unsafe.Add(a, _consts[65]))
	l = bx
	goto T
U:
	ac = 0
	m.StepsLeft = b - 1
	bz = Fn8100(m, l, ac)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto X
	}
	ad = bz
	goto V
W:
	af = ad
	goto e
v:
	m.StepsLeft = b - 1
	bO = Fn5822(m, 12)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		o = c
		p = n
		q = 3
		goto a
	}
	h = bO
	goto w
x:
	ag = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h))) = 2596
	bR = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+156)))
	if bS != 0 {
		goto Y
	}
	C = 28505872
Z:
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	m.G0 = c + 16
	m.StepsLeft = b
	return n
Y:
	C = 28505868
	goto Z
}
func Fn5363(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = 27753232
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
	m.StepsLeft = b - 1
	L = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = L
	aM = *(*int32)(unsafe.Add(a, uint32(L+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+328)))
	C = aO
	D = B
	goto F
G:
	m.StepsLeft = b - 1
	aQ = Fn5660(m, C, z, A, k)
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
	a8 = Fn7454(m, c)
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
	bb = Fn10202(m, 2664, l, -1, 0, 4)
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
	bf = *(*int32)(unsafe.Add(a, _consts[5]))
	o = bf
	goto u
v:
	bh = m.G1
	if bh == 2 {
		goto M
	}
	p = o
	E = 25214844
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
	bw = Fn5209(m, p, E)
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
	Fn5257(m, G)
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
func Fn5370(m *base.Module, l0 int32) int32 {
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
	if o == 27753232 {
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
	Fn5123(m, e, 27753232)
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
	aQ = Fn7626(m, i)
	a = m.M
	b = m.StepsLeft
	y = aQ
	goto L
M:
	m.StepsLeft = b - 1
	aS = Fn9561(m, y, i)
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
	Fn5124(m, j, 25214945)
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
func Fn5447(m *base.Module, l0 int32) int32 {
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
	a9 = *(*int32)(unsafe.Add(a, _consts[67]))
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
	bc = Fn9997(m, 25246681, 7)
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
	*(*int32)(unsafe.Add(a, _consts[67])) = U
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
	by = Fn10900(m, B, W, X, Y, Z, an)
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
	b5 = Fn7669(m, f, 5, 25250815, 3377)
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
	cs = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c = cr
	aD = cu
	aE = ct
	s = cs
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
	cG = Fn4608(m, c)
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
	m.StepsLeft = b - 1
	J = Fn4664(m)
	a = m.M
	b = m.StepsLeft
	if J == e {
		g = c
		j = J
		k = e
		l = s
		goto c
	}
	m.StepsLeft = b - 1
	aJ = Fn4670(m)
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
	cL = Fn9545(m, c)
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
	cO = Fn4615(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cP = Fn4615(m, t)
	a = m.M
	b = m.StepsLeft
	K = cP
	L = cO
	goto aA
aB:
	m.StepsLeft = b - 1
	cR = Fn9570(m, c, L, K)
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
	cU = Fn5445(m, g)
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
	cX = Fn9578(m, N)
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
func Fn5485(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, E, F, G, H, I, q, J, K, L, c, d, r, N, O, P int32
	var Q, R, S, T, e, U, x, V, W, s, X, Y, k, Z, aa, y int32
	var ab, z, ac, ad, l, ae, af, ag, A, ah, B, f, n, ai, C, t int32
	var aj, D, o, g, p, ak, al, am, an, u, ao, ap, aq, ar, as, h int32
	var i, j, at, au, av, aw, ax, ay, v, az, aA, aB int32
	w = 0
	E = m.G1
	if E == 2 {
		goto f
	}
	c = l0
	d = l1
	r = w
g:
	N = m.G1
	if N == 2 {
		goto h
	}
	e = w
i:
	U = m.G1
	x = 0
	if base.B2i32(U == x)|base.B2i32(e == x) != 0 {
		goto j
	}
	s = r
k:
	X = m.G1
	if X|s&-3 == 0 {
		goto l
	}
	k = s
m:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
	z = k
o:
	ac = m.G1
	if ac == 0 {
		goto p
	}
	l = z
q:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
	A = l
s:
	ah = m.G1
	if ah == 0 {
		goto t
	}
	g = d
	p = A
u:
	ak = m.G1
	if ak == 0 {
		goto v
	}
w:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
d:
	an = m.G1
	if an != 0 {
		goto y
	}
	u = base.B2i32(c == 0)
z:
	ao = m.G1
	if ao == 0 {
		goto A
	}
B:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(e == 4) != 0 {
		goto C
	}
b:
	as = m.G1
	if as == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	L = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = J
	d = L
	r = K
	goto g
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
	m.StepsLeft = b
	return 0
h:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	e = T
	goto i
j:
	m.StepsLeft = b - 1
	V = Fn4608(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		h = d
		i = r
		j = 0
		goto a
	}
	s = V
	goto k
l:
	Y = *(*int32)(unsafe.Add(a, _consts[68]))
	k = Y
	goto m
n:
	m.StepsLeft = b - 1
	aa = Fn4640(m, c, k)
	a = m.M
	b = m.StepsLeft
	y = 1
	ab = m.G1
	if ab == y {
		h = d
		i = k
		j = y
		goto a
	}
	z = aa
	goto o
p:
	ad = *(*int32)(unsafe.Add(a, uint32(c+12)))
	l = ad
	goto q
r:
	m.StepsLeft = b - 1
	af = Fn9527(m, c, l)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		h = d
		i = l
		j = 2
		goto a
	}
	A = af
	goto s
t:
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	f = d + 4
c:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto E
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if ai&8220 != 0 {
		goto F
	}
	D = n
G:
	o = D
H:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = o
	g = o
	p = base.B2i32(o == 0)
	goto u
e:
	switch d {
	case 0:
		f = 28510708
		goto c
	default:
	case 2:
		goto I
	case 6:
		goto J
	}
	if d&1 != 0 {
		goto K
	}
	B = 28512220
L:
	f = B
	goto c
J:
	f = 28510704
	goto c
I:
	f = 28510700
	goto c
K:
	B = 28510636
	goto L
E:
	o = 0
	goto H
F:
	C = n
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(C+20)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if aj&8220 != 0 {
		C = t
		goto M
	}
	D = t
	goto G
v:
	if p != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn5653(m, c, g)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		h = g
		i = p
		j = 3
		goto a
	}
	goto d
y:
	u = g
	goto z
A:
	if u != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ap&8 != 0 {
		goto b
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn10611(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		h = u
		i = p
		j = 4
		goto a
	}
	goto b
D:
	m.StepsLeft = b
	return c
}
func Fn5540(m *base.Module, l0 int32, l1 int32) int32 {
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
	a9 = *(*int32)(unsafe.Add(a, _consts[67]))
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
	bc = Fn9997(m, 25246681, 7)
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
	*(*int32)(unsafe.Add(a, _consts[67])) = T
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
	by = Fn10900(m, B, V, W, X, Y, an)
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
	b5 = Fn7669(m, f, 5, 25250815, 3377)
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
	cs = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c = cr
	aD = cu
	aE = ct
	s = cs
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
	cG = Fn4608(m, c)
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
	m.StepsLeft = b - 1
	J = Fn4664(m)
	a = m.M
	b = m.StepsLeft
	if J == e {
		g = c
		j = J
		k = e
		l = s
		goto c
	}
	m.StepsLeft = b - 1
	aJ = Fn4670(m)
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
	cL = Fn9545(m, c)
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
	cO = Fn4615(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cP = Fn4615(m, t)
	a = m.M
	b = m.StepsLeft
	K = cP
	L = cO
	goto aA
aB:
	m.StepsLeft = b - 1
	cR = Fn9570(m, c, L, K)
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
	cU = Fn5445(m, g)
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
	cX = Fn9578(m, N)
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
func Fn5624(m *base.Module, l0 int32) int32 {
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
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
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
func Fn5851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, al, am, an, ao, ap, i, aq, ar, as, at, d, Q, R, j, au int32
	var av, aw, ax, ay, az, aA, k, aB, aC, S, aD, w, c, T, aE, U int32
	var x, l, y, aF, z, aG, V, A, W, aH, n, aI, B, aJ, aK, X int32
	var aL, Y, C, aM, Z, aa, aN, aO, aP, aQ, aR, o, aS, aT, aU, aV int32
	var D, p, q, ab, aW, aX, aY, aZ, a0, a1, a2, r, a3, a4, e, a5 int32
	var g, s, a6, ac, a7, ad, a8, a9, ae, ba, E, bb, bc, h, bd, F int32
	var be, bf, af, bg, bh, G, bi, bj, bk, bl, H, I, J, bm, bn, bo int32
	var bp, bq, br, t, bs, bt, bu, bv, bw, u, bx, K, by, bz, L, bA int32
	var ag, ah, bB, bC, bD, N, O, P, bE, bF, bG, bH, bI, bJ, v, bK int32
	var bL, bM int32
	var ai, aj, ak int64
	_ = bj
	f = 0
	al = m.G1
	if al == 2 {
		goto e
	}
	d = l1
	Q = f
	R = f
	j = f
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	k = f
h:
	aB = m.G1
	if aB == 0 {
		goto i
	}
	w = Q
	c = R
	T = f
	aj = 0
j:
	aE = m.G1
	if aE == 0 {
		goto k
	}
	C = j
l:
	aM = m.G1
	Z = 0
	if base.B2i32(aM == Z)|base.B2i32(k == Z) != 0 {
		goto m
	}
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	u = C
p:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	L = d
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
	ag = L
	ah = u
t:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 2) != 0 {
		goto u
	}
v:
	bD = m.G1
	if bD == 0 {
		goto w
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
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = *(*int32)(unsafe.Add(a, uint32(i)+8))
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = aq
	Q = at
	R = ar
	j = as
	goto f
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = P
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 16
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
	aC = m.G0
	S = aC - 32
	m.G0 = S
	ai = base.I64_extend_i32_u(d) * base.I64_extend_i32_u(l0)
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	w = aD
	c = S
	T = base.I32_wrap_i64(int64(uint64(ai) >> 32))
	aj = ai
	goto j
k:
	if T != 0 {
		l = j
		goto c
	}
	ak = base.I64_extend_i32_u(l2) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(ak)>>32)) != 0 {
		l = j
		goto c
	}
	U = base.I32_wrap_i64(aj)
	x = U + base.I32_wrap_i64(ak)
	if uint32(U) <= uint32(x) {
		u = x
		goto p
	}
	l = x
c:
	y = 0
	aF = m.G0
	z = aF - 16
	m.G0 = z
	aG = *(*int32)(unsafe.Add(a, _consts[69]))
	if aG != 0 {
		goto x
	}
	Y = y
y:
	m.G0 = z + 16
	if Y != 0 {
		ag = d
		ah = l
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	C = l
	goto l
x:
	V = *(*int32)(unsafe.Add(a, _consts[17]))
	if V == 0 {
		goto z
	}
	n = V
A:
	if n != 0 {
		goto B
	}
C:
	B = n
d:
	m.StepsLeft = b - 1
	aJ = Fn5629(m, B)
	a = m.M
	b = m.StepsLeft
	X = aJ
D:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(X+16))))
	Y = int32(uint32(aL)>>6) & 1
	goto y
E:
	aK = *(*int32)(unsafe.Add(a, uint32(n+328)))
	X = aK
	goto D
z:
	m.StepsLeft = b - 1
	A = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = A
	if A == 0 {
		B = y
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(A+28)))
	if W == 0 {
		B = y
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(W+12)))
	n = aH
	goto A
B:
	aI = *(*int32)(unsafe.Add(a, _consts[19]))
	if aI == 0 {
		goto E
	}
	goto C
m:
	aa = 0
	aN = m.G1
	if aN == 2 {
		goto F
	}
	D = w
	p = 25281394
	q = c
	ab = aa
G:
	aW = m.G1
	if aW == 2 {
		goto H
	}
	r = aa
I:
	a3 = m.G1
	if a3 == 0 {
		goto J
	}
	g = D
	s = ab
K:
	a6 = m.G1
	if g != 0 {
		goto L
	}
	ac = 1
M:
	if ac != 0 {
		goto N
	}
	E = g
O:
	bb = m.G1
	if bb == 0 {
		goto P
	}
	h = q
Q:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(r == 1) != 0 {
		goto R
	}
	af = E
S:
	bg = m.G1
	if bg == 0 {
		goto T
	}
	G = af
U:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(r == 2) != 0 {
		goto V
	}
W:
	bl = m.G1
	if bl == 0 {
		goto X
	}
Y:
	bv = m.G1
	if bv == 1 {
		N = d
		O = C
		P = 0
		goto a
	}
	goto n
F:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 16
	aR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	D = aS
	p = aV
	q = aT
	ab = aU
	goto G
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = J
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 16
	goto Y
H:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	r = a2
	goto I
J:
	a4 = m.G0
	e = a4 - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	m.StepsLeft = b - 1
	a5 = Fn10325(m)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(a5 == 0)
	s = e
	goto K
L:
	ac = a6
	goto M
N:
	a7 = m.G1
	ad = 0
	if base.B2i32(a7 == ad)|base.B2i32(r == ad) != 0 {
		goto Z
	}
	ae = g
aa:
	ba = m.G1
	if ba == 0 {
		goto ab
	}
	E = ae
	goto O
Z:
	m.StepsLeft = b - 1
	a8 = Fn10216(m, 2828, s)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		H = g
		I = q
		J = 0
		goto b
	}
	ae = a8
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bc = *(*int32)(unsafe.Add(a, _consts[70]))
	h = bc
	goto Q
R:
	F = 1
	m.StepsLeft = b - 1
	be = Fn12686(m, 25378999, 8, F, h)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == F {
		H = E
		I = h
		J = F
		goto b
	}
	af = be
	goto S
T:
	bh = *(*int32)(unsafe.Add(a, uint32(s)+12))
	G = bh
	goto U
V:
	m.StepsLeft = b - 1
	bj = Fn12446(m, h, p, G)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		H = G
		I = h
		J = 2
		goto b
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	K = 1
	m.StepsLeft = b - 1
	by = Fn5661(m, u, K)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == K {
		N = d
		O = u
		P = K
		goto a
	}
	L = by
	goto r
s:
	m.G0 = c + 32
	m.StepsLeft = b
	return L
u:
	m.StepsLeft = b - 1
	Fn5634(m)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		N = ag
		O = ah
		P = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, af, ag, ah, ai, aj, e, ak, al, am, an, ao, ap, aq, x, k int32
	var y, l, N, O, P, ar, as, at, au, av, aw, ax, r, ay, z, az int32
	var A, h, B, s, aA, Q, t, aB, aC, aD, aE, aF, u, aG, aH, aI int32
	var aJ, c, R, S, T, aK, aL, aM, aN, aO, aP, aQ, U, aR, aS, V int32
	var W, v, n, f, aT, i, aU, aV, X, aW, aX, aY, C, aZ, a0, a1 int32
	var a2, a3, a4, D, a5, a6, Y, E, a7, a8, o, a9, Z, d, ba, bb int32
	var bc, bd, be, bf, bg, w, bh, bi, bj, aa, bk, F, bl, ab, p, j int32
	var bm, ac, bn, bo, ad, bp, G, bq, ae, br, bs, bt, bu, bv, H, bw int32
	var I, bx, by, J, K, L, bz, bA, bB, bC, bD, bE, g, bF, bG, bH int32
	_ = bs
	q = 0
	af = m.G1
	if af == 2 {
		goto g
	}
	x = l0
	k = l1
	y = l2
	l = l3
	N = q
	O = q
	P = q
h:
	ar = m.G1
	if ar == 2 {
		goto i
	}
	r = q
j:
	ay = m.G1
	if ay != 0 {
		goto k
	}
	z = base.B2i32(x == k)
l:
	az = m.G1
	if az == 0 {
		goto m
	}
	A = O
n:
	h = x
	B = z
	s = P
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = m.G1
	Q = 0
	if base.B2i32(aA == Q)|base.B2i32(r == Q) != 0 {
		goto p
	}
	F = B
q:
	bl = m.G1
	if bl == 0 {
		goto r
	}
	p = F
	j = s
s:
	bm = m.G1
	ac = 0
	if j&base.B2i32(bm == ac) == ac {
		goto t
	}
	ae = p
u:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(r == 2) != 0 {
		goto v
	}
w:
	bu = m.G1
	if bu == 0 {
		goto x
	}
y:
	H = j
d:
	bw = m.G1
	if bw == 0 {
		goto z
	}
e:
	by = m.G1
	if by == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 28
	aj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = ak
	k = aq
	y = al
	l = am
	N = an
	O = ao
	P = ap
	goto h
c:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = L
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = K
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 28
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
	r = ax
	goto j
k:
	z = N
	goto l
m:
	if z != 0 {
		goto e
	}
	A = l + 4
	goto n
p:
	t = 0
	aB = m.G1
	if aB == 2 {
		goto B
	}
	c = h
	R = t
	S = t
	T = t
C:
	aK = m.G1
	if aK == 2 {
		goto D
	}
	U = t
E:
	aR = m.G1
	if aR == 0 {
		goto F
	}
	v = R
	n = S
	f = T
G:
	aT = m.G1
	if aT == 0 {
		goto H
	}
	i = v
I:
	aU = m.G1
	if aU == 0 {
		goto J
	}
K:
	aV = m.G1
	X = 0
	if base.B2i32(aV == X)|base.B2i32(U == X) != 0 {
		goto L
	}
M:
	aX = m.G1
	if aX == 0 {
		goto N
	}
O:
	aY = m.G1
	if aY == 0 {
		goto P
	}
Q:
	a4 = m.G1
	if a4 == 0 {
		goto R
	}
	Y = i
S:
	E = Y
T:
	a7 = m.G1
	if a7 == 0 {
		goto U
	}
	o = E
b:
	a9 = m.G1
	if a9 != 0 {
		goto V
	}
	Z = 1
W:
	d = Z
a:
	ba = m.G1
	if ba == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bk = m.G1
	if bk == 1 {
		J = B
		K = s
		L = 0
		goto c
	}
	F = aa
	goto q
B:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	aH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c = aG
	R = aH
	S = aJ
	T = aI
	goto C
Y:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = n
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 16
	aa = 0
	goto f
D:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	U = aQ
	goto E
F:
	aS = m.G0
	V = aS - 16
	m.G0 = V
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	v = base.B2i32(W == 0)
	n = W
	f = V
	goto G
H:
	if v != 0 {
		o = v
		goto b
	}
	i = n & 31
	goto I
J:
	switch i {
	case 0, 26, 28, 29, 30:
		o = i
		goto b
	case 1:
		goto Q
	case 2:
		goto O
	default:
		E = i
		goto T
	case 27:
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f))) = 27
	goto K
L:
	m.StepsLeft = b - 1
	Fn5113(m, 25170498, f)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto Y
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	C = 1
	aZ = *(*int32)(unsafe.Add(a, _consts[71]))
	if aZ == c {
		d = C
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if a0 == 0 {
		o = C
		goto b
	}
	if n&8223 != 8194 {
		goto Z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+68)))
	a2 = *(*int32)(unsafe.Add(a, _consts[72]))
	if a1 == a2 {
		d = C
		goto a
	}
	m.StepsLeft = b - 1
	a3 = Fn4430(m, c)
	a = m.M
	b = m.StepsLeft
	d = a3
	goto a
Z:
	d = 0
	goto a
R:
	D = 1
	a5 = *(*int32)(unsafe.Add(a, _consts[73]))
	if a5 == c {
		d = D
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[72]))
	if a6 == c {
		d = D
		goto a
	}
	Y = D
	goto S
U:
	a8 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if a8 == 0 {
		o = E
		goto b
	}
	d = 0
	goto a
V:
	Z = o
	goto W
X:
	m.G0 = f + 16
	aa = d
	goto f
r:
	if F != 0 {
		H = s
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	p = ab
	j = base.B2i32(ab == 0)
	goto s
t:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(r == 1) != 0 {
		goto aa
	}
	G = p
ab:
	bq = m.G1
	if bq|G == 0 {
		H = j
		goto d
	}
	ae = G
	goto u
aa:
	m.StepsLeft = b - 1
	bo = Fn7645(m, h, p)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bp = m.G1
	if bp == ad {
		J = p
		K = j
		L = ad
		goto c
	}
	G = bo
	goto ab
v:
	m.StepsLeft = b - 1
	bs = Fn11084(m, h)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		J = ae
		K = j
		L = 2
		goto c
	}
	goto w
x:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bv + 1
	goto y
z:
	I = h + y
	bx = base.B2i32(k != I)
	if k != I {
		h = I
		B = bx
		s = H
		goto o
	}
	goto e
A:
	m.StepsLeft = b
	return 0
}
func Fn5930(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var k, D, E, F, G, H, f, I, J, K, L, N, g, b, t, u int32
	var v, O, P, Q, R, S, T, U, w, V, W, h, n, X, Y, l int32
	var x, Z, y, o, d, p, q, aa, z, ab, ac, r, ad, i, A, s int32
	var ae, B, c, af, ag, ah, ai, aj, ak, al, j, am, an, ao int32
	var C int64
	k = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	g = l0
	b = l1
	t = k
	u = k
	v = k
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	w = k
e:
	V = m.G1
	if V == 0 {
		goto f
	}
	h = t
	n = u
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	o = g
	d = h
	p = n
	q = v
i:
	aa = m.G1
	z = 0
	if base.B2i32(aa == z)|base.B2i32(w == z) != 0 {
		goto j
	}
	r = o
k:
	ad = m.G1
	if ad == 0 {
		goto l
	}
	B = d
m:
	c = B
a:
	af = m.G1
	if af == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 20
	H = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = I
	b = J
	t = N
	u = K
	v = L
	goto c
o:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 20
	m.StepsLeft = e
	return 0
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	w = U
	goto e
f:
	W = *(*int32)(unsafe.Add(a, uint32(g+536)))
	h = 0
	n = base.B2i32(uint32(b) < uint32(W))
	goto g
h:
	if n != 0 {
		c = h
		goto a
	}
	if b&3 != 0 {
		c = h
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g+540)))
	if uint32(Y) < uint32(b) {
		c = h
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g+524)))
	x = 0
	if l != 0 {
		goto p
	}
	y = x
q:
	o = l
	d = x
	p = l + 8
	q = y
	goto i
p:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	y = Z
	goto q
j:
	m.StepsLeft = e - 1
	ab = Fn12700(m, b, p, q, 4, 2835)
	a = m.M
	e = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		goto o
	}
	r = ab
	goto k
l:
	if r == 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	if i == 0 {
		c = d
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(i+18))))
	if A == 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(b) < uint32(s) {
		c = d
		goto a
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(i+16))))
	if uint32(ae*A+s) <= uint32(b) {
		c = d
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(i+8)))
	B = base.B2i32(uint64(C*base.I64_extend_i32_u(b-s)&281474976710655) < uint64(C))
	goto m
n:
	m.StepsLeft = e
	return c
}
func Fn6005(m *base.Module, l0 int32) int32 {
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
	aG = *(*int32)(unsafe.Add(a, _consts[26]))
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
	m.StepsLeft = b - 1
	R = Fn11144(m)
	a = m.M
	b = m.StepsLeft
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
	a7 = Fn5646(m, k, h, t, U, u, B)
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
	Fn5647(m, c)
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
	Fn5653(m, e, f)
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
	bw = Fn6004(m, e, d)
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
func Fn6111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.StepsLeft = b - 1
	S = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = S
	ax = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	ay = Fn10832(m, ax)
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
	Fn9568(m, c)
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
	C = 3065
	D = p
	E = 3066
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
	m.StepsLeft = b - 1
	Z = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = Z
	G = Z
	H = F
	goto E
F:
	m.StepsLeft = b - 1
	a0 = Fn5300(m, G, C, D, E, r)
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
	Fn5227(m, i)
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
func Fn6267(m *base.Module, l0 int32, l1 int32) int32 {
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
	if o == 27754624 {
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
	Fn5123(m, i, 27754624)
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
	aY = *(*int32)(unsafe.Add(a, _consts[32]))
	q = aY
	r = ab ^ j - ab
	goto I
J:
	E = 1
	m.StepsLeft = b - 1
	a0 = Fn4221(m, q, E, E)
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
	Fn5124(m, k, 25232413)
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
func Fn6480(m *base.Module, l0 int32) int32 {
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
	Fn9568(m, c)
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
	Fn5227(m, c)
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
	ah = *(*int32)(unsafe.Add(a, _consts[74]))
	h = ah
	goto x
y:
	m.StepsLeft = b - 1
	Fn5083(m, h, 25238491, 0)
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
	m.StepsLeft = b - 1
	C = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = C
	o = C
	p = n
	goto O
P:
	m.StepsLeft = b - 1
	Fn10196(m, o)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[74]))
	q = aQ
	goto F
G:
	m.StepsLeft = b - 1
	Fn5083(m, q, 27754704, 0)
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
func Fn6488(m *base.Module, l0 int32) int32 {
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
	Fn9568(m, c)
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
	aV = *(*int32)(unsafe.Add(a, _consts[75]))
	k = aV
	goto T
U:
	if k != 0 {
		n = k
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[76]))
	if !(0 <= t) {
		v = t
		l = 0
		goto V
	}
	P = t & 16777215
	aX = *(*int32)(unsafe.Add(a, _consts[45]))
	if P < aX {
		goto ac
	}
	u = 0
ad:
	*(*int32)(unsafe.Add(a, _consts[75])) = u
	x = u
	goto d
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(P<<4)+uint32(_consts[46])))
	u = aY
	goto ad
W:
	m.StepsLeft = b - 1
	a0 = Fn4662(m)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[45]))
	if a3 <= R {
		n = 0
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R<<4)+uint32(_consts[46])))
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
	bz = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	z = Fn4041(m, bz, y)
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
	Fn5113(m, 25184069, g)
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
	Fn5227(m, e)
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
	bT = *(*int32)(unsafe.Add(a, _consts[74]))
	D = bT
	goto I
J:
	m.StepsLeft = b - 1
	Fn5083(m, D, 25238491, 0)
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
func Fn6516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ay, az, aA, aB, aC, d, aD, aE, aF, aG, aH, aI, c, n, x int32
	var T, y, z, aJ, aK, aL, aM, aN, aO, aP, o, aQ, A, aR, U, aS int32
	var aT, V, B, W, aU, aV, X, j, e, p, aW, aX, Y, C, aY, aZ int32
	var a0, a1, a2, Z, a3, a4, f, aa, a5, a6, a7, a8, a9, ba, bb, D int32
	var bc, ab, q, ac, bd, r, be, ad, bf, bg, E, bh, k, ae, bi, bj int32
	var F, bk, bl, af, bm, ag, bn, ah, ai, aj, bo, bp, bq, br, bs, bt int32
	var ak, bu, bv, bw, G, bx, s, by, al, g, t, bz, am, an, l, u int32
	var v, bA, ao, bB, bC, bD, bE, bF, H, bG, bH, bI, w, I, J, bJ int32
	var bK, bL, bM, bN, bO, bP, K, bQ, ap, bR, bS, L, bT, aq, bU, bV int32
	var ar, as, bW, bX, bY, bZ, b0, b1, N, b2, b3, b4, at, b5, b6, au int32
	var av, O, b7, aw, b8, b9, ax, ca, P, Q, R, S, cb, cc, cd, ce int32
	var cf, cg, h, ch, ci, cj int32
	i = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	c = l0
	n = l1
	x = l2
	T = i
	y = i
	z = i
h:
	aJ = m.G1
	if aJ == 2 {
		goto i
	}
	o = i
j:
	aQ = m.G1
	if aQ != 0 {
		goto k
	}
	A = base.B2i32(0 < c)
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	X = i
	j = A
	e = y
	p = z
n:
	aW = m.G1
	if X&base.B2i32(aW == 0) != 0 {
		g = j
		t = p
		goto c
	}
	aX = m.G1
	Y = 0
	if base.B2i32(aX == Y)|base.B2i32(o == Y) != 0 {
		goto o
	}
	s = p
p:
	by = m.G1
	if by == 0 {
		goto q
	}
	g = j
	t = s
c:
	bz = m.G1
	if bz == 0 {
		goto r
	}
s:
	l = g
	u = e
	v = t
d:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
u:
	b6 = m.G1
	if b6 == 0 {
		goto v
	}
	au = l
	av = u
	O = v
w:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
	ax = c
y:
	ca = m.G1
	if ca == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 24
	aC = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = aD
	n = aE
	x = aF
	T = aG
	y = aI
	z = aH
	goto h
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = S
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Q
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 24
	m.StepsLeft = b
	return 0
i:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	o = aP
	goto j
k:
	A = T
	goto l
m:
	if A != 0 {
		U = 2
		aS = *(*int32)(unsafe.Add(a, uint32(c<<(uint(U)%32)+n-4)))
		aT = m.G0
		V = 16
		B = aT - V
		m.G0 = B
		m.StepsLeft = b - 1
		W = Fn11144(m)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(B)+12)) = W
		aU = *(*int32)(unsafe.Add(a, uint32(W+8)))
		m.StepsLeft = b - 1
		aV = Fn10831(m, aU)
		a = m.M
		b = m.StepsLeft
		m.G0 = B + V
		X = base.B2i32(aV == 0)
		j = c
		e = aS
		p = U
		goto n
	}
	l = c
	u = y
	v = z
	goto d
o:
	C = 0
	aY = m.G1
	if aY == 2 {
		goto A
	}
	f = e
	aa = C
B:
	a5 = m.G1
	if a5 == 2 {
		goto C
	}
	D = C
D:
	bc = m.G1
	if bc == 0 {
		goto E
	}
	q = aa
	ac = C
F:
	bd = m.G1
	if bd == 0 {
		goto G
	}
	r = q
H:
	be = m.G1
	ad = 0
	if base.B2i32(be == ad)|base.B2i32(D == ad) != 0 {
		goto I
	}
	E = f
J:
	bh = m.G1
	if bh == 0 {
		goto K
	}
	k = E
	ae = r
L:
	bi = m.G1
	if bi == 0 {
		goto M
	}
	F = ae
N:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(D == 1) != 0 {
		goto O
	}
	ag = k
P:
	bn = m.G1
	if bn == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bx = m.G1
	if bx == 1 {
		P = j
		Q = e
		R = p
		S = 0
		goto a
	}
	s = G
	goto p
A:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f = a3
	aa = a4
	goto B
e:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aj
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ah
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ai
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	G = 0
	goto b
C:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	D = bb
	goto D
E:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	q = ab
	ac = ab & 32768
	goto F
G:
	if ac != 0 {
		k = f
		ae = q
		goto L
	}
	r = int32(uint32(q)>>16) & 15
	goto H
I:
	m.StepsLeft = b - 1
	bf = Fn6003(m, f, r)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		ah = f
		ai = r
		aj = 0
		goto e
	}
	E = bf
	goto J
K:
	G = E
	goto b
M:
	bj = *(*int32)(unsafe.Add(a, uint32(k+28)))
	F = bj
	goto N
O:
	m.StepsLeft = b - 1
	bl = Fn6003(m, k, F)
	a = m.M
	b = m.StepsLeft
	af = 1
	bm = m.G1
	if bm == af {
		ah = k
		ai = F
		aj = af
		goto e
	}
	ag = bl
	goto P
Q:
	G = ag
	goto b
q:
	al = j - 1
	if al != 0 {
		g = al
		t = s
		goto c
	}
	l = 0
	u = e
	v = s
	goto d
r:
	am = 1
	if uint32(am) < uint32(g) {
		goto R
	}
	an = am
S:
	if an == g {
		au = g
		av = e
		O = t
		goto w
	}
	goto s
R:
	an = 2
	goto S
t:
	ao = 2
	bB = m.G1
	if bB == ao {
		goto T
	}
	w = l
	I = 1
	J = ao
U:
	bJ = m.G1
	if bJ == 2 {
		goto V
	}
	K = 0
W:
	bQ = m.G1
	ap = 0
	if base.B2i32(bQ == ap)|base.B2i32(K == ap) != 0 {
		goto X
	}
	L = w
Y:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(K == 1) != 0 {
		goto Z
	}
aa:
	bV = m.G1
	if bV == 0 {
		goto ab
	}
ac:
	at = 1
	b5 = m.G1
	if b5 == at {
		P = l
		Q = u
		R = v
		S = at
		goto a
	}
	goto u
T:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 12
	bF = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	bH = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(H)+8))
	w = bG
	I = bH
	J = bI
	goto U
f:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = as
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ar
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = J
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	goto ac
V:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	K = bP
	goto W
X:
	m.StepsLeft = b - 1
	bR = Fn10851(m, w, I, J)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		ar = w
		as = 0
		goto f
	}
	L = bR
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5257(m, L)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bU = m.G1
	if bU == aq {
		ar = L
		as = aq
		goto f
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aw = 1
	m.StepsLeft = b - 1
	b8 = Fn6591(m, c, n, x, O, aw)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == aw {
		P = au
		Q = av
		R = O
		S = 2
		goto a
	}
	ax = b8
	goto y
z:
	m.StepsLeft = b
	return ax
}
func Fn6518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aM = Fn6401(m, g)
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
	m.StepsLeft = b - 1
	aa = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aa
	aU = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	ab = Fn10856(m, aU)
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
	m.StepsLeft = b - 1
	ae = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ae
	aY = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	m.StepsLeft = b - 1
	aZ = Fn10831(m, aY)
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
	O = *(*int32)(unsafe.Add(a, _consts[42]))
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
	bq = Fn11072(m, R, H, I, J, K, u, P)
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
	bF = Fn6402(m, j, n, v)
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
	bY = *(*int32)(unsafe.Add(a, _consts[78]))
	X = bY
	goto T
U:
	as = 0
	m.StepsLeft = b - 1
	Fn5083(m, X, 25292998, as)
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
func Fn6539(m *base.Module, l0 int32, l1 int32) int32 {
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
	a8 = Fn7669(m, c, 5, 25250815, 3377)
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
	bd = Fn9629(m, t, l)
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
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bg != 0 {
		I = ad
		goto W
	}
	v = ad
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5083(m, v, 25258182, 0)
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
	Fn5083(m, I, 25221152, 0)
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
	bS = Fn7626(m, d)
	a = m.M
	b = m.StepsLeft
	O = bS
	goto ah
ai:
	am = 1
	m.StepsLeft = b - 1
	bU = Fn9531(m, O, d, am)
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
	Fn5653(m, e, f)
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
func Fn6547(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ba = Fn7669(m, c, 5, 25250815, 3377)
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
	bf = Fn9629(m, s, l)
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
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bi != 0 {
		J = ae
		goto X
	}
	u = ae
	goto R
S:
	m.StepsLeft = b - 1
	Fn5083(m, u, 25258182, 0)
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
	Fn5083(m, J, 25221152, 0)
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
	bU = Fn7626(m, d)
	a = m.M
	b = m.StepsLeft
	P = bU
	goto ai
aj:
	an = 1
	m.StepsLeft = b - 1
	bW = Fn9531(m, P, d, an)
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
	Fn5653(m, h, e)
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
func Fn6694(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn6646(m, n, h, v)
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
	Fn6646(m, g, q, c)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[32]))
	t = a1
	u = Z ^ i - Z
	goto G
H:
	D = 1
	m.StepsLeft = b - 1
	a3 = Fn4221(m, t, D, D)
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
func Fn6918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, G, H, g, I, J, K, L, N, j, c, k, l, d int32
	var O, P, Q, R, S, T, U, o, V, W, q, n, X, r, Y, s int32
	var h, e, t, Z, u, v, aa, w, ab, ac, x, y, f, ad, p, ae int32
	var af, z, ag, ah, A, B, C, ai, aj, ak, al, am, an, i, ao, ap int32
	var aq int32
	D = m.G1
	if D == 2 {
		goto d
	}
	j = l0
	c = l1
	k = l2
	l = l3
	d = l4
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	o = 0
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	h = k
	e = l
	t = l5
i:
	Z = m.G1
	if Z == 0 {
		goto j
	}
k:
	aa = m.G1
	w = 0
	if base.B2i32(aa == w)|base.B2i32(o == w) != 0 {
		goto l
	}
	x = e
m:
	y = c
	f = x
n:
	ad = m.G1
	if ad != 0 {
		goto o
	}
	p = base.B2i32(f == 0)
p:
	ae = m.G1
	if ae == 0 {
		goto q
	}
r:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
a:
	ah = m.G1
	if ah == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 20
	H = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = *(*int32)(unsafe.Add(a, uint32(g)+16))
	j = I
	c = J
	k = K
	l = L
	d = N
	goto e
c:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = C
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 20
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
	o = U
	goto g
h:
	if d != 0 {
		goto u
	}
	q = k
	n = l
v:
	X = *(*int32)(unsafe.Add(a, uint32(j+8)))
	r = X + 96
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
	if n&8291|l5 != 0 {
		goto w
	}
	s = n | 16
x:
	h = q
	e = s
	t = base.B2i32(32767 < uint32(c))
	goto i
u:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	q = W + k
	n = l | 32
	goto v
w:
	s = n
	goto x
j:
	if t != 0 {
		goto b
	}
	if 8191 < uint32(e) {
		goto b
	}
	if d != 0 {
		goto b
	}
	if !(7 < uint32(h)) {
		u = 1
		v = c<<17 | e<<4 | h<<(uint(u)%32)
		y = v
		f = v | u
		goto n
	}
b:
	goto k
l:
	m.StepsLeft = b - 1
	ab = Fn10956(m, c, e, h, d)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		A = c
		B = e
		C = 0
		goto c
	}
	x = ab
	goto m
o:
	p = y
	goto p
q:
	if p != 0 {
		goto a
	}
	if f&3 != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn5653(m, j, f)
	a = m.M
	b = m.StepsLeft
	z = 1
	ag = m.G1
	if ag == z {
		A = p
		B = f
		C = z
		goto c
	}
	goto a
t:
	m.StepsLeft = b
	return f
}
func Fn7056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	x = a5
	goto I
J:
	U = 0
	m.StepsLeft = b - 1
	Fn5083(m, x, 25287170, U)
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
	bm = *(*int32)(unsafe.Add(a, _consts[79]))
	k = bm
	goto r
s:
	m.StepsLeft = b - 1
	Fn5083(m, k, 25281440, d)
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
	bI = Fn4609(m, n)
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
	bL = *(*int32)(unsafe.Add(a, _consts[45]))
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
	bM = *(*int32)(unsafe.Add(a, uint32(ag<<4)+uint32(_consts[46])))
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
	cg = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	C = Fn4041(m, cg, B)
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
	Fn5113(m, 25184069, f)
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
func Fn7060(m *base.Module, l0 int32) {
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
	Fn5716(m, h)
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
	Fn5716(m, i)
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
	Fn5716(m, j)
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
	Fn5716(m, k)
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
	Fn5716(m, l)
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
	Fn5716(m, n)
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
	Fn5716(m, o)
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
func Fn7065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ai, aj, ak, al, am, r, an, ao, ap, j, d, g, aq, ar, as int32
	var at, au, av, aw, s, ax, k, ay, t, h, az, u, K, aA, aB, v int32
	var L, aC, aD, w, N, aE, aF, O, l, x, y, P, aG, aH, e, c int32
	var aI, Q, z, f, A, i, R, B, S, T, n, o, U, V, aJ, W int32
	var X, Y, aK, aL, aM, Z, aN, aO, p, C, aP, aa, aQ, aR, D, aS int32
	var E, F, aT, aU, ab, aV, aW, G, H, aX, aY, ac, aZ, ad, a0, a1 int32
	var ae, I, a2, af, ag, ah, a3, a4, a5, a6, a7, a8, J, a9, ba, bb int32
	q = 0
	ai = m.G1
	if ai == 2 {
		goto g
	}
	j = l0
	d = l1
	g = l2
h:
	aq = m.G1
	if aq == 2 {
		goto i
	}
	s = q
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	c = g
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
	X = q
	Y = q
n:
	aK = m.G1
	if aK == 0 {
		goto o
	}
	p = j
	C = d
p:
	aP = m.G1
	aa = 0
	if base.B2i32(aP == aa)|base.B2i32(s == aa) != 0 {
		goto q
	}
	D = C
r:
	aS = m.G1
	if aS == 0 {
		goto s
	}
	E = p
	F = D
t:
	aT = m.G1
	if aT == 0 {
		goto u
	}
	G = E
	H = F
v:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(s == 1) != 0 {
		goto w
	}
	ad = H
x:
	a0 = m.G1
	if base.B2i32(a0 == 0)&base.B2i32(G == ad) != 0 {
		I = c
		goto d
	}
b:
	a1 = m.G1
	if a1 != 0 {
		goto y
	}
	ae = 0
z:
	I = ae
d:
	a2 = m.G1
	if a2 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 12
	am = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+8))
	j = an
	d = ao
	g = ap
	goto h
e:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ah
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(J))) = af
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	m.StepsLeft = b
	return 0
i:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	s = aw
	goto j
k:
	k = 0
	ay = m.G0
	t = ay - 16
	if 174 < uint32(g) {
		goto B
	}
	h = g
C:
	if h == 0 {
		e = k
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[80]))
	if uint32(az) <= uint32(h) {
		e = k
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u
	K = u + 20
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(u+16))))
	if aA&1 == 0 {
		goto D
	}
	v = K
E:
	L = int32(uint32(h) >> 9)
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(aC) <= uint32(L) {
		l = k
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = *(*int32)(unsafe.Add(a, uint32(aD+L<<2)))
	if w == 0 {
		l = k
		goto f
	}
	N = w + 20
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if aE&1 == 0 {
		goto F
	}
	O = N
G:
	l = O + h&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = t + 12
	x = 0
	if l == x {
		e = x
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if y == 0 {
		e = x
		goto a
	}
	P = y + 16
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if aG&32 == 0 {
		e = P
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	e = aH
a:
	c = e
	goto l
B:
	h = int32(uint32(g) >> 4)
	goto C
D:
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	v = aB
	goto E
F:
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aF
	goto G
m:
	if d != 0 {
		W = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
		X = W
		Y = base.B2i32(W == 42)
		goto n
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if Q == 0 {
		goto H
	}
	z = 27755713
	f = c
	A = 9
	i = Q
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != R {
		n = f
		o = i
		goto c
	}
	if R == 0 {
		n = f
		o = i
		goto c
	}
	if A == 0 {
		n = f
		o = i
		goto c
	}
	B = 1
	S = f + B
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if T != 0 {
		z = z + B
		f = S
		A = A - B
		i = T
		goto I
	}
	n = S
	o = 0
c:
	U = n
	V = o
J:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if V-aJ != 0 {
		goto b
	}
	m.StepsLeft = b
	return c + 10
H:
	U = c
	V = 0
	goto J
o:
	if Y != 0 {
		E = j
		F = d
		goto t
	}
	if X != 19 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aL&8 == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+28)))
	Z = aM << 2
	aN = *(*int32)(unsafe.Add(a, uint32(j+84)))
	aO = *(*int32)(unsafe.Add(a, uint32(Z+aN-4)))
	p = aO
	C = Z
	goto p
q:
	m.StepsLeft = b - 1
	aQ = Fn9997(m, 25234490, 9)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		af = p
		ag = C
		ah = 0
		goto e
	}
	D = aQ
	goto r
s:
	if p != D {
		goto b
	}
	I = c
	goto d
u:
	aU = *(*int32)(unsafe.Add(a, uint32(F+16)))
	ab = aU << 2
	aV = *(*int32)(unsafe.Add(a, uint32(E+84)))
	aW = *(*int32)(unsafe.Add(a, uint32(ab+aV-4)))
	G = aW
	H = ab
	goto v
w:
	m.StepsLeft = b - 1
	aY = Fn9997(m, 25255598, 9)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aZ = m.G1
	if aZ == ac {
		af = G
		ag = H
		ah = ac
		goto e
	}
	ad = aY
	goto x
y:
	ae = c
	goto z
A:
	m.StepsLeft = b
	return I
}
func Fn7095(m *base.Module, l0 int32) int32 {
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
	aK = Fn7095(m, aJ)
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
	bY = Fn7095(m, bX)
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
	bD = Fn7095(m, bC)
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
	bi = Fn7095(m, bh)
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
	a2 = Fn7095(m, a1)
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
	a0 = Fn7095(m, aZ)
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
	aY = Fn7095(m, Q)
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
	bA = Fn7095(m, bz)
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
	by = Fn7095(m, bx)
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
	bw = Fn7095(m, ah)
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
	bV = Fn7095(m, bU)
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
	bT = Fn7095(m, bS)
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
	bR = Fn7095(m, as)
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
	cg = Fn7095(m, cf)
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
	ce = Fn7095(m, cd)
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
	cc = Fn7095(m, aF)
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
func Fn7176(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, Z, aa, ab, ac, ad, n, ae, af, ag, e, A, B, ah, ai, aj int32
	var ak, al, am, an, o, ao, ap, C, D, E, p, f, aq, ar, F, as int32
	var at, au, av, aw, G, ax, ay, q, h, az, aA, aB, aC, aD, aE, aF int32
	var H, aG, aH, I, aI, J, aJ, aK, aL, aM, aN, aO, aP, aQ, K, aR int32
	var aS, aT, aU, aV, aW, i, aX, r, aY, aZ, a0, a1, a2, s, a3, a4 int32
	var a5, j, L, N, a6, a7, a8, a9, ba, bb, bc, t, bd, be, c, u int32
	var bf, bg, k, d, v, bh, O, bi, bj, w, bk, l, x, bl, bm, P int32
	var bn, Q, bo, R, S, T, bp, bq, br, bs, bt, bu, y, bv, bw, bx int32
	var U, V, by, W, bz, X, Y, bA, bB, bC, bD, bE, bF, z, bG, bH int32
	var bI int32
	g = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	e = l0
	A = g
	B = g
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	o = g
g:
	ao = m.G1
	if ao == 0 {
		goto h
	}
	E = g
	p = A
	f = B
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
k:
	ar = m.G1
	F = 0
	if base.B2i32(ar == F)|base.B2i32(o == F) != 0 {
		goto l
	}
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	i = e
q:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
	W = i
s:
	bz = m.G1
	if bz == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	e = ae
	A = ag
	B = af
	goto e
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = Y
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(z))) = X
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 12
	m.StepsLeft = b
	return 0
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	o = an
	goto g
h:
	ap = m.G0
	C = ap - 16
	m.G0 = C
	D = e - 1
	E = base.B2i32(uint32(D) < 14)
	p = D
	f = C
	goto i
j:
	if E != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto k
l:
	as = m.G1
	if as == 2 {
		goto u
	}
	q = 25296127
	h = f
v:
	az = m.G1
	if az == 2 {
		goto w
	}
	H = 0
x:
	aG = m.G1
	if aG == 0 {
		goto y
	}
z:
	aI = m.G1
	J = 0
	if base.B2i32(aI == J)|base.B2i32(H == J) != 0 {
		goto A
	}
B:
	aK = m.G1
	if aK == 0 {
		goto C
	}
D:
	aU = m.G1
	if aU == 1 {
		X = e
		Y = 0
		goto a
	}
	goto m
u:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 8
	aw = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = *(*int32)(unsafe.Add(a, uint32(G)+4))
	q = ax
	h = ay
	goto v
E:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = h
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 8
	goto D
w:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	H = aF
	goto x
y:
	aH = m.G0
	I = aH - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = h
	goto z
A:
	m.StepsLeft = b - 1
	Fn5111(m, q, h)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto E
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i = p*18 + 27760880
	goto q
r:
	r = 0
	aY = m.G1
	if aY == 2 {
		goto F
	}
	j = i
	L = r
	N = r
G:
	a6 = m.G1
	if a6 == 2 {
		goto H
	}
	t = r
I:
	bd = m.G1
	if bd == 0 {
		goto J
	}
	k = j
	d = L
	v = N
K:
	bh = m.G1
	O = 0
	if base.B2i32(bh == O)|base.B2i32(t == O) != 0 {
		goto L
	}
	w = k
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
	l = w
	x = v
O:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(t == 1) != 0 {
		goto P
	}
	Q = l
Q:
	bo = m.G1
	if bo == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	V = 1
	by = m.G1
	if by == V {
		X = i
		Y = V
		goto a
	}
	W = U
	goto s
F:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 12
	a2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = a3
	L = a5
	N = a4
	goto G
c:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = T
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(y))) = R
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = S
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 12
	U = 0
	goto b
H:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	t = bc
	goto I
J:
	be = m.G0
	c = be - 32
	m.G0 = c
	m.StepsLeft = b - 1
	u = Fn12728(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	bf = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bf
	bg = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(bg)
	k = c + 4
	d = c
	v = u
	goto K
L:
	m.StepsLeft = b - 1
	bi = Fn9528(m, k)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		R = k
		S = v
		T = 0
		goto c
	}
	w = bi
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	l = d + 4
	x = d + 30
	goto O
P:
	m.StepsLeft = b - 1
	bm = Fn9502(m, 28512176, l, x)
	a = m.M
	b = m.StepsLeft
	P = 1
	bn = m.G1
	if bn == P {
		R = l
		S = x
		T = P
		goto c
	}
	Q = bm
	goto Q
R:
	m.G0 = d + 32
	U = Q
	goto b
t:
	m.G0 = f + 16
	m.StepsLeft = b
	return W
}
func Fn7250(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, H, I, J, K, L, h, N, O, P, Q, d, x, y, z, R int32
	var S, T, U, V, W, X, e, Y, A, Z, aa, c, i, f, ab, B int32
	var ac, ad, C, ae, D, af, j, k, ag, ah, E, ai, aj, ak, t, al int32
	var F, G, l, n, u, am, an, ao, ap, aq, v, w, ar, as, at, au int32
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
	c = x
	i = y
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
	n = c
	u = k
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
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = N
	x = Q
	y = P
	z = O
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
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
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
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(A+36)))
	aa = *(*int32)(unsafe.Add(a, uint32(d+4)))
	c = aa
	i = Z
	f = A
	goto g
h:
	m.StepsLeft = b - 1
	ac = Fn4081(m, i)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		o = d
		p = c
		q = i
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
	ah = Fn4031(m, c, k)
	a = m.M
	b = m.StepsLeft
	E = 1
	ai = m.G1
	if ai == E {
		o = j
		p = c
		q = k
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
	n = F<<(uint(G)%32) - G
	u = t
	goto o
w:
	F = int32(uint32(t)>>15) & 127
	goto x
p:
	m.StepsLeft = b - 1
	Fn7291(m, f, l, n)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		o = l
		p = n
		q = u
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
	as = Fn4080(m, v, w)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		o = v
		p = w
		q = u
		r = 3
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return 2
}
func Fn7445(m *base.Module, l0 int32, l1 int32) int32 {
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
	al = float64(0)
	J = I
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
	H = al
	w = J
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
	al = bB
	J = as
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
	L = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	aD = *(*int32)(unsafe.Add(a, _consts[83]))
	h = L
	i = aD
	H = G
	w = v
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
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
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
	a3 = Fn5646(m, n, j, k, S, l, B)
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
	Fn5647(m, c)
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
	Fn10611(m, d)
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
func Fn7489(m *base.Module, l0 int32) int32 {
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
	a7 = *(*int32)(unsafe.Add(a, _consts[32]))
	o = a7
	p = ae ^ h - ae
	goto H
I:
	A = 1
	m.StepsLeft = b - 1
	a9 = Fn4221(m, o, A, A)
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
	br = Fn4295(m, c, 3)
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
	s = 3592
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
	bO = Fn5698(m, t)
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
	bR = Fn5304(m)
	a = m.M
	b = m.StepsLeft
	N = bR
	goto X
Y:
	m.StepsLeft = b - 1
	bT = Fn10257(m, s, H, L, I, 0, N)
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
func Fn7500(m *base.Module, l0 int32, l1 int32) int32 {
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
	bJ = Fn7497(m, d, k)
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
	T = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = T
	aL = *(*int32)(unsafe.Add(a, _consts[83]))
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
	bb = Fn5646(m, v, s, t, Y, u, G)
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
	Fn5647(m, e)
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
	Fn10611(m, c)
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
func Fn7551(m *base.Module, l0 int32) int32 {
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
	a7 = *(*int32)(unsafe.Add(a, _consts[32]))
	o = a7
	p = ae ^ h - ae
	goto H
I:
	A = 1
	m.StepsLeft = b - 1
	a9 = Fn4221(m, o, A, A)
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
	br = Fn4300(m, c, 3)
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
	s = 3592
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
	bO = Fn5698(m, t)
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
	bR = Fn5304(m)
	a = m.M
	b = m.StepsLeft
	N = bR
	goto X
Y:
	m.StepsLeft = b - 1
	bT = Fn10257(m, s, H, L, I, 0, N)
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
func Fn7839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	R = Fn7413(m, j, 88, 64, 4)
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
func Fn7851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	R = Fn7413(m, j, 6, 64, 4)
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
func Fn7858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Z = Fn7413(m, q, i, 36, 4)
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
func Fn7902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, v, w, x, y, z, c, A, B, C, D, E, F, G, g, k int32
	var l, f, h, i, o, H, I, J, K, L, N, O, p, P, Q, j int32
	var R, q, r, S, T, b, U, s, t, V, W, X, Y, Z, aa, ab int32
	var ac, d, ad, ae, af int32
	var u, ag, ah, ai, aj, ak, al int64
	n = 0
	v = m.G1
	if v == 2 {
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
	H = m.G1
	if H == 2 {
		goto c
	}
	p = n
d:
	P = m.G1
	if P == 0 {
		goto e
	}
	j = o
f:
	R = m.G1
	q = 0
	if base.B2i32(R == q)|base.B2i32(p == q) != 0 {
		goto g
	}
	b = j
h:
	U = m.G1
	if U == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 28
	z = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = A
	k = B
	l = C
	f = D
	h = E
	i = F
	o = G
	goto b
j:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 28
	m.StepsLeft = e
	return 0
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	p = O
	goto d
e:
	Q = *(*int32)(unsafe.Add(a, uint32(g+204)))
	j = Q
	goto f
g:
	r = 4
	m.StepsLeft = e - 1
	S = Fn7413(m, j, r, 64, r)
	a = m.M
	e = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto j
	}
	b = S
	goto h
i:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = u
	*(*int64)(unsafe.Add(a, uint32(b+12))) = u
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 1024
	ag = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ah
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	s = g + 208
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = t
	*(*int32)(unsafe.Add(a, uint32(s))) = t + 1
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = V&32767 | W<<15
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b+56))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b+48))) = al
	m.StepsLeft = e
	return b
}
func Fn7910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, v, w, x, y, e, z, A, B, f, d, b, C, D, E, F int32
	var G, H, I, i, J, K, j, k, l, L, N, n, o, p, O, P int32
	var Q, q, r, s, R, S, g, T, t, U, V, W, X, Y, Z, aa int32
	var ab, h, ac, ad, ae int32
	var af, ag int64
	u = m.G1
	if u == 2 {
		goto a
	}
	f = l0
	d = l1
	b = l5
b:
	C = m.G1
	if C == 2 {
		goto c
	}
	i = 0
d:
	J = m.G1
	if J == 0 {
		goto e
	}
	g = d
f:
	T = m.G1
	t = 0
	if base.B2i32(T == t)|base.B2i32(i == t) != 0 {
		goto g
	}
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 12
	y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = z
	d = A
	b = B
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
	h = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 12
	m.StepsLeft = c
	return 0
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = I
	goto d
e:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b - -64))))
	if K&4 != 0 {
		goto k
	}
	j = l3
l:
	k = 0
	if d == k {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+32)))
	N = *(*int32)(unsafe.Add(a, uint32(d+28)))
	n = L
	o = N
n:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = n
	*(*int32)(unsafe.Add(a, uint32(b+32))) = o
	if l4 == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(l4+24)))
	P = *(*int32)(unsafe.Add(a, uint32(l4+28)))
	Q = *(*int32)(unsafe.Add(a, uint32(l4+32)))
	q = P
	r = O
	s = Q
p:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+44))) = j
	*(*int32)(unsafe.Add(a, uint32(b+40))) = r
	*(*int32)(unsafe.Add(a, uint32(b+28))) = s
	*(*int32)(unsafe.Add(a, uint32(b+36))) = q
	af = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ag
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R&32767 | S<<15
	m.StepsLeft = c
	return b
q:
	g = b + 4
	goto f
k:
	if l3 != 0 {
		goto q
	}
	j = 42
	goto l
m:
	l = 0
	n = l
	o = l
	goto n
o:
	p = 0
	q = k
	r = p
	s = p
	goto p
g:
	m.StepsLeft = c - 1
	Fn7821(m, f, g, 25179066)
	a = m.M
	c = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto j
	}
	goto h
i:
	m.StepsLeft = c
	return b
}
func Fn8176(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, Q, R, S, T, U, s, V, W, t, u, X, Y, Z, aa, ab int32
	var ac, ad, i, ae, af, j, v, w, f, k, x, l, y, ag, n, z int32
	var A, o, ah, d, c, B, p, C, ai, D, aj, E, ak, al, F, am int32
	var G, H, I, an, ao, g, ap, J, K, aq, ar, q, as, h, at, au int32
	var r, av, L, aw, ax, N, O, ay, az, aA, aB, aC, aD, P, aE, aF int32
	var aG int32
	e = 0
	Q = m.G1
	if Q == 2 {
		goto e
	}
	t = l0
	u = e
f:
	X = m.G1
	if X == 2 {
		goto g
	}
	i = e
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	c = t
	B = e
	p = u
	C = e
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
	g = c
l:
	ap = m.G1
	J = 0
	if base.B2i32(ap == J)|base.B2i32(i == J) != 0 {
		goto m
	}
	q = g
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	h = q
c:
	at = m.G1
	if at == 0 {
		goto p
	}
	r = h
q:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
s:
	ax = m.G1
	if ax == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 8
	U = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	W = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = V
	u = W
	goto f
d:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = O
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(P))) = N
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = p
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 8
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
	i = ad
	goto h
i:
	af = m.G0
	j = af - 16
	m.G0 = j
	v = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(v+8)))
	f = 0
	k = *(*int32)(unsafe.Add(a, uint32(w+16)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = x & 2147418113
	if l == 858980353 {
		d = f
		goto a
	}
	if l == 1145307137 {
		d = f
		goto a
	}
	if x&2 == 0 {
		goto u
	}
	A = k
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
	ah = *(*int32)(unsafe.Add(a, uint32(A-4)))
	d = ah
a:
	c = d
	B = w
	p = j
	C = base.B2i32(d == 0)
	goto j
u:
	y = k
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(y-4)))
	n = ag & -4
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z&2 == 0 {
		y = n
		goto w
	}
	A = n
	o = z & 2147418113
	goto v
k:
	if C != 0 {
		goto b
	}
	D = c & 3
	switch D - 1 {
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
	if D == 0 {
		goto y
	}
z:
	E = c + 20
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if ak&1 != 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	F = al
B:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	G = am & 2
	if G == 0 {
		h = G
		goto c
	}
b:
	ao = *(*int32)(unsafe.Add(a, _consts[65]))
	g = ao
	goto l
x:
	H = *(*int32)(unsafe.Add(a, uint32(c&-4+4)))
	I = *(*int32)(unsafe.Add(a, uint32(B+44)))
	an = base.B2i32(H != I)
	if H != I {
		h = an
		goto c
	}
	goto b
y:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&31 == 20 {
		goto b
	}
	goto z
A:
	F = E
	goto B
m:
	K = 1
	m.StepsLeft = b - 1
	aq = Fn8100(m, g, K)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == K {
		N = g
		O = 0
		goto d
	}
	q = aq
	goto n
o:
	m.G0 = p + 16
	m.StepsLeft = b
	return q
p:
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	r = au
	goto q
r:
	m.StepsLeft = b - 1
	Fn5083(m, r, 25244034, 0)
	a = m.M
	b = m.StepsLeft
	L = 1
	aw = m.G1
	if aw == L {
		N = r
		O = L
		goto d
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ac = Fn8245(m, p, b, h)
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
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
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
		f = 28510708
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
	B = 28512220
I:
	f = B
	goto a
G:
	f = 28510704
	goto a
F:
	f = 28510700
	goto a
H:
	B = 28510636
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
	Fn5083(m, l, 25387620, k)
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
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	t = ap
	goto x
y:
	m.StepsLeft = c - 1
	Fn5083(m, t, 25388715, d)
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
func Fn8276(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, bb, bc, bd, be, bf, aa, bg, bh, bi, n, g, aw, bj, bk, bl int32
	var bm, bn, bo, bp, i, bq, J, br, K, h, bs, bt, c, bu, bv, ax int32
	var ab, bw, bx, by, bz, bA, ay, bB, bC, o, az, bD, bE, bF, bG, bH int32
	var bI, bJ, j, bK, bL, ac, aA, bM, d, aB, bN, aC, bO, aD, bP, bQ int32
	var L, bR, bS, bT, aE, bU, ad, bV, bW, N, p, bX, aF, bY, bZ, O int32
	var b0, b1, b2, ae, aG, b3, b4, b5, q, r, s, b6, b7, b8, b9, ca int32
	var cb, aH, cc, cd, ce, cf, cg, ch, t, ci, P, cj, af, ck, cl, cm int32
	var cn, co, aI, cp, cq, u, aJ, cr, cs, ct, cu, cv, cw, cx, k, cy int32
	var cz, ag, aK, cA, e, aL, cB, aM, cC, aN, cD, cE, Q, cF, cG, cH int32
	var aO, cI, ah, cJ, cK, R, v, cL, aP, cM, cN, S, cO, cP, cQ, ai int32
	var aQ, cR, cS, cT, w, x, y, cU, cV, cW, cX, cY, cZ, aR, c0, c1 int32
	var c2, aS, c3, c4, T, c5, c6, c7, aT, U, V, z, c8, aj, c9, da int32
	var db, dc, dd, aU, de, df, A, aV, dg, dh, di, dj, dk, dl, dm, l int32
	var dn, do, ak, aW, dp, f, aX, dq, aY, dr, aZ, ds, dt, W, du, dv int32
	var dw, a0, dx, al, dy, dz, X, B, dA, a1, dB, dC, Y, dD, dE, dF int32
	var am, a2, dG, dH, dI, C, D, E, dJ, dK, dL, dM, dN, dO, a3, dP int32
	var dQ, dR, dS, dT, an, a4, a5, dU, a6, dV, dW, dX, dY, dZ, ao, d0 int32
	var d1, d2, Z, ap, aq, d3, d4, d5, d6, d7, d8, d9, ar, ea, a7, eb int32
	var ec, as, ed, a8, ee, ef, a9, ba, eg, eh, ei, ej, ek, el, at, em int32
	var en, eo, ep, eq, F, G, H, I, er, es, et, eu, ev, ew, au, ex int32
	var ey, ez int32
	av = 0
	bb = m.G1
	if bb == 2 {
		goto g
	}
	n = l0
	g = l1
	aw = av
h:
	bj = m.G1
	if bj == 2 {
		goto i
	}
	i = av
j:
	bq = m.G1
	if bq != 0 {
		goto k
	}
	J = base.B2i32(2 <= uint32(n))
l:
	br = m.G1
	if br == 0 {
		goto m
	}
	K = n
	h = J
n:
	bs = m.G1
	if bs == 0 {
		goto o
	}
	c = K
p:
	bu = m.G1
	if bu == 0 {
		goto q
	}
r:
	bv = m.G1
	ax = 0
	if base.B2i32(bv == ax)|base.B2i32(i == ax) != 0 {
		goto s
	}
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
v:
	ch = m.G1
	if ch != 0 {
		goto w
	}
	t = base.B2i32(c&1 == 0)
x:
	ci = m.G1
	if ci == 0 {
		goto y
	}
	P = c
z:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
B:
	c4 = m.G1
	if c4 == 0 {
		goto C
	}
	T = P
D:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(i == 2) != 0 {
		goto E
	}
	aT = h
F:
	U = T
	V = t
	z = aT
e:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
H:
	dT = m.G1
	if dT == 0 {
		goto I
	}
	an = U
	a4 = V
	a5 = z
J:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
L:
	eq = m.G1
	if eq == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 12
	bf = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	bh = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	n = bg
	g = bi
	aw = bh
	goto h
a:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = I
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(au))) = F
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = H
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 12
	m.StepsLeft = b
	return 0
i:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	i = bp
	goto j
k:
	J = aw
	goto l
m:
	if J != 0 {
		an = n
		a4 = g
		a5 = J
		goto J
	}
	K = base.B2i32(n != 1)
	h = 0
	goto n
o:
	if K != 0 {
		U = K
		V = g
		z = h
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	c = bt
	goto p
q:
	switch c {
	case 0:
	default:
		goto v
	case 6:
		U = c
		V = g
		z = h
		goto e
	}
	goto r
s:
	ab = 0
	bw = m.G1
	if bw == 2 {
		goto N
	}
	o = 1
	az = ab
O:
	bD = m.G1
	if bD == 2 {
		goto P
	}
	j = ab
Q:
	bK = m.G1
	if bK == 0 {
		goto R
	}
	d = az
	aB = ab
S:
	bN = m.G1
	aC = 0
	if aB&base.B2i32(bN == aC) == aC {
		goto T
	}
	ae = o
	aG = d
U:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(j == 4) != 0 {
		goto V
	}
W:
	b5 = m.G1
	if b5 == 0 {
		goto X
	}
Y:
	cf = m.G1
	if cf == 1 {
		F = c
		G = g
		H = h
		I = 0
		goto a
	}
	goto t
N:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(ay)))
	bC = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	o = bB
	az = bC
	goto O
b:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = s
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = q
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = r
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 8
	goto Y
P:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	j = bJ
	goto Q
R:
	bL = m.G0
	ac = bL - 16
	m.G0 = ac
	m.StepsLeft = b - 1
	aA = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aA
	bM = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	d = ac
	aB = base.B2i32(bM == 0)
	goto S
T:
	bO = m.G1
	aD = 0
	if base.B2i32(bO == aD)|base.B2i32(j == aD) != 0 {
		goto Z
	}
	L = o
aa:
	bR = m.G1
	if bR == 0 {
		goto ab
	}
ac:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(j == 1) != 0 {
		goto ad
	}
	ad = L
ae:
	bV = m.G1
	if bV == 0 {
		goto af
	}
	N = ad
	p = d
ag:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(j == 2) != 0 {
		goto ah
	}
	O = N
ai:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(j == 3) != 0 {
		goto aj
	}
ak:
	b2 = m.G1
	if b2 == 0 {
		goto al
	}
	ae = O
	aG = p
	goto U
Z:
	m.StepsLeft = b - 1
	bP = Fn8242(m, o)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		q = o
		r = d
		s = 0
		goto b
	}
	L = bP
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	goto ac
ad:
	m.StepsLeft = b - 1
	bT = Fn8275(m, 25183021)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bU = m.G1
	if bU == aE {
		q = L
		r = d
		s = aE
		goto b
	}
	ad = bT
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	bW = *(*int32)(unsafe.Add(a, _consts[2]))
	N = d + 4
	p = bW
	goto ag
ah:
	aF = 2
	m.StepsLeft = b - 1
	bY = Fn7660(m, aF, N, p)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		q = N
		r = p
		s = aF
		goto b
	}
	O = bY
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5257(m, O)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		q = O
		r = p
		s = 3
		goto b
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn5274(m, ae)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		q = ae
		r = aG
		s = 4
		goto b
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	t = g
	goto x
y:
	if t != 0 {
		T = c
		goto D
	}
	P = c >> 1
	goto z
A:
	af = 0
	ck = m.G1
	if ck == 2 {
		goto am
	}
	u = P
	aJ = af
an:
	cr = m.G1
	if cr == 2 {
		goto ao
	}
	k = af
ap:
	cy = m.G1
	if cy == 0 {
		goto aq
	}
	e = aJ
	aL = af
ar:
	cB = m.G1
	aM = 0
	if aL&base.B2i32(cB == aM) == aM {
		goto as
	}
	ai = u
	aQ = e
at:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(k == 4) != 0 {
		goto au
	}
av:
	cT = m.G1
	if cT == 0 {
		goto aw
	}
ax:
	aS = 1
	c3 = m.G1
	if c3 == aS {
		F = P
		G = t
		H = h
		I = aS
		goto a
	}
	goto B
am:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aI)))
	cq = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	u = cp
	aJ = cq
	goto an
c:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = y
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = w
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = x
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	goto ax
ao:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	k = cx
	goto ap
aq:
	cz = m.G0
	ag = cz - 16
	m.G0 = ag
	m.StepsLeft = b - 1
	aK = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aK
	cA = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	e = ag
	aL = base.B2i32(cA == 0)
	goto ar
as:
	cC = m.G1
	aN = 0
	if base.B2i32(cC == aN)|base.B2i32(k == aN) != 0 {
		goto ay
	}
	Q = u
az:
	cF = m.G1
	if cF == 0 {
		goto aA
	}
aB:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(k == 1) != 0 {
		goto aC
	}
	ah = Q
aD:
	cJ = m.G1
	if cJ == 0 {
		goto aE
	}
	R = ah
	v = e
aF:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(k == 2) != 0 {
		goto aG
	}
	S = R
aH:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(k == 3) != 0 {
		goto aI
	}
aJ:
	cQ = m.G1
	if cQ == 0 {
		goto aK
	}
	ai = S
	aQ = v
	goto at
ay:
	m.StepsLeft = b - 1
	cD = Fn8242(m, u)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		w = u
		x = e
		y = 0
		goto c
	}
	Q = cD
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	goto aB
aC:
	m.StepsLeft = b - 1
	cH = Fn8275(m, 25183021)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cI = m.G1
	if cI == aO {
		w = Q
		x = e
		y = aO
		goto c
	}
	ah = cH
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ah
	cK = *(*int32)(unsafe.Add(a, _consts[2]))
	R = e + 4
	v = cK
	goto aF
aG:
	aP = 2
	m.StepsLeft = b - 1
	cM = Fn7660(m, aP, R, v)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		w = R
		x = v
		y = aP
		goto c
	}
	S = cM
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5257(m, S)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		w = S
		x = v
		y = 3
		goto c
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn5274(m, ai)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		w = ai
		x = aQ
		y = 4
		goto c
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	c6 = Fn7454(m, T)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		F = T
		G = t
		H = h
		I = 2
		goto a
	}
	aT = c6
	goto F
G:
	aj = 0
	c9 = m.G1
	if c9 == 2 {
		goto aL
	}
	A = z
	aV = aj
aM:
	dg = m.G1
	if dg == 2 {
		goto aN
	}
	l = aj
aO:
	dn = m.G1
	if dn == 0 {
		goto aP
	}
	f = aV
	aX = aj
aQ:
	dq = m.G1
	aY = 0
	if aX&base.B2i32(dq == aY) == aY {
		goto aR
	}
	am = A
	a2 = f
aS:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(l == 4) != 0 {
		goto aT
	}
aU:
	dI = m.G1
	if dI == 0 {
		goto aV
	}
aW:
	dS = m.G1
	if dS == 1 {
		F = U
		G = V
		H = z
		I = 3
		goto a
	}
	goto H
aL:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aU)))
	df = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	A = de
	aV = df
	goto aM
d:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = E
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = C
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = D
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 8
	goto aW
aN:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	l = dm
	goto aO
aP:
	do = m.G0
	ak = do - 16
	m.G0 = ak
	m.StepsLeft = b - 1
	aW = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aW
	dp = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	f = ak
	aX = base.B2i32(dp == 0)
	goto aQ
aR:
	dr = m.G1
	aZ = 0
	if base.B2i32(dr == aZ)|base.B2i32(l == aZ) != 0 {
		goto aX
	}
	W = A
aY:
	du = m.G1
	if du == 0 {
		goto aZ
	}
a0:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(l == 1) != 0 {
		goto a1
	}
	al = W
a2:
	dy = m.G1
	if dy == 0 {
		goto a3
	}
	X = al
	B = f
a4:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(l == 2) != 0 {
		goto a5
	}
	Y = X
a6:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(l == 3) != 0 {
		goto a7
	}
a8:
	dF = m.G1
	if dF == 0 {
		goto a9
	}
	am = Y
	a2 = B
	goto aS
aX:
	m.StepsLeft = b - 1
	ds = Fn8242(m, A)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		C = A
		D = f
		E = 0
		goto d
	}
	W = ds
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = W
	goto a0
a1:
	m.StepsLeft = b - 1
	dw = Fn8275(m, 25183021)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	dx = m.G1
	if dx == a0 {
		C = W
		D = f
		E = a0
		goto d
	}
	al = dw
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al
	dz = *(*int32)(unsafe.Add(a, _consts[2]))
	X = f + 4
	B = dz
	goto a4
a5:
	a1 = 2
	m.StepsLeft = b - 1
	dB = Fn7660(m, a1, X, B)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		C = X
		D = B
		E = a1
		goto d
	}
	Y = dB
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5257(m, Y)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		C = Y
		D = B
		E = 3
		goto d
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	m.StepsLeft = b - 1
	Fn5274(m, am)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		C = am
		D = a2
		E = 4
		goto d
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	a6 = 0
	dV = m.G1
	if dV == 2 {
		goto ba
	}
	Z = an
	ap = a6
	aq = 1
bb:
	d3 = m.G1
	if d3 == 2 {
		goto bc
	}
	ar = a6
bd:
	ea = m.G1
	a7 = 0
	if base.B2i32(ea == a7)|base.B2i32(ar == a7) != 0 {
		goto be
	}
	as = Z
bf:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(ar == 1) != 0 {
		goto bg
	}
bh:
	ef = m.G1
	if ef == 0 {
		goto bi
	}
bj:
	ep = m.G1
	if ep == 1 {
		F = an
		G = a4
		H = a5
		I = 4
		goto a
	}
	goto L
ba:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 12
	dZ = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	d1 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	Z = d0
	ap = d1
	aq = d2
	goto bb
f:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ba
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a9
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 12
	goto bj
bc:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ar = d9
	goto bd
be:
	m.StepsLeft = b - 1
	eb = Fn10851(m, Z, ap, aq)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		a9 = Z
		ba = 0
		goto f
	}
	as = eb
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn5257(m, as)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	ee = m.G1
	if ee == a8 {
		a9 = as
		ba = a8
		goto f
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
M:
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
	var ab, ac, ad, ae, af, v, ag, ah, ai, g, d, I, aj, ak, al, am int32
	var an, ao, ap, e, aq, o, ar, J, p, w, as, at, c, f, au, av int32
	var K, aw, ax, ay, az, aA, aB, aC, x, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, L, aL, aM, aN, aO, aP, aQ, aR, N, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, h, a0, q, a1, a2, a3, a4, a5, a6, a7, a8, y, a9, ba int32
	var bb, bc, bd, be, bf, bg, O, bh, bi, bj, bk, bl, bm, bn, P, bo int32
	var bp, bq, br, bs, Q, bt, bu, r, bv, bw, bx, R, s, t, i, by int32
	var bz, bA, bB, bC, bD, bE, bF, z, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var S, bO, bP, bQ, bR, bS, bT, bU, T, bV, bW, bX, bY, bZ, b0, b1 int32
	var A, U, V, b2, W, b3, b4, b5, b6, b7, B, b8, b9, ca, u, C int32
	var D, cb, cc, cd, ce, cf, cg, ch, E, ci, X, cj, ck, F, cl, Y int32
	var cm, cn, Z, aa, co, cp, cq, cr, cs, ct, G, cu, cv, cw, cx, cy int32
	var j, k, l, n, cz, cA, cB, cC, cD, cE, H, cF, cG, cH int32
	ab = m.G1
	if ab == 2 {
		goto d
	}
	g = l0
	d = l1
	I = l2
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	e = 0
g:
	aq = m.G1
	if aq != 0 {
		goto h
	}
	o = base.B2i32(2 <= uint32(g))
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	p = g
	w = o
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	c = p
	f = w
m:
	au = m.G1
	if au == 0 {
		goto n
	}
o:
	av = m.G1
	K = 0
	if base.B2i32(av == K)|base.B2i32(e == K) != 0 {
		goto p
	}
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
s:
	aZ = m.G1
	if aZ != 0 {
		goto t
	}
	h = base.B2i32(c&1 == 0)
u:
	a0 = m.G1
	if a0 == 0 {
		goto v
	}
	q = c
w:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	bu = m.G1
	if bu == 0 {
		goto z
	}
	r = q
A:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	R = f
C:
	s = r
	t = h
	i = R
b:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
E:
	b1 = m.G1
	if b1 == 0 {
		goto F
	}
	A = s
	U = t
	V = i
G:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	cy = m.G1
	if cy == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(v)+8))
	g = ag
	d = ah
	I = ai
	goto e
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = n
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = l
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 12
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
	e = ap
	goto g
h:
	o = I
	goto i
j:
	if o != 0 {
		A = g
		U = d
		V = o
		goto G
	}
	J = 1
	p = base.B2i32(g != J)
	w = J
	goto k
l:
	if p != 0 {
		s = p
		t = d
		i = w
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	c = at
	f = 0
	goto m
n:
	switch c {
	case 0:
	default:
		goto s
	case 6:
		s = c
		t = d
		i = f
		goto b
	}
	goto o
p:
	aw = m.G1
	if aw == 2 {
		goto K
	}
	x = 1
L:
	aD = m.G1
	aE = m.G1
	if aE == 2 {
		goto M
	}
	L = 0
N:
	if base.B2i32(aD == 0)|base.B2i32(L == 0) != 0 {
		goto O
	}
P:
	aM = m.G1
	if aM == 0 {
		goto Q
	}
R:
	aX = m.G1
	if aX == 1 {
		j = c
		k = d
		l = f
		n = 0
		goto a
	}
	goto q
K:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	x = aC
	goto L
S:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + N
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = x
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + N
	goto R
M:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	L = aK
	goto N
O:
	m.StepsLeft = b - 1
	Fn12530(m, x)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto S
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h = d
	goto u
v:
	if h != 0 {
		r = c
		goto A
	}
	q = c >> 1
	goto w
x:
	a2 = m.G1
	if a2 == 2 {
		goto T
	}
	y = q
U:
	a9 = m.G1
	ba = m.G1
	if ba == 2 {
		goto V
	}
	O = 0
W:
	if base.B2i32(a9 == 0)|base.B2i32(O == 0) != 0 {
		goto X
	}
Y:
	bi = m.G1
	if bi == 0 {
		goto Z
	}
aa:
	Q = 1
	bt = m.G1
	if bt == Q {
		j = q
		k = h
		l = f
		n = Q
		goto a
	}
	goto y
T:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	y = a8
	goto U
ab:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + P
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = y
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + P
	goto aa
V:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	O = bg
	goto W
X:
	m.StepsLeft = b - 1
	Fn12530(m, y)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	bw = Fn7454(m, r)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		j = r
		k = h
		l = f
		n = 2
		goto a
	}
	R = bw
	goto C
D:
	bz = m.G1
	if bz == 2 {
		goto ac
	}
	z = i
ad:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto ae
	}
	S = 0
af:
	if base.B2i32(bG == 0)|base.B2i32(S == 0) != 0 {
		goto ag
	}
ah:
	bP = m.G1
	if bP == 0 {
		goto ai
	}
aj:
	b0 = m.G1
	if b0 == 1 {
		j = s
		k = t
		l = i
		n = 3
		goto a
	}
	goto E
ac:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	z = bF
	goto ad
ak:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + T
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = z
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + T
	goto aj
ae:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	S = bN
	goto af
ag:
	m.StepsLeft = b - 1
	Fn12530(m, z)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto ak
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	W = 0
	b3 = m.G1
	if b3 == 2 {
		goto al
	}
	u = A
	C = W
	D = 1
am:
	cb = m.G1
	if cb == 2 {
		goto an
	}
	E = W
ao:
	ci = m.G1
	X = 0
	if base.B2i32(ci == X)|base.B2i32(E == X) != 0 {
		goto ap
	}
	F = u
aq:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(E == 1) != 0 {
		goto ar
	}
as:
	cn = m.G1
	if cn == 0 {
		goto at
	}
au:
	cx = m.G1
	if cx == 1 {
		j = A
		k = U
		l = V
		n = 4
		goto a
	}
	goto I
al:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 12
	b7 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	b9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(B)+8))
	u = b8
	C = b9
	D = ca
	goto am
c:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aa
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 12
	goto au
an:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	E = ch
	goto ao
ap:
	m.StepsLeft = b - 1
	cj = Fn10851(m, u, C, D)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		Z = u
		aa = 0
		goto c
	}
	F = cj
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5257(m, F)
	a = m.M
	b = m.StepsLeft
	Y = 1
	cm = m.G1
	if cm == Y {
		Z = F
		aa = Y
		goto c
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8381(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aA, aB, aC, aD, aE, e, aF, aG, aH, aI, aJ, w, W, x, y int32
	var X, aK, aL, aM, aN, aO, aP, aQ, z, aR, aS, A, Y, Z, B, f int32
	var aa, aT, C, D, E, F, n, G, H, aU, ab, d, aV, aW, aX, aY int32
	var aZ, g, a0, a1, a2, a3, a4, ac, ad, ae, I, o, a5, a6, a7, a8 int32
	var a9, ba, bb, p, bc, bd, af, be, bf, h, q, r, bg, ag, bh, ah int32
	var bi, bj, J, bk, s, bl, ai, t, bm, bn, aj, bo, i, bp, ak, al int32
	var K, L, bq, br, bs, am, bt, an, bu, N, O, P, Q, bv, bw, bx int32
	var by, bz, bA, j, bB, bC, bD, ao, bE, u, bF, R, ap, aq, S, v int32
	var bG, ar, k, as, bH, bI, at, T, bJ, bK, U, bL, bM, au, bN, bO int32
	var V, bP, bQ, av, aw, ax, ay, az, bR, bS, bT, bU, bV, bW, l, bX int32
	var bY, bZ int32
	_ = bM
	c = 0
	aA = m.G1
	if aA == 2 {
		goto f
	}
	w = c
	W = c
	x = c
	y = c
	X = c
g:
	aK = m.G1
	if aK == 2 {
		goto h
	}
	z = c
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	F = w
	n = W
	G = y
	H = X
k:
	aU = m.G1
	ab = 0
	if base.B2i32(aU == ab)|base.B2i32(z == ab) != 0 {
		goto l
	}
	u = F
m:
	bF = m.G1
	if bF == 0 {
		goto n
	}
	aq = n
	S = x
	v = G
o:
	bG = m.G1
	if S != 0 {
		goto p
	}
	ar = 1
q:
	if ar != 0 {
		goto r
	}
s:
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	w = aJ
	W = aF
	x = aG
	y = aH
	X = aI
	goto g
b:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = az
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = av
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 20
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
	z = aQ
	goto i
j:
	aS = m.G0
	A = aS - 16
	m.G0 = A
	Y = *(*int32)(unsafe.Add(a, _consts[17]))
	if Y != 0 {
		C = w
		D = Y
		E = y
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = Z
	B = 0
	f = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	aa = base.B2i32(f == B)
	if f == B {
		C = aa
		D = B
		E = f
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	C = aa
	D = aT
	E = f
c:
	F = C
	n = D
	G = E
	H = A
	goto k
l:
	d = 0
	aV = m.G1
	if aV == 2 {
		goto u
	}
	ac = d
	ad = d
	ae = d
	I = d
	o = d
v:
	a5 = m.G1
	if a5 == 2 {
		goto w
	}
	p = d
x:
	bc = m.G1
	if bc == 0 {
		goto y
	}
	h = ac
	q = ad
	r = ae
z:
	bg = m.G1
	if q != 0 {
		goto A
	}
	ag = 1
B:
	if ag != 0 {
		goto C
	}
	s = h
D:
	bl = m.G1
	if bl == 0 {
		goto E
	}
	t = q
F:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(p == 1) != 0 {
		goto G
	}
	i = s
H:
	bp = m.G1
	if bp == 0 {
		goto I
	}
	K = t
	L = o
J:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(p == 2) != 0 {
		goto K
	}
	am = I
L:
	bt = m.G1
	if bt == 0 {
		goto M
	}
N:
	an = i
O:
	bu = m.G1
	if bu == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bE = m.G1
	if bE == 1 {
		av = F
		aw = n
		ax = x
		ay = G
		az = 0
		goto b
	}
	u = ao
	goto m
u:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = a0
	ad = a4
	ae = a1
	I = a3
	o = a2
	goto v
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = Q
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = I
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 20
	ao = 0
	goto d
w:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	p = bb
	goto x
y:
	bd = m.G0
	af = bd - 16
	m.G0 = af
	be = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	bf = Fn5802(m, 24)
	a = m.M
	b = m.StepsLeft
	h = be
	q = base.B2i32(bf == 0)
	r = af
	goto z
A:
	ag = bg
	goto B
C:
	bh = m.G1
	ah = 0
	if base.B2i32(bh == ah)|base.B2i32(p == ah) != 0 {
		goto Q
	}
	J = h
R:
	bk = m.G1
	if bk == 0 {
		an = J
		goto O
	}
	s = J
	goto D
Q:
	m.StepsLeft = b - 1
	bi = Fn5649(m, h, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		N = h
		O = q
		P = o
		Q = 0
		goto a
	}
	J = bi
	goto R
E:
	m.StepsLeft = b - 1
	ai = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ai
	t = ai
	goto F
G:
	m.StepsLeft = b - 1
	bn = Fn5648(m, t, s, 7, 24)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bo = m.G1
	if bo == aj {
		N = s
		O = t
		P = o
		Q = aj
		goto a
	}
	i = bn
	goto H
I:
	ak = i + 20
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = i + 12
	*(*int64)(unsafe.Add(a, uint32(al))) = 0
	K = ak
	L = al
	goto J
K:
	m.StepsLeft = b - 1
	br = Fn5746(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		N = i
		O = K
		P = L
		Q = 2
		goto a
	}
	am = br
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = am
	goto N
P:
	m.G0 = r + 16
	ao = an
	goto d
n:
	R = n + 160
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	aq = ap
	S = base.B2i32(ap == R)
	v = R
	goto o
p:
	ar = bG
	goto q
r:
	k = aq
	as = S
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = m.G1
	if bH == 0 {
		goto T
	}
	T = as
U:
	bJ = m.G1
	if bJ == 0 {
		goto V
	}
	U = T
W:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(z == 1) != 0 {
		goto X
	}
e:
	bO = m.G1
	if bO == 0 {
		goto Y
	}
Z:
	goto s
T:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(k+160))))
	at = 3
	T = base.B2i32(bI&at == at)
	goto U
V:
	if T != 0 {
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k+8)))
	U = bK
	goto W
X:
	m.StepsLeft = b - 1
	bM = Fn4031(m, u, U)
	a = m.M
	b = m.StepsLeft
	au = 1
	bN = m.G1
	if bN == au {
		av = u
		aw = k
		ax = U
		ay = v
		az = au
		goto b
	}
	goto e
Y:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	bP = base.B2i32(v != V)
	if v != V {
		k = V
		as = bP
		goto S
	}
	goto Z
t:
	m.G0 = H + 16
	m.StepsLeft = b
	return u
}
func Fn8417(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, as, at, au, av, aw, s, ax, ay, az, c, t, K, aA, aB, aC int32
	var aD, aE, aF, aG, u, aH, aI, aJ, f, aK, v, L, w, N, aL, k int32
	var aM, x, aN, aO, O, P, aP, aQ, aR, l, n, aS, y, Q, aT, o int32
	var z, A, d, aU, R, g, aV, aW, aX, aY, aZ, h, a0, a1, a2, a3 int32
	var a4, e, S, T, U, V, a5, a6, a7, a8, a9, ba, bb, W, bc, bd int32
	var X, Y, Z, be, aa, bf, ab, i, B, p, bg, bh, C, D, bi, ac int32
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
	c = l0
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
	m.StepsLeft = b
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
	c = ax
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
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ap
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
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
	u = aG
	goto k
l:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI&31 != 1 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[17]))
	if aJ != 0 {
		goto a
	}
	f = 0
	aK = m.G0
	v = aK - 16
	m.G0 = v
	if c == f {
		l = f
		goto c
	}
	if c&3 != 0 {
		l = f
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[17]))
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
	m.StepsLeft = b - 1
	aN = Fn5629(m, x)
	a = m.M
	b = m.StepsLeft
	O = aN
y:
	P = 0
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if aP == P {
		l = P
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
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
	m.StepsLeft = b - 1
	w = Fn11144(m)
	a = m.M
	b = m.StepsLeft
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
	aM = *(*int32)(unsafe.Add(a, _consts[19]))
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
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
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
	aT = *(*int32)(unsafe.Add(a, uint32(c+8)))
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
	i = T
	B = U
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
	bo = *(*int32)(unsafe.Add(a, _consts[84]))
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
	T = a2
	U = a1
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
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	be = *(*int32)(unsafe.Add(a, _consts[84]))
	aa = be + e&524287*20
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aa+X))))
	ab = Z
	i = aa
	B = base.B2i32(uint32(Z) <= uint32(bf))
	p = Y
	goto I
J:
	if B != 0 {
		af = i
		goto Q
	}
	bh = *(*int32)(unsafe.Add(a, _consts[86]))
	C = p + 15
	D = bh
	goto K
L:
	ad = 1
	m.StepsLeft = b - 1
	bj = Fn9349(m, i, D, 2, C, ad)
	a = m.M
	b = m.StepsLeft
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
	bC = *(*int32)(unsafe.Add(a, _consts[84]))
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
	m.StepsLeft = b - 1
	bF = Fn5673(m, c)
	a = m.M
	b = m.StepsLeft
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
func Fn8573(m *base.Module, l0 int32) int32 {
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
	W = base.B2i32(e != 27861512)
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
	if s == 27861412 {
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
	Fn5123(m, e, 27861412)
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
	a6 = Fn8554(m, d, 16, f)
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
	bb = Fn4247(m, d, w, 4, 0, 66)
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
	Fn12709(m, d, 16)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	m.StepsLeft = b - 1
	bf = Fn8555(m, 27861476, f, x)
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
	Fn5653(m, u, h)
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
	Fn5124(m, o, 25237988)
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
func Fn8615(m *base.Module, l0 int32, l1 int32) int32 {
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
	am = Fn8641(m, e, h)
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
	at = Fn8641(m, h, j)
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
func Fn8659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, G, H, q, I, J, K, r, c, d, L, N, O, P int32
	var Q, R, S, j, T, k, U, V, g, W, X, e, l, Y, y, Z int32
	var aa, s, ab, ac, n, ad, ae, z, af, o, ag, A, t, ah, B, C int32
	var h, i, ai, aj, p, ak, al, am, f, an, u, v, w, ao, ap, aq int32
	var ar, as, at, x, au, av, aw int32
	D = m.G1
	if D == 2 {
		goto d
	}
	r = l0
	c = l1
	d = l2
e:
	L = m.G1
	if L == 2 {
		goto f
	}
	j = 0
g:
	T = m.G1
	if T != 0 {
		goto h
	}
	k = base.B2i32(r != 2)
i:
	U = m.G1
	if U == 0 {
		goto j
	}
	e = k
	l = c
k:
	Y = m.G1
	y = 0
	if base.B2i32(Y == y)|base.B2i32(j == y) != 0 {
		goto l
	}
	s = l
m:
	ab = m.G1
	if ab == 0 {
		goto n
	}
	n = s
o:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	o = n
q:
	ag = m.G1
	if ag == 0 {
		goto r
	}
	A = e
	t = o
s:
	ah = m.G1
	if ah == 0 {
		goto t
	}
	C = A
u:
	h = C
	i = t
b:
	ai = m.G1
	if ai == 0 {
		goto v
	}
	p = h
w:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
y:
	am = m.G1
	if am == 0 {
		goto z
	}
	f = p
a:
	an = m.G1
	if an == 0 {
		goto A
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
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = I
	c = J
	d = K
	goto e
c:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = w
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(x))) = u
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 12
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
	j = S
	goto g
h:
	k = r
	goto i
j:
	if k != 0 {
		A = k
		t = c
		goto s
	}
	V = base.B2i32(c != 2)
	if c != 2 {
		h = V
		i = c
		goto b
	}
	g = 6
	if d&1 != 0 {
		f = g
		goto a
	}
	if d == 0 {
		h = g
		i = c
		goto b
	}
	if d&2 != 0 {
		h = g
		i = c
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	switch W&31 - 4 {
	case 0, 6:
		f = g
		goto a
	default:
	}
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	e = g
	l = X
	goto k
l:
	m.StepsLeft = b - 1
	Z = Fn7645(m, d, l)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		u = e
		v = l
		w = 0
		goto c
	}
	s = Z
	goto m
n:
	if s != 0 {
		f = e
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[87]))
	n = ac
	goto o
p:
	m.StepsLeft = b - 1
	ae = Fn7645(m, d, n)
	a = m.M
	b = m.StepsLeft
	z = 1
	af = m.G1
	if af == z {
		u = e
		v = n
		w = z
		goto c
	}
	o = ae
	goto q
r:
	if o == 0 {
		h = e
		i = o
		goto b
	}
	f = e
	goto a
t:
	B = 10
	if t != 2 {
		f = B
		goto a
	}
	C = B
	goto u
v:
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	p = aj
	goto w
x:
	m.StepsLeft = b - 1
	Fn5083(m, p, 25199154, 0)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		u = p
		v = i
		w = 2
		goto c
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b
	return f
}
func Fn8696(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, R, S, T, U, V, j, W, X, Y, Z, c, u, v, t, aa int32
	var ab, ac, ad, ae, af, ag, g, ah, ai, w, aj, k, d, ak, x, al int32
	var am, an, ao, ap, aq, ar, l, as, at, au, av, aw, ax, ay, az, y int32
	var aA, aB, z, aC, A, aD, aE, aF, aG, aH, B, aI, aJ, aK, aL, aM int32
	var C, aN, e, aO, aP, D, aQ, aR, E, aS, F, h, aT, aU, n, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, o, a3, a4, a5, a6, a7, a8, a9, ba int32
	var G, bb, bc, H, bd, I, be, bf, bg, bh, bi, J, bj, bk, bl, bm int32
	var bn, K, bo, f, bp, bq, L, br, bs, bt, N, O, bu, P, p, q int32
	var r, bv, bw, bx, by, bz, bA, s, bB, bC, bD int32
	var Q int64
	i = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	c = l0
	u = i
	v = i
	t = i
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	g = i
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
	k = u
	d = v
i:
	ak = m.G1
	x = 0
	if base.B2i32(ak == x)|base.B2i32(g == x) != 0 {
		goto j
	}
	e = k
k:
	aO = m.G1
	aP = m.G1
	if aP != 0 {
		goto l
	}
	D = base.B2i32(e&1 == 0)
m:
	if aO|D != 0 {
		goto n
	}
	h = e >> 1
o:
	aT = m.G1
	if aT == 0 {
		goto p
	}
	n = c
q:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	f = n
s:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto t
	}
	L = base.B2i32(f&1 == 0)
u:
	if bp|L != 0 {
		goto v
	}
	O = f >> 1
w:
	bu = m.G1
	if bu == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = W
	u = Z
	v = X
	t = Y
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = r
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(s))) = p
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	m.StepsLeft = b
	return 0
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	g = ag
	goto g
h:
	ai = m.G0
	w = ai - 16
	m.G0 = w
	aj = *(*int32)(unsafe.Add(a, uint32(c+12)))
	k = aj
	d = w
	goto i
j:
	al = m.G1
	if al == 2 {
		goto y
	}
	l = k
z:
	as = m.G1
	at = m.G1
	if at == 2 {
		goto A
	}
	y = 0
B:
	if base.B2i32(as == 0)|base.B2i32(y == 0) != 0 {
		goto C
	}
	z = l
D:
	aC = m.G1
	if aC == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aN = m.G1
	if aN == 1 {
		p = c
		q = k
		r = 0
		goto a
	}
	e = C
	goto k
y:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	l = ar
	goto z
F:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	B = 4
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + B
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = l
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + B
	C = 0
	goto b
A:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	y = az
	goto B
C:
	m.StepsLeft = b - 1
	aA = Fn5981(m, l, 2919)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto F
	}
	z = aA
	goto D
E:
	A = 1
	C = z<<(uint(A)%32) | A
	goto b
l:
	D = t
	goto m
n:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
	F = e
H:
	h = F
	goto o
G:
	m.StepsLeft = b - 1
	aR = Fn7454(m, e)
	a = m.M
	b = m.StepsLeft
	E = 1
	aS = m.G1
	if aS == E {
		p = c
		q = e
		r = E
		goto a
	}
	F = aR
	goto H
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	aU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	n = aU
	goto q
r:
	aW = m.G1
	if aW == 2 {
		goto I
	}
	o = n
J:
	a3 = m.G1
	a4 = m.G1
	if a4 == 2 {
		goto K
	}
	G = 0
L:
	if base.B2i32(a3 == 0)|base.B2i32(G == 0) != 0 {
		goto M
	}
	H = o
N:
	bd = m.G1
	if bd == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bo = m.G1
	if bo == 1 {
		p = n
		q = h
		r = 2
		goto a
	}
	f = K
	goto s
I:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	o = a2
	goto J
P:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + J
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = o
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + J
	K = 0
	goto c
K:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	G = ba
	goto L
M:
	m.StepsLeft = b - 1
	bb = Fn5981(m, o, 2919)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto P
	}
	H = bb
	goto N
O:
	I = 1
	K = H<<(uint(I)%32) | I
	goto c
t:
	L = h
	goto u
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	N = f
R:
	O = N
	goto w
Q:
	m.StepsLeft = b - 1
	bs = Fn7454(m, f)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		p = f
		q = h
		r = 3
		goto a
	}
	N = bs
	goto R
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	P = 8
	m.StepsLeft = b - 1
	Q = Fn8561(m, 28511368, d+P, P)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 16
	m.StepsLeft = b
	return base.I32_wrap_i64(int64(uint64(Q)>>32) ^ Q)
}
func Fn8735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, an, ao, ap, aq, ar, B, as, at, au, f, l, i, av, aw, ax int32
	var ay, az, aA, aB, j, aC, aD, W, X, aE, aF, aG, n, o, aH, Y int32
	var Z, aI, aJ, aK, aL, aM, C, aN, aO, aP, g, k, aa, aQ, aR, aS int32
	var aT, aU, aV, aW, p, aX, ab, aY, q, ac, aZ, ad, a0, a1, D, a2 int32
	var c, a3, r, a4, a5, a6, a7, ae, a8, E, a9, h, ba, bb, bc, af int32
	var bd, F, G, H, be, bf, bg, bh, bi, bj, I, bk, bl, bm, s, bn int32
	var J, bo, ag, e, bp, d, bq, t, br, bs, ah, bt, K, bu, u, L int32
	var bv, ai, bw, bx, by, bz, bA, N, bB, bC, bD, v, O, P, bE, bF int32
	var bG, bH, bI, bJ, bK, Q, bL, aj, bM, bN, R, bO, ak, bP, bQ, al int32
	var am, bR, bS, bT, bU, bV, bW, S, bX, bY, bZ, b0, b1, w, x, b2 int32
	var b3, T, b4, b5, b6, y, z, A, b7, b8, b9, ca, cb, cc, U, cd int32
	var ce, cf int32
	V = 0
	an = m.G1
	if an == 2 {
		goto g
	}
	f = l0
	l = l1
	i = l2
h:
	av = m.G1
	if av == 2 {
		goto i
	}
	j = V
j:
	aC = m.G1
	aD = m.G1
	if aD != 0 {
		goto k
	}
	W = base.B2i32(2 <= uint32(f))
l:
	if W != 0 {
		goto m
	}
	X = 1
n:
	if X != 0 {
		goto o
	}
	u = f
	L = l
p:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(j == 2) != 0 {
		goto q
	}
r:
	b1 = m.G1
	if b1 == 0 {
		goto s
	}
	w = u
	x = L
c:
	b2 = m.G1
	if b2 == 0 {
		goto t
	}
	T = w
u:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(j == 3) != 0 {
		goto v
	}
w:
	b6 = m.G1
	if b6 == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	at = *(*int32)(unsafe.Add(a, uint32(B)+4))
	au = *(*int32)(unsafe.Add(a, uint32(B)+8))
	f = as
	l = at
	i = au
	goto h
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = A
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(U))) = y
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = i
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	m.StepsLeft = b
	return 0
i:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	j = aB
	goto j
k:
	W = V
	goto l
m:
	X = aC
	goto n
o:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	n = f
	o = l
z:
	aH = m.G1
	Y = 0
	if base.B2i32(aH == Y)|base.B2i32(j == Y) != 0 {
		goto A
	}
	J = n
B:
	bo = m.G1
	if bo == 0 {
		goto C
	}
	ag = J
	e = o
D:
	bp = m.G1
	if bp == 0 {
		goto E
	}
	t = ag
F:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(j == 1) != 0 {
		goto G
	}
	K = t
H:
	bu = m.G1
	if bu == 0 {
		goto I
	}
	u = K
	L = e
	goto p
y:
	if f != 0 {
		ag = f
		e = l
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i+16)))
	aG = *(*int32)(unsafe.Add(a, uint32(i+12)))
	n = aG
	o = aF
	goto z
A:
	Z = 0
	aI = m.G1
	if aI == 2 {
		goto J
	}
	g = n
	k = o
	aa = Z
K:
	aQ = m.G1
	if aQ == 2 {
		goto L
	}
	p = Z
M:
	aX = m.G1
	ab = 1
	aY = m.G1
	if aY != 0 {
		goto N
	}
	q = base.B2i32(g&ab == 0)
O:
	if q != 0 {
		goto P
	}
	ac = ab
Q:
	if ac != 0 {
		goto R
	}
	c = g
S:
	a3 = m.G1
	if a3 != 0 {
		goto T
	}
	r = base.B2i32(c == 0)
U:
	a4 = m.G1
	if a4 == 0 {
		goto V
	}
W:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(p == 1) != 0 {
		goto X
	}
	E = c
Y:
	a9 = m.G1
	if a9 == 0 {
		goto Z
	}
	h = E
d:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(p == 2) != 0 {
		goto aa
	}
	af = h
ab:
	bd = m.G1
	if bd == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bn = m.G1
	if bn == 1 {
		y = n
		z = o
		A = 0
		goto a
	}
	J = s
	goto B
J:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	aO = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g = aN
	k = aP
	aa = aO
	goto K
e:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = H
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(I))) = F
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = G
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 12
	s = 0
	goto b
L:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	p = aW
	goto M
N:
	q = aa
	goto O
P:
	ac = aX
	goto Q
R:
	aZ = m.G1
	ad = 0
	if base.B2i32(aZ == ad)|base.B2i32(p == ad) != 0 {
		goto ad
	}
	D = g
ae:
	a2 = m.G1
	if a2 == 0 {
		goto af
	}
	c = D
	goto S
ad:
	m.StepsLeft = b - 1
	a0 = Fn7465(m, g, k, 3697)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		F = g
		G = q
		H = 0
		goto e
	}
	D = a0
	goto ae
af:
	s = D
	goto b
T:
	r = q
	goto U
V:
	if r != 0 {
		h = c
		goto d
	}
	if c&2 != 0 {
		h = c
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a5&31 != 10 {
		h = c
		goto d
	}
	goto W
X:
	m.StepsLeft = b - 1
	a7 = Fn4307(m, c, k)
	a = m.M
	b = m.StepsLeft
	ae = 1
	a8 = m.G1
	if a8 == ae {
		F = c
		G = r
		H = ae
		goto e
	}
	E = a7
	goto Y
Z:
	s = E
	goto b
aa:
	m.StepsLeft = b - 1
	bb = Fn7498(m, h, k)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		F = h
		G = r
		H = 2
		goto e
	}
	af = bb
	goto ab
ac:
	s = af
	goto b
C:
	m.StepsLeft = b
	return J
E:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d&1 == 0 {
		goto ag
	}
ah:
	t = d
	goto F
ag:
	if d == 0 {
		w = d
		x = e
		goto c
	}
	if d&2 != 0 {
		w = d
		x = e
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq&31 != 10 {
		w = d
		x = e
		goto c
	}
	goto ah
G:
	m.StepsLeft = b - 1
	bs = Fn8687(m, i, t, 4176)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bt = m.G1
	if bt == ah {
		y = t
		z = e
		A = ah
		goto a
	}
	K = bs
	goto H
I:
	m.StepsLeft = b
	return K
q:
	ai = 0
	bw = m.G1
	if bw == 2 {
		goto ai
	}
	v = u
	O = ai
	P = 1
aj:
	bE = m.G1
	if bE == 2 {
		goto ak
	}
	Q = ai
al:
	bL = m.G1
	aj = 0
	if base.B2i32(bL == aj)|base.B2i32(Q == aj) != 0 {
		goto am
	}
	R = v
an:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(Q == 1) != 0 {
		goto ao
	}
ap:
	bQ = m.G1
	if bQ == 0 {
		goto aq
	}
ar:
	b0 = m.G1
	if b0 == 1 {
		y = u
		z = L
		A = 2
		goto a
	}
	goto r
ai:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 12
	bA = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	bC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(N)+8))
	v = bB
	O = bC
	P = bD
	goto aj
f:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = am
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(S))) = al
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = P
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 12
	goto ar
ak:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	Q = bK
	goto al
am:
	m.StepsLeft = b - 1
	bM = Fn10851(m, v, O, P)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		al = v
		am = 0
		goto f
	}
	R = bM
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5257(m, R)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bP = m.G1
	if bP == ak {
		al = R
		am = ak
		goto f
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b3 = *(*int32)(unsafe.Add(a, _consts[9]))
	T = b3
	goto u
v:
	m.StepsLeft = b - 1
	Fn5083(m, T, 25218499, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		y = T
		z = x
		A = 3
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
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
func Fn9358(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, _consts[84]))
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
	aW = *(*int32)(unsafe.Add(a, _consts[84]))
	aX = *(*int32)(unsafe.Add(a, uint32(e+12)))
	o = 0
	p = aW + aX&524287*20
	goto F
G:
	m.StepsLeft = c - 1
	aZ = Fn9359(m, f, p)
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
	a6 = Fn9349(m, q, C, s, r, s)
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
	bk = *(*int32)(unsafe.Add(a, _consts[84]))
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
func Fn9446(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(k<<3)+uint32(_consts[90])))
	w = v
	x = v << 2
	goto o
i:
	m.StepsLeft = b - 1
	Y = Fn5822(m, e)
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
	ab = Fn5822(m, 24)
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
func Fn9516(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, G, H, I, J, K, h, L, N, O, b, s, t, P, Q, R int32
	var S, T, U, V, u, W, v, i, j, w, X, x, y, k, f, Y int32
	var z, l, Z, A, aa, ab, n, ac, B, C, ad, ae, o, af, D, d int32
	var ag, ah, g, p, q, ai, aj, E, F, ak, al, am, an, ao, ap, aq int32
	var r, ar, as, at int32
	e = 0
	G = m.G1
	if G == 2 {
		goto e
	}
	b = l0
	s = e
	t = e
f:
	P = m.G1
	if P == 2 {
		goto g
	}
	u = e
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	i = s
	j = t
	w = e
j:
	X = m.G1
	if X == 0 {
		goto k
	}
	k = i
	f = j
l:
	Y = m.G1
	if f != 0 {
		goto m
	}
	z = 1
n:
	l = 0
	Z = m.G1
	if base.B2i32(Z == l)|base.B2i32(u == l) != 0 {
		goto o
	}
	A = l
p:
	if A != 0 {
		goto q
	}
	n = k
r:
	ac = m.G1
	if ac == 0 {
		goto s
	}
	D = f
t:
	d = D
u:
	ag = m.G1
	if ag == 0 {
		goto v
	}
w:
	m.StepsLeft = c
	return
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = L
	s = O
	t = N
	goto f
x:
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
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = f
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
	m.StepsLeft = c
	return
g:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	u = V
	goto h
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	i = v
	j = 1
	w = base.B2i32(uint32(v&532676608) < 12582912)
	goto j
k:
	if w != 0 {
		d = j
		goto u
	}
	x = 127
	y = int32(uint32(i)>>22) & x
	k = y
	f = base.B2i32(y != x)
	goto l
m:
	z = Y
	goto n
o:
	A = z
	goto p
q:
	m.StepsLeft = c - 1
	aa = Fn4608(m, b)
	a = m.M
	c = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto x
	}
	n = aa
	goto r
s:
	B = 0
	if n < B {
		o = B
		goto a
	}
	C = n & 16777215
	ad = *(*int32)(unsafe.Add(a, _consts[45]))
	if ad <= C {
		o = 0
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C<<4)+uint32(_consts[46])))
	o = ae
a:
	af = *(*int32)(unsafe.Add(a, uint32(o+12)))
	D = af
	goto t
v:
	ah = *(*int32)(unsafe.Add(a, uint32(b+20)))
	g = *(*int32)(unsafe.Add(a, uint32(b+12)))
	p = b + 16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai & -1073754113
b:
	if g <= 0 {
		goto c
	}
	if g == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj&8192 != 0 {
		goto y
	}
	E = p
z:
	base.MemoryCopy(m, E, q, g)
c:
	m.StepsLeft = c - 1
	Fn5847(m, q, d+ah)
	a = m.M
	c = m.StepsLeft
	F = g + p
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ak)
	if d < 2 {
		goto d
	}
	if d == 0 {
		goto d
	}
	base.MemoryFill(m, F, int32(0), d)
d:
	goto w
y:
	E = q
	goto z
}
func Fn9538(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, H, I, J, K, L, l, N, O, P, e, d, B, Q, R, S int32
	var T, U, V, W, f, X, Y, n, b, Z, C, o, aa, D, ab, ac int32
	var ad, ae, af, g, ag, ah, ai, aj, p, q, r, s, ak, al, am, an int32
	var ao, ap, aq, ar, E, t, as, at, au, av, aw, ax, ay, az, h, aA int32
	var aB, aC, aD, aE, i, aF, aG, aH, j, aI, aJ, F, aK, u, aL, k int32
	var v, aM, aN, aO, G, aP, w, x, y, aQ, aR, aS, aT, aU, aV, z int32
	var aW, aX, aY int32
	A = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	e = l0
	d = l1
	B = A
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	f = A
f:
	X = m.G1
	if X == 0 {
		goto g
	}
	b = B
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	o = e
j:
	aa = m.G1
	D = 0
	if base.B2i32(aa == D)|base.B2i32(f == D) != 0 {
		goto k
	}
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	i = o
b:
	aF = m.G1
	if aF == 0 {
		goto n
	}
	j = i
o:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
	u = j
q:
	aL = m.G1
	if aL == 0 {
		goto r
	}
	k = u
	v = d
s:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
	G = k
u:
	aP = m.G1
	if aP == 0 {
		goto v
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
	O = *(*int32)(unsafe.Add(a, uint32(l)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = N
	d = P
	B = O
	goto d
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = y
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(z))) = w
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
	m.StepsLeft = c
	return 0
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	f = W
	goto f
g:
	Y = m.G0
	n = Y - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1610612736
	b = n
	goto h
i:
	if e != 0 {
		i = e
		goto b
	}
	C = 25404709
	if d == 0 {
		i = C
		goto b
	}
	o = C
	goto j
k:
	ab = m.G1
	if ab == 2 {
		goto w
	}
	p = 25299445
	q = 755
	r = 25209531
	s = 25342892
x:
	ak = m.G1
	al = m.G1
	if al == 2 {
		goto y
	}
	E = 0
z:
	if base.B2i32(ak == 0)|base.B2i32(E == 0) != 0 {
		goto A
	}
B:
	at = m.G1
	if at == 0 {
		goto C
	}
D:
	aD = m.G1
	if aD == 1 {
		w = o
		x = d
		y = 0
		goto a
	}
	goto l
w:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	p = ag
	q = ah
	r = ai
	s = aj
	goto x
E:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = t
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 16
	goto D
y:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	E = ar
	goto z
A:
	t = 0
	m.StepsLeft = c - 1
	Fn5120(m, p, q, r, s, t, t)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == 1 {
		goto E
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	aG = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	aH = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(aH)
	j = b + 4
	goto o
p:
	m.StepsLeft = c - 1
	aJ = Fn9528(m, j)
	a = m.M
	c = m.StepsLeft
	F = 1
	aK = m.G1
	if aK == F {
		w = j
		x = d
		y = F
		goto a
	}
	u = aJ
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	k = b + 4
	v = b + 30
	goto s
t:
	m.StepsLeft = c - 1
	aN = Fn9502(m, 28512176, k, v)
	a = m.M
	c = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		w = k
		x = v
		y = 2
		goto a
	}
	G = aN
	goto u
v:
	m.G0 = b + 32
	m.StepsLeft = c
	return G
}
func Fn9620(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, H, I, J, K, L, c, N, O, P, Q, R, S, T, U, g int32
	var h, z, p, k, A, l, B, V, W, X, Y, Z, aa, ab, n, ac int32
	var C, D, ad, ae, q, r, s, af, E, ag, ah, i, ai, d, aj, ak int32
	var F, al, o, am, t, an, ao, ap, aq, G, j, ar, u, v, w, x int32
	var y, as, at, au, av, aw, ax, e, ay, az, aA int32
	f = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	g = l0
	h = l1
	z = f
	p = f
	k = f
	A = f
	l = f
	B = f
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	n = f
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	q = z
	r = A
	s = B
h:
	af = m.G1
	E = 0
	if base.B2i32(af == E)|base.B2i32(n == E) != 0 {
		goto i
	}
	i = q
j:
	ai = m.G1
	if ai != 0 {
		goto k
	}
	d = 10
l:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(n == 1) != 0 {
		goto m
	}
	o = k
n:
	am = m.G1
	if am != 0 {
		goto o
	}
	t = base.B2i32(i < 0)
p:
	an = m.G1
	if an == 0 {
		goto q
	}
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(n == 2) != 0 {
		goto s
	}
	G = d
t:
	j = G
a:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 32
	L = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = N
	h = U
	z = O
	p = P
	k = R
	A = Q
	l = S
	B = T
	goto d
b:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = y
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = s
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 32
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
	C = 12
	D = g + C
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	ae = *(*int32)(unsafe.Add(a, uint32(h+C)))
	q = D
	r = ae
	s = ad
	goto h
i:
	m.StepsLeft = b - 1
	ag = Fn4608(m, g)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		u = q
		v = p
		w = k
		x = l
		y = 0
		goto b
	}
	i = ag
	goto j
k:
	d = p
	goto l
m:
	m.StepsLeft = b - 1
	ak = Fn4608(m, h)
	a = m.M
	b = m.StepsLeft
	F = 1
	al = m.G1
	if al == F {
		u = i
		v = d
		w = k
		x = l
		y = F
		goto b
	}
	o = ak
	goto n
o:
	t = l
	goto p
q:
	if t != 0 {
		j = d
		goto a
	}
	if o < 0 {
		j = d
		goto a
	}
	if i != o {
		j = d
		goto a
	}
	if r^2147483647 < s {
		j = d
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	ap = Fn9618(m, g, h)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		u = i
		v = d
		w = o
		x = t
		y = 2
		goto b
	}
	G = ap
	goto t
u:
	m.StepsLeft = b
	return j
}
func Fn9761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, W, X, Y, Z, aa, h, ab, ac, ad, ae, d, i, c, E, af int32
	var ag, ah, ai, aj, ak, al, e, am, j, an, ao, F, G, ap, aq, ar int32
	var as, at, w, au, av, aw, k, x, y, ax, ay, az, aA, aB, aC, aD int32
	var z, aE, H, aF, aG, A, aH, I, aI, aJ, J, K, aK, aL, aM, aN int32
	var aO, aP, B, aQ, aR, aS, aT, aU, aV, aW, L, f, aX, aY, N, O int32
	var l, n, aZ, P, a0, a1, Q, a2, R, o, a3, S, T, a4, a5, C int32
	var a6, g, p, a7, a8, a9, q, ba, bb, U, V, bc, bd, be, bf, r int32
	var s, t, u, bg, bh, bi, bj, bk, bl, v, bm, bn, bo int32
	_ = bd
	D = 0
	W = m.G1
	if W == 2 {
		goto d
	}
	d = l0
	i = l1
	c = l2
	E = D
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	e = D
g:
	am = m.G1
	if am != 0 {
		goto h
	}
	j = 2
i:
	an = m.G1
	if an == 0 {
		goto j
	}
k:
	ao = m.G1
	F = 0
	if base.B2i32(ao == F)|base.B2i32(e == F) != 0 {
		goto l
	}
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	L = j
q:
	f = L
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	l = d
	n = i
t:
	aZ = m.G1
	if n != 0 {
		goto u
	}
	P = 1
v:
	if P != 0 {
		goto w
	}
	o = l
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	g = o
	p = n
z:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	q = f
B:
	ba = m.G1
	bb = m.G1
	if bb != 0 {
		goto C
	}
	U = base.B2i32(q == 2)
D:
	if U != 0 {
		goto E
	}
	V = 1
F:
	if V != 0 {
		goto G
	}
H:
	bf = m.G1
	if bf == 0 {
		goto I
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
	h = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = ab
	i = ae
	c = ac
	E = ad
	goto e
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = u
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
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
	e = al
	goto g
h:
	j = E
	goto i
j:
	switch d {
	case 0:
		f = j
		goto r
	case 1:
		goto o
	default:
	}
	goto k
l:
	G = 0
	ap = m.G1
	if ap == 2 {
		goto J
	}
	k = d
	x = G
	y = 1
K:
	ax = m.G1
	if ax == 2 {
		goto L
	}
	z = G
M:
	aE = m.G1
	H = 0
	if base.B2i32(aE == H)|base.B2i32(z == H) != 0 {
		goto N
	}
	A = k
O:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(z == 1) != 0 {
		goto P
	}
Q:
	aJ = m.G1
	if aJ == 0 {
		goto R
	}
S:
	aT = m.G1
	if aT == 1 {
		r = d
		s = i
		t = j
		u = 0
		goto a
	}
	goto m
J:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	k = au
	x = av
	y = aw
	goto K
b:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = K
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(B))) = J
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = y
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 12
	goto S
L:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	z = aD
	goto M
N:
	m.StepsLeft = b - 1
	aF = Fn10851(m, k, x, y)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		J = k
		K = 0
		goto b
	}
	A = aF
	goto O
P:
	m.StepsLeft = b - 1
	Fn5257(m, A)
	a = m.M
	b = m.StepsLeft
	I = 1
	aI = m.G1
	if aI == I {
		J = A
		K = I
		goto b
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	L = aW
	goto q
s:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	N = 127
	O = int32(uint32(aY)>>22) & N
	l = O
	n = base.B2i32(O != N)
	goto t
u:
	P = aZ
	goto v
w:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(e == 1) != 0 {
		goto T
	}
	R = l
U:
	o = R
	goto x
T:
	m.StepsLeft = b - 1
	a1 = Fn4608(m, c)
	a = m.M
	b = m.StepsLeft
	Q = 1
	a2 = m.G1
	if a2 == Q {
		r = l
		s = n
		t = f
		u = Q
		goto a
	}
	R = a1
	goto U
y:
	S = 0
	if o < S {
		C = S
		goto c
	}
	T = o & 16777215
	a4 = *(*int32)(unsafe.Add(a, _consts[45]))
	if a4 <= T {
		C = 0
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T<<4)+uint32(_consts[46])))
	C = a5
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	g = C
	p = a6 & 3145728
	goto z
A:
	m.StepsLeft = b - 1
	a8 = Fn9702(m, g, c, f, p)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		r = g
		s = p
		t = f
		u = 2
		goto a
	}
	q = a8
	goto B
C:
	U = g
	goto D
E:
	V = ba
	goto F
G:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 3) != 0 {
		goto V
	}
W:
	goto H
V:
	m.StepsLeft = b - 1
	bd = Fn9610(m, c, q)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		r = g
		s = p
		t = q
		u = 3
		goto a
	}
	goto W
I:
	m.StepsLeft = b
	return c
}
func Fn9764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, az, aA, aB, aC, aD, K, aE, aF, aG, g, L, N, aH, aI, aJ int32
	var aK, aL, aM, aN, h, aO, aP, aQ, ac, i, ad, ae, aR, af, j, ag int32
	var aS, aT, ah, aU, aV, ai, o, aW, aj, p, aX, k, aY, aZ, a0, a1 int32
	var a2, d, a3, a4, a5, a6, a7, a8, O, e, q, ak, r, s, a9, ba int32
	var bb, bc, bd, be, bf, l, bg, bh, t, u, c, bi, al, bj, bk, am int32
	var bl, bm, v, bn, an, bo, bp, P, ao, bq, br, ap, aq, bs, w, x int32
	var y, bt, bu, bv, n, bw, Q, bx, by, z, bz, bA, bB, A, bC, ar int32
	var B, C, D, E, F, bD, bE, bF, bG, bH, bI, f, bJ, bK, bL, as int32
	var at, bM, R, bN, G, bO, au, bP, bQ, bR, bS, bT, S, bU, bV, bW int32
	var H, T, U, bX, bY, bZ, b0, b1, b2, b3, V, b4, av, b5, b6, W int32
	var b7, aw, b8, b9, ax, ay, ca, cb, cc, cd, ce, cf, X, cg, ch, ci int32
	var cj, ck, Y, cl, cm, Z, cn, co, cp, I, J, cq, cr, cs, ct, cu int32
	var cv, aa, cw, cx, cy int32
	ab = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	g = l0
	L = l2
	N = ab
g:
	aH = m.G1
	if aH == 2 {
		goto h
	}
	h = ab
i:
	aO = m.G1
	aP = m.G1
	if aP != 0 {
		goto j
	}
	aQ = m.G0
	ac = aQ - 16
	m.G0 = ac
	i = ac
	ad = base.B2i32(2 <= uint32(g))
k:
	if ad != 0 {
		goto l
	}
	ae = 1
m:
	if ae != 0 {
		goto n
	}
	G = g
o:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(h == 2) != 0 {
		goto p
	}
q:
	ck = m.G1
	if ck == 0 {
		goto r
	}
	Y = G
s:
	cl = m.G1
	if cl == 0 {
		goto t
	}
	Z = Y
u:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 3) != 0 {
		goto v
	}
w:
	cp = m.G1
	if cp == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	aF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(K)+8))
	g = aE
	L = aF
	N = aG
	goto g
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = J
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = I
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = i
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 12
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
	i = N
	ad = N
	goto k
l:
	ae = aO
	goto m
n:
	aR = m.G1
	if aR != 0 {
		goto y
	}
	if g == 0 {
		goto z
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = af
	ag = base.B2i32(af&1 == 0)
A:
	aS = m.G1
	if ag|aS == 0 {
		goto B
	}
	aT = m.G1
	ah = 0
	if base.B2i32(aT == ah)|base.B2i32(h == ah) != 0 {
		goto C
	}
	ai = j
D:
	o = ai
E:
	aW = m.G1
	aj = 0
	if base.B2i32(aW == aj)&base.B2i32(o < aj) != 0 {
		Y = o
		goto s
	}
	p = o
F:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
	R = p
H:
	bN = m.G1
	if bN == 0 {
		goto I
	}
	G = R
	goto o
y:
	j = g
	ag = l1
	goto A
z:
	p = 10
	goto F
B:
	o = j >> 1
	goto E
C:
	m.StepsLeft = b - 1
	aU = Fn7454(m, j)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		I = j
		J = 0
		goto a
	}
	ai = aU
	goto D
G:
	k = 0
	aY = m.G1
	if aY == 2 {
		goto J
	}
	O = L
	e = p
	q = k
	ak = k
	r = k
	s = k
K:
	a9 = m.G1
	if a9 == 2 {
		goto L
	}
	l = k
M:
	bg = m.G1
	if bg == 0 {
		goto N
	}
	u = O
	c = ak
O:
	bi = m.G1
	al = 0
	if base.B2i32(bi == al)|base.B2i32(l == al) != 0 {
		goto P
	}
	am = u
Q:
	bl = m.G1
	if bl == 0 {
		goto R
	}
	v = am
S:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(l == 1) != 0 {
		goto T
	}
U:
	bp = m.G1
	if bp == 0 {
		goto V
	}
	w = v
	x = r
	y = s
W:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(l == 2) != 0 {
		goto X
	}
	n = w
Y:
	bw = m.G1
	if bw != 0 {
		goto Z
	}
	Q = base.B2i32(q == 0)
aa:
	bx = m.G1
	if bx == 0 {
		goto ab
	}
	z = n
ac:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(l == 3) != 0 {
		goto ad
	}
ae:
	bB = m.G1
	if bB == 0 {
		goto af
	}
	A = z
c:
	bC = m.G1
	if bC == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = 1
	bM = m.G1
	if bM == at {
		I = p
		J = at
		goto a
	}
	R = as
	goto H
J:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 24
	a2 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = a3
	e = a8
	q = a4
	ak = a5
	r = a6
	s = a7
	goto K
b:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = F
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = E
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 24
	as = 0
	goto d
L:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	l = bf
	goto M
N:
	bh = m.G0
	t = bh - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = O
	u = t + 12
	c = t
	goto O
P:
	m.StepsLeft = b - 1
	bj = Fn9619(m, u)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		B = u
		C = e
		D = r
		E = s
		F = 0
		goto b
	}
	am = bj
	goto Q
R:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = bm
	goto S
T:
	m.StepsLeft = b - 1
	Fn9624(m, v)
	a = m.M
	b = m.StepsLeft
	an = 1
	bo = m.G1
	if bo == an {
		B = v
		C = e
		D = r
		E = s
		F = an
		goto b
	}
	goto U
V:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = P + 16
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if bq&32 != 0 {
		goto ah
	}
	ap = ao
ai:
	if q != 0 {
		goto aj
	}
	aq = c + 8
ak:
	bs = *(*int32)(unsafe.Add(a, uint32(P+12)))
	w = bs
	x = ap
	y = aq
	goto W
ah:
	br = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = br
	goto ai
aj:
	aq = 0
	goto ak
X:
	m.StepsLeft = b - 1
	bu = Fn4255(m, x, w, y, 0, e, 7)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		B = w
		C = e
		D = x
		E = y
		F = 2
		goto b
	}
	n = bu
	goto Y
Z:
	Q = e
	goto aa
ab:
	if Q != 0 {
		A = n
		goto c
	}
	if n != 2 {
		A = n
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = by
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4262(m, z)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		B = z
		C = Q
		D = x
		E = y
		F = 3
		goto b
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.G0 = c + 16
	if A == 2 {
		goto al
	}
	ar = A
am:
	as = ar
	goto d
al:
	ar = 1
	goto am
I:
	m.G0 = i + 16
	m.StepsLeft = b
	return R
p:
	au = 0
	bP = m.G1
	if bP == 2 {
		goto an
	}
	H = G
	T = au
	U = 1
ao:
	bX = m.G1
	if bX == 2 {
		goto ap
	}
	V = au
aq:
	b4 = m.G1
	av = 0
	if base.B2i32(b4 == av)|base.B2i32(V == av) != 0 {
		goto ar
	}
	W = H
as:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(V == 1) != 0 {
		goto at
	}
au:
	b9 = m.G1
	if b9 == 0 {
		goto av
	}
aw:
	cj = m.G1
	if cj == 1 {
		I = G
		J = 2
		goto a
	}
	goto q
an:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 12
	bT = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	bV = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(S)+8))
	H = bU
	T = bV
	U = bW
	goto ao
e:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ay
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ax
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = U
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 12
	goto aw
ap:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	V = b3
	goto aq
ar:
	m.StepsLeft = b - 1
	b5 = Fn10851(m, H, T, U)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		ax = H
		ay = 0
		goto e
	}
	W = b5
	goto as
at:
	m.StepsLeft = b - 1
	Fn5257(m, W)
	a = m.M
	b = m.StepsLeft
	aw = 1
	b8 = m.G1
	if b8 == aw {
		ax = W
		ay = aw
		goto e
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = cm
	goto u
v:
	m.StepsLeft = b - 1
	Fn5083(m, Z, 25295570, i)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		I = Z
		J = 3
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, av, aw, ax, ay, az, f, aA, aB, aC, aD, aE, c, g, j, y int32
	var X, aF, aG, aH, aI, aJ, aK, aL, k, aM, aN, aO, Y, aP, aQ, d int32
	var z, Z, aa, aR, ab, l, aS, aT, aU, aV, aW, n, aX, aY, aZ, a0 int32
	var h, ac, ad, ae, a1, a2, a3, a4, a5, a6, a7, A, a8, a9, e, ba int32
	var B, C, D, bb, af, ag, bc, bd, E, be, F, bf, bg, bh, ah, ai int32
	var bi, bj, bk, bl, bm, bn, o, bo, bp, bq, br, bs, bt, bu, p, bv int32
	var bw, bx, q, r, s, by, bz, bA, bB, bC, bD, t, bE, bF, bG, bH int32
	var u, G, H, I, bI, bJ, bK, bL, bM, bN, bO, bP, aj, ak, bQ, bR int32
	var al, bS, bT, bU, bV, bW, bX, bY, v, bZ, b0, b1, am, an, b2, J int32
	var b3, K, ao, ap, b4, aq, b5, b6, b7, b8, b9, L, ca, cb, cc, w int32
	var N, O, cd, ce, cf, cg, ch, ci, cj, P, ck, ar, cl, cm, Q, cn int32
	var as, co, cp, at, au, cq, cr, cs, ct, cu, cv, R, cw, cx, cy, cz int32
	var cA, S, T, U, V, cB, cC, cD, cE, cF, cG, i, cH, cI, cJ int32
	var W int64
	_ = bf
	x = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	c = l0
	g = l1
	j = l2
	y = x
	X = x
g:
	aF = m.G1
	if aF == 2 {
		goto h
	}
	k = x
i:
	aM = m.G1
	aN = m.G1
	if aN != 0 {
		goto j
	}
	aO = m.G0
	Y = aO - 16
	m.G0 = Y
	aP = *(*int32)(unsafe.Add(a, _consts[91]))
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	d = Y
	z = aP
	Z = aQ
k:
	if Z != 0 {
		goto l
	}
	aa = 1
m:
	if aa != 0 {
		goto n
	}
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
	p = j
q:
	bv = m.G1
	if bv == 0 {
		goto r
	}
	q = c
	r = g
	s = p
s:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	J = q
u:
	b3 = m.G1
	if b3 == 0 {
		goto v
	}
	K = J
	ao = r
	ap = s
w:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	cA = m.G1
	if cA == 0 {
		goto z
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
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aA
	g = aE
	j = aB
	y = aC
	X = aD
	goto g
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = V
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 20
	m.StepsLeft = b
	return 0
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
	d = y
	z = X
	Z = y
	goto k
l:
	aa = aM
	goto m
n:
	aR = m.G1
	ab = 0
	if base.B2i32(aR == ab)|base.B2i32(k == ab) != 0 {
		goto A
	}
B:
	bs = m.G1
	if bs == 0 {
		goto C
	}
D:
	goto o
A:
	l = 0
	aS = m.G1
	if aS == 2 {
		goto E
	}
	h = 25300140
	ac = l
	ad = l
	ae = l
F:
	a1 = m.G1
	if a1 == 2 {
		goto G
	}
	A = l
H:
	a8 = m.G1
	if a8 == 0 {
		goto I
	}
	B = ac
	C = ad
	D = ae
J:
	bb = m.G1
	af = 0
	if base.B2i32(bb == af)|base.B2i32(A == af) != 0 {
		goto K
	}
	E = h
L:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(A == 1) != 0 {
		goto M
	}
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
		S = c
		T = g
		U = j
		V = 0
		goto a
	}
	goto B
E:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 16
	aW = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = aX
	ac = a0
	ad = aY
	ae = aZ
	goto F
c:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ai
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = D
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 16
	goto b
G:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	A = a7
	goto H
I:
	a9 = m.G0
	e = a9 - 32
	m.G0 = e
	W = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
	m.StepsLeft = b - 1
	ba = Fn12728(m, h)
	a = m.M
	b = m.StepsLeft
	B = e
	C = e + 8
	D = ba
	goto J
K:
	ag = 0
	m.StepsLeft = b - 1
	bc = Fn9537(m, C, h, D, ag)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		ah = h
		ai = ag
		goto c
	}
	E = bc
	goto L
M:
	F = 1
	m.StepsLeft = b - 1
	bf = Fn7260(m, E, F)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == F {
		ah = E
		ai = F
		goto c
	}
	goto N
O:
	m.G0 = B + 32
	goto b
C:
	bt = 1
	*(*uint8)(unsafe.Add(a, _consts[92])) = uint8(bt)
	goto D
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	p = base.B2i32(2 <= uint32(c))
	goto q
r:
	if p != 0 {
		K = c
		ao = g
		ap = p
		goto w
	}
	if c != 0 {
		goto P
	}
Q:
	bx = *(*int32)(unsafe.Add(a, _consts[93]))
	q = c + 1
	r = bx
	s = d + 8
	goto s
P:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bw
	goto Q
t:
	bz = m.G1
	if bz == 2 {
		goto R
	}
	u = r
	G = z
	H = q
	I = s
S:
	bI = m.G1
	bJ = m.G1
	if bJ == 2 {
		goto T
	}
	aj = 0
U:
	if base.B2i32(bI == 0)|base.B2i32(aj == 0) != 0 {
		goto V
	}
	al = u
W:
	bS = m.G1
	if bS == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = 1
	b2 = m.G1
	if b2 == an {
		S = q
		T = r
		U = s
		V = an
		goto a
	}
	J = am
	goto u
R:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bE
	G = bF
	H = bG
	I = bH
	goto S
Y:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = I
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	am = 0
	goto d
T:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	aj = bP
	goto U
V:
	ak = 1
	m.StepsLeft = b - 1
	bQ = Fn10918(m, u, G, H, I, ak)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == ak {
		goto Y
	}
	al = bQ
	goto W
X:
	am = al
	goto d
v:
	m.G0 = d + 16
	m.StepsLeft = b
	return J
x:
	aq = 0
	b5 = m.G1
	if b5 == 2 {
		goto Z
	}
	w = K
	N = aq
	O = 1
aa:
	cd = m.G1
	if cd == 2 {
		goto ab
	}
	P = aq
ac:
	ck = m.G1
	ar = 0
	if base.B2i32(ck == ar)|base.B2i32(P == ar) != 0 {
		goto ad
	}
	Q = w
ae:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(P == 1) != 0 {
		goto af
	}
ag:
	cp = m.G1
	if cp == 0 {
		goto ah
	}
ai:
	cz = m.G1
	if cz == 1 {
		S = K
		T = ao
		U = ap
		V = 2
		goto a
	}
	goto y
Z:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 12
	b9 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(L)))
	cb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(L)+8))
	w = ca
	N = cb
	O = cc
	goto aa
e:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = au
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(R))) = at
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = O
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 12
	goto ai
ab:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	P = cj
	goto ac
ad:
	m.StepsLeft = b - 1
	cl = Fn10851(m, w, N, O)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		at = w
		au = 0
		goto e
	}
	Q = cl
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5257(m, Q)
	a = m.M
	b = m.StepsLeft
	as = 1
	co = m.G1
	if co == as {
		at = Q
		au = as
		goto e
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, av, aw, ax, ay, az, f, aA, aB, aC, aD, aE, c, g, j, y int32
	var X, aF, aG, aH, aI, aJ, aK, aL, k, aM, aN, aO, Y, aP, aQ, d int32
	var z, Z, aa, aR, ab, l, aS, aT, aU, aV, aW, n, aX, aY, aZ, a0 int32
	var h, ac, ad, ae, a1, a2, a3, a4, a5, a6, a7, A, a8, a9, e, ba int32
	var B, C, D, bb, af, ag, bc, bd, E, be, F, bf, bg, bh, ah, ai int32
	var bi, bj, bk, bl, bm, bn, o, bo, bp, bq, br, bs, bt, bu, p, bv int32
	var bw, bx, q, r, s, by, bz, bA, bB, bC, bD, t, bE, bF, bG, bH int32
	var u, G, H, I, bI, bJ, bK, bL, bM, bN, bO, bP, aj, ak, bQ, bR int32
	var al, bS, bT, bU, bV, bW, bX, bY, v, bZ, b0, b1, am, an, b2, J int32
	var b3, K, ao, ap, b4, aq, b5, b6, b7, b8, b9, L, ca, cb, cc, w int32
	var N, O, cd, ce, cf, cg, ch, ci, cj, P, ck, ar, cl, cm, Q, cn int32
	var as, co, cp, at, au, cq, cr, cs, ct, cu, cv, R, cw, cx, cy, cz int32
	var cA, S, T, U, V, cB, cC, cD, cE, cF, cG, i, cH, cI, cJ int32
	var W int64
	_ = bf
	x = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	c = l0
	g = l1
	j = l2
	y = x
	X = x
g:
	aF = m.G1
	if aF == 2 {
		goto h
	}
	k = x
i:
	aM = m.G1
	aN = m.G1
	if aN != 0 {
		goto j
	}
	aO = m.G0
	Y = aO - 16
	m.G0 = Y
	aP = *(*int32)(unsafe.Add(a, _consts[94]))
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	d = Y
	z = aP
	Z = aQ
k:
	if Z != 0 {
		goto l
	}
	aa = 1
m:
	if aa != 0 {
		goto n
	}
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
	p = j
q:
	bv = m.G1
	if bv == 0 {
		goto r
	}
	q = c
	r = g
	s = p
s:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	J = q
u:
	b3 = m.G1
	if b3 == 0 {
		goto v
	}
	K = J
	ao = r
	ap = s
w:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	cA = m.G1
	if cA == 0 {
		goto z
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
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aA
	g = aE
	j = aB
	y = aC
	X = aD
	goto g
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = V
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 20
	m.StepsLeft = b
	return 0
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
	d = y
	z = X
	Z = y
	goto k
l:
	aa = aM
	goto m
n:
	aR = m.G1
	ab = 0
	if base.B2i32(aR == ab)|base.B2i32(k == ab) != 0 {
		goto A
	}
B:
	bs = m.G1
	if bs == 0 {
		goto C
	}
D:
	goto o
A:
	l = 0
	aS = m.G1
	if aS == 2 {
		goto E
	}
	h = 25300140
	ac = l
	ad = l
	ae = l
F:
	a1 = m.G1
	if a1 == 2 {
		goto G
	}
	A = l
H:
	a8 = m.G1
	if a8 == 0 {
		goto I
	}
	B = ac
	C = ad
	D = ae
J:
	bb = m.G1
	af = 0
	if base.B2i32(bb == af)|base.B2i32(A == af) != 0 {
		goto K
	}
	E = h
L:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(A == 1) != 0 {
		goto M
	}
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
		S = c
		T = g
		U = j
		V = 0
		goto a
	}
	goto B
E:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 16
	aW = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = aX
	ac = a0
	ad = aY
	ae = aZ
	goto F
c:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ai
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = D
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 16
	goto b
G:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	A = a7
	goto H
I:
	a9 = m.G0
	e = a9 - 32
	m.G0 = e
	W = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
	m.StepsLeft = b - 1
	ba = Fn12728(m, h)
	a = m.M
	b = m.StepsLeft
	B = e
	C = e + 8
	D = ba
	goto J
K:
	ag = 0
	m.StepsLeft = b - 1
	bc = Fn9537(m, C, h, D, ag)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		ah = h
		ai = ag
		goto c
	}
	E = bc
	goto L
M:
	F = 1
	m.StepsLeft = b - 1
	bf = Fn7260(m, E, F)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == F {
		ah = E
		ai = F
		goto c
	}
	goto N
O:
	m.G0 = B + 32
	goto b
C:
	bt = 1
	*(*uint8)(unsafe.Add(a, _consts[92])) = uint8(bt)
	goto D
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	p = base.B2i32(2 <= uint32(c))
	goto q
r:
	if p != 0 {
		K = c
		ao = g
		ap = p
		goto w
	}
	if c != 0 {
		goto P
	}
Q:
	bx = *(*int32)(unsafe.Add(a, _consts[93]))
	q = c + 1
	r = bx
	s = d + 8
	goto s
P:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bw
	goto Q
t:
	bz = m.G1
	if bz == 2 {
		goto R
	}
	u = r
	G = z
	H = q
	I = s
S:
	bI = m.G1
	bJ = m.G1
	if bJ == 2 {
		goto T
	}
	aj = 0
U:
	if base.B2i32(bI == 0)|base.B2i32(aj == 0) != 0 {
		goto V
	}
	al = u
W:
	bS = m.G1
	if bS == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = 1
	b2 = m.G1
	if b2 == an {
		S = q
		T = r
		U = s
		V = an
		goto a
	}
	J = am
	goto u
R:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bE
	G = bF
	H = bG
	I = bH
	goto S
Y:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = I
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	am = 0
	goto d
T:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	aj = bP
	goto U
V:
	ak = 1
	m.StepsLeft = b - 1
	bQ = Fn10918(m, u, G, H, I, ak)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == ak {
		goto Y
	}
	al = bQ
	goto W
X:
	am = al
	goto d
v:
	m.G0 = d + 16
	m.StepsLeft = b
	return J
x:
	aq = 0
	b5 = m.G1
	if b5 == 2 {
		goto Z
	}
	w = K
	N = aq
	O = 1
aa:
	cd = m.G1
	if cd == 2 {
		goto ab
	}
	P = aq
ac:
	ck = m.G1
	ar = 0
	if base.B2i32(ck == ar)|base.B2i32(P == ar) != 0 {
		goto ad
	}
	Q = w
ae:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(P == 1) != 0 {
		goto af
	}
ag:
	cp = m.G1
	if cp == 0 {
		goto ah
	}
ai:
	cz = m.G1
	if cz == 1 {
		S = K
		T = ao
		U = ap
		V = 2
		goto a
	}
	goto y
Z:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 12
	b9 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(L)))
	cb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(L)+8))
	w = ca
	N = cb
	O = cc
	goto aa
e:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = au
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(R))) = at
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = O
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 12
	goto ai
ab:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	P = cj
	goto ac
ad:
	m.StepsLeft = b - 1
	cl = Fn10851(m, w, N, O)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		at = w
		au = 0
		goto e
	}
	Q = cl
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5257(m, Q)
	a = m.M
	b = m.StepsLeft
	as = 1
	co = m.G1
	if co == as {
		at = Q
		au = as
		goto e
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10165(m *base.Module, l0 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, _consts[24]))
	h = base.B2i32(af != ag)
	i = d
	j = c + 8
	goto j
c:
	switch d {
	case 0:
		e = 28510708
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
	A = 28512220
y:
	e = A
	goto a
w:
	e = 28510704
	goto a
v:
	e = 28510700
	goto a
x:
	A = 28510636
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
	al = Fn10126(m, k, i, l)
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
	ap = *(*int32)(unsafe.Add(a, _consts[95]))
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
	aI = Fn10918(m, p, u, v, w, F)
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
func Fn10214(m *base.Module, l0 int32) int32 {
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
	if A == 27866428 {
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
	Fn5123(m, r, 27866428)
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
	Fn5124(m, c, 25185574)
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
	bj = Fn10130(m, l, 4728, u)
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
func Fn10311(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, au, av, aw, ax, ay, d, az, aA, aB, aC, aD, aE, v, w, P int32
	var Q, x, y, aF, aG, aH, aI, aJ, aK, aL, z, aM, R, S, A, l int32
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
	Q = c
	x = c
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
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = az
	w = aA
	P = aE
	Q = aB
	x = aD
	y = aC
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
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = aT
	V = aX
	W = aU
	B = aW
	n = aV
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
	a7 = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	a8 = Fn5802(m, 24)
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
	bb = Fn5649(m, h, 8199, 24)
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
	m.StepsLeft = b - 1
	aa = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aa
	s = aa
	goto E
F:
	m.StepsLeft = b - 1
	bg = Fn5648(m, s, r, 7, 24)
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
	bk = Fn5746(m, 0, 4)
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
	ah = *(*int32)(unsafe.Add(a, _consts[17]))
	if ah != 0 {
		goto R
	}
	ai = *(*int32)(unsafe.Add(a, _consts[42]))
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
	bH = Fn4031(m, t, N)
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
func Fn10359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ac, ad, ae, af, ag, c, ah, ai, aj, ak, al, am, an, ao, ap int32
	var i, f, j, t, u, v, w, x, y, aq, ar, as, at, au, av, aw int32
	var k, ax, K, l, ay, az, aA, aB, aC, n, aD, aE, aF, aG, o, z int32
	var A, L, aH, aI, aJ, aK, aL, aM, aN, N, aO, aP, aQ, B, C, aR int32
	var O, aS, aT, P, aU, aV, aW, aX, aY, aZ, a0, p, a1, a2, a3, Q int32
	var a4, d, a5, a6, D, R, S, q, a7, a8, T, a9, r, ba, bb, E int32
	var bc, U, bd, be, bf, bg, bh, V, bi, bj, g, h, bk, bl, bm, bn int32
	var bo, bp, bq, W, br, X, bs, bt, Y, bu, bv, bw, bx, by, bz, bA int32
	var bB, Z, bC, bD, bE, aa, bF, ab, bG, F, G, H, I, J, bH, bI int32
	var bJ, bK, bL, bM, e, bN, bO, bP int32
	s = 0
	ac = m.G1
	if ac == 2 {
		goto f
	}
	i = l0
	f = l1
	j = l2
	t = l3
	u = l4
	v = l5
	w = l6
	x = s
	y = s
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	k = s
i:
	ax = m.G1
	K = 0
	if base.B2i32(ax == K)|base.B2i32(k == K) != 0 {
		goto j
	}
	d = y
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	q = x
m:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
	r = i
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	E = f
q:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(k == 2) != 0 {
		goto r
	}
	ab = r
s:
	bG = m.G1
	if bG == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 36
	ag = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = ah
	f = ap
	j = ai
	t = aj
	u = ak
	v = al
	w = am
	x = an
	y = ao
	goto g
b:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = J
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 36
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
	k = aw
	goto i
j:
	l = 0
	ay = m.G1
	if ay == 2 {
		goto u
	}
	o = l
	z = l
	A = j
	L = l
v:
	aH = m.G1
	if aH == 2 {
		goto w
	}
	N = l
x:
	aO = m.G1
	if aO == 0 {
		goto y
	}
	B = A
	C = L
z:
	aR = m.G1
	O = 0
	if base.B2i32(aR == O)|base.B2i32(N == O) != 0 {
		goto A
	}
	P = o
B:
	aU = m.G1
	if aU == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G1
	if a4 == 1 {
		F = i
		G = f
		H = x
		I = y
		J = 0
		goto b
	}
	d = Q
	goto k
u:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = aD
	z = aE
	A = aF
	L = aG
	goto v
D:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = C
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	Q = 0
	goto c
w:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	N = aN
	goto x
y:
	aP = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	aQ = Fn4604(m, A)
	a = m.M
	b = m.StepsLeft
	B = aQ
	C = aP
	goto z
A:
	m.StepsLeft = b - 1
	aS = Fn9555(m, C, o, z, B)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto D
	}
	P = aS
	goto B
C:
	Q = P
	goto c
l:
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 0
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a6 & -3145729
	D = f << 20
	if D != 0 {
		goto E
	}
	R = 1024
F:
	if uint32(D) < uint32(f) {
		goto G
	}
	S = R
H:
	q = S
	goto m
E:
	R = D
	goto F
G:
	S = f
	goto H
n:
	m.StepsLeft = b - 1
	a8 = Fn10360(m, d, i, f, j, t, u, v, 0, w, q)
	a = m.M
	b = m.StepsLeft
	T = 1
	a9 = m.G1
	if a9 == T {
		F = i
		G = f
		H = q
		I = d
		J = T
		goto b
	}
	r = a8
	goto o
p:
	bb = *(*int32)(unsafe.Add(a, _consts[12]))
	E = bb
	goto q
r:
	U = 0
	bd = m.G1
	if bd == 2 {
		goto I
	}
	g = r
	h = E
J:
	bk = m.G1
	if bk == 2 {
		goto K
	}
	W = U
L:
	br = m.G1
	if br != 0 {
		goto M
	}
	X = base.B2i32(g == 0)
N:
	bs = m.G1
	if bs == 0 {
		goto O
	}
P:
	bt = m.G1
	Y = 0
	if base.B2i32(bt == Y)|base.B2i32(W == Y) != 0 {
		goto Q
	}
a:
	bv = m.G1
	if bv == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bF = m.G1
	if bF == 1 {
		F = r
		G = E
		H = q
		I = d
		J = 2
		goto b
	}
	ab = aa
	goto s
I:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(V)))
	bj = *(*int32)(unsafe.Add(a, uint32(V)+4))
	g = bi
	h = bj
	goto J
S:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = g
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = h
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	aa = 0
	goto e
K:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	W = bq
	goto L
M:
	X = U
	goto N
O:
	if X != 0 {
		goto a
	}
	if g&3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = h
	if h == 0 {
		goto a
	}
	if h&3 != 0 {
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5653(m, g, h)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto S
	}
	goto a
R:
	aa = g
	goto e
t:
	m.StepsLeft = b
	return ab
}
func Fn10365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ac, ad, ae, af, ag, c, ah, ai, aj, ak, al, am, an, ao, ap int32
	var i, f, j, t, u, v, w, x, y, aq, ar, as, at, au, av, aw int32
	var k, ax, K, l, ay, az, aA, aB, aC, n, aD, aE, aF, aG, o, z int32
	var A, L, aH, aI, aJ, aK, aL, aM, aN, N, aO, aP, aQ, B, C, aR int32
	var O, aS, aT, P, aU, aV, aW, aX, aY, aZ, a0, p, a1, a2, a3, Q int32
	var a4, d, a5, a6, D, R, S, q, a7, a8, T, a9, r, ba, bb, E int32
	var bc, U, bd, be, bf, bg, bh, V, bi, bj, g, h, bk, bl, bm, bn int32
	var bo, bp, bq, W, br, X, bs, bt, Y, bu, bv, bw, bx, by, bz, bA int32
	var bB, Z, bC, bD, bE, aa, bF, ab, bG, F, G, H, I, J, bH, bI int32
	var bJ, bK, bL, bM, e, bN, bO, bP int32
	s = 0
	ac = m.G1
	if ac == 2 {
		goto f
	}
	i = l0
	f = l1
	j = l2
	t = l3
	u = l4
	v = l5
	w = l6
	x = s
	y = s
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	k = s
i:
	ax = m.G1
	K = 0
	if base.B2i32(ax == K)|base.B2i32(k == K) != 0 {
		goto j
	}
	d = y
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	q = x
m:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
	r = i
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	E = f
q:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(k == 2) != 0 {
		goto r
	}
	ab = r
s:
	bG = m.G1
	if bG == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 36
	ag = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = ah
	f = ap
	j = ai
	t = aj
	u = ak
	v = al
	w = am
	x = an
	y = ao
	goto g
b:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = J
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 36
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
	k = aw
	goto i
j:
	l = 0
	ay = m.G1
	if ay == 2 {
		goto u
	}
	o = l
	z = l
	A = j
	L = l
v:
	aH = m.G1
	if aH == 2 {
		goto w
	}
	N = l
x:
	aO = m.G1
	if aO == 0 {
		goto y
	}
	B = A
	C = L
z:
	aR = m.G1
	O = 0
	if base.B2i32(aR == O)|base.B2i32(N == O) != 0 {
		goto A
	}
	P = o
B:
	aU = m.G1
	if aU == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G1
	if a4 == 1 {
		F = i
		G = f
		H = x
		I = y
		J = 0
		goto b
	}
	d = Q
	goto k
u:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = aD
	z = aE
	A = aF
	L = aG
	goto v
D:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = C
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	Q = 0
	goto c
w:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	N = aN
	goto x
y:
	aP = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	aQ = Fn4604(m, A)
	a = m.M
	b = m.StepsLeft
	B = aQ
	C = aP
	goto z
A:
	m.StepsLeft = b - 1
	aS = Fn9555(m, C, o, z, B)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto D
	}
	P = aS
	goto B
C:
	Q = P
	goto c
l:
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 0
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a6 & -3145729
	D = f << 20
	if D != 0 {
		goto E
	}
	R = 1024
F:
	if uint32(D) < uint32(f) {
		goto G
	}
	S = R
H:
	q = S
	goto m
E:
	R = D
	goto F
G:
	S = f
	goto H
n:
	m.StepsLeft = b - 1
	a8 = Fn10360(m, d, i, f, j, t, u, 2, v, w, q)
	a = m.M
	b = m.StepsLeft
	T = 1
	a9 = m.G1
	if a9 == T {
		F = i
		G = f
		H = q
		I = d
		J = T
		goto b
	}
	r = a8
	goto o
p:
	bb = *(*int32)(unsafe.Add(a, _consts[12]))
	E = bb
	goto q
r:
	U = 0
	bd = m.G1
	if bd == 2 {
		goto I
	}
	g = r
	h = E
J:
	bk = m.G1
	if bk == 2 {
		goto K
	}
	W = U
L:
	br = m.G1
	if br != 0 {
		goto M
	}
	X = base.B2i32(g == 0)
N:
	bs = m.G1
	if bs == 0 {
		goto O
	}
P:
	bt = m.G1
	Y = 0
	if base.B2i32(bt == Y)|base.B2i32(W == Y) != 0 {
		goto Q
	}
a:
	bv = m.G1
	if bv == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bF = m.G1
	if bF == 1 {
		F = r
		G = E
		H = q
		I = d
		J = 2
		goto b
	}
	ab = aa
	goto s
I:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(V)))
	bj = *(*int32)(unsafe.Add(a, uint32(V)+4))
	g = bi
	h = bj
	goto J
S:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = g
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = h
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	aa = 0
	goto e
K:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	W = bq
	goto L
M:
	X = U
	goto N
O:
	if X != 0 {
		goto a
	}
	if g&3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = h
	if h == 0 {
		goto a
	}
	if h&3 != 0 {
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5653(m, g, h)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto S
	}
	goto a
R:
	aa = g
	goto e
t:
	m.StepsLeft = b
	return ab
}
func Fn10701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	av = *(*int32)(unsafe.Add(a, _consts[84]))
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
	aU = Fn9419(m, B, n)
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
	m.StepsLeft = b - 1
	T = Fn11144(m)
	a = m.M
	b = m.StepsLeft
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
	aY = Fn5645(m, p, y, D, C, E, 36)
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
	Fn10704(m, d, 4981, q, 0)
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
func Fn11021(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, X, Y, Z, aa, ab, ac, A, ad, o, p, B, C, q, D, E int32
	var r, F, s, t, ae, af, u, ag, G, e, i, H, v, ah, w, I int32
	var ai, j, aj, x, k, ak, J, al, K, am, y, an, L, f, g, ao int32
	var N, ap, aq, l, ar, O, as, at, c, h, au, d, av, P, Q, aw int32
	var ax, ay, az, aA, R, aB, aC, z, n, aD, aE, aF, aG, aH, aI, aJ int32
	var S, aK, aL, T, aM, U, aN, aO, aP, aQ, aR, aS, aT, aU, V, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	W = m.G1
	if W == 2 {
		goto g
	}
	A = 0
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
j:
	av = m.G1
	P = 0
	if base.B2i32(av == P)|base.B2i32(A == P) != 0 {
		goto k
	}
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	m.StepsLeft = b
	return 0
g:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	A = ac
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = *(*int32)(unsafe.Add(a, uint32(o+16)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	C = B & 128
	if C != 0 {
		goto o
	}
	r = p
	F = B
p:
	if F&2 == 0 {
		goto q
	}
	G = r
r:
	e = 1
	i = *(*int32)(unsafe.Add(a, uint32(G-8)))
	if i == 0 {
		d = e
		goto b
	}
	if i&3 != 0 {
		d = e
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if H&31 != 26 {
		d = e
		goto b
	}
	switch int32(uint32(H)>>12)&31 - 1 {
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
	q = o + 44
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E&128 != 0 {
		q = q + 28
		goto t
	}
	r = D
	F = E
	goto p
c:
	if C != 0 {
		goto u
	}
	j = p
v:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aj&2 == 0 {
		goto w
	}
	L = j
x:
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(L-8)))
	if g == f {
		c = f
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	switch int32(uint32(ao)>>12)&31 - 1 {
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
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	d = au & 7
	goto b
q:
	s = r
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s-8)))
	if t == 0 {
		goto f
	}
	if t&3 != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if ae&127007 == 4122 {
		goto c
	}
f:
	af = *(*int32)(unsafe.Add(a, uint32(s-4)))
	u = af & -4
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ag&2 == 0 {
		s = u
		goto B
	}
	G = u
	goto r
s:
	v = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if v == 0 {
		d = e
		goto b
	}
	if v&3 != 0 {
		d = e
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if ah&127007 != 4122 {
		d = e
		goto b
	}
	goto c
u:
	w = o + 44
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ai&128 != 0 {
		w = w + 28
		goto C
	}
	j = I
	goto v
w:
	x = j
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(x-8)))
	if k == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	switch int32(uint32(ak)>>12)&31 - 1 {
	case 0:
		c = k
		goto a
	default:
	case 5:
		goto E
	}
e:
	am = *(*int32)(unsafe.Add(a, uint32(x-4)))
	y = am & -4
	an = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if an&2 == 0 {
		x = y
		goto D
	}
	L = y
	goto x
E:
	J = *(*int32)(unsafe.Add(a, uint32(k+8)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if al&15 != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if K != 0 {
		c = K
		goto a
	}
	goto e
z:
	l = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if l == 0 {
		c = f
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	switch int32(uint32(ar)>>12)&31 - 1 {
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
	N = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ap&15 != 0 {
		c = f
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(N+12)))
	h = aq
	goto d
F:
	c = l
	goto a
G:
	O = *(*int32)(unsafe.Add(a, uint32(l+8)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if as&15 != 0 {
		c = f
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(O+12)))
	h = at
	goto d
k:
	Q = 0
	aw = m.G1
	if aw == 2 {
		goto H
	}
	z = 25272778
	n = Q
I:
	aD = m.G1
	if aD == 2 {
		goto J
	}
	S = Q
K:
	aK = m.G1
	if aK == 0 {
		goto L
	}
M:
	aM = m.G1
	U = 0
	if base.B2i32(aM == U)|base.B2i32(S == U) != 0 {
		goto N
	}
O:
	aO = m.G1
	if aO == 0 {
		goto P
	}
Q:
	aY = m.G1
	if aY == 1 {
		goto n
	}
	goto l
H:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 8
	aA = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	aC = *(*int32)(unsafe.Add(a, uint32(R)+4))
	z = aB
	n = aC
	goto I
R:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = n
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	goto Q
J:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	S = aJ
	goto K
L:
	aL = m.G0
	T = aL - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = n
	goto M
N:
	m.StepsLeft = b - 1
	Fn5111(m, z, n)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto R
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11022(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, X, Y, Z, aa, ab, ac, A, ad, o, p, B, C, q, D, E int32
	var r, F, s, t, ae, af, u, ag, G, d, i, H, v, ah, w, I int32
	var ai, j, aj, x, k, ak, J, al, K, am, y, an, L, f, g, ao int32
	var N, ap, aq, l, ar, O, as, at, c, h, au, e, av, P, Q, aw int32
	var ax, ay, az, aA, R, aB, aC, z, n, aD, aE, aF, aG, aH, aI, aJ int32
	var S, aK, aL, T, aM, U, aN, aO, aP, aQ, aR, aS, aT, aU, V, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	W = m.G1
	if W == 2 {
		goto g
	}
	A = 0
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
j:
	av = m.G1
	P = 0
	if base.B2i32(av == P)|base.B2i32(A == P) != 0 {
		goto k
	}
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	m.StepsLeft = b
	return 0
g:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	A = ac
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = *(*int32)(unsafe.Add(a, uint32(o+16)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	C = B & 128
	if C != 0 {
		goto o
	}
	r = p
	F = B
p:
	if F&2 == 0 {
		goto q
	}
	G = r
r:
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(G-8)))
	if i == d {
		e = d
		goto b
	}
	if i&3 != 0 {
		e = d
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if H&31 != 26 {
		e = d
		goto b
	}
	switch int32(uint32(H)>>12)&31 - 1 {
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
	q = o + 44
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E&128 != 0 {
		q = q + 28
		goto t
	}
	r = D
	F = E
	goto p
c:
	if C != 0 {
		goto u
	}
	j = p
v:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aj&2 == 0 {
		goto w
	}
	L = j
x:
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(L-8)))
	if g == f {
		c = f
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	switch int32(uint32(ao)>>12)&31 - 1 {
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
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	e = int32(uint32(au)>>3) & 1
	goto b
q:
	s = r
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s-8)))
	if t == 0 {
		goto f
	}
	if t&3 != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if ae&127007 == 4122 {
		goto c
	}
f:
	af = *(*int32)(unsafe.Add(a, uint32(s-4)))
	u = af & -4
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ag&2 == 0 {
		s = u
		goto B
	}
	G = u
	goto r
s:
	v = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if v == 0 {
		e = d
		goto b
	}
	if v&3 != 0 {
		e = d
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if ah&127007 != 4122 {
		e = d
		goto b
	}
	goto c
u:
	w = o + 44
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ai&128 != 0 {
		w = w + 28
		goto C
	}
	j = I
	goto v
w:
	x = j
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(x-8)))
	if k == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	switch int32(uint32(ak)>>12)&31 - 1 {
	case 0:
		c = k
		goto a
	default:
	case 5:
		goto E
	}
e:
	am = *(*int32)(unsafe.Add(a, uint32(x-4)))
	y = am & -4
	an = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if an&2 == 0 {
		x = y
		goto D
	}
	L = y
	goto x
E:
	J = *(*int32)(unsafe.Add(a, uint32(k+8)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if al&15 != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if K != 0 {
		c = K
		goto a
	}
	goto e
z:
	l = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if l == 0 {
		c = f
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	switch int32(uint32(ar)>>12)&31 - 1 {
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
	N = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ap&15 != 0 {
		c = f
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(N+12)))
	h = aq
	goto d
F:
	c = l
	goto a
G:
	O = *(*int32)(unsafe.Add(a, uint32(l+8)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if as&15 != 0 {
		c = f
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(O+12)))
	h = at
	goto d
k:
	Q = 0
	aw = m.G1
	if aw == 2 {
		goto H
	}
	z = 25272778
	n = Q
I:
	aD = m.G1
	if aD == 2 {
		goto J
	}
	S = Q
K:
	aK = m.G1
	if aK == 0 {
		goto L
	}
M:
	aM = m.G1
	U = 0
	if base.B2i32(aM == U)|base.B2i32(S == U) != 0 {
		goto N
	}
O:
	aO = m.G1
	if aO == 0 {
		goto P
	}
Q:
	aY = m.G1
	if aY == 1 {
		goto n
	}
	goto l
H:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 8
	aA = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	aC = *(*int32)(unsafe.Add(a, uint32(R)+4))
	z = aB
	n = aC
	goto I
R:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = n
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	goto Q
J:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	S = aJ
	goto K
L:
	aL = m.G0
	T = aL - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = n
	goto M
N:
	m.StepsLeft = b - 1
	Fn5111(m, z, n)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto R
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ab, ac, ad, ae, af, e, ag, ah, ai, aj, ak, c, r, s, F int32
	var G, al, am, an, ao, ap, aq, ar, t, as, i, f, at, H, au, d int32
	var u, av, v, I, aw, J, ax, K, j, k, l, n, ay, L, az, aA int32
	var o, aB, N, O, P, Q, p, w, x, y, aC, aD, aE, aF, aG, aH int32
	var z, aI, aJ, aK, q, A, B, aL, aM, aN, aO, aP, aQ, aR, C, aS int32
	var R, aT, aU, D, aV, S, aW, aX, T, U, aY, aZ, a0, a1, a2, a3 int32
	var E, a4, a5, a6, V, a7, a8, W, X, Y, Z, aa, a9, ba, bb, bc int32
	var bd, be, g, bf, bg, bh int32
	h = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	c = l0
	r = l2
	s = h
	F = h
	G = h
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	t = h
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	i = F
	f = G
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	j = c
	k = s
	l = i
	n = f
k:
	ay = m.G1
	L = 0
	if base.B2i32(ay == L)|base.B2i32(t == L) != 0 {
		goto l
	}
	o = j
m:
	aB = m.G1
	if aB == 0 {
		goto n
	}
	p = o
	w = k
	x = l
	y = n
a:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(t == 1) != 0 {
		goto o
	}
p:
	a8 = m.G1
	if a8 == 0 {
		goto q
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
	c = ag
	r = ah
	s = ak
	F = ai
	G = aj
	goto e
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = aa
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = X
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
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
	t = ar
	goto g
h:
	i = 1
	f = base.B2i32(c <= 0)
	goto i
j:
	if f != 0 {
		p = c
		w = s
		x = i
		y = f
		goto a
	}
	H = 1
	if c != H {
		goto r
	}
	d = i
	u = 2
s:
	if uint32(c) <= uint32(d) {
		v = H
		I = d
		goto t
	}
	av = *(*int32)(unsafe.Add(a, uint32(d<<2+l1)))
	v = base.B2i32(av&-3 == 0)
	I = d + 1
t:
	if I != c {
		p = c
		w = v
		x = d
		y = f
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c != 2 {
		goto u
	}
	J = u
v:
	ax = base.B2i32(uint32(c) < 3)
	if uint32(c) < 3 {
		goto w
	}
	K = u
x:
	j = base.B2i32(K&-3 != 0)
	k = v
	l = ax
	n = aw
	goto k
r:
	au = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	d = 2
	u = au
	goto s
u:
	J = 4
	goto v
w:
	K = J
	goto x
l:
	m.StepsLeft = b - 1
	az = Fn11057(m, r, n, j)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		W = j
		X = k
		Y = l
		Z = n
		aa = 0
		goto b
	}
	o = az
	goto m
n:
	switch o - 1 {
	case 0, 2:
		goto y
	case 1:
		goto z
	default:
		Q = o
	}
A:
	m.StepsLeft = b
	return Q
z:
	N = 0
	if k != 0 {
		goto B
	}
	O = 6
C:
	if l != 0 {
		goto D
	}
	P = O
E:
	Q = P
	goto A
y:
	m.StepsLeft = b
	return 6
B:
	O = N
	goto C
D:
	P = N
	goto E
o:
	aD = m.G1
	if aD == 2 {
		goto F
	}
	q = p
	A = 1
	B = 3
G:
	aL = m.G1
	if aL == 2 {
		goto H
	}
	C = 0
I:
	aS = m.G1
	R = 0
	if base.B2i32(aS == R)|base.B2i32(C == R) != 0 {
		goto J
	}
	D = q
K:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(C == 1) != 0 {
		goto L
	}
M:
	aX = m.G1
	if aX == 0 {
		goto N
	}
O:
	V = 1
	a7 = m.G1
	if a7 == V {
		W = p
		X = w
		Y = x
		Z = y
		aa = V
		goto b
	}
	goto p
F:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(z)+8))
	q = aI
	A = aJ
	B = aK
	goto G
c:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = U
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(E))) = T
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = B
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 12
	goto O
H:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	C = aR
	goto I
J:
	m.StepsLeft = b - 1
	aT = Fn10851(m, q, A, B)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		T = q
		U = 0
		goto c
	}
	D = aT
	goto K
L:
	m.StepsLeft = b - 1
	Fn5257(m, D)
	a = m.M
	b = m.StepsLeft
	S = 1
	aW = m.G1
	if aW == S {
		T = D
		U = S
		goto c
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11186(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ar, as, at, au, av, h, aw, ax, ay, az, c, d, T, U, aA int32
	var aB, aC, aD, aE, aF, aG, i, aH, aI, t, V, W, aJ, aK, X, j int32
	var Y, k, aL, aM, aN, e, u, l, aO, v, w, x, y, z, aP, Z int32
	var aa, aQ, aR, aS, aT, aU, A, aV, aW, aX, n, B, C, aY, aZ, a0 int32
	var a1, a2, a3, a4, D, a5, ab, a6, a7, E, a8, ac, a9, ba, ad, ae int32
	var bb, bc, bd, be, bf, bg, F, bh, bi, bj, bk, bl, af, o, bm, p int32
	var bn, ag, ah, bo, bp, bq, br, bs, q, bt, bu, bv, bw, G, H, I int32
	var J, bx, by, bz, bA, bB, bC, bD, bE, ai, K, bF, bG, f, bH, bI int32
	var bJ, bK, bL, bM, bN, r, bO, bP, bQ, aj, ak, bR, L, bS, bT, al int32
	var bU, bV, bW, bX, bY, bZ, b0, N, b1, b2, b3, b4, b5, b6, b7, am int32
	var b8, an, b9, O, ca, ao, ap, cb, cc, cd, ce, cf, cg, ch, aq, ci int32
	var cj, ck, cl, cm, cn, co, P, Q, R, S, cp, cq, cr, cs, ct, cu int32
	var s, cv, cw, cx int32
	g = 0
	ar = m.G1
	if ar == 2 {
		goto e
	}
	c = l0
	d = l1
	T = g
	U = g
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	i = g
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	j = T
	Y = g
	k = U
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	y = j
	z = k
l:
	aP = m.G1
	Z = 0
	if base.B2i32(aP == Z)|base.B2i32(i == Z) != 0 {
		goto m
	}
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	af = y
	o = z
p:
	bm = m.G1
	if bm != 0 {
		goto q
	}
	p = c + 76
r:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	L = d
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
v:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
x:
	co = m.G1
	if co == 0 {
		goto y
	}
	m.StepsLeft = b
	return
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	az = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = aw
	d = ax
	T = az
	U = ay
	goto f
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = S
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = Q
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	m.StepsLeft = b
	return
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	i = aG
	goto h
i:
	aI = *(*int32)(unsafe.Add(a, uint32(c+8)))
	t = aI + 16
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	W = t + 28
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aJ&2 != 0 {
		t = W
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(V-4)))
	X = aK & -4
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
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(c+4)))
	e = aM + aN<<2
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
	aO = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if Y == aO {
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
	aQ = m.G1
	if aQ == aa {
		goto B
	}
	n = 25245634
	B = d
	C = aa
C:
	aY = m.G1
	if aY == 2 {
		goto D
	}
	D = 0
E:
	a5 = m.G1
	ab = 0
	if base.B2i32(a5 == ab)|base.B2i32(D == ab) != 0 {
		goto F
	}
	E = n
G:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(D == 1) != 0 {
		goto H
	}
I:
	ba = m.G1
	if ba == 0 {
		goto J
	}
K:
	bk = m.G1
	if bk == 1 {
		P = d
		Q = y
		R = z
		S = 0
		goto a
	}
	goto n
B:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 12
	aU = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	aW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	n = aV
	B = aW
	C = aX
	goto C
c:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ae
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ad
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 12
	goto K
D:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	D = a4
	goto E
F:
	m.StepsLeft = b - 1
	a6 = Fn11183(m, n, B, C)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		ad = n
		ae = 0
		goto c
	}
	E = a6
	goto G
H:
	m.StepsLeft = b - 1
	Fn5257(m, E)
	a = m.M
	b = m.StepsLeft
	ac = 1
	a9 = m.G1
	if a9 == ac {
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
	bo = m.G1
	if bo == ag {
		goto L
	}
	G = d
	H = o
	I = ag
	J = ah
M:
	bx = m.G1
	by = m.G1
	if by == 2 {
		goto N
	}
	ai = ah
O:
	if base.B2i32(bx == 0)|base.B2i32(ai == 0) != 0 {
		goto P
	}
	f = J
Q:
	bH = m.G1
	if bH == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = 1
	bR = m.G1
	if bR == ak {
		P = d
		Q = p
		R = o
		S = ak
		goto a
	}
	L = aj
	goto t
L:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 16
	bs = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	G = bt
	H = bu
	I = bv
	J = bw
	goto M
S:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = K
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = J
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
	aj = 0
	goto d
N:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ai = bE
	goto O
P:
	K = 0
	m.StepsLeft = b - 1
	bF = Fn6225(m, 3, K, 16, K)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto S
	}
	f = bF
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
	bU = m.G1
	if bU == al {
		goto T
	}
	N = c
U:
	b1 = m.G1
	if b1 == 2 {
		goto V
	}
	am = 0
W:
	b8 = m.G1
	if b8 == 0 {
		goto X
	}
	O = N
Y:
	ca = m.G1
	ao = 0
	if base.B2i32(ca == ao)|base.B2i32(am == ao) != 0 {
		goto Z
	}
aa:
	cc = m.G1
	if cc == 0 {
		goto ab
	}
ac:
	cn = m.G1
	if cn == 1 {
		P = L
		Q = p
		R = o
		S = 2
		goto a
	}
	goto x
T:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	N = b0
	goto U
ad:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + aq
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = O
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + aq
	goto ac
V:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	am = b7
	goto W
X:
	an = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int32)(unsafe.Add(a, uint32(an+16))) = al
	b9 = *(*int32)(unsafe.Add(a, uint32(an+8)))
	O = b9
	goto Y
Z:
	ap = 1
	m.StepsLeft = b - 1
	Fn12410(m, O, ap)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == ap {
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
func Fn11228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[42]))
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
	ae = Fn9987(m, e)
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
	ah = Fn9987(m, k)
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
	Fn11026(m, j, i, s, 0)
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
func Fn11391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, U, V, W, X, Y, d, Z, aa, ab, ac, ad, ae, af, ag, h int32
	var B, c, k, l, n, o, p, ah, ai, aj, ak, al, am, an, q, ao int32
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
	c = l2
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
	w = c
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
	c = ab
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
	q = an
	goto f
g:
	ap = *(*int32)(unsafe.Add(a, _consts[17]))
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
	m.StepsLeft = b - 1
	C = Fn11144(m)
	a = m.M
	b = m.StepsLeft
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
	at = *(*int32)(unsafe.Add(a, _consts[96]))
	j = at
	t = G
	goto j
k:
	I = 0
	m.StepsLeft = b - 1
	Fn5083(m, j, 25209908, I)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		L = j
		N = t
		O = c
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
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(c+20)))
	v = ay
	w = aD
	x = aC
	y = az
	z = aA
	A = aB
	goto o
p:
	m.StepsLeft = b - 1
	aF = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, v, y, z, A, x, w)
	a = m.M
	b = m.StepsLeft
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
	m.StepsLeft = b
	return K
}
func Fn11458(m *base.Module, l0 int32, l1 int32) int32 {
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
	if q == 27876408 {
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
	Fn5123(m, k, 27876408)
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
	Fn5653(m, c, d)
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
	Fn5124(m, c, 25280869)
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
func Fn11469(m *base.Module, l0 int32) int32 {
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
	if u == 27876344 {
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
	Fn5123(m, f, 27876344)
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
	ah = Fn11441(m, k)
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
	ak = Fn9692(m, l)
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
	Fn5124(m, i, 25226935)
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
func Fn11550(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, U, V, W, X, Y, k, Z, aa, ab, ac, x, y, r, z, ad int32
	var ae, af, ag, ah, ai, aj, s, ak, al, t, A, B, l, b, u, am int32
	var C, i, D, d, an, ao, E, F, G, ap, aq, H, n, ar, I, e int32
	var v, as, at, o, p, au, J, av, aw, K, g, h, f, ax, L, N int32
	var O, ay, az, w, aA, P, aB, aC, Q, R, S, T, aD, aE, aF, aG int32
	var aH, aI, q, aJ, aK, aL int32
	j = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	x = l0
	y = l1
	r = j
	z = j
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	s = j
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	l = x
	b = y
	u = z
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	i = l
	D = j
	d = r
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	o = i
	p = b
l:
	au = m.G1
	J = 0
	if base.B2i32(au == J)|base.B2i32(s == J) != 0 {
		goto m
	}
	K = d
n:
	g = o
	h = p
	f = K
a:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	L = g
	N = h
	O = f
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	w = L
r:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
t:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+12))
	x = Z
	y = aa
	r = ac
	z = ab
	goto d
b:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = T
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = S
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 16
	m.StepsLeft = c
	return 0
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	s = aj
	goto f
g:
	al = m.G0
	t = al - 16
	m.G0 = t
	A = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = A
	B = *(*int32)(unsafe.Add(a, uint32(A+72)))
	l = base.B2i32(B == 0)
	b = B
	u = t
	goto h
i:
	if l != 0 {
		L = l
		N = b
		O = r
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	i = C
	D = base.B2i32(C == 32)
	d = 2
	goto j
k:
	if D != 0 {
		g = i
		h = b
		f = d
		goto a
	}
	ao = base.B2i32(i == 64)
	if i == 64 {
		g = ao
		h = b
		f = d
		goto a
	}
	E = 4
	F = *(*int32)(unsafe.Add(a, uint32(b+E)))
	G = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = *(*int32)(unsafe.Add(a, uint32(F+E)))
	H = ap + aq<<2
	if uint32(G) < uint32(H) {
		goto v
	}
w:
	e = 0
x:
	if e == 0 {
		g = e
		h = b
		f = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if v == 0 {
		g = e
		h = b
		f = d
		goto a
	}
	if v&3 != 0 {
		g = e
		h = b
		f = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if as&127007 != 28698 {
		g = e
		h = b
		f = d
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = e
	p = at
	goto l
v:
	n = G
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if ar != 0 {
		goto z
	}
	I = n + 28
	if uint32(I) < uint32(H) {
		n = I
		goto y
	}
	goto w
z:
	e = n
	goto x
m:
	m.StepsLeft = c - 1
	av = Fn11163(m, p, o)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		Q = o
		R = p
		S = d
		T = 0
		goto b
	}
	K = av
	goto n
o:
	m.G0 = u + 16
	m.StepsLeft = c
	return f
q:
	az = *(*int32)(unsafe.Add(a, _consts[97]))
	w = az
	goto r
s:
	m.StepsLeft = c - 1
	Fn5083(m, w, 25278925, 0)
	a = m.M
	c = m.StepsLeft
	P = 1
	aB = m.G1
	if aB == P {
		Q = w
		R = N
		S = O
		T = P
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11661(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ag = Fn11616(m, d, c, 4)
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
	aA = *(*int32)(unsafe.Add(a, _consts[70]))
	s = aA
	goto B
C:
	F = 1
	m.StepsLeft = b - 1
	aC = Fn12686(m, 25393853, 33, F, s)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == F {
		goto G
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11708(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, L, N, O, P, Q, e, R, S, T, U, V, j, f, g, s int32
	var o, W, X, Y, Z, aa, ab, ac, p, ad, k, ae, t, c, d, u int32
	var af, ag, q, v, w, l, ah, x, ai, aj, y, n, ak, z, A, al int32
	var B, am, an, ao, ap, aq, ar, as, C, at, au, av, aw, ax, ay, az int32
	var D, aA, aB, r, aC, E, F, aD, aE, aF, aG, aH, aI, aJ, aK, G int32
	var aL, aM, aN, aO, aP, H, aQ, aR, I, J, K, aS, aT, aU, aV, aW int32
	var aX, h, aY, aZ, a0 int32
	_ = aD
	i = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	j = l0
	f = l1
	g = l2
	s = i
	o = i
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	p = i
f:
	ad = m.G1
	if ad != 0 {
		goto g
	}
	k = base.B2i32(1073741824 <= uint32(g))
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	c = k
	d = o
	u = i
j:
	af = m.G1
	if af == 0 {
		goto k
	}
l:
	ah = m.G1
	x = 0
	if base.B2i32(ah == x)|base.B2i32(p == x) != 0 {
		goto m
	}
	y = c
n:
	n = y
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	z = n
	A = d
q:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
s:
	aR = m.G1
	if aR == 0 {
		goto t
	}
	m.StepsLeft = b
	return
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 20
	Q = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = R
	f = V
	g = S
	s = T
	o = U
	goto d
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = K
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = J
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 20
	m.StepsLeft = b
	return
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	p = ac
	goto f
g:
	k = s
	goto h
i:
	if k != 0 {
		z = k
		A = o
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	c = t
	d = g << 2
	u = base.B2i32(t == 0)
	goto j
k:
	if u != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	v = ag - q
	w = c + q
	l = (-12 - w) & 3
	if uint32(v) < uint32(l) {
		goto b
	}
	if !(uint32(v-l) < uint32(d)) {
		*(*int32)(unsafe.Add(a, uint32(c+8))) = l + (d + q)
		n = l + (w + 12)
		goto o
	}
b:
	goto l
m:
	m.StepsLeft = b - 1
	ai = Fn11616(m, j, d, 4)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		I = c
		J = d
		K = 0
		goto a
	}
	y = ai
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = n
	*(*int32)(unsafe.Add(a, uint32(f+4))) = g
	m.StepsLeft = b
	return
r:
	B = 0
	am = m.G1
	if am == 2 {
		goto u
	}
	C = B
v:
	at = m.G1
	if at == 2 {
		goto w
	}
	D = B
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	r = C
z:
	aC = m.G1
	E = 0
	if base.B2i32(aC == E)|base.B2i32(D == E) != 0 {
		goto A
	}
B:
	aF = m.G1
	if aF == 0 {
		goto C
	}
D:
	H = 1
	aQ = m.G1
	if aQ == H {
		I = z
		J = A
		K = H
		goto a
	}
	goto s
u:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	C = as
	goto v
E:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + G
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = r
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + G
	goto D
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	D = az
	goto x
y:
	aB = *(*int32)(unsafe.Add(a, _consts[70]))
	r = aB
	goto z
A:
	F = 1
	m.StepsLeft = b - 1
	aD = Fn12686(m, 25393853, 33, F, r)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == F {
		goto E
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11950(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var e, k, f, t, L, l, c, n, u, v, g, d, h, w, x, y int32
	var z, o, A, p, B, C, D, E, i, j, q, r, F, G int32
	var N, O, H, P, Q, I, J, R, S, K, T, s int64
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(f) < uint32(k) {
		goto c
	}
	c = k
	n = f
d:
	if c == 0 {
		goto a
	}
	u = 4
	v = *(*int32)(unsafe.Add(a, uint32(l1+u)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+u)))
	if c != 1 {
		goto e
	}
	B = e
	C = e
f:
	D = C << 2
	E = g + D
	R = int64(*(*uint32)(unsafe.Add(a, uint32(D+v))))
	S = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	K = R + (S + base.I64_extend_i32_u(B))
	*(*uint32)(unsafe.Add(a, uint32(E))) = uint32(K)
	i = base.B2i32(4294967295 < uint64(K))
g:
	if uint32(n) <= uint32(c) {
		r = i
		goto b
	}
	if i == 0 {
		r = i
		goto b
	}
	j = g + c<<2
	q = c + 1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	s = T + 1
	*(*uint32)(unsafe.Add(a, uint32(j))) = uint32(s)
	if s != 4294967296 {
		goto i
	}
	if uint32(q) < uint32(n) {
		j = j + 4
		q = q + 1
		goto h
	}
i:
	r = base.B2i32(s == 4294967296)
b:
	if r == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + G
	*(*int32)(unsafe.Add(a, uint32(g+F<<2))) = G
a:
	m.StepsLeft = b
	return
c:
	t = (k - f) << 2
	if t != 0 {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	c = l
	n = l
	goto d
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	base.MemoryFill(m, L+f<<2, int32(0), t)
	goto k
e:
	d = g
	h = v
	w = e
	x = e
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	O = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	H = N + (O + base.I64_extend_i32_u(w))
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(H)
	y = 4
	z = d + y
	P = int64(*(*uint32)(unsafe.Add(a, uint32(h+y))))
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	I = 4294967295
	J = P + (Q + base.I64_extend_i32_u(base.B2i32(uint64(I) < uint64(H))))
	*(*uint32)(unsafe.Add(a, uint32(z))) = uint32(J)
	o = base.B2i32(uint64(I) < uint64(J))
	A = 8
	p = x + 2
	if c&-2 != p {
		d = d + A
		h = h + A
		w = o
		x = p
		goto l
	}
	if c&1 == 0 {
		i = o
		goto g
	}
	B = o
	C = p
	goto f
}
func Fn12032(m *base.Module, l0 int32, l1 int32) {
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
	Z = Fn11616(m, o, 36, 4)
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
func Fn12035(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn11688(m, D, E, x, y, 187, d)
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
	Fn11636(m, l, u)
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
	Fn11631(m, l, I)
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
func Fn12275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn12328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, E, F, G, H, I, e, J, K, L, N, f, g, u, v, O int32
	var P, Q, R, S, T, U, h, V, W, l, c, n, X, w, Y, Z int32
	var x, aa, y, ab, z, ac, ad, ae, af, o, i, d, ag, ah, ai, j int32
	var aj, A, ak, al, B, am, an, p, ao, ap, aq, ar, C, D, as, q int32
	var r, s, at, au, av, aw, ax, ay, k, az, aA, aB int32
	t = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	f = l0
	g = l1
	u = l2
	v = t
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	h = t
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	c = u
	n = v
i:
	X = m.G1
	w = 0
	if base.B2i32(X == w)|base.B2i32(h == w) != 0 {
		goto j
	}
k:
	Z = m.G1
	if Z == 0 {
		goto l
	}
	i = f
	d = g
m:
	ag = m.G1
	if ag == 0 {
		goto n
	}
	j = i
o:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
q:
	al = m.G1
	if al == 0 {
		goto r
	}
	B = j
s:
	am = m.G1
	if am == 0 {
		goto t
	}
	p = B
u:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
w:
	aq = m.G1
	if aq == 0 {
		goto x
	}
y:
	ar = m.G1
	if ar != 0 {
		goto z
	}
	C = 0
A:
	D = C
B:
	as = m.G1
	if as == 0 {
		goto C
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
	e = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = J
	g = K
	u = L
	v = N
	goto e
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = s
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 16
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
	h = U
	goto g
h:
	W = m.G0
	l = W - 32
	m.G0 = l
	c = l
	n = l + 4
	goto i
j:
	m.StepsLeft = b - 1
	Fn12343(m, f, g, n)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		q = f
		r = g
		s = 0
		goto a
	}
	goto k
l:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ad = Fn11702(m, y, y+ab)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto D
	}
	if z == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ae = Fn11886(m, z, ac)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto b
	}
	o = -2
c:
	i = o + 2
	d = 6
	goto m
D:
	o = -1
	goto c
b:
	m.StepsLeft = b - 1
	af = Fn11977(m, x, x+aa)
	a = m.M
	b = m.StepsLeft
	o = af
	goto c
n:
	switch i {
	case 0:
	case 1:
		B = i
		goto s
	default:
		goto y
	case 3:
		D = d
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	j = ai
	goto o
p:
	m.StepsLeft = b - 1
	Fn5083(m, j, 25387644, c)
	a = m.M
	b = m.StepsLeft
	A = 1
	ak = m.G1
	if ak == A {
		q = j
		r = d
		s = A
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	p = an
	goto u
v:
	m.StepsLeft = b - 1
	Fn5083(m, p, 25252119, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		q = p
		r = d
		s = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	C = d
	goto A
C:
	m.G0 = c + 32
	m.StepsLeft = b
	return D
}
func Fn12567(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aq, ar, as, at, au, i, av, aw, ax, ay, c, Q, R, j, az int32
	var aA, aB, aC, aD, aE, aF, k, aG, aH, S, l, d, aI, e, aJ, T int32
	var U, aK, aL, A, aM, n, V, aN, aO, o, p, aP, W, aQ, aR, aS int32
	var aT, aU, f, aV, aW, aX, aY, aZ, q, r, s, B, X, a0, a1, a2 int32
	var a3, a4, a5, a6, C, a7, a8, D, t, u, a9, v, ba, Y, Z, bb int32
	var bc, E, bd, F, be, bf, aa, bg, ab, ac, bh, ad, ae, bi, bj, bk int32
	var bl, bm, bn, g, bo, bp, bq, af, ag, br, ah, w, ai, aj, bs, ak int32
	var G, H, bt, bu, x, bv, bw, bx, by, bz, bA, al, bB, bC, I, y int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, am, bL, bM, J, bN, bO, bP, bQ int32
	var bR, bS, bT, an, bU, bV, bW, K, bX, ao, ap, bY, L, N, O, P int32
	var bZ, b0, b1, b2, b3, b4, z, b5, b6, b7 int32
	h = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	c = l0
	Q = h
	R = h
	j = h
f:
	az = m.G1
	if az == 2 {
		goto g
	}
	k = h
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	l = Q
	d = R
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	e = l
l:
	aJ = m.G1
	T = 0
	if base.B2i32(aJ == T)|base.B2i32(k == T) != 0 {
		goto m
	}
	A = c
n:
	aM = m.G1
	if aM == 0 {
		w = A
		ai = e
		aj = j
		goto o
	}
	n = A
	V = e
p:
	aN = m.G1
	if aN == 0 {
		goto q
	}
	o = V
	p = j
r:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	ah = n
t:
	w = ah
	ai = o
	aj = p
o:
	bs = m.G1
	if bs == 0 {
		goto u
	}
	G = ai
	H = aj
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	x = G
x:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
	ao = x
z:
	ap = ao
A:
	bY = m.G1
	if bY == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = av
	Q = ay
	R = aw
	j = ax
	goto f
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = P
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(z))) = L
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = O
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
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
	k = aF
	goto h
i:
	aH = m.G0
	S = aH - 16
	m.G0 = S
	l = 0
	d = S
	goto j
k:
	if l != 0 {
		n = c
		V = l
		goto p
	}
	e = d + 12
	goto l
m:
	U = 1
	m.StepsLeft = b - 1
	aK = Fn12553(m, c, e, 28749844, 28749848, U)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == U {
		L = c
		N = e
		O = j
		P = 0
		goto a
	}
	A = aK
	goto n
q:
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	o = d + 12
	p = aO
	goto r
s:
	W = 0
	aQ = m.G1
	if aQ == 2 {
		goto C
	}
	q = n
	r = o
	s = 28749844
	B = p
	X = W
D:
	a0 = m.G1
	if a0 == 2 {
		goto E
	}
	C = W
F:
	a7 = m.G1
	if a7 == 0 {
		goto G
	}
	t = B
	u = X
H:
	a9 = m.G1
	if a9 == 0 {
		goto I
	}
	v = t
J:
	ba = m.G1
	Y = 0
	if base.B2i32(ba == Y)|base.B2i32(C == Y) != 0 {
		goto K
	}
	E = v
L:
	bd = m.G1
	if bd == 0 {
		ac = E
		goto M
	}
	F = E
N:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(C == 1) != 0 {
		goto O
	}
	ab = F
P:
	ac = ab
M:
	bh = m.G1
	if bh == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = 1
	br = m.G1
	if br == ag {
		L = n
		N = o
		O = p
		P = ag
		goto a
	}
	ah = af
	goto t
C:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = aV
	r = aZ
	s = aW
	B = aX
	X = aY
	goto D
d:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ae
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 20
	af = 0
	goto c
E:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	C = a6
	goto F
G:
	a8 = m.G0
	D = a8 - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	t = 0
	u = D
	goto H
I:
	if t != 0 {
		F = t
		goto N
	}
	v = u + 12
	goto J
K:
	Z = 0
	m.StepsLeft = b - 1
	bb = Fn12553(m, q, r, s, v, Z)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		ad = v
		ae = Z
		goto d
	}
	E = bb
	goto L
O:
	m.StepsLeft = b - 1
	bf = Fn12581(m, q, r, s)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bg = m.G1
	if bg == aa {
		ad = F
		ae = aa
		goto d
	}
	ab = bf
	goto P
Q:
	m.G0 = u + 16
	af = ac
	goto c
u:
	ak = -1
	G = ak
	H = base.B2i32(w != ak)
	goto v
w:
	if H != 0 {
		bu = *(*int32)(unsafe.Add(a, _consts[7]))
		x = bu
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 44
	ap = G
	goto A
y:
	bw = m.G1
	if bw == 2 {
		goto R
	}
	I = w
	y = x
S:
	bD = m.G1
	bE = m.G1
	if bE == 2 {
		goto T
	}
	am = 0
U:
	if base.B2i32(bD == 0)|base.B2i32(am == 0) != 0 {
		goto V
	}
	J = y
W:
	bN = m.G1
	if bN == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bX = m.G1
	if bX == 1 {
		L = w
		N = x
		O = H
		P = 2
		goto a
	}
	ao = K
	goto z
R:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(al)))
	bC = *(*int32)(unsafe.Add(a, uint32(al)+4))
	I = bB
	y = bC
	goto S
Y:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(an))) = I
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = y
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	K = 0
	goto b
T:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	am = bK
	goto U
V:
	m.StepsLeft = b - 1
	bL = Fn12528(m, I, y)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto Y
	}
	J = bL
	goto W
X:
	if J != 0 {
		*(*int32)(unsafe.Add(a, _consts[5])) = J
		K = -1
		goto b
	}
	K = 0
	goto b
B:
	m.G0 = d + 16
	m.StepsLeft = b
	return ap
}
func Fn12568(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aq, ar, as, at, au, i, av, aw, ax, ay, c, Q, R, j, az int32
	var aA, aB, aC, aD, aE, aF, k, aG, aH, S, l, d, aI, e, aJ, T int32
	var U, aK, aL, A, aM, n, V, aN, aO, o, p, aP, W, aQ, aR, aS int32
	var aT, aU, f, aV, aW, aX, aY, aZ, q, r, s, B, X, a0, a1, a2 int32
	var a3, a4, a5, a6, C, a7, a8, D, t, u, a9, v, ba, Y, Z, bb int32
	var bc, E, bd, F, be, bf, aa, bg, ab, ac, bh, ad, ae, bi, bj, bk int32
	var bl, bm, bn, g, bo, bp, bq, af, ag, br, ah, w, ai, aj, bs, ak int32
	var G, H, bt, bu, x, bv, bw, bx, by, bz, bA, al, bB, bC, I, y int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, am, bL, bM, J, bN, bO, bP, bQ int32
	var bR, bS, bT, an, bU, bV, bW, K, bX, ao, ap, bY, L, N, O, P int32
	var bZ, b0, b1, b2, b3, b4, z, b5, b6, b7 int32
	h = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	c = l0
	Q = h
	R = h
	j = h
f:
	az = m.G1
	if az == 2 {
		goto g
	}
	k = h
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	l = Q
	d = R
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	e = l
l:
	aJ = m.G1
	T = 0
	if base.B2i32(aJ == T)|base.B2i32(k == T) != 0 {
		goto m
	}
	A = c
n:
	aM = m.G1
	if aM == 0 {
		w = A
		ai = e
		aj = j
		goto o
	}
	n = A
	V = e
p:
	aN = m.G1
	if aN == 0 {
		goto q
	}
	o = V
	p = j
r:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	ah = n
t:
	w = ah
	ai = o
	aj = p
o:
	bs = m.G1
	if bs == 0 {
		goto u
	}
	G = ai
	H = aj
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	x = G
x:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
	ao = x
z:
	ap = ao
A:
	bY = m.G1
	if bY == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = av
	Q = ay
	R = aw
	j = ax
	goto f
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = P
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(z))) = L
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = O
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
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
	k = aF
	goto h
i:
	aH = m.G0
	S = aH - 16
	m.G0 = S
	l = 0
	d = S
	goto j
k:
	if l != 0 {
		n = c
		V = l
		goto p
	}
	e = d + 12
	goto l
m:
	U = 1
	m.StepsLeft = b - 1
	aK = Fn12553(m, c, e, 28749844, 28749848, U)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == U {
		L = c
		N = e
		O = j
		P = 0
		goto a
	}
	A = aK
	goto n
q:
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	o = d + 12
	p = aO
	goto r
s:
	W = 0
	aQ = m.G1
	if aQ == 2 {
		goto C
	}
	q = n
	r = o
	s = 28749844
	B = p
	X = W
D:
	a0 = m.G1
	if a0 == 2 {
		goto E
	}
	C = W
F:
	a7 = m.G1
	if a7 == 0 {
		goto G
	}
	t = B
	u = X
H:
	a9 = m.G1
	if a9 == 0 {
		goto I
	}
	v = t
J:
	ba = m.G1
	Y = 0
	if base.B2i32(ba == Y)|base.B2i32(C == Y) != 0 {
		goto K
	}
	E = v
L:
	bd = m.G1
	if bd == 0 {
		ac = E
		goto M
	}
	F = E
N:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(C == 1) != 0 {
		goto O
	}
	ab = F
P:
	ac = ab
M:
	bh = m.G1
	if bh == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = 1
	br = m.G1
	if br == ag {
		L = n
		N = o
		O = p
		P = ag
		goto a
	}
	ah = af
	goto t
C:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = aV
	r = aZ
	s = aW
	B = aX
	X = aY
	goto D
d:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ae
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 20
	af = 0
	goto c
E:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	C = a6
	goto F
G:
	a8 = m.G0
	D = a8 - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	t = 0
	u = D
	goto H
I:
	if t != 0 {
		F = t
		goto N
	}
	v = u + 12
	goto J
K:
	Z = 0
	m.StepsLeft = b - 1
	bb = Fn12553(m, q, r, s, v, Z)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		ad = v
		ae = Z
		goto d
	}
	E = bb
	goto L
O:
	m.StepsLeft = b - 1
	bf = Fn12581(m, q, r, s)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bg = m.G1
	if bg == aa {
		ad = F
		ae = aa
		goto d
	}
	ab = bf
	goto P
Q:
	m.G0 = u + 16
	af = ac
	goto c
u:
	ak = -1
	G = ak
	H = base.B2i32(w != ak)
	goto v
w:
	if H != 0 {
		bu = *(*int32)(unsafe.Add(a, _consts[7]))
		x = bu
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 44
	ap = G
	goto A
y:
	bw = m.G1
	if bw == 2 {
		goto R
	}
	I = w
	y = x
S:
	bD = m.G1
	bE = m.G1
	if bE == 2 {
		goto T
	}
	am = 0
U:
	if base.B2i32(bD == 0)|base.B2i32(am == 0) != 0 {
		goto V
	}
	J = y
W:
	bN = m.G1
	if bN == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bX = m.G1
	if bX == 1 {
		L = w
		N = x
		O = H
		P = 2
		goto a
	}
	ao = K
	goto z
R:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(al)))
	bC = *(*int32)(unsafe.Add(a, uint32(al)+4))
	I = bB
	y = bC
	goto S
Y:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(an))) = I
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = y
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	K = 0
	goto b
T:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	am = bK
	goto U
V:
	m.StepsLeft = b - 1
	bL = Fn12525(m, I, y)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto Y
	}
	J = bL
	goto W
X:
	if J != 0 {
		*(*int32)(unsafe.Add(a, _consts[5])) = J
		K = -1
		goto b
	}
	K = 0
	goto b
B:
	m.G0 = d + 16
	m.StepsLeft = b
	return ap
}
func Fn12569(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aq, ar, as, at, au, h, av, aw, ax, ay, c, Q, R, i, az int32
	var aA, aB, aC, aD, aE, aF, j, aG, aH, S, d, k, aI, e, aJ, T int32
	var U, aK, aL, A, aM, l, V, aN, aO, n, o, aP, W, aQ, aR, aS int32
	var aT, aU, f, aV, aW, aX, aY, aZ, p, q, r, B, X, a0, a1, a2 int32
	var a3, a4, a5, a6, C, a7, a8, D, s, t, a9, u, ba, Y, Z, bb int32
	var bc, E, bd, F, be, bf, aa, bg, ab, ac, bh, ad, ae, bi, bj, bk int32
	var bl, bm, bn, g, bo, bp, bq, af, ag, br, ah, v, ai, aj, bs, ak int32
	var G, H, bt, bu, w, bv, bw, bx, by, bz, bA, al, bB, bC, I, x int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, am, bL, bM, J, bN, bO, bP, bQ int32
	var bR, bS, bT, an, bU, bV, bW, K, bX, ao, ap, bY, L, N, O, P int32
	var bZ, b0, b1, b2, b3, b4, y, b5, b6, b7 int32
	z = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	c = l0
	Q = l1
	R = z
	i = z
f:
	az = m.G1
	if az == 2 {
		goto g
	}
	j = z
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	d = Q
	k = R
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	e = k
l:
	aJ = m.G1
	T = 0
	if base.B2i32(aJ == T)|base.B2i32(j == T) != 0 {
		goto m
	}
	A = c
n:
	aM = m.G1
	if aM == 0 {
		v = A
		ai = e
		aj = i
		goto o
	}
	l = A
	V = e
p:
	aN = m.G1
	if aN == 0 {
		goto q
	}
	n = V
	o = i
r:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	ah = l
t:
	v = ah
	ai = n
	aj = o
o:
	bs = m.G1
	if bs == 0 {
		goto u
	}
	G = ai
	H = aj
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	w = G
x:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
	ao = w
z:
	ap = ao
A:
	bY = m.G1
	if bY == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = av
	Q = ay
	R = aw
	i = ax
	goto f
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = P
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = O
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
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
	j = aF
	goto h
i:
	aH = m.G0
	S = aH - 16
	m.G0 = S
	d = S
	k = 0
	goto j
k:
	if k != 0 {
		l = c
		V = k
		goto p
	}
	e = d + 12
	goto l
m:
	U = 1
	m.StepsLeft = b - 1
	aK = Fn12553(m, c, e, 28749844, 28749848, U)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == U {
		L = c
		N = e
		O = i
		P = 0
		goto a
	}
	A = aK
	goto n
q:
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	n = d + 12
	o = aO
	goto r
s:
	W = 0
	aQ = m.G1
	if aQ == 2 {
		goto C
	}
	p = l
	q = n
	r = 28749844
	B = o
	X = W
D:
	a0 = m.G1
	if a0 == 2 {
		goto E
	}
	C = W
F:
	a7 = m.G1
	if a7 == 0 {
		goto G
	}
	s = B
	t = X
H:
	a9 = m.G1
	if a9 == 0 {
		goto I
	}
	u = s
J:
	ba = m.G1
	Y = 0
	if base.B2i32(ba == Y)|base.B2i32(C == Y) != 0 {
		goto K
	}
	E = u
L:
	bd = m.G1
	if bd == 0 {
		ac = E
		goto M
	}
	F = E
N:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(C == 1) != 0 {
		goto O
	}
	ab = F
P:
	ac = ab
M:
	bh = m.G1
	if bh == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = 1
	br = m.G1
	if br == ag {
		L = l
		N = n
		O = o
		P = ag
		goto a
	}
	ah = af
	goto t
C:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = aV
	q = aZ
	r = aW
	B = aX
	X = aY
	goto D
d:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ae
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 20
	af = 0
	goto c
E:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	C = a6
	goto F
G:
	a8 = m.G0
	D = a8 - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	s = 0
	t = D
	goto H
I:
	if s != 0 {
		F = s
		goto N
	}
	u = t + 12
	goto J
K:
	Z = 0
	m.StepsLeft = b - 1
	bb = Fn12553(m, p, q, r, u, Z)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		ad = u
		ae = Z
		goto d
	}
	E = bb
	goto L
O:
	m.StepsLeft = b - 1
	bf = Fn12581(m, p, q, r)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bg = m.G1
	if bg == aa {
		ad = F
		ae = aa
		goto d
	}
	ab = bf
	goto P
Q:
	m.G0 = t + 16
	af = ac
	goto c
u:
	ak = -1
	G = ak
	H = base.B2i32(v != ak)
	goto v
w:
	if H != 0 {
		bu = *(*int32)(unsafe.Add(a, _consts[7]))
		w = bu
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 44
	ap = G
	goto A
y:
	bw = m.G1
	if bw == 2 {
		goto R
	}
	I = v
	x = w
S:
	bD = m.G1
	bE = m.G1
	if bE == 2 {
		goto T
	}
	am = 0
U:
	if base.B2i32(bD == 0)|base.B2i32(am == 0) != 0 {
		goto V
	}
	J = x
W:
	bN = m.G1
	if bN == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bX = m.G1
	if bX == 1 {
		L = v
		N = w
		O = H
		P = 2
		goto a
	}
	ao = K
	goto z
R:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(al)))
	bC = *(*int32)(unsafe.Add(a, uint32(al)+4))
	I = bB
	x = bC
	goto S
Y:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(an))) = I
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = x
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	K = 0
	goto b
T:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	am = bK
	goto U
V:
	m.StepsLeft = b - 1
	bL = Fn12519(m, I, x)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto Y
	}
	J = bL
	goto W
X:
	if J != 0 {
		*(*int32)(unsafe.Add(a, _consts[5])) = J
		K = -1
		goto b
	}
	K = 0
	goto b
B:
	m.G0 = d + 16
	m.StepsLeft = b
	return ap
}
func Fn12570(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aC, aD, aE, aF, aG, n, aH, aI, aJ, aK, d, X, Y, o, aL int32
	var aM, aN, aO, aP, aQ, aR, p, aS, aT, Z, q, e, aU, f, aV, aa int32
	var ab, aW, aX, E, aY, r, ac, aZ, a0, s, t, a1, ad, a2, a3, a4 int32
	var a5, a6, g, a7, a8, a9, ba, bb, u, v, w, F, ae, bc, bd, be int32
	var bf, bg, bh, bi, G, bj, bk, H, x, y, bl, z, bm, af, ag, bn int32
	var bo, I, bp, J, bq, br, ah, bs, ai, aj, bt, ak, al, bu, bv, bw int32
	var bx, by, bz, h, bA, bB, bC, am, an, bD, ao, i, ap, aq, bE, K int32
	var bF, bG, L, bH, ar, bI, bJ, bK, bL, bM, N, bN, bO, bP, A, B int32
	var as, bQ, j, bR, bS, bT, bU, bV, bW, bX, C, bY, at, bZ, b0, c int32
	var b1, b2, au, av, b3, b4, aw, b5, k, b6, ax, b7, b8, b9, ca, ay int32
	var O, cb, P, Q, R, cc, cd, ce, cf, cg, ch, S, ci, cj, ck, az int32
	var cl, aA, aB, cm, T, U, V, W, cn, co, cp, cq, cr, cs, D, ct int32
	var cu, cv int32
	_ = b8
	l = 0
	aC = m.G1
	if aC == 2 {
		goto g
	}
	d = l0
	X = l
	Y = l
	o = l
h:
	aL = m.G1
	if aL == 2 {
		goto i
	}
	p = l
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	q = X
	e = Y
l:
	aU = m.G1
	if aU == 0 {
		goto m
	}
	f = q
n:
	aV = m.G1
	aa = 0
	if base.B2i32(aV == aa)|base.B2i32(p == aa) != 0 {
		goto o
	}
	E = d
p:
	aY = m.G1
	if aY == 0 {
		i = E
		ap = f
		aq = o
		goto q
	}
	r = E
	ac = f
r:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	s = ac
	t = o
t:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(p == 1) != 0 {
		goto u
	}
	ao = r
v:
	i = ao
	ap = s
	aq = t
q:
	bE = m.G1
	if bE != 0 {
		goto w
	}
	K = base.B2i32(i != -1)
x:
	bF = m.G1
	if bF == 0 {
		goto y
	}
	L = K
z:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(p == 2) != 0 {
		goto A
	}
	aA = i
B:
	aB = aA
C:
	cm = m.G1
	if cm == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = aH
	X = aK
	Y = aI
	o = aJ
	goto h
a:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = W
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(D))) = T
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = V
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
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
	p = aR
	goto j
k:
	aT = m.G0
	Z = aT - 16
	m.G0 = Z
	q = 0
	e = Z
	goto l
m:
	if q != 0 {
		r = d
		ac = q
		goto r
	}
	f = e + 12
	goto n
o:
	ab = 1
	m.StepsLeft = b - 1
	aW = Fn12553(m, d, f, 28749844, 28749848, ab)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == ab {
		T = d
		U = f
		V = o
		W = 0
		goto a
	}
	E = aW
	goto p
s:
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	s = e + 12
	t = a0
	goto t
u:
	ad = 0
	a2 = m.G1
	if a2 == 2 {
		goto E
	}
	u = r
	v = s
	w = 28749844
	F = t
	ae = ad
F:
	bc = m.G1
	if bc == 2 {
		goto G
	}
	G = ad
H:
	bj = m.G1
	if bj == 0 {
		goto I
	}
	x = F
	y = ae
J:
	bl = m.G1
	if bl == 0 {
		goto K
	}
	z = x
L:
	bm = m.G1
	af = 0
	if base.B2i32(bm == af)|base.B2i32(G == af) != 0 {
		goto M
	}
	I = z
N:
	bp = m.G1
	if bp == 0 {
		aj = I
		goto O
	}
	J = I
P:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(G == 1) != 0 {
		goto Q
	}
	ai = J
R:
	aj = ai
O:
	bt = m.G1
	if bt == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = 1
	bD = m.G1
	if bD == an {
		T = r
		U = s
		V = t
		W = an
		goto a
	}
	ao = am
	goto v
E:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 20
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = a7
	v = bb
	w = a8
	F = a9
	ae = ba
	goto F
d:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = al
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 20
	am = 0
	goto c
G:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	G = bi
	goto H
I:
	bk = m.G0
	H = bk - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	x = 0
	y = H
	goto J
K:
	if x != 0 {
		J = x
		goto P
	}
	z = y + 12
	goto L
M:
	ag = 0
	m.StepsLeft = b - 1
	bn = Fn12553(m, u, v, w, z, ag)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		ak = z
		al = ag
		goto d
	}
	I = bn
	goto N
Q:
	m.StepsLeft = b - 1
	br = Fn12581(m, u, v, w)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bs = m.G1
	if bs == ah {
		ak = J
		al = ah
		goto d
	}
	ai = br
	goto R
S:
	m.G0 = y + 16
	am = aj
	goto c
w:
	K = ap
	goto x
y:
	if K != 0 {
		bG = *(*int32)(unsafe.Add(a, _consts[7]))
		L = bG
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 44
	aB = 0
	goto C
A:
	ar = 0
	bI = m.G1
	if bI == 2 {
		goto T
	}
	A = i
	B = L
	as = ar
U:
	bQ = m.G1
	if bQ != 0 {
		goto V
	}
	j = 0
W:
	bR = m.G1
	if bR == 2 {
		goto X
	}
	C = ar
Y:
	bY = m.G1
	at = 0
	if base.B2i32(bY == at)|base.B2i32(C == at) != 0 {
		goto Z
	}
	c = B
aa:
	b1 = m.G1
	b2 = m.G1
	if b2 != 0 {
		goto ab
	}
	au = base.B2i32(c == -1)
ac:
	if au != 0 {
		goto ad
	}
	av = 1
ae:
	if av == 0 {
		O = j
		goto e
	}
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(C == 1) != 0 {
		goto af
	}
	k = j
ag:
	b6 = m.G1
	if k != 0 {
		goto ah
	}
	ax = 1
ai:
	if ax == 0 {
		O = k
		goto e
	}
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(C == 2) != 0 {
		goto aj
	}
ak:
	ca = m.G1
	if ca != 0 {
		goto al
	}
	ay = 0
am:
	O = ay
e:
	cb = m.G1
	if cb == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cl = m.G1
	if cl == 1 {
		T = i
		U = L
		V = aq
		W = 2
		goto a
	}
	aA = az
	goto B
T:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	bO = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(N)+4))
	A = bN
	B = bP
	as = bO
	goto U
b:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = R
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(S))) = A
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = Q
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	az = 0
	goto f
V:
	j = as
	goto W
X:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	C = bX
	goto Y
Z:
	m.StepsLeft = b - 1
	bZ = Fn12534(m, A, B, 67117060)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		P = B
		Q = j
		R = 0
		goto b
	}
	c = bZ
	goto aa
ab:
	au = A
	goto ac
ad:
	av = b1
	goto ae
af:
	m.StepsLeft = b - 1
	b4 = Fn12462(m, c)
	a = m.M
	b = m.StepsLeft
	aw = 1
	b5 = m.G1
	if b5 == aw {
		P = c
		Q = j
		R = aw
		goto b
	}
	k = b4
	goto ag
ah:
	ax = b6
	goto ai
aj:
	m.StepsLeft = b - 1
	b8 = Fn12496(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		P = c
		Q = k
		R = 2
		goto b
	}
	goto ak
al:
	ay = k
	goto am
an:
	az = O
	goto f
D:
	m.G0 = e + 16
	m.StepsLeft = b
	return aB
}
func Fn12585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aq, ar, as, at, au, w, av, aw, ax, d, x, c, ay, az, aA int32
	var aB, aC, aD, aE, aF, K, aG, aH, aI, aJ, aK, aL, aM, L, aN, aO int32
	var aP, N, aQ, aR, aS, aT, aU, aV, aW, aX, h, O, P, y, i, Q int32
	var R, S, z, e, A, j, T, B, U, V, p, q, W, X, aY, Y int32
	var r, aZ, f, k, Z, aa, s, ab, C, a0, ac, D, ad, ae, af, l int32
	var E, ag, F, ah, G, t, ai, aj, ak, u, a1, g, n, al, am, v int32
	var an, H, a2, ao, I, ap, a3, a4, a5, a6, a7, a8, J, a9, ba, bb int32
	o = 0
	aq = m.G1
	if aq == 2 {
		goto j
	}
	d = l0
	x = l1
	c = l2
k:
	ay = m.G1
	az = m.G1
	if az == 2 {
		goto l
	}
	K = o
m:
	if base.B2i32(ay == 0)|base.B2i32(K == 0) != 0 {
		goto n
	}
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 12
	au = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = av
	x = aw
	c = ax
	goto k
q:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	m.StepsLeft = b
	return 0
l:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	K = aF
	goto m
n:
	aG = m.G1
	if aG == 2 {
		goto r
	}
	L = 0
s:
	aN = m.G1
	if aN == 0 {
		goto t
	}
u:
	aP = m.G1
	N = 0
	if base.B2i32(aP == N)|base.B2i32(L == N) != 0 {
		goto v
	}
a:
	aW = m.G1
	if aW == 1 {
		goto q
	}
	goto o
w:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	goto a
r:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	L = aM
	goto s
t:
	aO = *(*int32)(unsafe.Add(a, _consts[98]))
	if aO != -1 {
		goto a
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn12555(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto w
	}
	goto a
p:
	h = *(*int32)(unsafe.Add(a, _consts[98]))
	if h == 0 {
		l = o
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O == 0 {
		l = o
		goto e
	}
	P = x + 1
	y = h
	i = O
	Q = o
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		goto y
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if R == 0 {
		goto z
	}
	S = 1
	z = d + S
	e = i
	A = P - S
	j = R
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if j != T {
		p = e
		q = j
		goto b
	}
	if T == 0 {
		p = e
		q = j
		goto b
	}
	if A == 0 {
		p = e
		q = j
		goto b
	}
	B = 1
	U = e + B
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if V != 0 {
		z = z + B
		e = U
		A = A - B
		j = V
		goto A
	}
	p = U
	q = 0
b:
	W = p
	X = q
B:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	Y = X - aY
C:
	if Y == 0 {
		goto D
	}
	ad = Q + 1
	ae = y + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af != 0 {
		y = ae
		i = af
		Q = ad
		goto x
	}
	l = ad
e:
	E = l << 2
	ag = E + 8
	F = *(*int32)(unsafe.Add(a, _consts[99]))
	if F == h {
		goto E
	}
	m.StepsLeft = b - 1
	G = Fn12742(m, ag)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto f
	}
	if l == 0 {
		goto g
	}
	if E == 0 {
		goto g
	}
	base.MemoryCopy(m, G, h, E)
g:
	m.StepsLeft = b - 1
	Fn12745(m, F)
	a = m.M
	b = m.StepsLeft
	t = G
F:
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = t
	*(*int32)(unsafe.Add(a, _consts[98])) = t
	aj = l<<2 + t
	*(*int32)(unsafe.Add(a, uint32(aj))) = d
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = ai
	if c != 0 {
		goto G
	}
	ap = ai
H:
	m.StepsLeft = b
	return ap
y:
	Y = 0
	goto C
z:
	W = i
	X = 0
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	r = *(*int32)(unsafe.Add(a, _consts[100]))
	if r != 0 {
		goto I
	}
	C = c
J:
	if C == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[101]))
	ac = r << 2
	m.StepsLeft = b - 1
	D = Fn12747(m, a0, ac+4)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = D
	*(*int32)(unsafe.Add(a, _consts[100])) = r + 1
	*(*int32)(unsafe.Add(a, uint32(D+ac))) = C
c:
	m.StepsLeft = b
	return 0
I:
	aZ = *(*int32)(unsafe.Add(a, _consts[101]))
	f = c
	k = aZ
	Z = r
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if i == aa {
		goto L
	}
	if aa != 0 {
		s = f
		goto h
	}
	if f == 0 {
		s = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	s = 0
h:
	ab = Z - 1
	if ab != 0 {
		f = s
		k = k + 4
		Z = ab
		goto K
	}
	C = s
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	m.StepsLeft = b - 1
	Fn12744(m, i)
	a = m.M
	b = m.StepsLeft
	goto c
f:
	m.StepsLeft = b - 1
	Fn12745(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return -1
E:
	m.StepsLeft = b - 1
	ah = Fn12747(m, F, ag)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		t = ah
		goto F
	}
	goto f
G:
	ak = 0
	u = *(*int32)(unsafe.Add(a, _consts[100]))
	if u != 0 {
		goto M
	}
	H = c
N:
	if H == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[101]))
	ao = u << 2
	m.StepsLeft = b - 1
	I = Fn12747(m, a2, ao+4)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = I
	*(*int32)(unsafe.Add(a, _consts[100])) = u + 1
	*(*int32)(unsafe.Add(a, uint32(I+ao))) = H
d:
	ap = 0
	goto H
M:
	a1 = *(*int32)(unsafe.Add(a, _consts[101]))
	g = c
	n = a1
	al = u
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if ak == am {
		goto P
	}
	if am != 0 {
		v = g
		goto i
	}
	if g == 0 {
		v = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	v = 0
i:
	an = al - 1
	if an != 0 {
		g = v
		n = n + 4
		al = an
		goto O
	}
	H = v
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	m.StepsLeft = b - 1
	Fn12744(m, ak)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn12594(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, J, K, L, N, O, g, P, Q, R, b, r, s, S, T, U int32
	var V, W, X, Y, t, Z, u, v, h, i, w, aa, x, ab, y, ac int32
	var ad, j, ae, af, ag, z, A, l, n, ah, o, ai, d, p, q, B int32
	var aj, ak, al, am, an, ao, k, ap, aq, ar int32
	var C, as, D, at, E, e, F, G, H, I int64
	f = 0
	C = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	b = l0
	r = f
	s = f
	D = C
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	t = f
e:
	Z = m.G1
	if Z != 0 {
		goto f
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+96))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	E = *(*int64)(unsafe.Add(a, uint32(b)+88))
	h = v
	i = u
	e = at + base.I64_extend_i32_s(u-v)
	F = E
	w = base.B2i32(E == 0)
g:
	aa = m.G1
	x = 0
	if base.B2i32(w|aa == x)&base.B2i32(F <= e) == x {
		goto h
	}
	l = h
	n = i
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	o = l
k:
	ai = m.G1
	if ai == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 20
	O = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	as = *(*int64)(unsafe.Add(a, uint32(g)+12))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b = P
	r = R
	s = Q
	D = as
	goto c
m:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = e
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 20
	m.StepsLeft = c
	return 0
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
	h = r
	i = s
	e = D
	F = C
	w = f
	goto g
h:
	ab = m.G1
	y = 0
	if base.B2i32(ab == y)|base.B2i32(t == y) != 0 {
		goto n
	}
	j = h
o:
	ae = m.G1
	if ae != 0 {
		goto p
	}
	if 0 <= j {
		o = j
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = af
	A = ag
q:
	l = A
	n = z
	goto i
n:
	m.StepsLeft = c - 1
	ac = Fn12673(m, b)
	a = m.M
	c = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto m
	}
	j = ac
	goto o
p:
	z = i
	A = j
	goto q
j:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e + base.I64_extend_i32_s(l-n)
	m.StepsLeft = c
	return -1
l:
	G = e + 1
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if H == 0 {
		q = p
		goto a
	}
	I = H - G
	if base.I64_extend_i32_s(p-d) <= I {
		q = p
		goto a
	}
	q = base.I32_wrap_i64(I) + d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G + base.I64_extend_i32_s(B-d)
	if uint32(d) <= uint32(B) {
		goto r
	}
s:
	m.StepsLeft = c
	return o
r:
	*(*uint8)(unsafe.Add(a, uint32(d-1))) = uint8(o)
	goto s
}
